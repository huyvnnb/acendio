package http

type ApplyIngressRequest struct {
	Domains    []string `json:"domains" binding:"required,min=1"`
	TargetPort int      `json:"target_port" binding:"required,gt=0,lte=65535"`
}

type IngressResponse struct {
	AppID      string   `json:"app_id"`
	Domains    []string `json:"domains"`
	TargetPort int      `json:"target_port"`
	Status     string   `json:"status"` // "Active", "Pending", "Error"
	Message    string   `json:"message"`
	UpdatedAt  string   `json:"updated_at"`
}
