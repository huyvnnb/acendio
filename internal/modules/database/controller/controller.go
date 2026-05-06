package controller

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/database/domain"
	"github.com/huyvnnb/acendio/internal/modules/database/ports"
)

type Reconciler interface {
	Start(ctx context.Context)
	Reconcile(ctx context.Context) error
}

type dbController struct {
	repo     ports.DatabaseRepository
	driver   ports.Driver
	interval time.Duration
}

// Start implements [controller.Controller].
func (d *dbController) Start(ctx context.Context) {
	if d.interval <= 0 {
		log.Println("Reconciler disabled")
		return
	}

	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()

	log.Println("Reconciler started")

	for {
		select {
		case <-ticker.C:
			if err := d.reconcile(ctx); err != nil {
				log.Printf("Reconciler tick failed: %v", err)
			}
		case <-ctx.Done():
			log.Println("Reconciler stopped")
			return
		}
	}
}

func (d *dbController) Reconcile(ctx context.Context) error {
	return d.reconcile(ctx)
}

func (d *dbController) reconcile(ctx context.Context) error {
	databases, err := d.repo.ListAll(ctx)
	if err != nil {
		log.Printf("Failed to list databases: %v", err)
		return err
	}
	if len(databases) == 0 {
		log.Print("Reconciler tick: no databases")
		return nil
	}
	log.Printf("Reconciler tick: databases=%d", len(databases))

	for _, db := range databases {
		// 2. Điều phối dựa trên trạng thái (Phase)
		switch db.Status.Phase {
		case domain.DatabasePending, domain.DatabaseProvisioning:
			d.handleProvision(ctx, db)
		case domain.DatabaseDeleting:
			d.handleDeletion(ctx, db)
		case domain.DatabaseRunning:
			// Có thể check-health định kỳ ở đây
		}
	}

	return nil
}

func (d *dbController) handleProvision(ctx context.Context, db *domain.Database) {
	log.Printf("Provisioning database %s...", db.Metadata.Name)

	// Cập nhật trạng thái sang Provisioning để tránh các vòng lặp khác nhảy vào
	err := d.repo.UpdateStatus(ctx, db.ProjectID, db.Metadata.ID, domain.DatabaseStatus{Phase: domain.DatabaseProvisioning})
	if err != nil {
		log.Printf("Failed to update database status %s: %v", db.Metadata.ID, err)
		return
	}

	result, err := d.driver.Provision(ctx, db)
	if err != nil {
		log.Printf("Failed to provision %s: %v", db.Metadata.ID, err)
		err := d.repo.UpdateStatus(ctx, db.ProjectID, db.Metadata.ID, domain.DatabaseStatus{
			Phase:   domain.DatabaseFailed,
			Message: err.Error(),
		})
		if err != nil {
			log.Printf("Failed to update database status %s: %v", db.Metadata.ID, err)
		}
		return
	}

	newStatus := domain.DatabaseStatus{
		Phase:   domain.DatabaseRunning,
		Message: "Database provisioned successfully",
	}

	if result != nil {
		newStatus.InternalIP = result.InternalIP
		newStatus.Endpoint = fmt.Sprintf("%s:%d", result.InternalIP, result.Port)
	}

	if err := d.repo.UpdateStatus(ctx, db.ProjectID, db.Metadata.ID, newStatus); err != nil {
		log.Printf("Failed to update database %s after provisioning: %v", db.Metadata.ID, err)
		return
	}

	log.Printf("Database %s provisioned successfully at %s", db.Metadata.Name, db.Status.Endpoint)
}

func (d *dbController) handleDeletion(ctx context.Context, db *domain.Database) {
	log.Printf("Decommissioning database %s...", db.Metadata.Name)

	err := d.driver.Decommission(ctx, db)
	if err != nil {
		log.Printf("Failed to decommission %s: %v", db.Metadata.ID, err)
		return
	}

	err = d.repo.Delete(ctx, db.ProjectID, db.Metadata.ID)
	if err != nil {
		log.Printf("Failed to delete database record %s: %v", db.Metadata.ID, err)
		return
	}

	log.Printf("Database %s decommissioned and deleted successfully", db.Metadata.Name)
}

func NewDatabaseController(repo ports.DatabaseRepository, driver ports.Driver, interval time.Duration) Reconciler {
	return &dbController{
		repo:     repo,
		driver:   driver,
		interval: interval * time.Second,
	}
}
