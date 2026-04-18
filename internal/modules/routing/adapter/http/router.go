package http

import "github.com/gin-gonic/gin"

func RegisterRoutingRoutes(r *gin.RouterGroup, h *RoutingHandler) {
	api := r.Group("/ingress/:appID")
	{
		api.GET("", h.GetIngress)
		api.POST("", h.ApplyIngress)
		api.POST("/sync", h.Sync)
		api.DELETE("", h.DeleteIngress)
	}
}
