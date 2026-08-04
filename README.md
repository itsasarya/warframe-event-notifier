# Event Notifier

Event Notifier pulls Warframe fissure data and sends Steel Path mission notifications to a Discord webhook.

## Features

- Filter fissures for Steel Path missions only
- Notify on select mission types: `Void Cascade`, `Disruption`, `Survival`, `Alchemy`
- Persist sent event IDs between restarts using JSON cache storage
- Graceful shutdown with cache persistence

## Requirements

- Go 1.26+
- Discord webhook URL

## Environment

Create a `.env` file or export environment variables before running.

Required:

- `WEBHOOK_URL` — Discord webhook URL

Optional:

- `WARFRAME_API` — Warframe API base URL (default: `https://api.warframestat.us`)
- `POLL_INTERVAL` — polling interval in seconds (default: `60`)
- `ROLE_ID` — optional Discord role ID for future mentions

## Run

```bash
go run ./main.go
```

## Tests

```bash
go test ./...
```

## Notes

- Cache is persisted to `data/cache.json`.
- The service logs startup and notification activity to stdout.

