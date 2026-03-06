package inbound

import (
	"context"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// DLQManager defines the interface for managing the Dead Letter Queue.
// This allows clients to inspect, retry, and archive failed notifications.
type DLQManager interface {
	// List retrieves failed notifications from the DLQ with pagination and filtering.
	List(ctx context.Context, filter *DLQFilter) (*DLQResult, error)

	// Get retrieves a specific notification from the DLQ by ID.
	Get(ctx context.Context, notificationID string) (*domain.Notification, error)

	// Retry retries a specific notification from the DLQ.
	// The notification is moved back to the queue with reset retry count.
	Retry(ctx context.Context, notificationID string) error

	// RetryBulk retries multiple notifications from the DLQ.
	// Returns the number of successfully retries notification.
	RetryBulk(ctx context.Context, notificationIDs []string) (int, error)

	// RetryAll retries all notifications matching the filter.
	// Returns the number of successfully retried notifications.
	RetryAll(ctx context.Context, filter *DLQFilter) (retriedCount int, err error)

	// Delete permanently deletes a notification from the DLQ.
	// Use with caution - this cannot be undone.
	Delete(ctx context.Context, notificationID string) error

	// DeleteBulk permanently deletes multiple notifications from the DLQ.
	DeleteBulk(ctx context.Context, notificationIDs []string) (deletedCount int, err error)

	// Archive archives notification from the DLQ for long-term storage.
	// This is typically used before deleting old notifications.
	// The archiver callback is responsible for storing the data (e.g. to S3 or database, etc)
	Archive(ctx context.Context, filter *DLQFilter, archiver ArchiveFunc) (archivedCount int, err error)

	// Purge removes all notifications from the DLQ matching the filter.
	// Use with extreme caution - this is irreversible.
	Purge(ctx context.Context, filter *DLQFilter) (purgedCount int, err error)

	// Stats returns statistics about the DLQ.
	Stats(ctx context.Context) (*DLQStats, error)

	// Export exports DLQ notifications to a specific format (JSON, CSV, etc.).
	Export(ctx context.Context, filter *DLQFilter, format ExportFormat) ([]byte, error)
}

// DLQFilter defines filtering criteria for DLQ queries.
type DLQFilter struct {
	// Channel filters by notification channel.
	Channel *domain.Channel

	// Priority filters by notification priority.
	Priority *domain.Priority

	// StartTime filters notification added after this time.
	StartTime *time.Time

	// EndTime filters notifications added before this time.
	EndTime *time.Time

	// Reason filters by the failure reason (substring match).
	Reason string

	// Provider filters by the provider that failed.
	Provider string

	// BatchID filters by batch ID.
	BatchID string

	// Limit is the maximum number of results to return.
	Limit int

	// Offset is the number of results to skip (for pagination).
	Offset int

	// SortBy specifies the field to sort by ("created_at", "failed_at",  "retry_count")
	SortBy string

	// SortOrder specifies the sort order ("asc" or "desc").
	SortOrder string
}

// DLQResult contains paginated DLQ query results.
type DLQResult struct {
	// Notifications is the list of notifications matching the filter.
	Notifications []*domain.Notification

	// TotalCount is the total number of notifications matching the filter (ignoring limit/offset).
	TotalCount int

	// Limit is the maximum number of results returned.
	Limit int

	// Offset is the number of results skipped.
	Offset int

	// HasMore indicates if there are more results available.
	HasMore bool
}

// DLQStats contains statistics about the DLQ.
type DLQStats struct {
	// TotalCount is the total number of notifications in the DLQ.
	TotalCount int

	// ByChannel contains counts per channel.
	ByChannel map[domain.Channel]int

	// ByPriority contains counts per priority.
	ByPriority map[domain.Priority]int

	// ByProvider contains counts per provider.
	ByProvider map[string]int

	// ByReason contains counts per failure reason.
	ByReason map[string]int

	// OldestNotification is the timestamp of the oldest notification in DLQ.
	OldestNotification *time.Time

	// NewestNotification is the timestamp of the newest notification in DLQ.
	NewestNotification *time.Time

	// AverageRetryCount is the average number of retries before moving to DLQ.
	AverageRetryCount float64
}

// ArchiveFunc is a callback function for archiving notifications.
// Implementation should store the notification data to long-term storage.
type ArchiveFunc func(ctx context.Context, notification *domain.Notification) error

// ExportFormat defines the export format for DLQ data.
type ExportFormat string

const (
	// ExportFormatJSON exports data as JSON.
	ExportFormatJSON ExportFormat = "json"

	// ExportFormatCSV exports data as CSV.
	ExportFormatCSV ExportFormat = "csv"

	// ExportFormatJSONL exports data as JSON Lines (one JSON object per line).
	ExportFormatJSONL ExportFormat = "jsonl"
)
