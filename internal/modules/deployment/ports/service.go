package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	sharePorts "github.com/huyvnnb/acendio/internal/modules/shared/ports"
	routingPorts "github.com/huyvnnb/acendio/internal/modules/routing/ports"
)

type DeploymentService interface {
	sharePorts.DeploymentTrigger
	routingPorts.InstanceProvider
	// Thay vì truyền WorkloadSpec, nên truyền AppID và ReleaseID.
	// Service sẽ tự lấy thông tin từ AppRepo và ReleaseRepo để tạo WorkloadSpec.
	ApplyDeployment(ctx context.Context, appID string, releaseID string) error

	// Dùng để Scale (chỉ thay đổi số lượng replicas mà không đổi Image)
	Scale(ctx context.Context, appID string, replicas int) error

	// Lấy trạng thái chi tiết để trả về cho API/UI
	GetStatus(ctx context.Context, appID string) (*domain.WorkloadStatus, error)
}

type ContainerDriver interface {
	// Liệt kê tất cả các Instance (container) đang chạy của App này
	ListInstances(ctx context.Context, appID string) ([]domain.Instance, error)

	// Tạo mới một instance từ cấu hình spec
	CreateInstance(ctx context.Context, appID string, releaseID string, spec domain.WorkloadSpec) (domain.Instance, error)

	// Xóa một instance cụ thể dựa trên ID (Ví dụ xóa bản cũ khi Rolling Update)
	RemoveInstance(ctx context.Context, instanceID string) error
}
