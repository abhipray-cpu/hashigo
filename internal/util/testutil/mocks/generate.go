//go:generate mockgen -destination=mock_queue.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound Queue
//go:generate mockgen -destination=mock_provider.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound Provider
//go:generate mockgen -destination=mock_logger.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound Logger
//go:generate mockgen -destination=mock_metrics.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound Metrics
//go:generate mockgen -destination=mock_rate_limiter.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound RateLimiter
//go:generate mockgen -destination=mock_circuit_breaker.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound CircuitBreaker
//go:generate mockgen -destination=mock_retry_manager.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound RetryManager
//go:generate mockgen -destination=mock_batch_processor.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/inbound BatchProcessor
//go:generate mockgen -destination=mock_notification_service.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/inbound NotificationService
//go:generate mockgen -destination=mock_dlq_manager.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/inbound DLQManager
//go:generate mockgen -destination=mock_dlq.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound DLQ
//go:generate mockgen -destination=mock_router.go -package=mocks github.com/abhipray-cpu/hashigo/pkg/ports/outbound Router

package mocks
