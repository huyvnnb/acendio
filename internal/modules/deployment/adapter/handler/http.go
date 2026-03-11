package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/huyvnnb/acendio/internal/modules/deployment/ports"
)

type DeploymentHandler struct {
	service ports.DeploymentService
}

func NewDeploymentHandler(service ports.DeploymentService) *DeploymentHandler {
	return &DeploymentHandler{service: service}
}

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
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deployment initiated successfully"})
}

// POST /deployments/scale
func (h *DeploymentHandler) Scale(c *gin.Context) {
	var req ScaleWorkloadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.Scale(c.Request.Context(), req.AppID, req.Replicas)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Scaling request received"})
}

// GET /deployments/:appID/status
func (h *DeploymentHandler) GetStatus(c *gin.Context) {
	appID := c.Param("appID")
	status, err := h.service.GetStatus(c.Request.Context(), appID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workload status not found"})
		return
	}

	c.JSON(http.StatusOK, status)

}