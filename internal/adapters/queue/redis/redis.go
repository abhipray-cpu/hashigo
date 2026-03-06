package queue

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
	// ErrQueueClosed is returned when operations are attempted on a closed queue
	ErrQueueClosed = errors.New("queue is closed")

	// ErrQueueFull is an alias for outbound.ErrQueueFull so that callers using
	// errors.Is(err, outbound.ErrQueueFull) match errors returned by this adapter.
	ErrQueueFull = outbound.ErrQueueFull

	// ErrInvalidPriority is returned when an invalid priority level is used
	ErrInvalidPriority = errors.New("invalid priority level")
)

const (
	// DefaultMaxQueueSize is the default maximum size for each priority
	DefaultMaxQueueSize = 0
)

// RedisQueue implements the Queue interface using Redis Lists.
// It maintains separate lists for each priority level.
type RedisQueue struct {
	client       redis.UniversalClient
	prefix       string // key prefix for queue keys
	maxQueueSize int    // maximum queue size per priority (0 = unlimited)
	closed       atomic.Bool
}

// NewRedisQueue creates a new Redis-backed queue with default setting.
func NewRedisQueue(client redis.UniversalClient, prefix string) outbound.Queue {
	return NewRedisQueueWithConfig(client, prefix, DefaultMaxQueueSize)
}

// NewRedisQueueWithConfig creates a new Redis-backed queue with custom configuration.
func NewRedisQueueWithConfig(client redis.UniversalClient, prefix string, maxQueueSize int) outbound.Queue {
	if prefix == "" {
		prefix = "hashigo:queue"
	}

	return &RedisQueue{
		client:       client,
		prefix:       prefix,
		maxQueueSize: maxQueueSize,
	}
}

// queueKey generates the Redis key for a specific priority queue.
func (r *RedisQueue) queueKey(priority domain.Priority) string {
	return fmt.Sprintf("%s:%s", r.prefix, priority.String())
}

// scopedQueueKey generates the Redis key for a provider-scoped priority queue.
func (r *RedisQueue) scopedQueueKey(scope string, priority domain.Priority) string {
	return fmt.Sprintf("%s:%s:%s", r.prefix, scope, priority.String())
}

// Enqueue adds a notification to the queue with the given priority
// Uses Lua script to atomically check capacity and insert.
func (r *RedisQueue) Enqueue(ctx context.Context, priority domain.Priority, notification *domain.Notification) error {
	if r.closed.Load() {
		return ErrQueueClosed
	}

	// Serialize notification to JSON
	data, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("failed to serialize notification: %w", err)
	}

	key := r.queueKey(priority)

	// Use Lua script for atomic enqueue with capacity check
	result, err := r.client.Eval(ctx, enqueueScript, []string{key}, string(data), r.maxQueueSize).Result()
	if err != nil {
		if err.Error() == "queue full" {
			return ErrQueueFull
		}
		return fmt.Errorf("failed to enqueue notification: %w", err)
	}

	// Result should be the new length of the list
	_ = result

	return nil
}

// Dequeue retrieves and removes the highest priority notification from the queue.
// Returns nil if the queue is empty for the given priority.
func (r *RedisQueue) Dequeue(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	if r.closed.Load() {
		return nil, ErrQueueClosed
	}

	key := r.queueKey(priority)

	// Use Lua script for atomic dequeue
	result, err := r.client.Eval(ctx, dequeueScript, []string{key}).Result()
	if err != nil {
		if err == redis.Nil {
			// Queue is empty
			return nil, nil
		}
		return nil, fmt.Errorf("failed to dequeue notification: %w", err)
	}

	// Handle nil result (empty queue)
	if result == nil {
		return nil, nil
	}

	// Deserialize the notification
	data, ok := result.(string)
	if !ok {
		return nil, fmt.Errorf("unexpected result type from the dequeue script")
	}

	var notification domain.Notification
	if err := json.Unmarshal([]byte(data), &notification); err != nil {
		return nil, fmt.Errorf("failed to deserialize notification: %w", err)
	}

	return &notification, nil
}

// DequeueBlocking retrieves and removes the next notification using Redis BRPOP,
// blocking until one is available or the context is cancelled.
// Returns (nil, ctx.Err()) when the context is cancelled.
// Returns (nil, ErrQueueClosed) if the queue is closed.
func (r *RedisQueue) DequeueBlocking(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	if r.closed.Load() {
		return nil, ErrQueueClosed
	}

	key := r.queueKey(priority)
	const brpopTimeout = time.Second // 1-second BRPOP timeout; retry loop handles ctx

	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if r.closed.Load() {
			return nil, ErrQueueClosed
		}

		result, err := r.client.BRPop(ctx, brpopTimeout, key).Result()
		if err != nil {
			if err == redis.Nil {
				// Timeout expired, no item available — check ctx and retry
				continue
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("brpop failed: %w", err)
		}

		// BRPop returns [key, value]
		if len(result) < 2 {
			continue
		}

		var notification domain.Notification
		if err := json.Unmarshal([]byte(result[1]), &notification); err != nil {
			return nil, fmt.Errorf("failed to deserialize notification: %w", err)
		}

		return &notification, nil
	}
}

