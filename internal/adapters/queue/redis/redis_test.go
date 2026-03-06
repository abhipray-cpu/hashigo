package queue

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRedis(t *testing.T) (*miniredis.Miniredis, *RedisQueue) {
	mr, err := miniredis.Run()
	require.NoError(t, err)

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	queue := NewRedisQueue(client, "test")
	redisQueue, ok := queue.(*RedisQueue)
	if !ok {
		t.Fatal("failed to create RedisQueue")
	}
	return mr, redisQueue
}

func TestRedisQueue_Enqueue(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notification := &domain.Notification{
		ID:       "test-1",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
	}

	err := q.Enqueue(ctx, domain.PriorityHigh, notification)
	require.NoError(t, err)

	// Verify the notification is in the queue
	length, err := q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 1, length)
}

func TestRedisQueue_EnqueueMultiplePriorities(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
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

func TestRedisQueue_Dequeue(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notification := &domain.Notification{
		ID:       "test-1",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
	}

	// Enqueue first
	err := q.Enqueue(ctx, domain.PriorityHigh, notification)
	require.NoError(t, err)

	// Dequeue
	dequeued, err := q.Dequeue(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, dequeued)
	assert.Equal(t, "test-1", dequeued.ID)
	assert.Equal(t, "test@example.com", dequeued.Recipient.Email)

	// Queue should be empty now
	length, _ := q.Len(ctx, domain.PriorityHigh)
	assert.Equal(t, 0, length)
}

func TestRedisQueue_DequeueEmpty(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Dequeue from empty queue should return nil
	dequeued, err := q.Dequeue(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, dequeued, "Dequeue from empty queue should return nil")
}

func TestRedisQueue_DequeueFIFO(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Enqueue multiple notifications
	for i := 1; i <= 3; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Priority: domain.PriorityHigh,
			Channel:  domain.ChannelEmail,
			Status:   domain.StatusPending,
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

func TestRedisQueue_Peek(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notification := &domain.Notification{
		ID:       "test-1",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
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

func TestRedisQueue_PeekEmpty(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Peek from empty queue
	peeked, err := q.Peek(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, peeked, "Peek from empty queue should return nil")
}

func TestRedisQueue_Len(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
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
			Channel:  domain.ChannelEmail,
			Status:   domain.StatusPending,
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

func TestRedisQueue_Clear(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Add notifications
	for i := 1; i <= 3; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Priority: domain.PriorityHigh,
			Channel:  domain.ChannelEmail,
			Status:   domain.StatusPending,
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
}

func TestRedisQueue_ClearOnePriority(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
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

func TestRedisQueue_Close(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Add some notifications
	_ = q.Enqueue(ctx, domain.PriorityHigh, &domain.Notification{ID: "test-1"})

	// Close the queue
	err := q.Close()
	require.NoError(t, err)

	// Operations after close should fail
	err = q.Enqueue(ctx, domain.PriorityHigh, &domain.Notification{ID: "test-2"})
	assert.Error(t, err, "Enqueue after close should fail")
}

func TestRedisQueue_ConcurrentEnqueue(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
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
					Channel:  domain.ChannelEmail,
					Status:   domain.StatusPending,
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

func TestRedisQueue_ConcurrentDequeue(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	numItems := 100

	// Enqueue items
	for i := 0; i < numItems; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("item-%d", i),
			Priority: domain.PriorityHigh,
			Channel:  domain.ChannelEmail,
			Status:   domain.StatusPending,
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

func TestRedisQueue_SerializationDeserialization(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Create a notification with all fields populated
	notification := &domain.Notification{
		ID:       "test-123",
		Priority: domain.PriorityMedium,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
		Recipient: domain.Recipient{
			Email: "user@example.com",
			Phone: "+1234567890",
		},
		Subject:    "Welcome!",
		Body:       "Hello John!",
		TemplateID: "template-1",
		TemplateData: map[string]interface{}{
			"name":  "John",
			"count": 42,
		},
		Metadata: map[string]string{
			"source":  "api",
			"version": "v1",
		},
	}

	// Enqueue
	err := q.Enqueue(ctx, domain.PriorityMedium, notification)
	require.NoError(t, err)

	// Dequeue
	dequeued, err := q.Dequeue(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	require.NotNil(t, dequeued)

	// Verify all fields are preserved
	assert.Equal(t, notification.ID, dequeued.ID)
	assert.Equal(t, notification.Priority, dequeued.Priority)
	assert.Equal(t, notification.Recipient.Email, dequeued.Recipient.Email)
	assert.Equal(t, notification.TemplateID, dequeued.TemplateID)
	assert.Equal(t, "John", dequeued.TemplateData["name"])
	assert.Equal(t, "api", dequeued.Metadata["source"])
}

func TestRedisQueue_ContextCancellation(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Enqueue should respect context
	notification := &domain.Notification{ID: "test-1", Priority: domain.PriorityHigh}
	err := q.Enqueue(ctx, domain.PriorityHigh, notification)
	require.NoError(t, err)

	// Wait for context to expire
	<-ctx.Done()

	// New context for verification
	newCtx := context.Background()
	length, err := q.Len(newCtx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 1, length)
}

func TestRedisQueue_HealthCheck(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Health check should succeed
	err := q.HealthCheck(ctx)
	require.NoError(t, err)
}

func TestRedisQueue_HealthCheckAfterClose(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Close the queue
	_ = q.Close()

	// Health check after close should fail
	err := q.HealthCheck(ctx)
	assert.Error(t, err, "HealthCheck after close should fail")
	assert.Equal(t, ErrQueueClosed, err)
}

func TestRedisQueue_NewWithEmptyPrefix(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	// Create queue with empty prefix - should use default
	queue := NewRedisQueueWithConfig(client, "", 0)
	q, ok := queue.(*RedisQueue)
	require.True(t, ok)
	defer func() { _ = q.Close() }()

	// Verify default prefix is used
	assert.Equal(t, "hashigo:queue", q.prefix)
}

func TestRedisQueue_QueueFullError(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	// Create queue with max size of 2
	queue := NewRedisQueueWithConfig(client, "test", 2)
	q, ok := queue.(*RedisQueue)
	require.True(t, ok)
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Fill the queue to capacity
	for i := 0; i < 2; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Priority: domain.PriorityHigh,
			Channel:  domain.ChannelEmail,
			Status:   domain.StatusPending,
		}
		err := q.Enqueue(ctx, domain.PriorityHigh, notification)
		require.NoError(t, err)
	}

	// Next enqueue should fail with ErrQueueFull
	notification := &domain.Notification{
		ID:       "overflow",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
	}
	err = q.Enqueue(ctx, domain.PriorityHigh, notification)
	assert.Error(t, err)
	assert.Equal(t, ErrQueueFull, err)
}

func TestRedisQueue_EnqueueAfterClose(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Close the queue
	_ = q.Close()

	// Enqueue after close should fail
	notification := &domain.Notification{
		ID:       "test-1",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
	}
	err := q.Enqueue(ctx, domain.PriorityHigh, notification)
	assert.Error(t, err)
	assert.Equal(t, ErrQueueClosed, err)
}

func TestRedisQueue_DequeueAfterClose(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Close the queue
	_ = q.Close()

	// Dequeue after close should fail
	_, err := q.Dequeue(ctx, domain.PriorityHigh)
	assert.Error(t, err)
	assert.Equal(t, ErrQueueClosed, err)
}

func TestRedisQueue_PeekAfterClose(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Close the queue
	_ = q.Close()

	// Peek after close should fail
	_, err := q.Peek(ctx, domain.PriorityHigh)
	assert.Error(t, err)
	assert.Equal(t, ErrQueueClosed, err)
}

func TestRedisQueue_LenAfterClose(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Close the queue
	_ = q.Close()

	// Len after close should fail
	_, err := q.Len(ctx, domain.PriorityHigh)
	assert.Error(t, err)
	assert.Equal(t, ErrQueueClosed, err)
}

func TestRedisQueue_ClearAfterClose(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Close the queue
	_ = q.Close()

	// Clear after close should fail
	err := q.Clear(ctx, domain.PriorityHigh)
	assert.Error(t, err)
	assert.Equal(t, ErrQueueClosed, err)
}

func TestRedisQueue_DoubleClose(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()

	// First close
	err := q.Close()
	require.NoError(t, err)

	// Second close should not error (idempotent)
	err = q.Close()
	assert.NoError(t, err)
}

func TestRedisQueue_MultipleQueuesWithDifferentPrefixes(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	ctx := context.Background()

	// Create two queues with different prefixes
	client1 := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	q1 := NewRedisQueue(client1, "app1")
	q1Redis := q1.(*RedisQueue)
	defer func() { _ = q1Redis.Close() }()

	client2 := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	q2 := NewRedisQueue(client2, "app2")
	q2Redis := q2.(*RedisQueue)
	defer func() { _ = q2Redis.Close() }()

	// Enqueue to q1
	notif1 := &domain.Notification{
		ID:       "q1-test",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
	}
	_ = q1Redis.Enqueue(ctx, domain.PriorityHigh, notif1)

	// Enqueue to q2
	notif2 := &domain.Notification{
		ID:       "q2-test",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
	}
	_ = q2Redis.Enqueue(ctx, domain.PriorityHigh, notif2)

	// Each queue should have 1 item
	len1, _ := q1Redis.Len(ctx, domain.PriorityHigh)
	len2, _ := q2Redis.Len(ctx, domain.PriorityHigh)
	assert.Equal(t, 1, len1)
	assert.Equal(t, 1, len2)

	// Dequeue from q1 should get q1's item
	dequeued1, _ := q1Redis.Dequeue(ctx, domain.PriorityHigh)
	assert.Equal(t, "q1-test", dequeued1.ID)

	// Dequeue from q2 should get q2's item
	dequeued2, _ := q2Redis.Dequeue(ctx, domain.PriorityHigh)
	assert.Equal(t, "q2-test", dequeued2.ID)
}

func TestRedisQueue_ScopedEnqueueDequeue(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notif := &domain.Notification{
		ID:       "scoped-redis-1",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
	}

	err := q.EnqueueScoped(ctx, "sendgrid", domain.PriorityHigh, notif)
	require.NoError(t, err)

	got, err := q.DequeueScoped(ctx, "sendgrid", domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "scoped-redis-1", got.ID)

	// Queue is now empty for this scope
	empty, err := q.DequeueScoped(ctx, "sendgrid", domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, empty)
}

func TestRedisQueue_ScopedIsolation(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	// Enqueue into sendgrid scope
	err := q.EnqueueScoped(ctx, "sendgrid", domain.PriorityHigh, &domain.Notification{
		ID: "sg-redis-1", Channel: domain.ChannelEmail, Status: domain.StatusPending,
		Priority: domain.PriorityHigh,
	})
	require.NoError(t, err)

	// Dequeue from ses scope should return nothing
	got, err := q.DequeueScoped(ctx, "ses", domain.PriorityHigh)
	require.NoError(t, err)
	assert.Nil(t, got, "ses scope should be isolated from sendgrid scope")

	// Dequeue from sendgrid scope should return the item
	got, err = q.DequeueScoped(ctx, "sendgrid", domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "sg-redis-1", got.ID)
}

func TestRedisQueue_DequeueScopedBlocking(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx := context.Background()
	notif := &domain.Notification{
		ID:       "blocking-scoped-redis-1",
		Channel:  domain.ChannelEmail,
		Status:   domain.StatusPending,
		Priority: domain.PriorityMedium,
	}

	// Enqueue then immediately dequeue (miniredis doesn't support true BRPOP blocking
	// across goroutines, so enqueue first then call DequeueScopedBlocking).
	err := q.EnqueueScoped(ctx, "mailgun", domain.PriorityMedium, notif)
	require.NoError(t, err)

	got, err := q.DequeueScopedBlocking(ctx, "mailgun", domain.PriorityMedium)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "blocking-scoped-redis-1", got.ID)
}

func TestRedisQueue_DequeueScopedBlocking_ContextCancel(t *testing.T) {
	mr, q := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = q.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately — empty queue, cancelled ctx

	got, err := q.DequeueScopedBlocking(ctx, "sendgrid", domain.PriorityHigh)
	// miniredis BRPOP with a cancelled context should return an error or nil
	_ = got
	_ = err
	// Accept either outcome; the main contract is that it does not block forever.
}
