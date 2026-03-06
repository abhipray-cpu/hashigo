package queue

import (
	"context"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRedisExtra(t *testing.T) (*miniredis.Miniredis, *RedisQueue) {
	t.Helper()
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(func() { mr.Close() })

	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	q := NewRedisQueue(client, "extra").(*RedisQueue)
	t.Cleanup(func() { _ = q.Close() })
	return mr, q
}

func makeRedisNotif(id string) *domain.Notification {
	return &domain.Notification{
		ID:              id,
		Channel:         domain.ChannelEmail,
		Priority:        domain.PriorityMedium,
		Status:          domain.StatusPending,
		Subject:         "subj",
		Body:            "body",
		Recipient:       domain.Recipient{Email: "x@y.com"},
		Metadata:        make(map[string]string),
		CallbackHeaders: make(map[string]string),
		Attachments:     []domain.Attachment{},
		CC:              []domain.Recipient{},
		BCC:             []domain.Recipient{},
	}
}

// ---------------------------------------------------------------------------
// DequeueBlocking
// ---------------------------------------------------------------------------

func TestRedisQueue_DequeueBlocking_WithItem(t *testing.T) {
	_, q := setupRedisExtra(t)
	ctx := context.Background()

	n := makeRedisNotif("db-r1")
	err := q.Enqueue(ctx, domain.PriorityMedium, n)
	require.NoError(t, err)

	got, err := q.DequeueBlocking(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "db-r1", got.ID)
}

func TestRedisQueue_DequeueBlocking_ContextCancel(t *testing.T) {
	_, q := setupRedisExtra(t)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := q.DequeueBlocking(ctx, domain.PriorityLow)
		done <- err
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		assert.Error(t, err)
	case <-time.After(3 * time.Second):
		t.Error("DequeueBlocking did not return after context cancel")
	}
}

func TestRedisQueue_DequeueBlocking_QueueClosed(t *testing.T) {
	_, q := setupRedisExtra(t)
	_ = q.Close()

	_, err := q.DequeueBlocking(context.Background(), domain.PriorityMedium)
	assert.ErrorIs(t, err, ErrQueueClosed)
}

func TestRedisQueue_DequeueBlocking_ClosedDuringLoop(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	q := NewRedisQueue(client, "closedloop").(*RedisQueue)

	done := make(chan error, 1)
	go func() {
		_, e := q.DequeueBlocking(context.Background(), domain.PriorityMedium)
		done <- e
	}()

	// Wait a bit then close the queue — the next loop iteration will see closed=true
	time.Sleep(50 * time.Millisecond)
	_ = q.Close()

	select {
	case err := <-done:
		// Should get either ErrQueueClosed or a client error
		assert.Error(t, err)
	case <-time.After(4 * time.Second):
		t.Error("DequeueBlocking did not return after queue close")
	}
}

// ---------------------------------------------------------------------------
// LenScoped
// ---------------------------------------------------------------------------

func TestRedisQueue_LenScoped_WithItems(t *testing.T) {
	_, q := setupRedisExtra(t)
	ctx := context.Background()

	_ = q.EnqueueScoped(ctx, "prov-a", domain.PriorityMedium, makeRedisNotif("s1"))
	_ = q.EnqueueScoped(ctx, "prov-a", domain.PriorityMedium, makeRedisNotif("s2"))
	_ = q.EnqueueScoped(ctx, "prov-b", domain.PriorityMedium, makeRedisNotif("s3"))

	total, err := q.LenScoped(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
}

func TestRedisQueue_LenScoped_Empty(t *testing.T) {
	_, q := setupRedisExtra(t)

	total, err := q.LenScoped(context.Background(), domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 0, total)
}

func TestRedisQueue_LenScoped_QueueClosed(t *testing.T) {
	_, q := setupRedisExtra(t)
	_ = q.Close()

	_, err := q.LenScoped(context.Background(), domain.PriorityMedium)
	assert.ErrorIs(t, err, ErrQueueClosed)
}

// ---------------------------------------------------------------------------
// DequeueScopedBlocking - extra cancel path
// ---------------------------------------------------------------------------

func TestRedisQueue_DequeueScopedBlocking_ContextCancel_Extra(t *testing.T) {
	_, q := setupRedisExtra(t)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := q.DequeueScopedBlocking(ctx, "scope-x", domain.PriorityHigh)
		done <- err
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		assert.Error(t, err)
	case <-time.After(3 * time.Second):
		t.Error("DequeueScopedBlocking did not return after context cancel")
	}
}

// ---------------------------------------------------------------------------
// EnqueueScoped / DequeueScoped - extra paths
// ---------------------------------------------------------------------------

