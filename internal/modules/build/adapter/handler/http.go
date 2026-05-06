package handler

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/huyvnnb/acendio/internal/modules/build/ports"
)

type BuildHandler struct {
	service ports.ReleaseService
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func NewBuildHandler(service ports.ReleaseService) *BuildHandler {
	return &BuildHandler{service: service}
}

// CreateBuild godoc
// @Summary Trigger a build release
// @Tags releases
// @Accept json
// @Produce json
// @Param appID path string true "App ID"
// @Param request body CreateReleaseHTTPReq true "Build request"
// @Success 201 {object} gin.H
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/release/{appID} [post]
func (h *BuildHandler) CreateBuild(c *gin.Context) {
	appID := c.Param("appID")
	var httpReq CreateReleaseHTTPReq

	if err := c.ShouldBindJSON(&httpReq); err != nil {
		log.Println("bind error:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Build configuration is invalid"})
		return
	}

	req := ports.CreateReleaseReq{
		GitCommit: httpReq.GitCommit,
		GitBranch: httpReq.GitBranch,
		Builder:   httpReq.Builder,
	}

	release, err := h.service.CreateRelease(c.Request.Context(), appID, req)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		switch {
		case strings.Contains(errMsg, "not found"):
			c.JSON(http.StatusNotFound, gin.H{"error": "Cannot init build: " + err.Error()})
		case strings.Contains(errMsg, "required"), strings.Contains(errMsg, "invalid"):
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot init build: " + err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot init build: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, release)
}

// GetBuild godoc
// @Summary Get release by ID
// @Tags releases
// @Produce json
// @Param releaseID path string true "Release ID"
// @Success 200 {object} gin.H
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/release/{releaseID} [get]
func (h *BuildHandler) GetBuild(c *gin.Context) {
	releaseID := c.Param("releaseID")

	release, err := h.service.GetRelease(c.Request.Context(), releaseID)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Release not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, release)
}

// GetLatest godoc
// @Summary Get latest release by app
// @Tags releases
// @Produce json
// @Param appID path string true "App ID"
// @Success 200 {object} gin.H
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/release/latest/{appID} [get]
func (h *BuildHandler) GetLatest(c *gin.Context) {
	appID := c.Param("appID")

	release, err := h.service.GetLatestRelease(c.Request.Context(), appID)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "no releases found") || strings.Contains(errMsg, "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "No release found for this app"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, release)
}
