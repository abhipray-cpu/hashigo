package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/core/admission"
	"github.com/abhipray-cpu/hashigo/internal/core/router"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/inbound"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/oklog/ulid/v2"
)

const (
	// maxStatusEntries is the maximum number of notification statuses to keep in memory.
	// When exceeded, the oldest statusEvictionBatchSize entries are evicted.
	maxStatusEntries = 100_000
	// statusEvictionBatchSize is the number of entries to remove per eviction cycle.
	statusEvictionBatchSize = 10_000
	// maxBatchStatusEntries is the maximum number of batch statuses to keep in memory.
	maxBatchStatusEntries = 10_000
	// batchStatusEvictionBatchSize is the number of batch entries to remove per eviction cycle.
	batchStatusEvictionBatchSize = 1_000
	// maxCancelledEntries is the maximum number of cancelled IDs to keep in memory.
	// When exceeded, IDs whose status has already been evicted are removed first.
	maxCancelledEntries = 100_000
)

var (
	ErrNilNotification      = errors.New("notification cannot be nil")
	ErrEmptyBatch           = errors.New("batch cannot be empty")
	ErrNotificationNotFound = errors.New("notification not found")
	ErrBatchNotFound        = errors.New("batch not found")
	ErrContextCancelled     = errors.New("context cancelled")
)

// NotificationService orchestrates the notification flow through
// admission pipeline -> router -> queue
type NotificationService struct {
	pipeline *admission.Pipeline
	router   *router.Router
	queue    outbound.Queue
	dlq      outbound.DLQ

	// Observability
	logger  outbound.Logger
	metrics outbound.Metrics

	// Status tracking
	statuses      map[string]*inbound.NotificationStatus
	batchStatuses map[string]*inbound.BatchStatus
	mu            sync.RWMutex

	// Cancel tracking
	cancelled   map[string]bool
	cancelledMu sync.RWMutex

	// Metrics
	totalSent   int64
	totalFailed int64
	totalQueued int64
	metricsmu   sync.RWMutex
}

// ServiceOption configures the NotificationService.
type ServiceOption func(*NotificationService)

// WithPipeline sets the admission pipeline.
func WithPipeline(pipeline *admission.Pipeline) ServiceOption {
	return func(s *NotificationService) {
		s.pipeline = pipeline
	}
}

// WithRouter sets the router.
func WithRouter(r *router.Router) ServiceOption {
	return func(s *NotificationService) {
		s.router = r
	}
}

// WithQueue sets the queue.
func WithQueue(q outbound.Queue) ServiceOption {
	return func(s *NotificationService) {
		s.queue = q
	}
}

// WithLogger sets the logger.
func WithLogger(logger outbound.Logger) ServiceOption {
	return func(s *NotificationService) {
		s.logger = logger
	}
}

// WithMetrics sets the metrics collector.
func WithMetrics(metrics outbound.Metrics) ServiceOption {
	return func(s *NotificationService) {
		s.metrics = metrics
	}
}

// WithDLQ sets the dead letter queue.
func WithDLQ(dlq outbound.DLQ) ServiceOption {
	return func(s *NotificationService) {
		s.dlq = dlq
	}
}

// NewNotificationService creates a new NotificationService with options.
func NewNotificationService(opts ...ServiceOption) *NotificationService {
	service := &NotificationService{
		statuses:      make(map[string]*inbound.NotificationStatus),
		batchStatuses: make(map[string]*inbound.BatchStatus),
		cancelled:     make(map[string]bool),
	}

	for _, opts := range opts {
		opts(service)
	}

	return service
}

