# Changelog

All notable changes to Hashigo will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

_No unreleased changes._

---

## [1.0.0] - 2026-03-07

### Changed
- **CI pipeline**: Converted from 6 parallel jobs to a strict linear pipeline —
  `lint → test → integration-test → build → security → deps`. Each stage only
  runs when the prior stage passes (`needs:` chain, `fail-fast: true`).
- **Release pipeline**: New 6-stage linear release workflow —
  `ci-gate → validate → quality-gate → build-artifacts → prepare-notes → publish`.
  A GitHub API poll loop blocks the release until all CI check-suites on the
  exact tagged commit report `success`. Release is fully blocked if CI failed.
- **Release validation**: Tag must be valid semver; `CHANGELOG.md` must contain
  an entry for the version; `go.mod` must be tidy; coverage gate ≥ 80% re-runs
  on the exact tagged commit before any artifact is produced.
- **Release artifacts**: Example binaries compiled for `linux/amd64` and
  attached to the GitHub Release alongside the auto-extracted CHANGELOG notes.

### Fixed
- Removed hardcoded fake API token strings (Discord bot tokens, Slack bot tokens,
  Slack webhook URLs) from test files via `git filter-repo` history rewrite to
  satisfy GitHub Push Protection secret scanning rules.
- `README.md` Quick Start code example corrected to use real API
  (`smtp.NewProvider`, `hashigo.WithQueue`, `hashigo.WithProvider(channel, p)`).
- `README.md` Go version badge updated to `Go 1.22+` (matches `go.mod` minimum).
- `README.md` Configuration example updated to use actual `With*` option signatures.
- `CHANGELOG.md` `[Unreleased]` section cleared of stale in-progress entries.

---

## [0.1.0] - 2026-03-05

### Added

#### Core
- Hexagonal / Ports-and-Adapters architecture with clean `pkg/` boundary
- `hashigo.New()` with functional `With*` options pattern
- `Send()` — async notification delivery (enqueue + return ID)
- `SendSync()` — synchronous direct delivery (no queue, no retry)
- `SendBatch()` — fan-out a slice of notifications in one call
- `GetStatus()`, `Cancel()`, `Retry()` — notification lifecycle management
- `Close()` — graceful shutdown with worker drain

#### Admission Pipeline
- `IdempotencyStage` — 24-hour TTL deduplication, 500K entry cap, lazy eviction
- `SanitizerStage` — XSS strip: `<script>`, `<style>`, `<iframe>`, `on*` event attrs, `javascript:` URLs
- `EnricherStage` — ULID assignment, default priority/status, timestamps, MaxRetries
- `ValidatorStage` — channel-specific required field validation (11 channel rules)

#### Routing
- `Router` with `Registry` (write-once at bootstrap) and `HealthChecker`
- Health state machine: Healthy → Degraded (3 failures) → Unhealthy (5 failures) → recovery on success
- Platform-aware routing for Push (FCM vs APNs)

#### Worker System
- `Dispatcher` — 1 per (channel, provider) pair; manages 3 priority pools
- Priority worker pools: High (10), Medium (5), Low (2) goroutines (configurable)
- Worker loop: dequeue → cancel check → NotBefore deferral → expiry check → rate limit → circuit break → send → retry/DLQ
- `DLQRetryWorker` — background goroutine, polls DLQ every 30s, re-routes through Router

#### Resilience
- `RetryManager` — exponential backoff with full jitter, transient/permanent error classifier
- `CircuitBreaker` — per-provider, local (in-process) and Redis-backed implementations
- `RateLimiter` — per-provider token bucket, local and Redis-backed implementations

#### Queue
- `MemoryQueue` — ring-buffer backed, 1M capacity per partition, thread-safe
- `RedisQueue` — BRPOP blocking dequeue, ScopedQueue partitioning by provider name

#### Dead Letter Queue
- `MemoryDLQ` — in-process, CRUD + List + Count + Update
- `RedisDLQ` — Redis-backed with same interface

#### Channels & Providers (25 total)
- **Email**: SendGrid, AWS SES, SMTP
- **SMS**: Twilio, Vonage, Plivo
- **Push**: Firebase FCM, Apple APNs
- **Voice**: Twilio Voice, Vonage Voice
- **In-App**: Ably, Pusher, WebSocket
- **WhatsApp**: Twilio WhatsApp, Meta WhatsApp
- **Telegram**: Telegram Bot API, Telebot
- **Slack**: Slack Webhook, Slack Web API
- **Microsoft Teams**: Teams Webhook, Teams Web API
- **Discord**: Discord Webhook, Discord Web API
- **Webhook**: HTTP POST, Signed HTTP POST

#### Observability
- `Logger` — stdout and structured (JSON) implementations
- `Metrics` — log-based and Prometheus implementations (counters, gauges, histograms)

#### Testing
- 97 integration tests across all packages
- 4 fuzz targets (admission pipeline, router, worker, retry)
- 4 benchmarks (queue throughput, routing, admission, worker)
- 6 chaos tests (provider failures, circuit breaker, DLQ exhaustion, concurrent sends)

---

[Unreleased]: https://github.com/abhipray-cpu/hashigo/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/abhipray-cpu/hashigo/compare/v0.1.0...v1.0.0
[0.1.0]: https://github.com/abhipray-cpu/hashigo/releases/tag/v0.1.0
