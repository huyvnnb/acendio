package domain

import (
	"time"

	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type Workload struct {
	Metadata shared.ObjectMeta

	AppID     string
	ReleaseID string

	Spec WorkloadSpec

	Status WorkloadStatus
}

type WorkloadSpec struct {
	ImageURI string
	Replicas int
	Port     int
	EnvVars  map[string]string
}

type WorkloadStatus struct {
	Phase           string // "Starting", "Running", "Degraded", "Stopped"
	ActiveReplicas  int
	LastReconcileAt time.Time
	Message         string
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
