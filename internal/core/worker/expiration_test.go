package worker

import (
	"context"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/util/testutil/mocks"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

// TestWorker_SkipsExpiredNotification verifies that expired notifications are skipped
func TestWorker_SkipsExpiredNotification(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Create an expired notification (expired 1 hour ago)
	expiresAt := time.Now().Add(-1 * time.Hour)
	expiredNotification := &domain.Notification{
		ID: "expired-123",
		Recipient: domain.Recipient{
			Email: "user@example.com",
		},
		Subject:   "Test",
		Body:      "This notification is expired",
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		ExpiresAt: &expiresAt,
	}

	// Mock queue to return expired notification then block
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(expiredNotification, nil).
		Times(1)

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	// Mock provider name
	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Expect logger to log expiration warning
	mockLogger.EXPECT().
		Warn(gomock.Any(), "worker_notification_expired", gomock.Any()).
		Times(1)

	// Expect logger for worker start
	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Expect metrics for expired notification
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_notification_expired", gomock.Any()).
		Times(1)

	// Expect other metrics
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordGauge(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Provider.Send should NOT be called for expired notification
	mockProvider.EXPECT().
		Send(gomock.Any(), gomock.Any()).
		Times(0)

	// Create worker
	config := WorkerConfig{
		Queue:    mockQueue,
		Provider: mockProvider,
		Priority: domain.PriorityHigh,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	}

	worker := NewWorker(config)
	require.NotNil(t, worker)

	// Start worker
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker.Start(ctx)

	// Wait for context to timeout
	<-ctx.Done()

	// Verify provider was never called (notification was dropped)
}

// TestWorker_ProcessesNonExpiredNotification verifies non-expired notifications are processed
func TestWorker_ProcessesNonExpiredNotification(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Create a valid notification (expires in 1 hour)
	expiresAt := time.Now().Add(1 * time.Hour)
	validNotification := &domain.Notification{
		ID: "valid-123",
		Recipient: domain.Recipient{
			Email: "user@example.com",
		},
		Subject:   "Test",
		Body:      "This notification is valid",
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		ExpiresAt: &expiresAt,
	}

	// Mock queue to return valid notification then block
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(validNotification, nil).
		Times(1)

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Mock provider name
	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Provider.Send SHOULD be called for valid notification
	mockProvider.EXPECT().
		Send(gomock.Any(), validNotification).
		Return(nil).
		Times(1)

	// Expect success metrics (worker doesn't track success separately, just send duration)
	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	// Allow other metric calls
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordGauge(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Create worker
	config := WorkerConfig{
		Queue:    mockQueue,
		Provider: mockProvider,
		Priority: domain.PriorityHigh,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	}

	worker := NewWorker(config)
	require.NotNil(t, worker)

	// Start worker
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker.Start(ctx)

	// Wait for context to timeout
	<-ctx.Done()
}

// TestWorker_ProcessesNotificationWithoutExpiration verifies notifications without expiration are processed
func TestWorker_ProcessesNotificationWithoutExpiration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Create a notification without expiration
	notification := &domain.Notification{
		ID: "no-expiry-123",
		Recipient: domain.Recipient{
			Email: "user@example.com",
		},
		Subject:   "Test",
		Body:      "This notification has no expiration",
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		ExpiresAt: nil, // No expiration
	}

	// Mock queue to return notification then block
	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		Return(notification, nil).
		Times(1)

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), domain.PriorityHigh).
		DoAndReturn(func(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()

	// Mock provider name
	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Provider.Send SHOULD be called for notification without expiration
	mockProvider.EXPECT().
		Send(gomock.Any(), notification).
		Return(nil).
		Times(1)

	// Expect success metrics (worker doesn't track success separately, just send duration)
	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	// Allow other metric calls
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordGauge(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Create worker
	config := WorkerConfig{
		Queue:    mockQueue,
		Provider: mockProvider,
		Priority: domain.PriorityHigh,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	}

	worker := NewWorker(config)
	require.NotNil(t, worker)

	// Start worker
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	worker.Start(ctx)

	// Wait for context to timeout
	<-ctx.Done()
}

// TestWorker_MixedExpiredAndValidNotifications verifies mixed batch handling
func TestWorker_MixedExpiredAndValidNotifications(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Create expired notification
	expiredTime := time.Now().Add(-1 * time.Hour)
	expiredNotification := &domain.Notification{
		ID: "expired-123",
		Recipient: domain.Recipient{
			Email: "user1@example.com",
		},
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		ExpiresAt: &expiredTime,
	}

	// Create valid notification
	validTime := time.Now().Add(1 * time.Hour)
	validNotification := &domain.Notification{
		ID: "valid-123",
		Recipient: domain.Recipient{
			Email: "user2@example.com",
		},
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		ExpiresAt: &validTime,
	}

	// Mock queue to return expired then valid notification
	gomock.InOrder(
		mockQueue.EXPECT().
			DequeueBlocking(gomock.Any(), domain.PriorityHigh).
			Return(expiredNotification, nil),
		mockQueue.EXPECT().
			DequeueBlocking(gomock.Any(), domain.PriorityHigh).
			Return(validNotification, nil),
		mockQueue.EXPECT().
			DequeueBlocking(gomock.Any(), domain.PriorityHigh).
			DoAndReturn(func(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			}).
			AnyTimes(),
	)

	mockProvider.EXPECT().
		Name().
		Return("test-provider").
		AnyTimes()

	// Expect expiration warning for first notification
	mockLogger.EXPECT().
		Warn(gomock.Any(), "worker_notification_expired", gomock.Any()).
		Times(1)

	// Expect expired metric
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "worker_notification_expired", gomock.Any()).
		Times(1)

	// Provider.Send should be called ONLY for valid notification
	mockProvider.EXPECT().
		Send(gomock.Any(), validNotification).
		Return(nil).
		Times(1)

	// Expect success metrics for valid notification (worker doesn't track success separately, just send duration)
	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), "worker_send_duration", gomock.Any(), gomock.Any()).
		Times(1)

	// Allow other metric calls
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Warn(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordGauge(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Allow other calls
	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Info(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockLogger.EXPECT().
		Debug(gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	mockMetrics.EXPECT().
		RecordGauge(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	// Create worker
	config := WorkerConfig{
		Queue:    mockQueue,
		Provider: mockProvider,
		Priority: domain.PriorityHigh,
		Logger:   mockLogger,
		Metrics:  mockMetrics,
	}

	worker := NewWorker(config)
	require.NotNil(t, worker)

	// Start worker
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	worker.Start(ctx)

	// Wait for context to timeout
	<-ctx.Done()
}
