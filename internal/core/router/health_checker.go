// internal/core/router/health_checker.go
package router

import (
	"sync"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// HealthState represents the health state of a provider.
type HealthState int

const (
	// HealthStateHealthy indicates the provider is operating normally
	HealthStateHealthy HealthState = iota

	// HealthStateDegraded indicates the provider is experiencing issues but still operational
	HealthStateDegraded

	// HealthStateUnhealthy indicates the provider is not functioning properly
	HealthStateUnhealthy
)

// String returns the string representation of the health state.
func (h HealthState) String() string {
	switch h {
	case HealthStateHealthy:
		return "healthy"
	case HealthStateDegraded:
		return "degraded"
	case HealthStateUnhealthy:
		return "unhealthy"
	default:
		return "unknown"
	}
}

// ProviderHealth contains health information for a provider.
type ProviderHealth struct {
	// State is the current health state
	State HealthState

	// SuccessCount is the total number of successful operations
	SuccessCount int64

	// FailureCount is the total number of failed operations
	FailureCount int64

	// ConsecutiveFailures is the count of consecutive failures (resets on success)
	ConsecutiveFailures int

	// LastError is the most recent error encountered
	LastError error

	// LastCheckTime is when the health was last updated
	LastCheckTime time.Time

	// LastSuccessTime is when the last successful operation occurred
	LastSuccessTime time.Time

	// LastFailureTime is when the last failure occurred
	LastFailureTime time.Time
}

// HealthChecker tracks the health status of providers.
// It monitors success/failure counts and transitions between health states.
type HealthChecker struct {
	// health maps provider names to their health status
	health map[string]*ProviderHealth

	// mu protects concurrent access to health map
	mu sync.RWMutex

	// degradedThreshold is the number of consecutive failures before marking as degraded
	degradedThreshold int

	// unhealthyThreshold is the number of consecutive failures before marking as unhealthy
	unhealthyThreshold int

	// unhealthyCooldown is the duration after which an Unhealthy provider is allowed
	// back into routing as Degraded, enabling automatic half-open probing.
	// Defaults to 60 seconds.
	unhealthyCooldown time.Duration
}

// NewHealthChecker creates a new HealthChecker with default thresholds.
// Default: 3 consecutive failures = Degraded, 5 = Unhealthy, 60s cooldown before re-probe.
func NewHealthChecker() *HealthChecker {
	return &HealthChecker{
		health:             make(map[string]*ProviderHealth),
		degradedThreshold:  3,
		unhealthyThreshold: 5,
		unhealthyCooldown:  60 * time.Second,
	}
}

// NewHealthCheckerWithThresholds creates a HealthChecker with custom thresholds.
func NewHealthCheckerWithThresholds(degradedThreshold, unhealthyThreshold int) *HealthChecker {
	return &HealthChecker{
		health:             make(map[string]*ProviderHealth),
		degradedThreshold:  degradedThreshold,
		unhealthyThreshold: unhealthyThreshold,
		unhealthyCooldown:  60 * time.Second,
	}
}

// effectiveState returns the observable health state for a provider, applying
// cooldown-based automatic recovery: if the stored state is Unhealthy but
// unhealthyCooldown has elapsed since the last failure, the provider is treated
// as Degraded so the router can probe it again.
// Must be called with at least a read lock held.
func (hc *HealthChecker) effectiveState(health *ProviderHealth) HealthState {
	if health.State == HealthStateUnhealthy && hc.unhealthyCooldown > 0 {
		if time.Since(health.LastFailureTime) >= hc.unhealthyCooldown {
			return HealthStateDegraded
		}
	}
	return health.State
}

// RecordSuccess records a successful operation for a provider.
// This resets consecutive failures and may improve health state.
func (hc *HealthChecker) RecordSuccess(provider outbound.Provider) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	name := provider.Name()
	health := hc.getOrCreateHealth(name)

	health.SuccessCount++
	health.ConsecutiveFailures = 0
	health.LastSuccessTime = time.Now()
	health.LastCheckTime = time.Now()
	health.State = HealthStateHealthy
}

// RecordFailure records a failed operation for a provider.
// This increments consecutive failures and may degrade health state.
func (hc *HealthChecker) RecordFailure(provider outbound.Provider, err error) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	name := provider.Name()
	health := hc.getOrCreateHealth(name)

	health.FailureCount++
	health.ConsecutiveFailures++
	health.LastError = err
	health.LastFailureTime = time.Now()
	health.LastCheckTime = time.Now()

	// Update state based on consecutive failures
	hc.updateState(health)
}

