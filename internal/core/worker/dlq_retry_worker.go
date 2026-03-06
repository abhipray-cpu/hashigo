package worker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// DLQRetryWorker polls DLQ and retries eligible notifications
type DLQRetryWorker struct {
	dlq            outbound.DLQ
	router         ProviderRouter // Router to get provider instances
	circuitBreaker outbound.CircuitBreaker
	rateLimiter    outbound.RateLimiter
	logger         outbound.Logger
	metrics        outbound.Metrics

	pollInterval time.Duration // How often to check DLQ
	maxRetries   int           // Max DLQ retry attempts
	retryDelay   time.Duration // Delay between retries

	ctx     context.Context
	cancel  context.CancelFunc
	running bool
	mu      sync.RWMutex
	wg      sync.WaitGroup
}

// ProviderRouter interface for routing notifications to providers
type ProviderRouter interface {
	RouteWithContext(ctx context.Context, notification *domain.Notification) (outbound.Provider, error)
}

// DLQRetryConfig configuration for DLQ retry worker
type DLQRetryConfig struct {
	DLQ            outbound.DLQ
	Router         ProviderRouter // Changed from Queue to Router
	CircuitBreaker outbound.CircuitBreaker
	RateLimiter    outbound.RateLimiter
	Logger         outbound.Logger
	Metrics        outbound.Metrics
	PollInterval   time.Duration
	MaxRetries     int
	RetryDelay     time.Duration
}

// NewDLQRetryWorker creates a new DLQ retry worker
func NewDLQRetryWorker(config DLQRetryConfig) *DLQRetryWorker {
	// Set defaults
	pollInterval := config.PollInterval
	if pollInterval == 0 {
		pollInterval = 30 * time.Second
	}

	maxRetries := config.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}

	retryDelay := config.RetryDelay
	if retryDelay == 0 {
		retryDelay = 5 * time.Minute
	}

	return &DLQRetryWorker{
		dlq:            config.DLQ,
		router:         config.Router,
		circuitBreaker: config.CircuitBreaker,
		rateLimiter:    config.RateLimiter,
		logger:         config.Logger,
		metrics:        config.Metrics,
		pollInterval:   pollInterval,
		maxRetries:     maxRetries,
		retryDelay:     retryDelay,
		running:        false,
	}
}

// Start starts the DLQ retry worker
func (w *DLQRetryWorker) Start(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.running {
		return errors.New("DLQ retry worker already running")
	}

	w.ctx, w.cancel = context.WithCancel(ctx)
	w.running = true

	if w.logger != nil {
		w.logger.Debug(ctx, "DLQ retry worker started", map[string]interface{}{
			"poll_interval": w.pollInterval.String(),
			"max_retries":   w.maxRetries,
			"retry_delay":   w.retryDelay.String(),
		})
	}

	w.wg.Add(1)
	go w.pollLoop()

	return nil
}

// Stop stops the DLQ retry worker
func (w *DLQRetryWorker) Stop() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.running {
		return nil
	}

	if w.logger != nil {
		w.logger.Debug(w.ctx, "stopping DLQ retry worker", nil)
	}

	w.cancel()
	w.wg.Wait()
	w.running = false

	if w.logger != nil {
		w.logger.Debug(w.ctx, "DLQ retry worker stopped", nil)
	}

	return nil
}

// IsRunning returns whether the worker is running
func (w *DLQRetryWorker) IsRunning() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.running
}

// pollLoop is the main polling loop
func (w *DLQRetryWorker) pollLoop() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.processEligibleNotifications()
		}
	}
}

// processEligibleNotifications fetches and processes eligible notifications from DLQ
func (w *DLQRetryWorker) processEligibleNotifications() {
	ctx := w.ctx

	// Track poll
	if w.metrics != nil {
		w.metrics.IncrementCounter(ctx, "dlq_retry_worker.poll_count", nil)
	}

	// 1. List notifications from DLQ
	notifications, err := w.dlq.List(ctx, 100, 0) // Batch size: 100, offset: 0
	if err != nil {
		if w.logger != nil {
			w.logger.Error(ctx, "failed to list DLQ entries", err, nil)
		}
		if w.metrics != nil {
			w.metrics.IncrementCounter(ctx, "dlq_retry_worker.list_error", nil)
		}
		return
	}

	if w.logger != nil {
		w.logger.Debug(ctx, "processing DLQ batch", map[string]interface{}{
			"total": len(notifications),
		})
	}

	// 2. Filter eligible notifications
	eligible := w.filterEligible(notifications)

	if w.metrics != nil {
		w.metrics.RecordGauge(ctx, "dlq_retry_worker.eligible_count", float64(len(eligible)), nil)
	}

	if w.logger != nil {
		w.logger.Debug(ctx, "found eligible notifications", map[string]interface{}{
			"count": len(eligible),
		})
	}

	// 3. Process each eligible notification
	for _, notification := range eligible {
		w.processNotification(ctx, notification)
	}
}

// filterEligible filters notifications that are eligible for retry.
// Eligibility is determined by fields stored on the notification itself so
// that the decision survives process restarts and works across multiple instances.
func (w *DLQRetryWorker) filterEligible(notifications []*domain.Notification) []*domain.Notification {
	eligible := make([]*domain.Notification, 0)
	now := time.Now()

	for _, notification := range notifications {
		// Check if enough time has passed since the last DLQ retry.
		if notification.DLQLastRetryAt != nil && now.Sub(*notification.DLQLastRetryAt) < w.retryDelay {
			continue
		}

		// Check if max DLQ retries exceeded — leave in DLQ without retrying.
		if notification.DLQRetryCount >= w.maxRetries {
			if w.logger != nil {
				w.logger.Warn(w.ctx, "max DLQ retries exceeded", map[string]interface{}{
					"notification_id": notification.ID,
					"retries":         notification.DLQRetryCount,
				})
			}
			if w.metrics != nil {
				w.metrics.IncrementCounter(w.ctx, "dlq_retry_worker.max_retries_exceeded", map[string]string{
					"notification_id": notification.ID,
				})
			}
			continue
		}

		eligible = append(eligible, notification)
	}

	return eligible
}

