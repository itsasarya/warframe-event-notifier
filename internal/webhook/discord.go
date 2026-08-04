package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/itsasarya/event-notifier/assets"
	"github.com/itsasarya/event-notifier/internal/models"
)

type Client struct {
	webhook string
	roleID  string // reserved for future role mentions
	http    *http.Client
	logger  *slog.Logger
}

func NewClient(webhook, roleID string, httpClient *http.Client, logger *slog.Logger) *Client {
	return &Client{webhook: webhook, roleID: roleID, http: httpClient, logger: logger}
}

type discordPayload struct {
	Content string         `json:"content,omitempty"`
	Embeds  []discordEmbed `json:"embeds"`
}

type discordEmbed struct {
	Title       string           `json:"title,omitempty"`
	Description string           `json:"description,omitempty"`
	Fields      []discordField   `json:"fields,omitempty"`
	Color       int              `json:"color,omitempty"`
	Thumbnail   discordThumbnail `json:"thumbnail,omitempty"`
}

type discordField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

type discordThumbnail struct {
	URL string `json:"url,omitempty"`
}

// SendEmbed sends a single embed describing the fissure.
func (c *Client) SendEmbed(ctx context.Context, f models.Fissure, expiry time.Time) error {
	fields := []discordField{
		// {Name: "Mission", Value: f.MissionType, Inline: true},
		// {Name: "Node", Value: f.Node, Inline: true},
		// {Name: "Tier", Value: f.Tier, Inline: true},
		{Name: "Enemy", Value: f.Enemy, Inline: true},
	}
	// adds steel path field
	if f.IsSteelPath {
		fields = append(fields, discordField{Name: "Steel Path", Value: "Yes", Inline: true})
	}

	if !expiry.IsZero() {
		fields = append(fields, discordField{
			Name:   "Expires",
			Value:  fmt.Sprintf("<t:%d:R>", expiry.Unix()),
			Inline: false,
		})
	}

	filename, imageData, err := assets.RelicImage(f.Tier)
	if err != nil {
		c.logger.Warn("failed to load embedded image", "tier", f.Tier, "error", err)
		return err
	}

	embed := discordEmbed{
		Title:       fmt.Sprintf("%s %s", f.Tier, f.MissionType),
		Description: f.Node,
		Fields:      fields,
		Color:       EmbedColor(f.Tier),
		Thumbnail: discordThumbnail{
			URL: "attachment://" + filename,
		},
	}

	payload := discordPayload{Embeds: []discordEmbed{embed}}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		c.logger.Warn("failed to marshal discord payload", "error", err)
		return err
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	if err := writer.WriteField("payload_json", string(payloadBytes)); err != nil {
		c.logger.Warn("failed to write discord payload field", "error", err)
		return err
	}

	part, err := writer.CreateFormFile("files[0]", filename)
	if err != nil {
		c.logger.Warn("failed to create discord attachment", "filename", filename, "error", err)
		return err
	}

	if _, err := part.Write(imageData); err != nil {
		c.logger.Warn("failed to write discord attachment", "filename", filename, "error", err)
		return err
	}

	if err := writer.Close(); err != nil {
		c.logger.Warn("failed to close discord multipart writer", "error", err)
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.webhook, &body)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("User-Agent", "WarframeEventNotifier/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		c.logger.Warn("failed to send discord webhook", "error", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(resp.Body)

		c.logger.Warn(
			"discord webhook returned non-success status",
			"status", resp.StatusCode,
			"body", string(body),
		)

		return fmt.Errorf(
			"discord webhook returned %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	return nil
}

func EmbedColor(tier string) int {
	switch tier {
	case "Lith":
		return 0x9E9E9E // Gray
	case "Meso":
		return 0xCD7F32 // Bronze
	case "Neo":
		return 0x3B82F6 // Blue
	case "Axi":
		return 0xFACC15 // Gold
	case "Requiem":
		return 0xDC2626 // Crimson
	case "Omnia":
		return 0x8B5CF6 // Purple
	default:
		return 0x5865F2 // Discord blurple
	}
}
