package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type Ingress struct {
	Metadata shared.ObjectMeta `json:"metadata"`
	AppID    string            `json:"app_id"`

	Spec   IngressSpec   `json:"spec"`
	Status IngressStatus `json:"status"`
}

type IngressSpec struct {
	Domains    []string `json:"domains"`
	TLS        bool     `json:"tls"` // Cần HTTPS không?
	TargetPort int      `json:"target_port"`
}

type IngressStatus struct {
	Phase    string    `json:"phase"`     // "Pending", "Ready", "Error"
	Message  string    `json:"message"`   // Lưu lỗi DNS hoặc lỗi cấp SSL
	LastSync time.Time `json:"last_sync"` // Lần cuối cấu hình được đẩy xuống Proxy thành công
}

func NewIngress(appID string, params ApplyIngressParams) (*Ingress, error) {
	if params.TargetPort == 0 {
		return nil, errors.New("target port must be specified")
	}

	if len(params.Domains) == 0 {
		return nil, errors.New("at least one domain must be specified")
	}

	ingressSpec := IngressSpec{
		Domains:    params.Domains,
		TLS:        false,
		TargetPort: params.TargetPort,
	}
	return &Ingress{
		Metadata: shared.ObjectMeta{
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		AppID:  appID,
		Spec:   ingressSpec,
		Status: IngressStatus{Phase: "Pending"},
	}, nil
}
