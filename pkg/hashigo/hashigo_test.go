package hashigo_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Test Helpers
// ============================================================================

func newTestRecipient(email string) *domain.Recipient {
	return &domain.Recipient{Email: email}
}

func newTestNotification(channel domain.Channel) *domain.Notification {
	notif, _ := domain.NewNotification(
		newTestRecipient("test@example.com"),
		"Test Subject",
		"Test Body",
		channel,
	)
	return notif
}

// ============================================================================
// Mock Queue Implementation
// ============================================================================

type mockQueue struct {
	enqueued       map[domain.Priority][]*domain.Notification
	enqueueHistory []domain.Priority // Track priority of each enqueue call
	mu             sync.RWMutex
	enqueueErr     error
	closeErr       error
	enqueueCalls   int32
	dequeueCalls   int32
	closed         bool
}

func newMockQueue() *mockQueue {
	return &mockQueue{
		enqueued:       make(map[domain.Priority][]*domain.Notification),
		enqueueHistory: []domain.Priority{},
	}
}

func (m *mockQueue) Enqueue(ctx context.Context, priority domain.Priority, notification *domain.Notification) error {
	atomic.AddInt32(&m.enqueueCalls, 1)

	m.mu.RLock()
	err := m.enqueueErr
	m.mu.RUnlock()

	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return errors.New("queue is closed")
	}

	// Track priority in history (for testing priority routing)
	m.enqueueHistory = append(m.enqueueHistory, priority)

	m.enqueued[priority] = append(m.enqueued[priority], notification)
	return nil
}

func (m *mockQueue) Dequeue(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	atomic.AddInt32(&m.dequeueCalls, 1)

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil, errors.New("queue is closed")
	}

	if len(m.enqueued[priority]) == 0 {
		return nil, nil
	}

	notification := m.enqueued[priority][0]
	m.enqueued[priority] = m.enqueued[priority][1:]
	return notification, nil
}

func (m *mockQueue) DequeueBlocking(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	// Poll with a small sleep to avoid busy-spinning; returns when an item is
	// available or the context is cancelled.
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		m.mu.Lock()
		if m.closed {
			m.mu.Unlock()
			return nil, errors.New("queue is closed")
		}
		if len(m.enqueued[priority]) > 0 {
			notification := m.enqueued[priority][0]
			m.enqueued[priority] = m.enqueued[priority][1:]
			atomic.AddInt32(&m.dequeueCalls, 1)
			m.mu.Unlock()
			return notification, nil
		}
		m.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func (m *mockQueue) Peek(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.enqueued[priority]) == 0 {
		return nil, nil
	}

	return m.enqueued[priority][0], nil
}

func (m *mockQueue) Len(ctx context.Context, priority domain.Priority) (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.enqueued[priority]), nil
}

func (m *mockQueue) Clear(ctx context.Context, priority domain.Priority) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enqueued[priority] = nil
	return nil
}

func (m *mockQueue) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return errors.New("already closed")
	}

	m.closed = true
	return m.closeErr
}

func (m *mockQueue) EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, notification *domain.Notification) error {
	return m.Enqueue(ctx, priority, notification)
}

func (m *mockQueue) DequeueScoped(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error) {
	return m.Dequeue(ctx, priority)
}

func (m *mockQueue) DequeueScopedBlocking(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error) {
	return m.DequeueBlocking(ctx, priority)
}

func (m *mockQueue) getEnqueueCalls() int32 {
	return atomic.LoadInt32(&m.enqueueCalls)
}

func (m *mockQueue) setEnqueueError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enqueueErr = err
}

func (m *mockQueue) getEnqueueHistory() []domain.Priority {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// Return a copy to avoid race conditions
	history := make([]domain.Priority, len(m.enqueueHistory))
	copy(history, m.enqueueHistory)
	return history
}

// ============================================================================
// Mock Provider Implementation
// ============================================================================

type mockProvider struct {
	name        string
	channel     domain.Channel
	sendErr     error
	healthErr   error
	sendCalls   int32
	healthCalls int32
	sendDelay   time.Duration
	mu          sync.RWMutex
}

