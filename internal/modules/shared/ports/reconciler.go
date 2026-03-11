package ports

import "context"

type DeploymentTrigger interface {
	TriggerReconcile(ctx context.Context, appID string) error
}