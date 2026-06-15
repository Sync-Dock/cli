package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	ServerURL   string
	DeviceToken string
}

func Load() (Config, error) {
	cfg := Config{
		ServerURL:   strings.TrimRight(getEnv("SYNCDOCK_SERVER_URL", "http://localhost:8080"), "/"),
		DeviceToken: strings.TrimSpace(os.Getenv("SYNCDOCK_DEVICE_TOKEN")),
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
