package repository

import (
	"encoding/json"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/database/domain"

	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type DatabaseModel struct {
	ID        string `gorm:"primaryKey"`
	ProjectID string `gorm:"uniqueIndex:idx_project_name"`
	Name      string `gorm:"uniqueIndex:idx_project_name"`
	Engine    string
	Version   string
	Type      string
	Phase     string

	SpecJSON   []byte `gorm:"type:blob"`
	StatusJSON []byte `gorm:"type:blob"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func FromDomain(db *domain.Database) (*DatabaseModel, error) {
	dbType := "managed"
	if db.Spec.External != nil {
		dbType = "external"
	}

	specJSON, err := json.Marshal(db.Spec)
	if err != nil {
		return nil, err
	}
	statusJSON, err := json.Marshal(db.Status)
	if err != nil {
		return nil, err
	}

	return &DatabaseModel{
		ID:         db.Metadata.ID,
		ProjectID:  db.ProjectID,
		Name:       db.Metadata.Name,
		Engine:     string(db.Spec.Engine),
		Version:    db.Spec.Version,
		Type:       dbType,
		Phase:      string(db.Status.Phase),
		SpecJSON:   specJSON,
		StatusJSON: statusJSON,
		CreatedAt:  db.Metadata.CreatedAt,
		UpdatedAt:  db.Metadata.UpdatedAt,
	}, nil
}

func (m *DatabaseModel) ToDomain() (*domain.Database, error) {
	var spec domain.DatabaseSpec
	if err := json.Unmarshal(m.SpecJSON, &spec); err != nil {
		return nil, err
	}

	var status domain.DatabaseStatus
	if err := json.Unmarshal(m.StatusJSON, &status); err != nil {
		return nil, err
	}
	status.Phase = domain.DatabasePhase(m.Phase)

	db := &domain.Database{
		Metadata: shared.ObjectMeta{
			ID:        m.ID,
			Name:      m.Name,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		ProjectID: m.ProjectID,
		Spec:      spec,
		Status:    status,
	}

	return db, nil
}
