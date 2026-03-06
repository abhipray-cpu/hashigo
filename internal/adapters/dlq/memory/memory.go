package dlq

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

var (
	// ErrDLQClosed is returned when operations are attempted on a closed DLQ.
	ErrDLQClosed = errors.New("dlq is closed")

	// ErrNotificationNotFound is returned when a notification is not found in the DLQ.
	ErrNotificationNotFound = errors.New("notification not found in DLQ")
)

// dlqEntry stores a notification along with metadata about why it was moved to DLQ.
type dlqEntry struct {
	notification *domain.Notification
	reason       string
	addedAt      time.Time
}

// MemoryDLQ is an in-memory implementation of the DLQ interface.
// It stores failed notifications in memory using a map for O(1) lookups.
// Thread-safe for concurrent operations.
type MemoryDLQ struct {
	mu      sync.RWMutex
	entries map[string]*dlqEntry // map[notificationID]*dlqEntry
	closed  bool
	queue   outbound.Queue // Reference to queue for retry operations
}

// NewMemoryDLQ creates a new in-memory DLQ.
func NewMemoryDLQ() *MemoryDLQ {
	return &MemoryDLQ{
		entries: make(map[string]*dlqEntry),
		closed:  false,
	}
}

// NewMemoryDLQWithQueue creates a new in-memory DLQ with a queue reference for retry operations.
func NewMemoryDLQWithQueue(queue outbound.Queue) *MemoryDLQ {
	return &MemoryDLQ{
		entries: make(map[string]*dlqEntry),
		closed:  false,
		queue:   queue,
	}
}

// Add adds a notification to the DLQ.
func (d *MemoryDLQ) Add(ctx context.Context, notification *domain.Notification, reason string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return ErrDLQClosed
	}

	// Create a copy of the notification to avoid external modifications
	notifCopy := *notification
	notifCopy.Status = domain.StatusFailed

	d.entries[notification.ID] = &dlqEntry{
		notification: &notifCopy,
		reason:       reason,
		addedAt:      time.Now(),
	}

	return nil
}

// Get retrieves a notification from the DLQ by ID.
func (d *MemoryDLQ) Get(ctx context.Context, id string) (*domain.Notification, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.closed {
		return nil, ErrDLQClosed
	}

	entry, exists := d.entries[id]
	if !exists {
		return nil, nil
	}

	// Return a copy to prevent external modifications
	notifCopy := *entry.notification
	return &notifCopy, nil
}

// List retrieves notifications from the DLQ with pagination.
func (d *MemoryDLQ) List(ctx context.Context, limit, offset int) ([]*domain.Notification, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.closed {
		return nil, ErrDLQClosed
	}

	// Convert map to slice for pagination
	var notifications []*domain.Notification
	for _, entry := range d.entries {
		notifications = append(notifications, entry.notification)
	}

	// Sort by addedAt (newest first) for consistent ordering
	// Since we're using a map, we need to maintain insertion order somehow
	// For simplicity, we'll return in arbitrary order but with pagination

	// Apply pagination
	start := offset
	if start >= len(notifications) {
		return []*domain.Notification{}, nil
	}

	end := start + limit
	if end > len(notifications) {
		end = len(notifications)
	}

	result := make([]*domain.Notification, end-start)
	for i, notif := range notifications[start:end] {
		notifCopy := *notif
		result[i] = &notifCopy
	}

	return result, nil
}

// ListByChannel retrieves notifications from the DLQ filtered by channel.
func (d *MemoryDLQ) ListByChannel(ctx context.Context, channel domain.Channel, limit, offset int) ([]*domain.Notification, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.closed {
		return nil, ErrDLQClosed
	}

	// Filter by channel
	var filtered []*domain.Notification
	for _, entry := range d.entries {
		if entry.notification.Channel == channel {
			filtered = append(filtered, entry.notification)
		}
	}

	// Apply pagination
	start := offset
	if start >= len(filtered) {
		return []*domain.Notification{}, nil
	}

	end := start + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	result := make([]*domain.Notification, end-start)
	for i, notif := range filtered[start:end] {
		notifCopy := *notif
		result[i] = &notifCopy
	}

	return result, nil
}

// ListByTimeRange retrieves notifications from the DLQ within a time range.
func (d *MemoryDLQ) ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]*domain.Notification, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.closed {
		return nil, ErrDLQClosed
	}

	// Filter by time range
	var filtered []*domain.Notification
	for _, entry := range d.entries {
		// Use the notification's CreatedAt or the addedAt time
		timestamp := entry.notification.CreatedAt
		if timestamp.IsZero() {
			timestamp = entry.addedAt
		}

		if (timestamp.Equal(start) || timestamp.After(start)) && timestamp.Before(end) {
			filtered = append(filtered, entry.notification)
		}
	}

	// Apply pagination
	startIdx := offset
	if startIdx >= len(filtered) {
		return []*domain.Notification{}, nil
	}

	endIdx := startIdx + limit
	if endIdx > len(filtered) {
		endIdx = len(filtered)
	}

	result := make([]*domain.Notification, endIdx-startIdx)
	for i, notif := range filtered[startIdx:endIdx] {
		notifCopy := *notif
		result[i] = &notifCopy
	}

	return result, nil
}

// Remove removes a notification from the DLQ by ID.
func (d *MemoryDLQ) Remove(ctx context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return ErrDLQClosed
	}

	delete(d.entries, id)
	return nil
}

// Count returns the total number of notifications in the DLQ.
func (d *MemoryDLQ) Count(ctx context.Context) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.closed {
		return 0, ErrDLQClosed
	}

	return len(d.entries), nil
}

// CountByChannel returns the number of notifications in the DLQ for a specific channel.
func (d *MemoryDLQ) CountByChannel(ctx context.Context, channel domain.Channel) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.closed {
		return 0, ErrDLQClosed
	}

	count := 0
	for _, entry := range d.entries {
		if entry.notification.Channel == channel {
			count++
		}
	}

	return count, nil
}

// Retry moves a notification from DLQ back to the queue for reprocessing.
func (d *MemoryDLQ) Retry(ctx context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return ErrDLQClosed
	}

	entry, exists := d.entries[id]
	if !exists {
		return fmt.Errorf("%w: %s", ErrNotificationNotFound, id)
	}

	// Reset notification for retry
	entry.notification.Status = domain.StatusPending
	entry.notification.RetryCount = 0

	// If queue is available, enqueue it
	if d.queue != nil {
		if err := d.queue.Enqueue(ctx, entry.notification.Priority, entry.notification); err != nil {
			return fmt.Errorf("failed to enqueue notification for retry: %w", err)
		}
	}

	// Remove from DLQ
	delete(d.entries, id)

	return nil
}

// Clear removes all notifications from the DLQ.
func (d *MemoryDLQ) Clear(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return ErrDLQClosed
	}

	d.entries = make(map[string]*dlqEntry)
	return nil
}

// Close closes the DLQ and releases any resources.
func (d *MemoryDLQ) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return nil // Idempotent
	}

	d.closed = true
	return nil
}

// Update replaces the stored notification data for an existing DLQ entry.
// Returns ErrNotificationNotFound if the notification is not in the DLQ.
func (d *MemoryDLQ) Update(ctx context.Context, notification *domain.Notification) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return ErrDLQClosed
	}

	entry, ok := d.entries[notification.ID]
	if !ok {
		return ErrNotificationNotFound
	}

	// Replace the stored copy with a fresh copy of the updated notification.
	notifCopy := *notification
	entry.notification = &notifCopy
	return nil
}
