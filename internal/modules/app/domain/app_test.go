package domain_test

import (
	"testing"

	"github.com/huyvnnb/acendio/internal/modules/app/domain"
)

func TestNewApplication(t *testing.T) {
	tests := []struct {
		name    string
		params  domain.CreateAppParams
		wantErr bool
		check   func(*domain.Application) bool
	}{
		{
			name: "Hợp lệ - Dùng giá trị mặc định",
			params: domain.CreateAppParams{
				ProjectID: "project-1",
				Name:      "my-app",
				RepoURL:   "github.com/org/repo",
			},
			wantErr: false,
			check: func(a *domain.Application) bool {
				return a.ProjectID == "project-1" && a.Spec.Replicas == 1 && a.Spec.Port == 8080 && a.Status.Phase == "Pending"
			},
		},
		{
			name: "Lỗi - Thiếu RepoURL",
			params: domain.CreateAppParams{
				ProjectID: "project-1",
				Name:      "no-repo",
			},
			wantErr: true,
		},
		{
			name: "Lỗi - Thiếu ProjectID",
			params: domain.CreateAppParams{
				Name:    "no-project",
				RepoURL: "github.com/org/repo",
			},
			wantErr: true,
		},
		{
			name: "Hợp lệ - Khởi tạo map EnvVars",
			params: domain.CreateAppParams{
				ProjectID: "project-1",
				Name:      "env-test",
				RepoURL:   "github.com/org/repo",
			},
			wantErr: false,
			check: func(a *domain.Application) bool {
				return a.Spec.EnvVars != nil // Đảm bảo không bị nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.NewApplication(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewApplication() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.check != nil {
				if !tt.check(got) {
					t.Errorf("NewApplication() check failed for case: %s", tt.name)
				}
			}
		})
	}
}
