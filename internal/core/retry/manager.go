package retry

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// ManagerConfig holds configuration for the retry manager
type ManagerConfig struct {
	MaxAttempts int           // maximum number of retry attempts
	BaseDelay   time.Duration // initial delay for the exponential backoff
	MaxDelay    time.Duration // maximum delay cap for the backoff
	Multiplier  float64       // Backoff multiplier
	Jitter      float64       // Backoff jitter factor
}

// Manager orchestrates retry attempts with backoff, classification, and DLQ integration
type Manager struct {
	maxAttempts int
	backoff     BackoffStrategy
	dlq         outbound.DLQ
	logger      outbound.Logger
	metrics     outbound.Metrics
}

// NewManager creates a new retry manager with the given configuration
func NewManager(
	config ManagerConfig,
	dlq outbound.DLQ,
	logger outbound.Logger,
	metrics outbound.Metrics,
) *Manager {
	// Set defaults if not provided
	if config.MaxAttempts == 0 {
		config.MaxAttempts = 5
	}
	if config.BaseDelay == 0 {
		config.BaseDelay = 2 * time.Second
	}
	if config.MaxDelay == 0 {
		config.MaxDelay = 60 * time.Second
	}
	if config.Multiplier == 0 {
		config.Multiplier = 2.0
	}
	if config.Jitter == 0 {
		config.Jitter = 0.1
	}

	// Create backoff strategy
	backoffConfig := BackoffConfig{
		BaseDelay:  config.BaseDelay,
		MaxDelay:   config.MaxDelay,
		Multiplier: config.Multiplier,
		Jitter:     config.Jitter,
	}

	return &Manager{
		maxAttempts: config.MaxAttempts,
		backoff:     NewExponentialBackoffWithConfig(backoffConfig),
		dlq:         dlq,
		logger:      logger,
		metrics:     metrics,
	}
}

// ShouldRetry determines if a notification should be retried based on the error
func (m *Manager) ShouldRetry(
	ctx context.Context,
	notification *domain.Notification,
	err error,
	currentAttempt int,
) outbound.RetryDecision {
	// Classify the error
	classification := Classify(err)

	if m.logger != nil {
		m.logger.Debug(ctx, "Classifying error for retry decision", map[string]interface{}{
			"notification_id": notification.ID,
			"attempt":         currentAttempt,
			"error_category":  classification.Category,
			"retryable":       classification.Retryable,
		})
	}

	// Check if max attempts exceeded
	if currentAttempt >= m.maxAttempts {
		if m.logger != nil {
			m.logger.Error(ctx, "Max retry attempts exceeded", err, map[string]interface{}{
				"notification_id": notification.ID,
				"max_attempts":    m.maxAttempts,
				"current_attempt": currentAttempt,
			})
		}

		// Send to DLQ
		m.sendToDLQ(ctx, notification, err, "max attempts exceeded")

		if m.metrics != nil {
			m.metrics.IncrementCounter(ctx, "retry.exhausted", map[string]string{
				"notification_id": notification.ID,
				"priority":        strconv.Itoa(int(notification.Priority)),
			})
		}

		return outbound.RetryDecision{
			ShouldRetry:   false,
			ErrorCategory: int(classification.Category),
			Reason:        fmt.Sprintf("max attempts (%d) exceeded", m.maxAttempts),
		}
	}

	// Check if error is retryable
	if !classification.Retryable {
		if m.logger != nil {
			m.logger.Error(ctx, "Permanent error - sending to DLQ", err, map[string]interface{}{
				"notification_id": notification.ID,
				"error_category":  classification.Category,
				"reason":          classification.Reason,
			})
		}

		// Send to DLQ
		m.sendToDLQ(ctx, notification, err, classification.Reason)

		if m.metrics != nil {
			m.metrics.IncrementCounter(ctx, "retry.permanent_error", map[string]string{
				"notification_id": notification.ID,
				"priority":        strconv.Itoa(int(notification.Priority)),
				"category":        fmt.Sprintf("%d", classification.Category),
			})
		}

		return outbound.RetryDecision{
			ShouldRetry:   false,
			ErrorCategory: int(classification.Category),
			Reason:        classification.Reason,
		}
	}

	// Calculate retry delay
	retryAfter := classification.RetryAfter
	if retryAfter == 0 {
		// Use exponential backoff
		retryAfter = m.backoff.NextDelay(currentAttempt)
	}

	if m.metrics != nil {
		m.metrics.IncrementCounter(ctx, "retry.scheduled", map[string]string{
			"notification_id": notification.ID,
			"priority":        strconv.Itoa(int(notification.Priority)),
			"category":        fmt.Sprintf("%d", classification.Category),
		})
	}

	return outbound.RetryDecision{
		ShouldRetry:   true,
		NextAttempt:   currentAttempt,
		RetryAfter:    retryAfter,
		ErrorCategory: int(classification.Category),
		Reason:        classification.Reason,
	}
}

