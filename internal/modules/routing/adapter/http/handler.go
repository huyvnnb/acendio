package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/huyvnnb/acendio/internal/modules/routing/ports"
)

type RoutingHandler struct {
	service ports.IngressService
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

func NewRoutingHandler(ingressService ports.IngressService) *RoutingHandler {
	return &RoutingHandler{
		service: ingressService,
	}
}

// GetIngress godoc
// @Summary Get ingress configuration for app
// @Tags ingress
// @Produce json
// @Param appID path string true "App ID"
// @Success 200 {object} gin.H
// @Failure 404 {object} MessageResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ingress/{appID} [get]
func (h *RoutingHandler) GetIngress(c *gin.Context) {
	appID := c.Param("appID")

	ing, err := h.service.GetIngressByApp(c.Request.Context(), appID)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "not found") || strings.Contains(errMsg, "record not found") {
			c.JSON(http.StatusNotFound, gin.H{"message": "No ingress configuration found for this app"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if ing == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "No ingress configuration found for this app"})
		return
	}

	c.JSON(http.StatusOK, ing)
}

// ApplyIngress godoc
// @Summary Apply ingress configuration
// @Tags ingress
// @Accept json
// @Produce json
// @Param appID path string true "App ID"
// @Param request body ApplyIngressRequest true "Ingress request"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ingress/{appID} [post]
func (h *RoutingHandler) ApplyIngress(c *gin.Context) {
	appID := c.Param("appID")
	var httpReq ApplyIngressRequest
	if err := c.ShouldBindJSON(&httpReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	req := ports.ApplyIngressRequest{
		Domains:    httpReq.Domains,
		TargetPort: httpReq.TargetPort,
	}

	err := h.service.ApplyIngress(c.Request.Context(), appID, req)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "target port must be specified") || strings.Contains(errMsg, "at least one domain") || strings.Contains(errMsg, "invalid") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(errMsg, "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ingress applied successfully"})
}

// Sync godoc
// @Summary Sync ingress runtime routing
// @Tags ingress
// @Produce json
// @Param appID path string true "App ID"
// @Success 200 {object} MessageResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ingress/{appID}/sync [post]
func (h *RoutingHandler) Sync(c *gin.Context) {
	appID := c.Param("appID")

	err := h.service.Sync(c.Request.Context(), appID)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "not found") || strings.Contains(errMsg, "record not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Synchronization triggered successfully"})
}

// DeleteIngress godoc
// @Summary Delete ingress configuration
// @Tags ingress
// @Produce json
// @Param appID path string true "App ID"
// @Success 200 {object} MessageResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ingress/{appID} [delete]
func (h *RoutingHandler) DeleteIngress(c *gin.Context) {
	appID := c.Param("appID")

	err := h.service.ApplyIngress(c.Request.Context(), appID, ports.ApplyIngressRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ingress deleted successfully"})
}
