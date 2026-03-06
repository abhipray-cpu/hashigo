package webapi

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

func TestTeamsAPIClient_SendMessage(t *testing.T) {
	tests := []struct {
		name           string
		message        *Message
		serverResponse int
		serverBody     string
		expectError    bool
		errorContains  string
	}{
		{
			name: "successful message send",
			message: &Message{
				Text: "Test notification",
			},
			serverResponse: http.StatusCreated,
			serverBody:     `{"id": "1234567890"}`,
			expectError:    false,
		},
		{
			name: "successful message with adaptive card",
			message: &Message{
				Attachments: []Attachment{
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
			serverResponse: http.StatusCreated,
			serverBody:     `{"id": "1234567890"}`,
			expectError:    false,
		},
		{
			name: "invalid authentication",
			message: &Message{
				Text: "Test",
			},
			serverResponse: http.StatusUnauthorized,
			serverBody:     `{"error": {"code": "Unauthorized", "message": "Invalid authentication token"}}`,
			expectError:    true,
			errorContains:  "401",
		},
		{
			name: "rate limited",
			message: &Message{
				Text: "Test",
			},
			serverResponse: http.StatusTooManyRequests,
			serverBody:     `{"error": {"code": "TooManyRequests", "message": "Rate limit exceeded"}}`,
			expectError:    true,
			errorContains:  "429",
		},
		{
			name: "server error",
			message: &Message{
				Text: "Test",
			},
			serverResponse: http.StatusInternalServerError,
			serverBody:     `{"error": {"code": "InternalServerError", "message": "Service unavailable"}}`,
			expectError:    true,
			errorContains:  "500",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify request method
				assert.Equal(t, http.MethodPost, r.Method)

				// Verify Content-Type
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

				// Verify Authorization header
				assert.Contains(t, r.Header.Get("Authorization"), "Bearer")

				// Verify request body
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)

				var reqMsg Message
				err = json.Unmarshal(body, &reqMsg)
				require.NoError(t, err)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.serverResponse)
				_, _ = w.Write([]byte(tt.serverBody))
			}))
			defer server.Close()

			client := &TeamsAPIClient{
				botToken:   "test-bot-token",
				httpClient: &http.Client{Timeout: 5 * time.Second},
				baseURL:    server.URL,
				maxRetries: 3,
			}

			ctx := context.Background()
			resp, err := client.SendMessage(ctx, tt.message)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorContains)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.NotEmpty(t, resp.ID)
			}
		})
	}
}

func TestTeamsAPIClient_SendDirectMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if creating conversation or sending message
		switch r.URL.Path {
		case "/v3/conversations":
			// Creating conversation
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": "conversation123", "serviceUrl": "https://smba.trafficmanager.net/teams/"}`))
		case "/v3/conversations/conversation123/activities":
			// Sending message
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": "message123"}`))
		}
	}))
	defer server.Close()

	client := &TeamsAPIClient{
		botToken:   "test-bot-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		baseURL:    server.URL,
		maxRetries: 3,
	}

	ctx := context.Background()
	message := &Message{
		Text: "Direct message test",
	}

	resp, err := client.SendDirectMessage(ctx, "user-aad-id-123", message)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "message123", resp.ID)
}

func TestTeamsAPIClient_SendChannelMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Contains(t, r.URL.Path, "/v3/conversations/channel123/activities")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id": "message456"}`))
	}))
	defer server.Close()

	client := &TeamsAPIClient{
		botToken:   "test-bot-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		baseURL:    server.URL,
		maxRetries: 3,
	}

	ctx := context.Background()
	message := &Message{
		Text: "Channel message test",
	}

	resp, err := client.SendChannelMessage(ctx, "channel123", message)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "message456", resp.ID)
}

