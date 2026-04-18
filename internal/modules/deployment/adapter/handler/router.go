package handler

import "github.com/gin-gonic/gin"

func RegisterDeployRoutes(r *gin.RouterGroup, h *DeploymentHandler) {
	api := r.Group("/deploy")
	{
		api.POST("/apply", h.Apply)
		api.POST("/scale", h.Scale)
		api.POST("/:appID/reconcile", h.Reconcile)
		api.GET("/:appID/status", h.GetStatus)
	}
}
