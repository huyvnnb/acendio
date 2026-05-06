package domain

import (
	"fmt"
	"strings"

	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type Database struct {
	Metadata  shared.ObjectMeta `json:"metadata"`
	ProjectID string            `json:"project_id"`
	Spec      DatabaseSpec      `json:"spec"`
	Status    DatabaseStatus    `json:"status"`
}

type DatabaseSpec struct {
	Engine   DatabaseType    `json:"engine"`  // "postgres", "mysql"
	Version  string          `json:"version"` // "13", "8"
	Managed  *ManagedConfig  `json:"managed,omitempty"`
	External *ExternalConfig `json:"external,omitempty"`
}

type ManagedConfig struct {
	DatabaseName string         `json:"database_name"`
	Auth         DatabaseAuth   `json:"auth"`
	Resources    ResourceLimits `json:"resources"`
	StorageSize  int            `json:"storage_size"`
}

type ExternalConfig struct {
	Host string       `json:"host"`
	Port int          `json:"port"`
	Auth DatabaseAuth `json:"auth"`
}

type ResourceLimits struct {
	CPU    int `json:"cpu"`    // "0.5" core
	Memory int `json:"memory"` // "512Mi"
}

type DatabaseStatus struct {
	Phase      DatabasePhase `json:"phase"`
	Message    string        `json:"message"`
	InternalIP string        `json:"internal_ip"`
	Endpoint   string        `json:"endpoint"`
}

type DatabaseAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type DatabaseType string

const (
	Postgres DatabaseType = "postgres"
	MySQL    DatabaseType = "mysql"
	Redis    DatabaseType = "redis"
)

type DatabasePhase string

const (
	DatabasePending      DatabasePhase = "Pending"
	DatabaseProvisioning DatabasePhase = "Provisioning"
	DatabaseRunning      DatabasePhase = "Running"
	DatabaseDeleting     DatabasePhase = "Deleting"
	DatabaseFailed       DatabasePhase = "Failed"
)

func (db *Database) Validate() error {
	if db.Spec.Engine == "" {
		return fmt.Errorf("engine is required")
	}
	if db.Spec.Version == "" {
		return fmt.Errorf("version is required")
	}
	if db.Spec.Managed != nil && db.Spec.External != nil {
		return fmt.Errorf("cannot specify both managed and external config")
	}
	if db.Spec.Managed == nil && db.Spec.External == nil {
		return fmt.Errorf("must specify either managed or external config")
	}
	if db.Spec.Managed != nil {
		if db.Spec.Managed.DatabaseName == "" {
			return fmt.Errorf("database name is required for managed databases")
		}
		if db.Spec.Managed.Auth.Username == "" || db.Spec.Managed.Auth.Password == "" {
			return fmt.Errorf("username and password are required for managed databases")
		}
		if db.Spec.Managed.Resources.CPU == 0 || db.Spec.Managed.Resources.Memory == 0 {
			return fmt.Errorf("cpu and memory resources are required for managed databases")
		}
		if db.Spec.Managed.StorageSize == 0 {
			return fmt.Errorf("storage size is required for managed databases")
		}
		if strings.ContainsAny(db.Spec.Managed.DatabaseName, " !@#$%^&*()") {
			return fmt.Errorf("database name contains invalid characters")
		}
	}
	if db.Spec.External != nil {
		if db.Spec.External.Host == "" {
			return fmt.Errorf("host is required for external databases")
		}
		if db.Spec.External.Port == 0 {
			return fmt.Errorf("port is required for external databases")
		}
		if db.Spec.External.Auth.Username == "" || db.Spec.External.Auth.Password == "" {
			return fmt.Errorf("username and password are required for external databases")
		}
		if db.Spec.External.Port < 1 || db.Spec.External.Port > 65535 {
			return fmt.Errorf("invalid port: must be between 1 and 65535")
		}
	}
	return nil
}
