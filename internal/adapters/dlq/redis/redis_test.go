package dlq

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRedis(t *testing.T) (*miniredis.Miniredis, *RedisDLQ) {
	mr, err := miniredis.Run()
	require.NoError(t, err)

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	dlq := NewRedisDLQ(client, "test:dlq")
	redisDLQ, ok := dlq.(*RedisDLQ)
	require.True(t, ok)

	return mr, redisDLQ
}

func TestRedisDLQ_Add(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	notification := &domain.Notification{
		ID:       "test-1",
		Channel:  domain.ChannelEmail,
		Priority: domain.PriorityHigh,
		Status:   domain.StatusPending,
	}

	err := dlq.Add(ctx, notification, "max retries exceeded")
	require.NoError(t, err)

	// Verify the notification was added
	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestRedisDLQ_AddMultiple(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	for i := 0; i < 5; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Channel:  domain.ChannelEmail,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}
		err := dlq.Add(ctx, notification, "test reason")
		require.NoError(t, err)
	}

	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 5, count)
}

func TestRedisDLQ_Get(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	notification := &domain.Notification{
		ID:       "test-1",
		Channel:  domain.ChannelSMS,
		Priority: domain.PriorityMedium,
		Status:   domain.StatusFailed,
	}

	_ = dlq.Add(ctx, notification, "provider down")

	retrieved, err := dlq.Get(ctx, "test-1")
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, "test-1", retrieved.ID)
	assert.Equal(t, domain.ChannelSMS, retrieved.Channel)
}

func TestRedisDLQ_GetNotFound(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	retrieved, err := dlq.Get(ctx, "non-existent")
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestRedisDLQ_List(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Add 10 notifications
	for i := 0; i < 10; i++ {
		notification := &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Channel:  domain.ChannelEmail,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}
		_ = dlq.Add(ctx, notification, "test")
	}

	// List first 5
	list, err := dlq.List(ctx, 5, 0)
	require.NoError(t, err)
	assert.Len(t, list, 5)

	// List next 5
	list, err = dlq.List(ctx, 5, 5)
	require.NoError(t, err)
	assert.Len(t, list, 5)

	// List beyond available
	list, err = dlq.List(ctx, 10, 10)
	require.NoError(t, err)
	assert.Len(t, list, 0)
}

func TestRedisDLQ_ListByChannel(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Add notifications for different channels
	for i := 0; i < 3; i++ {
		_ = dlq.Add(ctx, &domain.Notification{
			ID:       fmt.Sprintf("email-%d", i),
			Channel:  domain.ChannelEmail,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}, "test")
	}

	for i := 0; i < 2; i++ {
		_ = dlq.Add(ctx, &domain.Notification{
			ID:       fmt.Sprintf("sms-%d", i),
			Channel:  domain.ChannelSMS,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}, "test")
	}

	// List only email notifications
	emailList, err := dlq.ListByChannel(ctx, domain.ChannelEmail, 10, 0)
	require.NoError(t, err)
	assert.Len(t, emailList, 3)
	for _, n := range emailList {
		assert.Equal(t, domain.ChannelEmail, n.Channel)
	}

	// List only SMS notifications
	smsList, err := dlq.ListByChannel(ctx, domain.ChannelSMS, 10, 0)
	require.NoError(t, err)
	assert.Len(t, smsList, 2)
	for _, n := range smsList {
		assert.Equal(t, domain.ChannelSMS, n.Channel)
	}
}

func TestRedisDLQ_ListByTimeRange(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	now := time.Now()
	past := now.Add(-1 * time.Hour)
	future := now.Add(1 * time.Hour)

	// Add notification with past timestamp
	pastNotif := &domain.Notification{
		ID:        "past-1",
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Status:    domain.StatusFailed,
		CreatedAt: past,
	}
	_ = dlq.Add(ctx, pastNotif, "test")

	// Add notification with current timestamp
	currentNotif := &domain.Notification{
		ID:        "current-1",
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Status:    domain.StatusFailed,
		CreatedAt: now,
	}
	_ = dlq.Add(ctx, currentNotif, "test")

	// Query past to now (should get 2)
	list, err := dlq.ListByTimeRange(ctx, past.Add(-1*time.Minute), now.Add(1*time.Minute), 10, 0)
	require.NoError(t, err)
	assert.Len(t, list, 2)

	// Query only future (should get 0)
	list, err = dlq.ListByTimeRange(ctx, future, future.Add(1*time.Hour), 10, 0)
	require.NoError(t, err)
	assert.Len(t, list, 0)
}

