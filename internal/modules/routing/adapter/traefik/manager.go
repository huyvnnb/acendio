package traefik

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/huyvnnb/acendio/internal/modules/routing/domain"
	"github.com/huyvnnb/acendio/internal/modules/routing/ports"
	"gopkg.in/yaml.v3"
)

type traefikManager struct {
	configDir  string
	baseDomain string
}

func NewTraefikManager(configDir, baseDomain string) ports.ProxyManager {
	if baseDomain == "" {
		baseDomain = "127.0.0.1.nip.io"
	}
	return &traefikManager{configDir: configDir, baseDomain: baseDomain}
}

// Cleanup implements [ports.ProxyManager].
func (m *traefikManager) Cleanup(ctx context.Context, appID string) error {
	filename := fmt.Sprintf("%s/%s.yaml", m.configDir, appID)

	// Kiểm tra xem file có tồn tại không trước khi xóa
	if _, err := os.Stat(filename); err == nil {
		return os.Remove(filename)
	}
	return nil
}

// UpdateRouting implements [ports.ProxyManager].
func (m *traefikManager) UpdateRouting(ctx context.Context, ingress *domain.Ingress, ips []string) error {
	var servers []Server
	for _, ip := range ips {
		servers = append(servers, Server{
			URL: fmt.Sprintf("http://%s:%d", ip, ingress.Spec.TargetPort),
		})
	}

	content := TraefikConfig{
		HTTP: HTTPConfig{
			Routers: map[string]*Router{
				ingress.AppID: {
					Rule:    m.buildRule(ingress.Spec.Domains),
					Service: ingress.AppID,
				},
			},
			Services: map[string]*Service{
				ingress.AppID: {
					LoadBalancer: LoadBalancer{
						Servers: servers,
					},
				},
			},
		},
	}
	return m.writeYaml(ingress.AppID, content)
}

func (m *traefikManager) buildRule(domains []string) string {
	var rules []string
	for _, d := range domains {
		fullDomain := d
		if !strings.Contains(d, ".") {
			fullDomain = fmt.Sprintf("%s.%s", d, m.baseDomain)
		}
		rules = append(rules, fmt.Sprintf("Host(`%s`)", fullDomain))
	}
	return strings.Join(rules, " || ")
}

func (m *traefikManager) writeYaml(appID string, content TraefikConfig) error {
	data, err := yaml.Marshal(content)
	if err != nil {
		return err
	}
	filename := fmt.Sprintf("%s/%s.yaml", m.configDir, appID)
	return os.WriteFile(filename, data, 0644)
}
