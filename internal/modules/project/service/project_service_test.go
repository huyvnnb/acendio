package service

import (
	"context"
	"errors"
	"testing"

	appDomain "github.com/huyvnnb/acendio/internal/modules/app/domain"
	projectDomain "github.com/huyvnnb/acendio/internal/modules/project/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeProjectRepo struct {
	project          *projectDomain.Project
	getByNameProject *projectDomain.Project
	getByNameErr     error
	getByIDErr       error
	createErr        error
	updateErr        error
	deleteErr        error
	createCalled     bool
	deleteCalled     bool
	updateCalled     bool
}

func (f *fakeProjectRepo) Create(_ context.Context, project *projectDomain.Project) error {
	f.createCalled = true
	f.project = project
	return f.createErr
}
func (f *fakeProjectRepo) GetByID(_ context.Context, _ string) (*projectDomain.Project, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	return f.project, nil
}
func (f *fakeProjectRepo) GetByName(_ context.Context, _ string) (*projectDomain.Project, error) {
	return f.getByNameProject, f.getByNameErr
}
func (f *fakeProjectRepo) List(_ context.Context, _, _ int64) ([]*projectDomain.Project, error) {
	return nil, nil
}
func (f *fakeProjectRepo) Update(_ context.Context, _ *projectDomain.Project) error {
	f.updateCalled = true
	return f.updateErr
}
func (f *fakeProjectRepo) Delete(_ context.Context, _ string) error {
	f.deleteCalled = true
	return f.deleteErr
}

type fakeAppRepo struct {
	count int64
	err   error
}

func (f *fakeAppRepo) Save(_ context.Context, _ *appDomain.Application) error { return nil }
func (f *fakeAppRepo) FindByID(_ context.Context, _ string) (*appDomain.Application, error) {
	return nil, nil
}
func (f *fakeAppRepo) FindAll(_ context.Context, _ string, _, _ int) ([]*appDomain.Application, int64, error) {
	return nil, 0, nil
}
func (f *fakeAppRepo) CountByProjectID(_ context.Context, _ string) (int64, error) {
	return f.count, f.err
}
func (f *fakeAppRepo) Delete(_ context.Context, _ string) error { return nil }

func TestCreateProject_NameAlreadyExists(t *testing.T) {
	repo := &fakeProjectRepo{getByNameProject: &projectDomain.Project{}}
	svc := NewProjectService(repo, &fakeAppRepo{})

	id, err := svc.CreateProject(context.Background(), "demo", "desc")
	require.Error(t, err)
	assert.ErrorIs(t, err, projectDomain.ErrProjectNameAlreadyExists)
	assert.Empty(t, id)
	assert.False(t, repo.createCalled)
}

func TestDeleteProject_HasApps(t *testing.T) {
	repo := &fakeProjectRepo{}
	svc := NewProjectService(repo, &fakeAppRepo{count: 2})

	err := svc.DeleteProject(context.Background(), "proj-1")
	require.Error(t, err)
	assert.ErrorIs(t, err, projectDomain.ErrProjectHasApps)
	assert.False(t, repo.deleteCalled)
}

func TestDeleteProject_NotFound(t *testing.T) {
	repo := &fakeProjectRepo{deleteErr: projectDomain.ErrProjectNotFound}
	svc := NewProjectService(repo, &fakeAppRepo{})

	err := svc.DeleteProject(context.Background(), "proj-1")
	require.Error(t, err)
	assert.ErrorIs(t, err, projectDomain.ErrProjectNotFound)
	assert.True(t, repo.deleteCalled)
}

func TestCreateProject_DatabaseErrorOnLookup(t *testing.T) {
	repo := &fakeProjectRepo{getByNameErr: errors.New("db down")}
	svc := NewProjectService(repo, &fakeAppRepo{})

	id, err := svc.CreateProject(context.Background(), "demo", "desc")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
	assert.Empty(t, id)
}
