package testutil

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	rustfsImage     = "rustfs/rustfs:1.0.4"
	rustfsAccessKey = "gk-test-access"
	rustfsSecretKey = "gk-test-secret"
	rustfsRegion    = "us-east-1"
)

// S3 holds the connection settings of a RustFS test container.
type S3 struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Region    string
}

var (
	s3Once sync.Once
	s3Env  S3
	s3Err  error
)

// NewS3 starts (once per process) a RustFS container and returns its connection settings.
func NewS3(t testing.TB) S3 {
	t.Helper()

	s3Once.Do(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), setupTimeout)
		defer cancel()
		s3Env, s3Err = startS3(ctx)
	})
	if errors.Is(s3Err, errDockerUnavailable) {
		skipOrFailDocker(t)
	}
	if s3Err != nil {
		t.Fatalf("siapkan RustFS test: %v", s3Err)
	}

	return s3Env
}

func startS3(ctx context.Context) (S3, error) {
	if !dockerAvailable(ctx) {
		return S3{}, errDockerUnavailable
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        rustfsImage,
			ExposedPorts: []string{"9000/tcp"},
			Env: map[string]string{
				"RUSTFS_ACCESS_KEY":     rustfsAccessKey,
				"RUSTFS_SECRET_KEY":     rustfsSecretKey,
				"RUSTFS_CONSOLE_ENABLE": "true",
				"RUSTFS_VOLUMES":        "/data",
			},
			WaitingFor: wait.ForHTTP("/health").
				WithPort("9000/tcp").
				WithStartupTimeout(2 * time.Minute),
		},
		Started: true,
	})
	if err != nil {
		return S3{}, fmt.Errorf("jalankan container RustFS: %w", err)
	}

	endpoint, err := container.Endpoint(ctx, "http")
	if err != nil {
		return S3{}, fmt.Errorf("baca endpoint RustFS: %w", err)
	}

	return S3{
		Endpoint:  endpoint,
		AccessKey: rustfsAccessKey,
		SecretKey: rustfsSecretKey,
		Region:    rustfsRegion,
	}, nil
}
