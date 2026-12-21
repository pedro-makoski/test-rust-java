package compare

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ComposeUp builds and starts a docker-compose stack in detached mode.
func ComposeUp(ctx context.Context, composeFile, projectName string) error {
	cmd := exec.CommandContext(ctx, "docker", "compose", "-p", projectName, "-f", composeFile, "up", "-d", "--build")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker compose up (%s): %w\n%s", projectName, err, out.String())
	}
	return nil
}

// ComposeDown stops and removes containers, networks, and volumes for a docker-compose stack.
func ComposeDown(ctx context.Context, composeFile, projectName string) error {
	cmd := exec.CommandContext(ctx, "docker", "compose", "-p", projectName, "-f", composeFile, "down", "-v", "--remove-orphans")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker compose down (%s): %w\n%s", projectName, err, out.String())
	}
	return nil
}

// WaitForHTTPReady polls baseURL/user/me until the HTTP server responds with any status code.
func WaitForHTTPReady(ctx context.Context, baseURL string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	target := strings.TrimRight(baseURL, "/") + "/user/me"

	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return fmt.Errorf("timed out after %s waiting for %s to become ready", timeout, baseURL)
}

// DockerVersion returns the installed Docker engine version string.
func DockerVersion() string {
	out, err := exec.Command("docker", "--version").Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

// RAMMonitor continuously samples container memory usage at a fixed polling interval.
type RAMMonitor struct {
	containerName string
	interval      time.Duration
	startTime     time.Time
	mu            sync.Mutex
	samples       []RAMSample
	stopCh        chan struct{}
	doneCh        chan struct{}
}

// StartRAMMonitor launches background memory polling for containerName.
func StartRAMMonitor(containerName string, interval time.Duration) *RAMMonitor {
	m := &RAMMonitor{
		containerName: containerName,
		interval:      interval,
		startTime:     time.Now(),
		stopCh:        make(chan struct{}),
		doneCh:        make(chan struct{}),
	}

	// Capture an immediate baseline sample.
	m.recordOnce()

	go func() {
		defer close(m.doneCh)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-m.stopCh:
				m.recordOnce()
				return
			case <-ticker.C:
				m.recordOnce()
			}
		}
	}()

	return m
}

// Stop halts polling and returns all collected RAM samples.
func (m *RAMMonitor) Stop() []RAMSample {
	close(m.stopCh)
	<-m.doneCh

	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]RAMSample, len(m.samples))
	copy(out, m.samples)
	return out
}

func (m *RAMMonitor) recordOnce() {
	memMB, err := sampleContainerMemoryMB(m.containerName)
	if err != nil {
		return
	}
	m.mu.Lock()
	m.samples = append(m.samples, RAMSample{
		ElapsedMs: time.Since(m.startTime).Milliseconds(),
		MemoryMB:  memMB,
	})
	m.mu.Unlock()
}

func sampleContainerMemoryMB(containerName string) (float64, error) {
	cmd := exec.Command("docker", "stats", "--no-stream", "--format", "{{.MemUsage}}", containerName)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	raw := strings.TrimSpace(string(out))
	// Format is e.g. "128.4MiB / 7.77GiB" or "12.5MB / 8GB"
	parts := strings.Split(raw, "/")
	if len(parts) == 0 {
		return 0, fmt.Errorf("unexpected MemUsage format: %q", raw)
	}
	return parseMemoryToMB(strings.TrimSpace(parts[0]))
}

func parseMemoryToMB(token string) (float64, error) {
	token = strings.TrimSpace(token)
	suffixes := []struct {
		suffix string
		factor float64
	}{
		{"GiB", 1024.0},
		{"MiB", 1.0},
		{"KiB", 1.0 / 1024.0},
		{"GB", 1000.0},
		{"MB", 1.0},
		{"kB", 1.0 / 1000.0},
		{"KB", 1.0 / 1000.0},
		{"B", 1.0 / (1024.0 * 1024.0)},
	}

	for _, s := range suffixes {
		if strings.HasSuffix(token, s.suffix) {
			numStr := strings.TrimSpace(strings.TrimSuffix(token, s.suffix))
			v, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0, err
			}
			return v * s.factor, nil
		}
	}
	return 0, fmt.Errorf("unrecognized memory unit in %q", token)
}
