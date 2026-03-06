package dlq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/redis/go-redis/v9"
)

var (
	// ErrDLQClosed is returned when operations are attempted on a closed DLQ.
	ErrDLQClosed = errors.New("dlq is closed")

	// ErrNotificationNotFound is returned when a notification is not found in the DLQ.
	ErrNotificationNotFound = errors.New("notification not found in DLQ")
)

const (
	// DefaultPrefix is the default Redis key prefix for DLQ.
	DefaultPrefix = "hashigo:dlq"

	// Key suffixes for different data structures
	dataKeySuffix    = ":data"     // Hash for notification data
	metaKeySuffix    = ":meta"     // Hash for metadata (reason, addedAt)
	indexKeySuffix   = ":index"    // Sorted set for time-based queries
	channelKeySuffix = ":channel:" // Set for channel-based filtering
	allIDsKeySuffix  = ":ids"      // Set for all notification IDs
)

// dlqEntry stores metadata about a DLQ entry.
type dlqEntry struct {
	Reason  string    `json:"reason"`
	AddedAt time.Time `json:"added_at"`
}

// RedisDLQ is a Redis-backed implementation of the DLQ interface.
// It uses Redis data structures for efficient storage and querying:
// - Hash: stores notification JSON data
// - Hash: stores metadata (reason, timestamp)
// - Sorted Set: enables time-range queries
// - Sets: enables channel-based filtering
type RedisDLQ struct {
	client redis.UniversalClient
	prefix string
	closed atomic.Bool
	queue  outbound.Queue // Reference to queue for retry operations
}

// NewRedisDLQ creates a new Redis-backed DLQ with default configuration.
func NewRedisDLQ(client redis.UniversalClient, prefix string) outbound.DLQ {
	if prefix == "" {
		prefix = DefaultPrefix
	}

	return &RedisDLQ{
		client: client,
		prefix: prefix,
	}
}

// NewRedisDLQWithQueue creates a new Redis-backed DLQ with a queue reference for retry operations.
func NewRedisDLQWithQueue(client redis.UniversalClient, prefix string, queue outbound.Queue) outbound.DLQ {
	if prefix == "" {
		prefix = DefaultPrefix
	}

	return &RedisDLQ{
		client: client,
		prefix: prefix,
		queue:  queue,
	}
}

// Key generation helpers
func (d *RedisDLQ) dataKey() string {
	return d.prefix + dataKeySuffix
}

func (d *RedisDLQ) metaKey() string {
	return d.prefix + metaKeySuffix
}

func (d *RedisDLQ) indexKey() string {
	return d.prefix + indexKeySuffix
}

func (d *RedisDLQ) channelKey(channel domain.Channel) string {
	return d.prefix + channelKeySuffix + channel.String()
}

func (d *RedisDLQ) allIDsKey() string {
	return d.prefix + allIDsKeySuffix
}

// Add adds a notification to the DLQ.
func (d *RedisDLQ) Add(ctx context.Context, notification *domain.Notification, reason string) error {
	if d.closed.Load() {
		return ErrDLQClosed
	}

	// Create a copy and set status to failed
	notifCopy := *notification
	notifCopy.Status = domain.StatusFailed

	// Serialize notification
	data, err := json.Marshal(notifCopy)
	if err != nil {
		return fmt.Errorf("failed to marshal notification: %w", err)
	}

	// Create metadata
	meta := dlqEntry{
		Reason:  reason,
		AddedAt: time.Now(),
	}
	metaData, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// Use pipeline for atomic operations
	pipe := d.client.Pipeline()

	// Store notification data
	pipe.HSet(ctx, d.dataKey(), notification.ID, data)

	// Store metadata
	pipe.HSet(ctx, d.metaKey(), notification.ID, metaData)

	// Add to time index (sorted set with timestamp as score)
	timestamp := notification.CreatedAt
	if timestamp.IsZero() {
		timestamp = time.Now()
	}
	pipe.ZAdd(ctx, d.indexKey(), redis.Z{
		Score:  float64(timestamp.Unix()),
		Member: notification.ID,
	})

	// Add to channel index
	pipe.SAdd(ctx, d.channelKey(notification.Channel), notification.ID)

	// Add to all IDs set
	pipe.SAdd(ctx, d.allIDsKey(), notification.ID)

	// Execute pipeline
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to add notification to DLQ: %w", err)
	}

	return nil
}

