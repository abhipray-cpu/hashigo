package standard

import (
	"encoding/json"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWebhookPayload(t *testing.T) {
	t.Run("simple notification", func(t *testing.T) {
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
		assert.NotNil(t, payload.Data)
		assert.Equal(t, notification.ID, payload.Data["notification_id"])
	})

	t.Run("notification with metadata", func(t *testing.T) {
		recipient := domain.Recipient{
			WebhookURL: "https://example.com/webhook",
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Server down", domain.ChannelWebhook)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"severity": "high",
			"server":   "prod-01",
		}

		payload, err := NewWebhookPayload(notification)

		assert.NoError(t, err)
		assert.NotNil(t, payload)
		assert.Equal(t, "high", payload.Data["severity"])
		assert.Equal(t, "prod-01", payload.Data["server"])
	})

	t.Run("notification with priority", func(t *testing.T) {
		recipient := domain.Recipient{
			WebhookURL: "https://example.com/webhook",
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "Critical", "System failure", domain.ChannelWebhook)
		require.NoError(t, err)

		notification.Priority = domain.PriorityHigh

		payload, err := NewWebhookPayload(notification)

		assert.NoError(t, err)
		assert.NotNil(t, payload)
		assert.Equal(t, "high", payload.Priority)
	})

	t.Run("notification with recipient info", func(t *testing.T) {
		recipient := domain.Recipient{
			WebhookURL: "https://example.com/webhook",
			Name:       "Production Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Test message", domain.ChannelWebhook)
		require.NoError(t, err)

		payload, err := NewWebhookPayload(notification)

		assert.NoError(t, err)
		assert.NotNil(t, payload)
		assert.Equal(t, "Production Webhook", payload.Data["recipient_name"])
		assert.Equal(t, "https://example.com/webhook", payload.Data["recipient"])
	})

	t.Run("nil notification returns error", func(t *testing.T) {
		payload, err := NewWebhookPayload(nil)

		assert.Error(t, err)
		assert.Nil(t, payload)
		assert.Contains(t, err.Error(), "nil")
	})
}

func TestNewHealthCheckPayload(t *testing.T) {
	payload := NewHealthCheckPayload()

	assert.NotNil(t, payload)
	assert.Equal(t, "Health check", payload.Message)
	assert.True(t, payload.Data["health_check"].(bool))
	assert.False(t, payload.Timestamp.IsZero())
}

func TestWebhookPayload_JSON(t *testing.T) {
	t.Run("serialize and deserialize payload", func(t *testing.T) {
		original := &WebhookPayload{
			Title:    "Test",
			Message:  "Test message",
			Priority: "high",
			Data: map[string]interface{}{
				"key": "value",
			},
		}

		// Serialize
		jsonData, err := original.ToJSON()
		require.NoError(t, err)
		assert.NotEmpty(t, jsonData)

		// Deserialize
		decoded := &WebhookPayload{}
		err = decoded.FromJSON(jsonData)
		require.NoError(t, err)

		assert.Equal(t, original.Title, decoded.Title)
		assert.Equal(t, original.Message, decoded.Message)
		assert.Equal(t, original.Priority, decoded.Priority)
	})
}

func TestWebhookPayload_CompleteFlow(t *testing.T) {
	t.Run("notification to payload to JSON flow", func(t *testing.T) {
		recipient := domain.Recipient{
			WebhookURL: "https://example.com/webhook",
			Name:       "Test Webhook",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "System notification", domain.ChannelWebhook)
		require.NoError(t, err)

		notification.Priority = domain.PriorityHigh
		notification.Metadata = map[string]string{
			"environment": "production",
			"server":      "server-01",
		}

		// Convert to payload
		payload, err := NewWebhookPayload(notification)
		require.NoError(t, err)
		require.NotNil(t, payload)

		// Validate
		err = payload.Validate()
		assert.NoError(t, err)

		// Serialize
		jsonData, err := payload.ToJSON()
		require.NoError(t, err)
		assert.NotEmpty(t, jsonData)

		// Check JSON structure
		var jsonMap map[string]interface{}
		err = json.Unmarshal(jsonData, &jsonMap)
		require.NoError(t, err)

		assert.Equal(t, "Alert", jsonMap["title"])
		assert.Equal(t, "System notification", jsonMap["message"])
		assert.Equal(t, "high", jsonMap["priority"])

		data, ok := jsonMap["data"].(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "production", data["environment"])
		assert.Equal(t, "server-01", data["server"])
	})
}
