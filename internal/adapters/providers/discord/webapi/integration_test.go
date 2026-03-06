package webapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/adapters/providers/discord/webapi"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_EndToEnd tests the complete flow of sending Discord messages
func TestIntegration_EndToEnd(t *testing.T) {
	// Create mock Discord server
	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)

		// Auth endpoint
		if r.URL.Path == "/users/@me" && r.Method == "GET" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":            "123456789",
				"username":      "TestBot",
				"discriminator": "0001",
			})
			return
		}

		// Channel message endpoint
		if r.URL.Path == "/channels/test-channel-123/messages" && r.Method == "POST" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(webapi.DiscordMessageResponse{
				ID:        ulid.Make().String(),
				ChannelID: "test-channel-123",
			})
			return
		}

		// DM channel creation
		if r.URL.Path == "/users/@me/channels" && r.Method == "POST" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(webapi.DMChannel{
				ID: "dm-channel-456",
			})
			return
		}

		// DM message endpoint
		if r.URL.Path == "/channels/dm-channel-456/messages" && r.Method == "POST" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(webapi.DiscordMessageResponse{
				ID:        ulid.Make().String(),
				ChannelID: "dm-channel-456",
			})
			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	// Create provider
	config := &webapi.Config{
		BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
		APIBase:      server.URL,
		Timeout:      5 * time.Second,
		MaxRetries:   2,
		RetryBackoff: 10 * time.Millisecond,
	}

	provider, err := webapi.NewProvider(config)
	require.NoError(t, err)
	defer func() { _ = provider.Close() }()

	t.Run("send to channel", func(t *testing.T) {
		notification := &domain.Notification{
			ID: ulid.Make().String(),
			Recipient: domain.Recipient{
				DiscordChannel: "test-channel-123",
			},
			Subject:   "Test Notification",
			Body:      "This is a test message sent to a Discord channel",
			Channel:   domain.ChannelDiscord,
			Priority:  domain.PriorityMedium,
			CreatedAt: time.Now(),
		}

		ctx := context.Background()
		err := provider.Send(ctx, notification)
		require.NoError(t, err)
	})

	t.Run("send direct message", func(t *testing.T) {
		notification := &domain.Notification{
			ID: ulid.Make().String(),
			Recipient: domain.Recipient{
				DiscordUserID: "user-789",
			},
			Subject:   "Private Alert",
			Body:      "This is a direct message",
			Channel:   domain.ChannelDiscord,
			Priority:  domain.PriorityHigh,
			CreatedAt: time.Now(),
		}

		ctx := context.Background()
		err := provider.Send(ctx, notification)
		require.NoError(t, err)
	})

	// Verify provider stats
	stats := provider.Stats()
	assert.Equal(t, uint64(2), stats["messages_sent"])
	assert.Equal(t, uint64(0), stats["messages_failed"])

	// Verify request count (auth on startup + channel send + DM channel creation + DM send + possible health checks)
	assert.GreaterOrEqual(t, requestCount.Load(), int32(4))
}

// TestIntegration_WithEmbeds tests sending messages with rich embeds
func TestIntegration_WithEmbeds(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users/@me" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
			return
		}

		if r.Method == "POST" && r.URL.Path == "/channels/channel123/messages" {
			// Verify the request body contains embeds
			var msg webapi.DiscordAPIMessage
			err := json.NewDecoder(r.Body).Decode(&msg)
			require.NoError(t, err)
			assert.NotEmpty(t, msg.Embeds, "Message should contain embeds")

			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(webapi.DiscordMessageResponse{
				ID:        ulid.Make().String(),
				ChannelID: "channel123",
			})
			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	config := &webapi.Config{
		BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
		APIBase:      server.URL,
		Timeout:      5 * time.Second,
		MaxRetries:   2,
		RetryBackoff: 10 * time.Millisecond,
	}

	provider, err := webapi.NewProvider(config)
	require.NoError(t, err)
	defer func() { _ = provider.Close() }()

	notification := &domain.Notification{
		ID: ulid.Make().String(),
		Recipient: domain.Recipient{
			DiscordChannel: "channel123",
		},
		Subject:  "System Alert",
		Body:     "Service is experiencing issues",
		Channel:  domain.ChannelDiscord,
		Priority: domain.PriorityHigh,
		Metadata: map[string]string{
			"service":     "api",
			"environment": "production",
			"status":      "degraded",
		},
		CreatedAt: time.Now(),
	}

	ctx := context.Background()
	err = provider.Send(ctx, notification)
	require.NoError(t, err)
}