// Send sends a single notification asynchronously.
func (s *NotificationService) Send(ctx context.Context, notification *domain.Notification) (string, error) {
	start := time.Now()

	// Validate context
	if err := ctx.Err(); err != nil {
		if s.logger != nil {
			s.logger.Error(ctx, "context error in Send", err, nil)
		}
		return "", ErrContextCancelled
	}

	// Validate notification
	if notification == nil {
		s.incrementFailed()
		if s.logger != nil {
			s.logger.Error(ctx, "nil notification provided to Send", ErrNilNotification, nil)
		}
		if s.metrics != nil {
			s.metrics.IncrementCounter(ctx, "notifications.send.failed", map[string]string{"reason": "nil_notification"})
		}
		return "", ErrNilNotification
	}

	// Check if notification has already expired
	if notification.IsExpired() {
		s.incrementFailed()
		if s.logger != nil {
			s.logger.Warn(ctx, "notification already expired", map[string]interface{}{
				"notification_id": notification.ID,
				"expires_at":      notification.ExpiresAt,
			})
		}
		if s.metrics != nil {
			s.metrics.IncrementCounter(ctx, "notifications.send.expired", map[string]string{
				"channel": notification.Channel.String(),
			})
		}
		return "", fmt.Errorf("notification has already expired")
	}

	if s.logger != nil {
		s.logger.Debug(ctx, "processing notification", map[string]interface{}{
			"notification_id": notification.ID,
			"channel":         notification.Channel,
			"priority":        notification.Priority,
		})
	}

	// Process through admission pipeline
	if s.pipeline != nil {
		if err := s.pipeline.Process(notification); err != nil {
			s.incrementFailed()
			s.updateStatus(notification.ID, domain.StatusFailed, err.Error())
			if s.logger != nil {
				s.logger.Error(ctx, "pipeline processing failed", err, map[string]interface{}{
					"notification_id": notification.ID,
				})
			}
			if s.metrics != nil {
				s.metrics.IncrementCounter(ctx, "notifications.pipeline.failed", map[string]string{
					"channel": notification.Channel.String(),
				})
			}
			return "", fmt.Errorf("pipeline processing failed: %w", err)
		}
	}

	// Log platform detection for push notifications
	if notification.Channel == domain.ChannelPush && s.logger != nil {
		platform := domain.DetectPushPlatform(notification.Recipient.DeviceToken)
		tokenPreview := notification.Recipient.DeviceToken
		if len(tokenPreview) > 10 {
			tokenPreview = tokenPreview[:10] + "..."
		}
		s.logger.Debug(ctx, "detected push notification platform", map[string]interface{}{
			"notification_id": notification.ID,
			"platform":        platform.String(),
			"device_token":    tokenPreview,
		})
		if s.metrics != nil {
			s.metrics.IncrementCounter(ctx, "notifications.push.platform_detected", map[string]string{
				"platform": platform.String(),
			})
		}
	}

	// Ensure notification has an ID
	if notification.ID == "" {
		notification.ID = ulid.Make().String()
	}

	// Route to provider
	provider, err := s.router.RouteWithContext(ctx, notification)
	if err != nil {
		s.incrementFailed()
		s.updateStatus(notification.ID, domain.StatusFailed, err.Error())
		if s.logger != nil {
			s.logger.Error(ctx, "routing failed", err, map[string]interface{}{
				"notification_id": notification.ID,
				"channel":         notification.Channel,
			})
		}
		if s.metrics != nil {
			s.metrics.IncrementCounter(ctx, "notifications.routing.failed", map[string]string{
				"channel": notification.Channel.String(),
			})
		}
		return "", fmt.Errorf("routing failed: %w", err)
	}

	// Set provider info
	notification.Provider = provider.Name()

	// Clone before enqueue so the caller's pointer is independent of the queued copy
	queued := notification.Clone()

	// Enqueue for async processing.
	// Use provider-scoped enqueue when available so that each dispatcher's workers
	// only dequeue notifications destined for their own provider.
	var enqErr error
	if sq, ok := s.queue.(outbound.ScopedQueue); ok {
		enqErr = sq.EnqueueScoped(ctx, queued.Provider, queued.Priority, queued)
	} else {
		enqErr = s.queue.Enqueue(ctx, queued.Priority, queued)
	}
	if enqErr != nil {
		// When the queue is full, move to DLQ before returning an error.
		if errors.Is(enqErr, outbound.ErrQueueFull) && s.dlq != nil {
			_ = s.dlq.Add(ctx, queued, "queue full")
		}
		s.incrementFailed()
		s.updateStatus(notification.ID, domain.StatusFailed, enqErr.Error())
		if s.logger != nil {
			s.logger.Error(ctx, "enqueue failed", enqErr, map[string]interface{}{
				"notification_id": notification.ID,
				"priority":        notification.Priority,
			})
		}
		if s.metrics != nil {
			s.metrics.IncrementCounter(ctx, "notifications.enqueue.failed", map[string]string{
				"priority": fmt.Sprintf("%d", notification.Priority),
			})
		}
		return "", fmt.Errorf("enqueue failed: %w", enqErr)
	}

	// Update status
	notification.Status = domain.StatusPending
	s.incrementQueued()
	s.incrementSent()
	s.updateStatus(notification.ID, domain.StatusPending, "")

	// Record metrics
	if s.metrics != nil {
		s.metrics.IncrementCounter(ctx, "notifications.send.success", map[string]string{
			"channel":  notification.Channel.String(),
			"priority": fmt.Sprintf("%d", notification.Priority),
			"provider": provider.Name(),
		})
		s.metrics.RecordHistogram(ctx, "notifications.send.duration_ms", float64(time.Since(start).Milliseconds()), map[string]string{
			"channel": notification.Channel.String(),
		})
	}

	if s.logger != nil {
		s.logger.Info(ctx, "notification queued successfully", map[string]interface{}{
			"notification_id": notification.ID,
			"channel":         notification.Channel,
			"priority":        notification.Priority,
			"provider":        provider.Name(),
			"duration_ms":     time.Since(start).Milliseconds(),
		})
	}

	return notification.ID, nil
}

