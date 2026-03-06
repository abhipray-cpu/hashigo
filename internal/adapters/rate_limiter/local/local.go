package local

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

const (
	// MinRate is the minimum rate (requests per second)
	MinRate = 0.01 // 1 request per 100 seconds

	// MaxBurst is the maximum burst size
	MaxBurst = 1000000
)

// Config contains configuration for the rate limiter
type Config struct {
	// DefaultRate is the default rate limit (requests per second)
	DefaultRate float64

	// DefaultBurst is the default burst size
	DefaultBurst int
}

// DefaultConfig returns the default rate limiter configuration
func DefaultConfig() Config {
	return Config{
		DefaultRate:  10.0, // 10 requests per second
		DefaultBurst: 20,   // Allow burst up to 20
	}
}

// tokenBucket implements the token bucket algorithm
type tokenBucket struct {
	rate        float64   // token per second
	burst       int       // maximum tokens
	tokens      float64   // current available tokens
	lastRefill  time.Time // last time token were refilled
	allowed     int64     // total allowed requests
	denied      int64     // total denied requests
	lastRequest time.Time // time of last request
	mu          sync.Mutex
}

// LocalRateLimiter is a local (in-process) implementation of the RateLimiter
// It uses the token bucket algorithm to enforce rate limits
type LocalRateLimiter struct {
	buckets      map[string]*tokenBucket
	defaultRate  float64
	defaultBurst int
	mu           sync.RWMutex
}

// NewLocalRateLimiter creates a new local rate limiter with the given configuration
func NewLocalRateLimiter(config Config) *LocalRateLimiter {
	// Ensure minimum rate
	if config.DefaultRate < MinRate {
		config.DefaultRate = MinRate
	}

	// Ensure minimum burst
	if config.DefaultBurst < 1 {
		config.DefaultBurst = 1
	}

	return &LocalRateLimiter{
		buckets:      make(map[string]*tokenBucket),
		defaultRate:  config.DefaultRate,
		defaultBurst: config.DefaultBurst,
	}
}

// NewDefaultLocalRateLimiter creates a new local rate limiter with default configuration
func NewDefaultLocalRateLimiter() *LocalRateLimiter {
	return NewLocalRateLimiter(DefaultConfig())
}

// getOrCreateBucket gets an existing bucket or creates a new one
func (rl *LocalRateLimiter) getOrCreateBucket(key string) *tokenBucket {
	rl.mu.RLock()
	bucket, exists := rl.buckets[key]
	rl.mu.RUnlock()

	if exists {
		return bucket
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Double check after acquiring write lock
	if bucket, exists := rl.buckets[key]; exists {
		return bucket
	}

	bucket = &tokenBucket{
		rate:       rl.defaultRate,
		burst:      rl.defaultBurst,
		tokens:     float64(rl.defaultBurst), // Start with full burst
		lastRefill: time.Now(),
	}
	rl.buckets[key] = bucket
	return bucket
}

// Allow checks if a request is allowed under the rate limit.
func (rl *LocalRateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	return rl.AllowN(ctx, key, 1)
}

// AllowN checks if N requests are allowed under the rate limit.
func (rl *LocalRateLimiter) AllowN(ctx context.Context, key string, n int) (bool, error) {
	bucket := rl.getOrCreateBucket(key)

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	bucket.refill()
	bucket.lastRequest = time.Now()

	if bucket.tokens >= float64(n) {
		bucket.tokens -= float64(n)
		bucket.allowed += int64(n)
		return true, nil
	}

	bucket.denied += int64(n)
	return false, nil
}

// Wait blocks until the rate limiter allows a request.
func (rl *LocalRateLimiter) Wait(ctx context.Context, key string) error {
	return rl.WaitN(ctx, key, 1)
}

// WaitN blocks until the rate limiter allows N requests.
func (rl *LocalRateLimiter) WaitN(ctx context.Context, key string, n int) error {
	bucket := rl.getOrCreateBucket(key)

	for {
		// Check if context is done
		if err := ctx.Err(); err != nil {
			return err
		}

		bucket.mu.Lock()
		bucket.refill()

		if bucket.tokens >= float64(n) {
			bucket.tokens -= float64(n)
			bucket.allowed += int64(n)
			bucket.lastRequest = time.Now()
			bucket.mu.Unlock()
			return nil
		}

		// Calculate wait time
		tokensNeeded := float64(n) - bucket.tokens
		waitDuration := time.Duration(tokensNeeded/bucket.rate*1000) * time.Millisecond
		bucket.mu.Unlock()

		// Wait with context
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitDuration):
			// Try again after waiting
		}
	}
}

