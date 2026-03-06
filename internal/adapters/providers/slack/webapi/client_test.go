package webapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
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
			client, err := NewClient(tt.config)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, client)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, client)
				assert.NotNil(t, client.httpClient)
			}
		})
	}
}

func TestClient_SendMessage_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Contains(t, r.Header.Get("Authorization"), "Bearer xoxb-")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok": true, "channel": "C123456", "ts": "1234567890.000001"}`))
	}))
	defer server.Close()

	config := &Config{
		BotToken:      "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:       server.URL,
		Timeout:       5 * time.Second,
		MaxRetries:    3,
		RetryBackoff:  100 * time.Millisecond,
		RateLimitWait: 5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		ID:        ulid.Make().String(),
		Body:      "Test message",
		Channel:   domain.ChannelSlack,
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	msg, err := NewSlackAPIMessage(notification, "C123456")
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, msg)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.OK)
	assert.Equal(t, "C123456", resp.Channel)
}

func TestClient_SendMessage_RetryOnServerError(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.Header().Set("Content-Type", "application/json")
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"ok": false, "error": "internal_error"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok": true, "channel": "C123456", "ts": "1234567890.000001"}`))
	}))
	defer server.Close()

	config := &Config{
		BotToken:      "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:       server.URL,
		Timeout:       5 * time.Second,
		MaxRetries:    3,
		RetryBackoff:  50 * time.Millisecond,
		RateLimitWait: 5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		ID:        ulid.Make().String(),
		Body:      "Test message",
		Channel:   domain.ChannelSlack,
		CreatedAt: time.Now(),
	}

	msg, err := NewSlackAPIMessage(notification, "C123456")
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, msg)
	require.NoError(t, err)
	assert.Equal(t, 3, attempts)
	assert.True(t, resp.OK)
}

func TestClient_SendMessage_SlackAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok": false, "error": "channel_not_found"}`))
	}))
	defer server.Close()

	config := &Config{
		BotToken:      "xoxb-test-000000000-000000000-testslackbottoken000000000",
		Timeout:       5 * time.Second,
		MaxRetries:    0,
		RetryBackoff:  100 * time.Millisecond,
		RateLimitWait: 5 * time.Second,
		APIBase:       server.URL,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		ID:        ulid.Make().String(),
		Body:      "Test message",
		Channel:   domain.ChannelSlack,
		CreatedAt: time.Now(),
	}

	msg, err := NewSlackAPIMessage(notification, "C123456")
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, msg)
	require.Error(t, err)
	require.NotNil(t, resp) // Ensure resp is not nil before accessing fields
	assert.False(t, resp.OK)
}

func TestClient_TestAuth_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/auth.test", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok": true, "user_id": "U123456"}`))
	}))
	defer server.Close()

	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
		APIBase:  server.URL,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.TestAuth(ctx)
	require.NoError(t, err)
	assert.True(t, resp.OK)
}

func TestClient_Close(t *testing.T) {
	config := &Config{
		BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	err = client.Close()
	require.NoError(t, err)
}

func TestHTTPError_IsClientError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		want       bool
	}{
		{"400 Bad Request", 400, true},
		{"401 Unauthorized", 401, true},
		{"403 Forbidden", 403, true},
		{"404 Not Found", 404, true},
		{"429 Too Many Requests", 429, true},
		{"500 Internal Server Error", 500, false},
		{"502 Bad Gateway", 502, false},
		{"200 OK", 200, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &HTTPError{StatusCode: tt.statusCode}
			assert.Equal(t, tt.want, err.IsClientError())
		})
	}
}

func TestIsRateLimited(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "rate limited slack error",
			err:  &SlackAPIError{ErrorCode: "rate_limited"},
			want: true,
		},
		{
			name: "rate limited http error",
			err:  &HTTPError{StatusCode: http.StatusTooManyRequests},
			want: true,
		},
		{
			name: "non-rate-limit error",
			err:  &SlackAPIError{ErrorCode: "channel_not_found"},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isRateLimited(tt.err)
			assert.Equal(t, tt.want, result)
		})
	}
}
