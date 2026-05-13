package service

import (
	"context"
	"fmt"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/routing/domain"
	"github.com/huyvnnb/acendio/internal/modules/routing/ports"
)

type routingServiceImpl struct {
	repo             ports.IngressRepository
	instanceProvider ports.InstanceProvider
	proxy            ports.ProxyManager
	autoTrigger      bool
}

func NewRoutingService(repo ports.IngressRepository, instanceProvider ports.InstanceProvider, proxy ports.ProxyManager, autoTrigger bool) ports.IngressService {
	return &routingServiceImpl{
		repo:             repo,
		instanceProvider: instanceProvider,
		proxy:            proxy,
		autoTrigger:      autoTrigger,
	}
}

// ApplyIngress implements [ports.IngressService].
func (r *routingServiceImpl) ApplyIngress(ctx context.Context, appID string, req ports.ApplyIngressRequest) error {
	ing, err := r.repo.FindByAppID(ctx, appID)

	if err != nil {
		return fmt.Errorf("failed to fetch ingress from repo: %w", err)
	}

	if ing == nil {
		ing, err = domain.NewIngress(appID, domain.ApplyIngressParams{
			Domains:    req.Domains,
			TargetPort: req.TargetPort,
		})
		if err != nil {
			return fmt.Errorf("failed to initialize new ingress: %w", err)
		}
	} else {
		ing.Spec.Domains = req.Domains
		ing.Spec.TargetPort = req.TargetPort
		ing.Metadata.UpdatedAt = time.Now()
	}

	ing.Status.Phase = "Pending"
	ing.Status.Message = "Configuration updated, synchronizing with proxy..."

	if err := r.repo.Save(ctx, ing); err != nil {
		return fmt.Errorf("failed to save ingress configuration: %w", err)
	}

	if !r.autoTrigger {
		return nil
	}
	return r.Sync(ctx, appID)
}

// GetIngressByApp implements [ports.IngressService].
func (r *routingServiceImpl) GetIngressByApp(ctx context.Context, appID string) (*domain.Ingress, error) {
	return r.repo.FindByAppID(ctx, appID)
}

// Sync implements [ports.IngressService].
func (r *routingServiceImpl) Sync(ctx context.Context, appID string) error {
	ingress, err := r.repo.FindByAppID(ctx, appID)
	if err != nil {
		return err
	}

	ips, err := r.instanceProvider.GetActiveIPs(ctx, appID)
	if err != nil {
		ingress.Status.Phase = "Error"
		ingress.Status.Message = fmt.Sprintf("Failed to get active IPs: %v", err)
		r.repo.Save(ctx, ingress)
		return err
	}

	if len(ips) == 0 {
		ingress.Status.Phase = "Pending"
		ingress.Status.Message = "No active containers"
		r.repo.Save(ctx, ingress)
		return r.proxy.Cleanup(ctx, appID)
	}

	if err := r.proxy.UpdateRouting(ctx, ingress, ips); err != nil {
		ingress.Status.Phase = "Error"
		ingress.Status.Message = fmt.Sprintf("Failed to update proxy: %v", err)
		r.repo.Save(ctx, ingress)
		return err
	}

	ingress.Status.Phase = "Ready"
	ingress.Status.Message = fmt.Sprintf("Synced with active IPs: %v", ips)
	ingress.Status.LastSync = time.Now()
	return r.repo.Save(ctx, ingress)
}

func (r *routingServiceImpl) DeleteIngress(ctx context.Context, appID string) error {
	if err := r.repo.DeleteByAppID(ctx, appID); err != nil {
		return err
	}
	return r.proxy.Cleanup(ctx, appID)
}
