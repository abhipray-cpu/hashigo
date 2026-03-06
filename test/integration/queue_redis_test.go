//go:build integration

package integration

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	redisqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/redis"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newRedisClient(t *testing.T) *redis.Client {
	t.Helper()
	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	return redis.NewClient(opts)
}

func makeNotification(id string, channel domain.Channel, priority domain.Priority) *domain.Notification {
	return &domain.Notification{
		ID:        id,
		Channel:   channel,
		Priority:  priority,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
	}
}

// TestRedisQueue_EnqueueDequeue verifies basic enqueue/dequeue against real Redis.
func TestRedisQueue_EnqueueDequeue(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	prefix := fmt.Sprintf("test:queue:enqueue:%d", time.Now().UnixNano())
	q := redisqueue.NewRedisQueue(client, prefix)
	defer func() { _ = q.Close() }()
	defer client.Del(context.Background(), prefix+":high", prefix+":medium", prefix+":low")

	ctx := context.Background()
	n := makeNotification("n1", domain.ChannelEmail, domain.PriorityHigh)

	require.NoError(t, q.Enqueue(ctx, domain.PriorityHigh, n))

	got, err := q.Dequeue(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, n.ID, got.ID)
	assert.Equal(t, n.Channel, got.Channel)
}

// TestRedisQueue_MultiPriority verifies that items at each priority can be independently queued.
func TestRedisQueue_MultiPriority(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	prefix := fmt.Sprintf("test:queue:priority:%d", time.Now().UnixNano())
	q := redisqueue.NewRedisQueue(client, prefix)
	defer func() { _ = q.Close() }()
	ctx := context.Background()

	require.NoError(t, q.Enqueue(ctx, domain.PriorityLow, makeNotification("low", domain.ChannelSMS, domain.PriorityLow)))
	require.NoError(t, q.Enqueue(ctx, domain.PriorityHigh, makeNotification("high", domain.ChannelEmail, domain.PriorityHigh)))
	require.NoError(t, q.Enqueue(ctx, domain.PriorityMedium, makeNotification("medium", domain.ChannelPush, domain.PriorityMedium)))

	high, err := q.Dequeue(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, "high", high.ID)

	med, err := q.Dequeue(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	assert.Equal(t, "medium", med.ID)

	low, err := q.Dequeue(ctx, domain.PriorityLow)
	require.NoError(t, err)
	assert.Equal(t, "low", low.ID)
}

// TestRedisQueue_Len verifies Len returns the correct count after enqueue/dequeue.
func TestRedisQueue_Len(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	prefix := fmt.Sprintf("test:queue:len:%d", time.Now().UnixNano())
	q := redisqueue.NewRedisQueue(client, prefix)
	defer func() { _ = q.Close() }()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		require.NoError(t, q.Enqueue(ctx, domain.PriorityMedium,
			makeNotification(fmt.Sprintf("n%d", i), domain.ChannelEmail, domain.PriorityMedium)))
	}

	length, err := q.Len(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	assert.Equal(t, 5, length)

	_, err = q.Dequeue(ctx, domain.PriorityMedium)
	require.NoError(t, err)

	length, err = q.Len(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	assert.Equal(t, 4, length)
}

// TestRedisQueue_Clear verifies that Clear empties the queue for a given priority.
func TestRedisQueue_Clear(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	prefix := fmt.Sprintf("test:queue:clear:%d", time.Now().UnixNano())
	q := redisqueue.NewRedisQueue(client, prefix)
	defer func() { _ = q.Close() }()
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		require.NoError(t, q.Enqueue(ctx, domain.PriorityLow,
			makeNotification(fmt.Sprintf("n%d", i), domain.ChannelEmail, domain.PriorityLow)))
	}

	require.NoError(t, q.Clear(ctx, domain.PriorityLow))

	length, err := q.Len(ctx, domain.PriorityLow)
	require.NoError(t, err)
	assert.Equal(t, 0, length)
}

// TestRedisQueue_Persistence verifies data survives reconnect (data at same key prefix persists).
func TestRedisQueue_Persistence(t *testing.T) {
	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)

	prefix := fmt.Sprintf("test:queue:persist:%d", time.Now().UnixNano())
	ctx := context.Background()
	n := makeNotification("persist-1", domain.ChannelEmail, domain.PriorityHigh)

	// Enqueue with first client
	c1 := redis.NewClient(opts)
	q1 := redisqueue.NewRedisQueue(c1, prefix)
	require.NoError(t, q1.Enqueue(ctx, domain.PriorityHigh, n))
	require.NoError(t, q1.Close())
	c1.Close()

	// Dequeue with second client — data should still be there
	c2 := redis.NewClient(opts)
	defer c2.Close()
	q2 := redisqueue.NewRedisQueue(c2, prefix)
	defer func() { _ = q2.Close() }()

	got, err := q2.Dequeue(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, n.ID, got.ID)
}

// TestRedisQueue_ConcurrentAccess verifies concurrent enqueue is safe and all items are stored.
func TestRedisQueue_ConcurrentAccess(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	prefix := fmt.Sprintf("test:queue:concurrent:%d", time.Now().UnixNano())
	q := redisqueue.NewRedisQueue(client, prefix)
	defer func() { _ = q.Close() }()
	ctx := context.Background()

	const producers = 5
	const perProducer = 10
	total := producers * perProducer

	var wg sync.WaitGroup
	wg.Add(producers)
	for p := 0; p < producers; p++ {
		p := p
		go func() {
			defer wg.Done()
			for i := 0; i < perProducer; i++ {
				id := fmt.Sprintf("p%d-n%d", p, i)
				_ = q.Enqueue(ctx, domain.PriorityMedium,
					makeNotification(id, domain.ChannelEmail, domain.PriorityMedium))
			}
		}()
	}
	wg.Wait()

	length, err := q.Len(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	assert.Equal(t, total, length)
}

// TestRedisQueue_CloseRejectsOps verifies that ops after Close return errors.
func TestRedisQueue_CloseRejectsOps(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	prefix := fmt.Sprintf("test:queue:close:%d", time.Now().UnixNano())
	q := redisqueue.NewRedisQueue(client, prefix)
	require.NoError(t, q.Close())

	ctx := context.Background()
	err := q.Enqueue(ctx, domain.PriorityHigh, makeNotification("x", domain.ChannelEmail, domain.PriorityHigh))
	assert.Error(t, err)
}
