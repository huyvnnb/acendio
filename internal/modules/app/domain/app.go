package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type Application struct {
	Metadata  domain.ObjectMeta `json:"metadata"`
	ProjectID string            `json:"project_id"`
	Spec      AppSpec           `json:"spec"`
	Status    AppStatus         `json:"status"`
}

type CreateAppParams struct {
	ProjectID   string
	Name        string
	RepoURL     string
	Branch      string // "main"
	BuildMethod string // "cnb"
	Replicas    int    // 1
	Port        int    // 8080
	EnvVars     map[string]string
}

type UpdateAppParams struct {
	RepoURL     *string
	Branch      *string
	BuildMethod *string
	Replicas    *int
	Port        *int
	EnvVars     map[string]string
}

func NewApplication(params CreateAppParams) (*Application, error) {
	if strings.TrimSpace(params.ProjectID) == "" {
		return nil, errors.New("project ID is required")
	}

	if strings.TrimSpace(params.Name) == "" {
		return nil, errors.New("application name cannot be empty")
	}

	if strings.TrimSpace(params.RepoURL) == "" {
		return nil, errors.New("repository URL is required")
	}

	branch := params.Branch
	if branch == "" {
		branch = "main"
	}

	buildMethod := strings.ToLower(params.BuildMethod)
	if buildMethod == "" {
		buildMethod = "cnb" // Mặc định dùng Cloud Native Buildpacks
	}

	replicas := params.Replicas
	if replicas <= 0 {
		replicas = 1
	}

	port := params.Port
	if port <= 0 {
		port = 8080 // Cổng mặc định của CNB
	}

	envVars := params.EnvVars
	if envVars == nil {
		envVars = make(map[string]string)
	}

	now := time.Now()
	return &Application{
		Metadata: domain.ObjectMeta{
			ID:        uuid.New().String(),
			Name:      params.Name,
			CreatedAt: now,
			UpdatedAt: now,
			Labels:    make(map[string]string),
		},
		ProjectID: params.ProjectID,
		Spec: AppSpec{
			RepoURL:     params.RepoURL,
			Branch:      branch,
			BuildMethod: buildMethod,
			Replicas:    replicas,
			Port:        port,
			EnvVars:     envVars,
		},
		Status: AppStatus{
			Phase: "Pending",
		},
	}, nil
}

func (a *Application) UpdateSpec(params UpdateAppParams) {
	updated := false

	if params.RepoURL != nil && *params.RepoURL != "" {
		a.Spec.RepoURL = *params.RepoURL
		updated = true
	}

	if params.Branch != nil && *params.Branch != "" {
		a.Spec.Branch = *params.Branch
		updated = true
	}

	if params.BuildMethod != nil && *params.BuildMethod != "" {
		a.Spec.BuildMethod = *params.BuildMethod
		updated = true
	}

	if params.Replicas != nil && *params.Replicas >= 0 {
		a.Spec.Replicas = *params.Replicas
		updated = true
	}

	if params.Port != nil && *params.Port > 0 {
		a.Spec.Port = *params.Port
		updated = true
	}

	if params.EnvVars != nil {
		a.Spec.EnvVars = params.EnvVars
		updated = true
	}

	if updated {
		a.Metadata.UpdatedAt = time.Now()
		a.Status.Phase = "Pending"
	}
}
