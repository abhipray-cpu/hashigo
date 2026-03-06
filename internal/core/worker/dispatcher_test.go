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

// TestDispatcher_NewDispatcher creates dispatcher with correct configuration
func TestDispatcher_NewDispatcher(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	config := DispatcherConfig{
		HighPriorityWorkers:   10,
		MediumPriorityWorkers: 5,
		LowPriorityWorkers:    2,
	}

	dispatcher := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   config.HighPriorityWorkers,
		MediumPriorityWorkers: config.MediumPriorityWorkers,
		LowPriorityWorkers:    config.LowPriorityWorkers,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	})

	assert.NotNil(t, dispatcher)
	assert.Equal(t, config.HighPriorityWorkers, dispatcher.config.HighPriorityWorkers)
	assert.Equal(t, config.MediumPriorityWorkers, dispatcher.config.MediumPriorityWorkers)
	assert.Equal(t, config.LowPriorityWorkers, dispatcher.config.LowPriorityWorkers)
	assert.Equal(t, mockQueue, dispatcher.queue)
	assert.Equal(t, mockProvider, dispatcher.provider)
	assert.Equal(t, mockLogger, dispatcher.logger)
	assert.Equal(t, mockMetrics, dispatcher.metrics)
	assert.NotNil(t, dispatcher.pools)
}

// TestDispatcher_Start_CreatesPoolsForAllPriorities verifies all 3 pools are created
func TestDispatcher_Start_CreatesPoolsForAllPriorities(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Expect dispatcher start log
	mockLogger.EXPECT().
		Info(gomock.Any(), "Starting dispatcher", gomock.Any()).
		Times(1)

	// Expect pool start logs
	mockLogger.EXPECT().
		Info(gomock.Any(), "Starting worker pool", gomock.Any()).
		Times(3) // One for each priority

	// Expect provider.Name() from all workers (10+5+2=17 workers)
	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Expect worker logs and metrics
	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	config := DispatcherConfig{
		HighPriorityWorkers:   3,
		MediumPriorityWorkers: 2,
		LowPriorityWorkers:    1,
	}

	dispatcher := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   config.HighPriorityWorkers,
		MediumPriorityWorkers: config.MediumPriorityWorkers,
		LowPriorityWorkers:    config.LowPriorityWorkers,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	})

	ctx := context.Background()
	err := dispatcher.Start(ctx)
	assert.NoError(t, err)

	// Verify all 3 pools are created
	assert.Len(t, dispatcher.pools, 3)
	assert.Contains(t, dispatcher.pools, domain.PriorityHigh)
	assert.Contains(t, dispatcher.pools, domain.PriorityMedium)
	assert.Contains(t, dispatcher.pools, domain.PriorityLow)

	time.Sleep(50 * time.Millisecond)

	err = dispatcher.Stop()
	assert.NoError(t, err)
	// Second stop should also not error (idempotent)
	assert.NoError(t, dispatcher.Stop())
}

// TestDispatcher_Stop_StopsAllPoolsGracefully verifies graceful shutdown
func TestDispatcher_Stop_StopsAllPoolsGracefully(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockQueue.EXPECT().DequeueBlocking(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}).AnyTimes()

	config := DispatcherConfig{
		HighPriorityWorkers:   2,
		MediumPriorityWorkers: 1,
		LowPriorityWorkers:    1,
	}

	dispatcher := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   config.HighPriorityWorkers,
		MediumPriorityWorkers: config.MediumPriorityWorkers,
		LowPriorityWorkers:    config.LowPriorityWorkers,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	})

	ctx := context.Background()
	err := dispatcher.Start(ctx)
	assert.NoError(t, err)

	time.Sleep(50 * time.Millisecond)

	// Stop should complete without hanging
	done := make(chan bool)
	go func() {
		err := dispatcher.Stop()
		assert.NoError(t, err)
		done <- true
	}()

	select {
	case <-done:
		// Success
	case <-time.After(2 * time.Second):
		t.Fatal("Stop() did not complete within timeout")
	}
}

// TestDispatcher_Start_AlreadyRunning returns error if already started
func TestDispatcher_Start_AlreadyRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockQueue.EXPECT().DequeueBlocking(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}).AnyTimes()

	config := DispatcherConfig{
		HighPriorityWorkers:   1,
		MediumPriorityWorkers: 1,
		LowPriorityWorkers:    1,
	}

	dispatcher := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   config.HighPriorityWorkers,
		MediumPriorityWorkers: config.MediumPriorityWorkers,
		LowPriorityWorkers:    config.LowPriorityWorkers,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	})

	ctx := context.Background()
	err := dispatcher.Start(ctx)
	assert.NoError(t, err)

	// Try to start again
	err = dispatcher.Start(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already running")

	err = dispatcher.Stop()
	assert.NoError(t, err)
}