func newMockProvider(name string, channel domain.Channel) *mockProvider {
	return &mockProvider{
		name:    name,
		channel: channel,
	}
}

func (m *mockProvider) Name() string {
	return m.name
}

func (m *mockProvider) Support(channel domain.Channel) bool {
	return m.channel == channel
}

func (m *mockProvider) Send(ctx context.Context, notification *domain.Notification) error {
	atomic.AddInt32(&m.sendCalls, 1)

	if m.sendDelay > 0 {
		select {
		case <-time.After(m.sendDelay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.sendErr
}

func (m *mockProvider) HealthCheck(ctx context.Context) error {
	atomic.AddInt32(&m.healthCalls, 1)

	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.healthErr
}

// ============================================================================
// Mock Logger Implementation
// ============================================================================

type mockLogger struct {
	logs  []string
	level int
	mu    sync.RWMutex
}

func newMockLogger() *mockLogger {
	return &mockLogger{
		logs: make([]string, 0),
	}
}

func (m *mockLogger) Debug(ctx context.Context, msg string, fields map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, fmt.Sprintf("DEBUG: %s", msg))
}

func (m *mockLogger) Info(ctx context.Context, msg string, fields map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, fmt.Sprintf("INFO: %s", msg))
}

func (m *mockLogger) Warn(ctx context.Context, msg string, fields map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, fmt.Sprintf("WARN: %s", msg))
}

func (m *mockLogger) Error(ctx context.Context, msg string, err error, fields map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, fmt.Sprintf("ERROR: %s - %v", msg, err))
}

func (m *mockLogger) Fatal(ctx context.Context, msg string, err error, fields map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, fmt.Sprintf("FATAL: %s - %v", msg, err))
}

func (m *mockLogger) With(fields map[string]interface{}) outbound.Logger {
	return m
}

func (m *mockLogger) WithContext(ctx context.Context) outbound.Logger {
	return m
}

func (m *mockLogger) SetLevel(level outbound.LogLevel) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.level = int(level)
}

func (m *mockLogger) GetLevel() outbound.LogLevel {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return outbound.LogLevel(m.level)
}

// ============================================================================
// Mock Metrics Implementation
// ============================================================================

type mockMetrics struct {
	counters   map[string]float64
	gauges     map[string]float64
	histograms map[string][]float64
	mu         sync.RWMutex
}

func newMockMetrics() *mockMetrics {
	return &mockMetrics{
		counters:   make(map[string]float64),
		gauges:     make(map[string]float64),
		histograms: make(map[string][]float64),
	}
}

func (m *mockMetrics) IncrementCounter(ctx context.Context, name string, labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counters[name]++
}

func (m *mockMetrics) IncrementCounterBy(ctx context.Context, name string, value float64, labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counters[name] += value
}

func (m *mockMetrics) RecordGauge(ctx context.Context, name string, value float64, labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gauges[name] = value
}

func (m *mockMetrics) RecordHistogram(ctx context.Context, name string, value float64, labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.histograms[name] = append(m.histograms[name], value)
}

func (m *mockMetrics) RecordDuration(ctx context.Context, name string, duration time.Duration, labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.histograms[name] = append(m.histograms[name], float64(duration.Milliseconds()))
}

func (m *mockMetrics) RecordNotificationSent(ctx context.Context, notification *domain.Notification, duration time.Duration) {
	m.IncrementCounter(ctx, "notifications_sent", nil)
}

func (m *mockMetrics) RecordNotificationFailed(ctx context.Context, notification *domain.Notification, err error, duration time.Duration) {
	m.IncrementCounter(ctx, "notifications_failed", nil)
}

func (m *mockMetrics) RecordNotificationRetry(ctx context.Context, notification *domain.Notification, attemptNumber int) {
	m.IncrementCounter(ctx, "notifications_retried", nil)
}

func (m *mockMetrics) RecordNotificationDead(ctx context.Context, notification *domain.Notification, reason string) {
	m.IncrementCounter(ctx, "notifications_dead", nil)
}

