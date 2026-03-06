//go:build integration

package integration

// pipeline_stages_test.go exercises the admission-pipeline stages
// (idempotency, expiry, circuit-breaker, rate-limiter) end-to-end through a
// real Hashigo instance backed by Redis + real Docker containers.
//
// Design notes:
//   - Every test creates its own isolated queue/DLQ key prefix.
//   - Stub providers from full_pipeline_test.go are reused (same package).
//   - Pipeline stages are wired via hashigo.WithPipeline so the full
//     admission→queue→worker→provider path is exercised.

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	localcb "github.com/abhipray-cpu/hashigo/internal/adapters/circuit_breaker/local"
	redisdlq "github.com/abhipray-cpu/hashigo/internal/adapters/dlq/redis"
	redisqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/redis"
	localrl "github.com/abhipray-cpu/hashigo/internal/adapters/rate_limiter/local"
	"github.com/abhipray-cpu/hashigo/internal/core/admission"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
	outbound "github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── local test helpers ────────────────────────────────────────────────────────

// blockingStubProvider wraps stubProvider and introduces an artificial delay
// on the *first* call only.  This lets us enqueue a second notification that
// expires while the first one is being "processed".
type blockingStubProvider struct {
	stubProvider
	delay   time.Duration
	blocked int32 // atomic flag: 1 once first call has started
}

func (p *blockingStubProvider) Send(ctx context.Context, n *domain.Notification) error {
	if atomic.CompareAndSwapInt32(&p.blocked, 0, 1) {
		time.Sleep(p.delay)
	}
	return p.stubProvider.Send(ctx, n)
}

// newHashigoWithOpts is a convenience constructor that accepts additional
// hashigo.Options (pipeline, circuit-breaker, rate-limiter …).
// It returns the Hashigo instance and the underlying *RedisDLQ.
func newHashigoWithOpts(
	t *testing.T,
	queuePrefix, dlqPrefix string,
	provider outbound.Provider,
	channel domain.Channel,
	extraOpts ...hashigo.Option,
) (*hashigo.Hashigo, *redisdlq.RedisDLQ) {
	t.Helper()

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)
	redisDLQ := dlqInst.(*redisdlq.RedisDLQ)

	base := []hashigo.Option{
		hashigo.WithQueue(q),
		hashigo.WithProvider(channel, provider),
		hashigo.WithDLQ(dlqInst),
	}
	h, err := hashigo.New(append(base, extraOpts...)...)
	require.NoError(t, err)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx)
	})
	return h, redisDLQ
}

// emailNotif is a convenience factory.
func emailNotif(id, body string, mods ...func(*domain.Notification)) *domain.Notification {
	n := &domain.Notification{
		ID:        id,
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Test",
		Body:      body,
	}
	for _, m := range mods {
		m(n)
	}
	return n
}

// ─── thin PipelineStage adapters ─────────────────────────────────────────────
// admission.SanitizerStage / EnricherStage / ValidatorStage have unexported
// fields; we wrap the public constructors instead.

type sanitizerAdapter struct{ s *admission.Sanitizer }

func (a *sanitizerAdapter) Execute(n *domain.Notification) error { return a.s.Sanitize(n) }

type enricherAdapter struct{ e *admission.Enricher }

func (a *enricherAdapter) Execute(n *domain.Notification) error { return a.e.Enrich(n) }

type validatorAdapter struct{ v *admission.Validator }

func (a *validatorAdapter) Execute(n *domain.Notification) error { return a.v.Validate(n) }

// customPipeline builds a pipeline with a caller-supplied idempotency store.
func customPipeline(store admission.IdempotencyStore) *admission.Pipeline {
	return admission.NewPipelineWithStages(
		admission.NewIdempotencyStage(store),
		&sanitizerAdapter{s: admission.NewSanitizer()},
		&enricherAdapter{e: admission.NewEnricher()},
		&validatorAdapter{v: admission.NewValidator()},
	)
}

// ═══════════════════════════════════════════════════════════════════════════════
// 1. IDEMPOTENCY
// ═══════════════════════════════════════════════════════════════════════════════

