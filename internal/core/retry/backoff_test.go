package retry

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestExponentialBackoff_NextDelay verifies delay calculation for various attempts
func TestExponentialBackoff_NextDelay(t *testing.T) {
	backoff := &ExponentialBackoff{
		BaseDelay:  2 * time.Second,
		MaxDelay:   60 * time.Second,
		Multiplier: 2.0,
		Jitter:     0.0, // No jitter for deterministic testing
	}

	testCases := []struct {
		attempt      int
		expectedBase time.Duration
	}{
		{1, 2 * time.Second},   // 2 * 2^0 = 2s
		{2, 4 * time.Second},   // 2 * 2^1 = 4s
		{3, 8 * time.Second},   // 2 * 2^2 = 8s
		{4, 16 * time.Second},  // 2 * 2^3 = 16s
		{5, 32 * time.Second},  // 2 * 2^4 = 32s
		{6, 60 * time.Second},  // 2 * 2^5 = 64s but capped at 60s
		{7, 60 * time.Second},  // Stays at max
		{10, 60 * time.Second}, // Stays at max
	}

	for _, tc := range testCases {
		t.Run(string(rune(tc.attempt+'0')), func(t *testing.T) {
			delay := backoff.NextDelay(tc.attempt)
			assert.Equal(t, tc.expectedBase, delay)
		})
	}
}

// TestExponentialBackoff_NextDelayWithJitter verifies jitter adds randomization
func TestExponentialBackoff_NextDelayWithJitter(t *testing.T) {
	backoff := &ExponentialBackoff{
		BaseDelay:  2 * time.Second,
		MaxDelay:   60 * time.Second,
		Multiplier: 2.0,
		Jitter:     0.1, // 10% jitter
	}

	attempt := 3
	expectedBase := 8 * time.Second
	minDelay := time.Duration(float64(expectedBase) * 0.9) // -10%
	maxDelay := time.Duration(float64(expectedBase) * 1.1) // +10%

	// Run multiple times to verify jitter variance
	delays := make([]time.Duration, 100)
	allSame := true
	for i := 0; i < 100; i++ {
		delays[i] = backoff.NextDelay(attempt)
		assert.GreaterOrEqual(t, delays[i], minDelay, "Delay should be >= min with jitter")
		assert.LessOrEqual(t, delays[i], maxDelay, "Delay should be <= max with jitter")

		if i > 0 && delays[i] != delays[0] {
			allSame = false
		}
	}

	// With jitter, delays should vary
	assert.False(t, allSame, "Delays should vary with jitter")
}

// TestExponentialBackoff_MaxDelayEnforced verifies max delay is enforced
func TestExponentialBackoff_MaxDelayEnforced(t *testing.T) {
	backoff := &ExponentialBackoff{
		BaseDelay:  2 * time.Second,
		MaxDelay:   10 * time.Second,
		Multiplier: 2.0,
		Jitter:     0.0,
	}

	// Attempt 4: 2 * 2^3 = 16s, but should be capped at 10s
	delay := backoff.NextDelay(4)
	assert.Equal(t, 10*time.Second, delay)

	// Attempt 10: Should still be capped
	delay = backoff.NextDelay(10)
	assert.Equal(t, 10*time.Second, delay)
}

// TestExponentialBackoff_EdgeCases verifies edge case handling
func TestExponentialBackoff_EdgeCases(t *testing.T) {
	backoff := &ExponentialBackoff{
		BaseDelay:  2 * time.Second,
		MaxDelay:   60 * time.Second,
		Multiplier: 2.0,
		Jitter:     0.0,
	}

	testCases := []struct {
		name     string
		attempt  int
		expected time.Duration
	}{
		{"Attempt 0", 0, 2 * time.Second},   // Should return base delay
		{"Attempt -1", -1, 2 * time.Second}, // Should return base delay
		{"Attempt 1", 1, 2 * time.Second},   // Normal case
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			delay := backoff.NextDelay(tc.attempt)
			assert.Equal(t, tc.expected, delay)
		})
	}
}

// TestExponentialBackoff_Reset verifies reset functionality
func TestExponentialBackoff_Reset(t *testing.T) {
	backoff := NewExponentialBackoff(2*time.Second, 60*time.Second)

	// Use Next() to increment attempts
	backoff.Next()
	backoff.Next()
	backoff.Next()

	assert.Equal(t, 3, backoff.CurrentAttempt())

	// Reset should clear the attempt counter
	backoff.Reset()
	assert.Equal(t, 0, backoff.CurrentAttempt())
}

// TestExponentialBackoff_DifferentMultiplier verifies custom multiplier
func TestExponentialBackoff_DifferentMultiplier(t *testing.T) {
	backoff := &ExponentialBackoff{
		BaseDelay:  1 * time.Second,
		MaxDelay:   100 * time.Second,
		Multiplier: 3.0, // Triple instead of double
		Jitter:     0.0,
	}

	testCases := []struct {
		attempt  int
		expected time.Duration
	}{
		{1, 1 * time.Second},  // 1 * 3^0 = 1s
		{2, 3 * time.Second},  // 1 * 3^1 = 3s
		{3, 9 * time.Second},  // 1 * 3^2 = 9s
		{4, 27 * time.Second}, // 1 * 3^3 = 27s
		{5, 81 * time.Second}, // 1 * 3^4 = 81s
	}

	for _, tc := range testCases {
		t.Run(string(rune(tc.attempt+'0')), func(t *testing.T) {
			delay := backoff.NextDelay(tc.attempt)
			assert.Equal(t, tc.expected, delay)
		})
	}
}

