package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/huyvnnb/acendio/internal/modules/app/domain"
	"github.com/huyvnnb/acendio/internal/modules/app/ports"
	projectDomain "github.com/huyvnnb/acendio/internal/modules/project/domain"
)

type AppHandler struct {
	service ports.AppService
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type AppListMeta struct {
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

type AppListResponse struct {
	Items []*domain.Application `json:"items"`
	Meta  AppListMeta           `json:"meta"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

func NewAppHandler(service ports.AppService) *AppHandler {
	return &AppHandler{service: service}
}

// CreateApp godoc
// @Summary Create a new app
// @Description Create an app definition from source repository settings
// @Tags apps
// @Accept json
// @Produce json
// @Param request body ports.CreateAppReq true "Create app payload"
// @Success 201 {object} domain.Application
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/apps [post]
func (h *AppHandler) CreateApp(c *gin.Context) {
	var req ports.CreateAppReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	app, err := h.service.CreateApp(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, projectDomain.ErrProjectNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "required") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, app)
}

// GetApp godoc
// @Summary Get app by ID
// @Tags apps
// @Produce json
// @Param id path string true "App ID"
// @Param project_id query string true "Project ID"
// @Success 200 {object} domain.Application
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/apps/{id} [get]
func (h *AppHandler) GetApp(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	id := c.Param("id")
	app, err := h.service.GetAppByID(c.Request.Context(), projectID, id)
	if err != nil {
		if errors.Is(err, domain.ErrAppNotFound) || errors.Is(err, projectDomain.ErrProjectNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, app)
}

// ListApps godoc
// @Summary List apps
// @Tags apps
// @Produce json
// @Param project_id query string true "Project ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} AppListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/apps [get]
func (h *AppHandler) ListApps(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", c.DefaultQuery("pageSize", "10"))

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize <= 0 {
		pageSize = 10
	}

	if pageSize > 100 {
		pageSize = 100
	}

	apps, total, err := h.service.ListApps(c.Request.Context(), projectID, page, pageSize)
	if err != nil {
		if errors.Is(err, projectDomain.ErrProjectNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "invalid") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items": apps,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"size":  pageSize,
		},
	})
}

// UpdateSpec godoc
// @Summary Update app spec
// @Description Update app runtime/build specification
// @Tags apps
// @Accept json
// @Produce json
// @Param id path string true "App ID"
// @Param project_id query string true "Project ID"
// @Param request body ports.UpdateSpecReq true "Update spec payload"
// @Success 200 {object} domain.Application
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/apps/{id}/spec [patch]
func (h *AppHandler) UpdateSpec(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	id := c.Param("id")
	var req ports.UpdateSpecReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	app, err := h.service.UpdateAppSpec(c.Request.Context(), projectID, id, req)
	if err != nil {
		if errors.Is(err, domain.ErrAppNotFound) || errors.Is(err, projectDomain.ErrProjectNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "invalid") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, app)
}

// DeleteApp godoc
// @Summary Delete app by ID
// @Tags apps
// @Produce json
// @Param id path string true "App ID"
// @Param project_id query string true "Project ID"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/apps/{id} [delete]
func (h *AppHandler) DeleteApp(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	id := c.Param("id")
	if err := h.service.DeleteApp(c.Request.Context(), projectID, id); err != nil {
		if errors.Is(err, domain.ErrAppNotFound) || errors.Is(err, projectDomain.ErrProjectNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, MessageResponse{Message: "app deleted"})
}
