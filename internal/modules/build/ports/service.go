package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/build/domain"
)

type CreateReleaseReq struct {
	GitCommit string
	GitBranch string
	Builder   string
}

type ReleaseService interface {
	// Yêu cầu hệ thống tạo một phiên bản (Release) mới.
	// Hàm này chỉ lưu DB trạng thái "Pending" và kích hoạt tiến trình chạy ngầm.
	CreateRelease(ctx context.Context, appID string, req CreateReleaseReq) (*domain.Release, error)

	// Lấy thông tin của một Release (Dùng để UI polling trạng thái Build)
	GetRelease(ctx context.Context, releaseID string) (*domain.Release, error)

	// Lấy Release mới nhất của một App (Dùng cho Deployment module)
	GetLatestRelease(ctx context.Context, appID string) (*domain.Release, error)
}

type ImageBuilder interface {
	// Nhận vào Spec (Commit, Builder), trả về ImageURI (VD: myapp:commit-abc)
	BuildImage(ctx context.Context, releaseID string, sourcePath string, spec domain.ReleaseSpec) (imageURI string, buildLogsURL string, err error)
}

type GitService interface {
	Clone(ctx context.Context, repoURL string, commit string, targetPath string) error
	ResolveHead(
		ctx context.Context,
		repoURL string,
		branch string,
	) (commitHash string, err error)
}
