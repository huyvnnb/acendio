package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	appDomain "github.com/huyvnnb/acendio/internal/modules/app/domain"
	appPorts "github.com/huyvnnb/acendio/internal/modules/app/ports"
	relPorts "github.com/huyvnnb/acendio/internal/modules/build/ports"
	dbDomain "github.com/huyvnnb/acendio/internal/modules/database/domain"
	dbPorts "github.com/huyvnnb/acendio/internal/modules/database/ports"
	"github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	"github.com/huyvnnb/acendio/internal/modules/deployment/ports"
)

type deploymentServiceImpl struct {
	reconciler  domain.Reconciler
	driver      ports.ContainerDriver
	wlRepo      ports.WorkloadRepository
	appRepo     appPorts.AppRepository
	relRepo     relPorts.ReleaseRepository
	dbRepo      dbPorts.DatabaseRepository
	autoTrigger bool
}

func NewDeploymentService(
	r domain.Reconciler,
	wlRepo ports.WorkloadRepository,
	appRepo appPorts.AppRepository,
	relRepo relPorts.ReleaseRepository,
	dbRepo dbPorts.DatabaseRepository,
	driver ports.ContainerDriver,
	autoTrigger bool,
) ports.DeploymentService {
	return &deploymentServiceImpl{
		reconciler:  r,
		wlRepo:      wlRepo,
		appRepo:     appRepo,
		relRepo:     relRepo,
		driver:      driver,
		dbRepo:      dbRepo,
		autoTrigger: autoTrigger,
	}
}

// ApplyDeployment implements [ports.DeploymentService].
func (d *deploymentServiceImpl) ApplyDeployment(ctx context.Context, appID string, releaseID string) error {
	app, err := d.appRepo.FindByID(ctx, appID)
	if err != nil {
		return fmt.Errorf("Cannot found app: %w", err)
	}

	release, err := d.relRepo.FindByID(ctx, releaseID)
	if err != nil {
		return fmt.Errorf("Cannot found release: %w", err)
	}

	wl, err := d.wlRepo.FindByAppID(ctx, appID)
	if err != nil {
		wl = &domain.Workload{
			AppID: appID,
		}
		wl.Metadata.ID = "wl-" + appID
	}

	wl.ReleaseID = releaseID
	envVars, err := d.buildEnvVars(ctx, app)
	if err != nil {
		return err
	}

	wl.Spec = domain.WorkloadSpec{
		ImageURI: release.Status.ImageURI, // Lấy từ module Build
		Replicas: app.Spec.Replicas,       // Lấy từ module App
		Port:     app.Spec.Port,
		EnvVars:  envVars,
	}
	wl.Status.Phase = "Deploying"
	if err := d.wlRepo.Save(ctx, wl); err != nil {
		return err
	}

	if d.autoTrigger {
		go d.reconcileWorkload(context.Background(), wl)
	}

	return nil

}

// GetStatus implements [ports.DeploymentService].
func (d *deploymentServiceImpl) GetStatus(ctx context.Context, appID string) (*domain.WorkloadStatus, error) {
	wl, err := d.wlRepo.FindByAppID(ctx, appID)
	if err != nil {
		return nil, err
	}
	return &wl.Status, nil
}

// Scale implements [ports.DeploymentService].
func (d *deploymentServiceImpl) Scale(ctx context.Context, appID string, replicas int) error {
	wl, err := d.wlRepo.FindByAppID(ctx, appID)
	if err != nil {
		return fmt.Errorf("workload not exist to scale: %w", err)
	}

	wl.Spec.Replicas = replicas
	wl.Status.Phase = "Scaling"

	if err := d.wlRepo.Save(ctx, wl); err != nil {
		return err
	}

	if d.autoTrigger {
		go d.reconcileWorkload(context.Background(), wl)
	}

	// go d.reconciler.Reconcile(context.Background(), wl)

	return nil
}

func (d *deploymentServiceImpl) TriggerReconcile(ctx context.Context, appID string) error {
	latestRelease, err := d.relRepo.FindLatestByAppID(ctx, appID)
	if err != nil {
		return fmt.Errorf("Fail to find successful build: %w", err)
	}
	if latestRelease == nil {
		return fmt.Errorf("no release found for app %s", appID)
	}
	if latestRelease.Status.Phase != "Ready" {
		return fmt.Errorf("Release is not ready, please build again before deploy")
	}

	if err := d.ApplyDeployment(ctx, appID, latestRelease.Metadata.ID); err != nil {
		return err
	}

	wl, err := d.wlRepo.FindByAppID(ctx, appID)
	if err != nil {
		return err
	}
	return d.reconcileWorkload(ctx, wl)
}