// ExecuteWithRetry executes an operation with automatic retry logic
func (m *Manager) ExecuteWithRetry(
	ctx context.Context,
	notification *domain.Notification,
	operation func(context.Context) error,
) error {
	startTime := time.Now()

	if m.logger != nil {
		m.logger.Info(ctx, "Starting retry execution", map[string]interface{}{
			"notification_id": notification.ID,
			"max_attempts":    m.maxAttempts,
		})
	}

	var lastErr error

	for attempt := 1; attempt <= m.maxAttempts; attempt++ {
		// Check context cancellation
		select {
		case <-ctx.Done():
			if m.logger != nil {
				m.logger.Warn(ctx, "Context cancelled during retry", map[string]interface{}{
					"notification_id": notification.ID,
					"attempt":         attempt,
					"error":           ctx.Err().Error(),
				})
			}
			if m.metrics != nil {
				m.metrics.IncrementCounter(ctx, "retry.cancelled", map[string]string{
					"notification_id": notification.ID,
				})
			}
			return ctx.Err()
		default:
		}

		// Execute the operation
		if m.logger != nil {
			m.logger.Debug(ctx, fmt.Sprintf("Executing attempt %d", attempt), map[string]interface{}{
				"notification_id": notification.ID,
				"attempt":         attempt,
			})
		}

		err := operation(ctx)

		if err == nil {
			// Success!
			duration := time.Since(startTime)
			if m.logger != nil {
				m.logger.Info(ctx, "Operation succeeded", map[string]interface{}{
					"notification_id": notification.ID,
					"attempt":         attempt,
					"duration_ms":     duration.Milliseconds(),
				})
			}

			if m.metrics != nil {
				m.metrics.IncrementCounter(ctx, "retry.success", map[string]string{
					"notification_id": notification.ID,
					"attempt":         fmt.Sprintf("%d", attempt),
				})
				m.metrics.RecordDuration(ctx, "retry.duration", duration, map[string]string{
					"notification_id": notification.ID,
					"success":         "true",
				})
			}

			return nil
		}

		lastErr = err

		// Record the attempt
		m.RecordAttempt(ctx, notification, err, attempt)

		// Decide if we should retry
		decision := m.ShouldRetry(ctx, notification, err, attempt)

		if !decision.ShouldRetry {
			// Permanent error or max attempts exceeded
			duration := time.Since(startTime)

			if m.logger != nil {
				m.logger.Error(ctx, "Retry execution failed permanently", err, map[string]interface{}{
					"notification_id": notification.ID,
					"attempt":         attempt,
					"reason":          decision.Reason,
					"duration_ms":     duration.Milliseconds(),
				})
			}

			if m.metrics != nil {
				m.metrics.RecordDuration(ctx, "retry.duration", duration, map[string]string{
					"notification_id": notification.ID,
					"success":         "false",
				})
			}

			return err
		}

		// Wait before next attempt (if not the last attempt)
		if attempt < m.maxAttempts {
			if m.logger != nil {
				m.logger.Warn(ctx, fmt.Sprintf("Attempt %d failed, retrying after %v", attempt, decision.RetryAfter), map[string]interface{}{
					"notification_id": notification.ID,
					"attempt":         attempt,
					"retry_after":     decision.RetryAfter.String(),
					"error_category":  decision.ErrorCategory,
					"error":           err.Error(),
				})
			}

			// Sleep with context awareness
			timer := time.NewTimer(decision.RetryAfter)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
				// Continue to next attempt
			}
		}
	}

	// All attempts exhausted
	duration := time.Since(startTime)

	if m.logger != nil {
		m.logger.Error(ctx, "All retry attempts exhausted", lastErr, map[string]interface{}{
			"notification_id": notification.ID,
			"max_attempts":    m.maxAttempts,
			"duration_ms":     duration.Milliseconds(),
		})
	}

	if m.metrics != nil {
		m.metrics.IncrementCounter(ctx, "retry.exhausted", map[string]string{
			"notification_id": notification.ID,
		})
		m.metrics.RecordDuration(ctx, "retry.duration", duration, map[string]string{
			"notification_id": notification.ID,
			"success":         "false",
		})
	}

	// Send to DLQ
	m.sendToDLQ(ctx, notification, lastErr, "all attempts exhausted")

	return lastErr
}

