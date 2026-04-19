package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/huyvnnb/acendio/internal/modules/project/domain"
	"github.com/huyvnnb/acendio/internal/modules/project/ports"
)

type ProjectHandler struct {
	service ports.ProjectService
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type CreateProjectResponse struct {
	ID string `json:"id"`
}

type ProjectListResponse struct {
	Items []*domain.Project `json:"items"`
	Meta  ProjectListMeta   `json:"meta"`
}

type ProjectListMeta struct {
	Page int `json:"page"`
	Size int `json:"size"`
}

func NewProjectHandler(service ports.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

// CreateProject godoc
// @Summary Create project
// @Description Create a logical project to group apps and shared resources
// @Tags projects
// @Accept json
// @Produce json
// @Param request body CreateProjectReq true "Create project payload"
// @Success 201 {object} CreateProjectResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/projects [post]
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var req CreateProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	projectID, err := h.service.CreateProject(c.Request.Context(), req.Name, req.Description)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrProjectNameAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, domain.ErrProjectNameEmpty), errors.Is(err, domain.ErrProjectNameInvalid):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, CreateProjectResponse{ID: projectID})
}

// GetProject godoc
// @Summary Get project by ID
// @Tags projects
// @Produce json
// @Param projectID path string true "Project ID"
// @Success 200 {object} domain.Project
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/projects/{projectID} [get]
func (h *ProjectHandler) GetProject(c *gin.Context) {
	projectID := c.Param("projectID")

	project, err := h.service.GetProject(c.Request.Context(), projectID)
	if err != nil {
		if errors.Is(err, domain.ErrProjectNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, project)
}

// ListProjects godoc
// @Summary List projects
// @Tags projects
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} ProjectListResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/projects [get]
func (h *ProjectHandler) ListProjects(c *gin.Context) {
	page := parseQueryInt(c.DefaultQuery("page", "1"), 1)
	pageSize := parseQueryInt(c.DefaultQuery("page_size", "10"), 10)

	if pageSize > 100 {
		pageSize = 100
	}

	projects, err := h.service.ListProjects(c.Request.Context(), int64(page), int64(pageSize))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ProjectListResponse{
		Items: projects,
		Meta: ProjectListMeta{
			Page: page,
			Size: pageSize,
		},
	})
}

// UpdateProject godoc
// @Summary Update project
// @Description Update project name and description
// @Tags projects
// @Accept json
// @Produce json
// @Param projectID path string true "Project ID"
// @Param request body UpdateProjectReq true "Update project payload"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/projects/{projectID} [put]
func (h *ProjectHandler) UpdateProject(c *gin.Context) {
	projectID := c.Param("projectID")

	var req UpdateProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.UpdateProject(c.Request.Context(), projectID, req.Name, req.Description)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrProjectNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, domain.ErrProjectNameAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, domain.ErrProjectNameEmpty), errors.Is(err, domain.ErrProjectNameInvalid):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, MessageResponse{Message: "project updated"})
}

// DeleteProject godoc
// @Summary Delete project
// @Tags projects
// @Produce json
// @Param projectID path string true "Project ID"
// @Success 200 {object} MessageResponse
// @Failure 409 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/projects/{projectID} [delete]
func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	projectID := c.Param("projectID")

	err := h.service.DeleteProject(c.Request.Context(), projectID)
	if err != nil {
		if errors.Is(err, domain.ErrProjectNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, domain.ErrProjectHasApps) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, MessageResponse{Message: "project deleted"})
}

func parseQueryInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
