package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	appPorts "github.com/huyvnnb/acendio/internal/modules/app/ports"
	"github.com/huyvnnb/acendio/internal/modules/build/domain"
	"github.com/huyvnnb/acendio/internal/modules/build/ports"
	projPorts "github.com/huyvnnb/acendio/internal/modules/shared/ports"
)

type releaseServiceImpl struct {
	repo        ports.ReleaseRepository
	appRepo     appPorts.AppRepository
	builder     ports.ImageBuilder
	trigger     projPorts.DeploymentTrigger
	git         ports.GitService
	autoTrigger bool
}

func NewReleaseService(repo ports.ReleaseRepository, appRepo appPorts.AppRepository, builder ports.ImageBuilder, trigger projPorts.DeploymentTrigger, git ports.GitService, autoTrigger bool) ports.ReleaseService {
	return &releaseServiceImpl{
		repo:        repo,
		appRepo:     appRepo,
		builder:     builder,
		trigger:     trigger,
		git:         git,
		autoTrigger: autoTrigger,
	}
}

// CreateRelease implements ports.ReleaseService.
func (r *releaseServiceImpl) CreateRelease(ctx context.Context, appID string, req ports.CreateReleaseReq) (*domain.Release, error) {
	nextVersion := 1
	latest, err := r.repo.FindLatestByAppID(ctx, appID)
	if err == nil && latest != nil {
		nextVersion = latest.Version + 1
	}

	app, err := r.appRepo.FindByID(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("app not found: %w", err)
	}

	commit := req.GitCommit

	if commit == "" || commit == "latest" {
		commit, err = r.git.ResolveHead(ctx, app.Spec.RepoURL, req.GitBranch)

		if err != nil {
			return nil, err
		}
	}

	log.Printf(
		"repo=%s branch=%s resolved_commit=%s",
		app.Spec.RepoURL,
		req.GitBranch,
		commit,
	)

	newRel, err := domain.NewRelease(domain.CreateReleaseParams{
		AppID:     appID,
		Version:   nextVersion,
		GitCommit: commit,
		GitBranch: req.GitBranch,
		Builder:   req.Builder,
	})

	if err != nil {
		return nil, err
	}

	if err := r.repo.Save(ctx, newRel); err != nil {
		return nil, err
	}

	go r.processBuild(context.Background(), newRel)

	return newRel, nil

}

// GetLatestRelease implements ports.ReleaseService.
func (r *releaseServiceImpl) GetLatestRelease(ctx context.Context, appID string) (*domain.Release, error) {
	rel, err := r.repo.FindLatestByAppID(ctx, appID)

	if err != nil {
		return nil, fmt.Errorf("failed to get latest release: %w", err)
	}

	if rel == nil {
		return nil, errors.New("no releases found for this application")
	}

	return rel, nil
}

// GetRelease implements ports.ReleaseService.
func (r *releaseServiceImpl) GetRelease(ctx context.Context, releaseID string) (*domain.Release, error) {
	rel, err := r.repo.FindByID(ctx, releaseID)
	if err != nil {
		return nil, fmt.Errorf("release not found: %w", err)
	}
	return rel, nil
}

func (r *releaseServiceImpl) processBuild(ctx context.Context, rel *domain.Release) {
	buildCtx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()

	workspace, err := os.MkdirTemp("", "acendio-build-"+rel.Metadata.ID)
	if err != nil {
		rel.UpdateStatus("Failed", "", "", "Failed to create workspace: "+err.Error())
		_ = r.repo.Save(buildCtx, rel)
		return
	}
	defer os.RemoveAll(workspace)

	rel.UpdateStatus("Building", "", "", "")
	_ = r.repo.Save(buildCtx, rel)

	app, err := r.appRepo.FindByID(buildCtx, rel.AppID)
	if err != nil {
		rel.UpdateStatus("Failed", "", "", "Failed to fetch app info: "+err.Error())
		_ = r.repo.Save(buildCtx, rel)
		return
	}

	fmt.Printf("[Release %s] Cloning code từ %s...\n", rel.Metadata.ID, app.Spec.RepoURL)
	if err := r.git.Clone(buildCtx, app.Spec.RepoURL, rel.Spec.GitCommit, workspace); err != nil {
		rel.UpdateStatus("Failed", "", "", "Clone failed: "+err.Error())
		_ = r.repo.Save(buildCtx, rel)
		return
	}

	imageURI, logsURL, err := r.builder.BuildImage(ctx, rel.Metadata.ID, workspace, rel.Spec)

	if err != nil {
		rel.UpdateStatus("Failed", "", logsURL, err.Error())
	} else {
		rel.UpdateStatus("Ready", imageURI, logsURL, "")
	}

	if err := r.repo.Save(ctx, rel); err != nil {
		fmt.Printf("Critical: failed to save final release status: %v\n", err)
	}

	if rel.Status.Phase == "Ready" && r.autoTrigger {
		fmt.Printf("Build success, triggering deployment for app: %s\n", rel.AppID)
		// Gọi trigger sang module Deploy
		if err := r.trigger.TriggerReconcile(buildCtx, rel.AppID); err != nil {
			fmt.Printf("Warning: failed to trigger reconcile: %v\n", err)
		}
	}
}
