package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	dbcontroller "github.com/huyvnnb/acendio/internal/modules/database/controller"
	"github.com/huyvnnb/acendio/internal/modules/database/domain"
	"github.com/huyvnnb/acendio/internal/modules/database/ports"
)

type stubDatabaseService struct{}

func (s *stubDatabaseService) Create(ctx context.Context, projectID string, params *domain.CreateDatabaseParams) (*domain.Database, error) {
	return nil, nil
}

func (s *stubDatabaseService) GetByID(ctx context.Context, projectID string, id string) (*domain.Database, error) {
	return nil, nil
}

func (s *stubDatabaseService) ListByProject(ctx context.Context, projectID string) ([]*domain.Database, error) {
	return nil, nil
}

func (s *stubDatabaseService) UpdateManaged(ctx context.Context, projectID, id string, params domain.UpdateManagedDatabaseParams) error {
	return nil
}

func (s *stubDatabaseService) UpdateExternal(ctx context.Context, projectID, id string, params domain.UpdateExternalDatabaseParams) error {
	return nil
}

func (s *stubDatabaseService) Delete(ctx context.Context, projectID string, id string) error {
	return nil
}

type stubReconciler struct {
	called bool
	err    error
}

func (s *stubReconciler) Start(ctx context.Context) {}

func (s *stubReconciler) Reconcile(ctx context.Context) error {
	s.called = true
	return s.err
}

var _ ports.DatabaseService = (*stubDatabaseService)(nil)
var _ dbcontroller.Reconciler = (*stubReconciler)(nil)

func TestReconcileDatabases(t *testing.T) {
	gin.SetMode(gin.TestMode)
	reconciler := &stubReconciler{}
	handler := NewDatabaseHandler(&stubDatabaseService{}, reconciler)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/databases/reconcile", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.ReconcileDatabases(c)

	if !reconciler.called {
		t.Fatal("expected reconcile to be called")
	}
	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, w.Code)
	}
}
