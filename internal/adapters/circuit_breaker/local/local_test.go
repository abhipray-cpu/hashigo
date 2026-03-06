package local

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalCircuitBreaker_InitialState(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	})

	state := cb.State("test-service")
	assert.Equal(t, outbound.CircuitClosed, state)
}

func TestLocalCircuitBreaker_SuccessfulCall(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	})

	ctx := context.Background()
	callCount := 0

	err := cb.Call(ctx, "test-service", func() error {
		callCount++
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, 1, callCount)
	assert.Equal(t, outbound.CircuitClosed, cb.State("test-service"))
}

func TestLocalCircuitBreaker_FailedCall(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	})

	ctx := context.Background()
	expectedErr := errors.New("service error")

	err := cb.Call(ctx, "test-service", func() error {
		return expectedErr
	})

	require.Error(t, err)
	assert.Equal(t, expectedErr, err)
	assert.Equal(t, outbound.CircuitClosed, cb.State("test-service"))

	// Check metrics
	metrics := cb.Metrics("test-service")
	assert.Equal(t, int64(1), metrics.TotalFailures)
	assert.Equal(t, int64(1), metrics.ConsecutiveFailures)
}

func TestLocalCircuitBreaker_OpenAfterThresholdFailures(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	})

	ctx := context.Background()
	expectedErr := errors.New("service error")

	// Fail 5 times to open circuit
	for i := 0; i < 5; i++ {
		err := cb.Call(ctx, "test-service", func() error {
			return expectedErr
		})
		require.Error(t, err)
	}

	// Circuit should now be open
	assert.Equal(t, outbound.CircuitOpen, cb.State("test-service"))

	// Next call should fail immediately without calling function
	callCount := 0
	err := cb.Call(ctx, "test-service", func() error {
		callCount++
		return nil
	})

	require.Error(t, err)
	assert.Equal(t, ErrCircuitOpen, err)
	assert.Equal(t, 0, callCount) // Function should not be called

	// Metrics should reflect open state
	metrics := cb.Metrics("test-service")
	assert.Equal(t, outbound.CircuitOpen, metrics.State)
	assert.Equal(t, int64(5), metrics.ConsecutiveFailures)
}

func TestLocalCircuitBreaker_HalfOpenAfterTimeout(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 3,
		Timeout:          100 * time.Millisecond, // Short timeout for testing
	})

	ctx := context.Background()

	// Open the circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(ctx, "test-service", func() error {
			return errors.New("error")
		})
	}

	assert.Equal(t, outbound.CircuitOpen, cb.State("test-service"))

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)

	// Circuit should now be half-open
	assert.Equal(t, outbound.CircuitHalfOpen, cb.State("test-service"))
}

func TestLocalCircuitBreaker_HalfOpenSuccess_ClosesCircuit(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 3,
		Timeout:          100 * time.Millisecond,
	})

	ctx := context.Background()

	// Open the circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(ctx, "test-service", func() error {
			return errors.New("error")
		})
	}

	// Wait for half-open
	time.Sleep(150 * time.Millisecond)

	// Successful call in half-open should close circuit
	err := cb.Call(ctx, "test-service", func() error {
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, outbound.CircuitClosed, cb.State("test-service"))

	// Consecutive failures should be reset
	metrics := cb.Metrics("test-service")
	assert.Equal(t, int64(0), metrics.ConsecutiveFailures)
}

func TestLocalCircuitBreaker_HalfOpenFailure_ReopensCircuit(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 3,
		Timeout:          100 * time.Millisecond,
	})

	ctx := context.Background()

	// Open the circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(ctx, "test-service", func() error {
			return errors.New("error")
		})
	}

	// Wait for half-open
	time.Sleep(150 * time.Millisecond)

	// Failed call in half-open should re-open circuit
	err := cb.Call(ctx, "test-service", func() error {
		return errors.New("still failing")
	})

	require.Error(t, err)
	assert.Equal(t, outbound.CircuitOpen, cb.State("test-service"))
}