// Peek retrieves the next notification without removing it from the queue.
// Returns nil if the queue is empty for the given priority.
func (r *RedisQueue) Peek(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	if r.closed.Load() {
		return nil, ErrQueueClosed
	}

	key := r.queueKey(priority)

	// Use Lua script to peek at the tail element
	result, err := r.client.Eval(ctx, peekScript, []string{key}).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to peek: %w", err)
	}

	// Handle nil result (empty queue)
	if result == nil {
		return nil, nil
	}

	// Deserialize the notification
	data, ok := result.(string)
	if !ok {
		return nil, fmt.Errorf("unexpected result type from peek")
	}

	var notification domain.Notification
	if err := json.Unmarshal([]byte(data), &notification); err != nil {
		return nil, fmt.Errorf("failed to deserialize notification: %w", err)
	}

	return &notification, nil
}

// Len returns the number of notifications in the queue for the given priority.
func (r *RedisQueue) Len(ctx context.Context, priority domain.Priority) (int, error) {
	if r.closed.Load() {
		return 0, ErrQueueClosed
	}

	key := r.queueKey(priority)

	// Use Lua script to get length
	result, err := r.client.Eval(ctx, lenScript, []string{key}).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get queue length: %w", err)
	}

	length, ok := result.(int64)
	if !ok {
		return 0, fmt.Errorf("unexpected result type from len")
	}

	return int(length), nil
}

// Clear removes all notifications from the queue for the given priority.
func (r *RedisQueue) Clear(ctx context.Context, priority domain.Priority) error {
	if r.closed.Load() {
		return ErrQueueClosed
	}

	key := r.queueKey(priority)

	// Use Lua script to delete the queue
	_, err := r.client.Eval(ctx, clearScript, []string{key}).Result()
	if err != nil {
		return fmt.Errorf("failed to clear queue: %w", err)
	}

	return nil
}

// Close closes the Redis connection and releases resources.
// After closing, all operations will return ErrQueueClosed.
func (r *RedisQueue) Close() error {
	if !r.closed.CompareAndSwap(false, true) {
		return nil // already closed
	}

	// Close the Redis client
	if err := r.client.Close(); err != nil {
		return fmt.Errorf("failed to close redis client: %w", err)
	}

	return nil
}

// EnqueueScoped adds a notification to the provider-scoped queue with the given priority.
func (r *RedisQueue) EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, notification *domain.Notification) error {
	if r.closed.Load() {
		return ErrQueueClosed
	}

	data, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("failed to serialize notification: %w", err)
	}

	key := r.scopedQueueKey(scope, priority)
	result, err := r.client.Eval(ctx, enqueueScript, []string{key}, string(data), r.maxQueueSize).Result()
	if err != nil {
		if err.Error() == "queue full" {
			return ErrQueueFull
		}
		return fmt.Errorf("failed to enqueue scoped notification: %w", err)
	}
	_ = result
	return nil
}

// DequeueScoped retrieves and removes the next notification from the provider-scoped queue.
// Returns (nil, nil) if the queue is empty.
func (r *RedisQueue) DequeueScoped(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error) {
	if r.closed.Load() {
		return nil, ErrQueueClosed
	}

	key := r.scopedQueueKey(scope, priority)
	result, err := r.client.Eval(ctx, dequeueScript, []string{key}).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to dequeue scoped notification: %w", err)
	}
	if result == nil {
		return nil, nil
	}

	data, ok := result.(string)
	if !ok {
		return nil, fmt.Errorf("unexpected result type from scoped dequeue")
	}

	var notification domain.Notification
	if err := json.Unmarshal([]byte(data), &notification); err != nil {
		return nil, fmt.Errorf("failed to deserialize scoped notification: %w", err)
	}
	return &notification, nil
}

// DequeueScopedBlocking retrieves and removes the next notification from the
// provider-scoped queue using Redis BRPOP, blocking until one is available or
// the context is cancelled.
func (r *RedisQueue) DequeueScopedBlocking(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error) {
	if r.closed.Load() {
		return nil, ErrQueueClosed
	}

	key := r.scopedQueueKey(scope, priority)
	const brpopTimeout = time.Second

	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if r.closed.Load() {
			return nil, ErrQueueClosed
		}

		result, err := r.client.BRPop(ctx, brpopTimeout, key).Result()
		if err != nil {
			if err == redis.Nil {
				continue
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("brpop scoped failed: %w", err)
		}

		if len(result) < 2 {
			continue
		}

		var notification domain.Notification
		if err := json.Unmarshal([]byte(result[1]), &notification); err != nil {
			return nil, fmt.Errorf("failed to deserialize scoped notification: %w", err)
		}
		return &notification, nil
	}
}

// LenScoped returns the total number of notifications across all provider-scoped
// partitions for the given priority. It scans Redis keys matching the pattern
// "{prefix}:*:{priority}" and sums their lengths.
func (r *RedisQueue) LenScoped(ctx context.Context, priority domain.Priority) (int, error) {
	if r.closed.Load() {
		return 0, ErrQueueClosed
	}

	pattern := fmt.Sprintf("%s:*:%s", r.prefix, priority.String())
	total := 0
	var cursor uint64
	for {
		keys, next, err := r.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return 0, fmt.Errorf("failed to scan scoped queue keys: %w", err)
		}
		for _, key := range keys {
			n, err := r.client.LLen(ctx, key).Result()
			if err != nil {
				continue
			}
			total += int(n)
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return total, nil
}

// HealthCheck performs a health check on the Redis connection.
func (r *RedisQueue) HealthCheck(ctx context.Context) error {
	if r.closed.Load() {
		return ErrQueueClosed
	}

	result, err := r.client.Eval(ctx, healthCheckScript, []string{}).Result()
	if err != nil {
		return fmt.Errorf("redis health check failed: %w", err)
	}

	if result != "PONG" {
		return fmt.Errorf("unexpected health check response: %v", result)
	}

	return nil
}