func TestRedisDLQ_Remove(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	notification := &domain.Notification{
		ID:       "test-1",
		Channel:  domain.ChannelEmail,
		Priority: domain.PriorityHigh,
		Status:   domain.StatusFailed,
	}
	_ = dlq.Add(ctx, notification, "test")

	// Remove the notification
	err := dlq.Remove(ctx, "test-1")
	require.NoError(t, err)

	// Verify it's removed
	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	// Get should return nil
	retrieved, err := dlq.Get(ctx, "test-1")
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestRedisDLQ_RemoveNonExistent(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Removing non-existent should not error
	err := dlq.Remove(ctx, "non-existent")
	assert.NoError(t, err)
}

func TestRedisDLQ_Count(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Initially empty
	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	// Add 3 notifications
	for i := 0; i < 3; i++ {
		_ = dlq.Add(ctx, &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Channel:  domain.ChannelEmail,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}, "test")
	}

	count, err = dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 3, count)

	// Remove one
	_ = dlq.Remove(ctx, "test-1")

	count, err = dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, count)
}

func TestRedisDLQ_CountByChannel(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Add 3 email, 2 SMS notifications
	for i := 0; i < 3; i++ {
		_ = dlq.Add(ctx, &domain.Notification{
			ID:       fmt.Sprintf("email-%d", i),
			Channel:  domain.ChannelEmail,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}, "test")
	}

	for i := 0; i < 2; i++ {
		_ = dlq.Add(ctx, &domain.Notification{
			ID:       fmt.Sprintf("sms-%d", i),
			Channel:  domain.ChannelSMS,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}, "test")
	}

	emailCount, err := dlq.CountByChannel(ctx, domain.ChannelEmail)
	require.NoError(t, err)
	assert.Equal(t, 3, emailCount)

	smsCount, err := dlq.CountByChannel(ctx, domain.ChannelSMS)
	require.NoError(t, err)
	assert.Equal(t, 2, smsCount)

	pushCount, err := dlq.CountByChannel(ctx, domain.ChannelPush)
	require.NoError(t, err)
	assert.Equal(t, 0, pushCount)
}

func TestRedisDLQ_Clear(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Add notifications
	for i := 0; i < 5; i++ {
		_ = dlq.Add(ctx, &domain.Notification{
			ID:       fmt.Sprintf("test-%d", i),
			Channel:  domain.ChannelEmail,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}, "test")
	}

	// Clear all
	err := dlq.Clear(ctx)
	require.NoError(t, err)

	// Verify empty
	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestRedisDLQ_Close(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Add some data
	_ = dlq.Add(ctx, &domain.Notification{
		ID:       "test-1",
		Channel:  domain.ChannelEmail,
		Priority: domain.PriorityHigh,
		Status:   domain.StatusFailed,
	}, "test")

	// Close should succeed
	err := dlq.Close()
	require.NoError(t, err)

	// Operations after close should fail
	err = dlq.Add(ctx, &domain.Notification{
		ID:       "test-2",
		Channel:  domain.ChannelEmail,
		Priority: domain.PriorityHigh,
		Status:   domain.StatusFailed,
	}, "test")
	assert.Error(t, err)

	_, err = dlq.Get(ctx, "test-1")
	assert.Error(t, err)

	_, err = dlq.List(ctx, 10, 0)
	assert.Error(t, err)

	_, err = dlq.Count(ctx)
	assert.Error(t, err)

	err = dlq.Remove(ctx, "test-1")
	assert.Error(t, err)

	err = dlq.Clear(ctx)
	assert.Error(t, err)
}

func TestRedisDLQ_DoubleClose(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()

	// First close
	err := dlq.Close()
	require.NoError(t, err)

	// Second close should be idempotent
	err = dlq.Close()
	assert.NoError(t, err)
}

func TestRedisDLQ_ConcurrentAdd(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()
	concurrency := 10
	itemsPerGoroutine := 100

	done := make(chan bool, concurrency)

	for g := 0; g < concurrency; g++ {
		go func(goroutineID int) {
			for i := 0; i < itemsPerGoroutine; i++ {
				notification := &domain.Notification{
					ID:       fmt.Sprintf("g%d-item%d", goroutineID, i),
					Channel:  domain.ChannelEmail,
					Priority: domain.PriorityHigh,
					Status:   domain.StatusFailed,
				}
				_ = dlq.Add(ctx, notification, "concurrent test")
			}
			done <- true
		}(g)
	}

	// Wait for all goroutines
	for g := 0; g < concurrency; g++ {
		<-done
	}

	// Verify count
	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, concurrency*itemsPerGoroutine, count)
}

