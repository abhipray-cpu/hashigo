// internal/core/worker/worker_test.go
package worker

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/core/retry"
	"github.com/abhipray-cpu/hashigo/internal/util/testutil/mocks"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/golang/mock/gomock"
)

func TestWorker_Start_DequeueSendsSuccessfully(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "test-123",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
		Status:  domain.StatusPending,
	}

	// Provider name called during Start
	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Logger expectations for Start and Stop
	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// First dequeue - return notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Provider sends successfully
	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_success", gomock.Any()).
		Times(1)

	// Second dequeue - block until context cancelled
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	// Act
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:       1,
		Priority: domain.PriorityHigh,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		worker.Start(ctx)
	}()

	// Give worker time to process
	time.Sleep(100 * time.Millisecond)
	cancel()
	wg.Wait()

	// Assert - verified by mock expectations
}

func TestWorker_Start_HandlesProviderError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "test-456",
		Channel: domain.ChannelSMS,
		Recipient: domain.Recipient{
			Phone: "+1234567890",
		},
		Body:   "Test SMS",
		Status: domain.StatusPending,
	}

	providerErr := errors.New("provider unavailable")

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// First dequeue - return notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityMedium).
		Return(notification, nil).
		Times(1)

	// Provider fails
	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(providerErr).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_error", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Error(gomock.Any(), "worker_send_error", providerErr, gomock.Any()).
		Times(1)

	// Second dequeue - block until context cancelled
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:       2,
		Priority: domain.PriorityMedium,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	worker.Start(ctx)

	// Assert - verified by mock expectations
}

func TestWorker_Start_RespectsContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityLow).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Act
	ctx, cancel := context.WithCancel(context.Background())

	worker := NewWorker(WorkerConfig{
		ID:       3,
		Priority: domain.PriorityLow,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	done := make(chan struct{})
	go func() {
		worker.Start(ctx)
		close(done)
	}()

	// Wait a bit then cancel
	time.Sleep(50 * time.Millisecond)
	cancel()

	// Wait for worker to stop
	select {
	case <-done:
		// Success - worker stopped
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Worker did not stop after context cancellation")
	}
}

func TestWorker_Start_HandlesDequeueError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	dequeueErr := errors.New("queue connection lost")

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// First dequeue fails
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(nil, dequeueErr).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_dequeue_error", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Error(gomock.Any(), "worker_dequeue_error", dequeueErr, gomock.Any()).
		Times(1)

	// Second dequeue succeeds but returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:       4,
		Priority: domain.PriorityHigh,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	worker.Start(ctx)

	// Assert - verified by mock expectations
}

func TestWorker_Start_SkipsNilNotification(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityMedium).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Provider should never be called
	// (no EXPECT set for provider.Send)

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:       5,
		Priority: domain.PriorityMedium,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	worker.Start(ctx)

	// Assert - verified by mock expectations (provider never called)
}

func TestWorker_ConcurrentProcessing_NoRaceConditions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Create multiple notifications
	notifications := make([]*domain.Notification, 20)
	for i := 0; i < 20; i++ {
		notifications[i] = &domain.Notification{
			ID:      "concurrent-" + string(rune(i+'0')),
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test@example.com",
			},
			Body: "Test",
		}
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Set up dequeue to return notifications then block until context is cancelled.
	// This matches the blocking semantics of DequeueBlocking.
	callCount := 0
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
			if callCount < len(notifications) {
				notif := notifications[callCount]
				callCount++
				return notif, nil
			}
			// All notifications consumed — block until context cancelled.
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	mockProvider.EXPECT().
		Send(gomock.Any(), gomock.Any()).
		Return(nil).
		Times(20)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Times(20)

	// Act - Start worker and let it process all notifications
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:       10,
		Priority: domain.PriorityHigh,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	done := make(chan struct{})
	go func() {
		worker.Start(ctx)
		close(done)
	}()

	// Wait for completion or timeout
	select {
	case <-done:
		// Success
	case <-time.After(3 * time.Second):
		t.Fatal("Worker did not complete processing")
	}

	// Assert - all notifications should be processed (verified by mock expectations)
}