// TestDispatcher_Stop_NotStarted handles stop when not running
func TestDispatcher_Stop_NotStarted(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	config := DispatcherConfig{
		HighPriorityWorkers:   1,
		MediumPriorityWorkers: 1,
		LowPriorityWorkers:    1,
	}

	dispatcher := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   config.HighPriorityWorkers,
		MediumPriorityWorkers: config.MediumPriorityWorkers,
		LowPriorityWorkers:    config.LowPriorityWorkers,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	})

	// Should not panic or hang
	err := dispatcher.Stop()
	assert.NoError(t, err)
}

// TestDispatcher_Stats_ReturnsAggregateStatistics verifies stats collection
func TestDispatcher_Stats_ReturnsAggregateStatistics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	config := DispatcherConfig{
		HighPriorityWorkers:   3,
		MediumPriorityWorkers: 2,
		LowPriorityWorkers:    1,
	}

	dispatcher := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   config.HighPriorityWorkers,
		MediumPriorityWorkers: config.MediumPriorityWorkers,
		LowPriorityWorkers:    config.LowPriorityWorkers,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	})

	stats := dispatcher.Stats()

	assert.NotNil(t, stats)
	assert.Equal(t, 0, stats.ActivePools)  // Not started yet
	assert.Equal(t, 6, stats.TotalWorkers) // 3+2+1
	assert.Equal(t, 3, stats.HighWorkers)
	assert.Equal(t, 2, stats.MediumWorkers)
	assert.Equal(t, 1, stats.LowWorkers)
	assert.False(t, dispatcher.IsRunning())
}

// TestDispatcher_Stats_WhenRunning shows running state
func TestDispatcher_Stats_WhenRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockQueue.EXPECT().DequeueBlocking(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}).AnyTimes()

	config := DispatcherConfig{
		HighPriorityWorkers:   2,
		MediumPriorityWorkers: 1,
		LowPriorityWorkers:    1,
	}

	dispatcher := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   config.HighPriorityWorkers,
		MediumPriorityWorkers: config.MediumPriorityWorkers,
		LowPriorityWorkers:    config.LowPriorityWorkers,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	})

	ctx := context.Background()
	err := dispatcher.Start(ctx)
	assert.NoError(t, err)

	time.Sleep(50 * time.Millisecond)

	stats := dispatcher.Stats()
	assert.True(t, dispatcher.IsRunning())
	assert.Equal(t, 3, stats.ActivePools)
	assert.Equal(t, 4, stats.TotalWorkers)
	assert.Equal(t, 2, stats.HighWorkers)
	assert.Equal(t, 1, stats.MediumWorkers)
	assert.Equal(t, 1, stats.LowWorkers)

	err = dispatcher.Stop()
	assert.NoError(t, err)
}

// TestDispatcher_ProcessesNotifications_AcrossAllPriorities verifies end-to-end
func TestDispatcher_ProcessesNotifications_AcrossAllPriorities(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()

	// Create test notifications
	highNotif := &domain.Notification{ID: "high-1", Priority: domain.PriorityHigh}
	mediumNotif := &domain.Notification{ID: "med-1", Priority: domain.PriorityMedium}
	lowNotif := &domain.Notification{ID: "low-1", Priority: domain.PriorityLow}

	// sendDone is closed once all three provider.Send calls complete, so we
	// cancel the context only after processing finishes (avoids a race where a
	// goroutine is still inside processNotification when the test exits).
	sendWg := &sync.WaitGroup{}
	sendWg.Add(3)
	sendDone := make(chan struct{})
	go func() { sendWg.Wait(); close(sendDone) }()

	// Use Times(1) so each specific expectation is exhausted after one call and
	// gomock falls through to the catch-all for subsequent dequeues.
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(highNotif, nil).
		Times(1)

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityMedium).
		Return(mediumNotif, nil).
		Times(1)

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityLow).
		Return(lowNotif, nil).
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
		Send(gomock.Any(), highNotif).
		DoAndReturn(func(_ context.Context, _ *domain.Notification) error {
			sendWg.Done()
			return nil
		}).
		Times(1)

	mockProvider.EXPECT().
		Send(gomock.Any(), mediumNotif).
		DoAndReturn(func(_ context.Context, _ *domain.Notification) error {
			sendWg.Done()
			return nil
		}).
		Times(1)

	mockProvider.EXPECT().
		Send(gomock.Any(), lowNotif).
		DoAndReturn(func(_ context.Context, _ *domain.Notification) error {
			sendWg.Done()
			return nil
		}).
		Times(1)

	// Expect metrics
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	config := DispatcherConfig{
		HighPriorityWorkers:   1,
		MediumPriorityWorkers: 1,
		LowPriorityWorkers:    1,
	}

	dispatcher := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   config.HighPriorityWorkers,
		MediumPriorityWorkers: config.MediumPriorityWorkers,
		LowPriorityWorkers:    config.LowPriorityWorkers,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
		Metrics:               mockMetrics,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := dispatcher.Start(ctx)
	assert.NoError(t, err)

	// Wait until all three notifications have been processed (or timeout).
	select {
	case <-sendDone:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for notifications to be processed")
	}

	// Cancel context and wait for all workers to exit cleanly.
	cancel()
	err = dispatcher.Stop()
	assert.NoError(t, err)
}
