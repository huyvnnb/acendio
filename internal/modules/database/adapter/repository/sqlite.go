package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/huyvnnb/acendio/internal/modules/database/domain"
	"github.com/huyvnnb/acendio/internal/modules/database/ports"
	"gorm.io/gorm"
)

type sqliteRepo struct {
	db *gorm.DB
}

func NewSQLiteRepository(db *gorm.DB) (ports.DatabaseRepository, error) {
	if err := db.AutoMigrate(&DatabaseModel{}); err != nil {
		log.Printf("database.repo.migrate error: %v", err)
		return nil, err
	}
	log.Print("database.repo.migrate success")
	return &sqliteRepo{db: db}, nil
}

// Create implements [ports.DatabaseRepository].
func (s *sqliteRepo) Create(ctx context.Context, db *domain.Database) error {
	model, err := FromDomain(db)
	if err != nil {
		log.Printf("database.repo.create map_error project_id=%s id=%s err=%v", db.ProjectID, db.Metadata.ID, err)
		return err
	}
	if err := s.db.WithContext(ctx).Create(model).Error; err != nil {
		log.Printf("database.repo.create error project_id=%s id=%s err=%v", db.ProjectID, db.Metadata.ID, err)
		return err
	}
	log.Printf("database.repo.create success project_id=%s id=%s", db.ProjectID, db.Metadata.ID)
	return nil
}

// Delete implements [ports.DatabaseRepository].
func (s *sqliteRepo) Delete(ctx context.Context, projectID string, id string) error {
	if err := s.db.WithContext(ctx).Delete(&DatabaseModel{}, "id = ? AND project_id = ?", id, projectID).Error; err != nil {
		log.Printf("database.repo.delete error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}
	log.Printf("database.repo.delete success project_id=%s id=%s", projectID, id)
	return nil
}

// GetByID implements [ports.DatabaseRepository].
func (s *sqliteRepo) GetByID(ctx context.Context, projectID string, id string) (*domain.Database, error) {
	var model DatabaseModel
	err := s.db.WithContext(ctx).Where("id = ? AND project_id = ?", id, projectID).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("database.repo.get not_found project_id=%s id=%s", projectID, id)
			return nil, domain.ErrDatabaseNotFound
		}
		log.Printf("database.repo.get error project_id=%s id=%s err=%v", projectID, id, err)
		return nil, err
	}
	return model.ToDomain()
}

// GetByName implements [ports.DatabaseRepository].
func (s *sqliteRepo) GetByName(ctx context.Context, projectID string, name string) (*domain.Database, error) {
	var model DatabaseModel
	err := s.db.WithContext(ctx).Where("name = ? AND project_id = ?", name, projectID).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("database.repo.get_by_name not_found project_id=%s name=%s", projectID, name)
			return nil, domain.ErrDatabaseNotFound
		}
		log.Printf("database.repo.get_by_name error project_id=%s name=%s err=%v", projectID, name, err)
		return nil, err
	}
	return model.ToDomain()
}

func (s *sqliteRepo) ListAll(ctx context.Context) ([]*domain.Database, error) {
	var models []DatabaseModel
	err := s.db.WithContext(ctx).Find(&models).Error
	if err != nil {
		log.Printf("database.repo.list_all error err=%v", err)
		return nil, err
	}
	databases := make([]*domain.Database, len(models))
	for i, model := range models {
		db, convErr := model.ToDomain()
		if convErr != nil {
			log.Printf("database.repo.list_all map_error err=%v", convErr)
			return nil, convErr
		}
		databases[i] = db
	}
	log.Printf("database.repo.list_all success count=%d", len(databases))
	return databases, nil
}

// ListByProject implements [ports.DatabaseRepository].
func (s *sqliteRepo) ListByProject(ctx context.Context, projectID string) ([]*domain.Database, error) {
	var models []DatabaseModel
	err := s.db.WithContext(ctx).Where("project_id = ?", projectID).Find(&models).Error
	if err != nil {
		log.Printf("database.repo.list_by_project error project_id=%s err=%v", projectID, err)
		return nil, err
	}
	databases := make([]*domain.Database, len(models))
	for i, model := range models {
		db, convErr := model.ToDomain()
		if convErr != nil {
			log.Printf("database.repo.list_by_project map_error project_id=%s err=%v", projectID, convErr)
			return nil, convErr
		}
		databases[i] = db
	}
	log.Printf("database.repo.list_by_project success project_id=%s count=%d", projectID, len(databases))
	return databases, nil
}

// Update implements [ports.DatabaseRepository].
func (s *sqliteRepo) Update(ctx context.Context, db *domain.Database) error {
	model, err := FromDomain(db)
	if err != nil {
		log.Printf("database.repo.update map_error project_id=%s id=%s err=%v", db.ProjectID, db.Metadata.ID, err)
		return err
	}
	if err := s.db.WithContext(ctx).Save(model).Error; err != nil {
		log.Printf("database.repo.update error project_id=%s id=%s err=%v", db.ProjectID, db.Metadata.ID, err)
		return err
	}
	log.Printf("database.repo.update success project_id=%s id=%s", db.ProjectID, db.Metadata.ID)
	return nil
}

func (s *sqliteRepo) UpdateStatus(ctx context.Context, projectID string, id string, status domain.DatabaseStatus) error {
	statusJSON, err := json.Marshal(status)
	if err != nil {
		log.Printf("database.repo.update_status marshal_error project_id=%s id=%s err=%v", projectID, id, err)
		return fmt.Errorf("failed to marshal status: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&DatabaseModel{}).
		Where("id = ? AND project_id = ?", id, projectID).
		Updates(map[string]interface{}{
			"phase":       string(status.Phase),
			"status_json": statusJSON,
		}).Error; err != nil {
		log.Printf("database.repo.update_status error project_id=%s id=%s err=%v", projectID, id, err)
		return err
	}
	log.Printf("database.repo.update_status success project_id=%s id=%s phase=%s", projectID, id, status.Phase)
	return nil
}
