# Hashigo Documentation Index

> Navigation hub for all Hashigo documentation.

---

## Getting Started

| Document | Description |
|----------|-------------|
| [README](../README.md) | Project overview, Quick Start, channel/provider matrix |
| [CONTRIBUTING](../CONTRIBUTING.md) | How to contribute, add providers, run tests |
| [CHANGELOG](../CHANGELOG.md) | Version history and release notes |

---

## Architecture

| Document | Description |
|----------|-------------|
| [Architecture](architecture.md) | C4 diagrams (Context → Container → Component), operational flow, sequence diagrams |

---

## Development

| Document | Description |
|----------|-------------|
| [TICKETS](TICKETS.md) | Backlog of engineering tickets (Epics 1–4) |

---

## Examples

Working, runnable programs under `examples/`:

| Directory | Demonstrates |
|-----------|-------------|
| `examples/quickstart/` | Minimal setup: SMTP + memory queue, send one email |
| `examples/batch/` | Sending 20 notifications as a batch, polling `GetBatchStatus` |
| `examples/dlq-archival/` | DLQ flow: failing provider → retries exhausted → inspect DLQ |
| `examples/http-service/` | HTTP server wrapping Hashigo (`POST /notify`, `GET /health`) |
| `examples/all-providers/` | Register Email, SMS, Slack, Discord, Telegram, Push via env vars |

---

## Package Reference

| Package | Purpose |
|---------|---------|
| `pkg/hashigo` | Entry point — `New()`, `Send()`, `SendBatch()`, `Close()`, options |
| `pkg/domain` | Core value objects: `Notification`, `Recipient`, `Channel`, `Priority`, `Status` |
| `pkg/ports/inbound` | Primary port interface `NotificationService` |
| `pkg/ports/outbound` | Secondary port interfaces: `Provider`, `Queue`, `DLQ`, `CircuitBreaker`, … |

Each package has a `doc.go` file with full godoc; run `go doc github.com/abhipray-cpu/hashigo/pkg/<package>` for details.

---

## Testing

```bash
# Unit tests
go test ./...

# Integration tests (requires Docker)
docker compose -f test/e2e/docker-compose.yml up -d
go test -tags=integration ./test/e2e/...
docker compose -f test/e2e/docker-compose.yml down
```

---

## License

Apache 2.0 — see [LICENSE](../LICENSE).
