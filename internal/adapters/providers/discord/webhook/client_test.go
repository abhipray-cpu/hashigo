package webhook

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
				WebhookURL: "https://discord.com/api/webhooks/123456789/abcdefghijklmnop",
				Timeout:    10 * time.Second,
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
				assert.Equal(t, tt.config.WebhookURL, client.webhookURL)
			}
		})
	}
}

func TestClient_SendMessage_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Contains(t, r.Header.Get("User-Agent"), "Hashigo")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id": "123456789", "type": 0, "channel_id": "987654321"}`))
	}))
	defer server.Close()

	config := &Config{
		WebhookURL:    server.URL,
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
		Channel:   domain.ChannelDiscord,
		CreatedAt: time.Now(),
	}

	message, err := NewDiscordMessage(notification, config)
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, message)
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "123456789", resp.ID)
}

func TestClient_SendMessage_RetryOnServerError(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message": "Internal Server Error", "code": 50000}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id": "123456789"}`))
	}))
	defer server.Close()

	config := &Config{
		WebhookURL:    server.URL,
		Timeout:       5 * time.Second,
		MaxRetries:    3,
		RetryBackoff:  50 * time.Millisecond,
		RateLimitWait: 5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	message := &DiscordMessage{
		Content: "Test message",
	}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, message)
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 3, attempts)
}

func TestClient_SendMessage_ClientError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message": "Invalid payload", "code": 50035}`))
	}))
	defer server.Close()

	config := &Config{
		WebhookURL:    server.URL,
		Timeout:       5 * time.Second,
		MaxRetries:    3,
		RetryBackoff:  100 * time.Millisecond,
		RateLimitWait: 5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	message := &DiscordMessage{
		Content: "Test message",
	}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, message)
	require.Error(t, err)
	assert.NotNil(t, resp)
	assert.Contains(t, err.Error(), "Invalid payload")
}

func TestClient_SendMessage_RateLimited(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"message": "You are being rate limited", "code": 429}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id": "123456789"}`))
	}))
	defer server.Close()

	config := &Config{
		WebhookURL:    server.URL,
		Timeout:       5 * time.Second,
		MaxRetries:    3,
		RetryBackoff:  50 * time.Millisecond,
		RateLimitWait: 100 * time.Millisecond,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	message := &DiscordMessage{
		Content: "Test message",
	}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, message)
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 2, attempts)
}

func TestClient_SendMessage_InvalidMessage(t *testing.T) {
	config := &Config{
		WebhookURL: "https://discord.com/api/webhooks/123456789/abcdefghijklmnop",
		Timeout:    5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	// Empty message (invalid)
	message := &DiscordMessage{}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, message)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "invalid message")
}

func TestClient_SendMessage_ContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := &Config{
		WebhookURL:    server.URL,
		Timeout:       5 * time.Second,
		MaxRetries:    3,
		RetryBackoff:  100 * time.Millisecond,
		RateLimitWait: 5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	message := &DiscordMessage{
		Content: "Test message",
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	resp, err := client.SendMessage(ctx, message)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestClient_SendMessage_EmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	config := &Config{
		WebhookURL: server.URL,
		Timeout:    5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	message := &DiscordMessage{
		Content: "Test message",
	}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, message)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestClient_Close(t *testing.T) {
	config := &Config{
		WebhookURL: "https://discord.com/api/webhooks/123456789/abcdefghijklmnop",
		Timeout:    5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	err = client.Close()
	assert.NoError(t, err)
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
			err := &HTTPError{
				StatusCode: tt.statusCode,
				Status:     tt.name,
			}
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
			name: "rate limited error",
			err: &HTTPError{
				StatusCode: http.StatusTooManyRequests,
			},
			want: true,
		},
		{
			name: "client error",
			err: &HTTPError{
				StatusCode: http.StatusBadRequest,
			},
			want: false,
		},
		{
			name: "other error",
			err:  assert.AnError,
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
