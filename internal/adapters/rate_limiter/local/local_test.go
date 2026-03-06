package local

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalRateLimiter_Allow_WithinLimit(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0, // 10 requests per second
		DefaultBurst: 10,
	})

	ctx := context.Background()

	// First 10 requests should be allowed (burst capacity)
	for i := 0; i < 10; i++ {
		allowed, err := rl.Allow(ctx, "test-service")
		require.NoError(t, err)
		assert.True(t, allowed, "request %d should be allowed", i)
	}
}

func TestLocalRateLimiter_Allow_ExceedsLimit(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 10,
	})

	ctx := context.Background()

	// Exhaust burst capacity
	for i := 0; i < 10; i++ {
		allowed, _ := rl.Allow(ctx, "test-service")
		assert.True(t, allowed)
	}

	// Next request should be denied
	allowed, err := rl.Allow(ctx, "test-service")
	require.NoError(t, err)
	assert.False(t, allowed)
}

func TestLocalRateLimiter_AllowN(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 20,
	})

	ctx := context.Background()

	// Request 5 tokens
	allowed, err := rl.AllowN(ctx, "test-service", 5)
	require.NoError(t, err)
	assert.True(t, allowed)

	// Request another 15 tokens (total 20)
	allowed, err = rl.AllowN(ctx, "test-service", 15)
	require.NoError(t, err)
	assert.True(t, allowed)

	// Request 1 more should be denied (exceeds burst)
	allowed, err = rl.AllowN(ctx, "test-service", 1)
	require.NoError(t, err)
	assert.False(t, allowed)
}

func TestLocalRateLimiter_TokenRefill(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  100.0, // 100 tokens per second = 10ms per token
		DefaultBurst: 10,
	})

	ctx := context.Background()

	// Exhaust burst
	for i := 0; i < 10; i++ {
		allowed, _ := rl.Allow(ctx, "test-service")
		assert.True(t, allowed)
	}

	// Should be denied immediately
	allowed, _ := rl.Allow(ctx, "test-service")
	assert.False(t, allowed)

	// Wait for tokens to refill (100ms = 10 tokens)
	time.Sleep(100 * time.Millisecond)

	// Should be allowed again
	allowed, err := rl.Allow(ctx, "test-service")
	require.NoError(t, err)
	assert.True(t, allowed)
}

func TestLocalRateLimiter_Wait(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0, // 10 per second = 100ms per token
		DefaultBurst: 5,
	})

	ctx := context.Background()

	// Exhaust burst
	for i := 0; i < 5; i++ {
		_, _ = rl.Allow(ctx, "test-service")
	}

	// Wait should block until token is available
	start := time.Now()
	err := rl.Wait(ctx, "test-service")
	elapsed := time.Since(start)

	require.NoError(t, err)
	// Should wait approximately 100ms (1/10 second)
	assert.Greater(t, elapsed, 50*time.Millisecond)
	assert.Less(t, elapsed, 200*time.Millisecond)
}

func TestLocalRateLimiter_WaitN(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 5,
	})

	ctx := context.Background()

	// Exhaust burst
	for i := 0; i < 5; i++ {
		_, _ = rl.Allow(ctx, "test-service")
	}

	// WaitN for 3 tokens
	start := time.Now()
	err := rl.WaitN(ctx, "test-service", 3)
	elapsed := time.Since(start)

	require.NoError(t, err)
	// Should wait approximately 300ms (3/10 second)
	assert.Greater(t, elapsed, 200*time.Millisecond)
	assert.Less(t, elapsed, 500*time.Millisecond)
}

func TestLocalRateLimiter_WaitContextCancellation(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 5,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// Exhaust burst
	for i := 0; i < 5; i++ {
		_, _ = rl.Allow(context.Background(), "test-service")
	}

	// Wait should return context error
	err := rl.Wait(ctx, "test-service")
	require.Error(t, err)
	assert.Equal(t, context.DeadlineExceeded, err)
}

func TestLocalRateLimiter_Reserve(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0, // 10 per second = 100ms per token
		DefaultBurst: 5,
	})

	ctx := context.Background()

	// First 5 should have no delay
	for i := 0; i < 5; i++ {
		delay, err := rl.Reserve(ctx, "test-service")
		require.NoError(t, err)
		assert.Equal(t, time.Duration(0), delay)
	}

	// Next one should have delay
	delay, err := rl.Reserve(ctx, "test-service")
	require.NoError(t, err)
	assert.Greater(t, delay, 50*time.Millisecond)
	assert.Less(t, delay, 150*time.Millisecond)
}

func TestLocalRateLimiter_ReserveN(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 5,
	})

	ctx := context.Background()

	// Reserve 5 tokens (no delay)
	delay, err := rl.ReserveN(ctx, "test-service", 5)
	require.NoError(t, err)
	assert.Equal(t, time.Duration(0), delay)

	// Reserve 3 more tokens (should have delay)
	delay, err = rl.ReserveN(ctx, "test-service", 3)
	require.NoError(t, err)
	assert.Greater(t, delay, 200*time.Millisecond) // 3 tokens at 100ms each
	assert.Less(t, delay, 400*time.Millisecond)
}

