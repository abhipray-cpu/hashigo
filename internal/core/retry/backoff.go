package retry

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

// BackoffStrategy defines the interface for backoff calculation
type BackoffStrategy interface {
	NextDelay(attempt int) time.Duration
	Reset()
}

// BackoffConfig holds configuration for exponential backoff
type BackoffConfig struct {
	BaseDelay  time.Duration // Initial delay (e.g., 2s)
	MaxDelay   time.Duration // Maximum delay cap (e.g., 60s)
	Multiplier float64       // Growth factor (default: 2.0 for doubling)
	Jitter     float64       // Jitter factor (default: 0.1 for ±10%)
}

// ExponentialBackoff implements exponential backoff with jitter
type ExponentialBackoff struct {
	BaseDelay  time.Duration // Initial delay (e.g., 2s)
	MaxDelay   time.Duration // Maximum delay cap (e.g., 60s)
	Multiplier float64       // Growth factor (e.g., 2.0 for doubling)
	Jitter     float64       // Jitter factor (e.g., 0.1 for ±10%)

	mu             sync.Mutex
	currentAttempt int
}

// NewExponentialBackoff creates a new exponential backoff with default settings
func NewExponentialBackoff(baseDelay, maxDelay time.Duration) *ExponentialBackoff {
	return &ExponentialBackoff{
		BaseDelay:      baseDelay,
		MaxDelay:       maxDelay,
		Multiplier:     2.0, // Default: exponential doubling
		Jitter:         0.1, // Default: 10% jitter
		currentAttempt: 0,
	}
}

// NewExponentialBackoffWithConfig creates a new exponential backoff with custom config
func NewExponentialBackoffWithConfig(config BackoffConfig) *ExponentialBackoff {
	// Set defaults if not provided
	if config.Multiplier == 0 {
		config.Multiplier = 2.0
	}
	if config.Jitter == 0 {
		config.Jitter = 0.1
	}

	return &ExponentialBackoff{
		BaseDelay:      config.BaseDelay,
		MaxDelay:       config.MaxDelay,
		Multiplier:     config.Multiplier,
		Jitter:         config.Jitter,
		currentAttempt: 0,
	}
}

// NextDelay calculates the delay for a given attempt number
// Formula: min(BaseDelay * (Multiplier ^ (attempt-1)), MaxDelay) ± jitter
func (e *ExponentialBackoff) NextDelay(attempt int) time.Duration {
	// Handle edge cases
	if attempt <= 0 {
		attempt = 1
	}

	// Calculate exponential delay: BaseDelay * Multiplier^(attempt-1)
	exponent := float64(attempt - 1)
	delay := float64(e.BaseDelay) * math.Pow(e.Multiplier, exponent)

	// Cap at MaxDelay
	if delay > float64(e.MaxDelay) {
		delay = float64(e.MaxDelay)
	}

	// Apply jitter if configured
	if e.Jitter > 0 {
		// Random value between -Jitter and +Jitter
		jitterRange := delay * e.Jitter
		jitterValue := (rand.Float64()*2 - 1) * jitterRange // Random between -jitterRange and +jitterRange
		delay += jitterValue

		// Ensure delay doesn't go negative or exceed MaxDelay
		if delay < 0 {
			delay = float64(e.BaseDelay)
		}
		if delay > float64(e.MaxDelay) {
			delay = float64(e.MaxDelay)
		}
	}

	// Update current attempt for stateful tracking
	e.mu.Lock()
	e.currentAttempt = attempt
	e.mu.Unlock()

	return time.Duration(delay)
}

// Next returns the delay for the next attempt (auto-incrementing)
func (e *ExponentialBackoff) Next() time.Duration {
	e.mu.Lock()
	e.currentAttempt++
	attempt := e.currentAttempt
	e.mu.Unlock()

	return e.NextDelay(attempt)
}

// Reset resets the backoff state to start fresh
func (e *ExponentialBackoff) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.currentAttempt = 0
}

// CurrentAttempt returns the current attempt number
func (e *ExponentialBackoff) CurrentAttempt() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.currentAttempt
}
