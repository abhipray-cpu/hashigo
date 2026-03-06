// pkg/hashigo/hashigo.go
package hashigo

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/bootstrap"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/inbound"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Hashigo is the main entry point for the notification service.
// It provides a simple, fluent API for sending notifications across multiple channels.
type Hashigo struct {
	service     inbound.NotificationService
	dispatchers []bootstrap.Stoppable
	dlqWorker   bootstrap.Stoppable // may be nil
	queue       outbound.Queue      // held for graceful drain

	// Optional components
	logger         outbound.Logger
	metrics        outbound.Metrics
	circuitBreaker outbound.CircuitBreaker
	rateLimiter    outbound.RateLimiter
	retryManager   outbound.RetryManager
	dlq            outbound.DLQ

	mu     sync.RWMutex
	closed bool
}

// New creates a new Hashigo instance with the given options.
func New(opts ...Option) (*Hashigo, error) {
	config := &Config{}

	// Apply options
	for _, opt := range opts {
		opt(config)
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Translate WorkerCounts to bootstrap type
	var bwc *bootstrap.WorkerCounts
	if config.WorkerCounts != nil {
		bwc = &bootstrap.WorkerCounts{
			High:   config.WorkerCounts.High,
			Medium: config.WorkerCounts.Medium,
			Low:    config.WorkerCounts.Low,
		}
	}

	// Translate DLQRetryConfig to bootstrap type
	var bdlq *bootstrap.DLQRetryConfig
	if config.DLQRetry != nil {
		bdlq = &bootstrap.DLQRetryConfig{
			Enabled:      config.DLQRetry.Enabled,
			PollInterval: config.DLQRetry.PollInterval,
			MaxRetries:   config.DLQRetry.MaxRetries,
			RetryDelay:   config.DLQRetry.RetryDelay,
		}
	}

	result, err := bootstrap.Build(bootstrap.Params{
		Queue:          config.Queue,
		Providers:      config.Providers,
		Pipeline:       config.Pipeline,
		Logger:         config.Logger,
		Metrics:        config.Metrics,
		CircuitBreaker: config.CircuitBreaker,
		RateLimiter:    config.RateLimiter,
		RetryManager:   config.RetryManager,
		DLQ:            config.DLQ,
		WorkerCounts:   bwc,
		DLQRetry:       bdlq,
	})
	if err != nil {
		return nil, err
	}

	return &Hashigo{
		service:        result.Service,
		dispatchers:    result.Dispatchers,
		dlqWorker:      result.DLQWorker,
		queue:          config.Queue,
		logger:         config.Logger,
		metrics:        config.Metrics,
		circuitBreaker: config.CircuitBreaker,
		rateLimiter:    config.RateLimiter,
		retryManager:   config.RetryManager,
		dlq:            config.DLQ,
	}, nil
}

// Send sends a notification asynchronously.
// The notification is validated, queued, and processed by workers.
// Returns the notification ID for tracking.
func (h *Hashigo) Send(ctx context.Context, notification *domain.Notification) (string, error) {
	// Guard against nil context - use Background as fallback
	if ctx == nil {
		ctx = context.Background()
	}

	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return "", fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.Send(ctx, notification)
}

// SendSync sends a notification synchronously.
// This blocks until the notification is sent or fails.
// Use with caution - prefer Send() for better performance.
func (h *Hashigo) SendSync(ctx context.Context, notification *domain.Notification) error {
	// Guard against nil context - use Background as fallback
	if ctx == nil {
		ctx = context.Background()
	}

	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.SendSync(ctx, notification)
}

// SendBatch sends multiple notifications asynchronously.
// All notifications are validated and queued together.
// Returns a batchID for tracking the entire batch.
func (h *Hashigo) SendBatch(ctx context.Context, notifications []*domain.Notification) (string, error) {
	// Guard against nil context - use Background as fallback
	if ctx == nil {
		ctx = context.Background()
	}

	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return "", fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.SendBatch(ctx, notifications)
}

// GetStatus retrieves the current status of a notification by ID.
func (h *Hashigo) GetStatus(ctx context.Context, notificationID string) (inbound.NotificationStatus, error) {
	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return inbound.NotificationStatus{}, fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.GetStatus(ctx, notificationID)
}

// GetBatchStatus retrieves the status of all notifications in a batch.
func (h *Hashigo) GetBatchStatus(ctx context.Context, batchID string) (*inbound.BatchStatus, error) {
	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return nil, fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.GetBatchStatus(ctx, batchID)
}

// Cancel attempts to cancel a pending notification.
// Returns an error if the notification is already sent.
func (h *Hashigo) Cancel(ctx context.Context, notificationID string) error {
	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.Cancel(ctx, notificationID)
}

// Retry retries a failed notification.
// The notification is moved from DLQ back to the queue.
func (h *Hashigo) Retry(ctx context.Context, notificationID string) error {
	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.Retry(ctx, notificationID)
}

// Stats returns current service statistics.
func (h *Hashigo) Stats(ctx context.Context) (*inbound.ServiceStats, error) {
	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return nil, fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.Stats(ctx)
}

// Health returns the health status of the service and all providers.
func (h *Hashigo) Health(ctx context.Context) (*inbound.HealthStatus, error) {
	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return nil, fmt.Errorf("hashigo instance is closed")
	}
	h.mu.RUnlock()

	return h.service.Health(ctx)
}

