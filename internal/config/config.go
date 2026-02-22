package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Env             string
	Port            string
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	config := Config{
		Env:             "development",
		Port:            ":8080",
		ShutdownTimeout: 10 * time.Second,
	}

	if v, ok := os.LookupEnv("APP_ENV"); ok && v != "" {
		config.Env = v
	}

	if v, ok := os.LookupEnv("PORT"); ok && v != "" {
		config.Port = v
	}

	if v, ok := os.LookupEnv("SHUTDOWN_TIMEOUT"); ok && v != "" {
		d, err := time.ParseDuration(v)

		if err != nil {
			return Config{}, err
		}

		config.ShutdownTimeout = d
	}

	return config, nil
}

func (c Config) Validate() error {
	env := strings.TrimSpace(c.Env)

	if env == "" {
		return fmt.Errorf("APP_ENV is empty")
	}

	switch env {
	case "development", "production", "test":
	default:
		return fmt.Errorf("invalid APP_ENV: %q (allowed: 'development', 'production', and 'test')", env)
	}

	port := strings.TrimSpace(c.Port)

	if port == "" {
		return fmt.Errorf("PORT is empty")
	}

	if !strings.Contains(port, ":") {
		return fmt.Errorf("invalid PORT: %q (must be in the format ':8080')", port)
	}

	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("SHUTDOWN_TIMEOUT must be > 0, got %s", c.ShutdownTimeout)
	}

	return nil
}
