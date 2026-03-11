package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/build/domain"
)

type ReleaseRepository interface {
	Save(ctx context.Context, release *domain.Release) error
	FindByID(ctx context.Context, id string) (*domain.Release, error)
	FindLatestByAppID(ctx context.Context, appID string) (*domain.Release, error)
}
