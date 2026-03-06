package worker

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"github.com/abhipray-cpu/hashigo/internal/util/testutil/mocks"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// TestWorkerPool_NewPool creates a pool with correct configuration
func TestWorkerPool_NewPool(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	config := &PoolConfig{
		WorkersPerPriority: map[domain.Priority]int{
			domain.PriorityHigh:   3,
			domain.PriorityMedium: 5,
		},
	}

	pool := NewPool(PoolConfig{
		WorkersPerPriority: config.WorkersPerPriority,
		Queue:              mockQueue,
		Provider:           mockProvider,
		Logger:             mockLogger,
		Metrics:            mockMetrics,
	})

	assert.NotNil(t, pool)
	assert.NotNil(t, pool.config)
	assert.Equal(t, mockQueue, pool.queue)
	assert.Equal(t, mockProvider, pool.provider)
	assert.Equal(t, mockLogger, pool.logger)
	assert.Equal(t, mockMetrics, pool.metrics)
}

// TestWorkerPool_Start_CreatesWorkersForEachPriority verifies workers are created per priority
func TestWorkerPool_Start_CreatesWorkersForEachPriority(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Expect pool start log
	mockLogger.EXPECT().
		Info(gomock.Any(), "Starting worker pool", gomock.Any()).
		Times(1)

	// Expect provider.Name() calls from workers
	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Expect worker metrics
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Expect worker start logs: 2 high + 3 medium = 5 workers
	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		MinTimes(5)

	// Expect worker info logs (started and stopped)
	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Workers will attempt to dequeue but we'll cancel context quickly
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	config := &PoolConfig{
		WorkersPerPriority: map[domain.Priority]int{
			domain.PriorityHigh:   2,
			domain.PriorityMedium: 3,
		},
	}

	pool := NewPool(PoolConfig{
		WorkersPerPriority: config.WorkersPerPriority,
		Queue:              mockQueue,
		Provider:           mockProvider,
		Logger:             mockLogger,
		Metrics:            mockMetrics,
	})

	ctx, cancel := context.WithCancel(context.Background())

	err := pool.Start(ctx)
	assert.NoError(t, err)

	// Give workers time to start
	time.Sleep(50 * time.Millisecond)

	cancel()
	pool.Stop()
}

// TestWorkerPool_Stop_GracefullyStopsAllWorkers verifies graceful shutdown
func TestWorkerPool_Stop_GracefullyStopsAllWorkers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	config := &PoolConfig{
		WorkersPerPriority: map[domain.Priority]int{
			domain.PriorityHigh: 2,
		},
	}

	pool := NewPool(PoolConfig{
		WorkersPerPriority: config.WorkersPerPriority,
		Queue:              mockQueue,
		Provider:           mockProvider,
		Logger:             mockLogger,
		Metrics:            mockMetrics,
	})

	ctx := context.Background()
	err := pool.Start(ctx)
	assert.NoError(t, err)

	time.Sleep(50 * time.Millisecond)

	// Stop should complete without hanging
	done := make(chan bool)
	go func() {
		pool.Stop()
		done <- true
	}()

	select {
	case <-done:
		// Success
	case <-time.After(2 * time.Second):
		t.Fatal("Stop() did not complete within timeout")
	}
}

// TestWorkerPool_Start_AlreadyRunning returns error if already started
func TestWorkerPool_Start_AlreadyRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockQueue.EXPECT().DequeueBlocking(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}).AnyTimes()

	config := &PoolConfig{
		WorkersPerPriority: map[domain.Priority]int{
			domain.PriorityHigh: 1,
		},
	}

	pool := NewPool(PoolConfig{
		WorkersPerPriority: config.WorkersPerPriority,
		Queue:              mockQueue,
		Provider:           mockProvider,
		Logger:             mockLogger,
		Metrics:            mockMetrics,
	})

	ctx := context.Background()
	err := pool.Start(ctx)
	assert.NoError(t, err)

	// Try to start again
	err = pool.Start(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already running")

	pool.Stop()
}

