package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/routing/domain"
)

type ApplyIngressRequest struct {
	Domains    []string
	TargetPort int
}

type IngressService interface {
	// ApplyIngress: Tạo mới hoặc cập nhật toàn bộ cấu hình Ingress của App.
	ApplyIngress(ctx context.Context, appID string, req ApplyIngressRequest) error

	// GetIngressByApp: Lấy thông tin để hiển thị.
	GetIngressByApp(ctx context.Context, appID string) (*domain.Ingress, error)

	// Sync: Hàm này quan trọng để Reconciler gọi khi container thay đổi IP.
	Sync(ctx context.Context, appID string) error

	// DeleteIngress: Xóa cấu hình ingress và cleanup proxy.
	DeleteIngress(ctx context.Context, appID string) error
}

type ProxyManager interface {
	// UpdateRouting: Đẩy cấu hình Ingress xuống Proxy.
	// Proxy sẽ nhìn vào Ingress để tự tạo Router và Service tương ứng.
	UpdateRouting(ctx context.Context, ingress *domain.Ingress, ips []string) error

	// Cleanup: Xóa sạch mọi cấu hình liên quan đến App này trên Proxy.
	Cleanup(ctx context.Context, appID string) error
}

type InstanceProvider interface {
	GetActiveIPs(ctx context.Context, appID string) ([]string, error)
}
