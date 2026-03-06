// Package worker contains extra tests for DLQRetryWorker.processNotification
// and Dispatcher.NewDispatcher covering previously uncovered branches.
package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/util/testutil/mocks"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helper: build a standard non-expired notification
func makeNotif(id string) *domain.Notification {
	return &domain.Notification{
		ID:       id,
		Channel:  domain.ChannelEmail,
		Priority: domain.PriorityMedium,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
	}
}

// ─── processNotification: expired notification ──────────────────────────────

func TestDLQRetryWorker_ProcessNotification_Expired(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)

	past := time.Now().Add(-time.Hour)
	n := makeNotif("expired-1")
	n.ExpiresAt = &past

	// DLQ.Remove must be called to clean up the expired entry
	mockDLQ.EXPECT().Remove(gomock.Any(), "expired-1").Return(nil).Times(1)

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:    mockDLQ,
		Router: mockRouter,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
}

func TestDLQRetryWorker_ProcessNotification_Expired_RemoveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	past := time.Now().Add(-time.Hour)
	n := makeNotif("expired-2")
	n.ExpiresAt = &past

	mockDLQ.EXPECT().Remove(gomock.Any(), "expired-2").Return(errors.New("remove error")).Times(1)
	mockLogger.EXPECT().Warn(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:    mockDLQ,
		Router: mockRouter,
		Logger: mockLogger,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
	// no panic — error is logged and execution continues
}

// ─── processNotification: routing failure ────────────────────────────────────

func TestDLQRetryWorker_ProcessNotification_RouteFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	n := makeNotif("route-fail")

	mockRouter.EXPECT().RouteWithContext(gomock.Any(), n).Return(nil, errors.New("no route")).Times(1)
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:     mockDLQ,
		Router:  mockRouter,
		Logger:  mockLogger,
		Metrics: mockMetrics,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
}

// ─── processNotification: circuit breaker open ──────────────────────────────

func TestDLQRetryWorker_ProcessNotification_CircuitOpen(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCB := mocks.NewMockCircuitBreaker(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	n := makeNotif("cb-open")

	mockRouter.EXPECT().RouteWithContext(gomock.Any(), n).Return(mockProvider, nil).Times(1)
	mockProvider.EXPECT().Name().Return("prov").AnyTimes()
	mockCB.EXPECT().State("prov").Return(outbound.CircuitOpen).Times(1)
	mockLogger.EXPECT().Warn(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:            mockDLQ,
		Router:         mockRouter,
		CircuitBreaker: mockCB,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
}

// ─── processNotification: rate limiter blocks ────────────────────────────────

func TestDLQRetryWorker_ProcessNotification_RateLimited(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCB := mocks.NewMockCircuitBreaker(ctrl)
	mockRL := mocks.NewMockRateLimiter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	n := makeNotif("rl-block")

	mockRouter.EXPECT().RouteWithContext(gomock.Any(), n).Return(mockProvider, nil).Times(1)
	mockProvider.EXPECT().Name().Return("prov").AnyTimes()
	mockCB.EXPECT().State("prov").Return(outbound.CircuitClosed).Times(1)
	mockRL.EXPECT().Allow(gomock.Any(), "prov").Return(false, nil).Times(1)
	mockLogger.EXPECT().Warn(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:            mockDLQ,
		Router:         mockRouter,
		CircuitBreaker: mockCB,
		RateLimiter:    mockRL,
		Logger:         mockLogger,
		Metrics:        mockMetrics,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
}

func TestDLQRetryWorker_ProcessNotification_RateLimiterError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockCB := mocks.NewMockCircuitBreaker(ctrl)
	mockRL := mocks.NewMockRateLimiter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	n := makeNotif("rl-err")

	mockRouter.EXPECT().RouteWithContext(gomock.Any(), n).Return(mockProvider, nil).Times(1)
	mockProvider.EXPECT().Name().Return("prov").AnyTimes()
	mockCB.EXPECT().State("prov").Return(outbound.CircuitClosed).Times(1)
	mockRL.EXPECT().Allow(gomock.Any(), "prov").Return(false, errors.New("limiter error")).Times(1)
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:            mockDLQ,
		Router:         mockRouter,
		CircuitBreaker: mockCB,
		RateLimiter:    mockRL,
		Logger:         mockLogger,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
}

// ─── processNotification: send succeeded ────────────────────────────────────

func TestDLQRetryWorker_ProcessNotification_SendSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	n := makeNotif("send-ok")

	mockRouter.EXPECT().RouteWithContext(gomock.Any(), n).Return(mockProvider, nil).Times(1)
	mockProvider.EXPECT().Name().Return("prov").AnyTimes()
	mockProvider.EXPECT().Send(gomock.Any(), n).Return(nil).Times(1)
	mockDLQ.EXPECT().Remove(gomock.Any(), "send-ok").Return(nil).Times(1)
	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:     mockDLQ,
		Router:  mockRouter,
		Logger:  mockLogger,
		Metrics: mockMetrics,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
}

func TestDLQRetryWorker_ProcessNotification_SendSuccess_RemoveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	n := makeNotif("send-ok-rm-err")

	mockRouter.EXPECT().RouteWithContext(gomock.Any(), n).Return(mockProvider, nil).Times(1)
	mockProvider.EXPECT().Name().Return("prov").AnyTimes()
	mockProvider.EXPECT().Send(gomock.Any(), n).Return(nil).Times(1)
	mockDLQ.EXPECT().Remove(gomock.Any(), "send-ok-rm-err").Return(errors.New("remove failed")).Times(1)
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:    mockDLQ,
		Router: mockRouter,
		Logger: mockLogger,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
}