// TestWorkerPool_Stop_NotStarted handles stop when not running
func TestWorkerPool_Stop_NotStarted(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	config := &PoolConfig{
		WorkersPerPriority: map[domain.Priority]int{
			domain.PriorityHigh: 1,
		},
	}

	pool := NewPool(PoolConfig{
		WorkersPerPriority: config.WorkersPerPriority,
		Queue:              mockQueue,
		Provider:           mockProvider,
		Logger:             mockLogger,
		Metrics:            mockMetrics,
	})

	// Should not panic or hang
	pool.Stop()
}

// TestWorkerPool_ConcurrentStartStop tests race conditions in pool lifecycle
func TestWorkerPool_ConcurrentStartStop_NoRaceConditions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockQueue.EXPECT().DequeueBlocking(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}).AnyTimes()

	config := &PoolConfig{
		WorkersPerPriority: map[domain.Priority]int{
			domain.PriorityHigh: 2,
		},
	}

	pool := NewPool(PoolConfig{
		WorkersPerPriority: config.WorkersPerPriority,
		Queue:              mockQueue,
		Provider:           mockProvider,
		Logger:             mockLogger,
		Metrics:            mockMetrics,
	})

	var wg sync.WaitGroup
	ctx := context.Background()

	// Try concurrent starts
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = pool.Start(ctx)
		}()
	}

	// Try concurrent stops
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
			pool.Stop()
		}()
	}

	wg.Wait()
}

// TestWorkerPool_ProcessesNotifications_WithMultiplePriorities verifies end-to-end processing
func TestWorkerPool_ProcessesNotifications_WithMultiplePriorities(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	// Create test notifications
	highPriorityNotif := &domain.Notification{
		ID:       "high-1",
		Priority: domain.PriorityHigh,
	}
	mediumPriorityNotif := &domain.Notification{
		ID:       "medium-1",
		Priority: domain.PriorityMedium,
	}

	// sendDone is closed once both provider.Send calls complete, so we can
	// cancel the context only after processing finishes (avoiding a race where
	// a goroutine is still inside processNotification when the test exits).
	var sendOnce sync.Once
	sendWg := &sync.WaitGroup{}
	sendWg.Add(2)
	sendDone := make(chan struct{})
	go func() { sendWg.Wait(); sendOnce.Do(func() { close(sendDone) }) }()

	// Use Times(1) so the expectation is exhausted after one call and gomock
	// falls through to the catch-all for subsequent dequeues.
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(highPriorityNotif, nil).
		Times(1)

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityMedium).
		Return(mediumPriorityNotif, nil).
		Times(1)

	// Catch-all: block until context is cancelled.
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	// Expect sends — signal sendWg so we know when processing is complete.
	// Times(1) ensures the expectation is exhausted after one call (no loop).
	mockProvider.EXPECT().
		Send(gomock.Any(), highPriorityNotif).
		DoAndReturn(func(_ context.Context, _ *domain.Notification) error {
			sendWg.Done()
			return nil
		}).
		Times(1)

	mockProvider.EXPECT().
		Send(gomock.Any(), mediumPriorityNotif).
		DoAndReturn(func(_ context.Context, _ *domain.Notification) error {
			sendWg.Done()
			return nil
		}).
		Times(1)

	// Expect all metrics calls
	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	config := &PoolConfig{
		WorkersPerPriority: map[domain.Priority]int{
			domain.PriorityHigh:   1,
			domain.PriorityMedium: 1,
		},
	}

	pool := NewPool(PoolConfig{
		WorkersPerPriority: config.WorkersPerPriority,
		Queue:              mockQueue,
		Provider:           mockProvider,
		Logger:             mockLogger,
		Metrics:            mockMetrics,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := pool.Start(ctx)
	assert.NoError(t, err)

	// Wait until both notifications have been processed (or timeout).
	select {
	case <-sendDone:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for notifications to be processed")
	}

	// Cancel context and wait for all workers to exit cleanly.
	cancel()
	pool.Stop()
}
