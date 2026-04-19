package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/app/domain"
)

type AppRepository interface {
	Save(ctx context.Context, app *domain.Application) error
	FindByID(ctx context.Context, id string) (*domain.Application, error)
	FindAll(ctx context.Context, projectID string, page, pageSize int) ([]*domain.Application, int64, error)
	CountByProjectID(ctx context.Context, projectID string) (int64, error)
	Delete(ctx context.Context, id string) error
}
