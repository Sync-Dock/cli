package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ServerURL   string
	DeviceToken string
	StatePath   string
}

func Load() (Config, error) {
	statePath, err := defaultStatePath()
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		ServerURL:   strings.TrimRight(getEnv("SYNCDOCK_SERVER_URL", "http://localhost:8080"), "/"),
		DeviceToken: strings.TrimSpace(os.Getenv("SYNCDOCK_DEVICE_TOKEN")),
		StatePath:   getEnv("SYNCDOCK_STATE_PATH", statePath),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (cfg Config) Validate() error {
	if cfg.ServerURL == "" {
		return errors.New("SYNCDOCK_SERVER_URL is required")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func defaultStatePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".syncdock", "state.json"), nil
}
