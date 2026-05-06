package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	appHttp "github.com/huyvnnb/acendio/internal/modules/app/adapter/handler"
	buildHttp "github.com/huyvnnb/acendio/internal/modules/build/adapter/handler"
	dbHttp "github.com/huyvnnb/acendio/internal/modules/database/adapter/http"
	deployHttp "github.com/huyvnnb/acendio/internal/modules/deployment/adapter/handler"
	projectHttp "github.com/huyvnnb/acendio/internal/modules/project/adapter/handler"
	routingHttp "github.com/huyvnnb/acendio/internal/modules/routing/adapter/http"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(
	appH *appHttp.AppHandler,
	buildH *buildHttp.BuildHandler,
	dbH *dbHttp.DatabaseHandler,
	deployH *deployHttp.DeploymentHandler,
	projectH *projectHttp.ProjectHandler,
	routingH *routingHttp.RoutingHandler,
) *gin.Engine {

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")

	// Gọi hàm đăng ký route của từng module
	appHttp.RegisterAppRoutes(v1, appH)
	buildHttp.RegisterBuildRoutes(v1, buildH)
	dbHttp.RegisterDatabaseRoutes(v1, dbH)
	deployHttp.RegisterDeployRoutes(v1, deployH)
	projectHttp.RegisterProjectRoutes(v1, projectH)
	routingHttp.RegisterRoutingRoutes(v1, routingH)

	return r
}