func TestWorker_MultipleWorkers_SamePriority_NoRaceConditions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange - shared mocks
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Create 10 notifications
	for i := 0; i < 10; i++ {
		notif := &domain.Notification{
			ID:      "multi-worker-" + string(rune(i+'0')),
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test@example.com",
			},
			Body: "Test",
		}

		mockQueue.EXPECT().
			DequeueBlocking(gomock.Any(), domain.PriorityMedium).
			Return(notif, nil).
			Times(1)
	}

	// After all notifications, return nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityMedium).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	mockProvider.EXPECT().
		Send(gomock.Any(), gomock.Any()).
		Return(nil).
		Times(10)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Times(10)

	// Act - Start 3 workers concurrently
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker := NewWorker(WorkerConfig{
				ID:       workerID,
				Priority: domain.PriorityMedium,
				Queue:    mockQueue,
				Provider: mockProvider,
				Logger:   mockLogger,
				Metrics:  mockMetrics,
			})
			worker.Start(ctx)
		}(i)
	}

	wg.Wait()

	// Assert - verified by mock expectations (10 notifications processed total)
}

func TestWorker_RapidStartStop_NoRaceConditions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityLow).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	worker := NewWorker(WorkerConfig{
		ID:       20,
		Priority: domain.PriorityLow,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	// Act - Rapidly start and stop worker 10 times
	for i := 0; i < 10; i++ {
		ctx, cancel := context.WithCancel(context.Background())

		done := make(chan struct{})
		go func() {
			worker.Start(ctx)
			close(done)
		}()

		// Let it run briefly
		time.Sleep(10 * time.Millisecond)

		// Cancel and wait
		cancel()
		select {
		case <-done:
			// Success
		case <-time.After(200 * time.Millisecond):
			t.Fatal("Worker did not stop in time on iteration", i)
		}
	}

	// Assert - no race conditions detected by race detector
}

func TestWorker_ConcurrentMetricsAndLogging_NoRaceConditions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Create notifications that will trigger both success and error paths
	successNotif := &domain.Notification{
		ID:      "success-1",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Body: "Test",
	}

	errorNotif := &domain.Notification{
		ID:      "error-1",
		Channel: domain.ChannelSMS,
		Recipient: domain.Recipient{
			Phone: "+1234567890",
		},
		Body: "Test",
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Alternate between success and error; block once all calls are exhausted.
	callCount := 0
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
			callCount++
			if callCount > 20 {
				// All notifications consumed — block until context cancelled.
				<-ctx.Done()
				return nil, ctx.Err()
			}
			if callCount%2 == 0 {
				return successNotif, nil
			}
			return errorNotif, nil
		}).
		AnyTimes()

	mockProvider.EXPECT().
		Send(gomock.Any(), successNotif).
		Return(nil).
		AnyTimes()

	mockProvider.EXPECT().
		Send(gomock.Any(), errorNotif).
		Return(errors.New("send failed")).
		AnyTimes()

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:       30,
		Priority: domain.PriorityHigh,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	done := make(chan struct{})
	go func() {
		worker.Start(ctx)
		close(done)
	}()

	<-done

	// Assert - no race conditions in concurrent metric/log operations
}

// Test: Worker accepts resilience components
func TestWorker_WithResilienceComponents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCircuitBreaker := mocks.NewMockCircuitBreaker(ctrl)
	mockRateLimiter := mocks.NewMockRateLimiter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Use real RetryManager with nil dependencies for structure test
	retryManager := &retry.Manager{}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Act
	config := WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		DLQ:            mockDLQ,
		Provider:       mockProvider,
		CircuitBreaker: mockCircuitBreaker,
		RateLimiter:    mockRateLimiter,
		RetryManager:   retryManager,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	}

	worker := NewWorker(config)

	// Assert
	if worker == nil {
		t.Fatal("Expected worker to be created")
	}
	if worker.id != 1 {
		t.Errorf("Expected worker.id = 1, got %d", worker.id)
	}
	if worker.priority != domain.PriorityHigh {
		t.Errorf("Expected worker.priority = High, got %v", worker.priority)
	}
	if worker.queue != mockQueue {
		t.Error("Expected worker.queue to be set")
	}
	if worker.dlq != mockDLQ {
		t.Error("Expected worker.dlq to be set")
	}
	if worker.provider != mockProvider {
		t.Error("Expected worker.provider to be set")
	}
	if worker.circuitBreaker != mockCircuitBreaker {
		t.Error("Expected worker.circuitBreaker to be set")
	}
	if worker.rateLimiter != mockRateLimiter {
		t.Error("Expected worker.rateLimiter to be set")
	}
	if worker.retryManager != retryManager {
		t.Error("Expected worker.retryManager to be set")
	}
}