// SendSync sends a single notification synchronously.
func (s *NotificationService) SendSync(ctx context.Context, notification *domain.Notification) error {
	// validate context
	if err := ctx.Err(); err != nil {
		return ErrContextCancelled
	}

	// Validate notification
	if notification == nil {
		s.incrementFailed()
		return ErrNilNotification
	}

	// Check if notification has already expired
	if notification.IsExpired() {
		s.incrementFailed()
		if s.logger != nil {
			s.logger.Warn(ctx, "notification already expired in SendSync", map[string]interface{}{
				"notification_id": notification.ID,
				"expires_at":      notification.ExpiresAt,
			})
		}
		if s.metrics != nil {
			s.metrics.IncrementCounter(ctx, "notifications.send_sync.expired", map[string]string{
				"channel": notification.Channel.String(),
			})
		}
		return fmt.Errorf("notification has already expired")
	}

	// Process through admission pipeline
	if s.pipeline != nil {
		if err := s.pipeline.Process(notification); err != nil {
			s.incrementFailed()
			return err
		}
	}

	// Log platform detection for push notifications
	if notification.Channel == domain.ChannelPush && s.logger != nil {
		platform := domain.DetectPushPlatform(notification.Recipient.DeviceToken)
		tokenPreview := notification.Recipient.DeviceToken
		if len(tokenPreview) > 10 {
			tokenPreview = tokenPreview[:10] + "..."
		}
		s.logger.Debug(ctx, "detected push notification platform in SendSync", map[string]interface{}{
			"notification_id": notification.ID,
			"platform":        platform.String(),
			"device_token":    tokenPreview,
		})
		if s.metrics != nil {
			s.metrics.IncrementCounter(ctx, "notifications.push_sync.platform_detected", map[string]string{
				"platform": platform.String(),
			})
		}
	}

	// Ensure notification has an ID
	if notification.ID == "" {
		notification.ID = ulid.Make().String()
	}

	// Route to provider
	provider, err := s.router.RouteWithContext(ctx, notification)
	if err != nil {
		s.incrementFailed()
		s.updateStatus(notification.ID, domain.StatusFailed, err.Error())
		return err
	}

	// Set provider info
	notification.Provider = provider.Name()

	// Send synchronously
	err = provider.Send(ctx, notification)
	if err != nil {
		s.incrementFailed()
		s.updateStatus(notification.ID, domain.StatusFailed, err.Error())

		// record failure for health tracking
		if s.router != nil && s.router.GetHealthChecker() != nil {
			s.router.GetHealthChecker().RecordFailure(provider, err)
		}

		return err
	}

	// Record success for health tracking
	if s.router != nil && s.router.GetHealthChecker() != nil {
		s.router.GetHealthChecker().RecordSuccess(provider)
	}

	notification.Status = domain.StatusSent
	s.incrementSent()
	s.updateStatus(notification.ID, domain.StatusSent, "")

	return nil
}

