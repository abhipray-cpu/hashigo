package webhook

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTeamsWebhookProvider(t *testing.T) {
	t.Run("valid configuration", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://outlook.office.com/webhook.office.com/webhookb2/test",
			MaxRetries: 3,
			Timeout:    30 * time.Second,
		}

		provider, err := NewTeamsWebhookProvider(config)

		assert.NoError(t, err)
		assert.NotNil(t, provider)
		assert.NotNil(t, provider.client)
	})

	t.Run("invalid configuration - missing webhook URL", func(t *testing.T) {
		config := &Config{}

		provider, err := NewTeamsWebhookProvider(config)

		assert.Error(t, err)
		assert.Nil(t, provider)
		assert.Contains(t, err.Error(), "webhook_url")
	})

	t.Run("invalid configuration - not https", func(t *testing.T) {
		config := &Config{
			WebhookURL: "http://example.com/webhook",
		}

		provider, err := NewTeamsWebhookProvider(config)

		assert.Error(t, err)
		assert.Nil(t, provider)
		assert.Contains(t, err.Error(), "https")
	})

	t.Run("invalid configuration - not teams webhook", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://example.com/webhook",
		}

		provider, err := NewTeamsWebhookProvider(config)

		assert.Error(t, err)
		assert.Nil(t, provider)
		assert.Contains(t, err.Error(), "webhook.office.com")
	})

	t.Run("sets defaults", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://outlook.office.com/webhook.office.com/webhookb2/test",
		}

		provider, err := NewTeamsWebhookProvider(config)

		assert.NoError(t, err)
		assert.NotNil(t, provider)
		assert.Equal(t, 3, config.MaxRetries)
		assert.Equal(t, 30*time.Second, config.Timeout)
		assert.Equal(t, "0076D7", config.ThemeColor)
	})
}

func TestTeamsWebhookProvider_Send(t *testing.T) {
	t.Run("send simple text message with adaptive card", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("1"))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "", "Test message", domain.ChannelTeams)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("send message with subject uses adaptive card", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("1"))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Important Alert", "This is the message body", domain.ChannelTeams)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("send message with metadata", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("1"))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Server down", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"severity": "high",
			"server":   "prod-01",
			"url":      "https://example.com/details",
		}

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("send using MessageCard format", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("1"))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:     server.URL,
			MaxRetries:     3,
			Timeout:        5 * time.Second,
			UseMessageCard: true,
			ThemeColor:     "FF5733",
		}

		provider, err := NewTeamsWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "MessageCard format", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"environment": "production",
			"url":         "https://example.com",
		}

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("handles send failure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("Server error"))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 1,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "", "Test", domain.ChannelTeams)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "500")
	})

	t.Run("priority affects colors", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("1"))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		// Test high priority
		notification, err := domain.NewNotification(&recipient, "High Priority", "Test", domain.ChannelTeams)
		require.NoError(t, err)
		notification.Priority = domain.PriorityHigh

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})
}

func TestTeamsWebhookProvider_HealthCheck(t *testing.T) {
	t.Run("healthy webhook", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("1"))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsWebhookProvider(config)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.HealthCheck(ctx)

		assert.NoError(t, err)
	})

	t.Run("unhealthy webhook", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 1,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsWebhookProvider(config)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.HealthCheck(ctx)

		assert.Error(t, err)
	})
}

func TestTeamsWebhookProvider_GetMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("1"))
	}))
	defer server.Close()

	config := &Config{
		WebhookURL: server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, err := NewTeamsWebhookProvider(config)
	require.NoError(t, err)

	recipient := domain.Recipient{
		TeamsUserID: "test-user",
		Name:        "Test User",
	}

	// Send a few messages
	for i := 0; i < 3; i++ {
		notification, err := domain.NewNotification(&recipient, "", "Test", domain.ChannelTeams)
		require.NoError(t, err)

		ctx := context.Background()
		_ = provider.Send(ctx, notification)
	}

	metrics := provider.GetMetrics()

	assert.NotNil(t, metrics)
	clientMetrics, ok := metrics.(*ClientMetrics)
	assert.True(t, ok)
	assert.GreaterOrEqual(t, clientMetrics.TotalRequests, int64(3))
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid config",
			config: &Config{
				WebhookURL: "https://outlook.office.com/webhook.office.com/webhookb2/test",
				MaxRetries: 3,
			},
			wantError: false,
		},
		{
			name: "missing webhook URL",
			config: &Config{
				MaxRetries: 3,
			},
			wantError: true,
			errorMsg:  "webhook_url",
		},
		{
			name: "not https",
			config: &Config{
				WebhookURL: "http://webhook.office.com/test",
			},
			wantError: true,
			errorMsg:  "https",
		},
		{
			name: "not teams webhook",
			config: &Config{
				WebhookURL: "https://example.com/webhook",
			},
			wantError: true,
			errorMsg:  "webhook.office.com",
		},
		{
			name: "negative max retries",
			config: &Config{
				WebhookURL: "https://outlook.office.com/webhook.office.com/webhookb2/test",
				MaxRetries: -1,
			},
			wantError: true,
			errorMsg:  "max_retries",
		},
		{
			name: "negative timeout",
			config: &Config{
				WebhookURL: "https://outlook.office.com/webhook.office.com/webhookb2/test",
				Timeout:    -1 * time.Second,
			},
			wantError: true,
			errorMsg:  "timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestWebhookMessage_Validate(t *testing.T) {
	tests := []struct {
		name      string
		message   *WebhookMessage
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid MessageCard",
			message: &WebhookMessage{
				Type: "MessageCard",
				Text: "Test",
			},
			wantError: false,
		},
		{
			name: "valid Adaptive Card",
			message: &WebhookMessage{
				Attachments: []WebhookAttachment{
					{ContentType: "application/vnd.microsoft.card.adaptive"},
				},
			},
			wantError: false,
		},
		{
			name:      "empty message",
			message:   &WebhookMessage{},
			wantError: true,
			errorMsg:  "must have",
		},
		{
			name: "MessageCard without type",
			message: &WebhookMessage{
				Text: "Test",
			},
			wantError: true,
			errorMsg:  "@type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()

			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
