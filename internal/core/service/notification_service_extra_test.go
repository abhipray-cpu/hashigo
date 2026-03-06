// Package service contains extra tests for notification_service.go
// covering WithLogger, WithMetrics, Close, expired notification paths,
// Health degraded states, and eviction functions.
package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/core/admission"
	"github.com/abhipray-cpu/hashigo/internal/core/router"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/inbound"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotificationService_WithLogger(t *testing.T) {
	logger := &extraMockLogger{}
	svc := NewNotificationService(WithLogger(logger))
	require.NotNil(t, svc)
	assert.Same(t, logger, svc.logger)
}

func TestNotificationService_WithMetrics(t *testing.T) {
	metrics := &extraMockMetrics{}
	svc := NewNotificationService(WithMetrics(metrics))
	require.NotNil(t, svc)
	assert.Same(t, metrics, svc.metrics)
}

func TestNotificationService_Close_WithQueue(t *testing.T) {
	queue := NewMockQueue()
	svc := NewNotificationService(WithQueue(queue))
	assert.NoError(t, svc.Close(context.Background()))
}

func TestNotificationService_Close_NilQueue(t *testing.T) {
	svc := NewNotificationService()
	assert.NoError(t, svc.Close(context.Background()))
}

func TestNotificationService_Send_ExpiredNotification(t *testing.T) {
	service, registry, _ := setupTestService()
	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, registry.Register(domain.ChannelEmail, provider))

	past := time.Now().Add(-time.Hour)
	n := &domain.Notification{
		ID:        ulid.Make().String(),
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Subject",
		Body:      "Body",
		Priority:  domain.PriorityMedium,
		Status:    domain.StatusPending,
		ExpiresAt: &past,
	}
	_, err := service.Send(context.Background(), n)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}

func TestNotificationService_Send_ExpiredWithLoggerAndMetrics(t *testing.T) {
	service, registry, _ := setupTestService()
	service.logger = &extraMockLogger{}
	service.metrics = &extraMockMetrics{}
	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, registry.Register(domain.ChannelEmail, provider))

	past := time.Now().Add(-time.Hour)
	n := &domain.Notification{
		ID:        ulid.Make().String(),
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Subject",
		Body:      "Body",
		Priority:  domain.PriorityMedium,
		Status:    domain.StatusPending,
		ExpiresAt: &past,
	}
	_, err := service.Send(context.Background(), n)
	assert.Error(t, err)
}

func TestNotificationService_Send_NilWithLoggerAndMetrics(t *testing.T) {
	service, _, _ := setupTestService()
	service.logger = &extraMockLogger{}
	service.metrics = &extraMockMetrics{}
	_, err := service.Send(context.Background(), nil)
	assert.Error(t, err)
}

func TestNotificationService_Send_SuccessWithLoggerAndMetrics(t *testing.T) {
	service, registry, _ := setupTestService()
	service.logger = &extraMockLogger{}
	service.metrics = &extraMockMetrics{}
	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, registry.Register(domain.ChannelEmail, provider))

	n := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Subject",
		Body:      "Body",
	}
	id, err := service.Send(context.Background(), n)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)
}

func TestNotificationService_SendSync_ExpiredNotification(t *testing.T) {
	service, _, _ := setupTestService()
	past := time.Now().Add(-time.Hour)
	n := &domain.Notification{
		ID:        ulid.Make().String(),
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Subject",
		Body:      "Body",
		Priority:  domain.PriorityMedium,
		Status:    domain.StatusPending,
		ExpiresAt: &past,
	}
	assert.Error(t, service.SendSync(context.Background(), n))
}

func TestNotificationService_SendSync_SuccessWithLoggerAndMetrics(t *testing.T) {
	service, registry, _ := setupTestService()
	service.logger = &extraMockLogger{}
	service.metrics = &extraMockMetrics{}
	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, registry.Register(domain.ChannelEmail, provider))

	n := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Subject",
		Body:      "Body",
	}
	assert.NoError(t, service.SendSync(context.Background(), n))
}

func TestNotificationService_Health_NoRouter(t *testing.T) {
	svc := NewNotificationService(
		WithQueue(NewMockQueue()),
		WithPipeline(admission.NewPipeline()),
	)
	health, err := svc.Health(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "degraded", health.Status)
}

