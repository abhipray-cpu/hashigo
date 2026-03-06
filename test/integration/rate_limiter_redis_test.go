//go:build integration

package integration

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	localrl "github.com/abhipray-cpu/hashigo/internal/adapters/rate_limiter/local"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newRateLimiter builds a LocalRateLimiter for integration tests.
// NOTE: A Redis-backed rate limiter implementation does not exist yet; these tests
// validate the rate limiter interface behaviour against the local implementation
// in an integration-test environment where Redis is available.
func newRateLimiter(rate float64, burst int) *localrl.LocalRateLimiter {
	return localrl.NewLocalRateLimiter(localrl.Config{
		DefaultRate:  rate,
		DefaultBurst: burst,
	})
}

// TestRateLimiter_AllowUnderLimit verifies requests within the burst are allowed.
func TestRateLimiter_AllowUnderLimit(t *testing.T) {
	requireRedisUp(t)
	rl := newRateLimiter(100, 10)
	ctx := context.Background()
	key := fmt.Sprintf("key-%d", time.Now().UnixNano())

	for i := 0; i < 10; i++ {
		ok, err := rl.Allow(ctx, key)
		require.NoError(t, err)
		assert.True(t, ok, "request %d should be allowed", i)
	}
}

// TestRateLimiter_BlockOverBurst verifies requests beyond the burst are denied.
func TestRateLimiter_BlockOverBurst(t *testing.T) {
	requireRedisUp(t)
	rl := newRateLimiter(1, 3) // very low rate, burst=3
	ctx := context.Background()
	key := fmt.Sprintf("key-%d", time.Now().UnixNano())

	// Exhaust the burst
	for i := 0; i < 3; i++ {
		ok, err := rl.Allow(ctx, key)
		require.NoError(t, err)
		assert.True(t, ok)
	}

	// Next call should be denied (tokens exhausted)
	ok, err := rl.Allow(ctx, key)
	require.NoError(t, err)
	assert.False(t, ok)
}

// TestRateLimiter_AllowN verifies AllowN checks for N tokens at once.
func TestRateLimiter_AllowN(t *testing.T) {
	requireRedisUp(t)
	rl := newRateLimiter(100, 5)
	ctx := context.Background()
	key := fmt.Sprintf("key-%d", time.Now().UnixNano())

	// Allow 5 tokens at once — should succeed (burst=5)
	ok, err := rl.AllowN(ctx, key, 5)
	require.NoError(t, err)
	assert.True(t, ok)

	// Next single token should be denied
	ok, err = rl.Allow(ctx, key)
	require.NoError(t, err)
	assert.False(t, ok)
}

// TestRateLimiter_RateRecovery verifies tokens refill over time.
func TestRateLimiter_RateRecovery(t *testing.T) {
	requireRedisUp(t)
	rl := newRateLimiter(100, 2) // 100 rps, burst=2
	ctx := context.Background()
	key := fmt.Sprintf("key-%d", time.Now().UnixNano())

	// Exhaust burst
	ok1, _ := rl.Allow(ctx, key)
	ok2, _ := rl.Allow(ctx, key)
	assert.True(t, ok1)
	assert.True(t, ok2)

	// Denied immediately
	ok3, _ := rl.Allow(ctx, key)
	assert.False(t, ok3)

	// Wait for tokens to refill (100 rps → ~20ms per token)
	time.Sleep(30 * time.Millisecond)

	ok4, err := rl.Allow(ctx, key)
	require.NoError(t, err)
	assert.True(t, ok4, "token should have refilled after waiting")
}

// TestRateLimiter_Wait verifies Wait blocks until a token is available.
func TestRateLimiter_Wait(t *testing.T) {
	requireRedisUp(t)
	rl := newRateLimiter(100, 1)
	ctx := context.Background()
	key := fmt.Sprintf("key-%d", time.Now().UnixNano())

	// Exhaust the single token
	ok, _ := rl.Allow(ctx, key)
	require.True(t, ok)

	// Wait should block briefly then return
	start := time.Now()
	err := rl.Wait(ctx, key)
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.Less(t, elapsed, 2*time.Second, "Wait should return within 2s")
}

// TestRateLimiter_WaitContextCancellation verifies Wait respects context cancellation.
func TestRateLimiter_WaitContextCancellation(t *testing.T) {
	requireRedisUp(t)
	rl := newRateLimiter(0.001, 1) // essentially 0 rate
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	key := fmt.Sprintf("key-%d", time.Now().UnixNano())

	// Exhaust token
	_, _ = rl.Allow(ctx, key)

	// Wait should be cancelled by context
	err := rl.Wait(ctx, key)
	assert.Error(t, err, "Wait should fail when context is cancelled")
}

// TestRateLimiter_ConcurrentAccess verifies that concurrent Allow calls are safe.
func TestRateLimiter_ConcurrentAccess(t *testing.T) {
	requireRedisUp(t)
	rl := newRateLimiter(1000, 50)
	ctx := context.Background()
	key := fmt.Sprintf("key-%d", time.Now().UnixNano())

	const workers = 20
	var allowed int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			ok, _ := rl.Allow(ctx, key)
			if ok {
				atomic.AddInt64(&allowed, 1)
			}
		}()
	}
	wg.Wait()

	// With burst=50 and 20 goroutines, all 20 should be allowed
	assert.Equal(t, int64(workers), allowed)
}
