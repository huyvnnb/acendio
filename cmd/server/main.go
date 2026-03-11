package main

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	appHandler "github.com/huyvnnb/acendio/internal/modules/app/adapter/handler"
	appRepo "github.com/huyvnnb/acendio/internal/modules/app/adapter/repository"
	appService "github.com/huyvnnb/acendio/internal/modules/app/service"

	builder "github.com/huyvnnb/acendio/internal/modules/build/adapter/builder/cnb"
	"github.com/huyvnnb/acendio/internal/modules/build/adapter/git"
	buildHandler "github.com/huyvnnb/acendio/internal/modules/build/adapter/handler"
	buildRepo "github.com/huyvnnb/acendio/internal/modules/build/adapter/repository"
	buildService "github.com/huyvnnb/acendio/internal/modules/build/service"

	"github.com/huyvnnb/acendio/internal/infrastructure/server"
	driver "github.com/huyvnnb/acendio/internal/modules/deployment/adapter/driver/docker"
	deployService "github.com/huyvnnb/acendio/internal/modules/deployment/service"
	deployRepo "github.com/huyvnnb/acendio/internal/modules/deployment/adapter/repository"
	deployHandler "github.com/huyvnnb/acendio/internal/modules/deployment/adapter/handler"
)

func main() {
	db, err := gorm.Open(sqlite.Open("acendio.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// APP
	appRepo := appRepo.NewSQLiteRepository(db)
	
	
	// Build
	buildRepo := buildRepo.NewSQLiteRepository(db)
	cnbBuilder, err := builder.NewCNBBuilder("/tmp/acendio-builds")

	if err != nil {
		log.Fatal("Failed to initialize CNB Builder: ", err)
	}

	// Deployment
	driver, err := driver.NewDockerDriver()
	if err != nil {
		log.Fatal("Failed to initilize docker driver: %w", err)
	}
	wlRepo := deployRepo.NewSQLiteRepository(db)
	reconciler := deployService.NewReconciler(driver, wlRepo)
	deployService := deployService.NewDeploymentService(reconciler, wlRepo, appRepo, buildRepo)
	deployHandler := deployHandler.NewDeploymentHandler(deployService)

	appService := appService.NewAppService(appRepo, deployService)
	appHandler := appHandler.NewAppHandler(appService)


	gitService := git.NewGitService()

	buildService := buildService.NewReleaseService(buildRepo, appRepo, cnbBuilder, deployService, gitService)
	buildHandler := buildHandler.NewBuildHandler(buildService)

	r := server.NewRouter(appHandler, buildHandler, deployHandler)

	log.Println("Acendio PaaS API is running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}
