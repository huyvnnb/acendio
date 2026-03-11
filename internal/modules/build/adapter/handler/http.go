package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/huyvnnb/acendio/internal/modules/build/ports"
)

type BuildHandler struct {
	service ports.ReleaseService
}

func NewBuildHandler(service ports.ReleaseService) *BuildHandler {
	return &BuildHandler{service: service}
}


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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot init build: " + err.Error()})
		return
	}

	// 3. Trả về 201 Created
	c.JSON(http.StatusCreated, release)
}

// GET /api/v1/releases/:releaseID
func (h *BuildHandler) GetBuild(c *gin.Context) {
	releaseID := c.Param("releaseID")

	release, err := h.service.GetRelease(c.Request.Context(), releaseID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Release not found"})
		return
	}

	c.JSON(http.StatusOK, release)
}

func (h *BuildHandler) GetLatest(c *gin.Context) {
    appID := c.Param("appID")
    
    release, err := h.service.GetLatestRelease(c.Request.Context(), appID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "No release found for this app"})
        return
    }

    c.JSON(http.StatusOK, release)
}