// TestExponentialBackoff_SmallBaseDelay verifies behavior with small delays
func TestExponentialBackoff_SmallBaseDelay(t *testing.T) {
	backoff := &ExponentialBackoff{
		BaseDelay:  100 * time.Millisecond,
		MaxDelay:   5 * time.Second,
		Multiplier: 2.0,
		Jitter:     0.0,
	}

	testCases := []struct {
		attempt  int
		expected time.Duration
	}{
		{1, 100 * time.Millisecond},  // 100ms
		{2, 200 * time.Millisecond},  // 200ms
		{3, 400 * time.Millisecond},  // 400ms
		{4, 800 * time.Millisecond},  // 800ms
		{5, 1600 * time.Millisecond}, // 1.6s
		{6, 3200 * time.Millisecond}, // 3.2s
		{7, 5 * time.Second},         // Capped at 5s
	}

	for _, tc := range testCases {
		t.Run(string(rune(tc.attempt+'0')), func(t *testing.T) {
			delay := backoff.NextDelay(tc.attempt)
			assert.Equal(t, tc.expected, delay)
		})
	}
}

// TestExponentialBackoff_JitterBounds verifies jitter stays within bounds
func TestExponentialBackoff_JitterBounds(t *testing.T) {
	backoff := &ExponentialBackoff{
		BaseDelay:  2 * time.Second,
		MaxDelay:   60 * time.Second,
		Multiplier: 2.0,
		Jitter:     0.2, // 20% jitter
	}

	attempt := 4
	expectedBase := 16 * time.Second
	minDelay := time.Duration(float64(expectedBase) * 0.8) // -20%
	maxDelay := time.Duration(float64(expectedBase) * 1.2) // +20%

	// Test 1000 iterations to ensure bounds are always respected
	for i := 0; i < 1000; i++ {
		delay := backoff.NextDelay(attempt)
		assert.GreaterOrEqual(t, delay, minDelay, "Delay should be >= min bound")
		assert.LessOrEqual(t, delay, maxDelay, "Delay should be <= max bound")
	}
}

// TestNewExponentialBackoff verifies constructor with defaults
func TestNewExponentialBackoff(t *testing.T) {
	backoff := NewExponentialBackoff(2*time.Second, 60*time.Second)

	assert.NotNil(t, backoff)
	assert.Equal(t, 2*time.Second, backoff.BaseDelay)
	assert.Equal(t, 60*time.Second, backoff.MaxDelay)
	assert.Equal(t, 2.0, backoff.Multiplier)
	assert.Equal(t, 0.1, backoff.Jitter)
	assert.Equal(t, 0, backoff.CurrentAttempt())
}

// TestNewExponentialBackoffWithConfig verifies custom config constructor
func TestNewExponentialBackoffWithConfig(t *testing.T) {
	config := BackoffConfig{
		BaseDelay:  1 * time.Second,
		MaxDelay:   30 * time.Second,
		Multiplier: 3.0,
		Jitter:     0.2,
	}

	backoff := NewExponentialBackoffWithConfig(config)

	assert.NotNil(t, backoff)
	assert.Equal(t, 1*time.Second, backoff.BaseDelay)
	assert.Equal(t, 30*time.Second, backoff.MaxDelay)
	assert.Equal(t, 3.0, backoff.Multiplier)
	assert.Equal(t, 0.2, backoff.Jitter)
	assert.Equal(t, 0, backoff.CurrentAttempt())
}

// TestNewExponentialBackoffWithConfig_Defaults verifies default values are applied
func TestNewExponentialBackoffWithConfig_Defaults(t *testing.T) {
	config := BackoffConfig{
		BaseDelay: 1 * time.Second,
		MaxDelay:  30 * time.Second,
		// Multiplier and Jitter not set - should use defaults
	}

	backoff := NewExponentialBackoffWithConfig(config)

	assert.NotNil(t, backoff)
	assert.Equal(t, 2.0, backoff.Multiplier, "Should default to 2.0")
	assert.Equal(t, 0.1, backoff.Jitter, "Should default to 0.1")
}

// TestExponentialBackoff_Next verifies auto-incrementing Next() method
func TestExponentialBackoff_Next(t *testing.T) {
	backoff := NewExponentialBackoff(2*time.Second, 60*time.Second)
	backoff.Jitter = 0.0 // Disable jitter for deterministic test

	// First call: attempt 1
	delay := backoff.Next()
	assert.Equal(t, 2*time.Second, delay)
	assert.Equal(t, 1, backoff.CurrentAttempt())

	// Second call: attempt 2
	delay = backoff.Next()
	assert.Equal(t, 4*time.Second, delay)
	assert.Equal(t, 2, backoff.CurrentAttempt())

	// Third call: attempt 3
	delay = backoff.Next()
	assert.Equal(t, 8*time.Second, delay)
	assert.Equal(t, 3, backoff.CurrentAttempt())
}

// TestExponentialBackoff_NextDelay_ThreadSafe verifies concurrent NextDelay calls
func TestExponentialBackoff_NextDelay_ThreadSafe(t *testing.T) {
	backoff := NewExponentialBackoff(1*time.Second, 60*time.Second)

	// Run 100 concurrent NextDelay calls
	done := make(chan bool, 100)
	for i := 0; i < 100; i++ {
		go func(attempt int) {
			delay := backoff.NextDelay(attempt)
			assert.Greater(t, delay, time.Duration(0))
			done <- true
		}(i%10 + 1)
	}

	// Wait for all goroutines
	for i := 0; i < 100; i++ {
		<-done
	}
}
