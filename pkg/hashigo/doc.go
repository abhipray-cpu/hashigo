// Package hashigo is the primary entry point for the Hashigo notification library.
//
// Hashigo is a multi-channel notification dispatcher that supports email, SMS,
// push, Slack, Discord, Telegram, WhatsApp, Teams, voice, in-app, and webhook
// channels through a clean, hexagonal architecture.
//
// # Quick Start
//
// import (
//
//	"github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/smtp"
//	memqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/memory"
//	"github.com/abhipray-cpu/hashigo/pkg/domain"
//	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
//
// )
//
// h, err := hashigo.New(
//
//	hashigo.WithQueue(memqueue.NewMemoryQueue()),
//	hashigo.WithProvider(domain.ChannelEmail, smtpProvider),
//
// )
//
// # Configuration
//
// Hashigo is configured entirely through functional options passed to [New].
// The minimum required options are [WithQueue] and at least one [WithProvider]
// call (or [WithProviders]).
//
// Optional options include:
//   - [WithWorkerCounts] — tune concurrency per priority tier.
//   - [WithCircuitBreaker] / [WithRateLimiter] — add resilience.
//   - [WithDLQ] + [WithDLQRetryConfig] — enable dead-letter queue retries.
//   - [WithRetryManager] — plug in a custom retry strategy.
//   - [WithLogger] / [WithMetrics] — observability hooks.
//   - [WithPipeline] — admission control (validation, enrichment, deduplication).
//
// # Sending Notifications
//
//   - [Hashigo.Send] — async; returns a notification ID immediately.
//   - [Hashigo.SendSync] — synchronous; blocks until delivery or error.
//   - [Hashigo.SendBatch] — async batch; returns a batch ID for polling.
//
// # Lifecycle
//
// Always call [Hashigo.Close] with a context when your application shuts down.
// This gracefully drains in-flight workers before returning.
//
// ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
// defer cancel()
// h.Close(ctx)
package hashigo
