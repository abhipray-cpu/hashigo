package webhook

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_DiscordWebhook tests the complete flow with a real Discord webhook.
// This test is skipped unless DISCORD_WEBHOOK_URL environment variable is set.
func TestIntegration_DiscordWebhook(t *testing.T) {
	webhookURL := os.Getenv("DISCORD_WEBHOOK_URL")

	if webhookURL == "" {
		t.Skip("DISCORD_WEBHOOK_URL not set, skipping integration test")
	}

	config := &Config{
		WebhookURL:    webhookURL,
		Timeout:       15 * time.Second,
		MaxRetries:    3,
		RetryBackoff:  1 * time.Second,
		RateLimitWait: 5 * time.Second,
		Username:      "Hashigo Test Bot",
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	t.Run("simple notification", func(t *testing.T) {
		notification := &domain.Notification{
			ID:        ulid.Make().String(),
			Body:      "Integration test: Simple notification from Hashigo Discord Webhook",
			Channel:   domain.ChannelDiscord,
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
			Subject:   "🚀 Integration Test Alert",
			Body:      "This is a notification with a subject sent via Discord Webhook",
			Channel:   domain.ChannelDiscord,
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
			Body:     "Integration test: Notification with metadata via Discord Webhook",
			Channel:  domain.ChannelDiscord,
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
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := provider.HealthCheck(ctx)
		require.NoError(t, err)
	})
}

// TestIntegration_ProviderInterface verifies the provider implements the interface correctly.
func TestIntegration_ProviderInterface(t *testing.T) {
	// Create a mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":         "123456789",
			"type":       0,
			"channel_id": "987654321",
		})
	}))
	defer server.Close()

	config := &Config{
		WebhookURL: server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	// Verify interface methods
	assert.Equal(t, "discord-webhook", provider.Name())
	assert.True(t, provider.Support(domain.ChannelDiscord))
	assert.False(t, provider.Support(domain.ChannelEmail))

	ctx := context.Background()
	err = provider.HealthCheck(ctx)
	require.NoError(t, err)

	metrics := provider.GetMetrics()
	assert.NotNil(t, metrics)
	assert.Contains(t, metrics, "send_count")
	assert.Contains(t, metrics, "error_count")
}

// TestIntegration_EmbedFormatting tests Discord embed message formatting.
func TestIntegration_EmbedFormatting(t *testing.T) {
	notification := &domain.Notification{
		ID:       ulid.Make().String(),
		Subject:  "Rich Message Test",
		Body:     "This message includes **bold** and *italic* formatting",
		Channel:  domain.ChannelDiscord,
		Priority: domain.PriorityHigh,
		Metadata: map[string]string{
			"status":  "active",
			"version": "1.0.0",
		},
		CreatedAt: time.Now(),
	}

	config := &Config{
		Username:  "Test Bot",
		AvatarURL: "https://example.com/avatar.png",
	}

	msg, err := NewDiscordMessage(notification, config)
	require.NoError(t, err)

	// Verify embed structure
	assert.NotEmpty(t, msg.Embeds)
	assert.Equal(t, "Test Bot", msg.Username)
	assert.Equal(t, "https://example.com/avatar.png", msg.AvatarURL)

	// Find embed with title
	var embedFound bool
	for _, embed := range msg.Embeds {
		if embed.Title == "Rich Message Test" {
			embedFound = true
			assert.Equal(t, "Rich Message Test", embed.Title)
			assert.Equal(t, "This message includes **bold** and *italic* formatting", embed.Description)
			assert.Equal(t, 0xFF0000, embed.Color) // Red for high priority
			assert.NotEmpty(t, embed.Timestamp)
			assert.NotNil(t, embed.Footer)
			assert.Equal(t, "Hashigo Notification", embed.Footer.Text)
			assert.Len(t, embed.Fields, 2) // Two metadata fields
		}
	}

	assert.True(t, embedFound, "embed with title should be present")
}

// TestIntegration_CustomUsernameAndAvatar tests custom username and avatar.
func TestIntegration_CustomUsernameAndAvatar(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload DiscordMessage
		_ = json.NewDecoder(r.Body).Decode(&payload)

		// Verify custom username and avatar are sent
		assert.Equal(t, "Custom Bot", payload.Username)
		assert.Equal(t, "https://example.com/custom-avatar.png", payload.AvatarURL)

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "123456789"})
	}))
	defer server.Close()

	config := &Config{
		WebhookURL: server.URL,
		Username:   "Custom Bot",
		AvatarURL:  "https://example.com/custom-avatar.png",
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		ID:        ulid.Make().String(),
		Body:      "Test message with custom username and avatar",
		Channel:   domain.ChannelDiscord,
		CreatedAt: time.Now(),
	}

	ctx := context.Background()
	err = provider.Send(ctx, notification)
	require.NoError(t, err)
}
