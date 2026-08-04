package notifier

import (
	"context"
	"fmt"
	"time"

	"log/slog"

	"github.com/itsasarya/event-notifier/internal/api"
	"github.com/itsasarya/event-notifier/internal/cache"
	"github.com/itsasarya/event-notifier/internal/config"
	"github.com/itsasarya/event-notifier/internal/models"
	"github.com/itsasarya/event-notifier/internal/utils"
	"github.com/itsasarya/event-notifier/internal/webhook"
)

var (
	allowedMissions = map[string]struct{}{
		"Void Cascade": {},
		"Disruption":   {},
		"Survival":     {},
		"Alchemy":      {},
	}
)

type Notifier struct {
	api     *api.Client
	discord *webhook.Client
	cache   *cache.Cache
	cfg     *config.Config
	store   *utils.JSONStore
	logger  *slog.Logger
}

func New(apiClient *api.Client, discordClient *webhook.Client, c *cache.Cache, cfg *config.Config, store *utils.JSONStore, logger *slog.Logger) *Notifier {
	return &Notifier{api: apiClient, discord: discordClient, cache: c, cfg: cfg, logger: logger}
}

// Run starts the polling loop and blocks until context is cancelled.
func (n *Notifier) Run(ctx context.Context) error {
	ticker := time.NewTicker(n.cfg.PollInterval)
	defer ticker.Stop()

	// First immediate run
	if err := n.pollOnce(ctx); err != nil {
		n.logger.Warn("poll error", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := n.pollOnce(ctx); err != nil {
				n.logger.Warn("poll error", "error", err)
			}
		}
	}
}

func (n *Notifier) pollOnce(ctx context.Context) error {
	fissures, err := n.api.GetFissures(ctx)
	if err != nil {
		return err
	}

	n.logger.Info("Fetched fissures", "count", len(fissures))

	candidates := FilterFissures(fissures)
	n.logger.Info("Filtered candidates", "count", len(candidates))

	now := time.Now().UTC()
	for _, f := range candidates {
		exp, perr := f.ExpiryTime()
		if perr != nil {
			n.logger.Warn("failed to parse expiry", "id", f.ID, "error", perr)
			continue
		}
		if !exp.IsZero() && now.After(exp) {
			// skip expired
			continue
		}

		if n.cache.Seen(f.ID) {
			continue
		}

		// Send notification (best-effort)
		if err := n.discord.SendEmbed(ctx, f, exp); err != nil {
			n.logger.Warn("discord send failed", "error", err)
			// Do not mark on failure; allow retry in subsequent polls
			continue
		}

		n.cache.Mark(f.ID, exp)
		n.logger.Info("Sent notification", "Mission", f.MissionType, "Node", f.Node)
	}

	// cleanup expired cache entries
	n.cache.Cleanup(now)
	return nil
}

// FilterFissures returns fissures matching allowed mission types.
func FilterFissures(all []models.Fissure) []models.Fissure {
	out := make([]models.Fissure, 0, len(all))
	for _, f := range all {
		if f.IsSteelPath != true {
			continue
		}
		if _, ok := allowedMissions[f.MissionType]; !ok {
			continue
		}
		out = append(out, f)
	}
	return out
}

// For debug/quick checks
func (n *Notifier) String() string {
	return fmt.Sprintf("Notifier{api:%v, discord:%v}", n.api, n.discord)
}
