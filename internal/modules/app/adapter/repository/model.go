package repository

import (
	"encoding/json"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/app/domain"
	projDomain "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type AppModel struct {
	ID        string `gorm:"primaryKey"`
	ProjectID string `gorm:"index"`
	Name      string `gorm:"uniqueIndex"`
	Phase     string `gorm:"index"`

	LabelsJSON []byte `gorm:"type:blob"`
	SpecJSON   []byte `gorm:"type:blob"`
	StatusJSON []byte `gorm:"type:blob"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func FromDomain(app *domain.Application) (*AppModel, error) {
	labelsBytes, _ := json.Marshal(app.Metadata.Labels)
	specBytes, err := json.Marshal(app.Spec)
	if err != nil {
		return nil, err
	}

	statusBytes, err := json.Marshal(app.Status)
	if err != nil {
		return nil, err
	}

	return &AppModel{
		ID:         app.Metadata.ID,
		ProjectID:  app.Spec.ProjectID,
		Name:       app.Metadata.Name,
		Phase:      app.Status.Phase,
		LabelsJSON: labelsBytes,
		SpecJSON:   specBytes,
		StatusJSON: statusBytes,
		CreatedAt:  app.Metadata.CreatedAt,
		UpdatedAt:  app.Metadata.UpdatedAt,
	}, nil
}

func (m *AppModel) ToDomain() (*domain.Application, error) {
	var labels map[string]string
	if len(m.LabelsJSON) > 0 {
		_ = json.Unmarshal(m.LabelsJSON, &labels)
	}

	var spec domain.AppSpec
	if err := json.Unmarshal(m.SpecJSON, &spec); err != nil {
		return nil, err
	}
	if spec.ProjectID == "" {
		spec.ProjectID = m.ProjectID
	}

	var status domain.AppStatus
	if err := json.Unmarshal(m.StatusJSON, &status); err != nil {
		return nil, err
	}
	status.Phase = m.Phase

	return &domain.Application{
		Metadata: projDomain.ObjectMeta{
			ID:        m.ID,
			Name:      m.Name,
			Labels:    labels,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		Spec:   spec,
		Status: status,
	}, nil
}
