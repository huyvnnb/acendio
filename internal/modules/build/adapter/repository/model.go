package repository

import (
	"encoding/json"
	"time"

	projDomain "github.com/huyvnnb/acendio/internal/modules/shared/domain"
	"github.com/huyvnnb/acendio/internal/modules/build/domain"
)

type ReleaseModel struct {
	ID      string `gorm:"primaryKey"`
	AppID   string `gorm:"index"`
	Version int    `gorm:"index"`
	Phase   string `gorm:"index"`

	LabelsJSON []byte `gorm:"type:blob"`
	SpecJSON   []byte `gorm:"type:blob"`
	StatusJSON []byte `gorm:"type:blob"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func FromDomain(rel *domain.Release) (*ReleaseModel, error) {
	labelsBytes, _ := json.Marshal(rel.Metadata.Labels)
	specBytes, err := json.Marshal(rel.Spec)
	if err != nil {
		return nil, err
	}

	statusBytes, err := json.Marshal(rel.Status)
	if err != nil {
		return nil, err
	}

	return &ReleaseModel{
		ID:         rel.Metadata.ID,
		AppID:      rel.AppID,
		Version:    rel.Version,
		Phase:      rel.Status.Phase,
		LabelsJSON: labelsBytes,
		SpecJSON:   specBytes,
		StatusJSON: statusBytes,
		CreatedAt:  rel.Metadata.CreatedAt,
		UpdatedAt:  rel.Metadata.UpdatedAt,
	}, nil
}

func (m *ReleaseModel) ToDomain() (*domain.Release, error) {
	var labels map[string]string
	if len(m.LabelsJSON) > 0 {
		_ = json.Unmarshal(m.LabelsJSON, &labels)
	}

	var spec domain.ReleaseSpec
	json.Unmarshal(m.SpecJSON, &spec)

	var status domain.ReleaseStatus
	json.Unmarshal(m.StatusJSON, &status)
	status.Phase = m.Phase

	return &domain.Release{
		Metadata: projDomain.ObjectMeta{
			ID:        m.ID,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
			Labels:    labels,
		},
		AppID:   m.AppID,
		Version: m.Version,
		Spec:    spec,
		Status:  status,
	}, nil
}
