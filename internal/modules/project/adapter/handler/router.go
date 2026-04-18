package handler

import "github.com/gin-gonic/gin"

func RegisterProjectRoutes(r *gin.RouterGroup, h *ProjectHandler) {
	projects := r.Group("/projects")
	{
		projects.POST("", h.CreateProject)
		projects.GET("", h.ListProjects)
		projects.GET("/:projectID", h.GetProject)
		projects.PUT("/:projectID", h.UpdateProject)
		projects.DELETE("/:projectID", h.DeleteProject)
	}
}
