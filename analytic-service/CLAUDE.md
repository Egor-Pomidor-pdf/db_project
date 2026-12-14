# CLAUDE.md — analytic-service

Module: `github.com/meindokuse/cloud-drive/analytic-service`

## Purpose

Consumes `analytic.event` Kafka topic, batches events into ClickHouse, and exposes HTTP endpoints for manual stats management.

## Build & Run

```bash
# Run locally (from analytic-service/)
go run ./cmd

# Run with Docker Compose (ClickHouse + service)
docker compose up --build

# Run tests
go test ./...
```

## Configuration

Config is loaded from `config/config.yaml` (override with `CONFIG_PATH` env var). Key env vars:

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8082` | HTTP listen address |
| `CLICKHOUSE_ADDRS` | `localhost:9000` | ClickHouse native TCP address(es), comma-separated |
| `CLICKHOUSE_DATABASE` | `analytics` | ClickHouse database name |
| `KAFKA_BROKERS` | `localhost:9092` | Kafka broker addresses |
| `KAFKA_TOPIC` | `analytic.event` | Topic to consume |
| `KAFKA_GROUP_ID` | `analytic-service` | Consumer group |
| `KAFKA_ENABLED` | `true` | Disable to run HTTP-only mode |
| `BATCHER_SIZE` | `500` | Flush to ClickHouse when batch reaches this size |
| `BATCHER_FLUSH_INTERVAL` | `5s` | Flush interval regardless of batch size |
| `KAFKA_MAX_WAIT` | `500ms` | Maximum wait for a Kafka fetch |

## Architecture: Clean Architecture, 4 layers

Same dependency rules as other services in this workspace.

```
Presentation (internal/app/analytic/v1/)
    → Application (internal/application/service/analytic/)
        → Domain (internal/domain/entity/)
            ← Infrastructure (internal/infrastructure/)
```

### Kafka → ClickHouse pipeline

The consumer reads a batch of up to 500 records within 5 seconds of the first message.
It validates the two supported contracts in `ingest_event.Batch.Add` and logs invalid records.
It retries failed writes before committing Kafka offsets. Shutdown leaves unfinished batches for redelivery.

`EnsureSchema` creates `user_registrations` and `paid_orders` as ReplacingMergeTree tables.
Use `FINAL` for deduplication by user or order ID. The original `analytic_events` table holds manual events.
See [README.md](README.md) for the contracts and example queries.

## HTTP API

All routes are under `/analytics`. Traefik routes `Host(localhost) && PathPrefix(/analytics)` with `jwt-auth` middleware.

| Method | Path | Description |
|---|---|---|
| `GET` | `/analytics/stats` | Aggregated counts by event_type and service |
| `GET` | `/analytics/events` | Paginated event list with filters |
| `POST` | `/analytics/events` | Insert a custom event synchronously. Business event names are reserved |
| `DELETE` | `/analytics/events/{id}` | Delete event by UUID (async ClickHouse mutation, returns 202) |

### Query params for GET /analytics/stats

`from`, `to` — RFC3339 timestamps (optional)

### Query params for GET /analytics/events

`event_type`, `service`, `user_id`, `from`, `to`, `limit` (default 50, max 1000), `offset` (default 0)

### POST /analytics/events body

```json
{
  "event_type": "user.login",
  "service": "identity-service",
  "user_id": "uuid (optional)",
  "payload": { "any": "json" },
  "timestamp": "2026-01-01T00:00:00Z (optional, defaults to now)"
}
```

## Producing events from other services

Use `analytic.NewUserRegistered` and `analytic.NewOrderPaid` from `common/events/analytic`.
Persist the event with `common/outbox.Enqueue` in the same PostgreSQL transaction as the business change.
