package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"log/slog"

	"github.com/itsasarya/event-notifier/internal/api"
	"github.com/itsasarya/event-notifier/internal/cache"
	"github.com/itsasarya/event-notifier/internal/config"
	"github.com/itsasarya/event-notifier/internal/notifier"
	"github.com/itsasarya/event-notifier/internal/utils"
	"github.com/itsasarya/event-notifier/internal/webhook"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("config validation failed", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	httpClient := api.NewHTTPClient(10 * time.Second)

	wfClient := api.NewClient(cfg.WarframeAPI, httpClient, logger)
	dClient := webhook.NewClient(cfg.DiscordWebhook, cfg.RoleID, httpClient, logger)

	c := cache.New()

	// JSON persistence
	store := utils.NewJSONStore("data/cache.json")

	data, err := store.Load()
	if err != nil {
		logger.Warn("failed to load cache", "error", err)
	} else {
		c.Restore(data)
		logger.Info("cache restored", "entries", len(data))
	}

	n := notifier.New(wfClient, dClient, c, cfg, store, logger)

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-stop

		logger.Info("shutdown signal received")

		// Persist cache before exiting.
		if err := store.Save(c.Snapshot()); err != nil {
			logger.Error("failed to save cache", "error", err)
		}

		cancel()
	}()

	logger.Info("notifier started")

	if err := n.Run(ctx); err != nil {
		logger.Error("notifier stopped", "error", err)
		os.Exit(1)
	}
}
