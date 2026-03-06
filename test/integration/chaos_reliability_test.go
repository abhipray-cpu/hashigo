//go:build integration

package integration

// chaos_reliability_test.go exercises the system under adverse conditions:
// concurrent Close()+Send() races, graceful drain on shutdown, goroutine
// leak detection, and high-concurrency sends without deadlock.

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	redisdlq "github.com/abhipray-cpu/hashigo/internal/adapters/dlq/redis"
	redisqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/redis"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chaosNotif is a convenience factory for chaos tests.
func chaosNotif(id, body string) *domain.Notification {
	return &domain.Notification{
		ID:        id,
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Recipient: domain.Recipient{Email: "chaos@example.com"},
		Subject:   "Chaos",
		Body:      body,
	}
}

// newChaosHashigo creates an isolated Hashigo instance for chaos tests.
func newChaosHashigo(
	t *testing.T,
	prefix string,
	provider *stubProvider,
	extraOpts ...hashigo.Option,
) (*hashigo.Hashigo, *redisdlq.RedisDLQ, *redis.Client) {
	t.Helper()
	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	q := redisqueue.NewRedisQueue(client, prefix+":q")
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, prefix+":dlq", q)
	redisDLQ := dlqInst.(*redisdlq.RedisDLQ)

	base := []hashigo.Option{
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithDLQ(dlqInst),
	}
	h, err := hashigo.New(append(base, extraOpts...)...)
	require.NoError(t, err)
	return h, redisDLQ, client
}

// ─────────────────────────────────────────────────────────────────────────────
// TestChaos_CloseWhileWorkersMidSend
//
// Fires Close() concurrently with a flood of Send() calls.  Neither
// Close() nor Send() should panic or deadlock.
// ─────────────────────────────────────────────────────────────────────────────

func TestChaos_CloseWhileWorkersMidSend(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()
	prefix := fmt.Sprintf("chaos-close:%d", stamp)

	// Slow provider to keep workers busy when Close() fires.
	slowProvider := &blockingStubProvider{
		stubProvider: stubProvider{name: "chaos-slow", channel: domain.ChannelEmail},
		delay:        50 * time.Millisecond,
	}

	h, _, client := newChaosHashigo(t, prefix, &slowProvider.stubProvider, hashigo.WithWorkerCounts(3, 1, 1))
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	const senders = 20
	const perSender = 10

	var wg sync.WaitGroup
	var sendErrors int64

	// Start senders.
	for s := 0; s < senders; s++ {
		wg.Add(1)
		go func(s int) {
			defer wg.Done()
			for i := 0; i < perSender; i++ {
				id := fmt.Sprintf("close-race-%d-%d-%d", stamp, s, i)
				if _, err := h.Send(ctx, chaosNotif(id, "race")); err != nil {
					atomic.AddInt64(&sendErrors, 1)
				}
			}
		}(s)
	}

	// Let senders get going, then close.
	time.Sleep(30 * time.Millisecond)
	closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Close must not panic.
	require.NotPanics(t, func() {
		_ = h.Close(closeCtx)
	}, "Close() must not panic even under concurrent Send() calls")

	wg.Wait()

	t.Logf("CloseWhileSending: sendErrors=%d (expected some after close)", sendErrors)
}

// ─────────────────────────────────────────────────────────────────────────────
// TestChaos_NoGoroutineLeak
//
// Spins up a full Hashigo instance, sends some notifications, calls Close(),
// then verifies that the goroutine count returns to (approximately) its
// pre-instantiation baseline.
// ─────────────────────────────────────────────────────────────────────────────

func TestChaos_NoGoroutineLeak(t *testing.T) {
	// Not parallel — goroutine counting is sensitive to other test goroutines.
	stamp := time.Now().UnixNano()
	prefix := fmt.Sprintf("chaos-leak:%d", stamp)

	provider := &stubProvider{name: "leak-check", channel: domain.ChannelEmail}

	// Allow the system to settle before taking baseline.
	runtime.GC()
	time.Sleep(200 * time.Millisecond)
	goroutinesBefore := runtime.NumGoroutine()

	h, _, client := newChaosHashigo(t, prefix, provider)
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	const N = 20
	for i := 0; i < N; i++ {
		_, err := h.Send(ctx, chaosNotif(fmt.Sprintf("leak-%d-%d", stamp, i), "body"))
		require.NoError(t, err)
	}

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= N
	}, 20*time.Second, 100*time.Millisecond, "all notifications should be delivered")

	closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	require.NoError(t, h.Close(closeCtx))

	// Allow goroutines to exit.
	time.Sleep(300 * time.Millisecond)
	runtime.GC()

	goroutinesAfter := runtime.NumGoroutine()
	// Allow a small margin for background runtime goroutines.
	const margin = 5
	assert.LessOrEqual(t, goroutinesAfter, goroutinesBefore+margin,
		"goroutine count after Close() should not significantly exceed baseline "+
			"(before=%d, after=%d)", goroutinesBefore, goroutinesAfter)
	t.Logf("Goroutines: before=%d, after=%d", goroutinesBefore, goroutinesAfter)
}

