// Package outbound defines the secondary (driven) port interfaces that Hashigo
// uses to communicate with external infrastructure.
//
// Implementations of these interfaces live under
// internal/adapters/ and are injected into the core service via the
// functional options in pkg/hashigo.
//
// # Interfaces
//
//   - [Provider] — delivery adapter. Each messaging back-end (SMTP, Twilio,
//     FCM, Slack, …) implements this interface. Required methods:
//     Name() string, Support(Channel) bool, Send(ctx, *Notification) error,
//     HealthCheck(ctx) error.
//
//   - [Queue] — priority queue used to buffer outbound notifications between
//     the API surface and the worker pool.
//
//   - [DLQ] — dead-letter queue. Stores notifications that exhausted all retry
//     attempts so they can be inspected, replayed, or archived.
//
//   - [CircuitBreaker] — protects provider calls from cascade failures.
//
//   - [RateLimiter] — token-bucket rate limiter applied per provider.
//
//   - [RetryManager] — decides when and how to retry a failed notification.
//
//   - [Pipeline] — composable admission-control chain (validate, enrich,
//     deduplicate, …) run before a notification enters the queue.
//
//   - [Logger] — structured logging hook; defaults to no-op if not provided.
//
//   - [Metrics] — counter/histogram sink; defaults to no-op if not provided.
//
//   - [Router] — maps a notification to the correct provider(s) for its channel.
//
// # Implementing a custom Provider
//
// type myProvider struct{ /* config */ }
//
// func (p *myProvider) Name() string { return "my-provider" }
// func (p *myProvider) Support(ch domain.Channel) bool { return ch == domain.ChannelEmail }
// func (p *myProvider) Send(ctx context.Context, n *domain.Notification) error { /* … */ }
// func (p *myProvider) HealthCheck(ctx context.Context) error { /* … */ }
//
// Then register it:
//
// hashigo.WithProvider(domain.ChannelEmail, &myProvider{})
package outbound
