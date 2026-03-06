package queue

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryQueue_Enqueue(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notification := &domain.Notification{
		ID:       "test-1",
		Priority: domain.PriorityHigh,
	}

	err := q.Enqueue(ctx, domain.PriorityHigh, notification)
	require.NoError(t, err)

	// Verify the notification is in the queue
	length, err := q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 1, length)
}

func TestMemoryQueue_EnqueueMultiplePriorities(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Enqueue to high priority
	highNotif := &domain.Notification{ID: "high-1", Priority: domain.PriorityHigh}
	err := q.Enqueue(ctx, domain.PriorityHigh, highNotif)
	require.NoError(t, err)

	// Enqueue to medium priority
	mediumNotif := &domain.Notification{ID: "medium-1", Priority: domain.PriorityMedium}
	err = q.Enqueue(ctx, domain.PriorityMedium, mediumNotif)
	require.NoError(t, err)

	// Enqueue to low priority
	lowNotif := &domain.Notification{ID: "low-1", Priority: domain.PriorityLow}
	err = q.Enqueue(ctx, domain.PriorityLow, lowNotif)
	require.NoError(t, err)

	// Verify lengths
	highLen, _ := q.Len(ctx, domain.PriorityHigh)
	mediumLen, _ := q.Len(ctx, domain.PriorityMedium)
	lowLen, _ := q.Len(ctx, domain.PriorityLow)

	assert.Equal(t, 1, highLen)
	assert.Equal(t, 1, mediumLen)
	assert.Equal(t, 1, lowLen)
}

func TestMemoryQueue_Dequeue(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notification := &domain.Notification{
		ID:       "test-1",
		Priority: domain.PriorityHigh,
	}

	// Enqueue first
	err := q.Enqueue(ctx, domain.PriorityHigh, notification)
	require.NoError(t, err)

	// Dequeue
	dequeued, err := q.Dequeue(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, dequeued)
	assert.Equal(t, "test-1", dequeued.ID)

	// Queue should be empty now
	length, _ := q.Len(ctx, domain.PriorityHigh)
	assert.Equal(t, 0, length)
}

func TestMemoryQueue_DequeueEmpty(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Dequeue from empty queue
	dequeued, err := q.Dequeue(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, dequeued, "Dequeue from empty queue should return nil")
}

func TestMemoryQueue_DequeueFIFO(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Enqueue multiple notifications
	for i := 1; i <= 3; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Priority: domain.PriorityHigh,
		}
		err := q.Enqueue(ctx, domain.PriorityHigh, notification)
		require.NoError(t, err)
	}

	// Dequeue should be FIFO
	first, _ := q.Dequeue(ctx, domain.PriorityHigh)
	assert.Equal(t, "test-1", first.ID)

	second, _ := q.Dequeue(ctx, domain.PriorityHigh)
	assert.Equal(t, "test-2", second.ID)

	third, _ := q.Dequeue(ctx, domain.PriorityHigh)
	assert.Equal(t, "test-3", third.ID)
}

func TestMemoryQueue_Peek(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notification := &domain.Notification{
		ID:       "test-1",
		Priority: domain.PriorityHigh,
	}

	// Enqueue
	err := q.Enqueue(ctx, domain.PriorityHigh, notification)
	require.NoError(t, err)

	// Peek should return notification without removing it
	peeked, err := q.Peek(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, peeked)
	assert.Equal(t, "test-1", peeked.ID)

	// Queue should still have 1 item
	length, _ := q.Len(ctx, domain.PriorityHigh)
	assert.Equal(t, 1, length)

	// Peek again should return the same notification
	peekedAgain, err := q.Peek(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, peeked.ID, peekedAgain.ID)
}

func TestMemoryQueue_PeekEmpty(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Peek from empty queue
	peeked, err := q.Peek(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, peeked, "Peek from empty queue should return nil")
}

