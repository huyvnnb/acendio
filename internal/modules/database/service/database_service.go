package service

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/huyvnnb/acendio/internal/modules/database/domain"
	"github.com/huyvnnb/acendio/internal/modules/database/ports"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type databaseServiceImpl struct {
	repo ports.DatabaseRepository
}

func NewDatabaseService(repo ports.DatabaseRepository) ports.DatabaseService {
	return &databaseServiceImpl{
		repo: repo,
	}
}

// Create implements [ports.DatabaseService].
func (s *databaseServiceImpl) Create(
	ctx context.Context,
	projectID string,
	params *domain.CreateDatabaseParams,
) (*domain.Database, error) {
	log.Printf("database.service.create start project_id=%s name=%s", projectID, paramsName(params))
	if strings.TrimSpace(projectID) == "" {
		log.Print("database.service.create missing_project_id")
		return nil, errors.New("project_id is required")
	}
	if params == nil {
		log.Print("database.service.create missing_params")
		return nil, errors.New("request params are required")
	}
	if strings.TrimSpace(params.Name) == "" {
		log.Print("database.service.create missing_name")
		return nil, errors.New("name is required")
	}
	if params.Engine != domain.Postgres && params.Engine != domain.MySQL && params.Engine != domain.Redis {
		log.Printf("database.service.create invalid_engine project_id=%s name=%s", projectID, params.Name)
		return nil, domain.ErrInvalidEngine
	}

	if _, err := s.repo.GetByName(ctx, projectID, params.Name); err == nil {
		log.Printf("database.service.create already_exists project_id=%s name=%s", projectID, params.Name)
		return nil, domain.ErrDatabaseAlreadyExists
	} else if !errors.Is(err, domain.ErrDatabaseNotFound) {
		log.Printf("database.service.create lookup_error project_id=%s name=%s err=%v", projectID, params.Name, err)
		return nil, err
	}

	now := time.Now()

	db := &domain.Database{
		Metadata: shared.ObjectMeta{
			ID:        uuid.New().String(),
			Name:      params.Name,
			CreatedAt: now,
			UpdatedAt: now,
		},
		ProjectID: projectID,
		Spec: domain.DatabaseSpec{
			Engine:  params.Engine,
			Version: params.Version,
		},
		Status: domain.DatabaseStatus{
			Phase: domain.DatabasePending,
		},
	}

	if params.Managed != nil {
		db.Spec.Managed = &domain.ManagedConfig{
			DatabaseName: params.Managed.DatabaseName,
			Auth: domain.DatabaseAuth{
				Username: params.Managed.Username,
				Password: params.Managed.Password,
			},
			Resources: domain.ResourceLimits{
				CPU:    params.Managed.CPU,
				Memory: params.Managed.Memory,
			},
			StorageSize: params.Managed.StorageSize,
		}
	}

	if params.External != nil {
		db.Spec.External = &domain.ExternalConfig{
			Host: params.External.Host,
			Port: params.External.Port,
			Auth: domain.DatabaseAuth{
				Username: params.External.Username,
				Password: params.External.Password,
			},
		}
	}

	if err := db.Validate(); err != nil {
		log.Printf("database.service.create validate_error project_id=%s name=%s err=%v", projectID, params.Name, err)
		return nil, err
	}

	if err := s.repo.Create(ctx, db); err != nil {
		log.Printf("database.service.create repo_error project_id=%s name=%s err=%v", projectID, params.Name, err)
		return nil, err
	}
	log.Printf("database.service.create success project_id=%s id=%s", projectID, db.Metadata.ID)

	return db, nil
}

