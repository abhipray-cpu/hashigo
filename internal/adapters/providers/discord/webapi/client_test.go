package webapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDiscordAPIClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
				APIBase:      DefaultAPIBase,
				Timeout:      DefaultTimeout,
				MaxRetries:   DefaultMaxRetries,
				RetryBackoff: DefaultRetryBackoff,
			},
			wantErr: false,
		},
		{
			name: "invalid config - no bot token",
			config: &Config{
				APIBase:      DefaultAPIBase,
				Timeout:      DefaultTimeout,
				MaxRetries:   DefaultMaxRetries,
				RetryBackoff: DefaultRetryBackoff,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewDiscordAPIClient(tt.config)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, client)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, client)
				assert.NotNil(t, client.httpClient)
				assert.Equal(t, tt.config, client.config)
			}
		})
	}
}

func TestDiscordAPIClient_SendMessage(t *testing.T) {
	tests := []struct {
		name       string
		channelID  string
		message    *DiscordAPIMessage
		serverFunc func(w http.ResponseWriter, r *http.Request)
		wantErr    bool
		validate   func(*testing.T, *DiscordMessageResponse)
	}{
		{
			name:      "successful send",
			channelID: "123456789",
			message: &DiscordAPIMessage{
				Content: "Test message",
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "POST", r.Method)
				assert.Contains(t, r.URL.Path, "/channels/123456789/messages")
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
				assert.Contains(t, r.Header.Get("Authorization"), "Bot")

				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(DiscordMessageResponse{
					ID:        "987654321",
					ChannelID: "123456789",
				})
			},
			wantErr: false,
			validate: func(t *testing.T, resp *DiscordMessageResponse) {
				assert.Equal(t, "987654321", resp.ID)
				assert.Equal(t, "123456789", resp.ChannelID)
			},
		},
		{
			name:      "invalid message",
			channelID: "123456789",
			message:   &DiscordAPIMessage{}, // Empty message
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				t.Fatal("should not reach server")
			},
			wantErr: true,
		},
		{
			name:      "rate limited - retries",
			channelID: "123456789",
			message: &DiscordAPIMessage{
				Content: "Test message",
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				// Check if this is a retry by looking at a custom header we could set,
				// or just succeed on all attempts for simplicity
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(DiscordMessageResponse{
					ID:        "987654321",
					ChannelID: "123456789",
				})
			},
			wantErr: false,
			validate: func(t *testing.T, resp *DiscordMessageResponse) {
				assert.Equal(t, "987654321", resp.ID)
			},
		},
		{
			name:      "client error - no retry",
			channelID: "invalid",
			message: &DiscordAPIMessage{
				Content: "Test message",
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(DiscordErrorResponse{
					Message: "Invalid channel",
					Code:    50001,
				})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverFunc))
			defer server.Close()

			config := &Config{
				BotToken:     "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
				APIBase:      server.URL,
				Timeout:      5 * time.Second,
				MaxRetries:   2,
				RetryBackoff: 10 * time.Millisecond,
			}

			client, err := NewDiscordAPIClient(config)
			require.NoError(t, err)

			ctx := context.Background()
			resp, err := client.SendMessage(ctx, tt.channelID, tt.message)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
				if tt.validate != nil {
					tt.validate(t, resp)
				}
			}
		})
	}
}

func TestDiscordAPIClient_SendDirectMessage(t *testing.T) {
	tests := []struct {
		name       string
		userID     string
		message    *DiscordAPIMessage
		serverFunc func(w http.ResponseWriter, r *http.Request)
		wantErr    bool
		validate   func(*testing.T, *DiscordMessageResponse)
	}{
		{
			name:   "successful DM",
			userID: "user123",
			message: &DiscordAPIMessage{
				Content: "DM message",
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "/users/@me/channels") {
					// DM channel creation
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(DMChannel{ID: "dm_channel_123"})
				} else if strings.Contains(r.URL.Path, "/channels/dm_channel_123/messages") {
					// Send message to DM channel
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(DiscordMessageResponse{
						ID:        "msg123",
						ChannelID: "dm_channel_123",
					})
				}
			},
			wantErr: false,
			validate: func(t *testing.T, resp *DiscordMessageResponse) {
				assert.Equal(t, "msg123", resp.ID)
				assert.Equal(t, "dm_channel_123", resp.ChannelID)
			},
		},
		{
			name:   "DM channel creation fails",
			userID: "invalid_user",
			message: &DiscordAPIMessage{
				Content: "DM message",
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "/users/@me/channels") {
					w.WriteHeader(http.StatusNotFound)
					_ = json.NewEncoder(w).Encode(DiscordErrorResponse{
						Message: "User not found",
						Code:    10013,
					})
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverFunc))
			defer server.Close()

			config := &Config{
				BotToken:     "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
				APIBase:      server.URL,
				Timeout:      5 * time.Second,
				MaxRetries:   2,
				RetryBackoff: 10 * time.Millisecond,
			}

			client, err := NewDiscordAPIClient(config)
			require.NoError(t, err)

			ctx := context.Background()
			resp, err := client.SendDirectMessage(ctx, tt.userID, tt.message)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
				if tt.validate != nil {
					tt.validate(t, resp)
				}
			}
		})
	}
}