func TestMemoryQueue_Len(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Initially empty
	length, err := q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 0, length)

	// Add notifications
	for i := 1; i <= 5; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Priority: domain.PriorityHigh,
		}
		_ = q.Enqueue(ctx, domain.PriorityHigh, notification)
	}

	// Check length
	length, err = q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 5, length)

	// Dequeue one
	_, _ = q.Dequeue(ctx, domain.PriorityHigh)

	// Check length again
	length, err = q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 4, length)
}

func TestMemoryQueue_Clear(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Add notifications
	for i := 1; i <= 3; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Priority: domain.PriorityHigh,
		}
		_ = q.Enqueue(ctx, domain.PriorityHigh, notification)
	}

	// Verify queue has items
	length, _ := q.Len(ctx, domain.PriorityHigh)
	assert.Equal(t, 3, length)

	// Clear the queue
	err := q.Clear(ctx, domain.PriorityHigh)
	require.NoError(t, err)

	// Queue should be empty
	length, err = q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 0, length)

	// Dequeue should return nil
	dequeued, err := q.Dequeue(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, dequeued)
}

func TestMemoryQueue_ClearOnePriority(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Add to high and medium
	_ = q.Enqueue(ctx, domain.PriorityHigh, &domain.Notification{ID: "high-1"})
	_ = q.Enqueue(ctx, domain.PriorityMedium, &domain.Notification{ID: "medium-1"})

	// Clear only high priority
	err := q.Clear(ctx, domain.PriorityHigh)
	require.NoError(t, err)

	// High should be empty, medium should still have item
	highLen, _ := q.Len(ctx, domain.PriorityHigh)
	mediumLen, _ := q.Len(ctx, domain.PriorityMedium)

	assert.Equal(t, 0, highLen)
	assert.Equal(t, 1, mediumLen)
}

func TestMemoryQueue_Close(t *testing.T) {
	q := NewMemoryQueue()

	ctx := context.Background()

	// Add some notifications
	_ = q.Enqueue(ctx, domain.PriorityHigh, &domain.Notification{ID: "test-1"})

	// Close the queue
	err := q.Close()
	require.NoError(t, err)

	// Operations after close should fail
	err = q.Enqueue(ctx, domain.PriorityHigh, &domain.Notification{ID: "test-2"})
	assert.Error(t, err, "Enqueue after close should fail")

	_, err = q.Dequeue(ctx, domain.PriorityHigh)
	assert.Error(t, err, "Dequeue after close should fail")

	_, err = q.Peek(ctx, domain.PriorityHigh)
	assert.Error(t, err, "Peek after close should fail")

	_, err = q.Len(ctx, domain.PriorityHigh)
	assert.Error(t, err, "Len after close should fail")

	err = q.Clear(ctx, domain.PriorityHigh)
	assert.Error(t, err, "Clear after close should fail")
}

func TestMemoryQueue_ConcurrentEnqueue(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	var wg sync.WaitGroup
	numGoroutines := 10
	itemsPerGoroutine := 10

	// Concurrent enqueues
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(routineID int) {
			defer wg.Done()
			for j := 0; j < itemsPerGoroutine; j++ {
				notification := &domain.Notification{
					ID:       fmt.Sprintf("routine-%d-item-%d", routineID, j),
					Priority: domain.PriorityHigh,
				}
				_ = q.Enqueue(ctx, domain.PriorityHigh, notification)
			}
		}(i)
	}

	wg.Wait()

	// Verify all items were added
	length, err := q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, numGoroutines*itemsPerGoroutine, length)
}

func TestMemoryQueue_ConcurrentDequeue(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	numItems := 100

	// Enqueue items
	for i := 0; i < numItems; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("item-%d", i),
			Priority: domain.PriorityHigh,
		}
		_ = q.Enqueue(ctx, domain.PriorityHigh, notification)
	}

	// Concurrent dequeues
	var wg sync.WaitGroup
	numGoroutines := 10
	dequeued := make(chan *domain.Notification, numItems)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				notif, err := q.Dequeue(ctx, domain.PriorityHigh)
				if err != nil || notif == nil {
					return
				}
				dequeued <- notif
			}
		}()
	}

	wg.Wait()
	close(dequeued)

	// Verify all items were dequeued
	count := 0
	for range dequeued {
		count++
	}
	assert.Equal(t, numItems, count)

	// Queue should be empty
	length, _ := q.Len(ctx, domain.PriorityHigh)
	assert.Equal(t, 0, length)
}