// processNotification processes a single notification
func (w *DLQRetryWorker) processNotification(ctx context.Context, notification *domain.Notification) {
	// 1. Check if notification has expired
	if notification.IsExpired() {
		if w.logger != nil {
			w.logger.Warn(ctx, "notification expired, skipping", map[string]interface{}{
				"notification_id": notification.ID,
				"expires_at":      notification.ExpiresAt,
			})
		}
		if w.metrics != nil {
			w.metrics.IncrementCounter(ctx, "dlq_retry_worker.expired_skip", map[string]string{
				"notification_id": notification.ID,
			})
		}
		// Remove expired notification from DLQ
		if err := w.dlq.Remove(ctx, notification.ID); err != nil {
			if w.logger != nil {
				w.logger.Error(ctx, "failed to remove expired notification from DLQ", err, map[string]interface{}{
					"notification_id": notification.ID,
				})
			}
		}
		return
	}

	// 2. Get provider from router
	provider, err := w.router.RouteWithContext(ctx, notification)
	if err != nil {
		if w.logger != nil {
			w.logger.Error(ctx, "failed to route notification", err, map[string]interface{}{
				"notification_id": notification.ID,
			})
		}
		if w.metrics != nil {
			w.metrics.IncrementCounter(ctx, "dlq_retry_worker.route_failed", map[string]string{
				"notification_id": notification.ID,
			})
		}
		return
	}

	// 3. Check circuit breaker state for provider
	if w.circuitBreaker != nil {
		state := w.circuitBreaker.State(provider.Name())
		if state == outbound.CircuitOpen {
			if w.logger != nil {
				w.logger.Warn(ctx, "skipping due to open circuit", map[string]interface{}{
					"notification_id": notification.ID,
					"provider":        provider.Name(),
				})
			}
			if w.metrics != nil {
				w.metrics.IncrementCounter(ctx, "dlq_retry_worker.circuit_breaker_skip", map[string]string{
					"provider": provider.Name(),
				})
			}
			return
		}
	}

	// 4. Check rate limiter before sending
	if w.rateLimiter != nil {
		allowed, err := w.rateLimiter.Allow(ctx, provider.Name())
		if err != nil {
			if w.logger != nil {
				w.logger.Error(ctx, "rate limiter check failed", err, map[string]interface{}{
					"notification_id": notification.ID,
				})
			}
			return
		}

		if !allowed {
			if w.logger != nil {
				w.logger.Warn(ctx, "skipping due to rate limit", map[string]interface{}{
					"notification_id": notification.ID,
					"provider":        provider.Name(),
				})
			}
			if w.metrics != nil {
				w.metrics.IncrementCounter(ctx, "dlq_retry_worker.rate_limit_skip", map[string]string{
					"provider": provider.Name(),
				})
			}
			return
		}
	}

	// 5. Send directly to provider
	startTime := time.Now()
	err = provider.Send(ctx, notification)
	duration := time.Since(startTime)

	if err != nil {
		// Send failed - keep in DLQ
		if w.logger != nil {
			w.logger.Error(ctx, "failed to send notification from DLQ", err, map[string]interface{}{
				"notification_id": notification.ID,
				"provider":        provider.Name(),
				"duration_ms":     duration.Milliseconds(),
			})
		}
		if w.metrics != nil {
			w.metrics.IncrementCounter(ctx, "dlq_retry_worker.send_failed", map[string]string{
				"provider": provider.Name(),
			})
			w.metrics.RecordDuration(ctx, "dlq_retry_worker.send_duration", duration, map[string]string{
				"provider": provider.Name(),
				"status":   "failed",
			})
		}

		// Persist retry metadata on the notification so it survives restarts.
		now := time.Now()
		notification.DLQRetryCount++
		notification.DLQLastRetryAt = &now
		if updateErr := w.dlq.Update(ctx, notification); updateErr != nil {
			if w.logger != nil {
				w.logger.Error(ctx, "failed to persist DLQ retry metadata", updateErr, map[string]interface{}{
					"notification_id": notification.ID,
				})
			}
		}

		return
	}

	// 6. Send succeeded - remove from DLQ
	if err := w.dlq.Remove(ctx, notification.ID); err != nil {
		if w.logger != nil {
			w.logger.Error(ctx, "failed to remove from DLQ after successful send", err, map[string]interface{}{
				"notification_id": notification.ID,
			})
		}
		// Notification was sent successfully but still in DLQ
		// This is acceptable - it might be retried later but provider should handle deduplication
		return
	}

	if w.logger != nil {
		w.logger.Info(ctx, "successfully sent notification from DLQ", map[string]interface{}{
			"notification_id": notification.ID,
			"dlq_retry_count": notification.DLQRetryCount,
			"priority":        notification.Priority,
			"provider":        provider.Name(),
			"duration_ms":     duration.Milliseconds(),
		})
	}

	if w.metrics != nil {
		w.metrics.IncrementCounter(ctx, "dlq_retry_worker.send_success", map[string]string{
			"provider": provider.Name(),
			"priority": fmt.Sprintf("%d", notification.Priority),
		})
		w.metrics.RecordDuration(ctx, "dlq_retry_worker.send_duration", duration, map[string]string{
			"provider": provider.Name(),
			"status":   "success",
		})
	}
}
