package outbound

import (
	"context"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Metrics defines the interface for collecting and reporting metrics.
// Implementations can use Prometheus, StatsD, or custom metric systems.
type Metrics interface {
	// IncrementCounter increments a counter metric by 1.
	IncrementCounter(ctx context.Context, name string, labels map[string]string)

	// IncrementCounterBy increments a counter metric by the given value.
	IncrementCounterBy(ctx context.Context, name string, value float64, labels map[string]string)

	// RecordGauge records a gauge metric value.
	// Gauges represent values that can go up and down (e.g., queue size).
	RecordGauge(ctx context.Context, name string, value float64, labels map[string]string)

	// RecordHistogram records a histogram observation.
	// Histograms are used for distributions (e.g., request duration, response size).
	RecordHistogram(ctx context.Context, name string, value float64, labels map[string]string)

	// RecordDuration records a duration in milliseconds.
	// This is a convenience method for timing operations.
	RecordDuration(ctx context.Context, name string, duration time.Duration, labels map[string]string)

	// RecordNotificationSent records a successful notification send.
	RecordNotificationSent(ctx context.Context, notification *domain.Notification, duration time.Duration)

	// RecordNotificationFailed records a failed notification send.
	RecordNotificationFailed(ctx context.Context, notification *domain.Notification, err error, duration time.Duration)

	// RecordNotificationRetry records a notification retry attempt.
	RecordNotificationRetry(ctx context.Context, notification *domain.Notification, attemptNumber int)

	// RecordNotificationDead records a notification moved to DLQ.
	RecordNotificationDead(ctx context.Context, notification *domain.Notification, reason string)

	// RecordQueueSize records the current queue size for a priority.
	RecordQueueSize(ctx context.Context, priority domain.Priority, size int)

	// RecordDLQSize records the current DLQ size.
	RecordDLQSize(ctx context.Context, size int)

	// RecordProviderHealth records provider health check results.
	RecordProviderHealth(ctx context.Context, provider string, healthy bool)

	// RecordCircuitBreakerState records circuit breaker state changes.
	RecordCircuitBreakerState(ctx context.Context, name string, state string)

	// RecordRateLimitHit records when a rate limit is hit.
	RecordRateLimitHit(ctx context.Context, key string)

	// Close closes the metrics reporter and flushes any pending metrics.
	Close() error
}

// Common metric names (exported as constants for consistency)
const (
	// Counter metrics
	MetricNotificationsSent    = "notifications_sent_total"
	MetricNotificationsFailed  = "notifications_failed_total"
	MetricNotificationsRetried = "notifications_retried_total"
	MetricNotificationsDead    = "notifications_dead_total"
	MetricRateLimitHits        = "rate_limit_hits_total"
	MetricCircuitBreakerTrips  = "circuit_breaker_trips_total"

	// Gauge metrics
	MetricQueueSize       = "queue_size"
	MetricDLQSize         = "dlq_size"
	MetricProviderHealthy = "provider_healthy"

	// Histogram metrics
	MetricNotificationDuration = "notification_duration_ms"
	MetricProviderResponseTime = "provider_response_time_ms"
	MetricQueueWaitTime        = "queue_wait_time_ms"

	// Label keys
	LabelChannel      = "channel"
	LabelPriority     = "priority"
	LabelStatus       = "status"
	LabelProvider     = "provider"
	LabelErrorType    = "error_type"
	LabelCircuitState = "circuit_state"
	LabelRateLimitKey = "rate_limit_key"
)
