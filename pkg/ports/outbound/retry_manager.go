package outbound

import (
	"context"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// RetryDecision contains the decision about whether to retry
type RetryDecision struct {
	ShouldRetry   bool
	NextAttempt   int
	RetryAfter    time.Duration
	ErrorCategory int
	Reason        string
}

// RetryManager defines the interface for retry logic and DLQ management.
type RetryManager interface {
	// ShouldRetry determines if a notification should be retried based on the error.
	// Returns a RetryDecision with retry details or DLQ push information.
	ShouldRetry(
		ctx context.Context,
		notification *domain.Notification,
		err error,
		currentAttempt int,
	) RetryDecision

	// ExecuteWithRetry executes an operation with automatic retry logic.
	// Handles retries, backoff, and DLQ push automatically.
	ExecuteWithRetry(
		ctx context.Context,
		notification *domain.Notification,
		operation func(context.Context) error,
	) error

	// RecordAttempt records a retry attempt for metrics and logging.
	RecordAttempt(
		ctx context.Context,
		notification *domain.Notification,
		err error,
		attempt int,
	)
}
