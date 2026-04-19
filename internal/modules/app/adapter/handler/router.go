package handler

import "github.com/gin-gonic/gin"

func RegisterAppRoutes(r *gin.RouterGroup, h *AppHandler) {
	apps := r.Group("/apps")
	{
		apps.POST("", h.CreateApp)
		apps.GET("", h.ListApps)
		apps.GET("/:id", h.GetApp)
		apps.PATCH("/:id/spec", h.UpdateSpec)
		apps.DELETE("/:id", h.DeleteApp)
	}
}
