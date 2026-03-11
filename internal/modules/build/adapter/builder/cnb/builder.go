package cnb

import (
	"context"
	"fmt"
	"os"

	pack "github.com/buildpacks/pack/pkg/client"
	"github.com/buildpacks/pack/pkg/image"
	"github.com/buildpacks/pack/pkg/logging"
	"github.com/huyvnnb/acendio/internal/modules/build/domain"
	"github.com/moby/moby/client"
)

type cnbBuilder struct {
	dockerClient client.APIClient
	workspace    string
}

func NewCNBBuilder(workspace string) (*cnbBuilder, error) {
	cli, err := client.New(
		client.FromEnv,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to init moby client: %w", err)
	}

	// Đảm bảo thư mục workspace tồn tại
	if err := os.MkdirAll(workspace, 0755); err != nil {
		return nil, fmt.Errorf("failed to create workspace: %w", err)
	}

	return &cnbBuilder{
		dockerClient: cli,
		workspace:    workspace,
	}, nil
}

func trustedBuilder(builder string) bool {
	trusted := map[string]bool{
		"paketobuildpacks/builder:base": true,
		"paketobuildpacks/builder:full": true,

		"gcr.io/buildpacks/builder:latest": true,
	}
	return trusted[builder]
}

func (b *cnbBuilder) BuildImage(ctx context.Context, releaseID string, sourcePath string, spec domain.ReleaseSpec) (string, string, error) {
	logsURL := fmt.Sprintf("/tmp/acendio/logs/%s.log", releaseID)

	if err := os.MkdirAll("/tmp/acendio/logs", 0755); err != nil {
		return "", "", fmt.Errorf("failed to create logs directory: %w", err)
	}

	logFile, err := os.Create(logsURL)
	if err != nil {
		return "", "", err
	}
	defer logFile.Close()

	logger := logging.NewLogWithWriters(logFile, os.Stderr)

	pClient, err := pack.NewClient(
		pack.WithDockerClient(b.dockerClient),
		pack.WithLogger(logger),
	)
	if err != nil {
		return "", "", fmt.Errorf("failed to create pack client: %w", err)
	}

	// 2. Xác định các thông số định danh
	// Ví dụ: acendio/app-name:commit-sha
	imageTag := fmt.Sprintf("acendio-release:%s", releaseID)

	// Đường dẫn tuyệt đối tới mã nguồn trong workspace
	// appPath := fmt.Sprintf("%s/%s", b.workspace, releaseID)

	// 3. Cấu hình Build Options cho SDK
	opts := pack.BuildOptions{
		Image:        imageTag,
		Builder:      spec.Builder,
		AppPath:      sourcePath,
		TrustBuilder: trustedBuilder,
		Platform:     "linux/amd64",
		PullPolicy:   image.PullIfNotPresent,
		Env: map[string]string{
			"GOFLAGS": "-buildvcs=false",
		},
	}

	// 4. Thực thi quá trình build (Detect -> Analyze -> Build -> Export)
	fmt.Printf("[Release %s] Starting CNB build...\n", releaseID)
	if err := pClient.Build(ctx, opts); err != nil {
		return "", "", fmt.Errorf("CNB build execution failed: %w", err)
	}

	return imageTag, logsURL, nil
}
