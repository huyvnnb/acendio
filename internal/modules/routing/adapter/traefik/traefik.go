package traefik

type TraefikConfig struct {
	HTTP HTTPConfig `yaml:"http"`
}

type HTTPConfig struct {
	Routers  map[string]*Router  `yaml:"routers"`
	Services map[string]*Service `yaml:"services"`
}

type Router struct {
	Rule    string `yaml:"rule"`    // Ví dụ: Host(`app.127.0.0.1.nip.io`)
	Service string `yaml:"service"` // Tên của service bên dưới
	// Có thể thêm Middlewares, TLS ở đây sau này
}

type Service struct {
	LoadBalancer LoadBalancer `yaml:"loadBalancer"`
}

type LoadBalancer struct {
	Servers []Server `yaml:"servers"`
}

type Server struct {
	URL string `yaml:"url"` // Ví dụ: http://172.18.0.5:8080
}