package hashigo

import (
	"context"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/util/testutil/mocks"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNew_WithDLQRetryWorker verifies DLQ retry worker is started when configured
func TestNew_WithDLQRetryWorker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockDLQ := mocks.NewMockDLQ(ctrl)

	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	mockProvider.EXPECT().Support(domain.ChannelEmail).Return(true).AnyTimes()

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()
	mockQueue.EXPECT().Len(gomock.Any(), gomock.Any()).Return(0, nil).AnyTimes()
	mockQueue.EXPECT().Close().Return(nil).AnyTimes()

	mockDLQ.EXPECT().
		List(gomock.Any(), gomock.Any(), gomock.Any()).
		Return([]*domain.Notification{}, nil).
		AnyTimes()

	h, err := New(
		WithQueue(mockQueue),
		WithProvider(domain.ChannelEmail, mockProvider),
		WithDLQ(mockDLQ),
		WithDLQRetry(),
	)
	require.NoError(t, err)
	require.NotNil(t, h)
	require.NotNil(t, h.dlqWorker, "DLQ retry worker should be initialized")

	assert.True(t, h.dlqWorker.IsRunning(), "DLQ retry worker should be running")

	err = h.Close(context.Background())
	assert.NoError(t, err)

	time.Sleep(100 * time.Millisecond)
	assert.False(t, h.dlqWorker.IsRunning(), "DLQ retry worker should be stopped after close")
}

// TestNew_WithoutDLQRetry verifies DLQ retry worker is not started when not configured
func TestNew_WithoutDLQRetry(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)
	mockDLQ := mocks.NewMockDLQ(ctrl)

	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	mockProvider.EXPECT().Support(domain.ChannelEmail).Return(true).AnyTimes()

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()
	mockQueue.EXPECT().Len(gomock.Any(), gomock.Any()).Return(0, nil).AnyTimes()
	mockQueue.EXPECT().Close().Return(nil).AnyTimes()

	h, err := New(
		WithQueue(mockQueue),
		WithProvider(domain.ChannelEmail, mockProvider),
		WithDLQ(mockDLQ),
	)
	require.NoError(t, err)
	require.NotNil(t, h)
	assert.Nil(t, h.dlqWorker, "DLQ retry worker should NOT be initialized")

	err = h.Close(context.Background())
	assert.NoError(t, err)
}

// TestNew_DLQRetryWithoutDLQ verifies DLQ retry worker is not started without DLQ
func TestNew_DLQRetryWithoutDLQ(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockQueue := mocks.NewMockQueue(ctrl)
	mockProvider := mocks.NewMockProvider(ctrl)

	mockProvider.EXPECT().Name().Return("test-provider").AnyTimes()
	mockProvider.EXPECT().Support(domain.ChannelEmail).Return(true).AnyTimes()

	mockQueue.EXPECT().
		DequeueBlocking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ domain.Priority) (*domain.Notification, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		AnyTimes()
	mockQueue.EXPECT().Len(gomock.Any(), gomock.Any()).Return(0, nil).AnyTimes()
	mockQueue.EXPECT().Close().Return(nil).AnyTimes()

	h, err := New(
		WithQueue(mockQueue),
		WithProvider(domain.ChannelEmail, mockProvider),
		WithDLQRetry(),
	)
	require.NoError(t, err)
	require.NotNil(t, h)
	assert.Nil(t, h.dlqWorker, "DLQ retry worker should NOT be initialized without DLQ")

	err = h.Close(context.Background())
	assert.NoError(t, err)
}