// TestPipeline_Idempotency_DuplicateKeyDropped sends two notifications with
// the same IdempotencyKey; the second must be rejected at admission and the
// provider must be called exactly once.
func TestPipeline_Idempotency_DuplicateKeyDropped(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()

	provider := &stubProvider{name: "idem-dup", channel: domain.ChannelEmail}
	store := admission.NewInMemoryIdempotencyStore(1 * time.Minute)

	h, _ := newHashigoWithOpts(t,
		fmt.Sprintf("idem-dup:q:%d", stamp),
		fmt.Sprintf("idem-dup:dlq:%d", stamp),
		provider, domain.ChannelEmail,
		hashigo.WithPipeline(customPipeline(store)),
	)

	ctx := context.Background()

	// First send — must succeed.
	_, err := h.Send(ctx, emailNotif(
		fmt.Sprintf("idem-1-%d", stamp), "first",
		func(n *domain.Notification) { n.IdempotencyKey = "order-99" },
	))
	require.NoError(t, err, "first send should succeed")

	// Second send with the same key — must be rejected.
	_, err = h.Send(ctx, emailNotif(
		fmt.Sprintf("idem-2-%d", stamp), "second",
		func(n *domain.Notification) { n.IdempotencyKey = "order-99" },
	))
	require.Error(t, err, "duplicate send must return an error")
	assert.Contains(t, err.Error(), "already processed",
		"error message should indicate idempotency rejection")

	// First notification must reach the provider.
	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= 1
	}, 10*time.Second, 100*time.Millisecond, "first notification should be delivered")

	// Provider must be called exactly once.
	assert.Equal(t, int64(1), atomic.LoadInt64(&provider.sendCount),
		"provider should be called exactly once despite two sends")
}

// TestPipeline_Idempotency_TTLExpiryAllowsResend verifies that after the
// idempotency TTL elapses the same key is accepted again.
func TestPipeline_Idempotency_TTLExpiryAllowsResend(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()

	provider := &stubProvider{name: "idem-ttl", channel: domain.ChannelEmail}
	store := admission.NewInMemoryIdempotencyStore(150 * time.Millisecond)

	h, _ := newHashigoWithOpts(t,
		fmt.Sprintf("idem-ttl:q:%d", stamp),
		fmt.Sprintf("idem-ttl:dlq:%d", stamp),
		provider, domain.ChannelEmail,
		hashigo.WithPipeline(customPipeline(store)),
	)

	ctx := context.Background()

	// First send — accepted.
	_, err := h.Send(ctx, emailNotif(
		fmt.Sprintf("ttl-1-%d", stamp), "first",
		func(n *domain.Notification) { n.IdempotencyKey = "ttl-key" },
	))
	require.NoError(t, err, "first send should succeed")

	// Immediate duplicate — rejected.
	_, err = h.Send(ctx, emailNotif(
		fmt.Sprintf("ttl-2-%d", stamp), "dup",
		func(n *domain.Notification) { n.IdempotencyKey = "ttl-key" },
	))
	require.Error(t, err, "immediate duplicate should be rejected")

	// Let TTL expire.
	time.Sleep(250 * time.Millisecond)

	// After expiry — accepted again.
	_, err = h.Send(ctx, emailNotif(
		fmt.Sprintf("ttl-3-%d", stamp), "after-ttl",
		func(n *domain.Notification) { n.IdempotencyKey = "ttl-key" },
	))
	require.NoError(t, err, "send after TTL expiry should succeed")

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= 2
	}, 10*time.Second, 100*time.Millisecond,
		"both non-duplicate notifications should be delivered")
}

// TestPipeline_Idempotency_NoKeyAlwaysPasses verifies that notifications
// without an IdempotencyKey bypass deduplication entirely.
func TestPipeline_Idempotency_NoKeyAlwaysPasses(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()

	provider := &stubProvider{name: "idem-nokey", channel: domain.ChannelEmail}

	h, _ := newHashigoWithOpts(t,
		fmt.Sprintf("idem-nokey:q:%d", stamp),
		fmt.Sprintf("idem-nokey:dlq:%d", stamp),
		provider, domain.ChannelEmail,
		hashigo.WithPipeline(admission.NewPipeline()),
	)

	ctx := context.Background()
	const N = 5

	for i := 0; i < N; i++ {
		_, err := h.Send(ctx, emailNotif(
			fmt.Sprintf("nokey-%d-%d", stamp, i), "body",
		))
		require.NoError(t, err)
	}

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= N
	}, 10*time.Second, 100*time.Millisecond,
		"all %d notifications without idempotency key should be delivered", N)
}

// ═══════════════════════════════════════════════════════════════════════════════
// 2. NOTIFICATION EXPIRY
// ═══════════════════════════════════════════════════════════════════════════════

// TestPipeline_Expiry_AlreadyExpiredRejectedAtSend verifies that Send()
// synchronously rejects a notification whose ExpiresAt is already in the past.
func TestPipeline_Expiry_AlreadyExpiredRejectedAtSend(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()

	provider := &stubProvider{name: "expiry-pre", channel: domain.ChannelEmail}
	h, _ := newHashigoWithOpts(t,
		fmt.Sprintf("expiry-pre:q:%d", stamp),
		fmt.Sprintf("expiry-pre:dlq:%d", stamp),
		provider, domain.ChannelEmail,
	)

	ctx := context.Background()
	past := time.Now().Add(-1 * time.Hour)
	_, err := h.Send(ctx, emailNotif(
		fmt.Sprintf("expired-%d", stamp), "already expired",
		func(n *domain.Notification) { n.ExpiresAt = &past },
	))
	require.Error(t, err, "sending an already-expired notification must error")
	assert.Contains(t, err.Error(), "expired")

	time.Sleep(300 * time.Millisecond)
	assert.Equal(t, int64(0), atomic.LoadInt64(&provider.sendCount),
		"provider must not be called for an already-expired notification")
}

