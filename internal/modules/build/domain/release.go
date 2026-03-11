package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type Release struct {
	Metadata domain.ObjectMeta `json:"metadata"`
	AppID    string            `json:"app_id"`
	Version  int               `json:"version"`

	Spec   ReleaseSpec   `json:"spec"`
	Status ReleaseStatus `json:"status"`
}

type ReleaseSpec struct {
	GitCommit string `json:"git_commit"`
	GitBranch string `json:"git_branch"`
	Builder   string `json:"builder"` // vd: "heroku/buildpacks:20" hoặc "paketo-buildpacks/go"
}

type ReleaseStatus struct {
	Phase     string `json:"phase"`
	ImageURI  string `json:"image_uri"`
	BuildLogs string `json:"build_logs"`
	Error     string `json:"error,omitempty"`
}


func NewRelease(params CreateReleaseParams) (*Release, error) {
	if params.AppID == "" {
		return nil, errors.New("app id is required")
	}

	if params.GitCommit == "" {
		return nil, errors.New("git commit is required")
	}

	builder := params.Builder
	if builder == "" {
		builder = "gcr.io/buildpacks/builder:latest"
	}

	now := time.Now()
	appSuffix := params.AppID
	if len(appSuffix) > 8 {
		appSuffix = appSuffix[:8]
	}
	return &Release{
		Metadata: domain.ObjectMeta{
			ID:        uuid.New().String(),
			Name:      fmt.Sprintf("rel-%s-v%d", appSuffix, params.Version),
			CreatedAt: now,
			UpdatedAt: now,
			Labels:    make(map[string]string),
		},
		AppID:   params.AppID,
		Version: params.Version,
		Spec: ReleaseSpec{
			GitCommit: params.GitCommit,
			GitBranch: params.GitBranch,
			Builder:   builder,
		},
		Status: ReleaseStatus{
			Phase: "Pending",
		},
	}, nil
}

func (r *Release) UpdateStatus(phase string, imageURI string, logsURL string, errStr string) {
	r.Status.Phase = phase
	r.Status.ImageURI = imageURI
	r.Status.BuildLogs = logsURL
	r.Status.Error = errStr

	r.Metadata.UpdatedAt = time.Now()
}