// ─── processNotification: send failed, dlq.Update error ─────────────────────

func TestDLQRetryWorker_ProcessNotification_SendFail_UpdateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	n := makeNotif("send-fail-upd-err")

	mockRouter.EXPECT().RouteWithContext(gomock.Any(), n).Return(mockProvider, nil).Times(1)
	mockProvider.EXPECT().Name().Return("prov").AnyTimes()
	mockProvider.EXPECT().Send(gomock.Any(), n).Return(errors.New("send error")).Times(1)
	mockDLQ.EXPECT().Update(gomock.Any(), gomock.Any()).Return(errors.New("update error")).Times(1)
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:     mockDLQ,
		Router:  mockRouter,
		Logger:  mockLogger,
		Metrics: mockMetrics,
	})
	w.ctx = context.Background()
	w.processNotification(context.Background(), n)
}

// ─── Dispatcher: NewDispatcher with zero-value worker counts ─────────────────

func TestDispatcher_NewDispatcher_DefaultWorkerCounts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)

	d := NewDispatcher(DispatcherConfig{
		Queue: mockQueue,
		// All worker counts zero → should use defaults
	})
	require.NotNil(t, d)
	assert.Equal(t, 10, d.config.HighPriorityWorkers)
	assert.Equal(t, 5, d.config.MediumPriorityWorkers)
	assert.Equal(t, 2, d.config.LowPriorityWorkers)
}

// ─── Dispatcher.Start: with logger ───────────────────────────────────────────

func TestDispatcher_Start_WithLogger(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// The dispatcher starts pools that immediately try to dequeue — let queue block
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).AnyTimes()

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()

	d := NewDispatcher(DispatcherConfig{
		HighPriorityWorkers:   1,
		MediumPriorityWorkers: 1,
		LowPriorityWorkers:    1,
		Queue:                 mockQueue,
		Provider:              mockProvider,
		Logger:                mockLogger,
	})

	err := d.Start(context.Background())
	require.NoError(t, err)
	assert.True(t, d.IsRunning())

	err = d.Stop()
	assert.NoError(t, err)
}

// ─── DLQRetryWorker: Start/Stop with logger and metrics ──────────────────────

func TestDLQRetryWorker_Start_WithLoggerAndMetrics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().RecordGauge(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockDLQ.EXPECT().List(gomock.Any(), 100, 0).Return([]*domain.Notification{}, nil).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:          mockDLQ,
		Router:       mockRouter,
		Logger:       mockLogger,
		Metrics:      mockMetrics,
		PollInterval: 10 * time.Millisecond,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := w.Start(ctx)
	require.NoError(t, err)
	assert.True(t, w.IsRunning())

	<-ctx.Done()
	err = w.Stop()
	assert.NoError(t, err)
}

// ─── DLQRetryWorker.processEligibleNotifications: DLQ list error ─────────────

func TestDLQRetryWorker_ProcessEligible_ListError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockRouter := mocks.NewMockProviderRouter(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockDLQ.EXPECT().List(gomock.Any(), 100, 0).Return(nil, errors.New("list error")).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	w := NewDLQRetryWorker(DLQRetryConfig{
		DLQ:          mockDLQ,
		Router:       mockRouter,
		Logger:       mockLogger,
		Metrics:      mockMetrics,
		PollInterval: 10 * time.Millisecond,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	require.NoError(t, w.Start(ctx))
	<-ctx.Done()
	_ = w.Stop()
}
