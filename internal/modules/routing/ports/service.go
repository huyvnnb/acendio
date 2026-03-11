package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/routing/domain"
)

type IngressService interface {
	// Thêm một tên miền (domain) cho App
	ExposeApp(ctx context.Context, appID string, hostname string, enableSSL bool) (*domain.Ingress, error)

	// Xóa tên miền
	RemoveDomain(ctx context.Context, appID string, hostname string) error

	// Lấy thông tin Ingress của một App
	GetIngress(ctx context.Context, appID string) (*domain.Ingress, error)
}


type ProxyManager interface {
	// Cấu hình Proxy để trỏ hostname vào mạng nội bộ của App
	ApplyRoutingRule(ctx context.Context, rule domain.IngressSpec) error
	
	// Yêu cầu Proxy xóa luật định tuyến
	RemoveRoutingRule(ctx context.Context, hostname string) error
}