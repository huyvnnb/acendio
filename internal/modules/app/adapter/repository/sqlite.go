package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/huyvnnb/acendio/internal/modules/app/domain"
	"github.com/huyvnnb/acendio/internal/modules/app/ports"
	"github.com/huyvnnb/acendio/pkg/util"
	"gorm.io/gorm"
)

type sqliteRepo struct {
	db *gorm.DB
}

func NewSQLiteRepository(db *gorm.DB) (ports.AppRepository, error) {
	if err := db.AutoMigrate(&AppModel{}); err != nil {
		return nil, fmt.Errorf("failed to migrate app repository: %w", err)
	}
	return &sqliteRepo{db: db}, nil
}

func (r *sqliteRepo) Save(ctx context.Context, app *domain.Application) error {
	model, err := FromDomain(app) // Mapper
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Save(model).Error
}

func (r *sqliteRepo) FindByID(ctx context.Context, id string) (*domain.Application, error) {
	var model AppModel

	err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAppNotFound
		}
		return nil, err
	}

	return model.ToDomain()
}

func (r *sqliteRepo) FindAll(ctx context.Context, projectID string, page, pageSize int) ([]*domain.Application, int64, error) {
	var models []AppModel
	var total int64
	query := r.db.WithContext(ctx).Model(&AppModel{})
	if projectID != "" {
		query = query.Where("project_id = ?", projectID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Scopes(util.Paginate(page, pageSize)).Find(&models).Error

	if err != nil {
		return nil, 0, err
	}

	apps := make([]*domain.Application, len(models))
	for i, m := range models {
		app, err := m.ToDomain()
		if err != nil {
			return nil, 0, err
		}
		apps[i] = app
	}

	return apps, total, nil
}

func (r *sqliteRepo) CountByProjectID(ctx context.Context, projectID string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&AppModel{}).Where("project_id = ?", projectID).Count(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (r *sqliteRepo) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&AppModel{}, "id = ?", id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domain.ErrAppNotFound
	}

	return nil
}