func TestRedisDLQ_ConcurrentOperations(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Pre-populate with notifications
	for i := 0; i < 50; i++ {
		_ = dlq.Add(ctx, &domain.Notification{
			ID:       fmt.Sprintf("init-%d", i),
			Channel:  domain.ChannelEmail,
			Priority: domain.PriorityHigh,
			Status:   domain.StatusFailed,
		}, "init")
	}

	concurrency := 5
	done := make(chan bool, concurrency*3)

	// Concurrent adds
	for g := 0; g < concurrency; g++ {
		go func(id int) {
			for i := 0; i < 20; i++ {
				_ = dlq.Add(ctx, &domain.Notification{
					ID:       fmt.Sprintf("add-g%d-i%d", id, i),
					Channel:  domain.ChannelEmail,
					Priority: domain.PriorityHigh,
					Status:   domain.StatusFailed,
				}, "test")
			}
			done <- true
		}(g)
	}

	// Concurrent reads
	for g := 0; g < concurrency; g++ {
		go func() {
			for i := 0; i < 20; i++ {
				_, _ = dlq.List(ctx, 10, 0)
				_, _ = dlq.Count(ctx)
			}
			done <- true
		}()
	}

	// Concurrent removes
	for g := 0; g < concurrency; g++ {
		go func(id int) {
			for i := 0; i < 10; i++ {
				_ = dlq.Remove(ctx, fmt.Sprintf("init-%d", i))
			}
			done <- true
		}(g)
	}

	// Wait for all goroutines
	for g := 0; g < concurrency*3; g++ {
		<-done
	}

	// DLQ should still be functional
	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Greater(t, count, 0)
}

func TestRedisDLQ_Retry(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	notification := &domain.Notification{
		ID:         "test-1",
		Channel:    domain.ChannelEmail,
		Priority:   domain.PriorityHigh,
		Status:     domain.StatusFailed,
		RetryCount: 5,
	}
	_ = dlq.Add(ctx, notification, "max retries")

	// Retry should reset the notification
	err := dlq.Retry(ctx, "test-1")
	require.NoError(t, err)

	// Notification should be removed from DLQ
	count, err := dlq.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestRedisDLQ_RetryNonExistent(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Retry non-existent should return error
	err := dlq.Retry(ctx, "non-existent")
	assert.Error(t, err)
}

func TestRedisDLQ_SerializationDeserialization(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	now := time.Now().Truncate(time.Second)

	notification := &domain.Notification{
		ID:           "test-complex",
		Channel:      domain.ChannelEmail,
		Priority:     domain.PriorityHigh,
		Status:       domain.StatusFailed,
		Recipient:    domain.Recipient{Email: "test@example.com", Name: "Test User"},
		Subject:      "Test Subject",
		Body:         "Test Body",
		TemplateID:   "template-1",
		TemplateData: map[string]interface{}{"key": "value"},
		Metadata:     map[string]string{"meta": "data"},
		RetryCount:   3,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	_ = dlq.Add(ctx, notification, "serialization test")

	retrieved, err := dlq.Get(ctx, "test-complex")
	require.NoError(t, err)
	require.NotNil(t, retrieved)

	assert.Equal(t, notification.ID, retrieved.ID)
	assert.Equal(t, notification.Channel, retrieved.Channel)
	assert.Equal(t, notification.Priority, retrieved.Priority)
	assert.Equal(t, notification.Recipient.Email, retrieved.Recipient.Email)
	assert.Equal(t, notification.Subject, retrieved.Subject)
	assert.Equal(t, notification.TemplateID, retrieved.TemplateID)
	assert.Equal(t, notification.RetryCount, retrieved.RetryCount)
}

func TestRedisDLQ_HealthCheck(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()
	defer func() { _ = dlq.Close() }()

	ctx := context.Background()

	// Health check should succeed
	err := dlq.HealthCheck(ctx)
	require.NoError(t, err)
}

func TestRedisDLQ_HealthCheckAfterClose(t *testing.T) {
	mr, dlq := setupTestRedis(t)
	defer mr.Close()

	ctx := context.Background()

	// Close the DLQ
	_ = dlq.Close()

	// Health check after close should fail
	err := dlq.HealthCheck(ctx)
	assert.Error(t, err)
}

func TestRedisDLQ_NewWithEmptyPrefix(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	// Create DLQ with empty prefix - should use default
	dlq := NewRedisDLQ(client, "")
	redisDLQ, ok := dlq.(*RedisDLQ)
	require.True(t, ok)
	defer func() { _ = redisDLQ.Close() }()

	// Verify default prefix is used
	assert.Equal(t, "hashigo:dlq", redisDLQ.prefix)
}
