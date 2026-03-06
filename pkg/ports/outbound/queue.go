package outbound

import (
	"context"
	"errors"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// ErrQueueFull is returned when the queue has reached its hard capacity limit.
var ErrQueueFull = errors.New("queue is full")

// Queue defines the interface for priority queue storage.
// Implementations can use in-memory queues, Redis or other queue systems.
type Queue interface {
	// Enqueue adds a notification to the queue with the given priority.
	// Notifications are processed in priority order (high>medium>low).
	Enqueue(ctx context.Context, priority domain.Priority, notification *domain.Notification) error

	// Dequeue retrieves and removes the highest priority notification from the queue.
	// Returns nil if the queue is empty.
	// The priority parameter indicates which priority queue to dequeue from.
	Dequeue(ctx context.Context, priority domain.Priority) (*domain.Notification, error)

	// DequeueBlocking retrieves and removes the next notification from the queue,
	// blocking until one is available or the context is cancelled.
	// Returns (nil, ctx.Err()) when the context is cancelled.
	DequeueBlocking(ctx context.Context, priority domain.Priority) (*domain.Notification, error)

	// Peek retrieves the next notification without removing it from queue.
	// Returns nil if the queue is empty.
	Peek(ctx context.Context, priority domain.Priority) (*domain.Notification, error)

	// Len returns the number of notifications in the queue for the given priority.
	Len(ctx context.Context, priority domain.Priority) (int, error)

	// Clear removes all notifications from the queue for the given priority.
	Clear(ctx context.Context, priority domain.Priority) error

	// Close closes the queue and releases any resources.
	Close() error
}

// ScopedQueue extends Queue with provider-scoped operations.
// When a ScopedQueue is used, notifications are partitioned by provider so
// that a notification routed to "sendgrid" is only processed by sendgrid workers.
type ScopedQueue interface {
	Queue

	// EnqueueScoped adds a notification to the provider-scoped queue with the given priority.
	EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, notification *domain.Notification) error

	// DequeueScoped retrieves and removes the next notification from the provider-scoped queue.
	// Returns (nil, nil) if the queue is empty.
	DequeueScoped(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error)

	// DequeueScopedBlocking retrieves and removes the next notification from the
	// provider-scoped queue, blocking until one is available or the context is cancelled.
	// Returns (nil, ctx.Err()) when the context is cancelled.
	DequeueScopedBlocking(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error)

	// LenScoped returns the total number of notifications across all scoped partitions
	// for the given priority. Used by graceful-shutdown drain logic to determine
	// when in-flight work has been fully processed.
	LenScoped(ctx context.Context, priority domain.Priority) (int, error)
}
