package outbound

import (
	"context"
	"time"
)

// RateLimiter defines the interface for rate limiting functionality.
// It controls the rate at which notifications are sent to prevent overwhelming providers.
type RateLimiter interface {
	// Allow checks if a request is allowed under the rate limit.
	// The key parameter groups related requests (e.g., "smtp", "user-123", "campaign-456")
	Allow(ctx context.Context, key string) (bool, error)

	// AllowN checks if N requests are allowed under the rate limit.
	// This is useful for batch operations.
	AllowN(ctx context.Context, key string, n int) (bool, error)

	// Wait blocks until the rate limiter allows a request.
	// Returns an error if the context is cancelled.
	Wait(ctx context.Context, key string) error

	// WaitN blocks until the rate limiter allows N requests.
	WaitN(ctx context.Context, key string, n int) error

	// Reserve reserves a request and returns the delay before it can be executed.
	// Returns 0 if the request can be executed immediately.
	Reserve(ctx context.Context, key string) (delay time.Duration, err error)

	// ReserveN reserves N requests and returns the delay before they can be executed.
	ReserveN(ctx context.Context, key string, n int) (delay time.Duration, err error)

	// Limit returns the current rate limit for the given key (requests per second).
	Limit(key string) float64

	// Burst returns the burst size for the given key.
	Burst(key string) int

	// Reset resets the rate limiter for the given key.
	// This should be used with caution, typically for maintenance or testing.
	Reset(ctx context.Context, key string) error

	// Metrics returns rate limiter metrics for the given key.
	Metrics(ctx context.Context, key string) (*RateLimitMetrics, error)
}

// RateLimitMetrics contains statistics about rate limiting for a specific key.
type RateLimitMetrics struct {
	// Key is the rate limit key (e.g., "smtp", "user-123").
	Key string

	// Limit is the configured rate limit (requests per second).
	Limit float64

	// Burst is the configured burst size.
	Burst int

	// Allowed is the total number of allowed requests.
	Allowed int64

	// Denied is the total number of denied requests.
	Denied int64

	// LastRequest is when the last request was made.
	LastRequest time.Time

	// AvailableTokens is the current number of available tokens.
	AvailableTokens int
}
