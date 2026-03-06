//go:build integration

package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	redisdlq "github.com/abhipray-cpu/hashigo/internal/adapters/dlq/redis"
	redisqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/redis"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newDLQ(t *testing.T, client redis.UniversalClient) *redisdlq.RedisDLQ {
	t.Helper()
	prefix := fmt.Sprintf("test:dlq:%d", time.Now().UnixNano())
	dlq := redisdlq.NewRedisDLQ(client, prefix)
	redisDLQ, ok := dlq.(*redisdlq.RedisDLQ)
	if !ok {
		t.Fatal("unexpected DLQ type")
	}
	return redisDLQ
}

// TestRedisDLQ_AddGet verifies Add stores the notification and Get retrieves it.
func TestRedisDLQ_AddGet(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()
	n := makeNotification("dlq-1", domain.ChannelEmail, domain.PriorityHigh)

	require.NoError(t, dlq.Add(ctx, n, "test failure"))

	got, err := dlq.Get(ctx, n.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, n.ID, got.ID)
	assert.Equal(t, n.Channel, got.Channel)
}

// TestRedisDLQ_List verifies List returns all added notifications.
func TestRedisDLQ_List(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	defer func() { _ = dlq.Close() }()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		n := makeNotification(fmt.Sprintf("dlq-%d", i), domain.ChannelEmail, domain.PriorityMedium)
		require.NoError(t, dlq.Add(ctx, n, "reason"))
	}

	items, err := dlq.List(ctx, 10, 0)
	require.NoError(t, err)
	assert.Len(t, items, 5)
}

// TestRedisDLQ_ListByChannel verifies ListByChannel filters correctly.
func TestRedisDLQ_ListByChannel(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	defer func() { _ = dlq.Close() }()
	ctx := context.Background()

	require.NoError(t, dlq.Add(ctx, makeNotification("e1", domain.ChannelEmail, domain.PriorityMedium), "r"))
	require.NoError(t, dlq.Add(ctx, makeNotification("e2", domain.ChannelEmail, domain.PriorityMedium), "r"))
	require.NoError(t, dlq.Add(ctx, makeNotification("s1", domain.ChannelSMS, domain.PriorityMedium), "r"))

	emailItems, err := dlq.ListByChannel(ctx, domain.ChannelEmail, 10, 0)
	require.NoError(t, err)
	assert.Len(t, emailItems, 2)

	smsItems, err := dlq.ListByChannel(ctx, domain.ChannelSMS, 10, 0)
	require.NoError(t, err)
	assert.Len(t, smsItems, 1)
}

// TestRedisDLQ_ListByTimeRange verifies ListByTimeRange filters by time window.
func TestRedisDLQ_ListByTimeRange(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	defer func() { _ = dlq.Close() }()
	ctx := context.Background()

	before := time.Now()
	require.NoError(t, dlq.Add(ctx, makeNotification("tr-1", domain.ChannelEmail, domain.PriorityMedium), "r"))
	require.NoError(t, dlq.Add(ctx, makeNotification("tr-2", domain.ChannelEmail, domain.PriorityMedium), "r"))
	after := time.Now()

	items, err := dlq.ListByTimeRange(ctx, before.Add(-time.Second), after.Add(time.Second), 10, 0)
	require.NoError(t, err)
	assert.Len(t, items, 2)

	// Outside the window should return 0
	outside, err := dlq.ListByTimeRange(ctx, after.Add(time.Hour), after.Add(2*time.Hour), 10, 0)
	require.NoError(t, err)
	assert.Len(t, outside, 0)
}

// TestRedisDLQ_Remove verifies Remove deletes the entry.
func TestRedisDLQ_Remove(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	defer func() { _ = dlq.Close() }()
	ctx := context.Background()

	n := makeNotification("rem-1", domain.ChannelEmail, domain.PriorityMedium)
	require.NoError(t, dlq.Add(ctx, n, "r"))

	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	require.NoError(t, dlq.Remove(ctx, n.ID))

	count, err = dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

// TestRedisDLQ_Count and CountByChannel verify count helpers.
func TestRedisDLQ_CountByChannel(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	defer func() { _ = dlq.Close() }()
	ctx := context.Background()

	require.NoError(t, dlq.Add(ctx, makeNotification("c1", domain.ChannelEmail, domain.PriorityMedium), "r"))
	require.NoError(t, dlq.Add(ctx, makeNotification("c2", domain.ChannelEmail, domain.PriorityMedium), "r"))
	require.NoError(t, dlq.Add(ctx, makeNotification("c3", domain.ChannelSMS, domain.PriorityMedium), "r"))

	total, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 3, total)

	emailCount, err := dlq.CountByChannel(ctx, domain.ChannelEmail)
	require.NoError(t, err)
	assert.Equal(t, 2, emailCount)
}

// TestRedisDLQ_Retry verifies Retry moves the notification back to the queue.
func TestRedisDLQ_Retry(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	queuePrefix := fmt.Sprintf("test:queue:retry:%d", time.Now().UnixNano())
	q := redisqueue.NewRedisQueue(client, queuePrefix)
	defer func() { _ = q.Close() }()

	dlqPrefix := fmt.Sprintf("test:dlq:retry:%d", time.Now().UnixNano())
	dlq := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()
	n := makeNotification("retry-1", domain.ChannelEmail, domain.PriorityHigh)
	require.NoError(t, dlq.Add(ctx, n, "transient error"))

	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	require.NoError(t, dlq.Retry(ctx, n.ID))

	// After retry the DLQ entry should be removed
	count, err = dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	// And the item should be back in the queue
	qlen, err := q.Len(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 1, qlen)
}

// TestRedisDLQ_Clear verifies Clear removes all entries.
func TestRedisDLQ_Clear(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	defer func() { _ = dlq.Close() }()
	ctx := context.Background()

	for i := 0; i < 4; i++ {
		require.NoError(t, dlq.Add(ctx,
			makeNotification(fmt.Sprintf("clr-%d", i), domain.ChannelEmail, domain.PriorityMedium), "r"))
	}

	require.NoError(t, dlq.Clear(ctx))

	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

// TestRedisDLQ_HealthCheck verifies HealthCheck passes when Redis is available.
func TestRedisDLQ_HealthCheck(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	defer func() { _ = dlq.Close() }()

	require.NoError(t, dlq.HealthCheck(context.Background()))
}

// TestRedisDLQ_CloseRejectsOps verifies that ops after Close return errors.
func TestRedisDLQ_CloseRejectsOps(t *testing.T) {
	client := newRedisClient(t)
	defer client.Close()

	dlq := newDLQ(t, client)
	require.NoError(t, dlq.Close())

	err := dlq.Add(context.Background(),
		makeNotification("x", domain.ChannelEmail, domain.PriorityHigh), "r")
	assert.Error(t, err)
}
