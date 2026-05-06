package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	_ "github.com/huyvnnb/acendio/docs"

	appHandlerAdapter "github.com/huyvnnb/acendio/internal/modules/app/adapter/handler"
	appRepoAdapter "github.com/huyvnnb/acendio/internal/modules/app/adapter/repository"
	appServiceImpl "github.com/huyvnnb/acendio/internal/modules/app/service"

	builderAdapter "github.com/huyvnnb/acendio/internal/modules/build/adapter/builder/cnb"
	"github.com/huyvnnb/acendio/internal/modules/build/adapter/git"
	buildHandlerAdapter "github.com/huyvnnb/acendio/internal/modules/build/adapter/handler"
	buildRepoAdapter "github.com/huyvnnb/acendio/internal/modules/build/adapter/repository"
	buildServiceImpl "github.com/huyvnnb/acendio/internal/modules/build/service"

	dbHandlerAdapter "github.com/huyvnnb/acendio/internal/modules/database/adapter/http"
	dbRepoAdapter "github.com/huyvnnb/acendio/internal/modules/database/adapter/repository"
	dbControllerAdapter "github.com/huyvnnb/acendio/internal/modules/database/controller"
	dbServiceImpl "github.com/huyvnnb/acendio/internal/modules/database/service"

	"github.com/huyvnnb/acendio/internal/infrastructure/server"
	dockerDriverAdapter "github.com/huyvnnb/acendio/internal/modules/database/driver/docker"
	deployDriverAdapter "github.com/huyvnnb/acendio/internal/modules/deployment/adapter/driver/docker"
	deployHandlerAdapter "github.com/huyvnnb/acendio/internal/modules/deployment/adapter/handler"
	deployRepoAdapter "github.com/huyvnnb/acendio/internal/modules/deployment/adapter/repository"
	deployServiceImpl "github.com/huyvnnb/acendio/internal/modules/deployment/service"
	projectHandlerAdapter "github.com/huyvnnb/acendio/internal/modules/project/adapter/handler"
	projectRepoAdapter "github.com/huyvnnb/acendio/internal/modules/project/adapter/repository"
	projectServiceImpl "github.com/huyvnnb/acendio/internal/modules/project/service"

	routingHandlerAdapter "github.com/huyvnnb/acendio/internal/modules/routing/adapter/http"
	routingRepoAdapter "github.com/huyvnnb/acendio/internal/modules/routing/adapter/repository"
	proxyAdapter "github.com/huyvnnb/acendio/internal/modules/routing/adapter/traefik"
	routingServiceImpl "github.com/huyvnnb/acendio/internal/modules/routing/service"
)

const (
	defaultDBPath          = "acendio.db"
	defaultBuildWorkspace  = "/tmp/acendio-builds"
	defaultTraefikConfig   = "./traefik-configs"
	defaultBaseDomain      = "127.0.0.1.nip.io"
	defaultPort            = 8080
	defaultShutdownTimeout = 20 * time.Second
)

func getenv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func getenvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		log.Printf("invalid value for %s=%q, using default %d", key, v, fallback)
		return fallback
	}
	return parsed
}

// @title Acendio API
// @version 1.0
// @description Acendio PaaS API for app, build, deployment, and ingress management.
// @BasePath /
// @schemes http https
func main() {
	dbPath := getenv("ACENDIO_DB_PATH", defaultDBPath)
	buildWorkspace := getenv("ACENDIO_BUILD_WORKSPACE", defaultBuildWorkspace)
	traefikConfigDir := getenv("ACENDIO_TRAEFIK_CONFIG_DIR", defaultTraefikConfig)
	baseDomain := getenv("ACENDIO_BASE_DOMAIN", defaultBaseDomain)
	port := getenvInt("ACENDIO_PORT", defaultPort)

	if err := os.MkdirAll(buildWorkspace, 0755); err != nil {
		log.Fatalf("failed to create build workspace: %v", err)
	}
	if err := os.MkdirAll(traefikConfigDir, 0755); err != nil {
		log.Fatalf("failed to create traefik config directory: %v", err)
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to initialize SQL connection:", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(10 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	// APP
	appRepo, err := appRepoAdapter.NewSQLiteRepository(db)
	if err != nil {
		log.Fatal("Failed to initialize app repository:", err)
	}

	// Project
	projectRepo, err := projectRepoAdapter.NewSQLiteRepository(db)
	if err != nil {
		log.Fatal("Failed to initialize project repository:", err)
	}
	projectService := projectServiceImpl.NewProjectService(projectRepo, appRepo)
	projectHandler := projectHandlerAdapter.NewProjectHandler(projectService)

	// Database
	dbRepo, err := dbRepoAdapter.NewSQLiteRepository(db)
	if err != nil {
		log.Fatal("Failed to initialize database repository:", err)
	}
	dbService := dbServiceImpl.NewDatabaseService(dbRepo)
	dbDriver, err := dockerDriverAdapter.NewDockerDriver()
	if err != nil {
		log.Printf("Failed to initialize database docker driver: %v", err)
		log.Fatal("Failed to initialize database docker driver")
	}
	dbReconciler := dbControllerAdapter.NewDatabaseController(dbRepo, dbDriver, 0)
	dbHandler := dbHandlerAdapter.NewDatabaseHandler(dbService, dbReconciler)

	// Build
	buildRepo, err := buildRepoAdapter.NewSQLiteRepository(db)
	if err != nil {
		log.Fatal("Failed to initialize build repository:", err)
	}

	cnbBuilder, err := builderAdapter.NewCNBBuilder(buildWorkspace)

	if err != nil {
		log.Fatal("Failed to initialize CNB Builder: ", err)
	}

	// Deployment
	driver, err := deployDriverAdapter.NewDockerDriver()
	if err != nil {
		log.Fatal("Failed to initilize docker driver: ", err)
	}
	wlRepo, err := deployRepoAdapter.NewSQLiteRepository(db)
	if err != nil {
		log.Fatal("Failed to initialize deployment repository:", err)
	}
	reconciler := deployServiceImpl.NewReconciler(driver, wlRepo)
	deploymentService := deployServiceImpl.NewDeploymentService(reconciler, wlRepo, appRepo, buildRepo, driver)
	deploymentHandler := deployHandlerAdapter.NewDeploymentHandler(deploymentService)

	appService := appServiceImpl.NewAppService(appRepo, projectRepo, deploymentService)
	appHandler := appHandlerAdapter.NewAppHandler(appService)

	gitService := git.NewGitService()

	buildService := buildServiceImpl.NewReleaseService(buildRepo, appRepo, cnbBuilder, deploymentService, gitService)
	buildHandler := buildHandlerAdapter.NewBuildHandler(buildService)

	// Routing
	traefikManager := proxyAdapter.NewTraefikManager(traefikConfigDir, baseDomain)
	routingRepo, err := routingRepoAdapter.NewSQLiteRepository(db)
	if err != nil {
		log.Fatal("Failed to initialize routing repository:", err)
	}
	routingService := routingServiceImpl.NewRoutingService(routingRepo, deploymentService, traefikManager)
	routingHandler := routingHandlerAdapter.NewRoutingHandler(routingService)

	r := server.NewRouter(appHandler, buildHandler, dbHandler, deploymentHandler, projectHandler, routingHandler)

	httpServer := &http.Server{
		Addr:              ":" + strconv.Itoa(port),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), defaultShutdownTimeout)
		defer cancel()

		log.Printf("shutdown signal received, waiting up to %s", defaultShutdownTimeout)
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}()

	log.Printf("Acendio PaaS API is running on :%d", port)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("Failed to run server:", err)
	}

	log.Println("Server stopped")
}
