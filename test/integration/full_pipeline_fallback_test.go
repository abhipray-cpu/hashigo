//go:build integration

package integration

// TestFullPipeline_Fallback* tests verify hashigo's health-aware routing:
// when the primary provider accumulates enough consecutive failures it becomes
// Unhealthy and the router starts sending subsequent notifications to the
// secondary provider instead.
//
// Architecture note: each provider gets its own scoped worker queue and worker
// pool.  Fallback happens at *enqueue* time — the router picks the healthiest
// provider for each new notification.  A notification already in the primary's
// queue is retried against the primary; only NEW notifications after the
// primary is marked Unhealthy are routed to the secondary.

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
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFullPipeline_Fallback_SecondaryUsedAfterPrimaryUnhealthy sends a burst
// of notifications.  The primary fails every call; after the health checker
// marks it Unhealthy (≥5 consecutive failures) the router directs subsequent
// notifications to the secondary.  We assert secondary eventually receives at
// least one notification.
func TestFullPipeline_Fallback_SecondaryUsedAfterPrimaryUnhealthy(t *testing.T) {
	stamp := time.Now().UnixNano()
	const burst = 30 // enough to push primary past the unhealthy threshold (5)

	primary := &stubProvider{name: "fallback-primary", channel: domain.ChannelEmail, failUntil: 9999}
	secondary := &stubProvider{name: "fallback-secondary", channel: domain.ChannelEmail}

	h := newHashigoInstanceWithProviders(t,
		fmt.Sprintf("fb:q:%d", stamp),
		fmt.Sprintf("fb:dlq:%d", stamp),
		domain.ChannelEmail,
		primary, secondary,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Drip-feed notifications.  Early ones go to primary (healthy), later ones
	// go to secondary once primary is marked unhealthy by the health checker.
	for i := 0; i < burst; i++ {
		n := &domain.Notification{
			ID:        fmt.Sprintf("fb-%d-%d", stamp, i),
			Channel:   domain.ChannelEmail,
			Priority:  domain.PriorityHigh,
			Recipient: domain.Recipient{Email: fmt.Sprintf("fb%d@example.com", i)},
			Subject:   "Fallback test",
			Body:      "routing test",
		}
		_, err := h.Send(ctx, n)
		require.NoError(t, err)
		// Small gap so the health checker has time to update between batches.
		time.Sleep(20 * time.Millisecond)
	}

	// Secondary must eventually receive at least one notification (routed after
	// primary became Unhealthy).
	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&secondary.sendCount) >= 1
	}, 25*time.Second, 200*time.Millisecond,
		"secondary provider should receive notifications once primary is unhealthy")

	assert.GreaterOrEqual(t, atomic.LoadInt64(&secondary.sendCount), int64(1))
	t.Logf("primary calls=%d  secondary calls=%d",
		atomic.LoadInt64(&primary.sendCount),
		atomic.LoadInt64(&secondary.sendCount))
}

// TestFullPipeline_Fallback_BothFailGoesToDLQ ensures that when both providers
// fail the notification eventually lands in the DLQ rather than being silently
// dropped.
func TestFullPipeline_Fallback_BothFailGoesToDLQ(t *testing.T) {
	stamp := time.Now().UnixNano()

	primary := &stubProvider{name: "both-fail-p", channel: domain.ChannelEmail, failUntil: 9999}
	secondary := &stubProvider{name: "both-fail-s", channel: domain.ChannelEmail, failUntil: 9999}

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	queuePrefix := fmt.Sprintf("fb2:q:%d", stamp)
	dlqPrefix := fmt.Sprintf("fb2:dlq:%d", stamp)
	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)
	redisDLQ := dlqInst.(*redisdlq.RedisDLQ)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProviders(map[domain.Channel][]outbound.Provider{
			domain.ChannelEmail: {primary, secondary},
		}),
		hashigo.WithDLQ(dlqInst),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx2)
	})

	ctx := context.Background()
	n := &domain.Notification{
		ID:        fmt.Sprintf("fb2-%d", stamp),
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Recipient: domain.Recipient{Email: "both-fail@example.com"},
		Subject:   "Both fail",
		Body:      "should end up in DLQ",
	}

	_, err = h.Send(ctx, n)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		count, _ := redisDLQ.Count(ctx)
		return count >= 1
	}, 20*time.Second, 300*time.Millisecond, "notification should land in DLQ when all providers fail")

	count, err := redisDLQ.Count(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, 1)
}

