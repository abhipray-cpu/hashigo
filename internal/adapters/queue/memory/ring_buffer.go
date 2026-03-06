package queue

import (
	"context"
	"errors"
	"sync"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

var (
	// ErrQueueClosed is returned when operations are attempted on a closed queue
	ErrQueueClosed = errors.New("queue is closed")
	// ErrQueueFull is an alias for outbound.ErrQueueFull, returned at hard cap.
	ErrQueueFull = outbound.ErrQueueFull
)

// maxRingBufferCapacity is the hard upper bound for dynamic growth.
const maxRingBufferCapacity = 1_000_000

// ringBuffer is a circular buffer implementation for storing notifications.
// It provides fixed-capacity FIFO storage with O(1) enqueue and dequeue operations.
type ringBuffer struct {
	data     []*domain.Notification
	head     int // Index where next item will be dequeued
	tail     int // Index where next item will be enqueued
	size     int // Current number of items
	capacity int // Maximum capacity
	mu       sync.Mutex
	cond     *sync.Cond
	closed   bool
}

// newRingBuffer creates a new ring buffer with the specified capacity.
func newRingBuffer(capacity int) *ringBuffer {
	rb := &ringBuffer{
		data:     make([]*domain.Notification, capacity),
		head:     0,
		tail:     0,
		size:     0,
		capacity: capacity,
		closed:   false,
	}
	rb.cond = sync.NewCond(&rb.mu)
	return rb
}

// enqueue adds a notification to the ring buffer.
// The buffer grows dynamically (doubling capacity) up to maxRingBufferCapacity.
// Returns ErrQueueFull only when the hard cap is hit.
// Returns ErrQueueClosed if the buffer is closed.
func (rb *ringBuffer) enqueue(ctx context.Context, notification *domain.Notification) error {
	// Respect context cancellation before acquiring the lock.
	if err := ctx.Err(); err != nil {
		return err
	}

	rb.mu.Lock()
	defer rb.mu.Unlock()

	if rb.closed {
		return ErrQueueClosed
	}

	// Grow the buffer if full.
	if rb.size >= rb.capacity {
		if rb.capacity >= maxRingBufferCapacity {
			return ErrQueueFull
		}
		newCap := rb.capacity * 2
		if newCap > maxRingBufferCapacity {
			newCap = maxRingBufferCapacity
		}
		// Copy items in logical order (head → tail) into a new slice.
		newData := make([]*domain.Notification, newCap)
		for i := 0; i < rb.size; i++ {
			newData[i] = rb.data[(rb.head+i)%rb.capacity]
		}
		rb.data = newData
		rb.head = 0
		rb.tail = rb.size
		rb.capacity = newCap
	}

	// Add notification at tail position
	rb.data[rb.tail] = notification
	rb.tail = (rb.tail + 1) % rb.capacity // Wrap around
	rb.size++

	// Signal one blocked dequeueBlocking waiter
	rb.cond.Signal()

	return nil
}

// dequeue removes and returns the next notification from the ring buffer.
// Returns nil, nil if the buffer is empty (non-blocking).
// Returns nil, ErrQueueClosed if the buffer is closed.
func (rb *ringBuffer) dequeue(ctx context.Context) (*domain.Notification, error) {
	// Respect context cancellation before acquiring the lock.
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rb.mu.Lock()
	defer rb.mu.Unlock()

	if rb.closed {
		return nil, ErrQueueClosed
	}

	// Non-blocking: return nil immediately if empty
	if rb.size == 0 {
		return nil, nil
	}

	// Get notification from head position
	notification := rb.data[rb.head]
	rb.data[rb.head] = nil // Clear reference for GC
	rb.head = (rb.head + 1) % rb.capacity
	rb.size--

	return notification, nil
}

// dequeueBlocking removes and returns the next notification, blocking until one
// is available or the context is cancelled.
// Returns (nil, ctx.Err()) if the context is cancelled.
// Returns (nil, ErrQueueClosed) if the buffer is closed.
func (rb *ringBuffer) dequeueBlocking(ctx context.Context) (*domain.Notification, error) {
	// Wake the waiter if the context finishes so it can detect cancellation.
	stopBroadcast := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			rb.cond.Broadcast()
		case <-stopBroadcast:
		}
	}()
	defer close(stopBroadcast)

	rb.mu.Lock()
	defer rb.mu.Unlock()

	for rb.size == 0 && !rb.closed && ctx.Err() == nil {
		rb.cond.Wait()
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if rb.closed {
		return nil, ErrQueueClosed
	}

	notification := rb.data[rb.head]
	rb.data[rb.head] = nil
	rb.head = (rb.head + 1) % rb.capacity
	rb.size--

	return notification, nil
}

// peek returns the next notification without removing it.
// Returns nil if the buffer is empty.
func (rb *ringBuffer) peek() *domain.Notification {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	if rb.size == 0 {
		return nil
	}

	return rb.data[rb.head]
}

// len returns the current number of items in the buffer.
func (rb *ringBuffer) len() int {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	return rb.size
}

// clear removes all notifications from the buffer.
func (rb *ringBuffer) clear() {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	// Clear all references for GC
	for i := 0; i < rb.capacity; i++ {
		rb.data[i] = nil
	}
	rb.head = 0
	rb.tail = 0
	rb.size = 0
}

// close closes the ring buffer and wakes all blocked dequeueBlocking callers.
func (rb *ringBuffer) close() {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	if rb.closed {
		return
	}

	rb.closed = true
	rb.cond.Broadcast() // wake all blocked dequeueBlocking callers
}
