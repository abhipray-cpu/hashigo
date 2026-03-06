package signed

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSignedWebhookProvider(t *testing.T) {
	config := &Config{
		WebhookURL: "https://example.com/webhook",
		Secret:     "test-secret",
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, err := NewSignedWebhookProvider(config)

	assert.NoError(t, err)
	assert.NotNil(t, provider)
	assert.Equal(t, "signed-webhook", provider.Name())
}

func TestSignedWebhookProvider_Send(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.NotEmpty(t, r.Header.Get("X-Webhook-Signature"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success": true}`))
	}))
	defer server.Close()

	config := &Config{
		WebhookURL: server.URL,
		Secret:     "test-secret",
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, err := NewSignedWebhookProvider(config)
	require.NoError(t, err)

	recipient := domain.Recipient{
		WebhookURL: server.URL,
		Name:       "Test Webhook",
	}

	notification, err := domain.NewNotification(&recipient, "Test", "Test message", domain.ChannelWebhook)
	require.NoError(t, err)

	ctx := context.Background()
	err = provider.Send(ctx, notification)

	assert.NoError(t, err)
}
