package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/routing/domain"
)

type IngressRepository interface {
	Save(ctx context.Context, ingress *domain.Ingress) error
	FindByAppID(ctx context.Context, appID string) (*domain.Ingress, error)
}