// TestPipeline_Expiry_ExpiresWhileQueued verifies that a notification that
// expires after being enqueued is dropped at the worker and goes to the DLQ.
func TestPipeline_Expiry_ExpiresWhileQueued(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()

	// blockingStubProvider holds the worker for 500ms on the first call so
	// the second notification (100ms TTL) expires before it is processed.
	blocker := &blockingStubProvider{
		stubProvider: stubProvider{name: "expiry-queued", channel: domain.ChannelEmail},
		delay:        500 * time.Millisecond,
	}

	redisURL := testutil.RequireRedis(t)
	ropts, rerr := redis.ParseURL(redisURL)
	require.NoError(t, rerr)
	client := redis.NewClient(ropts)
	t.Cleanup(func() { _ = client.Close() })

	q := redisqueue.NewRedisQueue(client, fmt.Sprintf("expiry-wq:q:%d", stamp))
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, fmt.Sprintf("expiry-wq:dlq:%d", stamp), q)
	redisDLQ := dlqInst.(*redisdlq.RedisDLQ)

	h, herr := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, blocker),
		hashigo.WithDLQ(dlqInst),
		// Force a single worker so n1 occupies it while n2 expires in the queue.
		hashigo.WithWorkerCounts(1, 1, 1),
	)
	require.NoError(t, herr)
	t.Cleanup(func() {
		ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx2)
	})

	ctx := context.Background()

	// n1: long-lived — occupies the worker for 200ms.
	_, err := h.Send(ctx, emailNotif(fmt.Sprintf("expiry-long-%d", stamp), "hold the worker"))
	require.NoError(t, err)

	// n2: expires in 100ms — will expire before worker finishes n1.
	shortTTL := time.Now().Add(100 * time.Millisecond)
	_, err = h.Send(ctx, emailNotif(
		fmt.Sprintf("expiry-short-%d", stamp), "should expire",
		func(n *domain.Notification) { n.ExpiresAt = &shortTTL },
	))
	require.NoError(t, err)

	// n2 must land in the DLQ as "expired".
	require.Eventually(t, func() bool {
		count, _ := redisDLQ.Count(ctx)
		return count >= 1
	}, 10*time.Second, 100*time.Millisecond,
		"expired notification should be moved to DLQ by the worker")

	// Only n1 should have been passed to the provider.
	assert.Equal(t, int64(1), atomic.LoadInt64(&blocker.sendCount),
		"provider should only process the non-expired notification")
}

// ═══════════════════════════════════════════════════════════════════════════════
// 3. CIRCUIT BREAKER
// ═══════════════════════════════════════════════════════════════════════════════

// TestPipeline_CircuitBreaker_OpenSendsToDLQ verifies:
//  1. Provider fails FailureThreshold times → circuit opens.
//  2. Worker detects open circuit → subsequent notifications go directly to DLQ.
func TestPipeline_CircuitBreaker_OpenSendsToDLQ(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()
	const failureThreshold = 3

	provider := &stubProvider{
		name:      "cb-open",
		channel:   domain.ChannelEmail,
		failUntil: 100,
	}
	cb := localcb.NewLocalCircuitBreaker(localcb.Config{
		FailureThreshold: failureThreshold,
		Timeout:          30 * time.Second,
	})

	h, redisDLQ := newHashigoWithOpts(t,
		fmt.Sprintf("cb-open:q:%d", stamp),
		fmt.Sprintf("cb-open:dlq:%d", stamp),
		provider, domain.ChannelEmail,
		hashigo.WithCircuitBreaker(cb),
	)

	ctx := context.Background()
	const total = failureThreshold + 3

	for i := 0; i < total; i++ {
		_, err := h.Send(ctx, emailNotif(fmt.Sprintf("cb-open-%d-%d", stamp, i), "circuit-test"))
		require.NoError(t, err)
	}

	require.Eventually(t, func() bool {
		sent := atomic.LoadInt64(&provider.sendCount)
		dlqCount, _ := redisDLQ.Count(ctx)
		return sent+int64(dlqCount) >= int64(total)
	}, 20*time.Second, 200*time.Millisecond,
		"all %d notifications should be attempted or in DLQ", total)

	assert.Equal(t, outbound.CircuitOpen, cb.State(provider.name),
		"circuit breaker should be open after %d consecutive failures", failureThreshold)

	dlqCount, err := redisDLQ.Count(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, dlqCount, 1,
		"notifications sent while circuit was open should be in DLQ")
}