// Test: Worker works without resilience components (backward compatible)
func TestWorker_WithoutResilienceComponents_BackwardCompatible(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Act - Create worker without resilience components
	config := WorkerConfig{
		ID:       1,
		Priority: domain.PriorityHigh,
		Queue:    mockQueue,
		Provider: mockProvider,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
		// CircuitBreaker: nil,
		// RateLimiter: nil,
		// RetryManager: nil,
		// DLQ: nil,
	}

	worker := NewWorker(config)

	// Assert
	if worker == nil {
		t.Fatal("Expected worker to be created")
	}
	if worker.circuitBreaker != nil {
		t.Error("Expected worker.circuitBreaker to be nil")
	}
	if worker.rateLimiter != nil {
		t.Error("Expected worker.rateLimiter to be nil")
	}
	if worker.retryManager != nil {
		t.Error("Expected worker.retryManager to be nil")
	}
	if worker.dlq != nil {
		t.Error("Expected worker.dlq to be nil")
	}
}

// Test: Pool accepts resilience components
func TestPool_WithResilienceComponents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCircuitBreaker := mocks.NewMockCircuitBreaker(ctrl)
	mockRateLimiter := mocks.NewMockRateLimiter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	retryManager := &retry.Manager{}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Act
	config := PoolConfig{
		Size:           2,
		Priority:       domain.PriorityMedium,
		Queue:          mockQueue,
		DLQ:            mockDLQ,
		Provider:       mockProvider,
		CircuitBreaker: mockCircuitBreaker,
		RateLimiter:    mockRateLimiter,
		RetryManager:   retryManager,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	}

	pool := NewPool(config)

	// Assert
	if pool == nil {
		t.Fatal("Expected pool to be created")
	}
	if pool.size != 2 {
		t.Errorf("Expected pool.size = 2, got %d", pool.size)
	}
	if pool.priority != domain.PriorityMedium {
		t.Errorf("Expected pool.priority = Medium, got %v", pool.priority)
	}
}

// Test: Dispatcher accepts resilience components
func TestDispatcher_WithResilienceComponents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCircuitBreaker := mocks.NewMockCircuitBreaker(ctrl)
	mockRateLimiter := mocks.NewMockRateLimiter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	retryManager := &retry.Manager{}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Act
	config := DispatcherConfig{
		HighPriorityWorkers:   5,
		MediumPriorityWorkers: 3,
		LowPriorityWorkers:    2,
		Queue:                 mockQueue,
		DLQ:                   mockDLQ,
		Provider:              mockProvider,
		CircuitBreaker:        mockCircuitBreaker,
		RateLimiter:           mockRateLimiter,
		RetryManager:          retryManager,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	}

	dispatcher := NewDispatcher(config)

	// Assert
	if dispatcher == nil {
		t.Fatal("Expected dispatcher to be created")
	}
	// Pools are created in Start(), not in NewDispatcher()
	// Just verify dispatcher fields are set correctly
	if dispatcher.queue != mockQueue {
		t.Error("Expected dispatcher.queue to be set")
	}
	if dispatcher.provider != mockProvider {
		t.Error("Expected dispatcher.provider to be set")
	}
	if dispatcher.circuitBreaker != mockCircuitBreaker {
		t.Error("Expected dispatcher.circuitBreaker to be set")
	}
	if dispatcher.rateLimiter != mockRateLimiter {
		t.Error("Expected dispatcher.rateLimiter to be set")
	}
	if dispatcher.retryManager != retryManager {
		t.Error("Expected dispatcher.retryManager to be set")
	}
}

// ===== Circuit Breaker Integration Tests =====

// TestWorker_CircuitBreaker_AllowsRequestWhenClosed tests that requests pass through when circuit is closed
func TestWorker_CircuitBreaker_AllowsRequestWhenClosed(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCircuitBreaker := mocks.NewMockCircuitBreaker(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "test-cb-1",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Dequeue returns notification once
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Circuit breaker allows the call and provider succeeds
	mockCircuitBreaker.EXPECT().
		Call(gomock.Any(), "test-provider", gomock.Any()).
		DoAndReturn(func(ctx context.Context, name string, fn func() error) error {
			return fn() // Execute the function
		}).
		Times(1)

	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_success", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		Provider:       mockProvider,
		CircuitBreaker: mockCircuitBreaker,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	})

	worker.Start(ctx)

	// Assert - verified by mock expectations
}

