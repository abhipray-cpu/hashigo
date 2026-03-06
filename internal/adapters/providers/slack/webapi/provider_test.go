package webapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProvider(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		setup   func() *httptest.Server
		wantErr bool
	}{
		{
			name: "valid config",
			setup: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/auth.test" {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusOK)
						_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
					}
				}))
			},
			config: &Config{
				BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
			},
			wantErr: false,
		},
		{
			name:    "invalid config",
			config:  &Config{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *httptest.Server
			if tt.setup != nil {
				server = tt.setup()
				defer server.Close()
				tt.config.APIBase = server.URL
			}

			provider, err := NewProvider(tt.config)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, provider)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, provider)
				assert.Equal(t, "slack-webapi", provider.Name())
			}
		})
	}
}

func TestProvider_Name(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:  server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	assert.Equal(t, "slack-webapi", provider.Name())
}

func TestProvider_Support(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:  server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	tests := []struct {
		channel domain.Channel
		want    bool
	}{
		{domain.ChannelSlack, true},
		{domain.ChannelEmail, false},
		{domain.ChannelSMS, false},
		{domain.ChannelPush, false},
	}

	for _, tt := range tests {
		t.Run(tt.channel.String(), func(t *testing.T) {
			assert.Equal(t, tt.want, provider.Support(tt.channel))
		})
	}
}

func TestProvider_Send_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		} else {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "channel": "C123456", "ts": "1234567890.000001"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken:         "xoxb-test-000000000-000000000-testslackbottoken000000000",
		DefaultChannelID: "C123456",
		Timeout:          5 * time.Second,
		MaxRetries:       3,
		RetryBackoff:     100 * time.Millisecond,
		RateLimitWait:    5 * time.Second,
		APIBase:          server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		ID:        ulid.Make().String(),
		Subject:   "Test Alert",
		Body:      "This is a test message",
		Channel:   domain.ChannelSlack,
		Priority:  domain.PriorityHigh,
		CreatedAt: time.Now(),
	}

	ctx := context.Background()
	err = provider.Send(ctx, notification)
	require.NoError(t, err)

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(1), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
}

func TestProvider_Send_ValidationErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:  server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	tests := []struct {
		name         string
		notification *domain.Notification
		wantErr      string
	}{
		{
			name:         "nil notification",
			notification: nil,
			wantErr:      "notification cannot be nil",
		},
		{
			name: "wrong channel",
			notification: &domain.Notification{
				ID:      ulid.Make().String(),
				Body:    "Test",
				Channel: domain.ChannelEmail,
			},
			wantErr: "unsupported channel",
		},
		{
			name: "empty body",
			notification: &domain.Notification{
				ID:      ulid.Make().String(),
				Channel: domain.ChannelSlack,
			},
			wantErr: "body is required",
		},
		{
			name: "missing channel ID",
			notification: &domain.Notification{
				ID:      ulid.Make().String(),
				Body:    "Test",
				Channel: domain.ChannelSlack,
			},
			wantErr: "channel ID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			err := provider.Send(ctx, tt.notification)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestProvider_HealthCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:  server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	ctx := context.Background()
	err = provider.HealthCheck(ctx)
	require.NoError(t, err)
}

func TestProvider_GetMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:  server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(0), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
}

func TestProvider_Shutdown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:  server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.Shutdown()
	require.NoError(t, err)
}

func TestProvider_Send_Concurrent(t *testing.T) {
	requestCount := int64(0)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		} else {
			atomic.AddInt64(&requestCount, 1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "channel": "C123456", "ts": "1234567890.000001"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken:         "xoxb-test-000000000-000000000-testslackbottoken000000000",
		DefaultChannelID: "C123456",
		Timeout:          5 * time.Second,
		MaxRetries:       3,
		RetryBackoff:     50 * time.Millisecond,
		RateLimitWait:    5 * time.Second,
		APIBase:          server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	const numGoroutines = 100
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	ctx := context.Background()

	for i := 0; i < numGoroutines; i++ {
		go func(idx int) {
			defer wg.Done()

			notification := &domain.Notification{
				ID:        ulid.Make().String(),
				Body:      fmt.Sprintf("Message %d", idx),
				Channel:   domain.ChannelSlack,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			}

			err := provider.Send(ctx, notification)
			assert.NoError(t, err)
		}(i)
	}

	wg.Wait()

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(numGoroutines), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
	assert.Equal(t, int64(numGoroutines), atomic.LoadInt64(&requestCount))
}

func TestProvider_Metrics_RaceSafety(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth.test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:  server.URL,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	const numGoroutines = 50
	var wg sync.WaitGroup
	wg.Add(numGoroutines * 2)

	// Concurrent increments
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			atomic.AddInt64(&provider.sendCount, 1)
		}()

		go func() {
			defer wg.Done()
			atomic.AddInt64(&provider.errorCount, 1)
		}()
	}

	// Concurrent reads
	for i := 0; i < numGoroutines; i++ {
		go func() {
			_ = provider.GetMetrics()
		}()
	}

	wg.Wait()

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(numGoroutines), metrics["send_count"])
	assert.Equal(t, int64(numGoroutines), metrics["error_count"])
}
