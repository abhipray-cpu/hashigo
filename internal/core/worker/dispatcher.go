package worker

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// DispatcherConfig defines configuration for the dispatcher
type DispatcherConfig struct {
	HighPriorityWorkers   int // default: 10
	MediumPriorityWorkers int // default: 5
	LowPriorityWorkers    int // default: 2
	Queue                 outbound.Queue
	DLQ                   outbound.DLQ
	Provider              outbound.Provider
	CircuitBreaker        outbound.CircuitBreaker
	RateLimiter           outbound.RateLimiter
	RetryManager          outbound.RetryManager
	Logger                outbound.Logger
	Metrics               outbound.Metrics
	CancelChecker         CancelChecker
	HealthRecorder        HealthRecorder
}

// DispatcherStats holds aggregate statistics for all the worker pools
type DispatcherStats struct {
	TotalWorkers  int
	ActivePools   int
	HighWorkers   int
	MediumWorkers int
	LowWorkers    int
}

// Dispatcher manages all worker pools (one per priority) and coordinates work distribution
type Dispatcher struct {
	pools          map[domain.Priority]*Pool
	queue          outbound.Queue
	dlq            outbound.DLQ
	provider       outbound.Provider
	circuitBreaker outbound.CircuitBreaker
	rateLimiter    outbound.RateLimiter
	retryManager   outbound.RetryManager
	config         DispatcherConfig
	logger         outbound.Logger
	metrics        outbound.Metrics
	cancelChecker  CancelChecker
	healthRecorder HealthRecorder

	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.RWMutex
	running bool
}

// NewDispatcher creates a new Dispatcher instance
func NewDispatcher(config DispatcherConfig) *Dispatcher {
	// Set default values if not provided
	if config.HighPriorityWorkers == 0 {
		config.HighPriorityWorkers = 10
	}
	if config.MediumPriorityWorkers == 0 {
		config.MediumPriorityWorkers = 5
	}
	if config.LowPriorityWorkers == 0 {
		config.LowPriorityWorkers = 2
	}

	return &Dispatcher{
		pools:          make(map[domain.Priority]*Pool),
		queue:          config.Queue,
		dlq:            config.DLQ,
		provider:       config.Provider,
		circuitBreaker: config.CircuitBreaker,
		rateLimiter:    config.RateLimiter,
		retryManager:   config.RetryManager,
		config:         config,
		logger:         config.Logger,
		metrics:        config.Metrics,
		cancelChecker:  config.CancelChecker,
		healthRecorder: config.HealthRecorder,
	}
}

// Start initializes and starts all worker pool
func (d *Dispatcher) Start(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.running {
		return errors.New("dispatcher already running")
	}

	d.running = true
	d.ctx, d.cancel = context.WithCancel(ctx)

	if d.logger != nil {
		d.logger.Info(ctx, "Starting dispatcher", map[string]interface{}{
			"high_priority_workers":   d.config.HighPriorityWorkers,
			"medium_priority_workers": d.config.MediumPriorityWorkers,
			"low_priority_workers":    d.config.LowPriorityWorkers,
		})
	}

	// Create pools for each priority level
	poolConfigs := map[domain.Priority]int{
		domain.PriorityHigh:   d.config.HighPriorityWorkers,
		domain.PriorityMedium: d.config.MediumPriorityWorkers,
		domain.PriorityLow:    d.config.LowPriorityWorkers,
	}

	// Start all pools
	for priority, workerCount := range poolConfigs {
		poolConfig := PoolConfig{
			Size:           workerCount,
			Priority:       priority,
			Queue:          d.queue,
			DLQ:            d.dlq,
			Provider:       d.provider,
			CircuitBreaker: d.circuitBreaker,
			RateLimiter:    d.rateLimiter,
			RetryManager:   d.retryManager,
			Logger:         d.logger,
			Metrics:        d.metrics,
			CancelChecker:  d.cancelChecker,
			HealthRecorder: d.healthRecorder,
			WorkersPerPriority: map[domain.Priority]int{
				priority: workerCount,
			},
		}

		pool := NewPool(poolConfig)
		d.pools[priority] = pool

		if d.logger != nil {
			d.logger.Debug(d.ctx, fmt.Sprintf("Starting pool for priority %s with %d workers", priority, workerCount), map[string]interface{}{
				"priority":     priority,
				"worker_count": workerCount,
			})
		}

		// Start pool
		if err := pool.Start(d.ctx); err != nil {
			if d.logger != nil {
				d.logger.Error(d.ctx, "Failed to start pool", err, map[string]interface{}{
					"priority": priority,
				})
			}
			// Stop already started pools
			d.stopPools()
			d.running = false
			return fmt.Errorf("failed to start pool for priority %s: %w", priority, err)
		}
	}

	if d.logger != nil {
		d.logger.Info(d.ctx, "Dispatcher started successfully", map[string]interface{}{
			"total_pools": len(d.pools),
		})
	}

	return nil

}

// Stop gracefully shuts down all worker pools
func (d *Dispatcher) Stop() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.running {
		return nil
	}

	if d.logger != nil {
		d.logger.Info(d.ctx, "Stopping dispatcher", map[string]interface{}{
			"active_pools": len(d.pools),
		})
	}

	d.running = false

	// Cancel context to signal all pools to stop
	if d.cancel != nil {
		d.cancel()
	}

	// Stop all pools
	d.stopPools()

	if d.logger != nil {
		d.logger.Info(d.ctx, "Dispatcher stopped", nil)
	}

	return nil
}

// stopPools stops all pools (internal helper, assumes lock is held)
func (d *Dispatcher) stopPools() {
	var wg sync.WaitGroup
	for priority, pool := range d.pools {
		wg.Add(1)
		go func(p domain.Priority, pl *Pool) {
			defer wg.Done()
			if d.logger != nil {
				d.logger.Debug(d.ctx, fmt.Sprintf("Stopping pool for priority %s", p), map[string]interface{}{
					"priority": p,
				})
			}
			pl.Stop()
		}(priority, pool)
	}
	wg.Wait()
}

// Stats returns aggregate statistics from all worker pools
func (d *Dispatcher) Stats() DispatcherStats {
	d.mu.RLock()
	defer d.mu.RUnlock()

	stats := DispatcherStats{
		ActivePools:   len(d.pools),
		HighWorkers:   d.config.HighPriorityWorkers,
		MediumWorkers: d.config.MediumPriorityWorkers,
		LowWorkers:    d.config.LowPriorityWorkers,
	}

	stats.TotalWorkers = stats.HighWorkers + stats.MediumWorkers + stats.LowWorkers

	return stats
}

// IsRunning returns whether the dispatcher is currently running
func (d *Dispatcher) IsRunning() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.running
}