func TestMemoryQueue_ConcurrentMixedOperations(t *testing.T) {
	q := NewMemoryQueue()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	var wg sync.WaitGroup
	numOps := 50

	// Concurrent enqueues
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < numOps; i++ {
			_ = q.Enqueue(ctx, domain.PriorityHigh, &domain.Notification{
				ID: fmt.Sprintf("enqueue-%d", i),
			})
		}
	}()

	// Concurrent dequeues
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < numOps/2; i++ {
			_, _ = q.Dequeue(ctx, domain.PriorityHigh)
		}
	}()

	// Concurrent peeks
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < numOps; i++ {
			_, _ = q.Peek(ctx, domain.PriorityHigh)
		}
	}()

	// Concurrent length checks
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < numOps; i++ {
			_, _ = q.Len(ctx, domain.PriorityHigh)
		}
	}()

	wg.Wait()

	// Queue should be in a consistent state
	length, err := q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.True(t, length >= 0, "Length should be non-negative")
}
func TestMemoryQueue_WithCapacity(t *testing.T) {
	capacity := 3
	q := NewMemoryQueueWithCapacity(capacity)
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Fill the queue to its initial capacity.
	for i := 0; i < capacity; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Priority: domain.PriorityHigh,
		}
		err := q.Enqueue(ctx, domain.PriorityHigh, notification)
		require.NoError(t, err)
	}

	// Queue should be at its initial capacity.
	length, _ := q.Len(ctx, domain.PriorityHigh)
	assert.Equal(t, capacity, length)

	// Enqueuing beyond the initial capacity should succeed (buffer grows dynamically).
	extra := &domain.Notification{ID: "overflow", Priority: domain.PriorityHigh}
	err := q.Enqueue(ctx, domain.PriorityHigh, extra)
	assert.NoError(t, err, "buffer should grow dynamically rather than reject the enqueue")

	length, _ = q.Len(ctx, domain.PriorityHigh)
	assert.Equal(t, capacity+1, length)
}

func TestMemoryQueue_RingBufferWraparound(t *testing.T) {
	capacity := 5
	q := NewMemoryQueueWithCapacity(capacity)
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Fill and empty the queue multiple times to test wraparound
	for round := 0; round < 3; round++ {
		// Fill the queue
		for i := 0; i < capacity; i++ {
			notification := &domain.Notification{
				ID:       fmt.Sprintf("round-%d-item-%d", round, i),
				Priority: domain.PriorityHigh,
			}
			err := q.Enqueue(ctx, domain.PriorityHigh, notification)
			require.NoError(t, err)
		}

		// Empty the queue
		for i := 0; i < capacity; i++ {
			notif, err := q.Dequeue(ctx, domain.PriorityHigh)
			require.NoError(t, err)
			require.NotNil(t, notif)
			assert.Equal(t, fmt.Sprintf("round-%d-item-%d", round, i), notif.ID)
		}

		// Queue should be empty
		length, _ := q.Len(ctx, domain.PriorityHigh)
		assert.Equal(t, 0, length)
	}
}

func TestMemoryQueue_ScopedEnqueueDequeue(t *testing.T) {
	q := NewMemoryQueueWithCapacity(10)
	sq, ok := q.(interface {
		EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, notification *domain.Notification) error
		DequeueScoped(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error)
	})
	require.True(t, ok, "MemoryQueue must implement ScopedQueue")
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notif := &domain.Notification{ID: "scoped-1", Priority: domain.PriorityHigh}

	err := sq.EnqueueScoped(ctx, "sendgrid", domain.PriorityHigh, notif)
	require.NoError(t, err)

	got, err := sq.DequeueScoped(ctx, "sendgrid", domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "scoped-1", got.ID)

	// Queue is now empty for this scope
	empty, err := sq.DequeueScoped(ctx, "sendgrid", domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, empty)
}