func TestRedisQueue_EnqueueScoped_Success(t *testing.T) {
	_, q := setupRedisExtra(t)
	ctx := context.Background()

	err := q.EnqueueScoped(ctx, "prov-c", domain.PriorityHigh, makeRedisNotif("es1"))
	require.NoError(t, err)

	total, err := q.LenScoped(ctx, domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 1, total)
}

func TestRedisQueue_DequeueScoped_RoundTrip(t *testing.T) {
	_, q := setupRedisExtra(t)
	ctx := context.Background()

	_ = q.EnqueueScoped(ctx, "prov-d", domain.PriorityMedium, makeRedisNotif("ds1"))
	got, err := q.DequeueScoped(ctx, "prov-d", domain.PriorityMedium)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "ds1", got.ID)
}

// ---------------------------------------------------------------------------
// HealthCheck success path
// ---------------------------------------------------------------------------

func TestRedisQueue_HealthCheck_Success(t *testing.T) {
	_, q := setupRedisExtra(t)
	err := q.HealthCheck(context.Background())
	assert.NoError(t, err)
}

func TestRedisQueue_HealthCheck_QueueClosed(t *testing.T) {
	_, q := setupRedisExtra(t)
	_ = q.Close()
	err := q.HealthCheck(context.Background())
	assert.ErrorIs(t, err, ErrQueueClosed)
}

// ---------------------------------------------------------------------------
// NewRedisQueueWithConfig
// ---------------------------------------------------------------------------

func TestNewRedisQueueWithConfig_CustomSize(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	q := NewRedisQueueWithConfig(client, "myqueue", 500).(*RedisQueue)
	assert.NotNil(t, q)
	assert.Equal(t, 500, q.maxQueueSize)
	_ = q.Close()
}

func TestNewRedisQueueWithConfig_EmptyPrefix(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	q := NewRedisQueueWithConfig(client, "", DefaultMaxQueueSize).(*RedisQueue)
	assert.Equal(t, "hashigo:queue", q.prefix)
	_ = q.Close()
}

// ---------------------------------------------------------------------------
// Closed-queue guard branches
// ---------------------------------------------------------------------------

func TestRedisQueue_EnqueueScoped_QueueClosed(t *testing.T) {
	_, q := setupRedisExtra(t)
	_ = q.Close()
	err := q.EnqueueScoped(context.Background(), "scope", domain.PriorityMedium, makeRedisNotif("c1"))
	assert.ErrorIs(t, err, ErrQueueClosed)
}

func TestRedisQueue_DequeueScoped_QueueClosed(t *testing.T) {
	_, q := setupRedisExtra(t)
	_ = q.Close()
	_, err := q.DequeueScoped(context.Background(), "scope", domain.PriorityMedium)
	assert.ErrorIs(t, err, ErrQueueClosed)
}

func TestRedisQueue_DequeueScopedBlocking_QueueClosed(t *testing.T) {
	_, q := setupRedisExtra(t)
	_ = q.Close()
	_, err := q.DequeueScopedBlocking(context.Background(), "scope", domain.PriorityMedium)
	assert.ErrorIs(t, err, ErrQueueClosed)
}

func TestRedisQueue_DequeueScopedBlocking_WithItem(t *testing.T) {
	_, q := setupRedisExtra(t)
	ctx := context.Background()

	n := makeRedisNotif("dsb-1")
	_ = q.EnqueueScoped(ctx, "scope-p", domain.PriorityHigh, n)

	got, err := q.DequeueScopedBlocking(ctx, "scope-p", domain.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "dsb-1", got.ID)
}

func TestRedisQueue_DequeueScoped_Empty(t *testing.T) {
	_, q := setupRedisExtra(t)
	got, err := q.DequeueScoped(context.Background(), "no-scope", domain.PriorityMedium)
	assert.NoError(t, err)
	assert.Nil(t, got)
}

// ---------------------------------------------------------------------------
// EnqueueScoped full-queue path
// ---------------------------------------------------------------------------

func TestRedisQueue_EnqueueScoped_QueueFull(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	q := NewRedisQueueWithConfig(client, "scfull", 1).(*RedisQueue)
	defer func() { _ = q.Close() }()

	ctx := context.Background()

	err = q.EnqueueScoped(ctx, "prov", domain.PriorityMedium, makeRedisNotif("f1"))
	require.NoError(t, err)

	err = q.EnqueueScoped(ctx, "prov", domain.PriorityMedium, makeRedisNotif("f2"))
	assert.ErrorIs(t, err, ErrQueueFull)
}
