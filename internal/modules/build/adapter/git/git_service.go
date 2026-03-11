package git

import (
	"context"
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
)

type gitService struct{}

func NewGitService() *gitService {
	return &gitService{}
}

func (s *gitService) Clone(
	ctx context.Context,
	repoURL string,
	commit string,
	targetPath string,
) error {

	cloneOptions := &git.CloneOptions{
		URL: repoURL,
	}

	if commit == "" {
		cloneOptions.Depth = 1
	}

	repo, err := git.PlainCloneContext(ctx, targetPath, false, cloneOptions)
	if err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}

	if commit != "" {
		w, err := repo.Worktree()
		if err != nil {
			return err
		}

		err = w.Checkout(&git.CheckoutOptions{
			Hash:  plumbing.NewHash(commit),
			Force: true,
		})
		if err != nil {
			return fmt.Errorf("failed to checkout commit %s: %w", commit, err)
		}
	}

	return nil
}

func (g *gitService) ResolveHead(
	ctx context.Context,
	repoURL string,
	branch string,
) (string, error) {
	if repoURL == "" {
		return "", fmt.Errorf("repo url is required")
	}
	if branch == "" {
		branch = "main"
	}

	rem := git.NewRemote(nil, &config.RemoteConfig{
		Name: "origin",
		URLs: []string{repoURL},
	})

	// 2. Lấy danh sách references từ server (tương đương git ls-remote)
	refs, err := rem.ListContext(ctx, &git.ListOptions{
		// Nếu cần Auth (Private Repo), thêm vào đây
		// Auth: g.auth, 
	})
	if err != nil {
		return "", fmt.Errorf("failed to list remote refs: %w", err)
	}

	// 3. Tìm hash của branch mong muốn
	targetRef := plumbing.NewBranchReferenceName(branch)
	for _, ref := range refs {
		if ref.Name() == targetRef {
			return ref.Hash().String(), nil
		}
	}

	return "", fmt.Errorf("branch %s not found on remote", branch)
}