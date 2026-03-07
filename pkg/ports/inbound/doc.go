// Package inbound defines the primary (driving) port interfaces that represent
// the application boundary from the caller's perspective.
//
// External code (HTTP handlers, CLI commands, gRPC servers, …) should depend
// only on the interfaces in this package, not on the concrete *hashigo.Hashigo
// struct. This makes it easy to substitute a mock in tests.
//
// # NotificationService
//
// [NotificationService] is the main interface. *hashigo.Hashigo satisfies it.
//
// var svc inbound.NotificationService = h  // h is *hashigo.Hashigo
//
// Key methods:
//
//   - Send(ctx, *domain.Notification) (string, error)
//     Enqueues a notification and returns its ID.
//
//   - SendSync(ctx, *domain.Notification) error
//     Delivers synchronously; use sparingly.
//
//   - SendBatch(ctx, []*domain.Notification) (batchID string, err error)
//     Enqueues many notifications and returns a batch ID.
//
//   - GetStatus(ctx, id) (NotificationStatus, error)
//     Returns the current lifecycle state of a notification.
//
//   - GetBatchStatus(ctx, batchID) (*BatchStatus, error)
//     Returns aggregate counts (PendingCount, SentCount, FailedCount, …).
//
//   - Cancel(ctx, id) error / Retry(ctx, id) error
//     Lifecycle management.
//
//   - Stats(ctx) (*ServiceStats, error) / Health(ctx) (*HealthStatus, error)
//     Observability.
//
//   - Close(ctx) error
//     Graceful shutdown — always call on application exit.
//
// # Status Types
//
//   - [NotificationStatus] — per-notification state snapshot.
//   - [BatchStatus] — aggregate counts across a batch.
//   - [ServiceStats] — queue depths, worker counts, totals.
//   - [HealthStatus] — overall + per-provider health with circuit-breaker state.
//   - [ProviderHealth] — healthy bool + optional message for a single component.
package inbound
