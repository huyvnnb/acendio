package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/huyvnnb/acendio/internal/modules/project/domain"
	"github.com/huyvnnb/acendio/internal/modules/project/ports"
	"gorm.io/gorm"
)

type sqliteRepo struct {
	db *gorm.DB
}

func NewSQLiteRepository(db *gorm.DB) (ports.ProjectRepository, error) {
	if err := db.AutoMigrate(&ProjectModel{}); err != nil {
		return nil, err
	}
	return &sqliteRepo{db: db}, nil
}

// Create implements [ports.ProjectRepository].
func (s *sqliteRepo) Create(ctx context.Context, project *domain.Project) error {
	model := FromDomain(project)
	if err := s.db.WithContext(ctx).Create(model).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domain.ErrProjectNameAlreadyExists
		}
		return err
	}
	return nil
}

// Delete implements [ports.ProjectRepository].
func (s *sqliteRepo) Delete(ctx context.Context, id string) error {
	model := &ProjectModel{}
	if err := s.db.WithContext(ctx).First(model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrProjectNotFound
		}
		return err
	}
	if err := s.db.WithContext(ctx).Delete(model).Error; err != nil {
		return err
	}
	return nil
}

// GetByID implements [ports.ProjectRepository].
func (s *sqliteRepo) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	model := &ProjectModel{}
	if err := s.db.WithContext(ctx).First(model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProjectNotFound
		}
		return nil, err
	}
	return ToDomain(model), nil
}

// GetByName implements [ports.ProjectRepository].
func (s *sqliteRepo) GetByName(ctx context.Context, name string) (*domain.Project, error) {
	model := &ProjectModel{}
	if err := s.db.WithContext(ctx).Where("name = ?", name).First(model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProjectNotFound
		}
		return nil, err
	}
	return ToDomain(model), nil
}

// List implements [ports.ProjectRepository].
func (s *sqliteRepo) List(ctx context.Context, page int64, pageSize int64) ([]*domain.Project, error) {
	var models []ProjectModel
	if err := s.db.WithContext(ctx).Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&models).Error; err != nil {
		return nil, err
	}
	projects := make([]*domain.Project, len(models))
	for i, model := range models {
		projects[i] = ToDomain(&model)
	}
	return projects, nil
}

// Update implements [ports.ProjectRepository].
func (s *sqliteRepo) Update(ctx context.Context, project *domain.Project) error {
	model := FromDomain(project)
	result := s.db.WithContext(ctx).Save(model)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
			return domain.ErrProjectNameAlreadyExists
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrProjectNotFound
	}
	if model.ID == "" {
		return fmt.Errorf("invalid project id")
	}
	if err := s.db.WithContext(ctx).First(&ProjectModel{}, "id = ?", model.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrProjectNotFound
		}
		return err
	}
	return nil
}
