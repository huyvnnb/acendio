package service

import (
	"context"
	"errors"
	"testing"

	appDomain "github.com/huyvnnb/acendio/internal/modules/app/domain"
	"github.com/huyvnnb/acendio/internal/modules/build/domain"
	"github.com/huyvnnb/acendio/internal/modules/build/ports"
	projDomain "github.com/huyvnnb/acendio/internal/modules/shared/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepo struct{ mock.Mock }

func (m *MockRepo) Save(ctx context.Context, r *domain.Release) error {
	return m.Called(ctx, r).Error(0)
}
func (m *MockRepo) FindByID(ctx context.Context, id string) (*domain.Release, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domain.Release), args.Error(1)
}
func (m *MockRepo) FindLatestByAppID(ctx context.Context, appID string) (*domain.Release, error) {
	args := m.Called(ctx, appID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Release), args.Error(1)
}

type MockBuilder struct{ mock.Mock }

func (m *MockBuilder) BuildImage(ctx context.Context, id string, sourcePath string, spec domain.ReleaseSpec) (string, string, error) {
	args := m.Called(ctx, id, sourcePath, spec)
	return args.String(0), args.String(1), args.Error(2)
}

type MockTrigger struct{ mock.Mock }

func (m *MockTrigger) TriggerReconcile(ctx context.Context, appID string) error {
	return m.Called(ctx, appID).Error(0)
}

type MockAppRepo struct{ mock.Mock }

func (m *MockAppRepo) FindByID(ctx context.Context, id string) (*appDomain.Application, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*appDomain.Application), args.Error(1)
}

func (m *MockAppRepo) Save(ctx context.Context, app *appDomain.Application) error {
	return m.Called(ctx, app).Error(0)
}

func (m *MockAppRepo) FindAll(ctx context.Context, projectID string, page, pageSize int) ([]*appDomain.Application, int64, error) {
	args := m.Called(ctx, projectID, page, pageSize)
	return args.Get(0).([]*appDomain.Application), args.Get(1).(int64), args.Error(2)
}