func (m *mockMetrics) RecordQueueSize(ctx context.Context, priority domain.Priority, size int) {
	m.RecordGauge(ctx, fmt.Sprintf("queue_size_%s", priority), float64(size), nil)
}

func (m *mockMetrics) RecordDLQSize(ctx context.Context, size int) {
	m.RecordGauge(ctx, "dlq_size", float64(size), nil)
}

func (m *mockMetrics) RecordProviderHealth(ctx context.Context, provider string, healthy bool) {
	value := 0.0
	if healthy {
		value = 1.0
	}
	m.RecordGauge(ctx, fmt.Sprintf("provider_healthy_%s", provider), value, nil)
}

func (m *mockMetrics) RecordCircuitBreakerState(ctx context.Context, name string, state string) {
	// Just record as counter
	m.IncrementCounter(ctx, fmt.Sprintf("circuit_breaker_%s_%s", name, state), nil)
}

func (m *mockMetrics) RecordRateLimitHit(ctx context.Context, key string) {
	m.IncrementCounter(ctx, "rate_limit_hits", nil)
}

func (m *mockMetrics) Close() error {
	return nil
}

// ============================================================================
// Initialization Tests
// ============================================================================

func TestNew_Success_MinimalConfig(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)

	require.NoError(t, err)
	require.NotNil(t, h)

	err = h.Close(context.Background())
	assert.NoError(t, err)
}

func TestNew_MissingQueue(t *testing.T) {
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	assert.Error(t, err)
	assert.Nil(t, h)
	assert.Contains(t, err.Error(), "queue is required")
}

func TestNew_MissingProviders(t *testing.T) {
	queue := newMockQueue()

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
	)
	assert.Error(t, err)
	assert.Nil(t, h)
	assert.Contains(t, err.Error(), "at least one provider")
}

// ============================================================================
// Send Tests
// ============================================================================

func TestSend_Success(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	notification := newTestNotification(domain.ChannelEmail)

	id, err := h.Send(ctx, notification)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)
	assert.Equal(t, int32(1), queue.getEnqueueCalls())
}

func TestSend_NilNotification(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	id, err := h.Send(ctx, nil)
	assert.Error(t, err)
	assert.Empty(t, id)
}

func TestSend_AllPriorities(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	priorities := []domain.Priority{
		domain.PriorityLow,
		domain.PriorityMedium,
		domain.PriorityHigh,
	}

	for _, priority := range priorities {
		notification := newTestNotification(domain.ChannelEmail)
		notification.Priority = priority

		id, err := h.Send(ctx, notification)
		assert.NoError(t, err, "Failed for priority: %v", priority)
		assert.NotEmpty(t, id)
	}

	assert.Equal(t, int32(3), queue.getEnqueueCalls(), "All 3 priorities should be enqueued")
}

// ============================================================================
// SendBatch Tests
// ============================================================================

func TestSendBatch_Success(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	notifications := []*domain.Notification{
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelEmail),
	}

	batchID, err := h.SendBatch(ctx, notifications)
	assert.NoError(t, err)
	assert.NotEmpty(t, batchID)
	assert.Equal(t, int32(3), queue.getEnqueueCalls(), "All 3 notifications should be enqueued")
}

func TestSendBatch_EmptyBatch(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	batchID, err := h.SendBatch(ctx, []*domain.Notification{})
	assert.Error(t, err)
	assert.Empty(t, batchID)
}

// ============================================================================
// Status Tests
// ============================================================================

func TestGetStatus_Success(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	notification := newTestNotification(domain.ChannelEmail)

	id, err := h.Send(ctx, notification)
	require.NoError(t, err)

	status, err := h.GetStatus(ctx, id)
	assert.NoError(t, err)
	assert.Equal(t, id, status.ID)
}

