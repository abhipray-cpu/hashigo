// Package bootstrap wires together all internal components of Hashigo.
// It is the only place inside the library that is allowed to import multiple
// internal/core packages at once.  pkg/hashigo delegates all construction
// work here, keeping the public API free of internal dependencies.
package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/core/admission"
	"github.com/abhipray-cpu/hashigo/internal/core/router"
	"github.com/abhipray-cpu/hashigo/internal/core/service"
	"github.com/abhipray-cpu/hashigo/internal/core/worker"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/inbound"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// WorkerCounts specifies the number of workers per priority level.
type WorkerCounts struct {
	High   int
	Medium int
	Low    int
}

// DLQRetryConfig configures the DLQ retry worker behaviour.
type DLQRetryConfig struct {
	Enabled      bool
	PollInterval string
	MaxRetries   int
	RetryDelay   string
}

// Params is the set of resolved configuration values passed from pkg/hashigo
// to the bootstrap layer.  All interface types come from pkg/ports/* so there
// is no leakage of internal packages across the boundary.
type Params struct {
	Queue          outbound.Queue
	Providers      map[domain.Channel][]outbound.Provider
	Pipeline       outbound.Pipeline // nil ⇒ use default admission.NewPipeline()
	Logger         outbound.Logger
	Metrics        outbound.Metrics
	CircuitBreaker outbound.CircuitBreaker
	RateLimiter    outbound.RateLimiter
	RetryManager   outbound.RetryManager
	DLQ            outbound.DLQ
	WorkerCounts   *WorkerCounts
	DLQRetry       *DLQRetryConfig
}

// Result bundles everything pkg/hashigo needs to operate after wiring.
type Result struct {
	Service     inbound.NotificationService
	Dispatchers []Stoppable
	DLQWorker   Stoppable // may be nil
}

// Stoppable is a minimal interface for things that can be stopped and queried.
type Stoppable interface {
	Stop() error
	IsRunning() bool
}

// Build wires all internal components and returns the assembled Result.
func Build(p Params) (*Result, error) {
	ctx := context.Background()

	// ── Registry ────────────────────────────────────────────────────────────
	reg := router.NewRegistry()
	for channel, providers := range p.Providers {
		for _, provider := range providers {
			if err := reg.Register(channel, provider); err != nil {
				return nil, fmt.Errorf("failed to register provider for channel %s: %w", channel, err)
			}
		}
	}

	// ── Health checker & router ─────────────────────────────────────────────
	healthChecker := router.NewHealthChecker()
	routerInstance := router.NewRouter(reg, healthChecker)

	// ── Admission pipeline ──────────────────────────────────────────────────
	var pipeline *admission.Pipeline
	if p.Pipeline != nil {
		// The caller supplied a concrete *admission.Pipeline (the only
		// implementation that exists today).  A type-assertion is safe here
		// because bootstrap is internal and we own both sides.
		if ap, ok := p.Pipeline.(*admission.Pipeline); ok {
			pipeline = ap
		} else {
			// Unknown implementation — wrap by delegating through a shim.
			// For now fall back to a fresh pipeline; stages from the custom
			// implementation are not transferable.
			pipeline = admission.NewPipeline()
		}
	} else {
		pipeline = admission.NewPipeline()
	}

	// ── Notification service ─────────────────────────────────────────────────
	notificationService := service.NewNotificationService(
		service.WithPipeline(pipeline),
		service.WithRouter(routerInstance),
		service.WithQueue(p.Queue),
		service.WithLogger(p.Logger),
		service.WithMetrics(p.Metrics),
		service.WithDLQ(p.DLQ),
	)

	// ── Worker counts defaults ───────────────────────────────────────────────
	wc := p.WorkerCounts
	if wc == nil {
		wc = &WorkerCounts{High: 10, Medium: 5, Low: 2}
	}

	// ── Dispatchers ──────────────────────────────────────────────────────────
	var dispatchers []Stoppable
	for channel, providers := range p.Providers {
		for _, provider := range providers {
			cfg := worker.DispatcherConfig{
				HighPriorityWorkers:   wc.High,
				MediumPriorityWorkers: wc.Medium,
				LowPriorityWorkers:    wc.Low,
				Queue:                 p.Queue,
				DLQ:                   p.DLQ,
				Provider:              provider,
				CircuitBreaker:        p.CircuitBreaker,
				RateLimiter:           p.RateLimiter,
				RetryManager:          p.RetryManager,
				Logger:                p.Logger,
				Metrics:               p.Metrics,
				CancelChecker:         notificationService,
				HealthRecorder:        healthChecker,
			}

			d := worker.NewDispatcher(cfg)
			if err := d.Start(ctx); err != nil {
				// Clean up already-started dispatchers before returning.
				for _, started := range dispatchers {
					_ = started.Stop()
				}
				return nil, fmt.Errorf("failed to start dispatcher for channel %s provider %s: %w",
					channel, provider.Name(), err)
			}

			dispatchers = append(dispatchers, d)

			if p.Logger != nil {
				p.Logger.Info(ctx, "started_dispatcher", map[string]interface{}{
					"channel":        channel.String(),
					"provider":       provider.Name(),
					"high_workers":   wc.High,
					"medium_workers": wc.Medium,
					"low_workers":    wc.Low,
				})
			}
		}
	}

	// ── DLQ retry worker ─────────────────────────────────────────────────────
	var dlqWorker Stoppable
	if p.DLQ != nil && p.DLQRetry != nil && p.DLQRetry.Enabled {
		pollInterval, err := parseDuration(p.DLQRetry.PollInterval, 30*time.Second)
		if err != nil {
			for _, d := range dispatchers {
				_ = d.Stop()
			}
			return nil, fmt.Errorf("invalid DLQ retry poll interval: %w", err)
		}

		retryDelay, err := parseDuration(p.DLQRetry.RetryDelay, 5*time.Minute)
		if err != nil {
			for _, d := range dispatchers {
				_ = d.Stop()
			}
			return nil, fmt.Errorf("invalid DLQ retry delay: %w", err)
		}

		maxRetries := p.DLQRetry.MaxRetries
		if maxRetries <= 0 {
			maxRetries = 3
		}

		dlqCfg := worker.DLQRetryConfig{
			DLQ:            p.DLQ,
			Router:         routerInstance,
			CircuitBreaker: p.CircuitBreaker,
			RateLimiter:    p.RateLimiter,
			Logger:         p.Logger,
			Metrics:        p.Metrics,
			PollInterval:   pollInterval,
			MaxRetries:     maxRetries,
			RetryDelay:     retryDelay,
		}

		w := worker.NewDLQRetryWorker(dlqCfg)
		if err := w.Start(ctx); err != nil {
			for _, d := range dispatchers {
				_ = d.Stop()
			}
			return nil, fmt.Errorf("failed to start DLQ retry worker: %w", err)
		}

		dlqWorker = w

		if p.Logger != nil {
			p.Logger.Info(ctx, "started_dlq_retry_worker", map[string]interface{}{
				"poll_interval": pollInterval.String(),
				"max_retries":   maxRetries,
				"retry_delay":   retryDelay.String(),
			})
		}
	}

	return &Result{
		Service:     notificationService,
		Dispatchers: dispatchers,
		DLQWorker:   dlqWorker,
	}, nil
}

// parseDuration parses a duration string or returns the provided default.
func parseDuration(s string, def time.Duration) (time.Duration, error) {
	if s == "" {
		return def, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("failed to parse duration %q: %w", s, err)
	}
	return d, nil
}
