package repository

import (
	"encoding/json"
	"testing"
	"time"

	appDomain "github.com/huyvnnb/acendio/internal/modules/app/domain"
	sharedDomain "github.com/huyvnnb/acendio/internal/modules/shared/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromDomain_UsesTopLevelProjectID(t *testing.T) {
	now := time.Now()
	app := &appDomain.Application{
		Metadata: sharedDomain.ObjectMeta{
			ID:        "app-1",
			Name:      "my-app",
			CreatedAt: now,
			UpdatedAt: now,
			Labels: map[string]string{
				"team": "core",
			},
		},
		ProjectID: "proj-1",
		Spec: appDomain.AppSpec{
			RepoURL: "github.com/example/repo",
		},
		Status: appDomain.AppStatus{Phase: "Pending"},
	}

	model, err := FromDomain(app)
	require.NoError(t, err)

	assert.Equal(t, "proj-1", model.ProjectID)
	assert.Equal(t, "my-app", model.Name)
}

func TestToDomain_MapsProjectIDFromModel(t *testing.T) {
	now := time.Now()
	spec := appDomain.AppSpec{
		RepoURL:     "github.com/example/repo",
		Branch:      "main",
		BuildMethod: "cnb",
	}
	status := appDomain.AppStatus{Phase: "Outdated"}

	specBytes, err := jsonMarshal(spec)
	require.NoError(t, err)
	statusBytes, err := jsonMarshal(status)
	require.NoError(t, err)

	model := &AppModel{
		ID:         "app-1",
		ProjectID:  "proj-1",
		Name:       "my-app",
		Phase:      "Running",
		SpecJSON:   specBytes,
		StatusJSON: statusBytes,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	app, err := model.ToDomain()
	require.NoError(t, err)

	assert.Equal(t, "proj-1", app.ProjectID)
	assert.Equal(t, "Running", app.Status.Phase)
	assert.Equal(t, "github.com/example/repo", app.Spec.RepoURL)
}

func jsonMarshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}
