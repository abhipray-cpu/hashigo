package signed

import (
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWebhookPayload(t *testing.T) {
	recipient := domain.Recipient{
		WebhookURL: "https://example.com/webhook",
		Name:       "Test Webhook",
	}

	notification, err := domain.NewNotification(&recipient, "Test Subject", "Test message", domain.ChannelWebhook)
	require.NoError(t, err)

	payload, err := NewWebhookPayload(notification)

	assert.NoError(t, err)
	assert.NotNil(t, payload)
	assert.Equal(t, "Test Subject", payload.Title)
	assert.Equal(t, "Test message", payload.Message)
}
