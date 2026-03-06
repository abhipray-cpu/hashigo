package retry

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"github.com/abhipray-cpu/hashigo/internal/util/testutil/mocks"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// TestManager_ShouldRetry_TransientError verifies transient errors are retried
func TestManager_ShouldRetry_TransientError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Expect no DLQ operations for transient errors
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   1 * time.Second,
		MaxDelay:    30 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-1",
		Priority: domain.PriorityHigh,
	}

	// Transient HTTP 503 error
	err := &HTTPError{StatusCode: 503, Message: "Service Unavailable"}

	result := manager.ShouldRetry(context.Background(), notification, err, 1)

	assert.True(t, result.ShouldRetry)
	assert.Equal(t, 1, result.NextAttempt)
	assert.Greater(t, result.RetryAfter, time.Duration(0))
	assert.Equal(t, int(ErrorCategoryTransient), result.ErrorCategory)
}

// TestManager_ShouldRetry_PermanentError verifies permanent errors go to DLQ
func TestManager_ShouldRetry_PermanentError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Expect DLQ enqueue for permanent error
	mockDLQ.EXPECT().
		Add(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).
		Times(1)

	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(1)
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   1 * time.Second,
		MaxDelay:    30 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-2",
		Priority: domain.PriorityHigh,
	}

	// Permanent HTTP 400 error
	err := &HTTPError{StatusCode: 400, Message: "Bad Request"}

	result := manager.ShouldRetry(context.Background(), notification, err, 1)

	assert.False(t, result.ShouldRetry)
	assert.Equal(t, int(ErrorCategoryPermanent), result.ErrorCategory)
	assert.Contains(t, result.Reason, "permanent")
}

// TestManager_ShouldRetry_MaxAttemptsExceeded verifies max attempts enforcement
func TestManager_ShouldRetry_MaxAttemptsExceeded(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	// Expect DLQ enqueue when max attempts exceeded
	mockDLQ.EXPECT().
		Add(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).
		Times(1)

	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(1)
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 3,
		BaseDelay:   1 * time.Second,
		MaxDelay:    30 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-3",
		Priority: domain.PriorityHigh,
	}

	// Transient error but exceeded max attempts
	err := &HTTPError{StatusCode: 503, Message: "Service Unavailable"}

	result := manager.ShouldRetry(context.Background(), notification, err, 4)

	assert.False(t, result.ShouldRetry)
	assert.Contains(t, result.Reason, "max attempts")
}

// TestManager_ShouldRetry_RateLimitWithRetryAfter verifies rate limit handling
func TestManager_ShouldRetry_RateLimitWithRetryAfter(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   1 * time.Second,
		MaxDelay:    30 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-4",
		Priority: domain.PriorityHigh,
	}

	// Rate limit with specific retry-after
	err := &HTTPError{
		StatusCode: 429,
		Message:    "Rate Limit Exceeded",
		RetryAfter: 60 * time.Second,
	}

	result := manager.ShouldRetry(context.Background(), notification, err, 1)

	assert.True(t, result.ShouldRetry)
	assert.Equal(t, 60*time.Second, result.RetryAfter)
	assert.Equal(t, int(ErrorCategoryRateLimit), result.ErrorCategory)
}

// TestManager_ExecuteWithRetry_SuccessFirstAttempt verifies immediate success
func TestManager_ExecuteWithRetry_SuccessFirstAttempt(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), "retry.success", gomock.Any()).Times(1)
	mockMetrics.EXPECT().RecordDuration(gomock.Any(), "retry.duration", gomock.Any(), gomock.Any()).Times(1)

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    1 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-5",
		Priority: domain.PriorityHigh,
	}

	callCount := 0
	operation := func(ctx context.Context) error {
		callCount++
		return nil // Success on first attempt
	}

	err := manager.ExecuteWithRetry(context.Background(), notification, operation)

	assert.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

// TestManager_ExecuteWithRetry_SuccessAfterRetries verifies retry logic works
func TestManager_ExecuteWithRetry_SuccessAfterRetries(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Warn(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   50 * time.Millisecond,
		MaxDelay:    500 * time.Millisecond,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-6",
		Priority: domain.PriorityHigh,
	}

	callCount := 0
	operation := func(ctx context.Context) error {
		callCount++
		if callCount < 3 {
			return &HTTPError{StatusCode: 503, Message: "Service Unavailable"}
		}
		return nil // Success on 3rd attempt
	}

	err := manager.ExecuteWithRetry(context.Background(), notification, operation)

	assert.NoError(t, err)
	assert.Equal(t, 3, callCount)
}

// TestManager_ExecuteWithRetry_PermanentFailure verifies DLQ on permanent error
func TestManager_ExecuteWithRetry_PermanentFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockDLQ.EXPECT().Add(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).Times(1)
	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   50 * time.Millisecond,
		MaxDelay:    500 * time.Millisecond,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-7",
		Priority: domain.PriorityHigh,
	}

	callCount := 0
	permanentErr := &HTTPError{StatusCode: 400, Message: "Bad Request"}
	operation := func(ctx context.Context) error {
		callCount++
		return permanentErr
	}

	err := manager.ExecuteWithRetry(context.Background(), notification, operation)

	assert.Error(t, err)
	assert.Equal(t, permanentErr, err)
	assert.Equal(t, 1, callCount) // Should not retry permanent errors
}