func TestNotificationService_Health_NoPipeline(t *testing.T) {
	reg := router.NewRegistry()
	rt := router.NewRouter(reg, router.NewHealthChecker())
	svc := NewNotificationService(
		WithQueue(NewMockQueue()),
		WithRouter(rt),
	)
	health, err := svc.Health(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "degraded", health.Status)
}

func TestNotificationService_Health_NoQueue(t *testing.T) {
	reg := router.NewRegistry()
	rt := router.NewRouter(reg, router.NewHealthChecker())
	svc := NewNotificationService(
		WithRouter(rt),
		WithPipeline(admission.NewPipeline()),
	)
	health, err := svc.Health(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "degraded", health.Status)
}

func TestNotificationService_EvictOldStatuses_Triggered(t *testing.T) {
	svc := NewNotificationService()

	svc.mu.Lock()
	for i := 0; i < maxStatusEntries; i++ {
		id := ulid.Make().String()
		svc.statuses[id] = &inbound.NotificationStatus{
			ID:        id,
			Status:    domain.StatusSent,
			UpdatedAt: time.Now().Add(time.Duration(i) * time.Millisecond).Format(time.RFC3339),
		}
	}
	svc.mu.Unlock()

	svc.updateStatus("evict-trigger", domain.StatusSent, "")

	svc.mu.RLock()
	count := len(svc.statuses)
	svc.mu.RUnlock()

	expected := maxStatusEntries - statusEvictionBatchSize + 1
	assert.Equal(t, expected, count, "eviction should remove statusEvictionBatchSize oldest entries")
}

func TestNotificationService_EvictOldBatchStatuses_Triggered(t *testing.T) {
	svc := NewNotificationService()

	svc.mu.Lock()
	for i := 0; i < maxBatchStatusEntries; i++ {
		id := ulid.Make().String()
		svc.batchStatuses[id] = &inbound.BatchStatus{
			BatchID:   id,
			CreatedAt: time.Now().Add(time.Duration(i) * time.Millisecond).Format(time.RFC3339),
		}
	}
	svc.mu.Unlock()

	svc.updateBatchStatus("evict-batch-trigger", 1, 1, 0, nil)

	svc.mu.RLock()
	count := len(svc.batchStatuses)
	svc.mu.RUnlock()

	expected := maxBatchStatusEntries - batchStatusEvictionBatchSize + 1
	assert.Equal(t, expected, count, "batch eviction should remove batchStatusEvictionBatchSize oldest entries")
}

// ============================================================================
// Mock implementations
// ============================================================================

type extraMockLogger struct{}

func (m *extraMockLogger) Debug(ctx context.Context, msg string, fields map[string]interface{}) {}
func (m *extraMockLogger) Info(ctx context.Context, msg string, fields map[string]interface{})  {}
func (m *extraMockLogger) Warn(ctx context.Context, msg string, fields map[string]interface{})  {}
func (m *extraMockLogger) Error(ctx context.Context, msg string, err error, fields map[string]interface{}) {
}
func (m *extraMockLogger) Fatal(ctx context.Context, msg string, err error, fields map[string]interface{}) {
}
func (m *extraMockLogger) With(fields map[string]interface{}) outbound.Logger { return m }
func (m *extraMockLogger) WithContext(ctx context.Context) outbound.Logger    { return m }
func (m *extraMockLogger) SetLevel(level outbound.LogLevel)                   {}
func (m *extraMockLogger) GetLevel() outbound.LogLevel                        { return 0 }

type extraMockMetrics struct{}

func (m *extraMockMetrics) IncrementCounter(ctx context.Context, name string, labels map[string]string) {
}
func (m *extraMockMetrics) IncrementCounterBy(ctx context.Context, name string, value float64, labels map[string]string) {
}
func (m *extraMockMetrics) RecordGauge(ctx context.Context, name string, value float64, labels map[string]string) {
}
func (m *extraMockMetrics) RecordHistogram(ctx context.Context, name string, value float64, labels map[string]string) {
}
func (m *extraMockMetrics) RecordDuration(ctx context.Context, name string, duration time.Duration, labels map[string]string) {
}
func (m *extraMockMetrics) RecordNotificationSent(ctx context.Context, n *domain.Notification, d time.Duration) {
}
func (m *extraMockMetrics) RecordNotificationFailed(ctx context.Context, n *domain.Notification, err error, d time.Duration) {
}
func (m *extraMockMetrics) RecordNotificationRetry(ctx context.Context, n *domain.Notification, attempt int) {
}
func (m *extraMockMetrics) RecordNotificationDead(ctx context.Context, n *domain.Notification, reason string) {
}
func (m *extraMockMetrics) RecordQueueSize(ctx context.Context, priority domain.Priority, size int) {}
func (m *extraMockMetrics) RecordDLQSize(ctx context.Context, size int)                             {}
func (m *extraMockMetrics) RecordProviderHealth(ctx context.Context, provider string, healthy bool) {}
func (m *extraMockMetrics) RecordCircuitBreakerState(ctx context.Context, name, state string)       {}
func (m *extraMockMetrics) RecordRateLimitHit(ctx context.Context, key string)                      {}
func (m *extraMockMetrics) Close() error                                                            { return nil }

