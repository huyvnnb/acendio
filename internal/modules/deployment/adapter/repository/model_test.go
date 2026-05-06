package repository

import (
	"testing"
	"time"

	depDomain "github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkloadModelRoundTrip(t *testing.T) {
	now := time.Now()
	wl := &depDomain.Workload{
		Metadata:  shared.ObjectMeta{ID: "wl-1", CreatedAt: now, UpdatedAt: now},
		AppID:     "app-1",
		ReleaseID: "rel-1",
		Spec: depDomain.WorkloadSpec{
			ImageURI: "img:v1",
			Replicas: 2,
			Port:     8080,
			EnvVars:  map[string]string{"ENV": "prod"},
		},
		Status: depDomain.WorkloadStatus{Phase: "Running", ActiveReplicas: 2},
	}

	model, err := WorkloadToModel(wl)
	require.NoError(t, err)

	got, err := model.ToDomain()
	require.NoError(t, err)
	assert.Equal(t, "wl-1", got.Metadata.ID)
	assert.Equal(t, "app-1", got.AppID)
	assert.Equal(t, "rel-1", got.ReleaseID)
	assert.Equal(t, "img:v1", got.Spec.ImageURI)
	assert.Equal(t, "Running", got.Status.Phase)
}

func TestInstanceModelRoundTrip(t *testing.T) {
	now := time.Now()
	inst := &depDomain.Instance{
		Metadata:   shared.ObjectMeta{ID: "inst-1", CreatedAt: now, UpdatedAt: now},
		WorkloadID: "wl-1",
		AppID:      "app-1",
		ReleaseID:  "rel-1",
		IP:         "10.0.0.2",
		Port:       8080,
		State:      "running",
		Healthy:    true,
		StartedAt:  now,
	}

	model, err := InstanceToModel(inst)
	require.NoError(t, err)

	got, err := model.ToDomain()
	require.NoError(t, err)
	assert.Equal(t, "inst-1", got.Metadata.ID)
	assert.Equal(t, "wl-1", got.WorkloadID)
	assert.Equal(t, "10.0.0.2", got.IP)
	assert.Equal(t, "running", got.State)
}
