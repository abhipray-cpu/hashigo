package webapi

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

// TestIntegration_SlackWebAPI tests the complete flow with a real Slack API.
// This test is skipped unless SLACK_BOT_TOKEN and SLACK_CHANNEL_ID environment variables are set.
func TestIntegration_SlackWebAPI(t *testing.T) {
	botToken := os.Getenv("SLACK_BOT_TOKEN")
	channelID := os.Getenv("SLACK_CHANNEL_ID")

	if botToken == "" || channelID == "" {
		t.Skip("SLACK_BOT_TOKEN or SLACK_CHANNEL_ID not set, skipping integration test")
	}

	config := &Config{
		BotToken:         botToken,
		DefaultChannelID: channelID,
		Timeout:          15 * time.Second,
		MaxRetries:       3,
		RetryBackoff:     1 * time.Second,
		RateLimitWait:    5 * time.Second,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	t.Run("simple notification", func(t *testing.T) {
		notification := &domain.Notification{
			ID:        ulid.Make().String(),
			Body:      "Integration test: Simple notification from Hashigo Web API",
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
			Subject:   "🚀 Integration Test Alert",
			Body:      "This is a notification with a subject sent via Web API",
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
			Body:     "Integration test: Notification with metadata via Web API",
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
		// Mock the auth.test endpoint
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":      true,
				"user_id": "U123456",
				"team_id": "T123456",
			})
			return
		}
		// Default response for other endpoints
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok": true,
		})
	}))
	defer server.Close()

	config := &Config{
		BotToken:         "xoxb-test-token",
		DefaultChannelID: "C123456",
		APIBase:          server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	// Verify interface methods
	assert.Equal(t, "slack-webapi", provider.Name())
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

// TestIntegration_BlockKitFormatting tests Block Kit message formatting.
func TestIntegration_BlockKitFormatting(t *testing.T) {
	notification := &domain.Notification{
		ID:       ulid.Make().String(),
		Subject:  "Rich Message Test",
		Body:     "This message includes *bold* and _italic_ formatting",
		Channel:  domain.ChannelSlack,
		Priority: domain.PriorityHigh,
		Metadata: map[string]string{
			"status":  "active",
			"version": "1.0.0",
		},
		CreatedAt: time.Now(),
	}

	msg, err := NewSlackAPIMessage(notification, "C123456")
	require.NoError(t, err)

	// Verify Block Kit structure
	assert.NotEmpty(t, msg.Blocks)
	assert.Equal(t, "C123456", msg.Channel)

	// Find header block
	var headerFound, sectionFound bool
	for _, block := range msg.Blocks {
		if block.Type == "header" {
			headerFound = true
			assert.Equal(t, "Rich Message Test", block.Text.Text)
		}
		if block.Type == "section" {
			sectionFound = true
		}
	}

	assert.True(t, headerFound, "header block should be present")
	assert.True(t, sectionFound, "section block should be present")
}
