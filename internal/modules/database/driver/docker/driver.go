package docker

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/containerd/errdefs"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	dockerClient "github.com/docker/docker/client"
	"github.com/huyvnnb/acendio/internal/modules/database/domain"
	"github.com/huyvnnb/acendio/internal/modules/database/ports"
)

type dockerDriver struct {
	client *dockerClient.Client
}

func NewDockerDriver() (ports.Driver, error) {
	cli, err := dockerClient.NewClientWithOpts(dockerClient.FromEnv, dockerClient.WithAPIVersionNegotiation())
	if err != nil {
		log.Printf("database.driver.docker init_error: %v", err)
		return nil, err
	}
	log.Print("database.driver.docker init_success")
	return &dockerDriver{client: cli}, nil
}

func (d *dockerDriver) Provision(ctx context.Context, db *domain.Database) (*ports.ProvisionResult, error) {
	if db.Spec.Managed == nil {
		log.Printf("database.driver.provision skipped_unmanaged project_id=%s id=%s", db.ProjectID, db.Metadata.ID)
		return nil, nil
	}

	log.Printf("database.driver.provision start project_id=%s id=%s engine=%s", db.ProjectID, db.Metadata.ID, db.Spec.Engine)

	containerName := fmt.Sprintf("acendio-db-%s", db.Metadata.ID)
	imageTag := fmt.Sprintf("%s:%s", db.Spec.Engine, db.Spec.Version)

	inspect, err := d.client.ContainerInspect(ctx, containerName)
	if err != nil {
		if !errdefs.IsNotFound(err) {
			log.Printf("database.driver.inspect error id=%s err=%v", db.Metadata.ID, err)
			return nil, fmt.Errorf("docker: inspect failed: %w", err)
		}
	} else {
		if inspect.State.Running {
			log.Printf("database.driver.provision already_running id=%s", db.Metadata.ID)
			return nil, nil
		}
		if err := d.client.ContainerStart(ctx, containerName, container.StartOptions{}); err != nil {
			log.Printf("database.driver.provision start_existing_error id=%s err=%v", db.Metadata.ID, err)
			return nil, fmt.Errorf("docker: failed to start existing container: %w", err)
		}
		log.Printf("database.driver.provision started_existing id=%s", db.Metadata.ID)
		newInspect, _ := d.client.ContainerInspect(ctx, containerName)
		return d.makeResult(newInspect, db.Spec.Engine), nil
	}

	log.Printf("database.driver.image_pull start id=%s image=%s", db.Metadata.ID, imageTag)
	out, err := d.client.ImagePull(ctx, imageTag, image.PullOptions{})
	if err != nil {
		log.Printf("database.driver.image_pull error id=%s image=%s err=%v", db.Metadata.ID, imageTag, err)
		return nil, err
	}
	defer out.Close()
	io.Copy(io.Discard, out)
	log.Printf("database.driver.image_pull success id=%s image=%s", db.Metadata.ID, imageTag)

	env := d.getEnvVars(db)
	resp, err := d.client.ContainerCreate(ctx,
		&container.Config{
			Image: imageTag,
			Env:   env,
		},
		&container.HostConfig{
			Resources: container.Resources{
				// NanoCPUs = CPU * 10^9 (Ví dụ: 0.5 core = 500.000.000)
				NanoCPUs: int64(db.Spec.Managed.Resources.CPU) * 1e6,
				Memory:   int64(db.Spec.Managed.Resources.Memory) * 1024 * 1024, // MB to Bytes
			},
			Binds: []string{
				fmt.Sprintf("%s:%s", containerName, d.getDataPath(db.Spec.Engine)),
			},
			RestartPolicy: container.RestartPolicy{Name: "always"},
		},
		nil, nil, containerName,
	)
	if err != nil {
		log.Printf("database.driver.container_create error id=%s err=%v", db.Metadata.ID, err)
		return nil, err
	}

	if err := d.client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		log.Printf("database.driver.container_start error id=%s err=%v", db.Metadata.ID, err)
		return nil, err
	}
	log.Printf("database.driver.container_start success id=%s", db.Metadata.ID)

	finalInspect, err := d.client.ContainerInspect(ctx, resp.ID)
	if err != nil {
		log.Printf("database.driver.inspect_final error id=%s err=%v", db.Metadata.ID, err)
		return nil, err
	}

	return d.makeResult(finalInspect, db.Spec.Engine), nil
}

func (d *dockerDriver) Decommission(ctx context.Context, db *domain.Database) error {
	containerName := fmt.Sprintf("acendio-db-%s", db.Metadata.ID)
	log.Printf("database.driver.decommission start project_id=%s id=%s", db.ProjectID, db.Metadata.ID)

	err := d.client.ContainerRemove(ctx, containerName, container.RemoveOptions{
		Force:         true,  // Dừng ngay lập tức nếu đang chạy
		RemoveVolumes: false, // Thường sẽ giữ lại Volume để tránh mất dữ liệu nhầm
	})

	if err != nil && !errdefs.IsNotFound(err) {
		log.Printf("database.driver.decommission error project_id=%s id=%s err=%v", db.ProjectID, db.Metadata.ID, err)
		return err
	}
	log.Printf("database.driver.decommission success project_id=%s id=%s", db.ProjectID, db.Metadata.ID)
	return nil
}

func (d *dockerDriver) getEnvVars(db *domain.Database) []string {
	auth := db.Spec.Managed.Auth

	switch db.Spec.Engine {
	case domain.Postgres:
		return []string{
			"POSTGRES_USER=" + auth.Username,
			"POSTGRES_PASSWORD=" + auth.Password,
			"POSTGRES_DB=" + db.Spec.Managed.DatabaseName,
		}
	case domain.MySQL:
		return []string{
			"MYSQL_ROOT_PASSWORD=" + auth.Password,
			"MYSQL_USER=" + auth.Username,
			"MYSQL_PASSWORD=" + auth.Password,
			"MYSQL_DATABASE=" + db.Spec.Managed.DatabaseName,
		}
	default:
		return []string{}
	}
}

func (d *dockerDriver) getDataPath(engine domain.DatabaseType) string {
	switch engine {
	case domain.Postgres:
		return "/var/lib/postgresql"
	case domain.MySQL:
		return "/var/lib/mysql"
	case domain.Redis:
		return "/data"
	default:
		return "/data"
	}
}

func (d *dockerDriver) makeResult(inspect container.InspectResponse, engine domain.DatabaseType) *ports.ProvisionResult {
	ip := ""
	// Lấy IP từ network đầu tiên (thường là bridge hoặc project network)
	for _, network := range inspect.NetworkSettings.Networks {
		ip = network.IPAddress
		if ip != "" {
			break
		}
	}

	port := 5432
	switch engine {
	case domain.MySQL:
		port = 3306
	case domain.Redis:
		port = 6379
	}

	return &ports.ProvisionResult{
		InternalIP: ip,
		Port:       port,
	}
}
