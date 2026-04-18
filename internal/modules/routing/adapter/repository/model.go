package repository

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/routing/domain"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type IngressModel struct {
	ID            string `gorm:"primaryKey"`
	AppID         string `gorm:"index"`
	PrimaryDomain string `gorm:"uniqueIndex;size:255"`

	SpecJSON   []byte `gorm:"type:blob"`
	StatusJSON []byte `gorm:"type:blob"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (m *IngressModel) ToDomain() (*domain.Ingress, error) {
	var spec domain.IngressSpec
	var status domain.IngressStatus

	if err := json.Unmarshal(m.SpecJSON, &spec); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(m.StatusJSON, &status); err != nil {
		return nil, err
	}

	return &domain.Ingress{
		Metadata: shared.ObjectMeta{
			ID:        m.ID,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		AppID:  m.AppID,
		Spec:   spec,
		Status: status,
	}, nil
}

func IngressToModel(ing *domain.Ingress) (*IngressModel, error) {
	specJSON, err := json.Marshal(ing.Spec)
	if err != nil {
		return nil, err
	}
	statusJSON, err := json.Marshal(ing.Status)
	if err != nil {
		return nil, err
	}

	model := &IngressModel{
		ID:         ing.Metadata.ID,
		AppID:      ing.AppID,
		SpecJSON:   specJSON,
		StatusJSON: statusJSON,
		CreatedAt:  ing.Metadata.CreatedAt,
		UpdatedAt:  ing.Metadata.UpdatedAt,
	}

	if len(ing.Spec.Domains) > 0 {
		model.PrimaryDomain = strings.TrimSpace(ing.Spec.Domains[0])
	}

	return model, nil
}
