package repository

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/build/domain"
	"github.com/huyvnnb/acendio/internal/modules/build/ports"
	"gorm.io/gorm"
)

type sqliteRepo struct {
	db *gorm.DB
}

func NewSQLiteRepository(db *gorm.DB) ports.ReleaseRepository {
	if err := db.AutoMigrate(&ReleaseModel{}); err != nil {
		panic("failed to migrate database: " + err.Error())
	}
	return &sqliteRepo{db: db}
}

// FindByID implements ports.ReleaseRepository.
func (s *sqliteRepo) FindByID(ctx context.Context, id string) (*domain.Release, error) {
	var m ReleaseModel

	result := s.db.WithContext(ctx).First(&m, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}

	return m.ToDomain()
}

// FindLatestByAppID implements ports.ReleaseRepository.
func (s *sqliteRepo) FindLatestByAppID(ctx context.Context, appID string) (*domain.Release, error) {
	var m ReleaseModel

	err := s.db.WithContext(ctx).
		Where("app_id = ?", appID).
		Order("version DESC").
		First(&m).Error

	if err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, nil
        }
        return nil, err
    }

    return m.ToDomain()
}

// Save implements ports.ReleaseRepository.
func (s *sqliteRepo) Save(ctx context.Context, release *domain.Release) error {
	model, err := FromDomain(release)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Save(model).Error
}
