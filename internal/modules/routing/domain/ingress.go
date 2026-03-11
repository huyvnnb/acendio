package domain


type Ingress struct {
	ID        string
	AppID     string
	
	Spec      IngressSpec
	Status    IngressStatus
}

type IngressSpec struct {
	Domains []string
	TLS     bool     // Cần HTTPS không?
}

type IngressStatus struct {
	Phase         string // "Pending", "Configured", "Error"
	ActiveDomains []string // Những domain đã setup SSL xong
}