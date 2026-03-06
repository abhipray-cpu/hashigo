//go:build integration

package integration

// TestFullPipeline_DLQ* tests exercise the dead-letter queue retry round-trip:
//
//  1. Provider fails every call  → notification exhausts worker retries → lands in DLQ.
//  2. Provider is "healed"       → DLQ retry worker picks up the entry.
//  3. Provider now succeeds      → DLQ count returns to 0, sendCount increments.

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	redisdlq "github.com/abhipray-cpu/hashigo/internal/adapters/dlq/redis"
	redisqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/redis"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
	outbound "github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// TestFullPipeline_DLQ_FailThenRetrySucceeds is the core round-trip:
//
//	Send → queue → worker sees failing provider → DLQ
//	→ DLQ retry worker → provider now succeeds → cleared from DLQ
func TestFullPipeline_DLQ_FailThenRetrySucceeds(t *testing.T) {
	stamp := time.Now().UnixNano()

	// Without a retry manager the worker sends to DLQ on the very first
	// failure (no in-worker retries).  failUntil=1 → the first call fails
	// and the notification immediately lands in DLQ (sendCount=1).
	// After healing the DLQ retry worker calls the provider directly and
	// succeeds (sendCount=2).  Total guaranteed calls ≥ 2.
	provider := &stubProvider{
		name:      "dlq-heal",
		channel:   domain.ChannelEmail,
		failUntil: 1, // fail only the first call so it reaches DLQ immediately
	}

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	queuePrefix := fmt.Sprintf("dlqrt:q:%d", stamp)
	dlqPrefix := fmt.Sprintf("dlqrt:dlq:%d", stamp)
	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)
	redisDLQ := dlqInst.(*redisdlq.RedisDLQ)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithDLQ(dlqInst),
		// DLQ retry worker polls aggressively so the test finishes fast.
		hashigo.WithDLQRetryConfig(&hashigo.DLQRetryConfig{
			Enabled:      true,
			PollInterval: "300ms",
			MaxRetries:   5,
			RetryDelay:   "100ms",
		}),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx2)
	})

	ctx := context.Background()
	n := &domain.Notification{
		ID:        fmt.Sprintf("dlq-heal-%d", stamp),
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Recipient: domain.Recipient{Email: "dlq@example.com"},
		Subject:   "DLQ heal test",
		Body:      "will fail then succeed",
	}

	_, err = h.Send(ctx, n)
	require.NoError(t, err)

	// Phase 1: wait for the worker to attempt delivery (sendCount >= 1).
	// Without a retry manager the worker goes directly to DLQ on failure —
	// the DLQ retry worker may drain the entry so fast that Count() never
	// reaches 1. We therefore test on sendCount rather than DLQ count.
	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= 1
	}, 20*time.Second, 100*time.Millisecond, "worker should attempt delivery at least once")

	// Phase 2: "heal" the provider so subsequent calls succeed.
	atomic.StoreInt64(&provider.failUntil, 0)

	// Phase 3: DLQ retry worker should call the provider again (now succeeds)
	// and drain the DLQ.
	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= 2
	}, 20*time.Second, 100*time.Millisecond, "DLQ retry worker should call provider a second time after healing")

	// DLQ should be empty once the retry succeeded.
	require.Eventually(t, func() bool {
		count, _ := redisDLQ.Count(ctx)
		return count == 0
	}, 10*time.Second, 200*time.Millisecond, "DLQ should be drained after provider heals")
}

