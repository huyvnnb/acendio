package service

import (
	"context"
	"testing"

	appDomain "github.com/huyvnnb/acendio/internal/modules/app/domain"
	"github.com/huyvnnb/acendio/internal/modules/app/ports"
	projectDomain "github.com/huyvnnb/acendio/internal/modules/project/domain"
	sharedDomain "github.com/huyvnnb/acendio/internal/modules/shared/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAppRepo struct {
	app          *appDomain.Application
	findErr      error
	saveCalled   bool
	deleteCalled bool
	savedApp     *appDomain.Application
}

func (f *fakeAppRepo) Save(_ context.Context, app *appDomain.Application) error {
	f.saveCalled = true
	f.savedApp = app
	return nil
}

func (f *fakeAppRepo) FindByID(_ context.Context, _ string) (*appDomain.Application, error) {
	return f.app, f.findErr
}

func (f *fakeAppRepo) FindAll(_ context.Context, _ string, _, _ int) ([]*appDomain.Application, int64, error) {
	return nil, 0, nil
}

func (f *fakeAppRepo) CountByProjectID(_ context.Context, _ string) (int64, error) {
	return 0, nil
}

func (f *fakeAppRepo) Delete(_ context.Context, _ string) error {
	f.deleteCalled = true
	return nil
}

type fakeProjectRepo struct {
	getByIDErr error
}

func (f *fakeProjectRepo) Create(_ context.Context, _ *projectDomain.Project) error { return nil }
func (f *fakeProjectRepo) GetByID(_ context.Context, _ string) (*projectDomain.Project, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	return &projectDomain.Project{}, nil
}
func (f *fakeProjectRepo) GetByName(_ context.Context, _ string) (*projectDomain.Project, error) {
	return nil, nil
}
func (f *fakeProjectRepo) List(_ context.Context, _, _ int64) ([]*projectDomain.Project, error) {
	return nil, nil
}
func (f *fakeProjectRepo) Update(_ context.Context, _ *projectDomain.Project) error { return nil }
func (f *fakeProjectRepo) Delete(_ context.Context, _ string) error                 { return nil }

type fakeTrigger struct{}

func (f *fakeTrigger) TriggerReconcile(_ context.Context, _ string) error { return nil }

func TestGetAppByID_ProjectMismatch_ReturnsNotFound(t *testing.T) {
	repo := &fakeAppRepo{app: &appDomain.Application{ProjectID: "proj-1"}}
	svc := NewAppService(repo, &fakeProjectRepo{}, &fakeTrigger{}, false)

	app, err := svc.GetAppByID(context.Background(), "proj-2", "app-1")
	require.Error(t, err)
	assert.ErrorIs(t, err, appDomain.ErrAppNotFound)
	assert.Nil(t, app)
}

func TestUpdateAppSpec_ProjectMismatch_DoesNotSave(t *testing.T) {
	repo := &fakeAppRepo{app: &appDomain.Application{ProjectID: "proj-1"}}
	svc := NewAppService(repo, &fakeProjectRepo{}, &fakeTrigger{}, false)

	updated, err := svc.UpdateAppSpec(context.Background(), "proj-2", "app-1", ports.UpdateSpecReq{})
	require.Error(t, err)
	assert.ErrorIs(t, err, appDomain.ErrAppNotFound)
	assert.Nil(t, updated)
	assert.False(t, repo.saveCalled)
}

func TestDeleteApp_ProjectMismatch_DoesNotDelete(t *testing.T) {
	repo := &fakeAppRepo{app: &appDomain.Application{ProjectID: "proj-1"}}
	svc := NewAppService(repo, &fakeProjectRepo{}, &fakeTrigger{}, false)

	err := svc.DeleteApp(context.Background(), "proj-2", "app-1")
	require.Error(t, err)
	assert.ErrorIs(t, err, appDomain.ErrAppNotFound)
	assert.False(t, repo.deleteCalled)
}

func TestCreateApp_SetsTopLevelProjectID(t *testing.T) {
	repo := &fakeAppRepo{}
	svc := NewAppService(repo, &fakeProjectRepo{}, &fakeTrigger{}, false)

	app, err := svc.CreateApp(context.Background(), ports.CreateAppReq{
		ProjectID: "proj-1",
		Name:      "my-app",
		RepoURL:   "github.com/example/repo",
	})
	require.NoError(t, err)
	require.NotNil(t, app)
	assert.Equal(t, "proj-1", app.ProjectID)
	require.True(t, repo.saveCalled)
	require.NotNil(t, repo.savedApp)
	assert.Equal(t, "proj-1", repo.savedApp.ProjectID)
	assert.Equal(t, "Pending", app.Status.Phase)
}

func TestCreateApp_ProjectNotFound_ReturnsError(t *testing.T) {
	repo := &fakeAppRepo{}
	svc := NewAppService(repo, &fakeProjectRepo{getByIDErr: projectDomain.ErrProjectNotFound}, &fakeTrigger{}, false)

	app, err := svc.CreateApp(context.Background(), ports.CreateAppReq{
		ProjectID: "missing",
		Name:      "my-app",
		RepoURL:   "github.com/example/repo",
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, projectDomain.ErrProjectNotFound)
	assert.Nil(t, app)
	assert.False(t, repo.saveCalled)
}

func TestUpdateAppStatus_UsesTopLevelProjectID(t *testing.T) {
	repo := &fakeAppRepo{app: &appDomain.Application{
		Metadata:  sharedDomain.ObjectMeta{ID: "app-1"},
		ProjectID: "proj-1",
		Status:    appDomain.AppStatus{Phase: "Pending"},
	}}
	svc := NewAppService(repo, &fakeProjectRepo{}, &fakeTrigger{}, false)

	err := svc.UpdateAppStatus(context.Background(), "proj-1", "app-1", appDomain.AppStatus{Phase: "Running"})
	require.NoError(t, err)
	assert.True(t, repo.saveCalled)
	require.NotNil(t, repo.savedApp)
	assert.Equal(t, "Running", repo.savedApp.Status.Phase)
}