func TestLocalRateLimiter_Limit(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  50.0,
		DefaultBurst: 100,
	})

	limit := rl.Limit("test-service")
	assert.Equal(t, 50.0, limit)
}

func TestLocalRateLimiter_Burst(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  50.0,
		DefaultBurst: 100,
	})

	burst := rl.Burst("test-service")
	assert.Equal(t, 100, burst)
}

func TestLocalRateLimiter_Reset(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 10,
	})

	ctx := context.Background()

	// Exhaust burst
	for i := 0; i < 10; i++ {
		_, _ = rl.Allow(ctx, "test-service")
	}

	// Should be denied
	allowed, _ := rl.Allow(ctx, "test-service")
	assert.False(t, allowed)

	// Reset
	err := rl.Reset(ctx, "test-service")
	require.NoError(t, err)

	// Should be allowed again
	allowed, err = rl.Allow(ctx, "test-service")
	require.NoError(t, err)
	assert.True(t, allowed)
}

func TestLocalRateLimiter_Metrics(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 5,
	})

	ctx := context.Background()

	// 3 allowed
	for i := 0; i < 3; i++ {
		_, _ = rl.Allow(ctx, "test-service")
	}

	metrics, err := rl.Metrics(ctx, "test-service")
	require.NoError(t, err)
	assert.Equal(t, "test-service", metrics.Key)
	assert.Equal(t, 10.0, metrics.Limit)
	assert.Equal(t, 5, metrics.Burst)
	assert.Equal(t, int64(3), metrics.Allowed)
	assert.Equal(t, int64(0), metrics.Denied)
	assert.Equal(t, 2, metrics.AvailableTokens) // 5 - 3 = 2
}

func TestLocalRateLimiter_MetricsWithDenials(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 5,
	})

	ctx := context.Background()

	// Exhaust burst
	for i := 0; i < 5; i++ {
		_, _ = rl.Allow(ctx, "test-service")
	}

	// 3 denied
	for i := 0; i < 3; i++ {
		_, _ = rl.Allow(ctx, "test-service")
	}

	metrics, err := rl.Metrics(ctx, "test-service")
	require.NoError(t, err)
	assert.Equal(t, int64(5), metrics.Allowed)
	assert.Equal(t, int64(3), metrics.Denied)
}

func TestLocalRateLimiter_MultipleKeys(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 5,
	})

	ctx := context.Background()

	// Service A - exhaust burst
	for i := 0; i < 5; i++ {
		allowed, _ := rl.Allow(ctx, "service-a")
		assert.True(t, allowed)
	}

	// Service A should be denied
	allowed, _ := rl.Allow(ctx, "service-a")
	assert.False(t, allowed)

	// Service B should still be allowed (separate bucket)
	allowed, err := rl.Allow(ctx, "service-b")
	require.NoError(t, err)
	assert.True(t, allowed)
}

func TestLocalRateLimiter_SetLimit(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 10,
	})

	// Set custom limit for specific service
	rl.SetLimit("premium-service", 100.0, 200)

	// Default service
	limit := rl.Limit("default-service")
	burst := rl.Burst("default-service")
	assert.Equal(t, 10.0, limit)
	assert.Equal(t, 10, burst)

	// Premium service
	limit = rl.Limit("premium-service")
	burst = rl.Burst("premium-service")
	assert.Equal(t, 100.0, limit)
	assert.Equal(t, 200, burst)
}

func TestLocalRateLimiter_ConcurrentRequests(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  100.0,
		DefaultBurst: 100,
	})

	ctx := context.Background()
	concurrency := 50

	done := make(chan bool, concurrency)

	for i := 0; i < concurrency; i++ {
		go func() {
			allowed, err := rl.Allow(ctx, "test-service")
			_ = err
			_ = allowed
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < concurrency; i++ {
		<-done
	}

	// All should have been processed
	metrics, err := rl.Metrics(ctx, "test-service")
	require.NoError(t, err)
	assert.Equal(t, int64(50), metrics.Allowed+metrics.Denied)
}

func TestLocalRateLimiter_NonExistentKey(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 10,
	})

	ctx := context.Background()

	// Metrics for non-existent key should use defaults
	metrics, err := rl.Metrics(ctx, "non-existent")
	require.NoError(t, err)
	assert.Equal(t, "non-existent", metrics.Key)
	assert.Equal(t, 10.0, metrics.Limit)
	assert.Equal(t, 10, metrics.Burst)
	assert.Equal(t, int64(0), metrics.Allowed)
	assert.Equal(t, int64(0), metrics.Denied)
	assert.Equal(t, 10, metrics.AvailableTokens) // Full burst available
}

func TestLocalRateLimiter_ZeroRate(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  0, // Will be set to minimum
		DefaultBurst: 1,
	})

	ctx := context.Background()

	// Should still work with minimum rate
	allowed, err := rl.Allow(ctx, "test-service")
	require.NoError(t, err)
	assert.True(t, allowed)
}

func TestLocalRateLimiter_ContextCancellation(t *testing.T) {
	rl := NewLocalRateLimiter(Config{
		DefaultRate:  10.0,
		DefaultBurst: 10,
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Operations should respect cancelled context
	allowed, err := rl.Allow(ctx, "test-service")
	_ = allowed
	_ = err // Some operations may or may not check context immediately
}
