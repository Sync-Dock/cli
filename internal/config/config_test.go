package config

import "testing"

func TestLoadDefaultsServerURL(t *testing.T) {
	t.Setenv("SYNCDOCK_SERVER_URL", "")
	t.Setenv("SYNCDOCK_DEVICE_TOKEN", " sd_token ")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.ServerURL != "http://localhost:8080" {
		t.Fatalf("unexpected server url: %q", cfg.ServerURL)
	}
	if cfg.DeviceToken != "sd_token" {
		t.Fatalf("unexpected device token: %q", cfg.DeviceToken)
	}
	if cfg.StatePath == "" {
		t.Fatal("expected state path")
	}
}

func TestLoadTrimsServerURLSlash(t *testing.T) {
	t.Setenv("SYNCDOCK_SERVER_URL", "https://sync.example.com/")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.ServerURL != "https://sync.example.com" {
		t.Fatalf("unexpected server url: %q", cfg.ServerURL)
	}
}

func TestLoadReadsStatePath(t *testing.T) {
	t.Setenv("SYNCDOCK_STATE_PATH", "/tmp/syncdock-state.json")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.StatePath != "/tmp/syncdock-state.json" {
		t.Fatalf("unexpected state path: %q", cfg.StatePath)
	}
}
