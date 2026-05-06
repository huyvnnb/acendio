package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProject_ValidInput(t *testing.T) {
	p, err := NewProject("  Demo Project  ", "  Sample desc  ")
	require.NoError(t, err)
	require.NotNil(t, p)

	assert.Equal(t, "Demo Project", p.Spec.Name)
	assert.Equal(t, "Sample desc", p.Spec.Description)
	assert.Equal(t, ProjectPhaseActive, p.Status.Phase)
	assert.NotEmpty(t, p.Metadata.ID)
	assert.True(t, strings.HasPrefix(p.Metadata.ID, "demo-project-"))
}

func TestUpdateSpec_UpdatesTimestampAndFields(t *testing.T) {
	p, err := NewProject("demo", "old")
	require.NoError(t, err)

	oldUpdatedAt := p.Metadata.UpdatedAt
	time.Sleep(1 * time.Millisecond)

	name := "New Name"
	desc := "New Desc"
	err = p.UpdateSpec(UpdateProjectParams{Name: &name, Description: &desc})
	require.NoError(t, err)

	assert.Equal(t, "New Name", p.Spec.Name)
	assert.Equal(t, "New Desc", p.Spec.Description)
	assert.True(t, p.Metadata.UpdatedAt.After(oldUpdatedAt))
}

func TestUpdateSpec_InvalidName(t *testing.T) {
	p, err := NewProject("demo", "old")
	require.NoError(t, err)

	name := "   "
	err = p.UpdateSpec(UpdateProjectParams{Name: &name})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrProjectNameEmpty)
}