// Get retrieves a notification from the DLQ by ID.
func (d *RedisDLQ) Get(ctx context.Context, id string) (*domain.Notification, error) {
	if d.closed.Load() {
		return nil, ErrDLQClosed
	}

	// Get notification data
	data, err := d.client.HGet(ctx, d.dataKey(), id).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get notification from DLQ: %w", err)
	}

	// Deserialize notification
	var notification domain.Notification
	if err := json.Unmarshal([]byte(data), &notification); err != nil {
		return nil, fmt.Errorf("failed to unmarshal notification: %w", err)
	}

	return &notification, nil
}

// List retrieves notifications from the DLQ with pagination.
func (d *RedisDLQ) List(ctx context.Context, limit, offset int) ([]*domain.Notification, error) {
	if d.closed.Load() {
		return nil, ErrDLQClosed
	}

	// Get all IDs
	ids, err := d.client.SMembers(ctx, d.allIDsKey()).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get notification IDs: %w", err)
	}

	// Apply pagination
	start := offset
	if start >= len(ids) {
		return []*domain.Notification{}, nil
	}

	end := start + limit
	if end > len(ids) {
		end = len(ids)
	}

	paginatedIDs := ids[start:end]

	// Get notifications
	return d.getNotificationsByIDs(ctx, paginatedIDs)
}

// ListByChannel retrieves notifications from the DLQ filtered by channel.
func (d *RedisDLQ) ListByChannel(ctx context.Context, channel domain.Channel, limit, offset int) ([]*domain.Notification, error) {
	if d.closed.Load() {
		return nil, ErrDLQClosed
	}

	// Get IDs for this channel
	ids, err := d.client.SMembers(ctx, d.channelKey(channel)).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get notification IDs for channel: %w", err)
	}

	// Apply pagination
	start := offset
	if start >= len(ids) {
		return []*domain.Notification{}, nil
	}

	end := start + limit
	if end > len(ids) {
		end = len(ids)
	}

	paginatedIDs := ids[start:end]

	// Get notifications
	return d.getNotificationsByIDs(ctx, paginatedIDs)
}

// ListByTimeRange retrieves notifications from the DLQ within a time range.
func (d *RedisDLQ) ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]*domain.Notification, error) {
	if d.closed.Load() {
		return nil, ErrDLQClosed
	}

	// Query sorted set by score (timestamp)
	ids, err := d.client.ZRangeByScore(ctx, d.indexKey(), &redis.ZRangeBy{
		Min: fmt.Sprintf("%d", start.Unix()),
		Max: fmt.Sprintf("%d", end.Unix()),
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to query notifications by time range: %w", err)
	}

	// Apply pagination
	startIdx := offset
	if startIdx >= len(ids) {
		return []*domain.Notification{}, nil
	}

	endIdx := startIdx + limit
	if endIdx > len(ids) {
		endIdx = len(ids)
	}

	paginatedIDs := ids[startIdx:endIdx]

	// Get notifications
	return d.getNotificationsByIDs(ctx, paginatedIDs)
}

// getNotificationsByIDs retrieves multiple notifications by their IDs.
func (d *RedisDLQ) getNotificationsByIDs(ctx context.Context, ids []string) ([]*domain.Notification, error) {
	if len(ids) == 0 {
		return []*domain.Notification{}, nil
	}

	// Use pipeline to fetch all notifications
	pipe := d.client.Pipeline()
	cmds := make([]*redis.StringCmd, len(ids))
	for i, id := range ids {
		cmds[i] = pipe.HGet(ctx, d.dataKey(), id)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to get notifications: %w", err)
	}

	// Deserialize notifications
	notifications := make([]*domain.Notification, 0, len(ids))
	for _, cmd := range cmds {
		data, err := cmd.Result()
		if err != nil {
			if err == redis.Nil {
				continue
			}
			return nil, fmt.Errorf("failed to get notification data: %w", err)
		}

		var notification domain.Notification
		if err := json.Unmarshal([]byte(data), &notification); err != nil {
			return nil, fmt.Errorf("failed to unmarshal notification: %w", err)
		}

		notifications = append(notifications, &notification)
	}

	return notifications, nil
}

// Remove removes a notification from the DLQ by ID.
func (d *RedisDLQ) Remove(ctx context.Context, id string) error {
	if d.closed.Load() {
		return ErrDLQClosed
	}

	// Get notification to find its channel
	notification, err := d.Get(ctx, id)
	if err != nil {
		return err
	}

	// If not found, nothing to remove
	if notification == nil {
		return nil
	}

	// Use pipeline for atomic operations
	pipe := d.client.Pipeline()

	// Remove from data hash
	pipe.HDel(ctx, d.dataKey(), id)

	// Remove from metadata hash
	pipe.HDel(ctx, d.metaKey(), id)

	// Remove from time index
	pipe.ZRem(ctx, d.indexKey(), id)

	// Remove from channel index
	pipe.SRem(ctx, d.channelKey(notification.Channel), id)

	// Remove from all IDs set
	pipe.SRem(ctx, d.allIDsKey(), id)

	// Execute pipeline
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to remove notification from DLQ: %w", err)
	}

	return nil
}

