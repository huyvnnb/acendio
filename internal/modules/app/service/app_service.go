package service

import (
	"context"
	"errors"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/app/domain"
	"github.com/huyvnnb/acendio/internal/modules/app/ports"
	projPorts "github.com/huyvnnb/acendio/internal/modules/shared/ports"
)

type appServiceImpl struct {
	repo     ports.AppRepository
	trigger projPorts.DeploymentTrigger
}

func NewAppService(repo ports.AppRepository, trigger projPorts.DeploymentTrigger) ports.AppService {
	return &appServiceImpl{
		repo:     repo,
		trigger: trigger,
	}
}

func (s *appServiceImpl) CreateApp(ctx context.Context, req ports.CreateAppReq) (*domain.Application, error) {
	if req.Name == "" {
		return nil, errors.New("app name is required")
	}

	params := domain.CreateAppParams{
		Name:        req.Name,
		RepoURL:     req.RepoURL,
		Branch:      req.Branch,
		BuildMethod: req.BuildMethod,
		Replicas:    req.Replicas,
		Port:        req.Port,
		EnvVars:     req.EnvVars,
	}

	app, err := domain.NewApplication(params)
	if err != nil {
		return nil, err
	}

	// Lưu vào Repository và Trigger Reconcile
	if err := s.repo.Save(ctx, app); err != nil {
		return nil, err
	}

	go s.trigger.TriggerReconcile(context.Background(), app.Metadata.ID)

	return app, nil
}

func (s *appServiceImpl) GetAppByID(ctx context.Context, appID string) (*domain.Application, error) {
	app, err := s.repo.FindByID(ctx, appID)
	if err != nil {
		return nil, err
	}

	if app == nil {
		return nil, domain.ErrAppNotFound
	}

	return app, nil

}

func (s *appServiceImpl) ListApps(ctx context.Context, page, pageSize int) ([]*domain.Application, int64, error) {
	apps, total, err := s.repo.FindAll(ctx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return apps, total, nil
}

func (s *appServiceImpl) UpdateAppStatus(ctx context.Context, appID string, status domain.AppStatus) error {
	app, err := s.repo.FindByID(ctx, appID)
	if err != nil {
		return err
	}
	if app == nil {
		return domain.ErrAppNotFound
	}

	app.Status = status
	app.Metadata.UpdatedAt = time.Now()

	return s.repo.Save(ctx, app)
}

func (s *appServiceImpl) UpdateAppSpec(ctx context.Context, appID string, req ports.UpdateSpecReq) (*domain.Application, error) {
	// 1. Lấy Entity từ Database
	app, err := s.repo.FindByID(ctx, appID)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, domain.ErrAppNotFound
	}

	params := domain.UpdateAppParams{
		RepoURL:     req.RepoURL,
		Branch:      req.Branch,
		BuildMethod: req.BuildMethod,
		Replicas:    req.Replicas,
		Port:        req.Port,
		EnvVars:     req.EnvVars,
	}

	app.UpdateSpec(params)

	if err := s.repo.Save(ctx, app); err != nil {
		return nil, err
	}

	// 5. Kích hoạt vòng lặp điều hòa (Reconciliation)
	go s.trigger.TriggerReconcile(context.Background(), app.Metadata.ID)

	return app, nil
}
