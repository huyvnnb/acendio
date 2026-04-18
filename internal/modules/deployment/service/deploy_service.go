package service

import (
	"context"
	"fmt"

	appPorts "github.com/huyvnnb/acendio/internal/modules/app/ports"
	relPorts "github.com/huyvnnb/acendio/internal/modules/build/ports"
	"github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	"github.com/huyvnnb/acendio/internal/modules/deployment/ports"
)

type deploymentServiceImpl struct {
	reconciler domain.Reconciler
	driver     ports.ContainerDriver
	wlRepo     ports.WorkloadRepository
	appRepo    appPorts.AppRepository
	relRepo    relPorts.ReleaseRepository
}

func NewDeploymentService(
	r domain.Reconciler,
	wlRepo ports.WorkloadRepository,
	appRepo appPorts.AppRepository,
	relRepo relPorts.ReleaseRepository,
	driver ports.ContainerDriver,
) ports.DeploymentService {
	return &deploymentServiceImpl{
		reconciler: r,
		wlRepo:     wlRepo,
		appRepo:    appRepo,
		relRepo:    relRepo,
		driver:     driver,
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
	wl.Spec = domain.WorkloadSpec{
		ImageURI: release.Status.ImageURI, // Lấy từ module Build
		Replicas: app.Spec.Replicas,       // Lấy từ module App
		Port:     app.Spec.Port,
		EnvVars:  app.Spec.EnvVars,
	}
	wl.Status.Phase = "Deploying"
	if err := d.wlRepo.Save(ctx, wl); err != nil {
		return err
	}

	go func() {
		status, err := d.reconciler.Reconcile(context.Background(), wl)
		if err != nil {
			wl.Status.Phase = "Failed"
			wl.Status.Message = err.Error()
		} else {
			wl.Status = *status
		}
		d.wlRepo.Save(context.Background(), wl)
	}()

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

	go func() {
		status, err := d.reconciler.Reconcile(context.Background(), wl)
		if err != nil {
			wl.Status.Phase = "Degraded"
			wl.Status.Message = err.Error()
		} else {
			wl.Status = *status
		}
		d.wlRepo.Save(context.Background(), wl)
	}()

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

	return d.ApplyDeployment(ctx, appID, latestRelease.Metadata.ID)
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
