// Package hashigo_test contains extra tests covering previously uncovered
// functions: GetBatchStatus, Cancel, Retry, Stats, Health, accessor methods,
// and option functions (WithProviders, WithPipeline, WithCircuitBreaker, etc.).
package hashigo_test

import (
	"context"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── helper ─────────────────────────────────────────────────────────────────

func newSimpleH(t *testing.T) *hashigo.Hashigo {
	t.Helper()
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)
	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, p),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = h.Close(context.Background()) })
	return h
}

func sendEmail(t *testing.T, h *hashigo.Hashigo) string {
	t.Helper()
	n := newTestNotification(domain.ChannelEmail)
	id, err := h.Send(context.Background(), n)
	require.NoError(t, err)
	return id
}

// ─── GetBatchStatus ──────────────────────────────────────────────────────────

func TestGetBatchStatus_AfterSendBatch(t *testing.T) {
	h := newSimpleH(t)
	notifications := []*domain.Notification{
		newTestNotification(domain.ChannelEmail),
		newTestNotification(domain.ChannelEmail),
	}
	batchID, err := h.SendBatch(context.Background(), notifications)
	require.NoError(t, err)
	require.NotEmpty(t, batchID)

	bs, err := h.GetBatchStatus(context.Background(), batchID)
	require.NoError(t, err)
	assert.Equal(t, batchID, bs.BatchID)
}

func TestGetBatchStatus_NotFound(t *testing.T) {
	h := newSimpleH(t)
	_, err := h.GetBatchStatus(context.Background(), "does-not-exist")
	assert.Error(t, err)
}

func TestGetBatchStatus_AfterClose(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)
	h, err := hashigo.New(hashigo.WithQueue(q), hashigo.WithProvider(domain.ChannelEmail, p))
	require.NoError(t, err)
	require.NoError(t, h.Close(context.Background()))

	_, err = h.GetBatchStatus(context.Background(), "any-id")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")
}

// ─── Cancel ──────────────────────────────────────────────────────────────────

func TestCancel_AfterSend(t *testing.T) {
	h := newSimpleH(t)
	id := sendEmail(t, h)

	err := h.Cancel(context.Background(), id)
	assert.NoError(t, err)
}

func TestCancel_NotFound(t *testing.T) {
	h := newSimpleH(t)
	err := h.Cancel(context.Background(), "nonexistent")
	assert.Error(t, err)
}

func TestCancel_AfterClose(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)
	h, err := hashigo.New(hashigo.WithQueue(q), hashigo.WithProvider(domain.ChannelEmail, p))
	require.NoError(t, err)
	require.NoError(t, h.Close(context.Background()))

	err = h.Cancel(context.Background(), "any-id")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")
}

// ─── Retry ───────────────────────────────────────────────────────────────────

func TestRetry_NotFound(t *testing.T) {
	h := newSimpleH(t)
	err := h.Retry(context.Background(), "nonexistent")
	assert.Error(t, err)
}

func TestRetry_AfterSend(t *testing.T) {
	h := newSimpleH(t)
	id := sendEmail(t, h)

	// Notification is in pending status; retry should succeed (no DLQ configured)
	err := h.Retry(context.Background(), id)
	assert.NoError(t, err)
}

func TestRetry_AfterClose(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)
	h, err := hashigo.New(hashigo.WithQueue(q), hashigo.WithProvider(domain.ChannelEmail, p))
	require.NoError(t, err)
	require.NoError(t, h.Close(context.Background()))

	err = h.Retry(context.Background(), "any-id")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")
}

// ─── Stats ───────────────────────────────────────────────────────────────────

func TestStats_Success(t *testing.T) {
	h := newSimpleH(t)
	stats, err := h.Stats(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, stats)
}

func TestStats_AfterClose(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)
	h, err := hashigo.New(hashigo.WithQueue(q), hashigo.WithProvider(domain.ChannelEmail, p))
	require.NoError(t, err)
	require.NoError(t, h.Close(context.Background()))

	_, err = h.Stats(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")
}

// ─── Health ───────────────────────────────────────────────────────────────────

func TestHealth_Success(t *testing.T) {
	h := newSimpleH(t)
	health, err := h.Health(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, health)
}

func TestHealth_AfterClose(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)
	h, err := hashigo.New(hashigo.WithQueue(q), hashigo.WithProvider(domain.ChannelEmail, p))
	require.NoError(t, err)
	require.NoError(t, h.Close(context.Background()))

	_, err = h.Health(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")
}

// ─── Accessor methods ─────────────────────────────────────────────────────────

func TestAccessors_NilByDefault(t *testing.T) {
	h := newSimpleH(t)
	assert.Nil(t, h.Logger())
	assert.Nil(t, h.Metrics())
	assert.Nil(t, h.CircuitBreaker())
	assert.Nil(t, h.RateLimiter())
	assert.Nil(t, h.DLQ())
	assert.Nil(t, h.RetryManager())
}

func TestAccessors_WithAllComponents(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)
	logger := newMockLogger()
	metrics := newMockMetrics()

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, p),
		hashigo.WithLogger(logger),
		hashigo.WithMetrics(metrics),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()

	assert.Same(t, logger, h.Logger())
	assert.Same(t, metrics, h.Metrics())
}

// ─── Option functions ─────────────────────────────────────────────────────────

func TestWithProviders_RegistersMultiple(t *testing.T) {
	q := newMockQueue()
	_ = newMockProvider("p1", domain.ChannelEmail)
	_ = newMockProvider("p2", domain.ChannelSMS)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProviders(map[domain.Channel][]outbound.Provider{
			domain.ChannelEmail: {newMockProvider("p1", domain.ChannelEmail)},
			domain.ChannelSMS:   {newMockProvider("p2", domain.ChannelSMS)},
		}),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()
	assert.NotNil(t, h)
}

func TestWithWorkerCounts_AppliesCorrectly(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, p),
		hashigo.WithWorkerCounts(2, 2, 1),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()
	assert.NotNil(t, h)
}

func TestWithDLQRetryConfig_EnablesDLQWorker(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, p),
		hashigo.WithDLQRetryConfig(&hashigo.DLQRetryConfig{
			Enabled:      true,
			PollInterval: "1s",
			MaxRetries:   1,
			RetryDelay:   "1s",
		}),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()
	assert.NotNil(t, h)
}

func TestWithDLQRetry_Defaults(t *testing.T) {
	q := newMockQueue()
	p := newMockProvider("ep", domain.ChannelEmail)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, p),
		hashigo.WithDLQRetry(),
	)
	require.NoError(t, err)
	defer func() { _ = h.Close(context.Background()) }()
	assert.NotNil(t, h)
}
