package config

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	WarframeAPI    string
	DiscordWebhook string
	RoleID         string
	PollInterval   time.Duration
}

func LoadFromEnv() (*Config, error) {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("error loading .env file")
	}
	apiBase := os.Getenv("WARFRAME_API")
	if apiBase == "" {
		apiBase = "https://api.warframestat.us"
	}

	webhook := os.Getenv("WEBHOOK_URL")
	if webhook == "" {
		return nil, errors.New("WEBHOOK_URL is required")
	}

	role := os.Getenv("ROLE_ID")

	pi := os.Getenv("POLL_INTERVAL")
	interval := 60 // default seconds
	if pi != "" {
		v, err := strconv.Atoi(pi)
		if err != nil || v <= 0 {
			return nil, errors.New("POLL_INTERVAL must be a positive integer")
		}
		interval = v
	}

	return &Config{
		WarframeAPI:    apiBase,
		DiscordWebhook: webhook,
		RoleID:         role,
		PollInterval:   time.Duration(interval) * time.Second,
	}, nil
}
