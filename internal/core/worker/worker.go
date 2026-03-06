package worker

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// CancelChecker reports whether a notification has been cancelled.
type CancelChecker interface {
	IsCancelled(id string) bool
}

// HealthRecorder records provider health events.
type HealthRecorder interface {
	RecordSuccess(provider outbound.Provider)
	RecordFailure(provider outbound.Provider, err error)
}

// WorkerConfig holds configuration for a worker.
type WorkerConfig struct {
	ID             int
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
}

// Worker represents a single worker goroutine that processes notifications.
type Worker struct {
	id             int
	priority       domain.Priority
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
}

// NewWorker creates a new worker instance
func NewWorker(config WorkerConfig) *Worker {
	return &Worker{
		id:             config.ID,
		priority:       config.Priority,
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
	}
}

// Start begins the worker's processing loop.
func (w *Worker) Start(ctx context.Context) {
	if w.logger != nil {
		w.logger.Info(ctx, "worker_started", map[string]interface{}{
			"worker_id": w.id,
			"priority":  w.priority,
			"provider":  w.provider.Name(),
		})
	}

	defer func() {
		if w.logger != nil {
			w.logger.Info(ctx, "worker_stopped", map[string]interface{}{
				"worker_id": w.id,
				"priority":  w.priority,
			})
		}
	}()

	for {
		// Exit immediately if context is already cancelled.
		if ctx.Err() != nil {
			return
		}

		// Use provider-scoped blocking dequeue when available so this worker
		// only processes notifications destined for its own provider.
		var notification *domain.Notification
		var err error
		if sq, ok := w.queue.(outbound.ScopedQueue); ok {
			notification, err = sq.DequeueScopedBlocking(ctx, w.provider.Name(), w.priority)
		} else {
			notification, err = w.queue.DequeueBlocking(ctx, w.priority)
		}
		if err != nil {
			if ctx.Err() != nil {
				// Context cancelled — clean shutdown
				if w.logger != nil {
					w.logger.Debug(ctx, "worker_context_canceled", map[string]interface{}{
						"worker_id": w.id,
					})
				}
				return
			}

			if w.logger != nil {
				w.logger.Error(ctx, "worker_dequeue_error", err, map[string]interface{}{
					"worker_id": w.id,
					"priority":  w.priority.String(),
					"error":     err.Error(),
				})
			}
			if w.metrics != nil {
				w.metrics.IncrementCounter(ctx, "worker_dequeue_error", map[string]string{
					"worker_id": strconv.Itoa(w.id),
					"priority":  w.priority.String(),
				})
			}
			// Brief backoff on unexpected errors before retrying
			time.Sleep(100 * time.Millisecond)
			continue
		}

		if notification != nil {
			w.processNotification(ctx, notification)
		}
	}
}

