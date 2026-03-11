package docker

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	dockerClient "github.com/docker/docker/client"
	"github.com/huyvnnb/acendio/internal/modules/deployment/domain"
	"github.com/huyvnnb/acendio/internal/modules/deployment/ports"
	shared "github.com/huyvnnb/acendio/internal/modules/shared/domain"
)

type dockerDriver struct {
	cli *dockerClient.Client
}

func NewDockerDriver() (ports.ContainerDriver, error) {
	cli, err := dockerClient.NewClientWithOpts(dockerClient.FromEnv, dockerClient.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &dockerDriver{cli: cli}, nil
}

// CreateInstance implements [ports.ContainerDriver].
func (d *dockerDriver) CreateInstance(ctx context.Context, appID string, releaseID string, spec domain.WorkloadSpec) (domain.Instance, error) {
	labels := map[string]string{
		"acendio.app_id":     appID,
		"acendio.release_id": releaseID,
		"acendio.app_port":   fmt.Sprintf("%d", spec.Port),
	}

	config := &container.Config{
		Image:  spec.ImageURI,
		Labels: labels,
		Env:    d.mapToEnvSlice(spec.EnvVars),
	}

	resp, err := d.cli.ContainerCreate(ctx, config, nil, nil, nil, "")

	if err != nil {
		return domain.Instance{}, err
	}

	if err := d.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return domain.Instance{}, err
	}

	inspect, _ := d.cli.ContainerInspect(ctx, resp.ID)

	var ip string
	for _, net := range inspect.NetworkSettings.Networks {
		ip = net.IPAddress
		break
	}

	return domain.Instance{
		Metadata: shared.ObjectMeta{
			ID:        resp.ID,
			Labels:    labels,
			CreatedAt: time.Now(),
		},
		AppID:     appID,
		ReleaseID: releaseID,
		IP:        ip,
		State:     "running",
	}, nil

}

// ListInstances implements [ports.ContainerDriver].
func (d *dockerDriver) ListInstances(ctx context.Context, appID string) ([]domain.Instance, error) {
	args := filters.NewArgs()
	args.Add("label", fmt.Sprintf("acendio.app_id=%s", appID))

	containers, err := d.cli.ContainerList(ctx, container.ListOptions{
		Filters: args,
		All:     true,
	})

	log.Printf("[DockerDriver] ListInstances for appID=%s, found %d containers", appID, len(containers))

	if err != nil {
		return nil, err
	}

	var instances []domain.Instance
	for _, c := range containers {
		log.Printf("[Docker Driver] Processing container: %s, Labels: %s", c.ID, c.Labels["acendio.app_id"])
		
		if c.Labels["acendio.app_id"] != appID {
			continue
		}

		startedAt := time.Unix(c.Created, 0)

		instances = append(instances, domain.Instance{
			Metadata: shared.ObjectMeta{
				ID:     c.ID,
				Labels: c.Labels,
			},
			AppID:     appID,
			ReleaseID: c.Labels["acendio.release_id"],
			State:     c.State,
			IP:        d.extractIP(c),
			Port:      d.extractPortFromLabels(c.Labels),
			StartedAt: startedAt,
		})
	}
	return instances, nil
}

// RemoveInstance implements [ports.ContainerDriver].
func (d *dockerDriver) RemoveInstance(ctx context.Context, instanceID string) error {
	timeout := 10
	stopOpts := container.StopOptions{Timeout: &timeout}
	_ = d.cli.ContainerStop(ctx, instanceID, stopOpts)

	return d.cli.ContainerRemove(ctx, instanceID, container.RemoveOptions{
		Force: true,
	})
}

func (a *dockerDriver) extractIP(c container.Summary) string {
	if c.NetworkSettings != nil && len(c.NetworkSettings.Networks) > 0 {
		for _, net := range c.NetworkSettings.Networks {
			return net.IPAddress // Trả về IP đầu tiên tìm thấy
		}
	}
	return ""
}

func (a *dockerDriver) mapToEnvSlice(m map[string]string) []string {
	var envs []string
	for k, v := range m {
		envs = append(envs, fmt.Sprintf("%s=%s", k, v))
	}
	return envs
}

func (a *dockerDriver) extractPortFromLabels(labels map[string]string) int {
	if p, ok := labels["acendio.app_port"]; ok {
		var port int
		fmt.Sscanf(p, "%d", &port)
		return port
	}
	return 0
}
