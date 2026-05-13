package service

import (
	"context"
	"errors"
	"testing"

	routingDomain "github.com/huyvnnb/acendio/internal/modules/routing/domain"
	"github.com/huyvnnb/acendio/internal/modules/routing/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeIngressRepo struct {
	ingress    *routingDomain.Ingress
	findErr    error
	saveCalled bool
}

func (f *fakeIngressRepo) Save(_ context.Context, ingress *routingDomain.Ingress) error {
	f.ingress = ingress
	f.saveCalled = true
	return nil
}
func (f *fakeIngressRepo) FindByAppID(_ context.Context, _ string) (*routingDomain.Ingress, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	return f.ingress, nil
}
func (f *fakeIngressRepo) FindByDomain(_ context.Context, _ string) (*routingDomain.Ingress, error) {
	return nil, nil
}
func (f *fakeIngressRepo) DeleteByAppID(_ context.Context, _ string) error { return nil }

type fakeInstanceProvider struct {
	ips []string
	err error
}

func (f *fakeInstanceProvider) GetActiveIPs(_ context.Context, _ string) ([]string, error) {
	return f.ips, f.err
}

type fakeProxyManager struct {
	cleanupCalled bool
	updateCalled  bool
	updateErr     error
}

func (f *fakeProxyManager) UpdateRouting(_ context.Context, _ *routingDomain.Ingress, _ []string) error {
	f.updateCalled = true
	return f.updateErr
}
func (f *fakeProxyManager) Cleanup(_ context.Context, _ string) error {
	f.cleanupCalled = true
	return nil
}

func TestSync_NoActiveIPs_CleansProxy(t *testing.T) {
	ing, err := routingDomain.NewIngress("app-1", routingDomain.ApplyIngressParams{Domains: []string{"a.example.com"}, TargetPort: 8080})
	require.NoError(t, err)

	repo := &fakeIngressRepo{ingress: ing}
	proxy := &fakeProxyManager{}
	svc := NewRoutingService(repo, &fakeInstanceProvider{ips: []string{}}, proxy, false)

	err = svc.Sync(context.Background(), "app-1")
	require.NoError(t, err)
	assert.True(t, proxy.cleanupCalled)
	require.NotNil(t, repo.ingress)
	assert.Equal(t, "Pending", repo.ingress.Status.Phase)
}

func TestSync_UpdateRoutingError_SetsErrorStatus(t *testing.T) {
	ing, err := routingDomain.NewIngress("app-1", routingDomain.ApplyIngressParams{Domains: []string{"a.example.com"}, TargetPort: 8080})
	require.NoError(t, err)

	repo := &fakeIngressRepo{ingress: ing}
	proxy := &fakeProxyManager{updateErr: errors.New("proxy failed")}
	svc := NewRoutingService(repo, &fakeInstanceProvider{ips: []string{"10.0.0.1"}}, proxy, false)

	err = svc.Sync(context.Background(), "app-1")
	require.Error(t, err)
	assert.True(t, proxy.updateCalled)
	require.NotNil(t, repo.ingress)
	assert.Equal(t, "Error", repo.ingress.Status.Phase)
	assert.Contains(t, repo.ingress.Status.Message, "Failed to update proxy")
}

func TestApplyIngress_ExistingIngress_UpdatesSpec(t *testing.T) {
	ing, err := routingDomain.NewIngress("app-1", routingDomain.ApplyIngressParams{Domains: []string{"old.example.com"}, TargetPort: 8080})
	require.NoError(t, err)

	repo := &fakeIngressRepo{ingress: ing}
	proxy := &fakeProxyManager{}
	svc := NewRoutingService(repo, &fakeInstanceProvider{ips: []string{}}, proxy, false)

	err = svc.ApplyIngress(context.Background(), "app-1", ports.ApplyIngressRequest{Domains: []string{"new.example.com"}, TargetPort: 9090})
	require.NoError(t, err)
	require.NotNil(t, repo.ingress)
	assert.Equal(t, []string{"new.example.com"}, repo.ingress.Spec.Domains)
	assert.Equal(t, 9090, repo.ingress.Spec.TargetPort)
	assert.True(t, repo.saveCalled)
}
