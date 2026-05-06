package http

import "github.com/gin-gonic/gin"

func RegisterDatabaseRoutes(r *gin.RouterGroup, h *DatabaseHandler) {
	api := r.Group("/databases")
	{
		api.POST("", h.CreateDatabase)
		api.POST("/reconcile", h.ReconcileDatabases)
		api.GET("", h.ListDatabases)
		api.GET("/:id", h.GetDatabase)
		api.PATCH("/:id", h.UpdateDatabase)
		api.DELETE("/:id", h.DeleteDatabase)
	}
}