// ============================================================================
// Additional tests for uncovered branches
// ============================================================================

// failingStage is a PipelineStage that always returns an error.
type failingStage struct{}

func (f *failingStage) Execute(n *domain.Notification) error {
	return errors.New("stage failed")
}

// scopedMockQueue implements outbound.ScopedQueue
type scopedMockQueue struct {
	*MockQueue
}

func newScopedMockQueue() *scopedMockQueue {
	return &scopedMockQueue{MockQueue: NewMockQueue()}
}

func (s *scopedMockQueue) LenScoped(ctx context.Context, priority domain.Priority) (int, error) {
	return 0, nil
}

func TestNotificationService_Send_PipelineFailure(t *testing.T) {
	reg := router.NewRegistry()
	hc := router.NewHealthChecker()
	rt := router.NewRouter(reg, hc)
	pipeline := admission.NewPipelineWithStages(&failingStage{})
	queue := NewMockQueue()
	svc := NewNotificationService(WithRouter(rt), WithPipeline(pipeline), WithQueue(queue))
	svc.logger = &extraMockLogger{}
	svc.metrics = &extraMockMetrics{}

	n := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Body:      "hi",
	}
	_, err := svc.Send(context.Background(), n)
	assert.Error(t, err)
}

func TestNotificationService_Send_ScopedQueue(t *testing.T) {
	reg := router.NewRegistry()
	hc := router.NewHealthChecker()
	rt := router.NewRouter(reg, hc)
	pipeline := admission.NewPipeline()
	sq := newScopedMockQueue()
	svc := NewNotificationService(WithRouter(rt), WithPipeline(pipeline), WithQueue(sq))

	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, reg.Register(domain.ChannelEmail, provider))

	n := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Hello",
		Body:      "hi",
	}
	id, err := svc.Send(context.Background(), n)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)
}

func TestNotificationService_Send_PushChannelWithLogger(t *testing.T) {
	service, registry, _ := setupTestService()
	service.logger = &extraMockLogger{}
	service.metrics = &extraMockMetrics{}
	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelPush}}
	require.NoError(t, registry.Register(domain.ChannelPush, provider))

	// Valid APNS token: exactly 64 lowercase hex characters
	apnsToken := "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	n := &domain.Notification{
		Channel:   domain.ChannelPush,
		Recipient: domain.Recipient{DeviceToken: apnsToken},
		Body:      "push",
	}
	id, err := service.Send(context.Background(), n)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)
}

func TestNotificationService_SendSync_PipelineFailure(t *testing.T) {
	reg := router.NewRegistry()
	hc := router.NewHealthChecker()
	rt := router.NewRouter(reg, hc)
	pipeline := admission.NewPipelineWithStages(&failingStage{})
	svc := NewNotificationService(WithRouter(rt), WithPipeline(pipeline), WithQueue(NewMockQueue()))

	n := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Body:      "hi",
	}
	err := svc.SendSync(context.Background(), n)
	assert.Error(t, err)
}

func TestNotificationService_SendSync_PushChannelWithLogger(t *testing.T) {
	service, registry, _ := setupTestService()
	service.logger = &extraMockLogger{}
	service.metrics = &extraMockMetrics{}
	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelPush}}
	require.NoError(t, registry.Register(domain.ChannelPush, provider))

	// Valid APNS token: exactly 64 lowercase hex characters
	apnsToken := "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	n := &domain.Notification{
		Channel:   domain.ChannelPush,
		Recipient: domain.Recipient{DeviceToken: apnsToken},
		Body:      "push",
	}
	err := service.SendSync(context.Background(), n)
	assert.NoError(t, err)
}

