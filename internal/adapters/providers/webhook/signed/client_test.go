package signed

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignedWebhookClient_SendWebhook(t *testing.T) {
	t.Run("successful webhook delivery with signature", func(t *testing.T) {
		secret := "test-secret-key"

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

			// Verify signature header is present
			signature := r.Header.Get("X-Webhook-Signature")
			assert.NotEmpty(t, signature)

			// Read and verify the body
			var payload WebhookPayload
			err := json.NewDecoder(r.Body).Decode(&payload)
			assert.NoError(t, err)
			assert.Equal(t, "Test notification", payload.Title)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       5 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)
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

	t.Run("signature verification with correct format", func(t *testing.T) {
		secret := "my-webhook-secret"

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get signature from header
			signature := r.Header.Get("X-Webhook-Signature")
			assert.NotEmpty(t, signature)

			// Extract the signature hash (format: sha256=<hash>)
			assert.Contains(t, signature, "sha256=")

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       5 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("webhook with custom headers and signature", func(t *testing.T) {
		secret := "test-secret"

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
			assert.Equal(t, "hashigo-webhook/1.0", r.Header.Get("User-Agent"))
			assert.NotEmpty(t, r.Header.Get("X-Webhook-Signature"))
			assert.NotEmpty(t, r.Header.Get("X-Webhook-Timestamp"))

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       5 * time.Second,
			SignatureAlgo: "sha256",
			Headers: map[string]string{
				"Authorization": "Bearer test-token",
				"User-Agent":    "hashigo-webhook/1.0",
			},
		}

		client := NewSignedWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		resp, err := client.SendWebhook(ctx, payload)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("handles rate limiting with retry", func(t *testing.T) {
		var callCount atomic.Int32
		secret := "test-secret"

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
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       10 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)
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

	t.Run("signature includes timestamp", func(t *testing.T) {
		secret := "test-secret"
		var capturedTimestamp string

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedTimestamp = r.Header.Get("X-Webhook-Timestamp")
			assert.NotEmpty(t, capturedTimestamp)

			// Timestamp should be a valid Unix timestamp
			_, err := time.Parse(time.RFC3339, capturedTimestamp)
			assert.NoError(t, err)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       5 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)
		payload := &WebhookPayload{
			Title:   "Test",
			Message: "Test message",
		}

		ctx := context.Background()
		_, err := client.SendWebhook(ctx, payload)

		assert.NoError(t, err)
		assert.NotEmpty(t, capturedTimestamp)
	})
}

func TestSignedWebhookClient_ComputeSignature(t *testing.T) {
	t.Run("compute HMAC-SHA256 signature", func(t *testing.T) {
		config := &Config{
			WebhookURL:    "https://example.com/webhook",
			Secret:        "test-secret",
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)

		payload := []byte(`{"message":"test"}`)
		timestamp := "2026-01-17T10:00:00Z"

		signature := client.ComputeSignature(payload, timestamp)

		// Verify signature format
		assert.NotEmpty(t, signature)
		assert.Contains(t, signature, "sha256=")

		// Verify signature is deterministic
		signature2 := client.ComputeSignature(payload, timestamp)
		assert.Equal(t, signature, signature2)
	})

	t.Run("different payloads produce different signatures", func(t *testing.T) {
		config := &Config{
			WebhookURL:    "https://example.com/webhook",
			Secret:        "test-secret",
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)

		payload1 := []byte(`{"message":"test1"}`)
		payload2 := []byte(`{"message":"test2"}`)
		timestamp := "2026-01-17T10:00:00Z"

		sig1 := client.ComputeSignature(payload1, timestamp)
		sig2 := client.ComputeSignature(payload2, timestamp)

		assert.NotEqual(t, sig1, sig2)
	})

	t.Run("different timestamps produce different signatures", func(t *testing.T) {
		config := &Config{
			WebhookURL:    "https://example.com/webhook",
			Secret:        "test-secret",
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)

		payload := []byte(`{"message":"test"}`)
		timestamp1 := "2026-01-17T10:00:00Z"
		timestamp2 := "2026-01-17T10:00:01Z"

		sig1 := client.ComputeSignature(payload, timestamp1)
		sig2 := client.ComputeSignature(payload, timestamp2)

		assert.NotEqual(t, sig1, sig2)
	})
}

func TestSignedWebhookClient_VerifySignature(t *testing.T) {
	t.Run("verify valid signature", func(t *testing.T) {
		secret := "test-secret"
		payload := []byte(`{"message":"test"}`)
		timestamp := "2026-01-17T10:00:00Z"

		// Compute expected signature
		signedData := timestamp + "." + string(payload)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(signedData))
		expectedHash := hex.EncodeToString(mac.Sum(nil))
		signature := "sha256=" + expectedHash

		config := &Config{
			WebhookURL:    "https://example.com/webhook",
			Secret:        secret,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)

		valid := client.VerifySignature(payload, signature, timestamp)
		assert.True(t, valid)
	})

	t.Run("reject invalid signature", func(t *testing.T) {
		config := &Config{
			WebhookURL:    "https://example.com/webhook",
			Secret:        "test-secret",
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)

		payload := []byte(`{"message":"test"}`)
		timestamp := "2026-01-17T10:00:00Z"
		invalidSignature := "sha256=invalid"

		valid := client.VerifySignature(payload, invalidSignature, timestamp)
		assert.False(t, valid)
	})

	t.Run("reject signature with wrong algorithm", func(t *testing.T) {
		config := &Config{
			WebhookURL:    "https://example.com/webhook",
			Secret:        "test-secret",
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)

		payload := []byte(`{"message":"test"}`)
		timestamp := "2026-01-17T10:00:00Z"
		signature := "sha512=somehash"

		valid := client.VerifySignature(payload, signature, timestamp)
		assert.False(t, valid)
	})
}

func TestSignedWebhookClient_RetryLogic(t *testing.T) {
	t.Run("exhausts retries on persistent server error", func(t *testing.T) {
		var callCount atomic.Int32
		secret := "test-secret"

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error": "persistent error"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       10 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)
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

	t.Run("no retry on client errors except 429", func(t *testing.T) {
		var callCount atomic.Int32
		secret := "test-secret"

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error": "bad request"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       5 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)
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

func TestSignedWebhookClient_HealthCheck(t *testing.T) {
	t.Run("healthy webhook endpoint", func(t *testing.T) {
		secret := "test-secret"

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify health check has signature
			assert.NotEmpty(t, r.Header.Get("X-Webhook-Signature"))

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       5 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)

		ctx := context.Background()
		err := client.HealthCheck(ctx)

		assert.NoError(t, err)
	})

	t.Run("unhealthy webhook endpoint", func(t *testing.T) {
		secret := "test-secret"

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error": "service unavailable"}`))
		}))
		defer server.Close()

		config := &Config{
			WebhookURL:    server.URL,
			Secret:        secret,
			MaxRetries:    3,
			Timeout:       5 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config)

		ctx := context.Background()
		err := client.HealthCheck(ctx)

		assert.Error(t, err)
	})
}

func TestSignedWebhookClient_GetMetrics(t *testing.T) {
	secret := "test-secret"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success": true}`))
	}))
	defer server.Close()

	config := &Config{
		WebhookURL:    server.URL,
		Secret:        secret,
		MaxRetries:    3,
		Timeout:       5 * time.Second,
		SignatureAlgo: "sha256",
	}

	client := NewSignedWebhookClient(config)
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

func TestSignedWebhookClient_WithOptions(t *testing.T) {
	t.Run("with custom http client", func(t *testing.T) {
		customHTTPClient := &http.Client{
			Timeout: 10 * time.Second,
		}

		config := &Config{
			WebhookURL:    "https://example.com/webhook",
			Secret:        "test-secret",
			MaxRetries:    3,
			Timeout:       5 * time.Second,
			SignatureAlgo: "sha256",
		}

		client := NewSignedWebhookClient(config, WithHTTPClient(customHTTPClient))

		assert.NotNil(t, client)
		assert.Equal(t, customHTTPClient, client.httpClient)
	})
}