// RecordAttempt records metrics and logs for a retry attempt
func (m *Manager) RecordAttempt(
	ctx context.Context,
	notification *domain.Notification,
	err error,
	attempt int,
) {
	if m.metrics == nil {
		return
	}
	classification := Classify(err)

	m.metrics.IncrementCounter(ctx, "retry.attempt", map[string]string{
		"notification_id": notification.ID,
		"priority":        strconv.Itoa(int(notification.Priority)),
		"attempt":         fmt.Sprintf("%d", attempt),
	})

	m.metrics.IncrementCounter(ctx, fmt.Sprintf("retry.attempt.%s", categoryToString(classification.Category)), map[string]string{
		"notification_id": notification.ID,
		"priority":        strconv.Itoa(int(notification.Priority)),
	})
}

// CalculateDelay calculates the retry delay for a given attempt and error category
func (m *Manager) CalculateDelay(attempt int, category ErrorCategory) time.Duration {
	return m.backoff.NextDelay(attempt)
}

// sendToDLQ sends a notification to the dead letter queue.
// No-op if dlq is nil (DLQ not configured).
func (m *Manager) sendToDLQ(
	ctx context.Context,
	notification *domain.Notification,
	err error,
	reason string,
) {
	if m.dlq == nil {
		return
	}
	dlqErr := m.dlq.Add(ctx, notification, reason)
	if dlqErr != nil {
		if m.logger != nil {
			m.logger.Error(ctx, "Failed to enqueue to DLQ", dlqErr, map[string]interface{}{
				"notification_id": notification.ID,
				"original_error":  err.Error(),
				"reason":          reason,
			})
		}
		if m.metrics != nil {
			m.metrics.IncrementCounter(ctx, "retry.dlq.error", map[string]string{
				"notification_id": notification.ID,
			})
		}
	} else {
		if m.metrics != nil {
			m.metrics.IncrementCounter(ctx, "retry.dlq.enqueued", map[string]string{
				"notification_id": notification.ID,
				"reason":          reason,
			})
		}
	}
}

// categoryToString converts ErrorCategory to string for metrics
func categoryToString(category ErrorCategory) string {
	switch category {
	case ErrorCategoryTransient:
		return "transient"
	case ErrorCategoryPermanent:
		return "permanent"
	case ErrorCategoryRateLimit:
		return "rate_limit"
	case ErrorCategoryTimeout:
		return "timeout"
	default:
		return "unknown"
	}
}
