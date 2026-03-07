package webapi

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

func TestNewTeamsProvider(t *testing.T) {
	t.Run("valid configuration", func(t *testing.T) {
		config := &Config{
			BotToken:   "test-bot-token",
			BaseURL:    DefaultBaseURL,
			MaxRetries: 3,
			Timeout:    30 * time.Second,
		}

		provider, err := NewTeamsProvider(config)

		assert.NoError(t, err)
		assert.NotNil(t, provider)
		assert.NotNil(t, provider.client)
	})

	t.Run("invalid configuration - missing bot token", func(t *testing.T) {
		config := &Config{}

		provider, err := NewTeamsProvider(config)

		assert.Error(t, err)
		assert.Nil(t, provider)
		assert.Contains(t, err.Error(), "bot_token")
	})

	t.Run("sets defaults", func(t *testing.T) {
		config := &Config{
			BotToken: "test-token",
		}

		provider, err := NewTeamsProvider(config)

		assert.NoError(t, err)
		assert.NotNil(t, provider)
		assert.Equal(t, DefaultBaseURL, config.BaseURL)
		assert.Equal(t, 3, config.MaxRetries)
		assert.Equal(t, 30*time.Second, config.Timeout)
	})
}

func TestTeamsProvider_Send(t *testing.T) {
	t.Run("send simple text message", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": "msg123"}`))
		}))
		defer server.Close()

		config := &Config{
			BotToken:   "test-token",
			BaseURL:    server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsProvider(config)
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
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": "msg123"}`))
		}))
		defer server.Close()

		config := &Config{
			BotToken:   "test-token",
			BaseURL:    server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsProvider(config)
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
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": "msg123"}`))
		}))
		defer server.Close()

		config := &Config{
			BotToken:   "test-token",
			BaseURL:    server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsProvider(config)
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

	t.Run("send to specific channel", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Contains(t, r.URL.Path, "channel123")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": "msg123"}`))
		}))
		defer server.Close()

		config := &Config{
			BotToken:   "test-token",
			BaseURL:    server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "", "Channel message", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"channel_id": "channel123",
		}

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("send direct message to user", func(t *testing.T) {
		var conversationCreated bool
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v3/conversations" && r.Method == http.MethodPost {
				conversationCreated = true
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id": "conv123", "serviceUrl": "https://smba.trafficmanager.net/teams/"}`))
			} else if r.URL.Path == "/v3/conversations/conv123/activities" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id": "msg123"}`))
			}
		}))
		defer server.Close()

		config := &Config{
			BotToken:   "test-token",
			BaseURL:    server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "", "Direct message", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"user_aad_id": "user-aad-123",
		}

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
		assert.True(t, conversationCreated)
	})

	t.Run("handles send failure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error": {"code": "InternalServerError", "message": "Service error"}}`))
		}))
		defer server.Close()

		config := &Config{
			BotToken:   "test-token",
			BaseURL:    server.URL,
			MaxRetries: 1, // Reduce retries for faster test
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsProvider(config)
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
}

func TestTeamsProvider_HealthCheck(t *testing.T) {
	t.Run("healthy service", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		config := &Config{
			BotToken:   "test-token",
			BaseURL:    server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsProvider(config)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.HealthCheck(ctx)

		assert.NoError(t, err)
	})

	t.Run("unhealthy service", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer server.Close()

		config := &Config{
			BotToken:   "test-token",
			BaseURL:    server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewTeamsProvider(config)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.HealthCheck(ctx)

		assert.Error(t, err)
	})
}

func TestTeamsProvider_GetMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id": "msg123"}`))
	}))
	defer server.Close()

	config := &Config{
		BotToken:   "test-token",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, err := NewTeamsProvider(config)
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

func TestTeamsProvider_AdaptiveCardBuilder(t *testing.T) {
	config := &Config{
		BotToken:   "test-token",
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, err := NewTeamsProvider(config)
	require.NoError(t, err)

	recipient := domain.Recipient{
		TeamsUserID: "test-user",
		Name:        "Test User",
	}

	notification, err := domain.NewNotification(&recipient, "Test Subject", "Test Body", domain.ChannelTeams)
	require.NoError(t, err)

	notification.Metadata = map[string]string{
		"key1": "value1",
		"key2": "value2",
		"url":  "https://example.com",
	}

	card := provider.buildAdaptiveCard(notification)

	assert.NotNil(t, card)
	assert.Equal(t, "AdaptiveCard", card.Type)
	assert.Equal(t, "1.4", card.Version)
	assert.NotEmpty(t, card.Body)
	assert.NotEmpty(t, card.Actions)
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
				BotToken:   "test-token",
				MaxRetries: 3,
				Timeout:    30 * time.Second,
			},
			wantError: false,
		},
		{
			name: "missing bot token",
			config: &Config{
				MaxRetries: 3,
			},
			wantError: true,
			errorMsg:  "bot_token",
		},
		{
			name: "negative max retries",
			config: &Config{
				BotToken:   "test-token",
				MaxRetries: -1,
			},
			wantError: true,
			errorMsg:  "max_retries",
		},
		{
			name: "negative timeout",
			config: &Config{
				BotToken: "test-token",
				Timeout:  -1 * time.Second,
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
