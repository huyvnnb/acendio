package repository

import (
	"time"

	"github.com/huyvnnb/acendio/internal/modules/project/domain"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type ProjectModel struct {
	ID          string `gorm:"primaryKey"`
	Name        string `gorm:"uniqueIndex"`
	Description string
	Phase       domain.ProjectPhase
	Message     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func ToDomain(m *ProjectModel) *domain.Project {
	return &domain.Project{
		Metadata: shared.ObjectMeta{
			ID:        m.ID,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		Spec: domain.ProjectSpec{
			Name:        m.Name,
			Description: m.Description,
		},
		Status: domain.ProjectStatus{
			Phase:   m.Phase,
			Message: m.Message,
		},
	}
}

func FromDomain(p *domain.Project) *ProjectModel {
	return &ProjectModel{
		ID:          p.Metadata.ID,
		Name:        p.Spec.Name,
		Description: p.Spec.Description,
		Phase:       p.Status.Phase,
		Message:     p.Status.Message,
		CreatedAt:   p.Metadata.CreatedAt,
		UpdatedAt:   p.Metadata.UpdatedAt,
	}
}
