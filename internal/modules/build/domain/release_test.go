package domain_test

import (
	"testing"
	"time"

	"github.com/huyvnnb/acendio/internal/modules/build/domain"
	"github.com/stretchr/testify/assert"
)

func TestNewRelease(t *testing.T) {
	t.Run("should create a valid release with default values", func(t *testing.T) {
		params := domain.CreateReleaseParams{
			AppID:     "app-123",
			Version:   1,
			GitCommit: "abc1234",
			GitBranch: "main",
			Builder:   "cnb",
		}

		rel, err := domain.NewRelease(params)

		assert.NoError(t, err)
		assert.NotNil(t, rel)
		assert.Equal(t, "app-123", rel.AppID)
		assert.Equal(t, 1, rel.Version)
		assert.Equal(t, "Pending", rel.Status.Phase)
		assert.NotEmpty(t, rel.Metadata.ID)
		assert.NotZero(t, rel.Metadata.CreatedAt)
		assert.Equal(t, rel.Metadata.CreatedAt, rel.Metadata.UpdatedAt)
	})

	t.Run("should return error if AppID is missing", func(t *testing.T) {
		params := domain.CreateReleaseParams{
			GitCommit: "abc1234",
		}
		rel, err := domain.NewRelease(params)

		assert.Error(t, err)
		assert.Nil(t, rel)
		assert.Contains(t, err.Error(), "app id is required")
	})

	t.Run("should use default builder if not provided", func(t *testing.T) {
		params := domain.CreateReleaseParams{
			AppID:     "app-123",
			GitCommit: "abc1234",
			Builder:   "", // Để trống
		}
		rel, err := domain.NewRelease(params)

		assert.NoError(t, err)
		assert.Equal(t, "gcr.io/buildpacks/builder:latest", rel.Spec.Builder)
	})
}

func TestRelease_UpdateStatus(t *testing.T) {
	t.Run("should update status and refresh UpdatedAt", func(t *testing.T) {
		// Khởi tạo
		rel, _ := domain.NewRelease(domain.CreateReleaseParams{
			AppID:     "app-123456",
			GitCommit: "abc",
		})

		oldUpdatedAt := rel.Metadata.UpdatedAt

		// Giả lập thời gian
		time.Sleep(1 * time.Millisecond)

		// Hành động
		rel.UpdateStatus("Ready", "myapp:v1", "http://logs.com", "")

		// Kiểm tra
		assert.Equal(t, "Ready", rel.Status.Phase)
		assert.Equal(t, "myapp:v1", rel.Status.ImageURI)
		assert.True(t, rel.Metadata.UpdatedAt.After(oldUpdatedAt), "UpdatedAt must be refreshed")
	})
}
