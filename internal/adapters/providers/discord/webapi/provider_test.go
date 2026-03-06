package webapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProvider(t *testing.T) {
	tests := []struct {
		name       string
		config     *Config
		serverFunc func(w http.ResponseWriter, r *http.Request)
		wantErr    bool
		errMsg     string
	}{
		{
			name: "valid configuration with successful auth",
			config: &Config{
				BotToken: "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/users/@me" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(map[string]string{
						"id": "123456789",
					})
				}
			},
			wantErr: false,
		},
		{
			name:    "nil config",
			config:  nil,
			wantErr: true,
			errMsg:  "cannot be nil",
		},
		{
			name:    "invalid bot token",
			config:  &Config{BotToken: "invalid"},
			wantErr: true,
			errMsg:  "bot token",
		},
		{
			name: "auth validation fails",
			config: &Config{
				BotToken: "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(DiscordErrorResponse{
					Message: "Unauthorized",
					Code:    0,
				})
			},
			wantErr: true,
			errMsg:  "validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *httptest.Server
			if tt.serverFunc != nil {
				server = httptest.NewServer(http.HandlerFunc(tt.serverFunc))
				defer server.Close()
				if tt.config != nil {
					tt.config.APIBase = server.URL
				}
			}

			provider, err := NewProvider(tt.config)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, provider)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				require.NoError(t, err)
				assert.NotNil(t, provider)
				assert.Equal(t, "discord-webapi", provider.Name())
				assert.Equal(t, domain.ChannelDiscord, provider.Channel())
			}
		})
	}
}

func TestProvider_Send(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		serverFunc   func(w http.ResponseWriter, r *http.Request)
		wantErr      bool
		errMsg       string
	}{
		{
			name: "send to Discord channel",
			notification: &domain.Notification{
				ID: ulid.Make().String(),
				Recipient: domain.Recipient{
					DiscordChannel: "123456789",
				},
				Body:      "Test message",
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/users/@me" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
					return
				}
				if r.Method == "POST" && r.URL.Path == "/channels/123456789/messages" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(DiscordMessageResponse{
						ID:        "msg123",
						ChannelID: "123456789",
					})
				}
			},
			wantErr: false,
		},
		{
			name: "send direct message to user",
			notification: &domain.Notification{
				ID: ulid.Make().String(),
				Recipient: domain.Recipient{
					DiscordUserID: "user123",
				},
				Body:      "DM message",
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityHigh,
				CreatedAt: time.Now(),
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/users/@me" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
					return
				}
				if r.URL.Path == "/users/@me/channels" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(DMChannel{ID: "dm123"})
					return
				}
				if r.Method == "POST" && r.URL.Path == "/channels/dm123/messages" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(DiscordMessageResponse{
						ID:        "msg456",
						ChannelID: "dm123",
					})
				}
			},
			wantErr: false,
		},
		{
			name:         "nil notification",
			notification: nil,
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/users/@me" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
				}
			},
			wantErr: true,
			errMsg:  "cannot be nil",
		},
		{
			name: "no recipient and no default channel",
			notification: &domain.Notification{
				ID:        ulid.Make().String(),
				Recipient: domain.Recipient{}, // Empty recipient
				Body:      "Test",
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			},
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/users/@me" {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
				}
			},
			wantErr: true,
			errMsg:  "no Discord recipient",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverFunc))
			defer server.Close()

			config := &Config{
				BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
				APIBase:      server.URL,
				Timeout:      5 * time.Second,
				MaxRetries:   2,
				RetryBackoff: 10 * time.Millisecond,
			}

			provider, err := NewProvider(config)
			require.NoError(t, err)

			ctx := context.Background()
			err = provider.Send(ctx, tt.notification)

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

func TestProvider_SendWithDefaultChannel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users/@me" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
			return
		}
		if r.Method == "POST" && r.URL.Path == "/channels/default123/messages" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(DiscordMessageResponse{
				ID:        "msg123",
				ChannelID: "default123",
			})
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken:         "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
		APIBase:          server.URL,
		DefaultChannelID: "default123",
		Timeout:          5 * time.Second,
		MaxRetries:       2,
		RetryBackoff:     10 * time.Millisecond,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		ID:        ulid.Make().String(),
		Recipient: domain.Recipient{}, // No Discord recipient
		Body:      "Test with default channel",
		Channel:   domain.ChannelDiscord,
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	ctx := context.Background()
	err = provider.Send(ctx, notification)
	require.NoError(t, err)
}

func TestProvider_HealthCheck(t *testing.T) {
	tests := []struct {
		name       string
		serverFunc func(w http.ResponseWriter, r *http.Request)
		wantErr    bool
	}{
		{
			name: "healthy",
			serverFunc: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
			},
			wantErr: false,
		},
		{
			name: "unhealthy - auth fails during health check",
			serverFunc: func() func(w http.ResponseWriter, r *http.Request) {
				callCount := 0
				return func(w http.ResponseWriter, r *http.Request) {
					callCount++
					// First call is initial validation (succeeds)
					// Second call is health check (fails)
					if callCount == 1 {
						w.WriteHeader(http.StatusOK)
						_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
					} else {
						w.WriteHeader(http.StatusUnauthorized)
					}
				}
			}(),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverFunc))
			defer server.Close()

			config := &Config{
				BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
				APIBase:      server.URL,
				Timeout:      5 * time.Second,
				MaxRetries:   2,
				RetryBackoff: 10 * time.Millisecond,
			}

			provider, err := NewProvider(config)
			require.NoError(t, err)

			ctx := context.Background()
			err = provider.HealthCheck(ctx)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestProvider_Stats(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users/@me" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(DiscordMessageResponse{
			ID:        "msg123",
			ChannelID: "channel123",
		})
	}))
	defer server.Close()

	config := &Config{
		BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
		APIBase:      server.URL,
		Timeout:      5 * time.Second,
		MaxRetries:   2,
		RetryBackoff: 10 * time.Millisecond,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	// Initial stats
	stats := provider.Stats()
	assert.Equal(t, uint64(0), stats["messages_sent"])
	assert.Equal(t, uint64(0), stats["messages_failed"])

	// Send successful message
	notification := &domain.Notification{
		ID: ulid.Make().String(),
		Recipient: domain.Recipient{
			DiscordChannel: "channel123",
		},
		Body:      "Test",
		Channel:   domain.ChannelDiscord,
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	ctx := context.Background()
	err = provider.Send(ctx, notification)
	require.NoError(t, err)

	// Check updated stats
	stats = provider.Stats()
	assert.Equal(t, uint64(1), stats["messages_sent"])
	assert.Equal(t, uint64(0), stats["messages_failed"])
}

func TestProvider_Close(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "bot123"})
	}))
	defer server.Close()

	config := &Config{
		BotToken:     "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyCCC",
		APIBase:      server.URL,
		Timeout:      5 * time.Second,
		MaxRetries:   2,
		RetryBackoff: 10 * time.Millisecond,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.Close()
	require.NoError(t, err)
}