// Count returns the total number of notifications in the DLQ.
func (d *RedisDLQ) Count(ctx context.Context) (int, error) {
	if d.closed.Load() {
		return 0, ErrDLQClosed
	}

	count, err := d.client.SCard(ctx, d.allIDsKey()).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to count notifications: %w", err)
	}

	return int(count), nil
}

// CountByChannel returns the number of notifications in the DLQ for a specific channel.
func (d *RedisDLQ) CountByChannel(ctx context.Context, channel domain.Channel) (int, error) {
	if d.closed.Load() {
		return 0, ErrDLQClosed
	}

	count, err := d.client.SCard(ctx, d.channelKey(channel)).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to count notifications for channel: %w", err)
	}

	return int(count), nil
}

// Retry moves a notification from DLQ back to the queue for reprocessing.
func (d *RedisDLQ) Retry(ctx context.Context, id string) error {
	if d.closed.Load() {
		return ErrDLQClosed
	}

	// Get the notification
	notification, err := d.Get(ctx, id)
	if err != nil {
		return err
	}

	if notification == nil {
		return fmt.Errorf("%w: %s", ErrNotificationNotFound, id)
	}

	// Reset notification for retry
	notification.Status = domain.StatusPending
	notification.RetryCount = 0

	// If queue is available, enqueue it
	if d.queue != nil {
		if err := d.queue.Enqueue(ctx, notification.Priority, notification); err != nil {
			return fmt.Errorf("failed to enqueue notification for retry: %w", err)
		}
	}

	// Remove from DLQ
	return d.Remove(ctx, id)
}

// Clear removes all notifications from the DLQ.
func (d *RedisDLQ) Clear(ctx context.Context) error {
	if d.closed.Load() {
		return ErrDLQClosed
	}

	// Get all channels to clear their sets
	channels := []domain.Channel{
		domain.ChannelEmail,
		domain.ChannelSMS,
		domain.ChannelPush,
		domain.ChannelWebhook,
		domain.ChannelSlack,
	}

	// Use pipeline for atomic operations
	pipe := d.client.Pipeline()

	// Delete all keys
	pipe.Del(ctx, d.dataKey())
	pipe.Del(ctx, d.metaKey())
	pipe.Del(ctx, d.indexKey())
	pipe.Del(ctx, d.allIDsKey())

	for _, channel := range channels {
		pipe.Del(ctx, d.channelKey(channel))
	}

	// Execute pipeline
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to clear DLQ: %w", err)
	}

	return nil
}

// Close closes the DLQ and releases any resources.
func (d *RedisDLQ) Close() error {
	if !d.closed.CompareAndSwap(false, true) {
		return nil // Already closed — idempotent
	}

	// Close Redis client
	if err := d.client.Close(); err != nil {
		return fmt.Errorf("failed to close Redis client: %w", err)
	}

	return nil
}

// HealthCheck verifies the DLQ is healthy and can accept requests.
func (d *RedisDLQ) HealthCheck(ctx context.Context) error {
	if d.closed.Load() {
		return ErrDLQClosed
	}

	// Ping Redis
	if err := d.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis health check failed: %w", err)
	}

	return nil
}

// Update re-serialises a notification and overwrites the data stored in the DLQ
// hash. Only the notification data field is updated; metadata (reason, addedAt)
// and index structures are left unchanged.
// Returns ErrNotificationNotFound if the ID is not present in the DLQ.
func (d *RedisDLQ) Update(ctx context.Context, notification *domain.Notification) error {
	if d.closed.Load() {
		return ErrDLQClosed
	}

	// Verify the notification exists before overwriting.
	exists, err := d.client.HExists(ctx, d.dataKey(), notification.ID).Result()
	if err != nil {
		return fmt.Errorf("failed to check notification existence: %w", err)
	}
	if !exists {
		return ErrNotificationNotFound
	}

	data, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("failed to marshal notification: %w", err)
	}

	if err := d.client.HSet(ctx, d.dataKey(), notification.ID, data).Err(); err != nil {
		return fmt.Errorf("failed to update notification in DLQ: %w", err)
	}

	return nil
}
