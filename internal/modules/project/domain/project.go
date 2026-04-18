package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"

	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type Project struct {
	Metadata shared.ObjectMeta `json:"metadata"`
	Spec     ProjectSpec       `json:"spec"`
	Status   ProjectStatus     `json:"status"`
}

type ProjectSpec struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ProjectStatus struct {
	Phase   ProjectPhase `json:"phase"`   // "Active", "Inactive", "Archived"
	Message string       `json:"message"` // Lưu thông tin lỗi nếu có
}

type ProjectPhase string

const (
	ProjectPhaseActive   ProjectPhase = "Active"
	ProjectPhasePending  ProjectPhase = "Pending"
	ProjectPhaseError    ProjectPhase = "Error"
	ProjectPhaseArchived ProjectPhase = "Archived"
)

func NewProject(name, description string) (*Project, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	if name == "" {
		return nil, ErrProjectNameEmpty
	}

	slug := slugify(name)
	if slug == "" {
		return nil, ErrProjectNameInvalid
	}

	suffix, err := randomHex(2)
	if err != nil {
		return nil, fmt.Errorf("failed to generate project id suffix: %w", err)
	}

	projectID := fmt.Sprintf("%s-%s", slug, suffix)

	return &Project{
		Metadata: shared.ObjectMeta{
			ID:        projectID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Spec: ProjectSpec{
			Name:        name,
			Description: description,
		},
		Status: ProjectStatus{
			Phase: ProjectPhaseActive,
		},
	}, nil
}

func (p *Project) UpdateSpec(params UpdateProjectParams) error {
	updated := false

	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		if name == "" {
			return ErrProjectNameEmpty
		}
		if slugify(name) == "" {
			return ErrProjectNameInvalid
		}
		p.Spec.Name = name
		updated = true
	}

	if params.Description != nil {
		p.Spec.Description = strings.TrimSpace(*params.Description)
		updated = true
	}

	if updated {
		p.Metadata.UpdatedAt = time.Now()
	}

	return nil
}

func randomHex(n int) (string, error) {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func slugify(s string) string {
	s = strings.ToLower(s)

	reg := regexp.MustCompile("[^a-z0-9]+")
	s = reg.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func (p *Project) GetNetworkName() string {
	return fmt.Sprintf("acendio_net_%s", p.Metadata.ID)
}
