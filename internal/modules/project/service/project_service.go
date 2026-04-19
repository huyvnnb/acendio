package service

import (
	"context"
	"errors"
	"fmt"

	appPorts "github.com/huyvnnb/acendio/internal/modules/app/ports"
	"github.com/huyvnnb/acendio/internal/modules/project/domain"
	"github.com/huyvnnb/acendio/internal/modules/project/ports"
)

type projectServiceImpl struct {
	repo    ports.ProjectRepository
	appRepo appPorts.AppRepository
}

func NewProjectService(repo ports.ProjectRepository, appRepo appPorts.AppRepository) ports.ProjectService {
	return &projectServiceImpl{
		repo:    repo,
		appRepo: appRepo,
	}
}

// CreateProject implements [ports.ProjectService].
func (p *projectServiceImpl) CreateProject(ctx context.Context, name string, description string) (string, error) {
	project, err := p.repo.GetByName(ctx, name)
	if err != nil && !errors.Is(err, domain.ErrProjectNotFound) {
		return "", fmt.Errorf("database error: %w", err)
	}

	if project != nil {
		return "", domain.ErrProjectNameAlreadyExists
	}

	newProject, err := domain.NewProject(name, description)
	if err != nil {
		return "", fmt.Errorf("failed to create project domain object: %w", err)
	}

	if err := p.repo.Create(ctx, newProject); err != nil {
		if errors.Is(err, domain.ErrProjectNameAlreadyExists) {
			return "", err
		}
		return "", fmt.Errorf("failed to create project: %w", err)
	}

	return newProject.Metadata.ID, nil
}

// DeleteProject implements [ports.ProjectService].
func (p *projectServiceImpl) DeleteProject(ctx context.Context, projectID string) error {
	appCount, err := p.appRepo.CountByProjectID(ctx, projectID)
	if err != nil {
		return fmt.Errorf("failed to check project apps: %w", err)
	}
	if appCount > 0 {
		return domain.ErrProjectHasApps
	}

	if err := p.repo.Delete(ctx, projectID); err != nil {
		if errors.Is(err, domain.ErrProjectNotFound) {
			return err
		}
		return fmt.Errorf("failed to delete project: %w", err)
	}
	return nil
}

// GetProject implements [ports.ProjectService].
func (p *projectServiceImpl) GetProject(ctx context.Context, projectID string) (*domain.Project, error) {
	project, err := p.repo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, domain.ErrProjectNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	return project, nil
}

// ListProjects implements [ports.ProjectService].
func (p *projectServiceImpl) ListProjects(ctx context.Context, page, pageSize int64) ([]*domain.Project, error) {
	projects, err := p.repo.List(ctx, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}
	return projects, nil
}

// UpdateProject implements [ports.ProjectService].
func (p *projectServiceImpl) UpdateProject(ctx context.Context, projectID string, name string, description string) error {
	project, err := p.repo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, domain.ErrProjectNotFound) {
			return err
		}
		return fmt.Errorf("failed to get project: %w", err)
	}

	if err := project.UpdateSpec(domain.UpdateProjectParams{
		Name:        &name,
		Description: &description,
	}); err != nil {
		return err
	}

	if err := p.repo.Update(ctx, project); err != nil {
		if errors.Is(err, domain.ErrProjectNameAlreadyExists) || errors.Is(err, domain.ErrProjectNotFound) {
			return err
		}
		return fmt.Errorf("failed to update project: %w", err)
	}
	return nil
}