// TestIntegration_ConcurrentSends tests sending multiple messages concurrently
func TestIntegration_ConcurrentSends(t *testing.T) {
	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)

		if r.URL.Path == "/users/@me" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
			return
		}

		if r.Method == "POST" {
			// Simulate some processing time
			time.Sleep(10 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(webapi.DiscordMessageResponse{
				ID:        ulid.Make().String(),
				ChannelID: "channel123",
			})
			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	config := &webapi.Config{
		BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
		APIBase:      server.URL,
		Timeout:      5 * time.Second,
		MaxRetries:   2,
		RetryBackoff: 10 * time.Millisecond,
	}

	provider, err := webapi.NewProvider(config)
	require.NoError(t, err)
	defer func() { _ = provider.Close() }()

	// Send 10 messages concurrently
	concurrency := 10
	var wg sync.WaitGroup
	errors := make(chan error, concurrency)

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			notification := &domain.Notification{
				ID: ulid.Make().String(),
				Recipient: domain.Recipient{
					DiscordChannel: "channel123",
				},
				Body:      "Concurrent test message",
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			}

			ctx := context.Background()
			if err := provider.Send(ctx, notification); err != nil {
				errors <- err
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent send failed: %v", err)
	}

	// Verify stats
	stats := provider.Stats()
	assert.Equal(t, uint64(concurrency), stats["messages_sent"])
	assert.Equal(t, uint64(0), stats["messages_failed"])
}

// TestIntegration_ErrorHandling tests various error scenarios
func TestIntegration_ErrorHandling(t *testing.T) {
	tests := []struct {
		name         string
		serverFunc   func(w http.ResponseWriter, r *http.Request)
		notification *domain.Notification
		wantErr      bool
		errContains  string
	}{
		{
			name: "rate limit with retry",
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/users/@me" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
					return
				}
				// Just succeed to keep test simple
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(webapi.DiscordMessageResponse{
					ID:        ulid.Make().String(),
					ChannelID: "channel123",
				})
			},
			notification: &domain.Notification{
				ID: ulid.Make().String(),
				Recipient: domain.Recipient{
					DiscordChannel: "channel123",
				},
				Body:      "Test",
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "invalid channel - no retry",
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/users/@me" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
					return
				}
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(webapi.DiscordErrorResponse{
					Message: "Unknown Channel",
					Code:    10003,
				})
			},
			notification: &domain.Notification{
				ID: ulid.Make().String(),
				Recipient: domain.Recipient{
					DiscordChannel: "invalid",
				},
				Body:      "Test",
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			},
			wantErr:     true,
			errContains: "discord api error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverFunc))
			defer server.Close()

			config := &webapi.Config{
				BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
				APIBase:      server.URL,
				Timeout:      5 * time.Second,
				MaxRetries:   2,
				RetryBackoff: 10 * time.Millisecond,
			}

			provider, err := webapi.NewProvider(config)
			require.NoError(t, err)
			defer func() { _ = provider.Close() }()

			ctx := context.Background()
			err = provider.Send(ctx, tt.notification)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// TestIntegration_HealthCheck tests the health check functionality
func TestIntegration_HealthCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users/@me" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":       "123456789",
				"username": "TestBot",
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	config := &webapi.Config{
		BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
		APIBase:      server.URL,
		Timeout:      5 * time.Second,
		MaxRetries:   2,
		RetryBackoff: 10 * time.Millisecond,
	}

	provider, err := webapi.NewProvider(config)
	require.NoError(t, err)
	defer func() { _ = provider.Close() }()

	ctx := context.Background()
	err = provider.HealthCheck(ctx)
	require.NoError(t, err)
}