// Delete implements [ports.DatabaseService].
func (s *databaseServiceImpl) Delete(ctx context.Context, projectID, id string) error {
	log.Printf("database.service.delete start project_id=%s id=%s", projectID, id)
	db, err := s.GetByID(ctx, projectID, id)
	if err != nil {
		log.Printf("database.service.delete get_error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}

	db.Status.Phase = domain.DatabaseDeleting
	db.Metadata.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, db); err != nil {
		log.Printf("database.service.delete repo_error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}
	log.Printf("database.service.delete marked project_id=%s id=%s", projectID, id)
	return nil
}

// GetByID implements [ports.DatabaseService].
func (d *databaseServiceImpl) GetByID(ctx context.Context, projectID string, id string) (*domain.Database, error) {
	log.Printf("database.service.get start project_id=%s id=%s", projectID, id)
	db, err := d.repo.GetByID(ctx, projectID, id)
	if err != nil {
		log.Printf("database.service.get repo_error project_id=%s id=%s err=%v", projectID, id, err)
		return nil, err
	}
	if db == nil {
		log.Printf("database.service.get not_found project_id=%s id=%s", projectID, id)
		return nil, domain.ErrDatabaseNotFound
	}

	return db, nil
}

// ListByProject implements [ports.DatabaseService].
func (d *databaseServiceImpl) ListByProject(ctx context.Context, projectID string) ([]*domain.Database, error) {
	log.Printf("database.service.list start project_id=%s", projectID)
	dbs, err := d.repo.ListByProject(ctx, projectID)
	if err != nil {
		log.Printf("database.service.list repo_error project_id=%s err=%v", projectID, err)
		return nil, err
	}
	log.Printf("database.service.list success project_id=%s count=%d", projectID, len(dbs))
	return dbs, nil
}

// UpdateExternal implements [ports.DatabaseService].
func (d *databaseServiceImpl) UpdateExternal(ctx context.Context, projectID string, id string, params domain.UpdateExternalDatabaseParams) error {
	log.Printf("database.service.update_external start project_id=%s id=%s", projectID, id)
	db, err := d.GetByID(ctx, projectID, id)
	if err != nil {
		log.Printf("database.service.update_external get_error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}

	if db.Spec.External == nil {
		log.Printf("database.service.update_external invalid_type project_id=%s id=%s", projectID, id)
		return domain.ErrInvalidDatabaseType
	}

	if params.Engine != nil {
		db.Spec.Engine = *params.Engine
	}

	if params.Version != nil {
		db.Spec.Version = *params.Version
	}

	if params.Host != nil {
		db.Spec.External.Host = *params.Host
	}

	if params.Port != nil {
		db.Spec.External.Port = *params.Port
	}

	if params.Username != nil {
		db.Spec.External.Auth.Username = *params.Username
	}

	if params.Password != nil {
		db.Spec.External.Auth.Password = *params.Password
	}

	if err := db.Validate(); err != nil {
		log.Printf("database.service.update_external validate_error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}
	db.Metadata.UpdatedAt = time.Now()
	if err := d.repo.Update(ctx, db); err != nil {
		log.Printf("database.service.update_external repo_error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}
	log.Printf("database.service.update_external success project_id=%s id=%s", projectID, id)
	return nil
}

// UpdateManaged implements [ports.DatabaseService].
func (d *databaseServiceImpl) UpdateManaged(
	ctx context.Context,
	projectID string,
	id string,
	params domain.UpdateManagedDatabaseParams,
) error {
	log.Printf("database.service.update_managed start project_id=%s id=%s", projectID, id)
	db, err := d.GetByID(ctx, projectID, id)
	if err != nil {
		log.Printf("database.service.update_managed get_error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}

	if db.Spec.Managed == nil {
		log.Printf("database.service.update_managed invalid_type project_id=%s id=%s", projectID, id)
		return domain.ErrInvalidDatabaseType
	}

	if params.Engine != nil {
		db.Spec.Engine = *params.Engine
	}

	if params.Version != nil {
		db.Spec.Version = *params.Version
	}

	// Resource config
	if params.CPU != nil {
		db.Spec.Managed.Resources.CPU = *params.CPU
	}

	if params.Memory != nil {
		db.Spec.Managed.Resources.Memory = *params.Memory
	}

	if params.StorageSize != nil {
		db.Spec.Managed.StorageSize = *params.StorageSize
	}

	// Auth
	if params.Password != nil {
		db.Spec.Managed.Auth.Password = *params.Password
	}

	if err := db.Validate(); err != nil {
		log.Printf("database.service.update_managed validate_error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}
	db.Metadata.UpdatedAt = time.Now()
	if err := d.repo.Update(ctx, db); err != nil {
		log.Printf("database.service.update_managed repo_error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}
	log.Printf("database.service.update_managed success project_id=%s id=%s", projectID, id)
	return nil
}

func paramsName(params *domain.CreateDatabaseParams) string {
	if params == nil {
		return ""
	}
	return params.Name
}
