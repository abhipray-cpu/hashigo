package webhook

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_SlackWebhook(t *testing.T) {
	webhookURL := os.Getenv("SLACK_WEBHOOK_URL")
	if webhookURL == "" {
		t.Skip("SLACK_WEBHOOK_URL not set, skipping integration test")
	}

	config := DefaultConfig(webhookURL)
	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	t.Run("simple notification", func(t *testing.T) {
		notification := &domain.Notification{
			ID:        ulid.Make().String(),
			Body:      "Integration test: Simple notification from Hashigo",
			Channel:   domain.ChannelSlack,
			Priority:  domain.PriorityMedium,
			CreatedAt: time.Now(),
		}

		ctx := context.Background()
		err := provider.Send(ctx, notification)
		require.NoError(t, err)

		metrics := provider.GetMetrics()
		assert.Greater(t, metrics["send_count"], int64(0))
	})

	t.Run("notification with subject", func(t *testing.T) {
		notification := &domain.Notification{
			ID:        ulid.Make().String(),
			Subject:   "🚀 Test Alert",
			Body:      "Integration test: Notification with subject from Hashigo",
			Channel:   domain.ChannelSlack,
			Priority:  domain.PriorityHigh,
			CreatedAt: time.Now(),
		}

		ctx := context.Background()
		err := provider.Send(ctx, notification)
		require.NoError(t, err)
	})

	t.Run("notification with metadata", func(t *testing.T) {
		notification := &domain.Notification{
			ID:       ulid.Make().String(),
			Subject:  "Test with Metadata",
			Body:     "Integration test: Notification with metadata from Hashigo",
			Channel:  domain.ChannelSlack,
			Priority: domain.PriorityLow,
			Metadata: map[string]string{
				"environment": "test",
				"version":     "1.0.0",
				"user_id":     "12345",
			},
			CreatedAt: time.Now(),
		}

		ctx := context.Background()
		err := provider.Send(ctx, notification)
		require.NoError(t, err)
	})

	t.Run("health check", func(t *testing.T) {
		ctx := context.Background()
		err := provider.HealthCheck(ctx)
		require.NoError(t, err)
	})
}

func TestIntegration_ProviderInterface(t *testing.T) {
	config := &Config{
		WebhookURL: "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX",
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	assert.Equal(t, "slack-webhook", provider.Name())
	assert.True(t, provider.Support(domain.ChannelSlack))
	assert.False(t, provider.Support(domain.ChannelEmail))

	ctx := context.Background()
	err = provider.HealthCheck(ctx)
	require.NoError(t, err)

	metrics := provider.GetMetrics()
	assert.NotNil(t, metrics)
	assert.Contains(t, metrics, "send_count")
	assert.Contains(t, metrics, "error_count")
}
