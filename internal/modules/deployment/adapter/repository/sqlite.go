package repository

import (
	"context"
	"fmt"

	"github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	"github.com/huyvnnb/acendio/internal/modules/deployment/ports"
	"gorm.io/gorm"
)

type sqliteRepo struct {
	db *gorm.DB
}

// DeleteInstance implements [ports.WorkloadRepository].
func (s *sqliteRepo) DeleteInstance(ctx context.Context, instanceID string) error {
	return s.db.WithContext(ctx).Delete(&InstanceModel{}, "id = ?", instanceID).Error
}

// FindByAppID implements [ports.WorkloadRepository].
func (s *sqliteRepo) FindByAppID(ctx context.Context, appID string) (*domain.Workload, error) {
	var model WorkloadModel
	err := s.db.WithContext(ctx).Where("app_id = ?", appID).First(&model).Error

	if err != nil {
		return nil, err
	}
	return model.ToDomain()
}

// ListInstances implements [ports.WorkloadRepository].
func (s *sqliteRepo) ListInstances(ctx context.Context, workloadID string) ([]domain.Instance, error) {
	var models []InstanceModel

	err := s.db.WithContext(ctx).Where("workload_id = ?", workloadID).Find(&models).Error

	if err != nil {
		return nil, err
	}

	var results []domain.Instance
	for _, model := range models {
		inst, err := model.ToDomain()
		if err != nil {
			return nil, err
		}

		results = append(results, *inst)
	}
	return results, nil
}

// Save implements [ports.WorkloadRepository].
func (s *sqliteRepo) Save(ctx context.Context, wl *domain.Workload) error {
	model, err := WorkloadToModel(wl)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Save(model).Error
}

// SaveInstance implements [ports.WorkloadRepository].
func (s *sqliteRepo) SaveInstance(ctx context.Context, instance domain.Instance) error {
	model, err := InstanceToModel(&instance)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Save(model).Error
}

func NewSQLiteRepository(db *gorm.DB) (ports.WorkloadRepository, error) {
	if err := db.AutoMigrate(&WorkloadModel{}); err != nil {
		return nil, fmt.Errorf("failed to migrate deployment repository: %w", err)
	}
	return &sqliteRepo{db: db}, nil
}
 