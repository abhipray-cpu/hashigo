<p align="center">
  <img src="icon.png" alt="Hashigo" width="120" />
</p>

<h1 align="center">Hashigo</h1>

<p align="center">
  <strong>Multi-channel notification library for Go</strong><br/>
  Send notifications across 11 channels and 25 providers with priority queues, circuit breakers, rate limiting, and a dead letter queue — all in a single embeddable Go module.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go" alt="Go Version"/>
  <img src="https://img.shields.io/badge/channels-11-blue?style=flat" alt="Channels"/>
  <img src="https://img.shields.io/badge/providers-25-green?style=flat" alt="Providers"/>
  <img src="https://img.shields.io/badge/license-Apache%202.0-orange?style=flat" alt="License"/>
  <img src="https://img.shields.io/badge/pattern-Hexagonal-purple?style=flat" alt="Architecture"/>
</p>

---

## Overview

Hashigo is an **embeddable Go library** — not a service, not a sidecar. Import it directly into your application and send notifications across multiple channels with production-grade reliability out of the box.

```
Your App → hashigo.Send() → Admission Pipeline → Router → Priority Queue → Workers → Provider
                                                                                    ↓
                                                                              DLQ (on failure)
```

- **No external daemon** — runs inside your process
- **Hexagonal architecture** — swap any adapter (queue, DLQ, circuit breaker, provider) without touching business logic
- **Async by default** — `Send()` enqueues and returns immediately; workers deliver in the background
- **Sync option** — `SendSync()` for immediate delivery when you need it

---

## Features

- 📬 **11 notification channels** — Email, SMS, Push, Voice, In-App, WhatsApp, Telegram, Slack, Teams, Discord, Webhook
- 🏭 **25 provider adapters** — SendGrid, AWS SES, SMTP, Twilio, Vonage, Plivo, FCM, APNs, Ably, Pusher, and more
- ⚡ **Priority queues** — High / Medium / Low lanes per provider, configurable worker counts
- 🔁 **Automatic retry** — exponential backoff with full jitter; permanent failures go to DLQ
- 💀 **Dead Letter Queue** — memory or Redis-backed; background worker periodically re-routes and retries
- 🔌 **Circuit breaker** — per-provider, local or Redis-backed; degrades gracefully before going open
- 🚦 **Rate limiter** — per-provider token bucket, local or Redis-backed
- 🛡️ **Admission pipeline** — idempotency (24h TTL), XSS sanitization, enrichment, validation
- 📦 **Batch processing** — fan-out a slice of notifications in one call
- 🩺 **Health-aware routing** — automatically skips unhealthy providers, falls back to degraded
- 📊 **Observability** — Prometheus metrics + structured logging, both pluggable
- 🔴 **Redis-optional** — every adapter has an in-process memory fallback

---

## Installation

```bash
go get github.com/abhipray-cpu/hashigo
```

Requires Go 1.22+.

---

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/smtp"
    memqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/memory"
    "github.com/abhipray-cpu/hashigo/pkg/domain"
    "github.com/abhipray-cpu/hashigo/pkg/hashigo"
)

