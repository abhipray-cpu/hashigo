package worker

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// PoolConfig defines configuration for the worker pool
type PoolConfig struct {
	Size           int
	Priority       domain.Priority
	Queue          outbound.Queue
	DLQ            outbound.DLQ
	Provider       outbound.Provider
	CircuitBreaker outbound.CircuitBreaker
	RateLimiter    outbound.RateLimiter
	RetryManager   outbound.RetryManager
	Logger         outbound.Logger
	Metrics        outbound.Metrics
	CancelChecker  CancelChecker
	HealthRecorder HealthRecorder
	// Legacy field for backward compatibility
	WorkersPerPriority map[domain.Priority]int
}

// Pool manages multiple workers across different priority levels
type Pool struct {
	size           int
	priority       domain.Priority
	config         *PoolConfig
	queue          outbound.Queue
	dlq            outbound.DLQ
	provider       outbound.Provider
	circuitBreaker outbound.CircuitBreaker
	rateLimiter    outbound.RateLimiter
	retryManager   outbound.RetryManager
	logger         outbound.Logger
	metrics        outbound.Metrics
	cancelChecker  CancelChecker
	healthRecorder HealthRecorder

	workers []*Worker
	cancel  context.CancelFunc
	wg      sync.WaitGroup

	mu      sync.Mutex
	running bool
}

// NewPool creates a new worker pool
func NewPool(config PoolConfig) *Pool {
	// Support legacy config or new config
	cfg := &config

	return &Pool{
		size:           config.Size,
		priority:       config.Priority,
		config:         cfg,
		queue:          config.Queue,
		dlq:            config.DLQ,
		provider:       config.Provider,
		circuitBreaker: config.CircuitBreaker,
		rateLimiter:    config.RateLimiter,
		retryManager:   config.RetryManager,
		logger:         config.Logger,
		metrics:        config.Metrics,
		cancelChecker:  config.CancelChecker,
		healthRecorder: config.HealthRecorder,
		workers:        make([]*Worker, 0),
	}
}

// Start initializes and starts all workers in the pool
func (p *Pool) Start(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return errors.New("worker pool already running")
	}

	p.running = true

	// Create cancellable context
	ctx, p.cancel = context.WithCancel(ctx)

	// Log pool startup
	if p.logger != nil {
		p.logger.Info(ctx, "Starting worker pool", map[string]interface{}{
			"priorities": len(p.config.WorkersPerPriority),
		})
	}

	// Create workers for each priority level
	workerID := 0
	for priority, count := range p.config.WorkersPerPriority {
		for i := 0; i < count; i++ {
			workerID++
			worker := NewWorker(WorkerConfig{
				ID:             workerID,
				Priority:       priority,
				Queue:          p.queue,
				DLQ:            p.dlq,
				Provider:       p.provider,
				CircuitBreaker: p.circuitBreaker,
				RateLimiter:    p.rateLimiter,
				RetryManager:   p.retryManager,
				Logger:         p.logger,
				Metrics:        p.metrics,
				CancelChecker:  p.cancelChecker,
				HealthRecorder: p.healthRecorder,
			})
			p.workers = append(p.workers, worker)

			if p.logger != nil {
				p.logger.Debug(ctx, fmt.Sprintf("Starting worker %d for priority %s", workerID, priority), map[string]interface{}{
					"worker_id": workerID,
					"priority":  priority,
				})
			}

			// Start worker in goroutine
			p.wg.Add(1)
			go func(w *Worker) {
				defer p.wg.Done()
				w.Start(ctx)
			}(worker)
		}
	}

	return nil
}

// Stop gracefully shuts down all workers
func (p *Pool) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.running {
		return
	}

	p.running = false

	// Cancel context to signal workers to stop
	if p.cancel != nil {
		p.cancel()
	}

	// Wait for all workers to finish
	p.wg.Wait()

	// Clear workers
	p.workers = nil
}
