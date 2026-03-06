//go:build integration

package integration

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	redisdlq "github.com/abhipray-cpu/hashigo/internal/adapters/dlq/redis"
	redisqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/redis"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- stub provider --------------------------------------------------------

type stubProvider struct {
	name      string
	channel   domain.Channel
	sendCount int64
	failUntil int64 // fail the first N calls
}

func (p *stubProvider) Name() string                        { return p.name }
func (p *stubProvider) Support(ch domain.Channel) bool      { return ch == p.channel }
func (p *stubProvider) HealthCheck(_ context.Context) error { return nil }
func (p *stubProvider) Send(_ context.Context, _ *domain.Notification) error {
	n := atomic.AddInt64(&p.sendCount, 1)
	if n <= atomic.LoadInt64(&p.failUntil) {
		return fmt.Errorf("stub provider error (call %d)", n)
	}
	return nil
}
func (p *stubProvider) Close() error { return nil }

var _ outbound.Provider = (*stubProvider)(nil)

// ---- helpers ---------------------------------------------------------------

func newHashigoInstance(t *testing.T, queuePrefix, dlqPrefix string, providers ...outbound.Provider) *hashigo.Hashigo {
	t.Helper()

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)

	providerMap := make(map[domain.Channel][]outbound.Provider)
	for _, p := range providers {
		for _, ch := range []domain.Channel{
			domain.ChannelEmail, domain.ChannelSMS, domain.ChannelPush,
			domain.ChannelInApp, domain.ChannelWebhook,
		} {
			if p.Support(ch) {
				providerMap[ch] = append(providerMap[ch], p)
			}
		}
	}

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProviders(providerMap),
		hashigo.WithDLQ(dlqInst),
		hashigo.WithDLQRetryConfig(&hashigo.DLQRetryConfig{
			Enabled:      true,
			PollInterval: "500ms",
			MaxRetries:   2,
			RetryDelay:   "50ms",
		}),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx)
	})
	return h
}

// ---- tests -----------------------------------------------------------------

// TestFullPipeline_SendAndProcess verifies: Send → queue → worker picks up → provider called.
func TestFullPipeline_SendAndProcess(t *testing.T) {
	stamp := time.Now().UnixNano()
	provider := &stubProvider{name: "email-stub", channel: domain.ChannelEmail}

	h := newHashigoInstance(t,
		fmt.Sprintf("fp:q:%d", stamp),
		fmt.Sprintf("fp:dlq:%d", stamp),
		provider,
	)

	ctx := context.Background()
	n := &domain.Notification{
		ID:        "fp-1",
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Hello",
		Body:      "World",
	}

	_, err := h.Send(ctx, n)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= 1
	}, 10*time.Second, 100*time.Millisecond, "provider should have been called")
}

// TestFullPipeline_BatchSend verifies all notifications in a batch are processed.
func TestFullPipeline_BatchSend(t *testing.T) {
	stamp := time.Now().UnixNano()
	provider := &stubProvider{name: "email-batch", channel: domain.ChannelEmail}

	h := newHashigoInstance(t,
		fmt.Sprintf("fp:bq:%d", stamp),
		fmt.Sprintf("fp:bdlq:%d", stamp),
		provider,
	)

	ctx := context.Background()
	const batchSize = 5
	notifications := make([]*domain.Notification, batchSize)
	for i := range notifications {
		notifications[i] = &domain.Notification{
			ID:        fmt.Sprintf("batch-%d-%d", stamp, i),
			Channel:   domain.ChannelEmail,
			Priority:  domain.PriorityMedium,
			Recipient: domain.Recipient{Email: fmt.Sprintf("user%d@example.com", i)},
			Subject:   "Batch",
			Body:      "Test",
		}
	}

	_, err := h.SendBatch(ctx, notifications)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return atomic.LoadInt64(&provider.sendCount) >= int64(batchSize)
	}, 15*time.Second, 200*time.Millisecond, "all batch notifications should be processed")
}

// TestFullPipeline_FailingProviderGoesToDLQ verifies that a persistently failing
// notification ends up in the DLQ after exhausting retries.
func TestFullPipeline_FailingProviderGoesToDLQ(t *testing.T) {
	stamp := time.Now().UnixNano()

	provider := &stubProvider{name: "email-fail", channel: domain.ChannelEmail, failUntil: 100}

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	defer client.Close()

	queuePrefix := fmt.Sprintf("fp:fq:%d", stamp)
	dlqPrefix := fmt.Sprintf("fp:fdlq:%d", stamp)
	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)
	redisDLQ := dlqInst.(*redisdlq.RedisDLQ)

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithDLQ(dlqInst),
	)
	require.NoError(t, err)
	defer func() {
		ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx2)
	}()

	ctx := context.Background()
	n := &domain.Notification{
		ID:        fmt.Sprintf("fail-%d", stamp),
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityLow,
		Recipient: domain.Recipient{Email: "fail@example.com"},
		Subject:   "Fail",
		Body:      "Should DLQ",
	}

	_, err = h.Send(ctx, n)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		count, _ := redisDLQ.Count(ctx)
		return count >= 1
	}, 15*time.Second, 500*time.Millisecond, "failed notification should be in DLQ")

	count, err := redisDLQ.Count(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, 1)
}