// SendBatch sends multiple notifications
func (s *NotificationService) SendBatch(ctx context.Context, notifications []*domain.Notification) (string, error) {
	// validate context
	if err := ctx.Err(); err != nil {
		return "", ErrContextCancelled
	}

	// Validate batch
	if len(notifications) == 0 {
		return "", ErrEmptyBatch
	} // Create batch ID
	batchID := ulid.Make().String()

	successCount := 0
	failedCount := 0
	statuses := make([]*inbound.NotificationStatus, 0, len(notifications))

	// Process each notification
	for _, notification := range notifications {
		// Skip nil notifications
		if notification == nil {
			failedCount++
			continue
		}

		// Skip expired notifications
		if notification.IsExpired() {
			failedCount++
			if s.logger != nil {
				s.logger.Warn(ctx, "skipping expired notification in batch", map[string]interface{}{
					"notification_id": notification.ID,
					"batch_id":        batchID,
					"expires_at":      notification.ExpiresAt,
				})
			}
			if s.metrics != nil {
				s.metrics.IncrementCounter(ctx, "notifications.batch.expired", map[string]string{
					"channel": notification.Channel.String(),
				})
			}
			continue
		}

		// Check context
		if err := ctx.Err(); err != nil {
			failedCount++
			continue
		}

		// Set batch ID
		notification.BatchID = batchID

		// Send notification
		id, err := s.Send(ctx, notification)
		if err != nil {
			failedCount++
		} else {
			successCount++
		}

		// Track status
		status, err := s.GetStatus(ctx, id)
		if err == nil {
			statuses = append(statuses, &status)
		}
	}

	// Store batch status
	s.updateBatchStatus(batchID, len(notifications), successCount, failedCount, statuses)

	return batchID, nil
}

// GetStatus retrieves the current status of a notification
func (s *NotificationService) GetStatus(ctx context.Context, notificationID string) (inbound.NotificationStatus, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, exists := s.statuses[notificationID]
	if !exists {
		return inbound.NotificationStatus{}, ErrNotificationNotFound
	}

	// Return a copy to avoid race conditions
	return *status, nil
}

// GetBatchStatus retrieves the status of a batch
func (s *NotificationService) GetBatchStatus(ctx context.Context, batchID string) (*inbound.BatchStatus, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, exists := s.batchStatuses[batchID]
	if !exists {
		return nil, ErrBatchNotFound
	}

	// Return a copy to avoid race conditions
	statusCopy := *status
	return &statusCopy, nil
}

// Cancel cancels a pending notification
func (s *NotificationService) Cancel(ctx context.Context, notificationID string) error {
	s.mu.RLock()
	_, exists := s.statuses[notificationID]
	s.mu.RUnlock()

	if !exists {
		return ErrNotificationNotFound
	}

	// Mark as cancelled so workers skip it before sending.
	s.cancelledMu.Lock()
	s.cancelled[notificationID] = true
	// Evict cancelled IDs whose status entry has already been evicted from s.statuses,
	// keeping the set bounded at maxCancelledEntries.
	if len(s.cancelled) >= maxCancelledEntries {
		s.mu.RLock()
		for id := range s.cancelled {
			if _, exists := s.statuses[id]; !exists {
				delete(s.cancelled, id)
			}
		}
		s.mu.RUnlock()
	}
	s.cancelledMu.Unlock()

	// Update status to failed
	s.updateStatus(notificationID, domain.StatusFailed, "cancelled by user")

	return nil
}

