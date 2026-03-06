package hashigo

import (
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Option configures a Hashigo instance.
type Option func(*Config)

// WithQueue sets the queue for async notification processing.
func WithQueue(queue outbound.Queue) Option {
	return func(c *Config) {
		c.Queue = queue
	}
}

// WithProvider registers a provider for a specific channel.
func WithProvider(channel domain.Channel, provider outbound.Provider) Option {
	return func(c *Config) {
		if c.Providers == nil {
			c.Providers = make(map[domain.Channel][]outbound.Provider)
		}

		c.Providers[channel] = append(c.Providers[channel], provider)
	}
}

// WithProviders registers multiple providers at once.
func WithProviders(providers map[domain.Channel][]outbound.Provider) Option {
	return func(c *Config) {
		if c.Providers == nil {
			c.Providers = make(map[domain.Channel][]outbound.Provider)
		}
		for channel, provs := range providers {
			c.Providers[channel] = append(c.Providers[channel], provs...)
		}
	}
}

// WithPipeline sets a custom admission pipeline.
func WithPipeline(pipeline outbound.Pipeline) Option {
	return func(c *Config) {
		c.Pipeline = pipeline
	}
}

// WithLogger sets the logger for structured logging.
func WithLogger(logger outbound.Logger) Option {
	return func(c *Config) {
		c.Logger = logger
	}
}

// WithMetrics sets the metrics collector for telemetry.
func WithMetrics(metrics outbound.Metrics) Option {
	return func(c *Config) {
		c.Metrics = metrics
	}
}

// WithCircuitBreaker sets the circuit breaker for fault tolerance.
func WithCircuitBreaker(cb outbound.CircuitBreaker) Option {
	return func(c *Config) {
		c.CircuitBreaker = cb
	}
}

// WithRateLimiter sets the rate limiter.
func WithRateLimiter(rl outbound.RateLimiter) Option {
	return func(c *Config) {
		c.RateLimiter = rl
	}
}

// WithRetryManager sets the retry manager for retry logic and DLQ integration.
func WithRetryManager(rm outbound.RetryManager) Option {
	return func(c *Config) {
		c.RetryManager = rm
	}
}

// WithDLQ sets the dead letter queue.
func WithDLQ(dlq outbound.DLQ) Option {
	return func(c *Config) {
		c.DLQ = dlq
	}
}

// WithWorkerCounts sets the number of workers for each priority level.
func WithWorkerCounts(high, medium, low int) Option {
	return func(c *Config) {
		c.WorkerCounts = &WorkerCounts{
			High:   high,
			Medium: medium,
			Low:    low,
		}
	}
}

// WithDLQRetry enables DLQ retry worker with default configuration.
// Default: poll every 30s, max 3 retries, 5 minute delay between retries.
func WithDLQRetry() Option {
	return func(c *Config) {
		c.DLQRetry = &DLQRetryConfig{
			Enabled:      true,
			PollInterval: "30s",
			MaxRetries:   3,
			RetryDelay:   "5m",
		}
	}
}

// WithDLQRetryConfig enables DLQ retry worker with custom configuration.
func WithDLQRetryConfig(config *DLQRetryConfig) Option {
	return func(c *Config) {
		c.DLQRetry = config
	}
}