func (d *deploymentServiceImpl) GetActiveIPs(ctx context.Context, appID string) ([]string, error) {
	instances, err := d.driver.ListInstances(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to list instances for app %s: %w", appID, err)
	}

	ips := make([]string, 0, len(instances))
	for _, instance := range instances {
		if instance.State == "running" && instance.IP != "" {
			ips = append(ips, instance.IP)
		}
	}

	return ips, nil
}

func (d *deploymentServiceImpl) reconcileWorkload(ctx context.Context, wl *domain.Workload) error {
	status, err := d.reconciler.Reconcile(ctx, wl)
	if err != nil {
		wl.Status.Phase = "Failed"
		wl.Status.Message = err.Error()
	} else {
		wl.Status = *status
	}
	return d.wlRepo.Save(context.Background(), wl)
}

func (d *deploymentServiceImpl) buildEnvVars(ctx context.Context, app *appDomain.Application) (map[string]string, error) {
	envVars := copyEnvVars(app.Spec.EnvVars)

	db, err := d.resolveDatabase(ctx, app)
	if err != nil {
		return nil, err
	}
	if db == nil {
		return envVars, nil
	}
	if db.Spec.Managed != nil && db.Status.Phase != dbDomain.DatabaseRunning {
		return envVars, nil
	}

	for key, value := range d.buildDBEnv(db) {
		setIfMissing(envVars, key, value)
	}
	return envVars, nil
}

func (d *deploymentServiceImpl) resolveDatabase(ctx context.Context, app *appDomain.Application) (*dbDomain.Database, error) {
	envVars := app.Spec.EnvVars
	if envVars != nil {
		if dbID := strings.TrimSpace(envVars["ACENDIO_DB_ID"]); dbID != "" {
			return d.dbRepo.GetByID(ctx, app.ProjectID, dbID)
		}
		if dbName := strings.TrimSpace(envVars["ACENDIO_DB_NAME"]); dbName != "" {
			return d.dbRepo.GetByName(ctx, app.ProjectID, dbName)
		}
	}

	dbs, err := d.dbRepo.ListByProject(ctx, app.ProjectID)
	if err != nil {
		return nil, err
	}
	if len(dbs) == 1 {
		return dbs[0], nil
	}
	return nil, nil
}

func (d *deploymentServiceImpl) buildDBEnv(db *dbDomain.Database) map[string]string {
	host := ""
	port := 0
	username := ""
	password := ""
	name := ""

	if db.Spec.Managed != nil {
		host = fmt.Sprintf("acendio-db-%s", db.Metadata.ID)
		port = managedPort(db.Spec.Engine)
		username = db.Spec.Managed.Auth.Username
		password = db.Spec.Managed.Auth.Password
		name = db.Spec.Managed.DatabaseName
	} else if db.Spec.External != nil {
		host = db.Spec.External.Host
		port = db.Spec.External.Port
		username = db.Spec.External.Auth.Username
		password = db.Spec.External.Auth.Password
	}

	env := map[string]string{
		"DB_ENGINE": string(db.Spec.Engine),
		"DB_ID":     db.Metadata.ID,
	}
	if host != "" {
		env["DB_HOST"] = host
	}
	if port > 0 {
		env["DB_PORT"] = strconv.Itoa(port)
	}
	if username != "" {
		env["DB_USER"] = username
	}
	if password != "" {
		env["DB_PASSWORD"] = password
	}
	if name != "" {
		env["DB_NAME"] = name
	}
	return env
}

func managedPort(engine dbDomain.DatabaseType) int {
	switch engine {
	case dbDomain.MySQL:
		return 3306
	case dbDomain.Redis:
		return 6379
	default:
		return 5432
	}
}

func copyEnvVars(src map[string]string) map[string]string {
	if src == nil {
		return map[string]string{}
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func setIfMissing(envVars map[string]string, key string, value string) {
	if envVars == nil || value == "" {
		return
	}
	if _, ok := envVars[key]; ok {
		return
	}
	envVars[key] = value
}
