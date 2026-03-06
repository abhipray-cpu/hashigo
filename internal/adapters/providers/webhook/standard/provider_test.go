package standard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStandardWebhookProvider(t *testing.T) {
	t.Run("valid configuration", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://example.com/webhook",
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)

		assert.NoError(t, err)
		assert.NotNil(t, provider)
		assert.Equal(t, "standard-webhook", provider.Name())
	})

	t.Run("invalid configuration - missing webhook URL", func(t *testing.T) {
		config := &Config{
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)

		assert.Error(t, err)
		assert.Nil(t, provider)
		assert.Contains(t, err.Error(), "webhook_url")
	})

	t.Run("invalid configuration - not https", func(t *testing.T) {
		config := &Config{
			WebhookURL: "http://example.com/webhook",
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)

		assert.Error(t, err)
		assert.Nil(t, provider)
		assert.Contains(t, err.Error(), "https")
	})

	t.Run("sets defaults", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://example.com/webhook",
		}

		provider, err := NewStandardWebhookProvider(config)

		assert.NoError(t, err)
		assert.NotNil(t, provider)
		assert.Equal(t, 3, config.MaxRetries)
		assert.Equal(t, 30*time.Second, config.Timeout)
	})
}

func TestStandardWebhookProvider_Send(t *testing.T) {
	t.Run("send simple text message", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload WebhookPayload
			err := json.NewDecoder(r.Body).Decode(&payload)
			assert.NoError(t, err)
			assert.Equal(t, "Test message", payload.Message)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			WebhookURL: server.URL,
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "", "Test message", domain.ChannelWebhook)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("send message with subject", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload WebhookPayload
			err := json.NewDecoder(r.Body).Decode(&payload)
			assert.NoError(t, err)
			assert.Equal(t, "Alert", payload.Title)
			assert.Equal(t, "Server is down", payload.Message)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			WebhookURL: server.URL,
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Server is down", domain.ChannelWebhook)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("send message with metadata", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload WebhookPayload
			err := json.NewDecoder(r.Body).Decode(&payload)
			assert.NoError(t, err)
			assert.NotNil(t, payload.Data)
			assert.Equal(t, "production", payload.Data["environment"])
			assert.Equal(t, "server-01", payload.Data["server"])

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			WebhookURL: server.URL,
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Server down", domain.ChannelWebhook)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"environment": "production",
			"server":      "server-01",
		}

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("send message with priority", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload WebhookPayload
			err := json.NewDecoder(r.Body).Decode(&payload)
			assert.NoError(t, err)
			assert.Equal(t, "high", payload.Priority)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			WebhookURL: server.URL,
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "Critical Alert", "System failure", domain.ChannelWebhook)
		require.NoError(t, err)

		notification.Priority = domain.PriorityHigh

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})

	t.Run("handles send failure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error": "internal server error"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 2,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			WebhookURL: server.URL,
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "", "Test message", domain.ChannelWebhook)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed")
	})

	t.Run("recipient webhook URL overrides config URL", func(t *testing.T) {
		server1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"server": "server1"}`))
		}))
		defer server1.Close()

		server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"server": "server2"}`))
		}))
		defer server2.Close()

		config := &Config{
			WebhookURL: server1.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)
		require.NoError(t, err)

		recipient := domain.Recipient{
			WebhookURL: server2.URL, // Different URL
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "", "Test message", domain.ChannelWebhook)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.Send(ctx, notification)

		assert.NoError(t, err)
	})
}

func TestStandardWebhookProvider_HealthCheck(t *testing.T) {
	t.Run("healthy webhook endpoint", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.HealthCheck(ctx)

		assert.NoError(t, err)
	})

	t.Run("unhealthy webhook endpoint", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error": "service unavailable"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		provider, err := NewStandardWebhookProvider(config)
		require.NoError(t, err)

		ctx := context.Background()
		err = provider.HealthCheck(ctx)

		assert.Error(t, err)
	})
}

func TestStandardWebhookProvider_GetMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success": true}`))
	}))
	defer server.Close()

	config := &Config{
		WebhookURL: server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, err := NewStandardWebhookProvider(config)
	require.NoError(t, err)

	recipient := domain.Recipient{
		WebhookURL: server.URL,
		Name:       "Test Webhook",
	}

	notification, err := domain.NewNotification(&recipient, "", "Test message", domain.ChannelWebhook)
	require.NoError(t, err)

	ctx := context.Background()
	_ = provider.Send(ctx, notification)
	_ = provider.Send(ctx, notification)

	metrics := provider.GetMetrics()

	assert.Equal(t, int64(2), metrics.TotalRequests)
	assert.Equal(t, int64(2), metrics.SuccessfulRequests)
	assert.Equal(t, int64(0), metrics.FailedRequests)
}

func TestConfig_Validate(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://example.com/webhook",
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		err := config.Validate()
		assert.NoError(t, err)
	})

	t.Run("missing webhook URL", func(t *testing.T) {
		config := &Config{
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "webhook_url")
	})

	t.Run("not https", func(t *testing.T) {
		config := &Config{
			WebhookURL: "http://example.com/webhook",
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "https")
	})

	t.Run("negative max retries", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://example.com/webhook",
			MaxRetries: -1,
			Timeout:    5 * time.Second,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "max_retries")
	})

	t.Run("negative timeout", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://example.com/webhook",
			MaxRetries: 3,
			Timeout:    -1 * time.Second,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "timeout")
	})
}

func TestWebhookPayload_Validate(t *testing.T) {
	t.Run("valid payload", func(t *testing.T) {
		payload := &WebhookPayload{
			Message: "Test message",
		}

		err := payload.Validate()
		assert.NoError(t, err)
	})

	t.Run("empty message", func(t *testing.T) {
		payload := &WebhookPayload{
			Title: "Test",
		}

		err := payload.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "message")
	})
}
