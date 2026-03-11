package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/deployment/domain"
)

type WorkloadRepository interface {
	Save(ctx context.Context, wl *domain.Workload) error
	FindByAppID(ctx context.Context, appID string) (*domain.Workload, error)

	SaveInstance(ctx context.Context, instance domain.Instance) error
	DeleteInstance(ctx context.Context, instanceID string) error
	ListInstances(ctx context.Context, workloadID string) ([]domain.Instance, error)
}