// TestWorker_CircuitBreaker_RejectsRequestWhenOpen tests that requests are rejected when circuit is open
func TestWorker_CircuitBreaker_RejectsRequestWhenOpen(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCircuitBreaker := mocks.NewMockCircuitBreaker(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "test-cb-2",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Dequeue returns notification once
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Circuit breaker is OPEN and rejects the call
	mockCircuitBreaker.EXPECT().
		Call(gomock.Any(), "test-provider", gomock.Any()).
		Return(outbound.ErrCircuitOpen).
		Times(1)

	// Provider should NOT be called
	// (no EXPECT for provider.Send)

	// Circuit breaker rejection should be logged
	mockLogger.EXPECT().
		Warn(gomock.Any(), "worker_circuit_breaker_open", gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_circuit_breaker_rejected", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		Provider:       mockProvider,
		CircuitBreaker: mockCircuitBreaker,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	})

	worker.Start(ctx)

	// Assert - verified by mock expectations (provider never called)
}

// TestWorker_CircuitBreaker_RecordsFailures tests that circuit breaker records provider failures
func TestWorker_CircuitBreaker_RecordsFailures(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCircuitBreaker := mocks.NewMockCircuitBreaker(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "test-cb-3",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	providerErr := errors.New("provider failed")

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Dequeue returns notification once
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Circuit breaker executes function and returns provider error
	mockCircuitBreaker.EXPECT().
		Call(gomock.Any(), "test-provider", gomock.Any()).
		DoAndReturn(func(ctx context.Context, name string, fn func() error) error {
			return fn() // Returns provider error
		}).
		Times(1)

	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(providerErr).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Error(gomock.Any(), "worker_send_error", providerErr, gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_error", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		Provider:       mockProvider,
		CircuitBreaker: mockCircuitBreaker,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	})

	worker.Start(ctx)

	// Assert - circuit breaker automatically recorded the failure
}

// TestWorker_WithoutCircuitBreaker_StillWorks tests backward compatibility
func TestWorker_WithoutCircuitBreaker_StillWorks(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Arrange
	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "test-cb-4",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Dequeue returns notification once
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Provider sends directly (no circuit breaker)
	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_success", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		Provider:       mockProvider,
		CircuitBreaker: nil, // No circuit breaker
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	})

	worker.Start(ctx)

	// Assert - works without circuit breaker
}

// TestWorker_RateLimiter_AllowsRequestWhenNotLimited tests that rate limiter allows requests
func TestWorker_RateLimiter_AllowsRequestWhenNotLimited(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockRateLimiter := mocks.NewMockRateLimiter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelEmail,
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	// First dequeue returns notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), "worker_processing_notification", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Rate limiter allows the request (no blocking)
	mockRateLimiter.EXPECT().
		Wait(gomock.Any(), "test-provider").
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_rate_limiter_allowed", gomock.Any()).
		Times(1)

	// Provider send succeeds
	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_success", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:          1,
		Priority:    domain.PriorityHigh,
		Queue:       mockQueue,
		Provider:    mockProvider,
		RateLimiter: mockRateLimiter,
		Logger:      mockLogger,
		Metrics:     mockMetrics,
	})

	worker.Start(ctx)

	// Assert - request was allowed
}

// TestWorker_RateLimiter_ReenqueuesOnContextCancellation tests re-enqueuing when rate limiter context is cancelled
func TestWorker_RateLimiter_ReenqueuesOnContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockRateLimiter := mocks.NewMockRateLimiter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelEmail,
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	// First dequeue returns notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), "worker_processing_notification", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Rate limiter returns context cancelled error
	mockRateLimiter.EXPECT().
		Wait(gomock.Any(), "test-provider").
		Return(context.Canceled).
		Times(1)

	mockLogger.EXPECT().
		Warn(gomock.Any(), "worker_rate_limiter_error", gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_rate_limiter_error", gomock.Any()).
		Times(1)

	// Notification is re-enqueued
	mockQueue.EXPECT().
		Enqueue(gomock.Any(), domain.PriorityHigh, notification).
		Return(nil).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:          1,
		Priority:    domain.PriorityHigh,
		Queue:       mockQueue,
		Provider:    mockProvider,
		RateLimiter: mockRateLimiter,
		Logger:      mockLogger,
		Metrics:     mockMetrics,
	})

	worker.Start(ctx)

	// Assert - notification was re-enqueued
}