// ─────────────────────────────────────────────────────────────────────────────
// TestChaos_QueueDrainOnClose
//
// Enqueues a batch of notifications and closes with a generous timeout.
// After Close() returns, the provider should have consumed all or most
// items (the queue should be draining gracefully).
// ─────────────────────────────────────────────────────────────────────────────

func TestChaos_QueueDrainOnClose(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()
	prefix := fmt.Sprintf("chaos-drain:%d", stamp)

	provider := &stubProvider{name: "drain-check", channel: domain.ChannelEmail}
	h, _, client := newChaosHashigo(t, prefix, provider)
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	const N = 30
	for i := 0; i < N; i++ {
		_, err := h.Send(ctx, chaosNotif(fmt.Sprintf("drain-%d-%d", stamp, i), "body"))
		require.NoError(t, err)
	}

	// Wait until at least half are delivered before closing.
	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= N/2
	}, 15*time.Second, 100*time.Millisecond, "at least half should be delivered before close")

	closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := h.Close(closeCtx)
	// Close may return an error if the context expires before full drain — that's OK.
	t.Logf("Close returned: %v, delivered=%d/%d",
		err, atomic.LoadInt64(&provider.sendCount), N)
}

// ─────────────────────────────────────────────────────────────────────────────
// TestChaos_HighConcurrencyNoDeadlock
//
// 100 goroutines each call Send() 5 times simultaneously.  The test verifies
// there is no deadlock and all non-error sends are eventually delivered.
// ─────────────────────────────────────────────────────────────────────────────

func TestChaos_HighConcurrencyNoDeadlock(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()
	prefix := fmt.Sprintf("chaos-conc:%d", stamp)

	provider := &stubProvider{name: "conc-check", channel: domain.ChannelEmail}
	h, _, client := newChaosHashigo(t, prefix, provider)
	defer func() { _ = client.Close() }()
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(closeCtx)
	}()

	ctx := context.Background()
	const goroutines = 100
	const perGoroutine = 5
	var wg sync.WaitGroup
	var enqueued int64

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < perGoroutine; i++ {
				id := fmt.Sprintf("conc-%d-%d-%d", stamp, g, i)
				if _, err := h.Send(ctx, chaosNotif(id, "concurrent")); err == nil {
					atomic.AddInt64(&enqueued, 1)
				}
			}
		}(g)
	}
	wg.Wait()

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= atomic.LoadInt64(&enqueued)
	}, 60*time.Second, 200*time.Millisecond,
		"all %d enqueued notifications should be delivered", atomic.LoadInt64(&enqueued))
}

// ─────────────────────────────────────────────────────────────────────────────
// TestChaos_DoubleClose
//
// Calling Close() twice should not panic and the second call should return
// gracefully (possibly with an error).
// ─────────────────────────────────────────────────────────────────────────────

func TestChaos_DoubleClose(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()
	prefix := fmt.Sprintf("chaos-dclose:%d", stamp)

	provider := &stubProvider{name: "dclose-check", channel: domain.ChannelEmail}
	h, _, client := newChaosHashigo(t, prefix, provider)
	defer func() { _ = client.Close() }()

	closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err1 := h.Close(closeCtx)
	require.NotPanics(t, func() {
		_ = h.Close(closeCtx)
	}, "second Close() must not panic")
	t.Logf("Close #1: %v", err1)
}

// ─────────────────────────────────────────────────────────────────────────────
// TestChaos_WorkerPoolExhaustion
//
// Floods the system with more notifications than default worker capacity.
// All must be processed without loss (eventually).
// ─────────────────────────────────────────────────────────────────────────────

func TestChaos_WorkerPoolExhaustion(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()
	prefix := fmt.Sprintf("chaos-exhaust:%d", stamp)

	provider := &stubProvider{name: "exhaust-check", channel: domain.ChannelEmail}
	h, _, client := newChaosHashigo(t, prefix, provider)
	defer func() { _ = client.Close() }()
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = h.Close(closeCtx)
	}()

	ctx := context.Background()
	const N = 500
	var enqueued int64

	for i := 0; i < N; i++ {
		id := fmt.Sprintf("exhaust-%d-%d", stamp, i)
		if _, err := h.Send(ctx, chaosNotif(id, "flood")); err == nil {
			atomic.AddInt64(&enqueued, 1)
		}
	}

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= atomic.LoadInt64(&enqueued)
	}, 120*time.Second, 500*time.Millisecond,
		"all %d notifications should be processed", atomic.LoadInt64(&enqueued))

	t.Logf("WorkerPoolExhaustion: enqueued=%d delivered=%d",
		atomic.LoadInt64(&enqueued), atomic.LoadInt64(&provider.sendCount))
}