func TestLocalCircuitBreaker_Reset(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 3,
		Timeout:          30 * time.Second,
	})

	ctx := context.Background()

	// Open the circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(ctx, "test-service", func() error {
			return errors.New("error")
		})
	}

	assert.Equal(t, outbound.CircuitOpen, cb.State("test-service"))

	// Reset circuit
	cb.Reset("test-service")

	// Circuit should be closed
	assert.Equal(t, outbound.CircuitClosed, cb.State("test-service"))

	// Metrics should be reset
	metrics := cb.Metrics("test-service")
	assert.Equal(t, int64(0), metrics.ConsecutiveFailures)
}

func TestLocalCircuitBreaker_MultipleServices(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 3,
		Timeout:          30 * time.Second,
	})

	ctx := context.Background()

	// Service A - open circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(ctx, "service-a", func() error {
			return errors.New("error")
		})
	}

	// Service B - keep closed
	err := cb.Call(ctx, "service-b", func() error {
		return nil
	})
	require.NoError(t, err)

	// Service A should be open
	assert.Equal(t, outbound.CircuitOpen, cb.State("service-a"))

	// Service B should be closed
	assert.Equal(t, outbound.CircuitClosed, cb.State("service-b"))
}

func TestLocalCircuitBreaker_ContextCancellation(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err := cb.Call(ctx, "test-service", func() error {
		time.Sleep(100 * time.Millisecond)
		return nil
	})

	require.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

func TestLocalCircuitBreaker_Metrics(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	})

	ctx := context.Background()

	// 3 successes, 2 failures
	for i := 0; i < 3; i++ {
		_ = cb.Call(ctx, "test-service", func() error {
			return nil
		})
	}

	for i := 0; i < 2; i++ {
		_ = cb.Call(ctx, "test-service", func() error {
			return errors.New("error")
		})
	}

	metrics := cb.Metrics("test-service")
	assert.Equal(t, int64(5), metrics.TotalRequests)
	assert.Equal(t, int64(3), metrics.TotalSuccesses)
	assert.Equal(t, int64(2), metrics.TotalFailures)
	assert.Equal(t, int64(2), metrics.ConsecutiveFailures)
	assert.Equal(t, outbound.CircuitClosed, metrics.State)
}

func TestLocalCircuitBreaker_ConcurrentCalls(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 10,
		Timeout:          30 * time.Second,
	})

	ctx := context.Background()
	concurrency := 100

	done := make(chan bool, concurrency)

	for i := 0; i < concurrency; i++ {
		go func(id int) {
			err := cb.Call(ctx, "test-service", func() error {
				if id%2 == 0 {
					return nil
				}
				return errors.New("error")
			})
			_ = err
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < concurrency; i++ {
		<-done
	}

	metrics := cb.Metrics("test-service")
	assert.Equal(t, int64(100), metrics.TotalRequests)
	assert.Equal(t, int64(50), metrics.TotalSuccesses)
	assert.Equal(t, int64(50), metrics.TotalFailures)
}

func TestLocalCircuitBreaker_NonExistentService(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	})

	// State for non-existent service should be closed
	state := cb.State("non-existent")
	assert.Equal(t, outbound.CircuitClosed, state)

	// Metrics for non-existent service should be zero
	metrics := cb.Metrics("non-existent")
	assert.Equal(t, int64(0), metrics.TotalRequests)
	assert.Equal(t, outbound.CircuitClosed, metrics.State)
}

func TestLocalCircuitBreaker_SuccessResetsConsecutiveFailures(t *testing.T) {
	cb := NewLocalCircuitBreaker(Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	})

	ctx := context.Background()

	// 2 failures
	for i := 0; i < 2; i++ {
		_ = cb.Call(ctx, "test-service", func() error {
			return errors.New("error")
		})
	}

	metrics := cb.Metrics("test-service")
	assert.Equal(t, int64(2), metrics.ConsecutiveFailures)

	// 1 success should reset consecutive failures
	err := cb.Call(ctx, "test-service", func() error {
		return nil
	})
	require.NoError(t, err)

	metrics = cb.Metrics("test-service")
	assert.Equal(t, int64(0), metrics.ConsecutiveFailures)
}
