package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/itsasarya/event-notifier/internal/models"
)

type Client struct {
	base   string
	http   *http.Client
	logger *slog.Logger
}

func NewClient(base string, httpClient *http.Client, logger *slog.Logger) *Client {
	return &Client{base: base, http: httpClient, logger: logger}
}

func NewHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// GetFissures fetches fissure data from the Warframe API and decodes it.
func (c *Client) GetFissures(ctx context.Context) ([]models.Fissure, error) {
	url := fmt.Sprintf("%s/pc/fissures", c.base)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "EventNotifier/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		c.logger.Warn("api request failed", "error", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.logger.Warn("api non-200 response", "status", resp.StatusCode)
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var fissure []models.Fissure
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&fissure); err != nil {
		c.logger.Warn("json decode fail", "error", err)
		return nil, err
	}

	return fissure, nil
}
