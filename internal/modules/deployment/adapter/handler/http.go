package handler

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/huyvnnb/acendio/internal/modules/deployment/ports"
)

type DeploymentHandler struct {
	service ports.DeploymentService
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

func NewDeploymentHandler(service ports.DeploymentService) *DeploymentHandler {
	return &DeploymentHandler{service: service}
}

// Apply godoc
// @Summary Apply deployment
// @Tags deployment
// @Accept json
// @Produce json
// @Param request body ApplyDeploymentReq true "Apply deployment request"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/deploy/apply [post]
// POST /deployments/apply
func (h *DeploymentHandler) Apply(c *gin.Context) {
	var httpReq ApplyDeploymentReq
	if err := c.ShouldBindJSON(&httpReq); err != nil {
		log.Println("bind error:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	err := h.service.ApplyDeployment(c.Request.Context(), httpReq.AppID, httpReq.ReleaseID)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		switch {
		case strings.Contains(errMsg, "not found"), strings.Contains(errMsg, "cannot found"):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case strings.Contains(errMsg, "invalid"), strings.Contains(errMsg, "required"):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deployment initiated successfully"})
}

// Scale godoc
// @Summary Scale deployed workload
// @Tags deployment
// @Accept json
// @Produce json
// @Param request body ScaleWorkloadReq true "Scale request"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/deploy/scale [post]
// POST /deployments/scale
func (h *DeploymentHandler) Scale(c *gin.Context) {
	var req ScaleWorkloadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.Scale(c.Request.Context(), req.AppID, req.Replicas)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "not exist") || strings.Contains(errMsg, "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Scaling request received"})
}

// GetStatus godoc
// @Summary Get deployment status
// @Tags deployment
// @Produce json
// @Param appID path string true "App ID"
// @Success 200 {object} gin.H
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/deploy/{appID}/status [get]
// GET /deployments/:appID/status
func (h *DeploymentHandler) GetStatus(c *gin.Context) {
	appID := c.Param("appID")
	status, err := h.service.GetStatus(c.Request.Context(), appID)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "not found") || strings.Contains(errMsg, "record not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Workload status not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)

}

// Reconcile godoc
// @Summary Trigger reconcile manually
// @Tags deployment
// @Produce json
// @Param appID path string true "App ID"
// @Success 202 {object} MessageResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/deploy/{appID}/reconcile [post]
func (h *DeploymentHandler) Reconcile(c *gin.Context) {
	appID := c.Param("appID")

	err := h.service.TriggerReconcile(c.Request.Context(), appID)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "no release found") || strings.Contains(errMsg, "not ready") {
			c.JSON(http.StatusConflict, gin.H{"error": errMsg})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": errMsg})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"message": "Reconcile triggered successfully"})
}
