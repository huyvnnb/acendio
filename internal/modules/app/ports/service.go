package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/app/domain"
)

type CreateAppReq struct {
	ProjectID   string            `json:"project_id" binding:"required"`
	Name        string            `json:"name" binding:"required"`
	RepoURL     string            `json:"repo_url" binding:"required"`
	BuildMethod string            `json:"build_method"`
	Branch      string            `json:"branch"`
	Replicas    int               `json:"replicas"`
	Port        int               `json:"port"`
	EnvVars     map[string]string `json:"env_vars"`
}

type UpdateSpecReq struct {
	RepoURL     *string           `json:"repo_url,omitempty"`
	Branch      *string           `json:"branch,omitempty"`
	BuildMethod *string           `json:"build_method,omitempty"`
	Replicas    *int              `json:"replicas,omitempty"`
	Port        *int              `json:"port,omitempty"`
	EnvVars     map[string]string `json:"env_vars,omitempty"`
}

type AppService interface {
	// 1. Tạo App mới (Chỉ khởi tạo Metadata và Default Spec)
	CreateApp(ctx context.Context, req CreateAppReq) (*domain.Application, error)

	// 2. User đổi ý muốn (Scale up, đổi biến môi trường, đổi version code)
	UpdateAppSpec(ctx context.Context, projectID string, appID string, req UpdateSpecReq) (*domain.Application, error)

	// 3. Hệ thống cập nhật trạng thái thực tế (Reconciler gọi cái này)
	UpdateAppStatus(ctx context.Context, projectID string, appID string, status domain.AppStatus) error

	// 4. Lấy thông tin
	GetAppByID(ctx context.Context, projectID string, appID string) (*domain.Application, error)
	ListApps(ctx context.Context, projectID string, page, pageSize int) ([]*domain.Application, int64, error)

	// 5. Xóa app theo project ownership
	DeleteApp(ctx context.Context, projectID string, appID string) error
}
