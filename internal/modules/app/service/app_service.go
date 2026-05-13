package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/app/domain"
	"github.com/huyvnnb/acendio/internal/modules/app/ports"
	projectDomain "github.com/huyvnnb/acendio/internal/modules/project/domain"
	projectPorts "github.com/huyvnnb/acendio/internal/modules/project/ports"
	projPorts "github.com/huyvnnb/acendio/internal/modules/shared/ports"
)

type appServiceImpl struct {
	repo        ports.AppRepository
	projectRepo projectPorts.ProjectRepository
	trigger     projPorts.DeploymentTrigger
	autoTrigger bool
}

func NewAppService(repo ports.AppRepository, projectRepo projectPorts.ProjectRepository, trigger projPorts.DeploymentTrigger, autoTrigger bool) ports.AppService {
	return &appServiceImpl{
		repo:        repo,
		projectRepo: projectRepo,
		trigger:     trigger,
		autoTrigger: autoTrigger,
	}
}

func (s *appServiceImpl) CreateApp(ctx context.Context, req ports.CreateAppReq) (*domain.Application, error) {
	if strings.TrimSpace(req.ProjectID) == "" {
		return nil, errors.New("project_id is required")
	}
	if req.Name == "" {
		return nil, errors.New("app name is required")
	}

	if _, err := s.projectRepo.GetByID(ctx, req.ProjectID); err != nil {
		if errors.Is(err, projectDomain.ErrProjectNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to verify project: %w", err)
	}

	params := domain.CreateAppParams{
		ProjectID:   req.ProjectID,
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

	if s.autoTrigger {
		go s.trigger.TriggerReconcile(context.Background(), app.Metadata.ID)
	}

	return app, nil
}

func (s *appServiceImpl) GetAppByID(ctx context.Context, projectID string, appID string) (*domain.Application, error) {
	app, err := s.repo.FindByID(ctx, appID)
	if err != nil {
		return nil, err
	}

	if app == nil {
		return nil, domain.ErrAppNotFound
	}
	if app.ProjectID != projectID {
		return nil, domain.ErrAppNotFound
	}

	return app, nil

}

func (s *appServiceImpl) ListApps(ctx context.Context, projectID string, page, pageSize int) ([]*domain.Application, int64, error) {
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		if errors.Is(err, projectDomain.ErrProjectNotFound) {
			return nil, 0, err
		}
		return nil, 0, fmt.Errorf("failed to verify project: %w", err)
	}

	apps, total, err := s.repo.FindAll(ctx, projectID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return apps, total, nil
}

func (s *appServiceImpl) UpdateAppStatus(ctx context.Context, projectID string, appID string, status domain.AppStatus) error {
	app, err := s.repo.FindByID(ctx, appID)
	if err != nil {
		return err
	}
	if app == nil {
		return domain.ErrAppNotFound
	}
	if app.ProjectID != projectID {
		return domain.ErrAppNotFound
	}

	app.Status = status
	app.Metadata.UpdatedAt = time.Now()

	return s.repo.Save(ctx, app)
}

func (s *appServiceImpl) UpdateAppSpec(ctx context.Context, projectID string, appID string, req ports.UpdateSpecReq) (*domain.Application, error) {
	// 1. Lấy Entity từ Database
	app, err := s.repo.FindByID(ctx, appID)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, domain.ErrAppNotFound
	}
	if app.ProjectID != projectID {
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
	if s.autoTrigger {
		go s.trigger.TriggerReconcile(context.Background(), app.Metadata.ID)
	}

	return app, nil
}

func (s *appServiceImpl) DeleteApp(ctx context.Context, projectID string, appID string) error {
	app, err := s.repo.FindByID(ctx, appID)
	if err != nil {
		return err
	}
	if app == nil {
		return domain.ErrAppNotFound
	}
	if app.ProjectID != projectID {
		return domain.ErrAppNotFound
	}

	return s.repo.Delete(ctx, appID)
}
