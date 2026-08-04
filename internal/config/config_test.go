package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadFromEnv_Defaults(t *testing.T) {
	oldWebhook, hasOldWebhook := os.LookupEnv("WEBHOOK_URL")
	oldAPI, hasOldAPI := os.LookupEnv("WARFRAME_API")
	oldPoll, hasOldPoll := os.LookupEnv("POLL_INTERVAL")

	defer func() {
		if hasOldWebhook {
			os.Setenv("WEBHOOK_URL", oldWebhook)
		} else {
			os.Unsetenv("WEBHOOK_URL")
		}
		if hasOldAPI {
			os.Setenv("WARFRAME_API", oldAPI)
		} else {
			os.Unsetenv("WARFRAME_API")
		}
		if hasOldPoll {
			os.Setenv("POLL_INTERVAL", oldPoll)
		} else {
			os.Unsetenv("POLL_INTERVAL")
		}
	}()

	os.Setenv("WEBHOOK_URL", "https://discord.example/webhook")
	os.Unsetenv("WARFRAME_API")
	os.Unsetenv("POLL_INTERVAL")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.WarframeAPI != "https://api.warframestat.us" {
		t.Fatalf("expected default API base, got %q", cfg.WarframeAPI)
	}

	if cfg.DiscordWebhook != "https://discord.example/webhook" {
		t.Fatalf("expected webhook URL to be preserved, got %q", cfg.DiscordWebhook)
	}

	if cfg.PollInterval != 60*time.Second {
		t.Fatalf("expected default poll interval 60s, got %v", cfg.PollInterval)
	}
}

func TestLoadFromEnv_InvalidPollInterval(t *testing.T) {
	oldWebhook, hasOldWebhook := os.LookupEnv("WEBHOOK_URL")
	oldPoll, hasOldPoll := os.LookupEnv("POLL_INTERVAL")

	defer func() {
		if hasOldWebhook {
			os.Setenv("WEBHOOK_URL", oldWebhook)
		} else {
			os.Unsetenv("WEBHOOK_URL")
		}
		if hasOldPoll {
			os.Setenv("POLL_INTERVAL", oldPoll)
		} else {
			os.Unsetenv("POLL_INTERVAL")
		}
	}()

	os.Setenv("WEBHOOK_URL", "https://discord.example/webhook")
	os.Setenv("POLL_INTERVAL", "invalid")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error for invalid POLL_INTERVAL")
	}
}
