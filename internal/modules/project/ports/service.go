package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/project/domain"
)

type ProjectService interface {
	// CreateProject creates a new project with the given name and description.
	CreateProject(ctx context.Context, name, description string) (string, error)

	// GetProject retrieves a project by its ID.
	GetProject(ctx context.Context, projectID string) (*domain.Project, error)

	// ListProjects lists all projects.
	ListProjects(ctx context.Context, page, pageSize int64) ([]*domain.Project, error)

	// UpdateProject updates the name and description of a project.
	UpdateProject(ctx context.Context, projectID, name, description string) error

	// DeleteProject deletes a project by its ID.
	DeleteProject(ctx context.Context, projectID string) error
}