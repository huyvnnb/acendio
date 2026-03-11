package handler

import "github.com/gin-gonic/gin"

func RegisterBuildRoutes(r *gin.RouterGroup, h *BuildHandler) {
	api := r.Group("/release")
	{
		api.POST("/:appID", h.CreateBuild)
		api.GET("/latest/:appID", h.GetLatest)
		api.GET("/:releaseID", h.GetBuild)
	}
}
