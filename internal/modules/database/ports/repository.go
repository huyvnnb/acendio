package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/database/domain"
)

type DatabaseRepository interface {
	Create(ctx context.Context, db *domain.Database) error
	GetByID(ctx context.Context, projectID string, id string) (*domain.Database, error)
	GetByName(ctx context.Context, projectID, name string) (*domain.Database, error)
	ListAll(ctx context.Context) ([]*domain.Database, error)
	ListByProject(ctx context.Context, projectID string) ([]*domain.Database, error)
	Update(ctx context.Context, db *domain.Database) error
	UpdateStatus(ctx context.Context, projectID string, id string, status domain.DatabaseStatus) error
	Delete(ctx context.Context, projectID string, id string) error
}