// IsCancelled reports whether the given notification ID has been cancelled.
// It implements the worker.CancelChecker interface.
func (s *NotificationService) IsCancelled(id string) bool {
	s.cancelledMu.RLock()
	defer s.cancelledMu.RUnlock()
	return s.cancelled[id]
}

// Retry retries a failed notification by fetching it from the DLQ,
// re-enqueuing it, and removing it from the DLQ.
func (s *NotificationService) Retry(ctx context.Context, notificationID string) error {
	s.mu.RLock()
	_, exists := s.statuses[notificationID]
	s.mu.RUnlock()

	if !exists {
		return ErrNotificationNotFound
	}

	// If a DLQ is configured, fetch the notification and re-enqueue it.
	if s.dlq != nil {
		n, err := s.dlq.Get(ctx, notificationID)
		if err != nil {
			return fmt.Errorf("retry: failed to fetch from DLQ: %w", err)
		}
		if n != nil {
			// Reset retry bookkeeping and re-enqueue.
			n.RetryCount = 0
			n.Status = domain.StatusPending

			var enqErr error
			if sq, ok := s.queue.(outbound.ScopedQueue); ok {
				enqErr = sq.EnqueueScoped(ctx, n.Provider, n.Priority, n)
			} else {
				enqErr = s.queue.Enqueue(ctx, n.Priority, n)
			}
			if enqErr != nil {
				return fmt.Errorf("retry: re-enqueue failed: %w", enqErr)
			}

			// Remove from DLQ now that it is back in the main queue.
			if removeErr := s.dlq.Remove(ctx, notificationID); removeErr != nil {
				// Non-fatal: notification is already re-queued; log but don't fail.
				if s.logger != nil {
					s.logger.Error(ctx, "retry_dlq_remove_failed", removeErr, map[string]interface{}{
						"notification_id": notificationID,
					})
				}
			}
		}
	}

	// Update status to retrying
	s.updateStatus(notificationID, domain.StatusRetrying, "")

	return nil
}

// Stats returns service statistics
func (s *NotificationService) Stats(ctx context.Context) (*inbound.ServiceStats, error) {
	s.metricsmu.RLock()
	defer s.metricsmu.RUnlock()

	stats := &inbound.ServiceStats{
		TotalSent:   int(s.totalSent),
		TotalFailed: int(s.totalFailed),
		QueueSize:   make(map[domain.Priority]int),
	}

	// Get queue sizes for each priority
	if s.queue != nil {
		for _, priority := range []domain.Priority{domain.PriorityHigh, domain.PriorityMedium, domain.PriorityLow} {
			size, _ := s.queue.Len(ctx, priority)
			if sq, ok := s.queue.(outbound.ScopedQueue); ok {
				scopedSize, _ := sq.LenScoped(ctx, priority)
				size += scopedSize
			}
			stats.QueueSize[priority] = size
		}
	}

	return stats, nil
}

// Health returns service health status
func (s *NotificationService) Health(ctx context.Context) (*inbound.HealthStatus, error) {
	health := &inbound.HealthStatus{
		Status:    "healthy",
		Providers: make(map[string]inbound.ProviderHealth),
		Timestamp: time.Now().Format(time.RFC3339),
	}

	// Check queue
	if s.queue != nil {
		health.Queue = inbound.ProviderHealth{
			Healthy:   true,
			Message:   "operational",
			LastCheck: time.Now().Format(time.RFC3339),
		}
	} else {
		health.Queue = inbound.ProviderHealth{
			Healthy:   false,
			Message:   "not configured",
			LastCheck: time.Now().Format(time.RFC3339),
		}
		health.Status = "degraded"
	}

	// Check router
	if s.router == nil {
		health.Status = "degraded"
	}

	// Check pipeline
	if s.pipeline == nil {
		health.Status = "degraded"
	}

	return health, nil
}