// TestManager_ExecuteWithRetry_MaxAttemptsExhausted verifies exhaustion handling
func TestManager_ExecuteWithRetry_MaxAttemptsExhausted(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockDLQ.EXPECT().Add(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).Times(1)
	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Warn(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 3,
		BaseDelay:   50 * time.Millisecond,
		MaxDelay:    500 * time.Millisecond,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-8",
		Priority: domain.PriorityHigh,
	}

	callCount := 0
	transientErr := &HTTPError{StatusCode: 503, Message: "Service Unavailable"}
	operation := func(ctx context.Context) error {
		callCount++
		return transientErr // Always fails
	}

	err := manager.ExecuteWithRetry(context.Background(), notification, operation)

	assert.Error(t, err)
	assert.Equal(t, 3, callCount) // Should try MaxAttempts times
}

// TestManager_ExecuteWithRetry_ContextCancellation verifies context handling
func TestManager_ExecuteWithRetry_ContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Warn(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 10,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    1 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-9",
		Priority: domain.PriorityHigh,
	}

	ctx, cancel := context.WithCancel(context.Background())

	callCount := 0
	operation := func(ctx context.Context) error {
		callCount++
		if callCount == 2 {
			cancel() // Cancel after 2nd attempt
		}
		return &HTTPError{StatusCode: 503, Message: "Service Unavailable"}
	}

	err := manager.ExecuteWithRetry(ctx, notification, operation)

	assert.Error(t, err)
	assert.True(t, callCount >= 2) // Should stop after cancellation
	assert.True(t, callCount < 10) // Should not complete all attempts
}

// TestManager_RecordAttempt verifies attempt tracking
func TestManager_RecordAttempt(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "retry.attempt", gomock.Any()).
		Times(1)

	mockMetrics.EXPECT().
		IncrementCounter(gomock.Any(), "retry.attempt.transient", gomock.Any()).
		Times(1)

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   1 * time.Second,
		MaxDelay:    30 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-10",
		Priority: domain.PriorityHigh,
	}

	err := &HTTPError{StatusCode: 503, Message: "Service Unavailable"}

	manager.RecordAttempt(context.Background(), notification, err, 2)
}

// TestManager_CalculateDelay verifies delay calculation with backoff
func TestManager_CalculateDelay(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   2 * time.Second,
		MaxDelay:    60 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	testCases := []struct {
		attempt     int
		minExpected time.Duration
		maxExpected time.Duration
	}{
		{1, 1800 * time.Millisecond, 2200 * time.Millisecond}, // ~2s ± 10%
		{2, 3600 * time.Millisecond, 4400 * time.Millisecond}, // ~4s ± 10%
		{3, 7200 * time.Millisecond, 8800 * time.Millisecond}, // ~8s ± 10%
		{6, 54 * time.Second, 60 * time.Second},               // Capped at 60s
	}

	for _, tc := range testCases {
		delay := manager.CalculateDelay(tc.attempt, ErrorCategoryTransient)
		assert.GreaterOrEqual(t, delay, tc.minExpected)
		assert.LessOrEqual(t, delay, tc.maxExpected)
	}
}

// TestManager_ShouldRetry_DLQError verifies DLQ failure handling
func TestManager_ShouldRetry_DLQError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	dlqErr := errors.New("DLQ connection failed")
	mockDLQ.EXPECT().
		Add(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(dlqErr).
		Times(1)

	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(2) // Original error + DLQ error
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   1 * time.Second,
		MaxDelay:    30 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-11",
		Priority: domain.PriorityHigh,
	}

	err := &HTTPError{StatusCode: 400, Message: "Bad Request"}

	result := manager.ShouldRetry(context.Background(), notification, err, 1)

	assert.False(t, result.ShouldRetry)
	// Should still mark as non-retryable even if DLQ fails
}

// TestNewManager verifies constructor with defaults
func TestNewManager(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   2 * time.Second,
		MaxDelay:    60 * time.Second,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	assert.NotNil(t, manager)
	assert.Equal(t, 5, manager.maxAttempts)
	assert.NotNil(t, manager.backoff)
	assert.NotNil(t, manager.dlq)
	assert.NotNil(t, manager.logger)
	assert.NotNil(t, manager.metrics)
}

// TestManager_ExecuteWithRetry_TimeoutError verifies timeout handling
func TestManager_ExecuteWithRetry_TimeoutError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDLQ := mocks.NewMockDLQ(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)
	mockMetrics := mocks.NewMockMetrics(ctrl)

	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Warn(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().IncrementCounter(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockMetrics.EXPECT().RecordDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	config := ManagerConfig{
		MaxAttempts: 5,
		BaseDelay:   50 * time.Millisecond,
		MaxDelay:    500 * time.Millisecond,
	}

	manager := NewManager(config, mockDLQ, mockLogger, mockMetrics)

	notification := &domain.Notification{
		ID:       "test-12",
		Priority: domain.PriorityHigh,
	}

	callCount := 0
	operation := func(ctx context.Context) error {
		callCount++
		if callCount < 3 {
			return errors.New("request timeout")
		}
		return nil
	}

	err := manager.ExecuteWithRetry(context.Background(), notification, operation)

	assert.NoError(t, err)
	assert.Equal(t, 3, callCount)
}