// TestFullPipeline_Fallback_OnlyOneProvider_AlwaysSucceeds is the base case:
// one provider, always succeeds, all notifications delivered.
func TestFullPipeline_Fallback_OnlyOneProvider_AlwaysSucceeds(t *testing.T) {
	stamp := time.Now().UnixNano()
	const n = 5

	provider := &stubProvider{name: "single-ok", channel: domain.ChannelEmail}

	h := newHashigoInstanceWithProviders(t,
		fmt.Sprintf("fb3:q:%d", stamp),
		fmt.Sprintf("fb3:dlq:%d", stamp),
		domain.ChannelEmail,
		provider,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	for i := 0; i < n; i++ {
		notif := &domain.Notification{
			ID:        fmt.Sprintf("fb3-%d-%d", stamp, i),
			Channel:   domain.ChannelEmail,
			Priority:  domain.PriorityHigh,
			Recipient: domain.Recipient{Email: fmt.Sprintf("ok%d@example.com", i)},
			Subject:   "Single provider",
			Body:      "all good",
		}
		_, err := h.Send(ctx, notif)
		require.NoError(t, err)
	}

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= int64(n)
	}, 12*time.Second, 100*time.Millisecond, "single provider should deliver all %d notifications", n)

	assert.Equal(t, int64(n), atomic.LoadInt64(&provider.sendCount))
}

// TestFullPipeline_Fallback_PrimaryRecoversMidway registers two providers.
// The primary fails for the first N calls (DLQ'd), then heals.
// Verify total delivery across both providers eventually covers all messages.
func TestFullPipeline_Fallback_PrimaryRecoversMidway(t *testing.T) {
	stamp := time.Now().UnixNano()
	const total = 10

	// Primary fails 5 calls, then heals.
	primary := &stubProvider{name: "recover-p", channel: domain.ChannelEmail, failUntil: 5}
	secondary := &stubProvider{name: "recover-s", channel: domain.ChannelEmail}

	h := newHashigoInstanceWithProviders(t,
		fmt.Sprintf("fbr:q:%d", stamp),
		fmt.Sprintf("fbr:dlq:%d", stamp),
		domain.ChannelEmail,
		primary, secondary,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for i := 0; i < total; i++ {
		n := &domain.Notification{
			ID:        fmt.Sprintf("fbr-%d-%d", stamp, i),
			Channel:   domain.ChannelEmail,
			Priority:  domain.PriorityHigh,
			Recipient: domain.Recipient{Email: fmt.Sprintf("r%d@example.com", i)},
			Subject:   "Recovery test",
			Body:      fmt.Sprintf("message %d", i),
		}
		_, err := h.Send(ctx, n)
		require.NoError(t, err)
		time.Sleep(10 * time.Millisecond)
	}

	// Combined delivery count across both providers must reach total.
	require.Eventually(t, func() bool {
		combined := atomic.LoadInt64(&primary.sendCount) + atomic.LoadInt64(&secondary.sendCount)
		return combined >= int64(total)
	}, 25*time.Second, 200*time.Millisecond, "all %d notifications should be delivered across both providers", total)

	combined := atomic.LoadInt64(&primary.sendCount) + atomic.LoadInt64(&secondary.sendCount)
	assert.GreaterOrEqual(t, combined, int64(total))
	t.Logf("primary=%d  secondary=%d  total=%d",
		atomic.LoadInt64(&primary.sendCount), atomic.LoadInt64(&secondary.sendCount), combined)
}

// newHashigoInstanceWithProviders creates a Hashigo instance with multiple
// providers registered for a single channel (fallback list).
func newHashigoInstanceWithProviders(
	t *testing.T,
	queuePrefix, dlqPrefix string,
	channel domain.Channel,
	providers ...outbound.Provider,
) *hashigo.Hashigo {
	t.Helper()

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProviders(map[domain.Channel][]outbound.Provider{
			channel: providers,
		}),
		hashigo.WithDLQ(dlqInst),
		hashigo.WithDLQRetryConfig(&hashigo.DLQRetryConfig{
			Enabled:      true,
			PollInterval: "300ms",
			MaxRetries:   3,
			RetryDelay:   "50ms",
		}),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx)
	})
	return h
}