// Close gracefully shuts down the Hashigo instance.
// It first drains in-flight notifications from the queue (respecting ctx
// deadline), then stops workers and closes the underlying service.
func (h *Hashigo) Close(ctx context.Context) error {
	// Guard against nil context -  use Background as fallback
	if ctx == nil {
		ctx = context.Background()
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return fmt.Errorf("hashigo instance is already closed")
	}

	h.closed = true

	// 1. Stop accepting new work (already done by setting h.closed = true above).

	// 2. Drain: wait for queues to empty before stopping workers.
	h.drainQueues(ctx)

	// 3. Stop DLQ retry worker if running.
	if h.dlqWorker != nil {
		if err := h.dlqWorker.Stop(); err != nil {
			if h.logger != nil {
				h.logger.Error(ctx, "failed to stop DLQ retry worker", err, map[string]interface{}{})
			}
		}
	}

	// 4. Stop all dispatchers (and their worker goroutines).
	for _, dispatcher := range h.dispatchers {
		if err := dispatcher.Stop(); err != nil && h.logger != nil {
			h.logger.Error(ctx, "failed to stop dispatcher", err, map[string]interface{}{})
		}
	}

	// 5. Close the underlying service.
	if err := h.service.Close(ctx); err != nil {
		return fmt.Errorf("failed to close service: %w", err)
	}

	return nil
}

// drainQueues polls the queue length every 500 ms until all priority queues
// are empty or the context deadline is exceeded. It holds h.mu so callers
// must already hold it (or it is safe to acquire it here — here we call it
// from Close which already holds h.mu, so we use the queue directly without
// re-locking).
func (h *Hashigo) drainQueues(ctx context.Context) {
	if h.queue == nil {
		return
	}

	priorities := []domain.Priority{
		domain.PriorityHigh,
		domain.PriorityMedium,
		domain.PriorityLow,
	}

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			total := 0
			for _, p := range priorities {
				n, err := h.queue.Len(ctx, p)
				if err == nil {
					total += n
				}
				if sq, ok := h.queue.(outbound.ScopedQueue); ok {
					sn, err := sq.LenScoped(ctx, p)
					if err == nil {
						total += sn
					}
				}
			}
			if total == 0 {
				return
			}
		}
	}
}

// Registry returns the provider registry for advanced usage.
// Deprecated: Registry exposes internal types and will be removed in a future release.
// Use the provider registration options (WithProvider, WithProviders) instead.

// Logger returns the configured logger (if any).
func (h *Hashigo) Logger() outbound.Logger {
	return h.logger
}

// Metrics returns the configured metrics collector (if any).
func (h *Hashigo) Metrics() outbound.Metrics {
	return h.metrics
}

// CircuitBreaker returns the configured circuit breaker (if any).
func (h *Hashigo) CircuitBreaker() outbound.CircuitBreaker {
	return h.circuitBreaker
}

// RateLimiter returns the configured rate limiter (if any).
func (h *Hashigo) RateLimiter() outbound.RateLimiter {
	return h.rateLimiter
}

// DLQ returns the configured dead letter queue (if any).
func (h *Hashigo) DLQ() outbound.DLQ {
	return h.dlq
}

// validateConfig validates the Hashigo configuration.
func validateConfig(config *Config) error {
	if config.Queue == nil {
		return fmt.Errorf("queue is required")
	}

	if len(config.Providers) == 0 {
		return fmt.Errorf("at least one provider must be registered")
	}

	return nil
}

// RetryManager returns the configured retry manager (if any).
func (h *Hashigo) RetryManager() outbound.RetryManager {
	return h.retryManager
}
