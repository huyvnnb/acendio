package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	appDomain "github.com/huyvnnb/acendio/internal/modules/app/domain"
	buildDomain "github.com/huyvnnb/acendio/internal/modules/build/domain"
	depDomain "github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeDepReconciler struct{}

func (f *fakeDepReconciler) Reconcile(_ context.Context, _ *depDomain.Workload) (*depDomain.WorkloadStatus, error) {
	return &depDomain.WorkloadStatus{Phase: "Running", ActiveReplicas: 1}, nil
}

type fakeWorkloadRepo struct {
	mu        sync.Mutex
	wl        *depDomain.Workload
	findErr   error
	saveCount int
}

func (f *fakeWorkloadRepo) Save(_ context.Context, wl *depDomain.Workload) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.wl = wl
	f.saveCount++
	return nil
}
func (f *fakeWorkloadRepo) FindByAppID(_ context.Context, _ string) (*depDomain.Workload, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	if f.wl == nil {
		return nil, errors.New("not found")
	}
	return f.wl, nil
}
func (f *fakeWorkloadRepo) SaveInstance(_ context.Context, _ depDomain.Instance) error { return nil }
func (f *fakeWorkloadRepo) DeleteInstance(_ context.Context, _ string) error           { return nil }
func (f *fakeWorkloadRepo) ListInstances(_ context.Context, _ string) ([]depDomain.Instance, error) {
	return nil, nil
}

type fakeDepAppRepo struct {
	app *appDomain.Application
	err error
}

func (f *fakeDepAppRepo) Save(_ context.Context, _ *appDomain.Application) error { return nil }
func (f *fakeDepAppRepo) FindByID(_ context.Context, _ string) (*appDomain.Application, error) {
	return f.app, f.err
}
func (f *fakeDepAppRepo) FindAll(_ context.Context, _ string, _, _ int) ([]*appDomain.Application, int64, error) {
	return nil, 0, nil
}
func (f *fakeDepAppRepo) CountByProjectID(_ context.Context, _ string) (int64, error) { return 0, nil }
func (f *fakeDepAppRepo) Delete(_ context.Context, _ string) error                    { return nil }

type fakeReleaseRepo struct {
	release *buildDomain.Release
	byIDErr error
}

func (f *fakeReleaseRepo) Save(_ context.Context, _ *buildDomain.Release) error { return nil }
func (f *fakeReleaseRepo) FindByID(_ context.Context, _ string) (*buildDomain.Release, error) {
	return f.release, f.byIDErr
}
func (f *fakeReleaseRepo) FindLatestByAppID(_ context.Context, _ string) (*buildDomain.Release, error) {
	return f.release, nil
}

type fakeDriver struct {
	instances []depDomain.Instance
	err       error
}

func (f *fakeDriver) ListInstances(_ context.Context, _ string) ([]depDomain.Instance, error) {
	return f.instances, f.err
}
func (f *fakeDriver) CreateInstance(_ context.Context, _, _ string, _ depDomain.WorkloadSpec) (depDomain.Instance, error) {
	return depDomain.Instance{}, nil
}
func (f *fakeDriver) RemoveInstance(_ context.Context, _ string) error { return nil }

func TestTriggerReconcile_ReleaseNotReady(t *testing.T) {
	wlRepo := &fakeWorkloadRepo{}
	svc := NewDeploymentService(
		&fakeDepReconciler{},
		wlRepo,
		&fakeDepAppRepo{},
		&fakeReleaseRepo{release: &buildDomain.Release{Status: buildDomain.ReleaseStatus{Phase: "Building"}}},
		&fakeDriver{},
	)

	err := svc.TriggerReconcile(context.Background(), "app-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Release is not ready")
}

func TestGetActiveIPs_FiltersRunningInstances(t *testing.T) {
	svc := NewDeploymentService(
		&fakeDepReconciler{},
		&fakeWorkloadRepo{},
		&fakeDepAppRepo{},
		&fakeReleaseRepo{},
		&fakeDriver{instances: []depDomain.Instance{
			{IP: "10.0.0.1", State: "running"},
			{IP: "", State: "running"},
			{IP: "10.0.0.3", State: "exited"},
			{IP: "10.0.0.2", State: "running"},
		}},
	)

	ips, err := svc.GetActiveIPs(context.Background(), "app-1")
	require.NoError(t, err)
	assert.Equal(t, []string{"10.0.0.1", "10.0.0.2"}, ips)
}

func TestApplyDeployment_AppNotFound(t *testing.T) {
	svc := NewDeploymentService(
		&fakeDepReconciler{},
		&fakeWorkloadRepo{},
		&fakeDepAppRepo{err: errors.New("missing")},
		&fakeReleaseRepo{},
		&fakeDriver{},
	)

	err := svc.ApplyDeployment(context.Background(), "app-1", "rel-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Cannot found app")
}