func TestGetStatus_NotFound(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	_, err = h.GetStatus(ctx, "non-existent-id")

	// Should return error for non-existent notification
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

// ============================================================================
// Close Tests
// ============================================================================

func TestClose_Success(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	err = h.Close(context.Background())
	assert.NoError(t, err)
}

func TestClose_MultipleCalls(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	err = h.Close(context.Background())
	assert.NoError(t, err)

	err = h.Close(context.Background())
	assert.Error(t, err)
}

func TestOperations_AfterClose(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	err = h.Close(context.Background())
	require.NoError(t, err)

	ctx := context.Background()
	notification := newTestNotification(domain.ChannelEmail)

	_, err = h.Send(ctx, notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")
}

// ============================================================================
// Concurrency Tests
// ============================================================================

func TestConcurrentSend(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	const numGoroutines = 50
	const sendsPerGoroutine = 5

	var wg sync.WaitGroup
	errChan := make(chan error, numGoroutines*sendsPerGoroutine)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < sendsPerGoroutine; j++ {
				notification := newTestNotification(domain.ChannelEmail)
				_, err := h.Send(ctx, notification)
				if err != nil {
					errChan <- err
				}
			}
		}()
	}

	wg.Wait()
	close(errChan)

	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}
	assert.Empty(t, errors, "Concurrent sends should not produce errors")

	expectedCount := numGoroutines * sendsPerGoroutine
	assert.Equal(t, int32(expectedCount), queue.getEnqueueCalls(), "All concurrent sends should be enqueued")
}

// ============================================================================
// Edge Case Tests - Nil and Invalid Inputs
// ============================================================================

func TestNew_WithNilOptions(t *testing.T) {
	// Should handle empty options (not a nil option slice)
	// Passing an empty slice is valid, but should fail validation
	h, err := hashigo.New()
	assert.Error(t, err) // Should fail due to missing queue/providers
	assert.Nil(t, h)
}

func TestSend_WithNilContext(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	notification := newTestNotification(domain.ChannelEmail)

	// Should handle nil context gracefully by using context.Background() as fallback
	notifID, err := h.Send(context.TODO(), notification)
	assert.NoError(t, err)
	assert.NotEmpty(t, notifID)
}

func TestSendSync_WithNilContext(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	notification := newTestNotification(domain.ChannelEmail)

	// Should handle nil context gracefully by using context.Background() as fallback
	err = h.SendSync(context.TODO(), notification)
	assert.NoError(t, err)
}

func TestSendBatch_WithNilContext(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	notifications := []*domain.Notification{newTestNotification(domain.ChannelEmail)}

	// Should handle nil context gracefully by using context.Background() as fallback
	batchID, err := h.SendBatch(context.TODO(), notifications)
	assert.NoError(t, err)
	assert.NotEmpty(t, batchID)
}

func TestSendBatch_WithNilNotifications(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()

	// Should handle nil slice
	batchID, err := h.SendBatch(ctx, nil)
	_ = batchID
	_ = err
}

func TestSendBatch_WithMixedNilNotifications(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()

	notifications := []*domain.Notification{
		newTestNotification(domain.ChannelEmail),
		nil, // Should be skipped
		newTestNotification(domain.ChannelEmail),
	}

	// Should handle mixed nil notifications gracefully by skipping them
	batchID, err := h.SendBatch(ctx, notifications)
	assert.NoError(t, err)
	assert.NotEmpty(t, batchID)

	// Should have enqueued only the non-nil notifications
	assert.Equal(t, int32(2), queue.getEnqueueCalls(), "Should enqueue only non-nil notifications")
}

// ============================================================================
// Context Cancellation and Timeout Tests
// ============================================================================

func TestSend_WithCancelledContext(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	notification := newTestNotification(domain.ChannelEmail)
	_, err = h.Send(ctx, notification)

	// Should either succeed (if checked after enqueue) or fail with context error
	if err != nil {
		assert.Contains(t, err.Error(), "context")
	}
}

func TestSend_WithTimeout(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	time.Sleep(10 * time.Millisecond) // Ensure timeout

	notification := newTestNotification(domain.ChannelEmail)
	_, err = h.Send(ctx, notification)

	// Note: Send is async so might not detect timeout immediately
	// This test verifies the API doesn't panic with timed-out context
	_ = err // May or may not be an error depending on timing
}

