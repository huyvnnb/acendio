package ports

import (
	"context"

	"github.com/huyvnnb/acendio/internal/modules/routing/domain"
)

type IngressRepository interface {
	// Lưu hoặc cập nhật cấu hình Ingress
	Save(ctx context.Context, ingress *domain.Ingress) error

	// Lấy Ingress theo AppID (để hiển thị trên Dashboard của App đó)
	FindByAppID(ctx context.Context, appID string) (*domain.Ingress, error)

	// Lấy Ingress theo Domain (để validation không cho trùng domain)
	FindByDomain(ctx context.Context, domainName string) (*domain.Ingress, error)

	// Xóa Ingress khi gỡ bỏ cấu hình hoặc xóa App
	DeleteByAppID(ctx context.Context, appID string) error
}
