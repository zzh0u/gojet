package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigDefaultShutdownTimeout(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := []byte("app:\n  name: gojet\n  port: 8080\n")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.App.ShutdownTimeoutSeconds != 10 {
		t.Fatalf("ShutdownTimeoutSeconds = %d, want 10", cfg.App.ShutdownTimeoutSeconds)
	}
}

func TestLoadConfigShutdownTimeoutFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := []byte("app:\n  shutdown_timeout_seconds: 15\n")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.App.ShutdownTimeoutSeconds != 15 {
		t.Fatalf("ShutdownTimeoutSeconds = %d, want 15", cfg.App.ShutdownTimeoutSeconds)
	}
}