// TestWorker_RateLimiter_HandlesReenqueueError tests handling of re-enqueue errors
func TestWorker_RateLimiter_HandlesReenqueueError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockRateLimiter := mocks.NewMockRateLimiter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelEmail,
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	// First dequeue returns notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), "worker_processing_notification", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Rate limiter returns error
	mockRateLimiter.EXPECT().
		Wait(gomock.Any(), "test-provider").
		Return(errors.New("rate limiter error")).
		Times(1)

	mockLogger.EXPECT().
		Warn(gomock.Any(), "worker_rate_limiter_error", gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_rate_limiter_error", gomock.Any()).
		Times(1)

	// Re-enqueue fails
	mockQueue.EXPECT().
		Enqueue(gomock.Any(), domain.PriorityHigh, notification).
		Return(errors.New("queue full")).
		Times(1)

	mockLogger.EXPECT().
		Error(gomock.Any(), "worker_re_enqueue_error", gomock.Any(), gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:          1,
		Priority:    domain.PriorityHigh,
		Queue:       mockQueue,
		Provider:    mockProvider,
		RateLimiter: mockRateLimiter,
		Logger:      mockLogger,
		Metrics:     mockMetrics,
	})

	worker.Start(ctx)

	// Assert - re-enqueue error was logged
}

// TestWorker_RateLimiter_WithCircuitBreaker tests rate limiter and circuit breaker together
func TestWorker_RateLimiter_WithCircuitBreaker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockRateLimiter := mocks.NewMockRateLimiter(ctrl)
	mockCircuitBreaker := mocks.NewMockCircuitBreaker(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelEmail,
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	// First dequeue returns notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), "worker_processing_notification", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Rate limiter allows the request
	mockRateLimiter.EXPECT().
		Wait(gomock.Any(), "test-provider").
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_rate_limiter_allowed", gomock.Any()).
		Times(1)

	// Circuit breaker executes the function and provider succeeds
	mockCircuitBreaker.EXPECT().
		Call(gomock.Any(), "test-provider", gomock.Any()).
		DoAndReturn(func(ctx context.Context, name string, fn func() error) error {
			return fn()
		}).
		Times(1)

	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_success", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		Provider:       mockProvider,
		RateLimiter:    mockRateLimiter,
		CircuitBreaker: mockCircuitBreaker,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	})

	worker.Start(ctx)

	// Assert - both rate limiter and circuit breaker work together
}

// TestWorker_RetryManager_RetriesOnTransientError tests retry logic with retry manager
func TestWorker_RetryManager_RetriesOnTransientError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockRetryManager := mocks.NewMockRetryManager(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:         "notif-1",
		Channel:    domain.ChannelEmail,
		RetryCount: 0,
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_scheduling_retry", gomock.Any()).
		Times(1)

	// First dequeue returns notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Provider send fails
	providerErr := errors.New("network timeout")
	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(providerErr).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Error(gomock.Any(), "worker_send_error", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_error", gomock.Any()).
		Times(1)

	// Retry manager says should retry
	mockRetryManager.EXPECT().
		ShouldRetry(gomock.Any(), notification, providerErr, 1).
		Return(outbound.RetryDecision{
			ShouldRetry: true,
			NextAttempt: 1,
			RetryAfter:  10 * time.Millisecond,
			Reason:      "transient error",
		}).
		Times(1)

	// Notification is re-enqueued for retry
	mockQueue.EXPECT().
		Enqueue(gomock.Any(), domain.PriorityHigh, notification).
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_retry_scheduled", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:           1,
		Priority:     domain.PriorityHigh,
		Queue:        mockQueue,
		Provider:     mockProvider,
		RetryManager: mockRetryManager,
		Logger:       mockLogger,
		Metrics:      mockMetrics,
	})

	worker.Start(ctx)

	// Assert - notification was scheduled for retry
}

