package repository

import (
	"context"
	"errors"

	"github.com/huyvnnb/acendio/internal/modules/app/domain"
	"github.com/huyvnnb/acendio/internal/modules/app/ports"
	"github.com/huyvnnb/acendio/pkg/util"
	"gorm.io/gorm"
)

type sqliteRepo struct {
	db *gorm.DB
}

func NewSQLiteRepository(db *gorm.DB) ports.AppRepository {
	if err := db.AutoMigrate(&AppModel{}); err != nil {
        panic("failed to migrate database: " + err.Error()) 
    }
	return &sqliteRepo{db: db}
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

func (r *sqliteRepo) FindAll(ctx context.Context, page, pageSize int) ([]*domain.Application, int64, error) {
    var models []AppModel
	var total int64

	if err := r.db.WithContext(ctx).Model(&AppModel{}).Count(&total).Error; err != nil {
        return nil, 0, err
    }

	err := r.db.WithContext(ctx).Scopes(util.Paginate(page, pageSize)).Find(&models).Error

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


