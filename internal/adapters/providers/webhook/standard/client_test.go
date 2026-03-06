package standard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookClient_SendWebhook(t *testing.T) {
	t.Run("successful webhook delivery", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

			var payload WebhookPayload
			err := json.NewDecoder(r.Body).Decode(&payload)
			assert.NoError(t, err)
			assert.Equal(t, "Test notification", payload.Title)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		client := NewWebhookClient(config)
		require.NotNil(t, client)

		payload := &WebhookPayload{
			Title:   "Test notification",
			Message: "Test message",
			Data: map[string]interface{}{
				"key": "value",
			},
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("webhook with custom headers", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
			assert.Equal(t, "hashigo-webhook/1.0", r.Header.Get("User-Agent"))

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
			Headers: map[string]string{
				"Authorization": "Bearer test-token",
				"User-Agent":    "hashigo-webhook/1.0",
			},
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("handles 404 not found", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error": "endpoint not found"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.Error(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("handles rate limiting with retry", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			count := callCount.Add(1)

			if count == 1 {
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error": "rate limited"}`))
				return
			}

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    10 * time.Second,
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, int32(2), callCount.Load())
	})

	t.Run("handles server errors with retry", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			count := callCount.Add(1)

			if count < 3 {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error": "internal server error"}`))
				return
			}

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    10 * time.Second,
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.GreaterOrEqual(t, callCount.Load(), int32(3))
	})

	t.Run("malformed URL returns error", func(t *testing.T) {
		config := &Config{
			WebhookURL: "://invalid-url",
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestWebhookClient_RetryLogic(t *testing.T) {
	t.Run("exhausts retries on persistent server error", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error": "persistent error"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    10 * time.Second,
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.Error(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		assert.Equal(t, int32(4), callCount.Load()) // Initial + 3 retries
	})

	t.Run("respects Retry-After header", func(t *testing.T) {
		var callCount atomic.Int32
		startTime := time.Now()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			count := callCount.Add(1)

			if count == 1 {
				w.Header().Set("Retry-After", "2")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error": "rate limited"}`))
				return
			}

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    10 * time.Second,
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		duration := time.Since(startTime)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.GreaterOrEqual(t, duration, 2*time.Second) // Should wait at least 2 seconds
	})

	t.Run("context cancellation stops retries", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error": "error"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 10,
			Timeout:    10 * time.Second,
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		resp, err := client.SendWebhook(ctx, payload)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "context")
		assert.True(t, callCount.Load() < 10) // Should not complete all retries
		_ = resp
	})

	t.Run("no retry on 4xx client errors except 429", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error": "bad request"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL: server.URL,
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		client := NewWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.Error(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		assert.Equal(t, int32(1), callCount.Load()) // No retries for 4xx
	})
}

func TestWebhookClient_HealthCheck(t *testing.T) {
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

		client := NewWebhookClient(config)

		ctx := context.Background()
		err := client.HealthCheck(ctx)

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

		client := NewWebhookClient(config)

		ctx := context.Background()
		err := client.HealthCheck(ctx)

		assert.Error(t, err)
	})
}

func TestWebhookClient_GetMetrics(t *testing.T) {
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

	client := NewWebhookClient(config)
	payload := &WebhookPayload{
		Title:   "Test",
		Message: "Test message",
	}

	ctx := context.Background()
	_, _ = client.SendWebhook(ctx, payload)
	_, _ = client.SendWebhook(ctx, payload)

	metrics := client.GetMetrics()

	assert.Equal(t, int64(2), metrics.TotalRequests)
	assert.Equal(t, int64(2), metrics.SuccessfulRequests)
	assert.Equal(t, int64(0), metrics.FailedRequests)
}

func TestWebhookClient_WithOptions(t *testing.T) {
	t.Run("with custom http client", func(t *testing.T) {
		customHTTPClient := &http.Client{
			Timeout: 10 * time.Second,
		}

		config := &Config{
			WebhookURL: "https://example.com/webhook",
			MaxRetries: 3,
			Timeout:    5 * time.Second,
		}

		client := NewWebhookClient(config, WithHTTPClient(customHTTPClient))

		assert.NotNil(t, client)
		assert.Equal(t, customHTTPClient, client.httpClient)
	})

	t.Run("with custom timeout", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://example.com/webhook",
			MaxRetries: 3,
			Timeout:    20 * time.Second,
		}

		client := NewWebhookClient(config)

		assert.NotNil(t, client)
		assert.Equal(t, 20*time.Second, client.httpClient.Timeout)
	})

	t.Run("with max retries", func(t *testing.T) {
		config := &Config{
			WebhookURL: "https://example.com/webhook",
			MaxRetries: 5,
			Timeout:    5 * time.Second,
		}

		client := NewWebhookClient(config)

		assert.NotNil(t, client)
		assert.Equal(t, 5, client.maxRetries)
	})
}
