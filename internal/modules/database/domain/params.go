package domain

type CreateDatabaseParams struct {
	Name    string       `json:"name"`
	Engine  DatabaseType `json:"engine"`
	Version string       `json:"version"`

	// User phải chọn 1 trong 2 cấu hình này
	Managed  *ManagedInput  `json:"managed,omitempty"`
	External *ExternalInput `json:"external,omitempty"`
}

type ManagedInput struct {
	DatabaseName string `json:"database_name"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	CPU          int    `json:"cpu"`    // "0.5"
	Memory       int    `json:"memory"` // "512Mi"
	StorageSize  int    `json:"storage_size"`
}

type ExternalInput struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type UpdateManagedDatabaseParams struct {
	Engine                   *DatabaseType
	Version                  *string
	CPU, Memory, StorageSize *int
	Password                 *string
}

type UpdateExternalDatabaseParams struct {
	Engine   *DatabaseType
	Version  *string
	Host     *string
	Port     *int
	Username *string
	Password *string
}