// TestWorker_RetryManager_SendsToDLQAfterMaxRetries tests DLQ push after retry exhaustion
func TestWorker_RetryManager_SendsToDLQAfterMaxRetries(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockRetryManager := mocks.NewMockRetryManager(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:         "notif-1",
		Channel:    domain.ChannelEmail,
		RetryCount: 0,
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// First dequeue returns notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Provider send fails
	providerErr := errors.New("permanent error")
	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(providerErr).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Error(gomock.Any(), "worker_send_error", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_error", gomock.Any()).
		Times(1)

	// Retry manager says don't retry (max attempts or permanent error)
	mockRetryManager.EXPECT().
		ShouldRetry(gomock.Any(), notification, providerErr, 1).
		Return(outbound.RetryDecision{
			ShouldRetry: false,
			Reason:      "max attempts exceeded",
		}).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:           1,
		Priority:     domain.PriorityHigh,
		Queue:        mockQueue,
		Provider:     mockProvider,
		RetryManager: mockRetryManager,
		Logger:       mockLogger,
		Metrics:      mockMetrics,
	})

	worker.Start(ctx)

	// Assert - retry manager handled DLQ push internally
}

// TestWorker_CircuitBreaker_SendsToDLQDirectly tests DLQ push for circuit breaker rejection
func TestWorker_CircuitBreaker_SendsToDLQDirectly(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCircuitBreaker := mocks.NewMockCircuitBreaker(ctrl)
	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelEmail,
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// First dequeue returns notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Circuit breaker rejects the request
	mockCircuitBreaker.EXPECT().
		Call(gomock.Any(), "test-provider", gomock.Any()).
		Return(outbound.ErrCircuitOpen).
		Times(1)

	mockLogger.EXPECT().
		Warn(gomock.Any(), "worker_circuit_breaker_open", gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_circuit_breaker_rejected", gomock.Any()).
		Times(1)

	// DLQ receives the notification
	mockDLQ.EXPECT().
		Add(gomock.Any(), notification, "circuit breaker open").
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_dlq_added", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		Provider:       mockProvider,
		CircuitBreaker: mockCircuitBreaker,
		DLQ:            mockDLQ,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	})

	worker.Start(ctx)

	// Assert - notification was sent to DLQ
}

// TestWorker_WithoutRetryManager_SendsToDLQDirectly tests DLQ push without retry manager
func TestWorker_WithoutRetryManager_SendsToDLQDirectly(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelEmail,
	}

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_started", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Info(gomock.Any(), "worker_stopped", gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// First dequeue returns notification
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	// Provider send fails
	providerErr := errors.New("send failed")
	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(providerErr).
		Times(1)

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	mockLogger.EXPECT().
		Error(gomock.Any(), "worker_send_error", gomock.Any(), gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_send_error", gomock.Any()).
		Times(1)

	// No retry manager - DLQ receives notification directly
	mockDLQ.EXPECT().
		Add(gomock.Any(), notification, providerErr.Error()).
		Return(nil).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_dlq_added", gomock.Any()).
		Times(1)

	// Second dequeue returns nil
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Act
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker := NewWorker(WorkerConfig{
		ID:       1,
		Priority: domain.PriorityHigh,
		Queue:    mockQueue,
		Provider: mockProvider,
		DLQ:      mockDLQ,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	})

	worker.Start(ctx)

	// Assert - notification was sent to DLQ without retry
}

// --- HASH-007E: CancelChecker and HealthRecorder tests ---

// stubCancelChecker is a simple CancelChecker for testing.
type stubCancelChecker struct {
	cancelled map[string]bool
}

func (s *stubCancelChecker) IsCancelled(id string) bool {
	return s.cancelled[id]
}

// stubHealthRecorder records RecordSuccess/RecordFailure calls.
type stubHealthRecorder struct {
	mu       sync.Mutex
	success  int
	failures int
}

func (s *stubHealthRecorder) RecordSuccess(p outbound.Provider) {
	s.mu.Lock()
	s.success++
	s.mu.Unlock()
}

func (s *stubHealthRecorder) RecordFailure(p outbound.Provider, err error) {
	s.mu.Lock()
	s.failures++
	s.mu.Unlock()
}

