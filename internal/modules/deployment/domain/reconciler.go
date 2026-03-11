package domain

import (
	"context"
)

type Reconciler interface {
    Reconcile(ctx context.Context, wl *Workload) (*WorkloadStatus, error)
}
