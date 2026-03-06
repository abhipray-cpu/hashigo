package outbound

import (
	"context"
	"errors"
	"time"
)

// ErrCircuitOpen is the canonical sentinel returned by CircuitBreaker.Call when
// the circuit is open. Adapter implementations should return this error (or wrap
// it) so callers can use errors.Is(err, outbound.ErrCircuitOpen).
var ErrCircuitOpen = errors.New("circuit is open")

// CircuitState represents the current state of a circuit breaker.
type CircuitState int

const (
	// CircuitClosed means that the circuit is closed and requests are allowed.
	CircuitClosed CircuitState = iota
	// CircuitOpen means that the circuit is open and requests are blocked.
	CircuitOpen
	// CircuitHalfOpen means that the circuit is testing if the service has recovered.
	CircuitHalfOpen
)

// String returns the string representation of the circuit state.
func (s CircuitState) String() string {
	switch s {
	case CircuitClosed:
		return "closed"
	case CircuitOpen:
		return "open"
	case CircuitHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// CircuitBreaker defines the interface for circuit-breaker functionality.
// It prevents cascading failures by temporarily blocking requests to failing services.
type CircuitBreaker interface {
	// Call executes the given function with circuit breaker protection.
	// If the circuit is open, it returns ErrCircuitOpen immediately.
	Call(ctx context.Context, name string, fn func() error) error

	// State returns the current state of the circuit for the given name.
	State(name string) CircuitState

	// Reset manually resets the circuit breaker to closed state.
	// This should be used with caution, typically for maintenance or testing.
	Reset(name string)

	// Metrics returns circuit breaker metrics for the given name.
	Metrics(name string) *CircuitMetrics
}

// CircuitMetrics contains statistics about a circuit breaker.
type CircuitMetrics struct {
	// State is the current state of the circuit.
	State CircuitState

	// TotalRequests is the total number of requests processed.
	TotalRequests int64

	// TotalSuccesses is the total number of successful requests.
	TotalSuccesses int64

	// TotalFailures is the total number of failed requests.
	TotalFailures int64

	// ConsecutiveFailures is the current number of consecutive failures.
	ConsecutiveFailures int64

	// LastStateChange is when the circuit last changed state.
	LastStateChange time.Time

	// LastFailureTime is when the last failure occurred.
	LastFailureTime time.Time
}
