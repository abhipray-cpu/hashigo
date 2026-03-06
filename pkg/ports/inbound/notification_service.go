package inbound

import (
	"context"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// NotificationService defines the primary application interface for sending notifications.
// This is the main entry point for clients using the Hashigo library.
type NotificationService interface {
	// Send sends a single notification asynchronously.
	// The notification is validated, queued, and processed by workers.
	// Returns the notification ID for tracking.
	Send(ctx context.Context, notification *domain.Notification) (string, error)

	// SendSync sends a single notification synchronously.
	// This blocks until the notification is sent or fails.
	// Use with caution - prefer Send() for better performance.
	SendSync(ctx context.Context, notification *domain.Notification) error

	// SendBatch sends multiple notifications asynchronously.
	// All notifications are validated and queued together.
	// Returns a batchID for tracking the entire batch.
	SendBatch(ctx context.Context, notifications []*domain.Notification) (batchID string, err error)

	// GetStatus retrieves the current status of a notification by ID.
	// Returns nil if the notification is not found.
	GetStatus(ctx context.Context, notificationID string) (NotificationStatus, error)

	// GetBatchStatus retrieves the status of all notifications in a batch.
	GetBatchStatus(ctx context.Context, batchID string) (*BatchStatus, error)

	// Cancel attempts to cancel a pending notification
	// Returns an error if the notification is already sent.
	Cancel(ctx context.Context, notificationID string) error

	// Retry retries a failed notification.
	// The notification is moved from DLQ back to the queue.
	Retry(ctx context.Context, notificationID string) error

	// Stats returns current service statistics.
	Stats(ctx context.Context) (*ServiceStats, error)

	// Health returns the health status of the service and all providers.
	Health(ctx context.Context) (*HealthStatus, error)

	// Close gracefully shuts down the service.
	// It waits for in-flight notifications to complete.
	Close(ctx context.Context) error
}

// NotificationStatus represents the current status of a notification.
type NotificationStatus struct {
	// ID is the notification ID.
	ID string

	// Status is the current status (Pending, Sent, Failed, Retrying, Dead).
	Status domain.Status

	// Channel is the delivery channel.
	Channel domain.Channel

	// Priority is the notification priority.
	Priority domain.Priority

	// Provider is the provider used (if sent).
	Provider string

	// RetryCount is the number of retry attempts.
	RetryCount int

	// MaxRetries is the maximum number of retries allowed.
	MaxRetries int

	// Error is last error message (if failed).
	Error string

	// CreatedAt is when notification was created.
	CreatedAt string

	// UpdatedAt is when notification was last updated.
	UpdatedAt string

	// SentAt is when the notification was successfully sent(if applicable).
	SentAt *string

	// FailureAt is when the notification last failed (if applicable).
	FailureAt *string
}

// BatchStatus represents the status of a batch of notifications.
type BatchStatus struct {
	// BatchID is the batch identifier.
	BatchID string

	// TotalCount is the total number of notifications in the batch.
	TotalCount int

	// PendingCount is the number of pending notifications.
	PendingCount int

	// SentCount is the number of successfully sent notifications.
	SentCount int

	// FailedCount is the number of failed notifications.
	FailedCount int

	// RetryingCount is the number of notifications being retried.
	RetryingCount int

	// DeadCount is the number of notifications in dead-letter queue.
	DeadCount int

	// CreatedAt is when the batch was created.
	CreatedAt string

	// CompletedAt is when the batch completed (all notifications in terminal state).
	CompletedAt *string

	// Notifications contains the status of each notification in the batch.
	Notifications []*NotificationStatus
}

// ServiceStats contains service-level statistics.
type ServiceStats struct {
	// QueueSize contains the current size of each priority queue.
	QueueSize map[domain.Priority]int

	// DLQSize is the current size of the dead letter queue.
	DLQSize int

	// TotalSent is the total number of notifications sent.
	TotalSent int

	// TotalFailed is the total number of notifications failed.
	TotalFailed int

	// TotalRetried is the total number of retries attempted.
	TotalRetried int

	// TotalDead is the total number of notifications in DLQ.
	TotalDead int

	// ActiveWorkers is the number of currently active workers
	ActiveWorkers int

	// Uptime is how long the service has been running.
	Uptime string
}

// HealthStatus represents the health of the service and its dependencies.
type HealthStatus struct {
	// Status is the overall health status ("health", "degraded", "unhealthy").
	Status string

	// Providers contains the health status of each provider.
	Providers map[string]ProviderHealth

	// Queue indicates if the queue is healthy.
	Queue ProviderHealth

	// DLQ indicates if the DLQ is healthy.
	DlQ ProviderHealth

	// CircuitBreaker contains the state of each circuit breaker.
	CircuitBreaker map[string]string

	// Timestamp is when the health check was performed.
	Timestamp string
}

// ProviderHealth represents the health status of a provider or component.
type ProviderHealth struct {
	// Healthy indicates if the component is healthy.
	Healthy bool

	// Message contains additional health information or error message.
	Message string

	// LastCheck is when the last health check was performed.
	LastCheck string
}
