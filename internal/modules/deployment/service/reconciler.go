package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	"github.com/huyvnnb/acendio/internal/modules/deployment/ports"
)

type workloadReconciler struct {
	driver ports.ContainerDriver
	repo ports.WorkloadRepository
}

func NewReconciler(driver ports.ContainerDriver, repo ports.WorkloadRepository) domain.Reconciler {
	return &workloadReconciler{driver: driver, repo: repo} 
}

func (r *workloadReconciler) Reconcile(ctx context.Context, wl *domain.Workload) (*domain.WorkloadStatus, error) {
	log.Printf("[Reconciler] Starting reconcile for application: %s, Image: %s", wl.AppID, wl.Spec.ImageURI)
	
	instances, err := r.driver.ListInstances(ctx, wl.AppID)

	if err != nil {
		return nil, fmt.Errorf("Failed to list instance: %w", err)
	}

	log.Printf("[Reconciler] Found %d instance", len(instances))

	var validInstances []domain.Instance
	var staleInstances []domain.Instance

	for _, inst := range instances {
		if inst.Metadata.Labels["acendio.release_id"] == wl.ReleaseID && inst.State == "running" {
			validInstances = append(validInstances, inst)
		} else {
			staleInstances = append(staleInstances, inst)
		}
	}

	for _, inst := range staleInstances {
		log.Printf("[Reconciler] Removing instance: %s", inst.Metadata.ID)
		r.driver.RemoveInstance(ctx, inst.Metadata.ID)
	}

	currentCount := len(validInstances)
	diff := wl.Spec.Replicas - currentCount

	if diff > 0 {
		log.Printf("[Reconciler] Need more %d instance(s), creating...", diff)
		for i := 0; i < diff; i++ {
			newInst, err := r.driver.CreateInstance(ctx, wl.AppID, wl.ReleaseID, wl.Spec)
			if err != nil {
				return nil, fmt.Errorf("Fail to create new instance: %w", err)
			}
			validInstances = append(validInstances, newInst)
		}
	} else if diff < 0 {
		toRemove := -diff
		log.Printf("[Reconciler] Redundant %d instance(s), removing...", toRemove)
		for i := 0; i < toRemove; i++ {
			inst := validInstances[len(validInstances)-1-i]
			r.driver.RemoveInstance(ctx, inst.Metadata.ID)
		}
		currentCount = wl.Spec.Replicas
	} else {
		log.Printf("[Reconciler] Number of instance running is equal to Spec (%d)", wl.Spec.Replicas)
	}

	finalInstances, err := r.driver.ListInstances(ctx, wl.AppID)
	if err != nil {
		return nil, fmt.Errorf("failed to list instances after reconciliation: %w", err)
	}

	log.Printf("[Reconciler] Final instance count: %d", len(finalInstances))
	for _, inst := range finalInstances {
		log.Printf("[Reconciler] Instance ID: %s, State: %s, ReleaseID: %s\n", inst.Metadata.ID, inst.State, inst.ReleaseID)
	}

	activeCount := 0
	for _, inst := range finalInstances {
		if inst.ReleaseID == wl.ReleaseID && inst.State == "running" {
			activeCount++
		}
	}

	newStatus := domain.WorkloadStatus{
		ActiveReplicas:  activeCount,
		LastReconcileAt: time.Now(),
	}

	// 3. Xác định Phase dựa trên kết quả thực tế
	if activeCount == wl.Spec.Replicas && wl.Spec.Replicas > 0 {
		newStatus.Phase = "Running"
		newStatus.Message = "All replicas are healthy and running"
	} else if activeCount > 0 {
		newStatus.Phase = "Degraded"
		newStatus.Message = fmt.Sprintf("Running %d/%d replicas", activeCount, wl.Spec.Replicas)
	} else if wl.Spec.Replicas == 0 {
		newStatus.Phase = "Stopped"
		newStatus.Message = "Workload scaled to zero"
	} else {
		newStatus.Phase = "Starting"
		newStatus.Message = "Waiting for containers to start"
	}

	log.Printf("[Reconciler] Final Status: %s (%d/%d)", newStatus.Phase, activeCount, wl.Spec.Replicas)

	return &newStatus, nil
}