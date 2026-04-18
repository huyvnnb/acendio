package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/huyvnnb/acendio/internal/modules/app/domain"
	"github.com/huyvnnb/acendio/internal/modules/app/ports"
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
// @Success 200 {object} domain.Application
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/apps/{id} [get]
func (h *AppHandler) GetApp(c *gin.Context) {
	id := c.Param("id")
	app, err := h.service.GetAppByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
		return
	}
	c.JSON(http.StatusOK, app)
}

// ListApps godoc
// @Summary List apps
// @Tags apps
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} AppListResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/apps [get]
func (h *AppHandler) ListApps(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "10")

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

	apps, total, err := h.service.ListApps(c.Request.Context(), page, pageSize)
	if err != nil {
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
// @Param request body ports.UpdateSpecReq true "Update spec payload"
// @Success 200 {object} domain.Application
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/apps/{id}/spec [patch]
func (h *AppHandler) UpdateSpec(c *gin.Context) {
	id := c.Param("id")
	var req ports.UpdateSpecReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	app, err := h.service.UpdateAppSpec(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, app)
}