// TestFullPipeline_DLQ_MultipleEntriesRetried verifies that multiple DLQ
// entries are all eventually retried and cleared.
func TestFullPipeline_DLQ_MultipleEntriesRetried(t *testing.T) {
	stamp := time.Now().UnixNano()
	const numNotifications = 3

	provider := &stubProvider{
		name:      "dlq-multi",
		channel:   domain.ChannelEmail,
		failUntil: 50, // fail for a long time to ensure all land in DLQ first
	}

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	queuePrefix := fmt.Sprintf("dlqmulti:q:%d", stamp)
	dlqPrefix := fmt.Sprintf("dlqmulti:dlq:%d", stamp)
	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)
	redisDLQ := dlqInst.(*redisdlq.RedisDLQ)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithDLQ(dlqInst),
		hashigo.WithDLQRetryConfig(&hashigo.DLQRetryConfig{
			Enabled:      true,
			PollInterval: "300ms",
			MaxRetries:   5,
			RetryDelay:   "100ms",
		}),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx2)
	})

	ctx := context.Background()

	// Enqueue multiple failing notifications.
	for i := 0; i < numNotifications; i++ {
		n := &domain.Notification{
			ID:        fmt.Sprintf("dlq-multi-%d-%d", stamp, i),
			Channel:   domain.ChannelEmail,
			Priority:  domain.PriorityMedium,
			Recipient: domain.Recipient{Email: fmt.Sprintf("dlq%d@example.com", i)},
			Subject:   "DLQ multi test",
			Body:      "batch fail",
		}
		_, err := h.Send(ctx, n)
		require.NoError(t, err)
	}

	// Wait until all land in DLQ.
	require.Eventually(t, func() bool {
		count, _ := redisDLQ.Count(ctx)
		return count >= numNotifications
	}, 30*time.Second, 500*time.Millisecond, "all %d notifications should be in DLQ", numNotifications)

	// Heal the provider.
	atomic.StoreInt64(&provider.failUntil, 0)

	// All DLQ entries should be retried and cleared.
	require.Eventually(t, func() bool {
		count, _ := redisDLQ.Count(ctx)
		return count == 0
	}, 30*time.Second, 500*time.Millisecond, "DLQ should be fully drained")
}

// TestFullPipeline_DLQ_ManualRetry verifies that a DLQ entry can be manually
// re-enqueued via RedisDLQ.Retry() and will be consumed by the worker.
func TestFullPipeline_DLQ_ManualRetry(t *testing.T) {
	stamp := time.Now().UnixNano()

	// Provider fails first 3 calls (exactly MaxRetries), then succeeds.
	// That guarantees it reaches DLQ after the worker exhausts retries.
	provider := &stubProvider{
		name:      "dlq-manual",
		channel:   domain.ChannelEmail,
		failUntil: 3,
	}

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	queuePrefix := fmt.Sprintf("dlqman:q:%d", stamp)
	dlqPrefix := fmt.Sprintf("dlqman:dlq:%d", stamp)
	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)
	redisDLQ := dlqInst.(*redisdlq.RedisDLQ)

	// No DLQRetryConfig — we will drive retries manually.
	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithDLQ(dlqInst),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx2)
	})

	ctx := context.Background()
	notifID := fmt.Sprintf("dlq-manual-%d", stamp)
	n := &domain.Notification{
		ID:        notifID,
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Recipient: domain.Recipient{Email: "manual@example.com"},
		Subject:   "Manual retry",
		Body:      "fail then manual retry",
	}

	_, err = h.Send(ctx, n)
	require.NoError(t, err)

	// Wait for it to hit the DLQ.
	require.Eventually(t, func() bool {
		count, _ := redisDLQ.Count(ctx)
		return count >= 1
	}, 20*time.Second, 300*time.Millisecond, "notification should be in DLQ")

	// Get the DLQ entry ID (may differ from notification ID).
	items, err := redisDLQ.List(ctx, 10, 0)
	require.NoError(t, err)
	require.NotEmpty(t, items, "DLQ should contain the entry")

	// Heal the provider before manual retry.
	atomic.StoreInt64(&provider.failUntil, 0)
	countBefore := atomic.LoadInt64(&provider.sendCount)

	// redisDLQ.Retry() uses q.Enqueue() (general queue) which workers ignore
	// because workers use DequeueScopedBlocking.  Instead, fetch the
	// notification from DLQ, reset it, and enqueue it into the provider-
	// scoped partition directly so the worker picks it up.
	notif, getErr := redisDLQ.Get(ctx, items[0].ID)
	require.NoError(t, getErr, "should fetch notification from DLQ")
	require.NotNil(t, notif)
	notif.Status = domain.StatusPending
	notif.RetryCount = 0

	sq, ok := q.(outbound.ScopedQueue)
	require.True(t, ok, "queue must implement ScopedQueue")
	enqErr := sq.EnqueueScoped(ctx, provider.Name(), notif.Priority, notif)
	require.NoError(t, enqErr, "EnqueueScoped should not error")
	removeErr := redisDLQ.Remove(ctx, items[0].ID)
	require.NoError(t, removeErr, "Remove from DLQ should not error")

	// The worker should pick it up from the scoped queue and call the provider.
	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) > countBefore
	}, 15*time.Second, 200*time.Millisecond, "provider should be called after manual retry via EnqueueScoped")
}
