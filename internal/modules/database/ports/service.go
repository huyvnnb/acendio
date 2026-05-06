package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/database/domain"
)

type DatabaseService interface {
	Create(ctx context.Context, projectID string, params *domain.CreateDatabaseParams) (*domain.Database, error)
	GetByID(ctx context.Context, projectID string, id string) (*domain.Database, error)
	ListByProject(ctx context.Context, projectID string) ([]*domain.Database, error)
	UpdateManaged(ctx context.Context, projectID, id string, params domain.UpdateManagedDatabaseParams) error
	UpdateExternal(ctx context.Context, projectID, id string, params domain.UpdateExternalDatabaseParams) error
	Delete(ctx context.Context, projectID string, id string) error
}