func (m *MockAppRepo) CountByProjectID(ctx context.Context, projectID string) (int64, error) {
	args := m.Called(ctx, projectID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockAppRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

type MockGitService struct{ mock.Mock }

func (m *MockGitService) Clone(ctx context.Context, url, commit, path string) error {
	return m.Called(ctx, url, commit, path).Error(0)
}

func (m *MockGitService) ResolveHead(
	ctx context.Context,
	repoURL string,
	branch string,
) (string, error) {

	args := m.Called(ctx, repoURL, branch)

	return args.String(0), args.Error(1)
}

func TestCreateRelease(t *testing.T) {
	repo := new(MockRepo)
	builder := new(MockBuilder)
	trigger := new(MockTrigger)
	appRepo := new(MockAppRepo) // Mới
	git := new(MockGitService)

	svc := &releaseServiceImpl{
		repo:    repo,
		builder: builder,
		trigger: trigger,
		appRepo: appRepo,
		git:     git,
	}

	t.Run("should increment version and save new release", func(t *testing.T) {
		appID := "test-app"
		req := ports.CreateReleaseReq{GitCommit: "abc"}

		appRepo.On("FindByID", mock.Anything, appID).Return(&appDomain.Application{
			Metadata: projDomain.ObjectMeta{ID: appID},
			Spec: appDomain.AppSpec{
				RepoURL: "https://github.com/example/repo.git",
			},
		}, nil)

		// Giả lập đã có bản release version 1
		existingRel := &domain.Release{Version: 1}
		repo.On("FindLatestByAppID", mock.Anything, appID).Return(existingRel, nil)

		// Kỳ vọng hàm Save sẽ được gọi với bản release có Version = 2
		repo.On("Save", mock.Anything, mock.MatchedBy(func(r *domain.Release) bool {
			return r.Version == 2 && r.AppID == appID
		})).Return(nil)

		// processBuild runs in a goroutine inside CreateRelease; mock these calls to avoid panic.
		repo.On("Save", mock.Anything, mock.Anything).Return(nil)
		git.On("Clone", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
			Return(errors.New("clone failed in test"))

		// Thực thi
		rel, err := svc.CreateRelease(context.Background(), appID, req)

		// Kiểm tra
		assert.NoError(t, err)
		assert.Equal(t, 2, rel.Version)
		repo.AssertExpectations(t)
	})
}

func TestProcessBuild_Success(t *testing.T) {
	repo := new(MockRepo)
	builder := new(MockBuilder)
	trigger := new(MockTrigger)
	appRepo := new(MockAppRepo)
	git := new(MockGitService)

	svc := &releaseServiceImpl{
		repo:    repo,
		builder: builder,
		trigger: trigger,
		appRepo: appRepo,
		git:     git,
	}

	rel := &domain.Release{
		Metadata: projDomain.ObjectMeta{ID: "rel-1"},
		AppID:    "app-123",
		Spec:     domain.ReleaseSpec{Builder: "base"},
	}

	// 1. Kỳ vọng cập nhật trạng thái "Building"
	repo.On("Save", mock.Anything, mock.MatchedBy(func(r *domain.Release) bool {
		return r.Status.Phase == "Building"
	})).Return(nil).Once()

	appRepo.On("FindByID", mock.Anything, "app-123").
		Return(&appDomain.Application{
			Metadata: projDomain.ObjectMeta{ID: "app-123"},
		}, nil)

	git.On("Clone", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	builder.On(
		"BuildImage",
		mock.Anything,
		"rel-1",
		mock.Anything,
		rel.Spec,
	).Return("docker.io/my-app:v1", "/logs/v1.log", nil)

	// 3. Kỳ vọng cập nhật trạng thái "Ready" kèm ImageURI
	repo.On("Save", mock.Anything, mock.MatchedBy(func(r *domain.Release) bool {
		return r.Status.Phase == "Ready" && r.Status.ImageURI == "docker.io/my-app:v1"
	})).Return(nil).Once()

	trigger.On("TriggerReconcile", mock.Anything, "app-123").Return(nil)

	// Thực thi trực tiếp hàm xử lý build
	svc.processBuild(context.Background(), rel)

	// Kiểm tra tất cả các kỳ vọng đã được thực hiện
	repo.AssertExpectations(t)
	builder.AssertExpectations(t)
	trigger.AssertExpectations(t)
	appRepo.AssertExpectations(t)
	git.AssertExpectations(t)
}

func TestProcessBuild_Failed(t *testing.T) {
	repo := new(MockRepo)
	builder := new(MockBuilder)
	trigger := new(MockTrigger)
	appRepo := new(MockAppRepo)
	git := new(MockGitService)

	svc := &releaseServiceImpl{
		repo:    repo,
		builder: builder,
		trigger: trigger,
		appRepo: appRepo,
		git:     git,
	}

	rel := &domain.Release{Metadata: projDomain.ObjectMeta{ID: "rel-1"}, AppID: "app-123"}

	repo.On("Save", mock.Anything, mock.Anything).Return(nil) // Building

	appRepo.On("FindByID", mock.Anything, "app-123").
		Return(&appDomain.Application{}, nil)

	git.On("Clone", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	builder.On(
		"BuildImage",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	).Return("", "/logs/error.log", errors.New("oom killed"))

	// Lưu trạng thái Failed
	repo.On("Save", mock.Anything, mock.MatchedBy(func(r *domain.Release) bool {
		return r.Status.Phase == "Failed"
	})).Return(nil)

	svc.processBuild(context.Background(), rel)

	// TRIGGER KHÔNG ĐƯỢC PHÉP GỌI
	trigger.AssertNotCalled(t, "TriggerReconcile", mock.Anything, mock.Anything)
}
