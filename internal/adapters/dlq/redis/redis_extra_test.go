package dlq

import (
	"context"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockQueue is a minimal in-memory Queue for testing Retry with a real queue.
type mockQueue struct {
	items []*domain.Notification
}

func (m *mockQueue) Enqueue(_ context.Context, _ domain.Priority, n *domain.Notification) error {
	m.items = append(m.items, n)
	return nil
}
func (m *mockQueue) Dequeue(ctx context.Context, p domain.Priority) (*domain.Notification, error) {
	return nil, nil
}
func (m *mockQueue) DequeueBlocking(ctx context.Context, p domain.Priority) (*domain.Notification, error) {
	return nil, nil
}
func (m *mockQueue) Peek(ctx context.Context, p domain.Priority) (*domain.Notification, error) {
	return nil, nil
}
func (m *mockQueue) Len(ctx context.Context, p domain.Priority) (int, error) { return 0, nil }
func (m *mockQueue) Clear(ctx context.Context, p domain.Priority) error      { return nil }
func (m *mockQueue) Close() error                                            { return nil }
func (m *mockQueue) HealthCheck(ctx context.Context) error                   { return nil }

var _ outbound.Queue = (*mockQueue)(nil)

func setupTestRedisWithQueue(t *testing.T, q outbound.Queue) (*miniredis.Miniredis, *RedisDLQ) {
	t.Helper()
	mr, err := miniredis.Run()
	require.NoError(t, err)

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	dlq := NewRedisDLQWithQueue(client, "test:dlq2", q)
	redisDLQ, ok := dlq.(*RedisDLQ)
	require.True(t, ok)
	t.Cleanup(func() {
		_ = redisDLQ.Close()
		mr.Close()
	})
	return mr, redisDLQ
}

func addNotification(t *testing.T, dlq *RedisDLQ, id string, channel domain.Channel) {
	t.Helper()
	n := &domain.Notification{
		ID:       id,
		Channel:  channel,
		Priority: domain.PriorityMedium,
		Subject:  "Test",
		Body:     "Body",
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Metadata:        make(map[string]string),
		CallbackHeaders: make(map[string]string),
		Attachments:     []domain.Attachment{},
		CC:              []domain.Recipient{},
		BCC:             []domain.Recipient{},
	}
	err := dlq.Add(context.Background(), n, "test reason")
	require.NoError(t, err)
}

func TestNewRedisDLQWithQueue(t *testing.T) {
	q := &mockQueue{}
	_, dlq := setupTestRedisWithQueue(t, q)
	assert.NotNil(t, dlq)
	assert.Equal(t, q, dlq.queue)
}

func TestNewRedisDLQWithQueue_EmptyPrefix(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	dlq := NewRedisDLQWithQueue(client, "", nil)
	assert.NotNil(t, dlq)
}

func TestRedisDLQ_Update(t *testing.T) {
	_, dlq := setupTestRedisWithQueue(t, nil)
	addNotification(t, dlq, "upd-1", domain.ChannelEmail)

	n, err := dlq.Get(context.Background(), "upd-1")
	require.NoError(t, err)
	require.NotNil(t, n)

	n.Subject = "Updated Subject"
	err = dlq.Update(context.Background(), n)
	assert.NoError(t, err)

	n2, err := dlq.Get(context.Background(), "upd-1")
	require.NoError(t, err)
	assert.Equal(t, "Updated Subject", n2.Subject)
}

func TestRedisDLQ_CountByChannel_Extra(t *testing.T) {
	_, dlq := setupTestRedisWithQueue(t, nil)
	addNotification(t, dlq, "cbc-1", domain.ChannelEmail)
	addNotification(t, dlq, "cbc-2", domain.ChannelEmail)
	addNotification(t, dlq, "cbc-3", domain.ChannelSMS)

	count, err := dlq.CountByChannel(context.Background(), domain.ChannelEmail)
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	count2, err := dlq.CountByChannel(context.Background(), domain.ChannelSMS)
	require.NoError(t, err)
	assert.Equal(t, 1, count2)
}

func TestRedisDLQ_Retry_WithQueue(t *testing.T) {
	q := &mockQueue{}
	_, dlq := setupTestRedisWithQueue(t, q)
	addNotification(t, dlq, "retry-1", domain.ChannelEmail)

	err := dlq.Retry(context.Background(), "retry-1")
	assert.NoError(t, err)
	assert.Len(t, q.items, 1)

	// Notification should be removed from DLQ
	n, err := dlq.Get(context.Background(), "retry-1")
	require.NoError(t, err)
	assert.Nil(t, n)
}

func TestRedisDLQ_Retry_WithoutQueue(t *testing.T) {
	_, dlq := setupTestRedisWithQueue(t, nil)
	addNotification(t, dlq, "retry-2", domain.ChannelEmail)

	err := dlq.Retry(context.Background(), "retry-2")
	assert.NoError(t, err)
}

func TestRedisDLQ_Retry_NotFound(t *testing.T) {
	_, dlq := setupTestRedisWithQueue(t, nil)
	err := dlq.Retry(context.Background(), "does-not-exist")
	assert.Error(t, err)
}
