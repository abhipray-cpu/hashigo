//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	localcb "github.com/abhipray-cpu/hashigo/internal/adapters/circuit_breaker/local"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newCircuitBreaker builds a LocalCircuitBreaker with a short timeout suitable for tests.
// NOTE: A Redis-backed circuit breaker implementation does not exist yet; these tests
// validate the circuit breaker interface behaviour against the local implementation
// in an integration-test environment where Redis is available.
func newCircuitBreaker(failThreshold int, timeout time.Duration) *localcb.LocalCircuitBreaker {
	return localcb.NewLocalCircuitBreaker(localcb.Config{
		FailureThreshold: failThreshold,
		Timeout:          timeout,
	})
}

// requireRedisUp calls RequireRedis just to skip the test if the env isn't running.
func requireRedisUp(t *testing.T) {
	t.Helper()
	testutil.RequireRedis(t)
}

// TestCircuitBreaker_ClosedToOpen verifies the circuit transitions from Closed to Open
// after reaching the failure threshold.
func TestCircuitBreaker_ClosedToOpen(t *testing.T) {
	requireRedisUp(t)
	cb := newCircuitBreaker(3, 30*time.Second)
	ctx := context.Background()
	svc := "email"

	assert.Equal(t, outbound.CircuitClosed, cb.State(svc))

	failure := errors.New("service unavailable")
	for i := 0; i < 3; i++ {
		err := cb.Call(ctx, svc, func() error { return failure })
		assert.Error(t, err)
	}

	assert.Equal(t, outbound.CircuitOpen, cb.State(svc))

	// Further calls should be rejected immediately
	err := cb.Call(ctx, svc, func() error { return nil })
	assert.ErrorIs(t, err, outbound.ErrCircuitOpen)
}

// TestCircuitBreaker_OpenToHalfOpen verifies the circuit transitions to HalfOpen
// after the timeout elapses.
func TestCircuitBreaker_OpenToHalfOpen(t *testing.T) {
	requireRedisUp(t)
	cb := newCircuitBreaker(2, 100*time.Millisecond)
	ctx := context.Background()
	svc := fmt.Sprintf("svc-%d", time.Now().UnixNano())

	failure := errors.New("down")
	for i := 0; i < 2; i++ {
		_ = cb.Call(ctx, svc, func() error { return failure })
	}
	require.Equal(t, outbound.CircuitOpen, cb.State(svc))

	// Wait for the timeout to expire
	time.Sleep(150 * time.Millisecond)

	// The next call should be allowed (HalfOpen probe)
	err := cb.Call(ctx, svc, func() error { return nil })
	assert.NoError(t, err)
	assert.Equal(t, outbound.CircuitClosed, cb.State(svc))
}

// TestCircuitBreaker_HalfOpenToOpen verifies a failing probe re-opens the circuit.
func TestCircuitBreaker_HalfOpenToOpen(t *testing.T) {
	requireRedisUp(t)
	cb := newCircuitBreaker(2, 100*time.Millisecond)
	ctx := context.Background()
	svc := fmt.Sprintf("svc-%d", time.Now().UnixNano())

	failure := errors.New("still down")
	for i := 0; i < 2; i++ {
		_ = cb.Call(ctx, svc, func() error { return failure })
	}
	require.Equal(t, outbound.CircuitOpen, cb.State(svc))

	time.Sleep(150 * time.Millisecond)

	// HalfOpen probe fails — should re-open
	_ = cb.Call(ctx, svc, func() error { return failure })
	assert.Equal(t, outbound.CircuitOpen, cb.State(svc))
}

// TestCircuitBreaker_Reset verifies Reset restores the circuit to Closed.
func TestCircuitBreaker_Reset(t *testing.T) {
	requireRedisUp(t)
	cb := newCircuitBreaker(2, 30*time.Second)
	ctx := context.Background()
	svc := fmt.Sprintf("svc-%d", time.Now().UnixNano())

	failure := errors.New("fail")
	for i := 0; i < 2; i++ {
		_ = cb.Call(ctx, svc, func() error { return failure })
	}
	require.Equal(t, outbound.CircuitOpen, cb.State(svc))

	cb.Reset(svc)
	assert.Equal(t, outbound.CircuitClosed, cb.State(svc))
}

// TestCircuitBreaker_ConcurrentCalls verifies that concurrent calls under failure
// all see the open state once the threshold is reached.
func TestCircuitBreaker_ConcurrentCalls(t *testing.T) {
	requireRedisUp(t)
	cb := newCircuitBreaker(5, 30*time.Second)
	ctx := context.Background()
	svc := fmt.Sprintf("svc-concurrent-%d", time.Now().UnixNano())

	failure := errors.New("fail")
	var wg sync.WaitGroup
	const workers = 20
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			_ = cb.Call(ctx, svc, func() error { return failure })
		}()
	}
	wg.Wait()

	// After 20 failures (threshold=5), circuit must be open
	assert.Equal(t, outbound.CircuitOpen, cb.State(svc))
}

// TestCircuitBreaker_Metrics verifies that Metrics returns reasonable values.
func TestCircuitBreaker_Metrics(t *testing.T) {
	requireRedisUp(t)
	cb := newCircuitBreaker(10, 30*time.Second)
	ctx := context.Background()
	svc := fmt.Sprintf("svc-metrics-%d", time.Now().UnixNano())

	_ = cb.Call(ctx, svc, func() error { return nil })             // success
	_ = cb.Call(ctx, svc, func() error { return errors.New("x") }) // failure

	m := cb.Metrics(svc)
	require.NotNil(t, m)
	assert.Equal(t, int64(2), m.TotalRequests)
	assert.Equal(t, int64(1), m.TotalSuccesses)
	assert.Equal(t, int64(1), m.TotalFailures)
}
