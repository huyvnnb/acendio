package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/database/domain"
)

type ProvisionResult struct {
    InternalIP string
    Port       int
}

type Driver interface {
	Provision(ctx context.Context, db *domain.Database) (*ProvisionResult, error)
	Decommission(ctx context.Context, db *domain.Database) error
}
