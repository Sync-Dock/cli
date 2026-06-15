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