// TestPipeline_CircuitBreaker_HalfOpenSuccessCloses verifies that after the
// CB timeout the circuit transitions to HalfOpen and a success closes it.
func TestPipeline_CircuitBreaker_HalfOpenSuccessCloses(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()
	const failureThreshold = 2

	provider := &stubProvider{
		name:      "cb-ho",
		channel:   domain.ChannelEmail,
		failUntil: int64(failureThreshold),
	}
	cb := localcb.NewLocalCircuitBreaker(localcb.Config{
		FailureThreshold: failureThreshold,
		Timeout:          300 * time.Millisecond,
	})

	h, _ := newHashigoWithOpts(t,
		fmt.Sprintf("cb-ho:q:%d", stamp),
		fmt.Sprintf("cb-ho:dlq:%d", stamp),
		provider, domain.ChannelEmail,
		hashigo.WithCircuitBreaker(cb),
	)

	ctx := context.Background()

	for i := 0; i < failureThreshold; i++ {
		_, _ = h.Send(ctx, emailNotif(fmt.Sprintf("cb-ho-fail-%d-%d", stamp, i), "fail"))
	}

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= int64(failureThreshold)
	}, 10*time.Second, 50*time.Millisecond,
		"provider should be called %d times to trip the circuit", failureThreshold)

	// Let timeout lapse so circuit goes HalfOpen.
	time.Sleep(450 * time.Millisecond)

	_, err := h.Send(ctx, emailNotif(fmt.Sprintf("cb-ho-success-%d", stamp), "success"))
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) > int64(failureThreshold)
	}, 10*time.Second, 100*time.Millisecond,
		"successful half-open call should be delivered to provider")

	require.Eventually(t, func() bool {
		return cb.State(provider.name) == outbound.CircuitClosed
	}, 5*time.Second, 100*time.Millisecond,
		"circuit should be closed after successful half-open call")
}

// ═══════════════════════════════════════════════════════════════════════════════
// 4. RATE LIMITER
// ═══════════════════════════════════════════════════════════════════════════════

// TestPipeline_RateLimiter_ThrottlesDelivery sets rate=2/s, burst=2 and sends
// 4 notifications.  The first 2 consume the burst immediately; the last 2 are
// throttled, so total delivery time must be >= ~500ms.
func TestPipeline_RateLimiter_ThrottlesDelivery(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()

	provider := &stubProvider{name: "rl-slow", channel: domain.ChannelEmail}
	rl := localrl.NewLocalRateLimiter(localrl.Config{DefaultRate: 2.0, DefaultBurst: 2})

	h, _ := newHashigoWithOpts(t,
		fmt.Sprintf("rl-slow:q:%d", stamp),
		fmt.Sprintf("rl-slow:dlq:%d", stamp),
		provider, domain.ChannelEmail,
		hashigo.WithRateLimiter(rl),
	)

	ctx := context.Background()
	const total = 4
	start := time.Now()

	for i := 0; i < total; i++ {
		_, err := h.Send(ctx, emailNotif(fmt.Sprintf("rl-%d-%d", stamp, i), "throttle"))
		require.NoError(t, err)
	}

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= total
	}, 30*time.Second, 200*time.Millisecond, "all %d notifications should be delivered", total)

	elapsed := time.Since(start)
	t.Logf("RateLimit: %d notifs at 2/s (burst=2) delivered in %v", total, elapsed.Round(time.Millisecond))

	assert.GreaterOrEqual(t, elapsed, 400*time.Millisecond,
		"rate-limited delivery should take >= 400ms for 4 notifs at 2/s (burst 2)")
}

// TestPipeline_RateLimiter_HighBurstAllPassQuickly verifies that a large
// rate/burst does not add measurable overhead.
func TestPipeline_RateLimiter_HighBurstAllPassQuickly(t *testing.T) {
	t.Parallel()
	stamp := time.Now().UnixNano()

	provider := &stubProvider{name: "rl-fast", channel: domain.ChannelEmail}
	rl := localrl.NewLocalRateLimiter(localrl.Config{DefaultRate: 10_000, DefaultBurst: 10_000})

	h, _ := newHashigoWithOpts(t,
		fmt.Sprintf("rl-fast:q:%d", stamp),
		fmt.Sprintf("rl-fast:dlq:%d", stamp),
		provider, domain.ChannelEmail,
		hashigo.WithRateLimiter(rl),
	)

	ctx := context.Background()
	const total = 50

	for i := 0; i < total; i++ {
		_, err := h.Send(ctx, emailNotif(fmt.Sprintf("rl-fast-%d-%d", stamp, i), "fast"))
		require.NoError(t, err)
	}

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= total
	}, 10*time.Second, 100*time.Millisecond,
		"all %d notifications should be delivered quickly under a high rate limit", total)
}