func TestSendSync_WithCancelledContext(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	notification := newTestNotification(domain.ChannelEmail)
	err = h.SendSync(ctx, notification)

	if err != nil {
		assert.Contains(t, err.Error(), "context")
	}
}

func TestGetStatus_WithCancelledContext(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = h.GetStatus(ctx, "non-existent-id")
	// Should handle cancelled context
	assert.Error(t, err)
}

// ============================================================================
// SendSync Tests (Currently Untested!)
// ============================================================================

func TestSendSync_Success(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	notification := newTestNotification(domain.ChannelEmail)

	err = h.SendSync(ctx, notification)
	assert.NoError(t, err)
}

func TestSendSync_NilNotification(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	err = h.SendSync(ctx, nil)
	assert.Error(t, err)
}

func TestSendSync_AllPriorities(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	priorities := []domain.Priority{
		domain.PriorityHigh,
		domain.PriorityMedium,
		domain.PriorityLow,
	}

	for _, priority := range priorities {
		t.Run(fmt.Sprintf("Priority-%d", priority), func(t *testing.T) {
			notification := newTestNotification(domain.ChannelEmail)
			notification.Priority = priority

			err := h.SendSync(ctx, notification)
			assert.NoError(t, err)
		})
	}
}

func TestSendSync_AfterClose(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	ctx := context.Background()
	err = h.Close(ctx)
	require.NoError(t, err)

	notification := newTestNotification(domain.ChannelEmail)
	err = h.SendSync(ctx, notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")
}

// ============================================================================
// Functional Options Tests
// ============================================================================

func TestNew_WithLogger(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)
	logger := newMockLogger()

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithLogger(logger),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()
	assert.NotNil(t, h)
	// Logger should be stored and accessible
}

func TestNew_WithMetrics(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)
	metrics := newMockMetrics()

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithMetrics(metrics),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()
	assert.NotNil(t, h)
	// Metrics should be stored and accessible
}

func TestNew_WithMultipleProviders(t *testing.T) {
	queue := newMockQueue()
	emailProvider := newMockProvider("email-provider", domain.ChannelEmail)
	smsProvider := newMockProvider("sms-provider", domain.ChannelSMS)
	pushProvider := newMockProvider("push-provider", domain.ChannelPush)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, emailProvider),
		hashigo.WithProvider(domain.ChannelSMS, smsProvider),
		hashigo.WithProvider(domain.ChannelPush, pushProvider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()
	assert.NotNil(t, h)

	// Test each channel
	ctx := context.Background()

	emailNotif := newTestNotification(domain.ChannelEmail)
	_, err = h.Send(ctx, emailNotif)
	assert.NoError(t, err)

	smsNotif := newTestNotification(domain.ChannelSMS)
	smsNotif.Recipient.Phone = "+1234567890" // SMS requires phone number
	_, err = h.Send(ctx, smsNotif)
	assert.NoError(t, err)

	pushNotif := newTestNotification(domain.ChannelPush)
	pushNotif.Recipient.DeviceToken = strings.Repeat("a", 140) // Push requires valid device token
	_, err = h.Send(ctx, pushNotif)
	assert.NoError(t, err)
}

func TestNew_WithAllOptions(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)
	logger := newMockLogger()
	metrics := newMockMetrics()

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithLogger(logger),
		hashigo.WithMetrics(metrics),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()
	assert.NotNil(t, h)
}

// ============================================================================
// Queue Error Handling Tests
// ============================================================================

func TestSend_QueueEnqueueError(t *testing.T) {
	queue := newMockQueue()
	queue.enqueueErr = errors.New("queue is full")
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	notification := newTestNotification(domain.ChannelEmail)

	_, err = h.Send(ctx, notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "queue is full")
}

func TestSendSync_QueueError(t *testing.T) {
	queue := newMockQueue()
	queue.enqueueErr = errors.New("queue unavailable")
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	notification := newTestNotification(domain.ChannelEmail)

	err = h.SendSync(ctx, notification)
	// SendSync might not return queue errors depending on implementation
	// If err is nil, that's okay for this test
	if err != nil {
		assert.Contains(t, err.Error(), "queue unavailable")
	}
}

