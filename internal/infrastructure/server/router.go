package server

import (
    "github.com/gin-gonic/gin"
    appHttp "github.com/huyvnnb/acendio/internal/modules/app/adapter/handler"
    buildHttp "github.com/huyvnnb/acendio/internal/modules/build/adapter/handler"
    deployHttp "github.com/huyvnnb/acendio/internal/modules/deployment/adapter/handler"
    
)

func NewRouter(appH *appHttp.AppHandler, buildH *buildHttp.BuildHandler, deployH *deployHttp.DeploymentHandler) *gin.Engine {
    r := gin.Default()

    v1 := r.Group("/api/v1")
    
    // Gọi hàm đăng ký route của từng module
    appHttp.RegisterAppRoutes(v1, appH)
    buildHttp.RegisterBuildRoutes(v1, buildH)
    deployHttp.RegisterDeployRoutes(v1, deployH)

    
    return r
}