func main() {
    // 1. Create a provider (SMTP shown — no API key needed for local testing)
    smtpProvider, _ := smtp.NewProvider(&smtp.Config{
        Host:             "localhost",
        Port:             1025,
        From:             "no-reply@example.com",
        SkipTLSHandshake: true,
    })

    // 2. Create the Hashigo instance
    h, err := hashigo.New(
        hashigo.WithQueue(memqueue.NewMemoryQueue()),
        hashigo.WithProvider(domain.ChannelEmail, smtpProvider),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer h.Close(context.Background())

    // 3. Send a notification (async — returns immediately)
    ctx := context.Background()
    id, err := h.Send(ctx, &domain.Notification{
        Channel: domain.ChannelEmail,
        Recipient: domain.Recipient{
            Email: "user@example.com",
            Name:  "Alice",
        },
        Subject: "Hello from Hashigo",
        Body:    "Your notification was delivered.",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Queued notification:", id)
}
```

---

## Channel / Provider Matrix

| Channel | Providers |
|---|---|
| **Email** | SendGrid · AWS SES · SMTP |
| **SMS** | Twilio · Vonage · Plivo |
| **Push** | Firebase FCM · Apple APNs |
| **Voice** | Twilio Voice · Vonage Voice |
| **In-App** | Ably · Pusher · WebSocket |
| **WhatsApp** | Twilio WhatsApp · Meta WhatsApp |
| **Telegram** | Telegram Bot API · Telebot |
| **Slack** | Slack Webhook · Slack Web API |
| **Microsoft Teams** | Teams Webhook · Teams Web API |
| **Discord** | Discord Webhook · Discord Web API |
| **Webhook** | HTTP POST · Signed HTTP POST |

---

## Configuration

All options are passed to `hashigo.New()` via `With*` functions:

```go
h, err := hashigo.New(
    // Providers — register one or more per channel
    hashigo.WithProvider(domain.ChannelEmail, emailProvider),
    hashigo.WithProvider(domain.ChannelSMS, smsProvider),

    // Queue backend (default: in-memory ring buffer)
    hashigo.WithQueue(redisQueue),

    // Dead Letter Queue (default: in-memory)
    hashigo.WithDLQ(redisDLQ),

    // Worker counts per priority (default: High=10, Med=5, Low=2)
    hashigo.WithWorkerCounts(20, 10, 5),

    // Circuit breaker (default: local)
    hashigo.WithCircuitBreaker(redisCB),

    // Rate limiter (default: local)
    hashigo.WithRateLimiter(redisRL),

    // DLQ retry worker
    hashigo.WithDLQRetryConfig(&hashigo.DLQRetryConfig{
        Enabled:      true,
        MaxRetries:   5,
        PollInterval: "30s",
        RetryDelay:   "5m",
    }),

    // Observability
    hashigo.WithMetrics(prometheusMetrics),
    hashigo.WithLogger(structuredLogger),
)
```

### Admission Pipeline

Every `Send()` call passes through 4 admission stages before queuing:

| Stage | What it does |
|---|---|
| **Idempotency** | Rejects duplicate `IdempotencyKey` within a 24-hour window |
| **Sanitizer** | Strips `<script>`, `<style>`, `<iframe>` tags and `on*` event attributes |
| **Enricher** | Assigns ULID, default priority/status, timestamps, max retries |
| **Validator** | Enforces channel-specific required fields (e.g. Email needs `To` + `Body`) |

---

## Sending Options

### Async (default)
```go
// Returns immediately with an ID — worker delivers in background
id, err := h.Send(ctx, notification)
```

### Sync
```go
// Blocks until delivered (no queue, no retry)
err := h.SendSync(ctx, notification)
```

### Batch
```go
// Fan-out across multiple notifications
batchID, err := h.SendBatch(ctx, notifications)
```

### Status / Cancel / Retry
```go
status, err := h.GetStatus(ctx, notificationID)
err = h.Cancel(ctx, notificationID)
err = h.Retry(ctx, notificationID)
```

---

## Architecture

Hashigo follows a **Hexagonal / Ports-and-Adapters** pattern. Business logic in `internal/core` is decoupled from all infrastructure by interface contracts in `pkg/ports`.

```
pkg/hashigo/          ← Public API (New, Send, Close, options)
pkg/domain/           ← Pure domain types (Notification, Channel, Priority)
pkg/ports/            ← Interface contracts (inbound + outbound)
internal/core/        ← Business logic (admission, routing, workers, retry)
internal/adapters/    ← Infrastructure (queue, DLQ, circuit breaker, providers)
internal/bootstrap/   ← Single wiring point: Build(Params) → Result
```

Full C1 → C3 diagrams plus sequence diagrams are in [`docs/architecture.md`](docs/architecture.md).

---

## Examples

Working examples are in the [`examples/`](examples/) directory:

| Example | Description |
|---|---|
| [`examples/quickstart/`](examples/quickstart/) | Minimal SMTP setup — send your first notification in 10 lines |
| [`examples/all-providers/`](examples/all-providers/) | Register one provider per channel, send to all |
| [`examples/batch/`](examples/batch/) | Send 100 notifications as a batch, poll status |
| [`examples/dlq-archival/`](examples/dlq-archival/) | Simulate failures, inspect DLQ, retry |
| [`examples/http-service/`](examples/http-service/) | HTTP server wrapping Hashigo with `/notify` and `/health` endpoints |

---

## Testing

```bash
# Unit tests only
make test

# Unit + integration tests (requires Docker)
make test-integration

# Race detector
go test -race ./...

# Coverage report
go test -coverprofile=cov.out ./... && go tool cover -html=cov.out
```

Integration tests use Docker Compose to spin up Redis, MailHog, and other service containers automatically.

---

## Contributing

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for:
- Dev environment setup
- How to add a new provider
- Code style (gofmt + golangci-lint)
- PR process and commit message format

---

## Changelog

See [`CHANGELOG.md`](CHANGELOG.md).

---

## License

Apache 2.0 — see [`LICENSE`](LICENSE).
