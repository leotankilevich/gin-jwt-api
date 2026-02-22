package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Env             string
	HttpAddr        string
	ShutdownTimeout time.Duration
	DBDSN           string
}

func Load() (Config, error) {
	config := Config{
		Env:             "development",
		HttpAddr:        ":8080",
		ShutdownTimeout: 10 * time.Second,
	}

	if v, ok := os.LookupEnv("APP_ENV"); ok && v != "" {
		config.Env = v
	}

	if v, ok := os.LookupEnv("HTTP_ADDR"); ok && v != "" {
		config.HttpAddr = v
	}

	if v, ok := os.LookupEnv("SHUTDOWN_TIMEOUT"); ok && v != "" {
		d, err := time.ParseDuration(v)

		if err != nil {
			return Config{}, err
		}

		config.ShutdownTimeout = d
	}

	if v, ok := os.LookupEnv("DB_DSN"); ok && v != "" {
		config.DBDSN = v
	} else if v, ok := os.LookupEnv("DATABASE_URL"); ok && v != "" {
		config.DBDSN = v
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

	port := strings.TrimSpace(c.HttpAddr)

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