// Reserve reserves a request and returns the delay before it can be executed.
func (rl *LocalRateLimiter) Reserve(ctx context.Context, key string) (time.Duration, error) {
	return rl.ReserveN(ctx, key, 1)
}

// ReserveN reserves N requests and returns the delay before they can be executed.
func (rl *LocalRateLimiter) ReserveN(ctx context.Context, key string, n int) (time.Duration, error) {
	bucket := rl.getOrCreateBucket(key)

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	bucket.refill()
	bucket.lastRequest = time.Now()

	if bucket.tokens >= float64(n) {
		bucket.tokens -= float64(n)
		bucket.allowed += int64(n)
		return 0, nil
	}

	// Calculate delay
	tokensNeeded := float64(n) - bucket.tokens
	delay := time.Duration(tokensNeeded/bucket.rate*1000) * time.Millisecond

	// Reserve the tokens (go into debt)
	bucket.tokens -= float64(n)
	bucket.allowed += int64(n)

	return delay, nil
}

// Limit returns the current rate limit for the given key.
func (rl *LocalRateLimiter) Limit(key string) float64 {
	bucket := rl.getOrCreateBucket(key)

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	return bucket.rate
}

// Burst returns the burst size for the given key.
func (rl *LocalRateLimiter) Burst(key string) int {
	bucket := rl.getOrCreateBucket(key)

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	return bucket.burst
}

// Reset resets the rate limiter for the given key.
func (rl *LocalRateLimiter) Reset(ctx context.Context, key string) error {
	bucket := rl.getOrCreateBucket(key)

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	bucket.tokens = float64(bucket.burst)
	bucket.lastRefill = time.Now()
	bucket.allowed = 0
	bucket.denied = 0

	return nil
}

// Metrics returns rate limiter metrics for the given key.
func (rl *LocalRateLimiter) Metrics(ctx context.Context, key string) (*outbound.RateLimitMetrics, error) {
	bucket := rl.getOrCreateBucket(key)

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	bucket.refill()

	return &outbound.RateLimitMetrics{
		Key:             key,
		Limit:           bucket.rate,
		Burst:           bucket.burst,
		Allowed:         bucket.allowed,
		Denied:          bucket.denied,
		LastRequest:     bucket.lastRequest,
		AvailableTokens: int(bucket.tokens),
	}, nil
}

// SetLimit sets a custom rate limit for the given key.
func (rl *LocalRateLimiter) SetLimit(key string, rate float64, burst int) {
	// Ensure minimum values
	if rate < MinRate {
		rate = MinRate
	}
	if burst < 1 {
		burst = 1
	}
	if burst > MaxBurst {
		burst = MaxBurst
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	bucket, exists := rl.buckets[key]
	if !exists {
		bucket = &tokenBucket{
			rate:       rate,
			burst:      burst,
			tokens:     float64(burst),
			lastRefill: time.Now(),
		}
		rl.buckets[key] = bucket
		return
	}

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	bucket.rate = rate
	bucket.burst = burst
	// Adjust current tokens if necessary
	if bucket.tokens > float64(burst) {
		bucket.tokens = float64(burst)
	}
}

// refill refills the bucket based on elapsed time.
// Must be called with bucket lock held.
func (tb *tokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()

	// Add tokens based on elapsed time
	tokensToAdd := elapsed * tb.rate
	tb.tokens = math.Min(float64(tb.burst), tb.tokens+tokensToAdd)
	tb.lastRefill = now
}