// processNotification sends the notification via the provider
func (w *Worker) processNotification(ctx context.Context, notification *domain.Notification) {
	startTime := time.Now()

	// Check if notification has been cancelled.
	if w.cancelChecker != nil && w.cancelChecker.IsCancelled(notification.ID) {
		if w.logger != nil {
			w.logger.Info(ctx, "worker_notification_cancelled", map[string]interface{}{
				"worker_id":       w.id,
				"notification_id": notification.ID,
			})
		}
		if w.metrics != nil {
			w.metrics.IncrementCounter(ctx, "worker_notification_cancelled", map[string]string{
				"worker_id": strconv.Itoa(w.id),
				"priority":  w.priority.String(),
			})
		}
		return
	}

	// Check if notification is not yet ready (deferred retry via NotBefore).
	// Re-enqueue into the scoped partition so the correct workers pick it up.
	// Sleep briefly before re-enqueuing to avoid a CPU-burning spin loop while
	// the NotBefore timestamp is still in the future.
	if !notification.NotBefore.IsZero() && time.Now().Before(notification.NotBefore) {
		// Throttle the spin loop with a short sleep, capped well below
		// any expected context timeout. If the context is already done we
		// still re-enqueue so the notification is not lost.
		const spinThrottle = 50 * time.Millisecond
		select {
		case <-ctx.Done():
			// Context cancelled — re-enqueue using background context so the
			// notification survives for the next consumer.
			_ = w.reEnqueue(context.Background(), notification)
			return
		case <-time.After(spinThrottle):
		}
		_ = w.reEnqueue(ctx, notification)
		return
	}

	// Check if notification has expired
	if notification.IsExpired() {
		if w.logger != nil {
			w.logger.Warn(ctx, "worker_notification_expired", map[string]interface{}{
				"worker_id":       w.id,
				"notification_id": notification.ID,
				"expires_at":      notification.ExpiresAt,
				"priority":        w.priority.String(),
			})
		}

		if w.metrics != nil {
			w.metrics.IncrementCounter(ctx, "worker_notification_expired", map[string]string{
				"worker_id": strconv.Itoa(w.id),
				"channel":   notification.Channel.String(),
				"priority":  w.priority.String(),
			})
		}

		// Send to DLQ if configured (expired notifications)
		if w.dlq != nil {
			if err := w.dlq.Add(ctx, notification, "notification expired"); err != nil {
				if w.logger != nil {
					w.logger.Error(ctx, "worker_dlq_add_error", err, map[string]interface{}{
						"worker_id":       w.id,
						"notification_id": notification.ID,
						"reason":          "notification expired",
					})
				}
			}
		}

		return // Discard expired notification
	}

	if w.logger != nil {
		w.logger.Debug(ctx, "worker_processing_notification", map[string]interface{}{
			"worker_id":    w.id,
			"notification": notification.ID,
			"channel":      notification.Channel.String(),
			"priority":     w.priority.String(),
		})
	}

	var err error

	// Check if rate limiter is configured
	if w.rateLimiter != nil {
		// Wait for rate limiter to allow the request
		// Use provider name as the key to rate limit per provider
		err = w.rateLimiter.Wait(ctx, w.provider.Name())
		if err != nil {
			// Context cancelled or rate limiter error
			if w.logger != nil {
				w.logger.Warn(ctx, "worker_rate_limiter_error", map[string]interface{}{
					"worker_id":       w.id,
					"notification_id": notification.ID,
					"provider":        w.provider.Name(),
					"error":           err.Error(),
				})
			}

			if w.metrics != nil {
				w.metrics.IncrementCounter(ctx, "worker_rate_limiter_error", map[string]string{
					"worker_id": strconv.Itoa(w.id),
					"provider":  w.provider.Name(),
					"priority":  w.priority.String(),
				})
			}

			// Re-enqueue notification for retry (scoped so the right worker picks it up)
			if enqErr := w.reEnqueue(ctx, notification); enqErr != nil {
				if w.logger != nil {
					w.logger.Error(ctx, "worker_re_enqueue_error", enqErr, map[string]interface{}{
						"worker_id":       w.id,
						"notification_id": notification.ID,
						"provider":        w.provider.Name(),
					})
				}
			}

			return
		}

		// Rate limiter allowed the request, record metric
		if w.metrics != nil {
			w.metrics.IncrementCounter(ctx, "worker_rate_limiter_allowed", map[string]string{
				"worker_id": strconv.Itoa(w.id),
				"provider":  w.provider.Name(),
				"priority":  w.priority.String(),
			})
		}
	}

	// Check if circuit breaker is configured
	if w.circuitBreaker != nil {
		// Execute send with circuit breaker protection
		err = w.circuitBreaker.Call(ctx, w.provider.Name(), func() error {
			return w.provider.Send(ctx, notification)
		})

		// Check if circuit breaker rejected the request
		if err != nil && errors.Is(err, outbound.ErrCircuitOpen) {
			if w.logger != nil {
				w.logger.Warn(ctx, "worker_circuit_breaker_open", map[string]interface{}{
					"worker_id":       w.id,
					"notification_id": notification.ID,
					"provider":        w.provider.Name(),
				})
			}

			if w.metrics != nil {
				w.metrics.IncrementCounter(ctx, "worker_circuit_breaker_rejected", map[string]string{
					"worker_id": strconv.Itoa(w.id),
					"provider":  w.provider.Name(),
					"priority":  w.priority.String(),
				})
			}

			// Circuit breaker rejection - send to DLQ directly (no retry)
			if w.dlq != nil {
				dlqErr := w.dlq.Add(ctx, notification, "circuit breaker open")
				if dlqErr != nil {
					if w.logger != nil {
						w.logger.Error(ctx, "worker_dlq_add_error", dlqErr, map[string]interface{}{
							"worker_id":       w.id,
							"notification_id": notification.ID,
							"provider":        w.provider.Name(),
						})
					}
				} else {
					if w.metrics != nil {
						w.metrics.IncrementCounter(ctx, "worker_dlq_added", map[string]string{
							"worker_id": strconv.Itoa(w.id),
							"provider":  w.provider.Name(),
							"priority":  w.priority.String(),
							"reason":    "circuit_breaker_open",
						})
					}
				}
			}

			return
		}
	} else {
		// No circuit breaker, send directly
		err = w.provider.Send(ctx, notification)
	}

	duration := time.Since(startTime)

	// Record metrics
	if w.metrics != nil {
		w.metrics.RecordDuration(ctx, "worker_send_duration", duration, map[string]string{
			"worker_id": strconv.Itoa(w.id),
			"channel":   notification.Channel.String(),
			"provider":  w.provider.Name(),
		})
	}

	if err != nil {
		// Record provider failure for async health tracking.
		if w.healthRecorder != nil {
			w.healthRecorder.RecordFailure(w.provider, err)
		}

		if w.logger != nil {
			w.logger.Error(ctx, "worker_send_error", err, map[string]interface{}{
				"worker_id":       w.id,
				"notification_id": notification.ID,
				"provider":        w.provider.Name(),
				"error":           err.Error(),
			})
		}

		if w.metrics != nil {
			w.metrics.IncrementCounter(ctx, "worker_send_error", map[string]string{
				"worker_id": strconv.Itoa(w.id),
				"channel":   notification.Channel.String(),
				"provider":  w.provider.Name(),
			})
		}

		// Use retry manager if configured
		if w.retryManager != nil {
			// Increment retry count
			notification.RetryCount++

			// Check if we should retry
			decision := w.retryManager.ShouldRetry(ctx, notification, err, notification.RetryCount)

			if decision.ShouldRetry {
				if w.logger != nil {
					w.logger.Info(ctx, "worker_scheduling_retry", map[string]interface{}{
						"worker_id":       w.id,
						"notification_id": notification.ID,
						"provider":        w.provider.Name(),
						"retry_count":     notification.RetryCount,
						"retry_after_ms":  decision.RetryAfter.Milliseconds(),
					})
				}

				// Stamp NotBefore instead of blocking the worker goroutine.
				notification.NotBefore = time.Now().Add(decision.RetryAfter)

				// Re-enqueue for retry into the scoped partition.
				if enqErr := w.reEnqueue(ctx, notification); enqErr != nil {
					if w.logger != nil {
						w.logger.Error(ctx, "worker_retry_enqueue_error", enqErr, map[string]interface{}{
							"worker_id":       w.id,
							"notification_id": notification.ID,
							"provider":        w.provider.Name(),
						})
					}
				} else {
					if w.metrics != nil {
						w.metrics.IncrementCounter(ctx, "worker_retry_scheduled", map[string]string{
							"worker_id": strconv.Itoa(w.id),
							"provider":  w.provider.Name(),
							"priority":  w.priority.String(),
						})
					}
				}
			}
			// If decision.ShouldRetry is false, retry manager already sent to DLQ
		} else {
			// No retry manager - send directly to DLQ if configured
			if w.dlq != nil {
				dlqErr := w.dlq.Add(ctx, notification, err.Error())
				if dlqErr != nil {
					if w.logger != nil {
						w.logger.Error(ctx, "worker_dlq_add_error", dlqErr, map[string]interface{}{
							"worker_id":       w.id,
							"notification_id": notification.ID,
							"provider":        w.provider.Name(),
						})
					}
				} else {
					if w.metrics != nil {
						w.metrics.IncrementCounter(ctx, "worker_dlq_added", map[string]string{
							"worker_id": strconv.Itoa(w.id),
							"provider":  w.provider.Name(),
							"priority":  w.priority.String(),
							"reason":    "send_failed",
						})
					}
				}
			}
		}

		return
	}

	// Success
	// Record provider success for async health tracking.
	if w.healthRecorder != nil {
		w.healthRecorder.RecordSuccess(w.provider)
	}

	if w.logger != nil {
		w.logger.Debug(ctx, "worker_send_success", map[string]interface{}{
			"worker_id":       w.id,
			"notification_id": notification.ID,
			"provider":        w.provider.Name(),
			"duration_ms":     duration.Milliseconds(),
		})
	}

	if w.metrics != nil {
		w.metrics.IncrementCounter(ctx, "worker_send_success", map[string]string{
			"worker_id": strconv.Itoa(w.id),
			"channel":   notification.Channel.String(),
			"provider":  w.provider.Name(),
		})
	}
}

// reEnqueue places the notification back into the queue for deferred processing.
// It uses the provider-scoped partition when available so that only workers
// belonging to this provider's dispatcher will pick it up again. This prevents
// re-queued notifications from being lost in the global (unscoped) buffer that
// scoped workers never dequeue from.
func (w *Worker) reEnqueue(ctx context.Context, notification *domain.Notification) error {
	if sq, ok := w.queue.(outbound.ScopedQueue); ok {
		return sq.EnqueueScoped(ctx, w.provider.Name(), w.priority, notification)
	}
	return w.queue.Enqueue(ctx, w.priority, notification)
}