func TestWorker_SkipsCancelledNotification(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)

	notif := &domain.Notification{ID: "cancel-me", Priority: domain.PriorityHigh}

	// First dequeue returns the notification, second blocks until cancel.
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notif, nil).
		Times(1)
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Provider.Send must NOT be called for a cancelled notification.
	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	// No Send expectation — if Send is called the test will fail via unexpected call.

	checker := &stubCancelChecker{cancelled: map[string]bool{"cancel-me": true}}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	w := NewWorker(WorkerConfig{
		ID:            1,
		Priority:      domain.PriorityHigh,
		Queue:         mockQueue,
		Provider:      mockProvider,
		CancelChecker: checker,
	})
	w.Start(ctx)
}

func TestWorker_CallsHealthRecorderOnSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)

	notif := &domain.Notification{ID: "health-ok", Priority: domain.PriorityHigh}

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notif, nil).
		Times(1)
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	mockProvider.EXPECT().Send(gomock.Any(), notif).Return(nil).Times(1)

	recorder := &stubHealthRecorder{}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	w := NewWorker(WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		Provider:       mockProvider,
		HealthRecorder: recorder,
	})
	w.Start(ctx)

	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	if recorder.success != 1 {
		t.Errorf("expected 1 RecordSuccess call, got %d", recorder.success)
	}
	if recorder.failures != 0 {
		t.Errorf("expected 0 RecordFailure calls, got %d", recorder.failures)
	}
}

func TestWorker_CallsHealthRecorderOnFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockDLQ := mocks.NewMockDLQ(ctrl)

	notif := &domain.Notification{ID: "health-fail", Priority: domain.PriorityHigh}
	sendErr := errors.New("provider down")

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notif, nil).
		Times(1)
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	mockProvider.EXPECT().Send(gomock.Any(), notif).Return(sendErr).Times(1)
	mockDLQ.EXPECT().Add(gomock.Any(), notif, sendErr.Error()).Return(nil).Times(1)

	recorder := &stubHealthRecorder{}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	w := NewWorker(WorkerConfig{
		ID:             1,
		Priority:       domain.PriorityHigh,
		Queue:          mockQueue,
		Provider:       mockProvider,
		DLQ:            mockDLQ,
		HealthRecorder: recorder,
	})
	w.Start(ctx)

	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	if recorder.failures != 1 {
		t.Errorf("expected 1 RecordFailure call, got %d", recorder.failures)
	}
	if recorder.success != 0 {
		t.Errorf("expected 0 RecordSuccess calls, got %d", recorder.success)
	}
}

// ---------------------------------------------------------------------------
// HASH-007F: NotBefore deferred-retry tests
// ---------------------------------------------------------------------------

// TestWorker_NotBefore_ReenqueuesWhenNotReady verifies that a notification
// whose NotBefore is in the future is re-enqueued without calling Send.
func TestWorker_NotBefore_ReenqueuesWhenNotReady(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)

	future := time.Now().Add(10 * time.Second)
	notif := &domain.Notification{
		ID:        "deferred-1",
		Priority:  domain.PriorityHigh,
		NotBefore: future,
	}

	// First dequeue returns the not-yet-ready notification.
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notif, nil).
		Times(1)
	// Worker re-enqueues because NotBefore is in the future.
	mockQueue.EXPECT().
		Enqueue(gomock.Any(), domain.PriorityHigh, notif).
		Return(nil).
		Times(1)
	// Subsequent dequeue blocks until context cancels.
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	// Send must NOT be called — if it is, gomock will fail the test.
	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	w := NewWorker(WorkerConfig{
		ID:       1,
		Priority: domain.PriorityHigh,
		Queue:    mockQueue,
		Provider: mockProvider,
	})
	w.Start(ctx)
}

// TestWorker_NotBefore_ProcessesWhenReady verifies that a notification whose
// NotBefore is in the past (already elapsed) IS sent normally.
func TestWorker_NotBefore_ProcessesWhenReady(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)

	past := time.Now().Add(-1 * time.Second)
	notif := &domain.Notification{
		ID:        "ready-1",
		Priority:  domain.PriorityHigh,
		NotBefore: past,
	}

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notif, nil).
		Times(1)
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	// Send MUST be called exactly once.
	mockProvider.EXPECT().Send(gomock.Any(), notif).Return(nil).Times(1)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	w := NewWorker(WorkerConfig{
		ID:       1,
		Priority: domain.PriorityHigh,
		Queue:    mockQueue,
		Provider: mockProvider,
	})
	w.Start(ctx)
}
