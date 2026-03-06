package queue

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

const (
	// DefaultQueueCapacity defines the default capacity for the in-memory queue
	DefaultQueueCapacity = 1000
)

// scopedKey produces the map key for a provider-scoped priority bucket.
func scopedKey(scope string, priority domain.Priority) string {
	return fmt.Sprintf("%s::%s", scope, priority.String())
}

// MemoryQueue implements the Queue interface using in-memory ringbuffers.
// It maintains separate ring buffers for each priority level and is thread-safe.
type MemoryQueue struct {
	queues     map[domain.Priority]*ringBuffer
	scopedMu   sync.Mutex
	scopedBufs map[string]*ringBuffer // keyed by scopedKey(scope, priority)
	capacity   int
	closed     atomic.Bool
}

// NewMemoryQueue creates a new in-memory queue with default capacity.
func NewMemoryQueue() outbound.Queue {
	return NewMemoryQueueWithCapacity(DefaultQueueCapacity)
}

// NewMemoryQueueWithCapacity creates a new in-memory queue with specified capacity per priority.
func NewMemoryQueueWithCapacity(capacity int) outbound.Queue {
	return &MemoryQueue{
		queues: map[domain.Priority]*ringBuffer{
			domain.PriorityHigh:   newRingBuffer(capacity),
			domain.PriorityMedium: newRingBuffer(capacity),
			domain.PriorityLow:    newRingBuffer(capacity),
		},
		scopedBufs: make(map[string]*ringBuffer),
		capacity:   capacity,
	}
}

// scopedBuffer returns (creating lazily if necessary) the ring buffer for a scope+priority pair.
func (m *MemoryQueue) scopedBuffer(scope string, priority domain.Priority) *ringBuffer {
	key := scopedKey(scope, priority)
	m.scopedMu.Lock()
	defer m.scopedMu.Unlock()
	rb, ok := m.scopedBufs[key]
	if !ok {
		rb = newRingBuffer(m.capacity)
		m.scopedBufs[key] = rb
	}
	return rb
}

// Enqueue adds a notification to the queue with the given priority.
func (m *MemoryQueue) Enqueue(ctx context.Context, priority domain.Priority, notification *domain.Notification) error {
	if m.closed.Load() {
		return ErrQueueClosed
	}

	rb := m.queues[priority]
	if rb == nil {
		return ErrQueueClosed
	}

	return rb.enqueue(ctx, notification)
}

// Dequeue retrieves and removes the highest priority notification from the queue.
// It blocks if the queue is empty until an item is available or context is cancelled.
func (m *MemoryQueue) Dequeue(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	if m.closed.Load() {
		return nil, ErrQueueClosed
	}

	rb := m.queues[priority]
	if rb == nil {
		return nil, ErrQueueClosed
	}

	return rb.dequeue(ctx)
}

// DequeueBlocking retrieves and removes the next notification, blocking until one
// is available or the context is cancelled.
// Returns (nil, ctx.Err()) when the context is cancelled.
// Returns (nil, ErrQueueClosed) if the queue is closed.
func (m *MemoryQueue) DequeueBlocking(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	if m.closed.Load() {
		return nil, ErrQueueClosed
	}

	rb := m.queues[priority]
	if rb == nil {
		return nil, ErrQueueClosed
	}

	return rb.dequeueBlocking(ctx)
}

// EnqueueScoped adds a notification to the provider-scoped queue with the given priority.
func (m *MemoryQueue) EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, notification *domain.Notification) error {
	if m.closed.Load() {
		return ErrQueueClosed
	}
	return m.scopedBuffer(scope, priority).enqueue(ctx, notification)
}

// DequeueScoped retrieves and removes the next notification from the provider-scoped queue.
// Returns (nil, nil) if the queue is empty.
func (m *MemoryQueue) DequeueScoped(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error) {
	if m.closed.Load() {
		return nil, ErrQueueClosed
	}
	return m.scopedBuffer(scope, priority).dequeue(ctx)
}

// DequeueScopedBlocking retrieves and removes the next notification from the
// provider-scoped queue, blocking until one is available or the context is cancelled.
func (m *MemoryQueue) DequeueScopedBlocking(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error) {
	if m.closed.Load() {
		return nil, ErrQueueClosed
	}
	return m.scopedBuffer(scope, priority).dequeueBlocking(ctx)
}

// LenScoped returns the total number of notifications in all scoped partitions
// for the given priority. Used by graceful-shutdown drain logic.
func (m *MemoryQueue) LenScoped(ctx context.Context, priority domain.Priority) (int, error) {
	if m.closed.Load() {
		return 0, ErrQueueClosed
	}
	m.scopedMu.Lock()
	defer m.scopedMu.Unlock()

	total := 0
	suffix := "::" + priority.String()
	for key, rb := range m.scopedBufs {
		if len(key) >= len(suffix) && key[len(key)-len(suffix):] == suffix {
			total += rb.len()
		}
	}
	return total, nil
}

// Peek retrieves the next notification without removing it from the queue.
// Returns nil if the queue is empty for the given priority.
func (m *MemoryQueue) Peek(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	if m.closed.Load() {
		return nil, ErrQueueClosed
	}

	rb := m.queues[priority]
	if rb == nil {
		return nil, ErrQueueClosed
	}

	return rb.peek(), nil
}

// Len returns the number of notifications in the queue for the given priority.
func (m *MemoryQueue) Len(ctx context.Context, priority domain.Priority) (int, error) {
	if m.closed.Load() {
		return 0, ErrQueueClosed
	}

	rb := m.queues[priority]
	if rb == nil {
		return 0, ErrQueueClosed
	}

	return rb.len(), nil
}

// Clear removes all notifications from the queue for the given priority.
func (m *MemoryQueue) Clear(ctx context.Context, priority domain.Priority) error {
	if m.closed.Load() {
		return ErrQueueClosed
	}

	rb := m.queues[priority]
	if rb == nil {
		return ErrQueueClosed
	}

	rb.clear()
	return nil
}

// Close closes the queue and releases any resources.
// After closing, all operations will return ErrQueueClosed.
func (m *MemoryQueue) Close() error {
	if !m.closed.CompareAndSwap(false, true) {
		return nil // already closed
	}

	// Close all priority ring buffers
	for _, rb := range m.queues {
		rb.close()
	}

	// Close all scoped ring buffers
	m.scopedMu.Lock()
	for _, rb := range m.scopedBufs {
		rb.close()
	}
	m.scopedMu.Unlock()

	return nil
}
