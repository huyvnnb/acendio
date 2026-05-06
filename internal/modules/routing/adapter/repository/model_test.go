package repository

import (
	"testing"
	"time"

	routingDomain "github.com/huyvnnb/acendio/internal/modules/routing/domain"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIngressToModel_SetsPrimaryDomain(t *testing.T) {
	now := time.Now()
	ing := &routingDomain.Ingress{
		Metadata: shared.ObjectMeta{ID: "ing-1", CreatedAt: now, UpdatedAt: now},
		AppID:    "app-1",
		Spec: routingDomain.IngressSpec{
			Domains:    []string{"  example.com  ", "api.example.com"},
			TargetPort: 8080,
		},
		Status: routingDomain.IngressStatus{Phase: "Pending"},
	}

	model, err := IngressToModel(ing)
	require.NoError(t, err)
	assert.Equal(t, "example.com", model.PrimaryDomain)
	assert.Equal(t, "app-1", model.AppID)
}

func TestIngressModelToDomain_MapsFields(t *testing.T) {
	now := time.Now()
	ing, err := routingDomain.NewIngress("app-2", routingDomain.ApplyIngressParams{Domains: []string{"svc.example.com"}, TargetPort: 8080})
	require.NoError(t, err)
	model, err := IngressToModel(ing)
	require.NoError(t, err)
	model.CreatedAt = now
	model.UpdatedAt = now

	got, err := model.ToDomain()
	require.NoError(t, err)
	assert.Equal(t, model.ID, got.Metadata.ID)
	assert.Equal(t, "app-2", got.AppID)
	assert.Equal(t, 8080, got.Spec.TargetPort)
	assert.Equal(t, "svc.example.com", got.Spec.Domains[0])
}
