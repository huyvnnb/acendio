package http

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	dbcontroller "github.com/huyvnnb/acendio/internal/modules/database/controller"
	"github.com/huyvnnb/acendio/internal/modules/database/domain"
	"github.com/huyvnnb/acendio/internal/modules/database/ports"
)

type DatabaseHandler struct {
	service    ports.DatabaseService
	reconciler dbcontroller.Reconciler
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type DatabaseListResponse struct {
	Items []*domain.Database `json:"items"`
}

type CreateDatabaseReq struct {
	ProjectID string              `json:"project_id" binding:"required"`
	Name      string              `json:"name" binding:"required"`
	Engine    domain.DatabaseType `json:"engine" binding:"required"`
	Version   string              `json:"version" binding:"required"`
	Managed   *ManagedConfigReq   `json:"managed,omitempty"`
	External  *ExternalConfigReq  `json:"external,omitempty"`
}

type ManagedConfigReq struct {
	DatabaseName string `json:"database_name"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	CPU          int    `json:"cpu"`
	Memory       int    `json:"memory"`
	StorageSize  int    `json:"storage_size"`
}

type ExternalConfigReq struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type UpdateDatabaseReq struct {
	Engine   *domain.DatabaseType `json:"engine,omitempty"`
	Version  *string              `json:"version,omitempty"`
	Managed  *UpdateManagedReq    `json:"managed,omitempty"`
	External *UpdateExternalReq   `json:"external,omitempty"`
}

type UpdateManagedReq struct {
	CPU         *int    `json:"cpu,omitempty"`
	Memory      *int    `json:"memory,omitempty"`
	StorageSize *int    `json:"storage_size,omitempty"`
	Password    *string `json:"password,omitempty"`
}

type UpdateExternalReq struct {
	Host     *string `json:"host,omitempty"`
	Port     *int    `json:"port,omitempty"`
	Username *string `json:"username,omitempty"`
	Password *string `json:"password,omitempty"`
}

func NewDatabaseHandler(service ports.DatabaseService, reconciler dbcontroller.Reconciler) *DatabaseHandler {
	return &DatabaseHandler{service: service, reconciler: reconciler}
}

// CreateDatabase godoc
// @Summary Create database
// @Tags databases
// @Accept json
// @Produce json
// @Param request body CreateDatabaseReq true "Create database payload"
// @Success 201 {object} domain.Database
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/databases [post]
func (h *DatabaseHandler) CreateDatabase(c *gin.Context) {
	var req CreateDatabaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("database.create bind_json_error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if strings.TrimSpace(req.ProjectID) == "" {
		log.Print("database.create missing_project_id")
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}
	if req.Managed != nil && req.External != nil {
		log.Printf("database.create invalid_config project_id=%s name=%s", req.ProjectID, req.Name)
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot specify both managed and external config"})
		return
	}
	if req.Managed == nil && req.External == nil {
		log.Printf("database.create missing_config project_id=%s name=%s", req.ProjectID, req.Name)
		c.JSON(http.StatusBadRequest, gin.H{"error": "must specify either managed or external config"})
		return
	}

	params := domain.CreateDatabaseParams{
		Name:    req.Name,
		Engine:  req.Engine,
		Version: req.Version,
	}
	if req.Managed != nil {
		params.Managed = &domain.ManagedInput{
			DatabaseName: req.Managed.DatabaseName,
			Username:     req.Managed.Username,
			Password:     req.Managed.Password,
			CPU:          req.Managed.CPU,
			Memory:       req.Managed.Memory,
			StorageSize:  req.Managed.StorageSize,
		}
	}
	if req.External != nil {
		params.External = &domain.ExternalInput{
			Host:     req.External.Host,
			Port:     req.External.Port,
			Username: req.External.Username,
			Password: req.External.Password,
		}
	}

	log.Printf("database.create start project_id=%s name=%s engine=%s", req.ProjectID, req.Name, req.Engine)
	db, err := h.service.Create(c.Request.Context(), req.ProjectID, &params)
	if err != nil {
		if errors.Is(err, domain.ErrDatabaseAlreadyExists) || strings.Contains(strings.ToLower(err.Error()), "unique") {
			log.Printf("database.create conflict project_id=%s name=%s err=%v", req.ProjectID, req.Name, err)
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		if isDatabaseBadRequest(err) {
			log.Printf("database.create bad_request project_id=%s name=%s err=%v", req.ProjectID, req.Name, err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Printf("database.create error project_id=%s name=%s err=%v", req.ProjectID, req.Name, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("database.create success project_id=%s id=%s", req.ProjectID, db.Metadata.ID)

	c.JSON(http.StatusCreated, db)
}

// GetDatabase godoc
// @Summary Get database by ID
// @Tags databases
// @Produce json
// @Param id path string true "Database ID"
// @Param project_id query string true "Project ID"
// @Success 200 {object} domain.Database
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/databases/{id} [get]
func (h *DatabaseHandler) GetDatabase(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		log.Print("database.get missing_project_id")
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	id := c.Param("id")
	log.Printf("database.get start project_id=%s id=%s", projectID, id)
	db, err := h.service.GetByID(c.Request.Context(), projectID, id)
	if err != nil {
		if errors.Is(err, domain.ErrDatabaseNotFound) {
			log.Printf("database.get not_found project_id=%s id=%s", projectID, id)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Printf("database.get error project_id=%s id=%s err=%v", projectID, id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, db)
}

// ListDatabases godoc
// @Summary List databases by project
// @Tags databases
// @Produce json
// @Param project_id query string true "Project ID"
// @Success 200 {object} DatabaseListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/databases [get]
func (h *DatabaseHandler) ListDatabases(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		log.Print("database.list missing_project_id")
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	log.Printf("database.list start project_id=%s", projectID)
	dbs, err := h.service.ListByProject(c.Request.Context(), projectID)
	if err != nil {
		log.Printf("database.list error project_id=%s err=%v", projectID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("database.list success project_id=%s count=%d", projectID, len(dbs))

	c.JSON(http.StatusOK, DatabaseListResponse{Items: dbs})
}

// ReconcileDatabases godoc
// @Summary Trigger database reconcile manually
// @Tags databases
// @Produce json
// @Success 202 {object} MessageResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/databases/reconcile [post]
func (h *DatabaseHandler) ReconcileDatabases(c *gin.Context) {
	log.Print("database.reconcile start")
	if err := h.reconciler.Reconcile(c.Request.Context()); err != nil {
		log.Printf("database.reconcile error err=%v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Print("database.reconcile success")
	c.JSON(http.StatusAccepted, MessageResponse{Message: "database reconcile triggered"})
}

// UpdateDatabase godoc
// @Summary Update database
// @Tags databases
// @Accept json
// @Produce json
// @Param id path string true "Database ID"
// @Param project_id query string true "Project ID"
// @Param request body UpdateDatabaseReq true "Update database payload"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/databases/{id} [patch]
func (h *DatabaseHandler) UpdateDatabase(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		log.Print("database.update missing_project_id")
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	var req UpdateDatabaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("database.update bind_json_error project_id=%s err=%v", projectID, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Managed != nil && req.External != nil {
		log.Printf("database.update invalid_config project_id=%s", projectID)
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot update both managed and external config"})
		return
	}
	if req.Managed == nil && req.External == nil && req.Engine == nil && req.Version == nil {
		log.Printf("database.update no_fields project_id=%s", projectID)
		c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
		return
	}

	id := c.Param("id")
	var err error
	log.Printf("database.update start project_id=%s id=%s", projectID, id)

	switch {
	case req.Managed != nil:
		params := domain.UpdateManagedDatabaseParams{
			Engine:      req.Engine,
			Version:     req.Version,
			CPU:         req.Managed.CPU,
			Memory:      req.Managed.Memory,
			StorageSize: req.Managed.StorageSize,
			Password:    req.Managed.Password,
		}
		err = h.service.UpdateManaged(c.Request.Context(), projectID, id, params)
	case req.External != nil:
		params := domain.UpdateExternalDatabaseParams{
			Engine:   req.Engine,
			Version:  req.Version,
			Host:     req.External.Host,
			Port:     req.External.Port,
			Username: req.External.Username,
			Password: req.External.Password,
		}
		err = h.service.UpdateExternal(c.Request.Context(), projectID, id, params)
	default:
		db, fetchErr := h.service.GetByID(c.Request.Context(), projectID, id)
		if fetchErr != nil {
			if errors.Is(fetchErr, domain.ErrDatabaseNotFound) {
				log.Printf("database.update not_found project_id=%s id=%s", projectID, id)
				c.JSON(http.StatusNotFound, gin.H{"error": fetchErr.Error()})
				return
			}
			log.Printf("database.update get_error project_id=%s id=%s err=%v", projectID, id, fetchErr)
			c.JSON(http.StatusInternalServerError, gin.H{"error": fetchErr.Error()})
			return
		}

		if db.Spec.Managed != nil {
			err = h.service.UpdateManaged(c.Request.Context(), projectID, id, domain.UpdateManagedDatabaseParams{
				Engine:  req.Engine,
				Version: req.Version,
			})
		} else {
			err = h.service.UpdateExternal(c.Request.Context(), projectID, id, domain.UpdateExternalDatabaseParams{
				Engine:  req.Engine,
				Version: req.Version,
			})
		}
	}

	if err != nil {
		if errors.Is(err, domain.ErrDatabaseNotFound) {
			log.Printf("database.update not_found project_id=%s id=%s", projectID, id)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if isDatabaseBadRequest(err) {
			log.Printf("database.update bad_request project_id=%s id=%s err=%v", projectID, id, err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Printf("database.update error project_id=%s id=%s err=%v", projectID, id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("database.update success project_id=%s id=%s", projectID, id)

	c.JSON(http.StatusOK, MessageResponse{Message: "database updated"})
}

// DeleteDatabase godoc
// @Summary Delete database
// @Tags databases
// @Produce json
// @Param id path string true "Database ID"
// @Param project_id query string true "Project ID"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/databases/{id} [delete]
func (h *DatabaseHandler) DeleteDatabase(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		log.Print("database.delete missing_project_id")
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	id := c.Param("id")
	log.Printf("database.delete start project_id=%s id=%s", projectID, id)
	if err := h.service.Delete(c.Request.Context(), projectID, id); err != nil {
		if errors.Is(err, domain.ErrDatabaseNotFound) {
			log.Printf("database.delete not_found project_id=%s id=%s", projectID, id)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if isDatabaseBadRequest(err) {
			log.Printf("database.delete bad_request project_id=%s id=%s err=%v", projectID, id, err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Printf("database.delete error project_id=%s id=%s err=%v", projectID, id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("database.delete success project_id=%s id=%s", projectID, id)

	c.JSON(http.StatusOK, MessageResponse{Message: "database deleted"})
}

func isDatabaseBadRequest(err error) bool {
	if errors.Is(err, domain.ErrInvalidEngine) || errors.Is(err, domain.ErrInvalidDatabaseType) {
		return true
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "required") || strings.Contains(msg, "invalid") || strings.Contains(msg, "must") || strings.Contains(msg, "cannot")
}
