package inbound

import (
	"context"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// BatchProcessor defines the interface for batch notification processing.
// This allows efficient processing of large numbers of notifications.
type BatchProcessor interface {
	// ProcessBatch processes a batch of notifications.
	// All notifications are validated, queued, and tracked as a single batch.
	// Returns a batch ID for tracking.
	ProcessBatch(ctx context.Context, batch *NotificationBatch) (batchID string, err error)

	// GetBatchStatus retrieves the current status of a batch.
	GetBatchStatus(ctx context.Context, batchID string) (*BatchStatus, error)

	// ListBatches lists all batches with pagination.
	ListBatches(ctx context.Context, limit, offset int) ([]*BatchInfo, error)

	// CancelBatch attempts to cancel all pending notifications in a batch.
	// Already sent notifications cannot be cancelled.
	CancelBatch(ctx context.Context, batchID string) error

	// RetryBatch retries all failed notifications in a batch.
	// Moves failed notifications from DLQ back to the queue.
	RetryBatch(ctx context.Context, batchID string) error

	// GetBatchMetrics returns metrics for a specific batch.
	GetBatchMetrics(ctx context.Context, batchID string) (*BatchMetrics, error)
}

// NotificationBatch represents a batch of notifications to be processed.
type NotificationBatch struct {
	// Notifications is the list of notifications in the batch.
	Notifications []*domain.Notification

	// BatchID is an optional custom batch ID.
	// If not provided, a unique ID will be generated.
	BatchID string

	// Priority is the priority for all notifications in the batch.
	// Individual notification priorities are overridden by this value.
	Priority domain.Priority

	// Metadata contains batch-level metadata.
	Metadata map[string]string

	// CallbackURL is called when the batch completes (all notifications in terminal state).
	CallbackURL string

	// MaxConcurrency limits the number of concurrent sends for this batch.
	// 0 means use the default worker pool concurrency.
	MaxConcurrency int
}

// BatchInfo contains summary information about a batch.
type BatchInfo struct {
	// BatchID is the batch identifier.
	BatchID string

	// TotalCount is the total number of notifications in the batch.
	TotalCount int

	// CompletedCount is the number of completed notifications (sent or dead).
	CompletedCount int

	// Status is the batch status ("pending", "processing", "completed", "failed").
	Status string

	// CreatedAt is when the batch was created.
	CreatedAt string

	// CompletedAt is when the batch completed (if applicable).
	CompletedAt *string

	// Metadata contains batch-level metadata.
	Metadata map[string]string
}

// BatchMetrics contains detailed metrics for a batch.
type BatchMetrics struct {
	// BatchID is the batch identifier.
	BatchID string

	// TotalCount is the total number of notifications.
	TotalCount int

	// SentCount is the number of successfully sent notifications.
	SentCount int

	// FailedCount is the number of failed notifications.
	FailedCount int

	// PendingCount is the number of pending notifications.
	PendingCount int

	// RetryingCount is the number of notifications being retried.
	RetryingCount int

	// DeadCount is the number of dead notifications.
	DeadCount int

	// AverageDuration is the average send duration in milliseconds.
	AverageDuration float64

	// SuccessRate is the success rate as a percentage (0-100).
	SuccessRate float64

	// FailureRate is the failure rate as a percentage (0-100).
	FailureRate float64

	// ChannelBreakdown contains counts per channel.
	ChannelBreakdown map[domain.Channel]int

	// StatusBreakdown contains counts per status.
	StatusBreakdown map[domain.Status]int

	// ProviderBreakdown contains counts per provider.
	ProviderBreakdown map[string]int

	// CreatedAt is when the batch was created.
	CreatedAt string

	// StartedAt is when the batch processing started.
	StartedAt *string

	// CompletedAt is when the batch completed.
	CompletedAt *string

	// TotalDuration is the total processing time in seconds.
	TotalDuration *float64
}
