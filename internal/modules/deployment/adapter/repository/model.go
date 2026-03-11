package repository

import (
	"encoding/json"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type WorkloadModel struct {
	ID        string `gorm:"primaryKey"`
	AppID     string `gorm:"index"`
	ReleaseID string `gorm:"index"`

	SpecJSON   []byte `gorm:"type:blob"`
	StatusJSON []byte `gorm:"type:blob"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type InstanceModel struct {
	ID         string `gorm:"primaryKey"`
	WorkloadID string `gorm:"index"`
	ReleaseID  string `gorm:"index"`
	AppID      string `gorm:"index"`

	DataJSON []byte `gorm:"type:blob"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (m *WorkloadModel) ToDomain() (*domain.Workload, error) {
	var spec domain.WorkloadSpec
	var status domain.WorkloadStatus

	if err := json.Unmarshal(m.SpecJSON, &spec); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(m.StatusJSON, &status); err != nil {
		return nil, err
	}

	return &domain.Workload{
		Metadata: shared.ObjectMeta{
			ID:        m.ID,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		AppID:     m.AppID,
		ReleaseID: m.ReleaseID,
		Spec:      spec,
		Status:    status,
	}, nil
}

func WorkloadToModel(wl *domain.Workload) (*WorkloadModel, error) {
	specJSON, err := json.Marshal(wl.Spec)
	if err != nil {
		return nil, err
	}
	statusJSON, err := json.Marshal(wl.Status)
	if err != nil {
		return nil, err
	}

	return &WorkloadModel{
		ID:         wl.Metadata.ID,
		AppID:      wl.AppID,
		ReleaseID:  wl.ReleaseID,
		SpecJSON:   specJSON,
		StatusJSON: statusJSON,
		CreatedAt:  wl.Metadata.CreatedAt,
		UpdatedAt:  wl.Metadata.UpdatedAt,
	}, nil
}

func (m *InstanceModel) ToDomain() (*domain.Instance, error) {
	var inst domain.Instance
	if err := json.Unmarshal(m.DataJSON, &inst); err != nil {
		return nil, err
	}

	inst.Metadata.ID = m.ID
	inst.Metadata.CreatedAt = m.CreatedAt
	inst.Metadata.UpdatedAt = m.UpdatedAt
	inst.WorkloadID = m.WorkloadID
	inst.AppID = m.AppID
	inst.ReleaseID = m.ReleaseID

	return &inst, nil
}

func InstanceToModel(d *domain.Instance) (*InstanceModel, error) {
	dataJSON, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}

	return &InstanceModel{
		ID:         d.Metadata.ID,
		WorkloadID: d.WorkloadID,
		AppID:      d.AppID,
		ReleaseID:  d.ReleaseID,
		DataJSON:   dataJSON,
		CreatedAt:  d.Metadata.CreatedAt,
		UpdatedAt:  d.Metadata.UpdatedAt,
	}, nil
}
