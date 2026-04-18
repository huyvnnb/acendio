package domain

import (
	"time"

	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type Workload struct {
	Metadata shared.ObjectMeta `json:"metadata"`

	AppID     string `json:"app_id"`
	ReleaseID string `json:"release_id"`

	Spec WorkloadSpec `json:"spec"`

	Status WorkloadStatus `json:"status"`
}

type WorkloadSpec struct {
	ImageURI string            `json:"image_uri"`
	Replicas int               `json:"replicas"`
	Port     int               `json:"port"`
	EnvVars  map[string]string `json:"env_vars"`
}

type WorkloadStatus struct {
	Phase           string    `json:"phase"` // "Starting", "Running", "Degraded", "Stopped"
	ActiveReplicas  int       `json:"active_replicas"`
	LastReconcileAt time.Time `json:"last_reconcile_at"`
	Message         string    `json:"message"`
}

type Instance struct {
	Metadata   shared.ObjectMeta
	WorkloadID string `json:"workload_id"`
	AppID      string `json:"app_id"`
	ReleaseID  string `json:"release_id"`

	IP   string `json:"ip"`
	Port int    `json:"port"`

	State     string    `json:"state"` // running, exited, dead, restarting
	Healthy   bool      `json:"healthy"`
	StartedAt time.Time `json:"started_at"`
}