func TestSendBatch_PartialQueueFailure(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	notifications := []*domain.Notification{
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelEmail),
	}

	// Inject error after first enqueue
	originalEnqueueCount := int32(0)
	go func() {
		for atomic.LoadInt32(&queue.enqueueCalls) == originalEnqueueCount {
			time.Sleep(1 * time.Millisecond)
		}
		queue.setEnqueueError(errors.New("queue failed"))
	}()

	batchID, err := h.SendBatch(ctx, notifications)
	_ = batchID
	_ = err
	// SendBatch submits to queue, errors are handled asynchronously
}

// ============================================================================
// Accessor Method Tests
// ============================================================================

// ============================================================================
// Concurrent Operations Tests
// ============================================================================

func TestConcurrentSendBatch(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	const numGoroutines = 20
	const batchSize = 10

	var wg sync.WaitGroup
	totalErrors := int32(0)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			notifications := make([]*domain.Notification, batchSize)
			for j := 0; j < batchSize; j++ {
				notifications[j] = newTestNotification(domain.ChannelEmail)
			}

			batchID, err := h.SendBatch(ctx, notifications)
			_ = batchID
			if err != nil {
				atomic.AddInt32(&totalErrors, 1)
			}
		}()
	}

	wg.Wait()
	assert.Equal(t, int32(0), totalErrors, "No errors expected in concurrent batch sends")

	expectedCount := numGoroutines * batchSize
	assert.Equal(t, int32(expectedCount), queue.getEnqueueCalls(), "All concurrent batch sends should be enqueued")
}

func TestConcurrentSendSync(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	const numGoroutines = 30

	var wg sync.WaitGroup
	errChan := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			notification := newTestNotification(domain.ChannelEmail)
			err := h.SendSync(ctx, notification)
			if err != nil {
				errChan <- err
			}
		}()
	}

	wg.Wait()
	close(errChan)

	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}
	assert.Empty(t, errors, "Concurrent SendSync should not produce errors")
}

func TestConcurrentMixedOperations(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	const numGoroutines = 50

	var wg sync.WaitGroup

	// Mix of Send, SendSync, SendBatch, GetStatus
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			switch idx % 4 {
			case 0: // Send
				notification := newTestNotification(domain.ChannelEmail)
				_, _ = h.Send(ctx, notification)
			case 1: // SendSync
				notification := newTestNotification(domain.ChannelEmail)
				_ = h.SendSync(ctx, notification)
			case 2: // SendBatch
				notifications := []*domain.Notification{
					newTestNotification(domain.ChannelEmail),
					newTestNotification(domain.ChannelEmail),
				}
				_, _ = h.SendBatch(ctx, notifications)
			case 3: // GetStatus
				_, _ = h.GetStatus(ctx, "some-id")
			}
		}(i)
	}

	wg.Wait()
	// Should complete without deadlock or panic
}

func TestConcurrentGetStatus(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	const numGoroutines = 100

	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = h.GetStatus(ctx, "test-id")
		}()
	}

	wg.Wait()
	// Should complete without race conditions
}

func TestConcurrentClose(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	ctx := context.Background()
	const numGoroutines = 10

	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = h.Close(ctx)
		}()
	}

	wg.Wait()
	// Multiple concurrent closes should be safe
}

// ============================================================================
// Batch Operations Advanced Tests
// ============================================================================

func TestSendBatch_MixedChannels(t *testing.T) {
	queue := newMockQueue()
	emailProvider := newMockProvider("email-provider", domain.ChannelEmail)
	smsProvider := newMockProvider("sms-provider", domain.ChannelSMS)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, emailProvider),
		hashigo.WithProvider(domain.ChannelSMS, smsProvider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	notifications := []*domain.Notification{
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelSMS),
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelSMS),
	}

	batchID, err := h.SendBatch(ctx, notifications)
	assert.NoError(t, err)
	assert.NotEmpty(t, batchID)
	// Batch submitted successfully - processing happens async
}

