package repository

import (
	"testing"
	"time"

	buildDomain "github.com/huyvnnb/acendio/internal/modules/build/domain"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromDomain_MapsReleaseFields(t *testing.T) {
	now := time.Now()
	rel := &buildDomain.Release{
		Metadata: shared.ObjectMeta{ID: "rel-1", CreatedAt: now, UpdatedAt: now, Labels: map[string]string{"k": "v"}},
		AppID:    "app-1",
		Version:  2,
		Spec: buildDomain.ReleaseSpec{
			GitCommit: "abc",
			GitBranch: "main",
			Builder:   "builder",
		},
		Status: buildDomain.ReleaseStatus{Phase: "Ready", ImageURI: "img:v1"},
	}

	model, err := FromDomain(rel)
	require.NoError(t, err)
	assert.Equal(t, "rel-1", model.ID)
	assert.Equal(t, "app-1", model.AppID)
	assert.Equal(t, 2, model.Version)
	assert.Equal(t, "Ready", model.Phase)
}

func TestToDomain_MapsReleaseFields(t *testing.T) {
	now := time.Now()
	rel, err := buildDomain.NewRelease(buildDomain.CreateReleaseParams{
		AppID:     "app-1",
		Version:   1,
		GitCommit: "abc",
		GitBranch: "main",
		Builder:   "builder",
	})
	require.NoError(t, err)
	rel.UpdateStatus("Ready", "img:v1", "logs", "")

	model, err := FromDomain(rel)
	require.NoError(t, err)
	model.CreatedAt = now
	model.UpdatedAt = now

	got, err := model.ToDomain()
	require.NoError(t, err)
	assert.Equal(t, model.ID, got.Metadata.ID)
	assert.Equal(t, "app-1", got.AppID)
	assert.Equal(t, 1, got.Version)
	assert.Equal(t, "Ready", got.Status.Phase)
	assert.Equal(t, "img:v1", got.Status.ImageURI)
}
