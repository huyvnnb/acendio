package repository

import (
	"testing"
	"time"

	projectDomain "github.com/huyvnnb/acendio/internal/modules/project/domain"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
	"github.com/stretchr/testify/assert"
)

func TestFromDomain_MapsFields(t *testing.T) {
	now := time.Now()
	p := &projectDomain.Project{
		Metadata: shared.ObjectMeta{ID: "proj-1", CreatedAt: now, UpdatedAt: now},
		Spec: projectDomain.ProjectSpec{
			Name:        "Project A",
			Description: "Desc",
		},
		Status: projectDomain.ProjectStatus{
			Phase:   projectDomain.ProjectPhaseActive,
			Message: "ok",
		},
	}

	model := FromDomain(p)
	assert.Equal(t, "proj-1", model.ID)
	assert.Equal(t, "Project A", model.Name)
	assert.Equal(t, "Desc", model.Description)
	assert.Equal(t, projectDomain.ProjectPhaseActive, model.Phase)
	assert.Equal(t, "ok", model.Message)
}

func TestToDomain_MapsFields(t *testing.T) {
	now := time.Now()
	model := &ProjectModel{
		ID:          "proj-2",
		Name:        "Project B",
		Description: "Desc B",
		Phase:       projectDomain.ProjectPhasePending,
		Message:     "processing",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	p := ToDomain(model)
	assert.Equal(t, "proj-2", p.Metadata.ID)
	assert.Equal(t, "Project B", p.Spec.Name)
	assert.Equal(t, "Desc B", p.Spec.Description)
	assert.Equal(t, projectDomain.ProjectPhasePending, p.Status.Phase)
	assert.Equal(t, "processing", p.Status.Message)
}