func TestMemoryQueue_ScopedIsolation(t *testing.T) {
	q := NewMemoryQueueWithCapacity(10)
	sq, ok := q.(interface {
		EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, notification *domain.Notification) error
		DequeueScoped(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error)
	})
	require.True(t, ok, "MemoryQueue must implement ScopedQueue")
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Enqueue into sendgrid scope
	err := sq.EnqueueScoped(ctx, "sendgrid", domain.PriorityHigh, &domain.Notification{ID: "sg-1"})
	require.NoError(t, err)

	// Dequeue from ses scope should return nothing
	got, err := sq.DequeueScoped(ctx, "ses", domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, got, "ses scope should be isolated from sendgrid scope")

	// Dequeue from sendgrid scope should return the item
	got, err = sq.DequeueScoped(ctx, "sendgrid", domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "sg-1", got.ID)
}

func TestMemoryQueue_DequeueScopedBlocking(t *testing.T) {
	q := NewMemoryQueueWithCapacity(10)
	sq, ok := q.(interface {
		EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, notification *domain.Notification) error
		DequeueScopedBlocking(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error)
	})
	require.True(t, ok, "MemoryQueue must implement ScopedQueue")
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notif := &domain.Notification{ID: "blocking-scoped-1", Priority: domain.PriorityMedium}

	// Enqueue asynchronously after a short delay
	go func() {
		_ = sq.EnqueueScoped(ctx, "mailgun", domain.PriorityMedium, notif)
	}()

	got, err := sq.DequeueScopedBlocking(ctx, "mailgun", domain.PriorityMedium)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "blocking-scoped-1", got.ID)
}

func TestMemoryQueue_DequeueScopedBlocking_ContextCancel(t *testing.T) {
	q := NewMemoryQueueWithCapacity(10)
	sq, ok := q.(interface {
		DequeueScopedBlocking(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error)
	})
	require.True(t, ok, "MemoryQueue must implement ScopedQueue")
	defer func() { _ = q.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	got, err := sq.DequeueScopedBlocking(ctx, "sendgrid", domain.PriorityHigh)
	assert.Nil(t, got)
	assert.Error(t, err)
}

// ---------------------------------------------------------------------------
// HASH-007F: Dynamic ring-buffer growth
// ---------------------------------------------------------------------------

func TestRingBuffer_GrowsDynamically(t *testing.T) {
	// Start with a very small ring buffer (capacity 2) and enqueue more items
	// than the initial capacity to verify the buffer grows instead of returning
	// ErrQueueFull.
	rb := newRingBuffer(2)
	ctx := context.Background()

	notifications := []*domain.Notification{
		{ID: "n1"}, {ID: "n2"}, {ID: "n3"}, {ID: "n4"}, {ID: "n5"},
	}

	for _, n := range notifications {
		err := rb.enqueue(ctx, n)
		require.NoError(t, err, "expected ring buffer to grow rather than reject enqueue")
	}

	require.Equal(t, len(notifications), rb.len())

	// Dequeue all and verify FIFO order.
	for i, want := range notifications {
		got, err := rb.dequeue(ctx)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, want.ID, got.ID, "item %d out of order", i)
	}
}

func TestRingBuffer_HardCapReturnsErrQueueFull(t *testing.T) {
	// Use a very small hard-cap by filling up to maxRingBufferCapacity
	// would be prohibitively slow, so we test the error path by manipulating
	// a ring buffer that is already at the max capacity sentinel.
	//
	// Strategy: create a ring buffer whose capacity is already at the max,
	// force size == capacity, and verify enqueue returns ErrQueueFull without
	// attempting to grow.
	rb := newRingBuffer(maxRingBufferCapacity)
	// Manually set size to simulate a full buffer at the hard cap.
	rb.size = maxRingBufferCapacity

	ctx := context.Background()
	err := rb.enqueue(ctx, &domain.Notification{ID: "overflow"})
	require.ErrorIs(t, err, ErrQueueFull)
}
