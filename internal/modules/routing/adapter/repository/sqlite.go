package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/huyvnnb/acendio/internal/modules/routing/domain"
	"github.com/huyvnnb/acendio/internal/modules/routing/ports"
	"gorm.io/gorm"
)

type sqliteRepo struct {
	db *gorm.DB
}

func NewSQLiteRepository(db *gorm.DB) (ports.IngressRepository, error) {
	if err := db.AutoMigrate(&IngressModel{}); err != nil {
		return nil, fmt.Errorf("failed to migrate routing repository: %w", err)
	}
	return &sqliteRepo{db: db}, nil
}

// DeleteByAppID implements [ports.IngressRepository].
func (s *sqliteRepo) DeleteByAppID(ctx context.Context, appID string) error {
	result := s.db.WithContext(ctx).Where("app_id = ?", appID).Delete(&IngressModel{})
	return result.Error
}

// FindByAppID implements [ports.IngressRepository].
func (s *sqliteRepo) FindByAppID(ctx context.Context, appID string) (*domain.Ingress, error) {
	var model IngressModel
	err := s.db.WithContext(ctx).Where("app_id = ?", appID).First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return model.ToDomain()
}

// FindByDomain implements [ports.IngressRepository].
func (s *sqliteRepo) FindByDomain(ctx context.Context, domainName string) (*domain.Ingress, error) {
	var model IngressModel
	err := s.db.WithContext(ctx).Where("primary_domain = ?", domainName).First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return model.ToDomain()
}

// Save implements [ports.IngressRepository].
func (s *sqliteRepo) Save(ctx context.Context, ingress *domain.Ingress) error {
	model, err := IngressToModel(ingress)
	if err != nil {
		return fmt.Errorf("failed to convert ingress to model: %w", err)
	}
	result := s.db.WithContext(ctx).Save(model)
	return result.Error
}
