package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	WiseAPIToken     string
	WiseAPIBaseURL   string
	DefaultProfileID *int64
	DefaultAccountID *int64
	Port             string
}

func Load() (Config, error) {
	cfg := Config{
		WiseAPIToken:   os.Getenv("WISE_API_TOKEN"),
		WiseAPIBaseURL: os.Getenv("WISE_API_BASE_URL"),
		Port:           os.Getenv("PORT"),
	}

	if cfg.WiseAPIToken == "" {
		return Config{}, fmt.Errorf("WISE_API_TOKEN is required")
	}
	if cfg.WiseAPIBaseURL == "" {
		cfg.WiseAPIBaseURL = "https://api.transferwise.com"
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	if raw := os.Getenv("DEFAULT_PROFILE_ID"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("DEFAULT_PROFILE_ID must be int: %w", err)
		}
		cfg.DefaultProfileID = &value
	}

	if raw := os.Getenv("DEFAULT_ACCOUNT_ID"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("DEFAULT_ACCOUNT_ID must be int: %w", err)
		}
		cfg.DefaultAccountID = &value
	}

	return cfg, nil
}