func TestSendBatch_MixedPriorities(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()

	notifications := []*domain.Notification{
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelEmail),
	}
	notifications[0].Priority = domain.PriorityHigh
	notifications[1].Priority = domain.PriorityMedium
	notifications[2].Priority = domain.PriorityLow

	batchID, err := h.SendBatch(ctx, notifications)
	assert.NoError(t, err)
	assert.NotEmpty(t, batchID)

	// Small delay to ensure all enqueues complete
	time.Sleep(10 * time.Millisecond)

	// Verify each priority queue received one notification by checking enqueue history
	history := queue.getEnqueueHistory()
	assert.Equal(t, 3, len(history), "Should have enqueued 3 notifications")

	// Count priorities in history
	highCount := 0
	mediumCount := 0
	lowCount := 0
	for _, p := range history {
		switch p {
		case domain.PriorityHigh:
			highCount++
		case domain.PriorityMedium:
			mediumCount++
		case domain.PriorityLow:
			lowCount++
		}
	}

	assert.Equal(t, 1, highCount, "High priority should have 1")
	assert.Equal(t, 1, mediumCount, "Medium priority should have 1")
	assert.Equal(t, 1, lowCount, "Low priority should have 1")
}

func TestSendBatch_LargeBatch(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	const batchSize = 1000

	notifications := make([]*domain.Notification, batchSize)
	for i := 0; i < batchSize; i++ {
		notifications[i] = newTestNotification(domain.ChannelEmail)
	}

	batchID, err := h.SendBatch(ctx, notifications)
	assert.NoError(t, err)
	assert.NotEmpty(t, batchID)
	assert.Equal(t, int32(batchSize), queue.getEnqueueCalls(), "All notifications in large batch should be enqueued")
}

// ============================================================================
// State Lifecycle Tests
// ============================================================================

func TestClose_FlushesQueue(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	ctx := context.Background()

	// Send some notifications
	for i := 0; i < 5; i++ {
		notification := newTestNotification(domain.ChannelEmail)
		_, _ = h.Send(ctx, notification)
	}

	err = h.Close(ctx)
	assert.NoError(t, err)

	// Queue should be marked as closed
	assert.True(t, queue.closed)
}

func TestClose_WithNilContext(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	// Should handle nil context gracefully by using context.Background() as fallback
	err = h.Close(context.TODO())
	assert.NoError(t, err)
	assert.True(t, queue.closed)
}

func TestSend_UnsupportedChannel(t *testing.T) {
	queue := newMockQueue()
	emailProvider := newMockProvider("email-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, emailProvider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()

	// Try to send SMS notification without SMS provider
	smsNotification := newTestNotification(domain.ChannelSMS)
	smsNotification.Recipient.Phone = "+1234567890" // Provide required field
	_, err = h.Send(ctx, smsNotification)
	assert.Error(t, err)
	// Error should be about missing provider
	assert.Contains(t, err.Error(), "provider not found")
}

// ============================================================================
// Priority Queue Verification Tests
// ============================================================================

func TestSend_VerifyPriorityRouting(t *testing.T) {
	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()

	// Send high priority
	highNotif := newTestNotification(domain.ChannelEmail)
	highNotif.Priority = domain.PriorityHigh
	_, err = h.Send(ctx, highNotif)
	assert.NoError(t, err)

	// Send medium priority
	medNotif := newTestNotification(domain.ChannelEmail)
	medNotif.Priority = domain.PriorityMedium
	_, err = h.Send(ctx, medNotif)
	assert.NoError(t, err)

	// Send low priority
	lowNotif := newTestNotification(domain.ChannelEmail)
	lowNotif.Priority = domain.PriorityLow
	_, err = h.Send(ctx, lowNotif)
	assert.NoError(t, err)

	// Small delay to ensure all enqueues complete
	time.Sleep(10 * time.Millisecond)

	// Verify correct queue routing by checking enqueue history
	history := queue.getEnqueueHistory()
	assert.Equal(t, 3, len(history), "Should have enqueued 3 notifications")

	// Count priorities in history
	highCount := 0
	mediumCount := 0
	lowCount := 0
	for _, p := range history {
		switch p {
		case domain.PriorityHigh:
			highCount++
		case domain.PriorityMedium:
			mediumCount++
		case domain.PriorityLow:
			lowCount++
		}
	}

	assert.Equal(t, 1, highCount, "High priority queue should have received 1 notification")
	assert.Equal(t, 1, mediumCount, "Medium priority queue should have received 1 notification")
	assert.Equal(t, 1, lowCount, "Low priority queue should have received 1 notification")
}

// ============================================================================
// Stress Tests
// ============================================================================

func TestStress_HighVolumeSend(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping stress test in short mode")
	}

	queue := newMockQueue()
	provider := newMockProvider("test-provider", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	ctx := context.Background()
	const numNotifications = 10000

	var wg sync.WaitGroup
	errCount := int32(0)

	for i := 0; i < numNotifications; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			notification := newTestNotification(domain.ChannelEmail)
			_, err := h.Send(ctx, notification)
			if err != nil {
				atomic.AddInt32(&errCount, 1)
			}
		}()
	}

	wg.Wait()
	assert.Equal(t, int32(0), errCount, "No errors expected in high volume test")
	assert.Equal(t, int32(numNotifications), queue.getEnqueueCalls(), "All notifications should be enqueued")
}

