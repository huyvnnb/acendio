package domain

type AppSpec struct {
	ProjectID    string            `json:"project_id"`
	RepoURL      string            `json:"repo_url"`
	Branch       string            `json:"branch"`
	TargetCommit string            `json:"target_commit"`
	BuildMethod  string            `json:"build_method"`
	EnvVars      map[string]string `json:"env_vars"`
	Replicas     int               `json:"replicas"`
	Port         int               `json:"port"`
}

type AppStatus struct {
	Phase string `json:"phase"`

	CurrentReleaseID string `json:"current_release_id,omitempty"`
	CurrentImageURI  string `json:"current_image_uri,omitempty"`

	AvailableReplicas int `json:"available_replicas"`

	Reason string `json:"reason,omitempty"`
}

type EnvVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
