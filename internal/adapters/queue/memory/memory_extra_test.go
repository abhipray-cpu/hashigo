package queue

import (
	"context"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeNotif(id string) *domain.Notification {
	return &domain.Notification{
		ID:              id,
		Channel:         domain.ChannelEmail,
		Priority:        domain.PriorityMedium,
		Subject:         "Test",
		Body:            "Body",
		Recipient:       domain.Recipient{Email: "a@b.com"},
		Metadata:        make(map[string]string),
		CallbackHeaders: make(map[string]string),
		Attachments:     []domain.Attachment{},
		CC:              []domain.Recipient{},
		BCC:             []domain.Recipient{},
	}
}

func TestMemoryQueue_DequeueBlocking_WithItem(t *testing.T) {
	q := NewMemoryQueue().(*MemoryQueue)
	ctx := context.Background()

	_ = q.Enqueue(ctx, domain.PriorityMedium, makeNotif("n1"))

	n, err := q.DequeueBlocking(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	assert.Equal(t, "n1", n.ID)
}

func TestMemoryQueue_DequeueBlocking_ContextCancel(t *testing.T) {
	q := NewMemoryQueue().(*MemoryQueue)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := q.DequeueBlocking(ctx, domain.PriorityLow)
		done <- err
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		assert.Error(t, err)
	case <-time.After(2 * time.Second):
		t.Error("DequeueBlocking did not return after context cancel")
	}
}

func TestMemoryQueue_LenScoped(t *testing.T) {
	q := NewMemoryQueue().(*MemoryQueue)
	ctx := context.Background()

	_ = q.EnqueueScoped(ctx, "prov-x", domain.PriorityMedium, makeNotif("x1"))
	_ = q.EnqueueScoped(ctx, "prov-x", domain.PriorityMedium, makeNotif("x2"))
	_ = q.EnqueueScoped(ctx, "prov-y", domain.PriorityMedium, makeNotif("y1"))

	total, err := q.LenScoped(ctx, domain.PriorityMedium)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
}

func TestMemoryQueue_LenScoped_Empty(t *testing.T) {
	q := NewMemoryQueue().(*MemoryQueue)
	total, err := q.LenScoped(context.Background(), domain.PriorityHigh)
	require.NoError(t, err)
	assert.Equal(t, 0, total)
}
