package hashigo

import (
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Config holds the configuration for creating a Hashigo instance.
type Config struct {
	// Queue is the priority queue for async notification processing (required)
	Queue outbound.Queue

	// Providers is the list of notification providers to register (required)
	Providers map[domain.Channel][]outbound.Provider

	// Pipeline is the admission pipeline (optional, defaults to standard pipeline)
	Pipeline outbound.Pipeline

	// Logger for structured logging (optional)
	Logger outbound.Logger

	// Metrics for telemetry (optional)
	Metrics outbound.Metrics

	// CircuitBreaker for fault tolerance (optional)
	CircuitBreaker outbound.CircuitBreaker

	// RateLimiter for rate limiting (optional)
	RateLimiter outbound.RateLimiter

	// RetryManager for retry logic and DLQ management (optional)
	RetryManager outbound.RetryManager

	// DLQ for dead letter queue (optional)
	DLQ outbound.DLQ

	// WorkerCounts specifies the number of workers per priority level
	// If not specified, defaults are used: High=10, Medium=5, Low=2
	WorkerCounts *WorkerCounts

	// DLQRetry configuration for DLQ retry worker (optional)
	// If DLQ is set and DLQRetry is nil, DLQ retry worker is not started
	DLQRetry *DLQRetryConfig
}

// WorkerCounts defines the number of workers for each priority level
type WorkerCounts struct {
	High   int // High priority workers (default: 10)
	Medium int // Medium priority workers (default: 5)
	Low    int // Low priority workers (default: 2)
}

// DLQRetryConfig configures the DLQ retry worker behavior
type DLQRetryConfig struct {
	// Enabled determines if DLQ retry worker should be started
	Enabled bool

	// PollInterval is how often to check DLQ for eligible notifications (default: 30s)
	PollInterval string

	// MaxRetries is the maximum number of retry attempts from DLQ (default: 3)
	MaxRetries int

	// RetryDelay is the delay between retry attempts (default: 5m)
	RetryDelay string
}