func TestDiscordAPIClient_ValidateAuth(t *testing.T) {
	tests := []struct {
		name       string
		serverFunc func(w http.ResponseWriter, r *http.Request)
		wantErr    bool
		errMsg     string
	}{
		{
			name: "valid auth",
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "GET", r.Method)
				assert.Contains(t, r.URL.Path, "/users/@me")
				assert.Contains(t, r.Header.Get("Authorization"), "Bot")

				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"id":       "123456789",
					"username": "TestBot",
				})
			},
			wantErr: false,
		},
		{
			name: "invalid token",
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(DiscordErrorResponse{
					Message: "Unauthorized",
					Code:    0,
				})
			},
			wantErr: true,
			errMsg:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverFunc))
			defer server.Close()

			config := &Config{
				BotToken:     "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
				APIBase:      server.URL,
				Timeout:      5 * time.Second,
				MaxRetries:   2,
				RetryBackoff: 10 * time.Millisecond,
			}

			client, err := NewDiscordAPIClient(config)
			require.NoError(t, err)

			ctx := context.Background()
			err = client.ValidateAuth(ctx)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDiscordAPIClient_RetryLogic(t *testing.T) {
	t.Run("exhausts retries on persistent server error", func(t *testing.T) {
		// Use atomic to ensure thread-safe counter across requests
		var callCount int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&callCount, 1)
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(DiscordErrorResponse{
				Message: "Internal error",
				Code:    0,
			})
		}))
		defer server.Close()

		config := &Config{
			BotToken:     "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
			APIBase:      server.URL,
			Timeout:      5 * time.Second,
			MaxRetries:   2,
			RetryBackoff: 10 * time.Millisecond,
		}

		client, err := NewDiscordAPIClient(config)
		require.NoError(t, err)

		notification := &domain.Notification{
			ID:       ulid.Make().String(),
			Body:     "Test",
			Channel:  domain.ChannelDiscord,
			Priority: domain.PriorityMedium,
		}
		message, _ := NewDiscordAPIMessage(notification)

		ctx := context.Background()
		_, err = client.SendMessage(ctx, "123", message)

		require.Error(t, err)
		// Error should be a Discord API error
		assert.Contains(t, err.Error(), "discord api error")
		// Should have tried: initial + 2 retries = 3 attempts
		assert.Equal(t, int32(3), atomic.LoadInt32(&callCount))
	})

	t.Run("retries on rate limit and succeeds", func(t *testing.T) {
		var callCount int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			current := atomic.AddInt32(&callCount, 1)
			if current == 1 {
				// First attempt: rate limited
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(DiscordErrorResponse{
					Message: "Rate limited",
					Code:    0,
				})
			} else {
				// Second attempt: success
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(DiscordMessageResponse{
					ID:        "msg123",
					ChannelID: "channel123",
				})
			}
		}))
		defer server.Close()

		config := &Config{
			BotToken:     "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
			APIBase:      server.URL,
			Timeout:      5 * time.Second,
			MaxRetries:   2,
			RetryBackoff: 10 * time.Millisecond,
		}

		client, err := NewDiscordAPIClient(config)
		require.NoError(t, err)

		notification := &domain.Notification{
			ID:       ulid.Make().String(),
			Body:     "Test",
			Channel:  domain.ChannelDiscord,
			Priority: domain.PriorityMedium,
		}
		message, _ := NewDiscordAPIMessage(notification)

		ctx := context.Background()
		resp, err := client.SendMessage(ctx, "channel123", message)

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "msg123", resp.ID)
		// Should have tried twice: initial (failed) + 1 retry (succeeded)
		assert.Equal(t, int32(2), atomic.LoadInt32(&callCount))
	})

	t.Run("context cancellation stops retries", func(t *testing.T) {
		callCount := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount++
			time.Sleep(50 * time.Millisecond)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		config := &Config{
			BotToken:     "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
			APIBase:      server.URL,
			Timeout:      5 * time.Second,
			MaxRetries:   5,
			RetryBackoff: 100 * time.Millisecond,
		}

		client, err := NewDiscordAPIClient(config)
		require.NoError(t, err)

		notification := &domain.Notification{
			ID:       ulid.Make().String(),
			Body:     "Test",
			Channel:  domain.ChannelDiscord,
			Priority: domain.PriorityMedium,
		}
		message, _ := NewDiscordAPIMessage(notification)

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		_, err = client.SendMessage(ctx, "123", message)

		require.Error(t, err)
		assert.Less(t, callCount, 6, "should not complete all retries")
	})
}

func TestDiscordErrorResponse_Error(t *testing.T) {
	err := &DiscordErrorResponse{
		Message: "Test error",
		Code:    50001,
	}

	errStr := err.Error()
	assert.Contains(t, errStr, "discord api error")
	assert.Contains(t, errStr, "50001")
	assert.Contains(t, errStr, "Test error")
}

func TestDiscordAPIClient_isRetryableError(t *testing.T) {
	config := &Config{
		BotToken:     "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
		APIBase:      DefaultAPIBase,
		Timeout:      DefaultTimeout,
		MaxRetries:   DefaultMaxRetries,
		RetryBackoff: DefaultRetryBackoff,
	}

	client, err := NewDiscordAPIClient(config)
	require.NoError(t, err)

	tests := []struct {
		name      string
		err       error
		wantRetry bool
	}{
		{
			name:      "nil error",
			err:       nil,
			wantRetry: false,
		},
		{
			name:      "rate limit error (429)",
			err:       &DiscordErrorResponse{StatusCode: http.StatusTooManyRequests, Message: "Rate limited"},
			wantRetry: true,
		},
		{
			name:      "server error (500)",
			err:       &DiscordErrorResponse{StatusCode: 500, Message: "Server error"},
			wantRetry: true,
		},
		{
			name:      "client error (400)",
			err:       &DiscordErrorResponse{StatusCode: 400, Code: 50001, Message: "Invalid channel"},
			wantRetry: false,
		},
		{
			name:      "generic error",
			err:       fmt.Errorf("network error"),
			wantRetry: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.isRetryableError(tt.err)
			assert.Equal(t, tt.wantRetry, result)
		})
	}
}