// updateState updates the health state based on consecutive failures.
// Must be called with lock held.
func (hc *HealthChecker) updateState(health *ProviderHealth) {
	if health.ConsecutiveFailures >= hc.unhealthyThreshold {
		health.State = HealthStateUnhealthy
	} else if health.ConsecutiveFailures >= hc.degradedThreshold {
		health.State = HealthStateDegraded
	} else {
		health.State = HealthStateHealthy
	}
}

// GetHealth returns the current health status for a provider.
// Returns a copy to prevent external modification. The returned State reflects
// cooldown-based recovery: an Unhealthy provider becomes Degraded after
// unhealthyCooldown elapses without a new failure.
func (hc *HealthChecker) GetHealth(provider outbound.Provider) ProviderHealth {
	name := provider.Name()

	// Try read lock first (fast path)
	hc.mu.RLock()
	health, exists := hc.health[name]
	if exists {
		// Copy while holding the read lock
		healthCopy := *health
		healthCopy.State = hc.effectiveState(health)
		hc.mu.RUnlock()
		return healthCopy
	}
	hc.mu.RUnlock()

	// Not found, need write lock to create
	hc.mu.Lock()
	defer hc.mu.Unlock()

	// Double-check after acquiring write lock
	health, exists = hc.health[name]
	if !exists {
		health = &ProviderHealth{
			State:         HealthStateHealthy,
			LastCheckTime: time.Now(),
		}
		hc.health[name] = health
	}

	// Return a copy while holding write lock
	healthCopy := *health
	healthCopy.State = hc.effectiveState(health)
	return healthCopy
}

// IsHealthy returns true if the provider is in healthy state.
func (hc *HealthChecker) IsHealthy(provider outbound.Provider) bool {
	name := provider.Name()

	// Try read lock first (fast path)
	hc.mu.RLock()
	health, exists := hc.health[name]
	if exists {
		result := hc.effectiveState(health) == HealthStateHealthy
		hc.mu.RUnlock()
		return result
	}
	hc.mu.RUnlock()

	// Not found, need write lock to create
	hc.mu.Lock()
	defer hc.mu.Unlock()

	// Double-check after acquiring write lock
	health, exists = hc.health[name]
	if !exists {
		health = &ProviderHealth{
			State:         HealthStateHealthy,
			LastCheckTime: time.Now(),
		}
		hc.health[name] = health
	}

	return health.State == HealthStateHealthy
}

// IsDegraded returns true if the provider is in degraded state.
func (hc *HealthChecker) IsDegraded(provider outbound.Provider) bool {
	name := provider.Name()

	// Try read lock first (fast path)
	hc.mu.RLock()
	health, exists := hc.health[name]
	if exists {
		result := hc.effectiveState(health) == HealthStateDegraded
		hc.mu.RUnlock()
		return result
	}
	hc.mu.RUnlock()

	// Not found, need write lock to create
	hc.mu.Lock()
	defer hc.mu.Unlock()

	// Double-check after acquiring write lock
	health, exists = hc.health[name]
	if !exists {
		health = &ProviderHealth{
			State:         HealthStateHealthy,
			LastCheckTime: time.Now(),
		}
		hc.health[name] = health
	}

	return hc.effectiveState(health) == HealthStateDegraded
}

// Reset resets the health status for a provider to healthy state.
func (hc *HealthChecker) Reset(provider outbound.Provider) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	name := provider.Name()
	hc.health[name] = &ProviderHealth{
		State:         HealthStateHealthy,
		LastCheckTime: time.Now(),
	}
}

// GetAllHealth returns health status for all tracked providers.
// The returned State for each entry reflects cooldown-based recovery,
// consistent with GetHealth/IsHealthy/IsDegraded.
func (hc *HealthChecker) GetAllHealth() map[string]ProviderHealth {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	result := make(map[string]ProviderHealth, len(hc.health))
	for name, health := range hc.health {
		h := *health // copy
		h.State = hc.effectiveState(health)
		result[name] = h
	}

	return result
}

// getOrCreateHealth gets or creates health entry for a provider.
// Must be called with write lock held.
func (hc *HealthChecker) getOrCreateHealth(name string) *ProviderHealth {
	health, exists := hc.health[name]
	if !exists {
		health = &ProviderHealth{
			State:         HealthStateHealthy,
			LastCheckTime: time.Now(),
		}
		hc.health[name] = health
	}
	return health
}