func TestTeamsAPIClient_UpdateMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Contains(t, r.URL.Path, "/v3/conversations/conv123/activities/msg123")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id": "msg123"}`))
	}))
	defer server.Close()

	client := &TeamsAPIClient{
		botToken:   "test-bot-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		baseURL:    server.URL,
		maxRetries: 3,
	}

	ctx := context.Background()
	message := &Message{
		Text: "Updated message",
	}

	err := client.UpdateMessage(ctx, "conv123", "msg123", message)

	assert.NoError(t, err)
}

func TestTeamsAPIClient_DeleteMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Contains(t, r.URL.Path, "/v3/conversations/conv123/activities/msg123")

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := &TeamsAPIClient{
		botToken:   "test-bot-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		baseURL:    server.URL,
		maxRetries: 3,
	}

	ctx := context.Background()

	err := client.DeleteMessage(ctx, "conv123", "msg123")

	assert.NoError(t, err)
}

func TestTeamsAPIClient_RetryLogic(t *testing.T) {
	t.Run("exhausts retries on persistent server error", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error": {"code": "InternalServerError", "message": "Service error"}}`))
		}))
		defer server.Close()

		client := &TeamsAPIClient{
			botToken:   "test-token",
			httpClient: &http.Client{Timeout: 5 * time.Second},
			baseURL:    server.URL,
			maxRetries: 3,
		}

		ctx := context.Background()
		message := &Message{Text: "Test"}

		_, err := client.SendMessage(ctx, message)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "500")
		// Should make initial attempt + 2 retries = 3 total calls
		assert.Equal(t, int32(3), callCount.Load())
	})

	t.Run("retries on rate limit and succeeds", func(t *testing.T) {
		var callCount atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			count := callCount.Add(1)
			w.Header().Set("Content-Type", "application/json")

			if count == 1 {
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error": {"code": "TooManyRequests", "message": "Rate limited"}}`))
			} else {
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id": "success123"}`))
			}
		}))
		defer server.Close()

		client := &TeamsAPIClient{
			botToken:   "test-token",
			httpClient: &http.Client{Timeout: 10 * time.Second},
			baseURL:    server.URL,
			maxRetries: 3,
		}

		ctx := context.Background()
		message := &Message{Text: "Test"}

		resp, err := client.SendMessage(ctx, message)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "success123", resp.ID)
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

		client := &TeamsAPIClient{
			botToken:   "test-token",
			httpClient: &http.Client{Timeout: 5 * time.Second},
			baseURL:    server.URL,
			maxRetries: 3,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		defer cancel()

		message := &Message{Text: "Test"}

		_, err := client.SendMessage(ctx, message)

		assert.Error(t, err)
		// Should stop early due to context cancellation
		assert.LessOrEqual(t, callCount.Load(), int32(2))
	})
}

func TestTeamsAPIClient_HealthCheck(t *testing.T) {
	t.Run("healthy service", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := &TeamsAPIClient{
			botToken:   "test-token",
			httpClient: &http.Client{Timeout: 5 * time.Second},
			baseURL:    server.URL,
			maxRetries: 3,
		}

		ctx := context.Background()
		err := client.HealthCheck(ctx)

		assert.NoError(t, err)
	})

	t.Run("unhealthy service", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer server.Close()

		client := &TeamsAPIClient{
			botToken:   "test-token",
			httpClient: &http.Client{Timeout: 5 * time.Second},
			baseURL:    server.URL,
			maxRetries: 3,
		}

		ctx := context.Background()
		err := client.HealthCheck(ctx)

		assert.Error(t, err)
	})
}

func TestTeamsAPIClient_Metrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id": "123"}`))
	}))
	defer server.Close()

	client := &TeamsAPIClient{
		botToken:   "test-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		baseURL:    server.URL,
		maxRetries: 3,
	}

	ctx := context.Background()

	// Send a few messages
	for i := 0; i < 3; i++ {
		_, _ = client.SendMessage(ctx, &Message{Text: "Test"})
	}

	metrics := client.GetMetrics()

	assert.NotNil(t, metrics)
	assert.GreaterOrEqual(t, metrics.TotalRequests, int64(3))
	assert.GreaterOrEqual(t, metrics.SuccessfulRequests, int64(3))
}