func TestNotificationService_SendSync_CancelledContext(t *testing.T) {
	service, _, _ := setupTestService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	n := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Body:      "hi",
	}
	err := service.SendSync(ctx, n)
	assert.ErrorIs(t, err, ErrContextCancelled)
}

func TestNotificationService_SendBatch_WithExpiredAndNilItems(t *testing.T) {
	service, registry, _ := setupTestService()
	service.logger = &extraMockLogger{}
	service.metrics = &extraMockMetrics{}
	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, registry.Register(domain.ChannelEmail, provider))

	past := time.Now().Add(-time.Hour)
	notifications := []*domain.Notification{
		nil,
		{
			Channel:   domain.ChannelEmail,
			Recipient: domain.Recipient{Email: "a@b.com"},
			Body:      "expired",
			ExpiresAt: &past,
		},
		{
			Channel:   domain.ChannelEmail,
			Recipient: domain.Recipient{Email: "a@b.com"},
			Body:      "ok",
		},
	}
	batchID, err := service.SendBatch(context.Background(), notifications)
	assert.NoError(t, err)
	assert.NotEmpty(t, batchID)
}

func TestNotificationService_SendBatch_ContextCancel(t *testing.T) {
	service, registry, _ := setupTestService()
	provider := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, registry.Register(domain.ChannelEmail, provider))

	ctx, cancel := context.WithCancel(context.Background())

	// Cancel after start (batch loop will hit ctx.Err())
	go func() { cancel() }()

	notifications := make([]*domain.Notification, 3)
	for i := range notifications {
		notifications[i] = &domain.Notification{
			Channel:   domain.ChannelEmail,
			Recipient: domain.Recipient{Email: "a@b.com"},
			Body:      "body",
		}
	}

	// May succeed or fail depending on timing — just ensure no panic
	_, _ = service.SendBatch(ctx, notifications)
}

func TestNotificationService_Cancel_EvictsStaleIDs(t *testing.T) {
	svc := NewNotificationService()

	// Fill cancelled map close to the limit, then add a real status entry
	svc.cancelledMu.Lock()
	for i := 0; i < maxCancelledEntries-1; i++ {
		id := ulid.Make().String()
		// These IDs have no corresponding status entry — they should be evicted
		svc.cancelled[id] = true
	}
	svc.cancelledMu.Unlock()

	// Register a real notification status
	target := ulid.Make().String()
	svc.mu.Lock()
	svc.statuses[target] = &inbound.NotificationStatus{ID: target, Status: domain.StatusPending}
	svc.mu.Unlock()

	// Cancel it — this will trigger the eviction path
	err := svc.Cancel(context.Background(), target)
	assert.NoError(t, err)

	svc.cancelledMu.Lock()
	count := len(svc.cancelled)
	svc.cancelledMu.Unlock()
	// All stale IDs should be evicted; only the real target remains
	assert.Equal(t, 1, count)
}

func TestNotificationService_Retry_ScopedQueue(t *testing.T) {
	sq := newScopedMockQueue()
	svc := NewNotificationService(WithQueue(sq))

	// Seed status
	id := ulid.Make().String()
	svc.mu.Lock()
	svc.statuses[id] = &inbound.NotificationStatus{ID: id, Status: domain.StatusFailed}
	svc.mu.Unlock()

	// No DLQ configured — just updates status
	err := svc.Retry(context.Background(), id)
	assert.NoError(t, err)
}

func TestNotificationService_EvictOldStatuses_SmallMap(t *testing.T) {
	// Ensure the limit > len(entries) branch is covered
	svc := NewNotificationService()
	svc.mu.Lock()
	// Put fewer entries than the eviction batch size
	for i := 0; i < 5; i++ {
		id := ulid.Make().String()
		svc.statuses[id] = &inbound.NotificationStatus{ID: id, Status: domain.StatusSent}
	}
	// Call evictOldStatuses directly with fewer entries than batch size
	svc.evictOldStatuses()
	count := len(svc.statuses)
	svc.mu.Unlock()
	assert.Equal(t, 0, count)
}

func TestNotificationService_EvictOldBatchStatuses_SmallMap(t *testing.T) {
	svc := NewNotificationService()
	svc.mu.Lock()
	for i := 0; i < 5; i++ {
		id := ulid.Make().String()
		svc.batchStatuses[id] = &inbound.BatchStatus{BatchID: id}
	}
	svc.evictOldBatchStatuses()
	count := len(svc.batchStatuses)
	svc.mu.Unlock()
	assert.Equal(t, 0, count)
}
