package webhook

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTeamsWebhookClient_SendMessage(t *testing.T) {
	tests := []struct {
		name           string
		message        *WebhookMessage
		serverResponse int
		serverBody     string
		expectError    bool
		errorContains  string
	}{
		{
			name: "successful message card send",
			message: &WebhookMessage{
				Type:       "MessageCard",
				Context:    "http://schema.org/extensions",
				ThemeColor: "0076D7",
				Summary:    "Test notification",
				Text:       "This is a test message",
			},
			serverResponse: http.StatusOK,
			serverBody:     "1",
			expectError:    false,
		},
		{
			name: "successful adaptive card send",
			message: &WebhookMessage{
				Type: "message",
				Attachments: []WebhookAttachment{
					{
						ContentType: "application/vnd.microsoft.card.adaptive",
						Content: map[string]interface{}{
							"type":    "AdaptiveCard",
							"version": "1.4",
							"body": []map[string]interface{}{
								{
									"type": "TextBlock",
									"text": "Hello Teams!",
								},
							},
						},
					},
				},
			},
			serverResponse: http.StatusOK,
			serverBody:     "1",
			expectError:    false,
		},
		{
			name: "webhook not found",
			message: &WebhookMessage{
				Type: "MessageCard",
				Text: "Test",
			},
			serverResponse: http.StatusNotFound,
			serverBody:     "Webhook not found",
			expectError:    true,
			errorContains:  "404",
		},
		{
			name: "rate limited",
			message: &WebhookMessage{
				Type: "MessageCard",
				Text: "Test",
			},
			serverResponse: http.StatusTooManyRequests,
			serverBody:     "Rate limit exceeded",
			expectError:    true,
			errorContains:  "429",
		},
		{
			name: "server error",
			message: &WebhookMessage{
				Type: "MessageCard",
				Text: "Test",
			},
			serverResponse: http.StatusInternalServerError,
			serverBody:     "Internal server error",
			expectError:    true,
			errorContains:  "500",
		},
		{
			name: "bad request",
			message: &WebhookMessage{
				Type: "MessageCard",
				Text: "Test",
			},
			serverResponse: http.StatusBadRequest,
			serverBody:     "Invalid payload",
			expectError:    true,
			errorContains:  "400",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify request method
				assert.Equal(t, http.MethodPost, r.Method)

				// Verify Content-Type
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

				// Verify request body
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)

				var reqMsg WebhookMessage
				err = json.Unmarshal(body, &reqMsg)
				require.NoError(t, err)

				w.WriteHeader(tt.serverResponse)
				_, _ = w.Write([]byte(tt.serverBody))
			}))
			defer server.Close()

			client := NewTeamsWebhookClient(server.URL)

			ctx := context.Background()
			err := client.SendMessage(ctx, tt.message)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorContains)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTeamsWebhookClient_RetryLogic(t *testing.T) {
	t.Run("exhausts retries on persistent server error", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("Server error"))
		}))
		defer server.Close()

		client := NewTeamsWebhookClient(server.URL, WithMaxRetries(3))

		ctx := context.Background()
		message := &WebhookMessage{
			Type: "MessageCard",
			Text: "Test",
		}

		err := client.SendMessage(ctx, message)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "500")
		// Should make initial attempt + 2 retries = 3 total calls
		assert.Equal(t, int32(3), callCount.Load())
	})

	t.Run("retries on rate limit and succeeds", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			count := callCount.Add(1)

			if count == 1 {
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte("Rate limited"))
			} else {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("1"))
			}
		}))
		defer server.Close()

		client := NewTeamsWebhookClient(server.URL, WithMaxRetries(3))

		ctx := context.Background()
		message := &WebhookMessage{
			Type: "MessageCard",
			Text: "Test",
		}

		err := client.SendMessage(ctx, message)

		assert.NoError(t, err)
		assert.Equal(t, int32(2), callCount.Load())
	})

	t.Run("context cancellation stops retries", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		client := NewTeamsWebhookClient(server.URL, WithMaxRetries(5))

		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		defer cancel()

		message := &WebhookMessage{
			Type: "MessageCard",
			Text: "Test",
		}

		err := client.SendMessage(ctx, message)

		assert.Error(t, err)
		// Should stop early due to context cancellation
		assert.LessOrEqual(t, callCount.Load(), int32(2))
	})

	t.Run("no retry on client errors", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("Bad request"))
		}))
		defer server.Close()

		client := NewTeamsWebhookClient(server.URL, WithMaxRetries(3))

		ctx := context.Background()
		message := &WebhookMessage{
			Type: "MessageCard",
			Text: "Test",
		}

		err := client.SendMessage(ctx, message)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "400")
		// Should only try once - no retry on 4xx errors
		assert.Equal(t, int32(1), callCount.Load())
	})
}

func TestTeamsWebhookClient_HealthCheck(t *testing.T) {
	t.Run("healthy webhook", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("1"))
		}))
		defer server.Close()

		client := NewTeamsWebhookClient(server.URL)

		ctx := context.Background()
		err := client.HealthCheck(ctx)

		assert.NoError(t, err)
	})

	t.Run("unhealthy webhook", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		client := NewTeamsWebhookClient(server.URL)

		ctx := context.Background()
		err := client.HealthCheck(ctx)

		assert.Error(t, err)
	})
}

func TestTeamsWebhookClient_GetMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("1"))
	}))
	defer server.Close()

	client := NewTeamsWebhookClient(server.URL)

	ctx := context.Background()

	// Send a few messages
	for i := 0; i < 3; i++ {
		_ = client.SendMessage(ctx, &WebhookMessage{Type: "MessageCard", Text: "Test"})
	}

	metrics := client.GetMetrics()

	assert.NotNil(t, metrics)
	assert.GreaterOrEqual(t, metrics.TotalRequests, int64(3))
	assert.GreaterOrEqual(t, metrics.SuccessfulRequests, int64(3))
}

func TestTeamsWebhookClient_WithOptions(t *testing.T) {
	t.Run("with custom http client", func(t *testing.T) {
		customClient := &http.Client{Timeout: 5 * time.Second}
		client := NewTeamsWebhookClient("https://example.com", WithHTTPClient(customClient))

		assert.NotNil(t, client)
	})

	t.Run("with custom timeout", func(t *testing.T) {
		client := NewTeamsWebhookClient("https://example.com", WithTimeout(10*time.Second))

		assert.NotNil(t, client)
	})

	t.Run("with max retries", func(t *testing.T) {
		client := NewTeamsWebhookClient("https://example.com", WithMaxRetries(5))

		assert.NotNil(t, client)
	})
}
