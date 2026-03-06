package outbound

import (
	"context"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// DLQ (Dead Letter Queue) defines the interface for storing failed notifications.
// Notifications that exceed max retries are moved to the DLQ for later analysis or reprocessing.
type DLQ interface {
	// Add adds a notification to the DLQ.
	// The reason parameter explains why the notification was moved to the DLQ.
	Add(ctx context.Context, notification *domain.Notification, reason string) error

	// Get retrieves a notification from the DLQ by ID.
	// Returns nil if the notification is not found.
	Get(ctx context.Context, id string) (*domain.Notification, error)

	// Update updates the stored notification's fields in the DLQ.
	// Used to persist DLQ retry metadata (DLQRetryCount, DLQLastRetryAt) across restarts.
	Update(ctx context.Context, notification *domain.Notification) error

	// List retrieves notifications from the DLQ with pagination.
	// limit specifies the maximum number of notifications to return.
	// offset specifies the number of notifications to skip.
	List(ctx context.Context, limit, offset int) ([]*domain.Notification, error)

	// ListByChannel retrieves notifications from the DLQ filtered by channel.
	ListByChannel(ctx context.Context, channel domain.Channel, limit, offset int) ([]*domain.Notification, error)

	// ListByTimeRange retrieves notifications from the DLQ within a time range.
	ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]*domain.Notification, error)

	// Remove removes a notification from the DLQ by ID.
	Remove(ctx context.Context, id string) error

	// Count returns the total number of notifications in the DLQ.
	Count(ctx context.Context) (int, error)

	// CountByChannel returns the number of notifications in the DLQ for a specific channel.
	CountByChannel(ctx context.Context, channel domain.Channel) (int, error)

	// Retry moves a notification from DLQ back to the queue for reprocessing.
	// This resets the retry count and updates the status to Pending.
	Retry(ctx context.Context, id string) error

	// Clear moves all notifications from the DLQ.
	// Use with caution - typically used for testing or maintenance.
	Clear(ctx context.Context) error

	// Close closes the DLQ and releases any resources.
	Close() error
}