// Close closes the service and releases resources
func (s *NotificationService) Close(ctx context.Context) error {
	// Close queue if it has a Close method
	if s.queue != nil {
		return s.queue.Close()
	}
	return nil
}

// Helper methods
func (s *NotificationService) updateStatus(notificationID string, status domain.Status, errorMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Evict oldest entries if the map is too large (must hold lock already)
	if len(s.statuses) >= maxStatusEntries {
		s.evictOldStatuses()
	}

	now := time.Now()

	// Get existing status or create new
	ns, exists := s.statuses[notificationID]
	if !exists {
		ns = &inbound.NotificationStatus{
			ID:        notificationID,
			Status:    status,
			UpdatedAt: now.Format(time.RFC3339),
		}
		s.statuses[notificationID] = ns
	} else {
		ns.Status = status
		ns.UpdatedAt = now.Format(time.RFC3339)
	}

	if errorMsg != "" {
		ns.Error = errorMsg
	}
}

// evictOldStatuses removes the oldest statusEvictionBatchSize entries from s.statuses.
// Caller must hold s.mu (write lock).
func (s *NotificationService) evictOldStatuses() {
	type entry struct {
		id        string
		updatedAt string
	}
	entries := make([]entry, 0, len(s.statuses))
	for id, ns := range s.statuses {
		entries = append(entries, entry{id: id, updatedAt: ns.UpdatedAt})
	}
	// Sort ascending by UpdatedAt (RFC3339 strings sort lexicographically)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].updatedAt < entries[j].updatedAt
	})
	limit := statusEvictionBatchSize
	if limit > len(entries) {
		limit = len(entries)
	}
	for _, e := range entries[:limit] {
		delete(s.statuses, e.id)
	}
}

func (s *NotificationService) updateBatchStatus(batchID string, total, success, failed int, notifications []*inbound.NotificationStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Evict oldest batch entries if map is too large
	if len(s.batchStatuses) >= maxBatchStatusEntries {
		s.evictOldBatchStatuses()
	}

	s.batchStatuses[batchID] = &inbound.BatchStatus{
		BatchID:       batchID,
		TotalCount:    total,
		SentCount:     success,
		FailedCount:   failed,
		CreatedAt:     time.Now().Format(time.RFC3339),
		Notifications: notifications,
	}
}

// evictOldBatchStatuses removes the oldest batchStatusEvictionBatchSize entries from s.batchStatuses.
// Caller must hold s.mu (write lock).
func (s *NotificationService) evictOldBatchStatuses() {
	type entry struct {
		id        string
		createdAt string
	}
	entries := make([]entry, 0, len(s.batchStatuses))
	for id, bs := range s.batchStatuses {
		entries = append(entries, entry{id: id, createdAt: bs.CreatedAt})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].createdAt < entries[j].createdAt
	})
	limit := batchStatusEvictionBatchSize
	if limit > len(entries) {
		limit = len(entries)
	}
	for _, e := range entries[:limit] {
		delete(s.batchStatuses, e.id)
	}
}

func (s *NotificationService) incrementSent() {
	s.metricsmu.Lock()
	s.totalSent++
	s.metricsmu.Unlock()
}

func (s *NotificationService) incrementFailed() {
	s.metricsmu.Lock()
	s.totalFailed++
	s.metricsmu.Unlock()
}

func (s *NotificationService) incrementQueued() {
	s.metricsmu.Lock()
	s.totalQueued++
	s.metricsmu.Unlock()
}

// Ensure NotificationService implements the interface
var _ inbound.NotificationService = (*NotificationService)(nil)
