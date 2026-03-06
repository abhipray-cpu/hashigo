package local

import (
	"context"
	"sync"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

var (
	// ErrCircuitOpen is returned when the circuit breaker is open.
	// Aliased from outbound.ErrCircuitOpen so errors.Is works across package boundaries.
	ErrCircuitOpen = outbound.ErrCircuitOpen
)

// Config contains configuration for the circuit breaker.
type Config struct {
	// FailureThreshold is the number of consecutive failures before opening the circuit
	FailureThreshold int

	// Timeout is the duration to wait in open state before transitioning to half-open
	Timeout time.Duration
}

// DefaultConfig returns the default circuit breaker configuration.
func DefaultConfig() Config {
	return Config{
		FailureThreshold: 5,
		Timeout:          30 * time.Second,
	}
}

// circuit represents a single circuit breaker instance.
type circuit struct {
	name                string
	state               outbound.CircuitState
	failureThreshold    int
	timeout             time.Duration
	consecutiveFailures int64
	totalRequests       int64
	totalSuccesses      int64
	totalFailures       int64
	lastStateChange     time.Time
	lastFailureTime     time.Time
	mu                  sync.RWMutex
}

// LocalCircuitBreaker is a local (in-process) implementation of the CircuitBreaker interface.
// It maintains separate circuit state for each named service.
type LocalCircuitBreaker struct {
	circuits map[string]*circuit
	config   Config
	mu       sync.RWMutex
}

// NewLocalCircuitBreaker creates a new local circuit breaker with the given configuration.
func NewLocalCircuitBreaker(config Config) *LocalCircuitBreaker {
	return &LocalCircuitBreaker{
		circuits: make(map[string]*circuit),
		config:   config,
	}
}

// NewDefaultLocalCircuitBreaker creates a new local circuit breaker with default configuration.
func NewDefaultLocalCircuitBreaker() *LocalCircuitBreaker {
	return NewLocalCircuitBreaker(DefaultConfig())
}

// getOrCreateCircuit gets an existing circuit or creates a new one.
func (cb *LocalCircuitBreaker) getOrCreateCircuit(name string) *circuit {
	cb.mu.RLock()
	c, exists := cb.circuits[name]
	cb.mu.RUnlock()

	if exists {
		return c
	}

	cb.mu.Lock()
	defer cb.mu.Unlock()

	// Double-check after acquiring write lock
	if c, exists := cb.circuits[name]; exists {
		return c
	}

	c = &circuit{
		name:             name,
		state:            outbound.CircuitClosed,
		failureThreshold: cb.config.FailureThreshold,
		timeout:          cb.config.Timeout,
		lastStateChange:  time.Now(),
	}
	cb.circuits[name] = c
	return c
}

// Call executes the given function with circuit breaker protection.
func (cb *LocalCircuitBreaker) Call(ctx context.Context, name string, fn func() error) error {
	// Check context first
	if err := ctx.Err(); err != nil {
		return err
	}

	c := cb.getOrCreateCircuit(name)

	// Check current state and update if necessary
	c.mu.Lock()
	currentState := c.updateState()
	c.mu.Unlock()

	// If circuit is open, reject immediately
	if currentState == outbound.CircuitOpen {
		return ErrCircuitOpen
	}

	// Execute the function
	err := fn()

	// Record the result
	c.mu.Lock()
	defer c.mu.Unlock()

	c.totalRequests++

	if err != nil {
		c.recordFailure()
	} else {
		c.recordSuccess()
	}

	return err
}

// State returns the current state of the circuit for the given name.
func (cb *LocalCircuitBreaker) State(name string) outbound.CircuitState {
	c := cb.getOrCreateCircuit(name)

	c.mu.Lock()
	defer c.mu.Unlock()

	return c.updateState()
}

// Reset manually resets the circuit breaker to closed state.
func (cb *LocalCircuitBreaker) Reset(name string) {
	c := cb.getOrCreateCircuit(name)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.state = outbound.CircuitClosed
	c.consecutiveFailures = 0
	c.lastStateChange = time.Now()
}

// Metrics returns circuit breaker metrics for the given name.
func (cb *LocalCircuitBreaker) Metrics(name string) *outbound.CircuitMetrics {
	c := cb.getOrCreateCircuit(name)

	c.mu.RLock()
	defer c.mu.RUnlock()

	return &outbound.CircuitMetrics{
		State:               c.state,
		TotalRequests:       c.totalRequests,
		TotalSuccesses:      c.totalSuccesses,
		TotalFailures:       c.totalFailures,
		ConsecutiveFailures: c.consecutiveFailures,
		LastStateChange:     c.lastStateChange,
		LastFailureTime:     c.lastFailureTime,
	}
}

// updateState updates the circuit state based on timeout and returns the current state.
// Must be called with lock held.
func (c *circuit) updateState() outbound.CircuitState {
	now := time.Now()

	switch c.state {
	case outbound.CircuitOpen:
		// Check if timeout has elapsed
		if now.Sub(c.lastStateChange) >= c.timeout {
			c.state = outbound.CircuitHalfOpen
			c.lastStateChange = now
		}

	case outbound.CircuitHalfOpen:
		// Half-open state transitions happen in recordSuccess/recordFailure
		// No automatic transition here

	case outbound.CircuitClosed:
		// Closed state transitions happen in recordFailure
		// No automatic transition here
	}

	return c.state
}

// recordSuccess records a successful request.
// Must be called with lock held.
func (c *circuit) recordSuccess() {
	c.totalSuccesses++
	c.consecutiveFailures = 0

	// If in half-open state, success closes the circuit
	if c.state == outbound.CircuitHalfOpen {
		c.state = outbound.CircuitClosed
		c.lastStateChange = time.Now()
	}
}

// recordFailure records a failed request.
// Must be called with lock held.
func (c *circuit) recordFailure() {
	c.totalFailures++
	c.consecutiveFailures++
	c.lastFailureTime = time.Now()

	switch c.state {
	case outbound.CircuitClosed:
		// Open circuit if threshold exceeded
		if c.consecutiveFailures >= int64(c.failureThreshold) {
			c.state = outbound.CircuitOpen
			c.lastStateChange = time.Now()
		}

	case outbound.CircuitHalfOpen:
		// Failure in half-open reopens the circuit
		c.state = outbound.CircuitOpen
		c.lastStateChange = time.Now()
	}
}