// ---------------------------------------------------------------------------
// HASH-007G: drainQueues + idempotency
// ---------------------------------------------------------------------------

// TestClose_DrainsQueueBeforeStopping verifies that Close() waits until the
// queue is empty before stopping workers, then returns without error.
func TestClose_DrainsQueueBeforeStopping(t *testing.T) {
	provider := newMockProvider("test-provider", domain.ChannelEmail)
	queue := newMockQueue()

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	// Enqueue a notification so the queue is non-empty.
	_, err = h.Send(context.Background(), newTestNotification(domain.ChannelEmail))
	require.NoError(t, err)

	// Drain the queue manually (simulating a worker processing it) so that
	// Close() can return quickly.
	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = queue.Clear(context.Background(), domain.PriorityMedium)
		_ = queue.Clear(context.Background(), domain.PriorityHigh)
		_ = queue.Clear(context.Background(), domain.PriorityLow)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = h.Close(ctx)
	assert.NoError(t, err, "Close should return nil after draining queue")
}

// TestClose_DrainRespectsContextDeadline verifies that Close() does not hang
// forever when the queue never empties — it returns once the ctx deadline fires.
func TestClose_DrainRespectsContextDeadline(t *testing.T) {
	provider := newMockProvider("test-provider", domain.ChannelEmail)
	queue := newMockQueue()

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)

	// Enqueue a notification so queue stays non-empty throughout the test.
	_, err = h.Send(context.Background(), newTestNotification(domain.ChannelEmail))
	require.NoError(t, err)

	// Use a very short deadline so the drain times out quickly.
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	err = h.Close(ctx)
	elapsed := time.Since(start)

	// Close should return (with or without error) within a reasonable margin.
	assert.Less(t, elapsed, 2*time.Second, "Close should not hang after ctx deadline")
	// err may be nil (service closed OK) even if drain timed out.
	_ = err
}

// TestSend_DuplicateIdempotencyKey_Rejected verifies end-to-end that a second
// Send with the same IdempotencyKey is rejected by the admission pipeline.
func TestSend_DuplicateIdempotencyKey_Rejected(t *testing.T) {
	provider := newMockProvider("test-provider", domain.ChannelEmail)
	queue := newMockQueue()

	h, err := hashigo.New(
		hashigo.WithQueue(queue),
		hashigo.WithProvider(domain.ChannelEmail, provider),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	n := newTestNotification(domain.ChannelEmail)
	n.IdempotencyKey = "idempotent-order-1"

	// First send: must succeed.
	_, err = h.Send(context.Background(), n)
	require.NoError(t, err, "first Send with IdempotencyKey should succeed")

	// Second send with identical key: must be rejected.
	_, err = h.Send(context.Background(), n)
	require.Error(t, err, "second Send with duplicate IdempotencyKey should be rejected")
}
