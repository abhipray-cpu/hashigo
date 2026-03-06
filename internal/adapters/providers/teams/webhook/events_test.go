package webhook

import (
	"encoding/json"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWebhookMessageCard(t *testing.T) {
	t.Run("simple message card", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Test Subject", "Test body text", domain.ChannelTeams)
		require.NoError(t, err)

		message, err := NewWebhookMessageCard(notification, "0076D7")

		assert.NoError(t, err)
		assert.NotNil(t, message)
		assert.Equal(t, "MessageCard", message.Type)
		assert.Equal(t, "Test Subject", message.Title)
		assert.Equal(t, "Test body text", message.Text)
		assert.Equal(t, "0076D7", message.ThemeColor)
	})

	t.Run("message card with metadata", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Server down", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"severity": "high",
			"server":   "prod-01",
		}

		message, err := NewWebhookMessageCard(notification, "FF0000")

		assert.NoError(t, err)
		assert.NotNil(t, message)
		assert.Len(t, message.Sections, 1)
		assert.Len(t, message.Sections[0].Facts, 2)
	})

	t.Run("message card with action button", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Check this out", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"url": "https://example.com/alert",
		}

		message, err := NewWebhookMessageCard(notification, "0076D7")

		assert.NoError(t, err)
		assert.NotNil(t, message)
		assert.Len(t, message.Actions, 1)
		assert.Equal(t, "OpenUri", message.Actions[0].Type)
		assert.Equal(t, "View Details", message.Actions[0].Name)
	})

	t.Run("nil notification returns error", func(t *testing.T) {
		message, err := NewWebhookMessageCard(nil, "0076D7")

		assert.Error(t, err)
		assert.Nil(t, message)
		assert.Contains(t, err.Error(), "nil")
	})
}

func TestNewWebhookAdaptiveCard(t *testing.T) {
	t.Run("simple adaptive card", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Test Subject", "Test body text", domain.ChannelTeams)
		require.NoError(t, err)

		message, err := NewWebhookAdaptiveCard(notification)

		assert.NoError(t, err)
		assert.NotNil(t, message)
		assert.Equal(t, "message", message.Type)
		assert.Len(t, message.Attachments, 1)
		assert.Equal(t, "application/vnd.microsoft.card.adaptive", message.Attachments[0].ContentType)
	})

	t.Run("adaptive card with metadata", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Server down", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"severity": "high",
			"server":   "prod-01",
		}

		message, err := NewWebhookAdaptiveCard(notification)

		assert.NoError(t, err)
		assert.NotNil(t, message)

		// Check card structure
		card, ok := message.Attachments[0].Content.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "AdaptiveCard", card["type"])
		assert.Equal(t, "1.4", card["version"])
		assert.NotNil(t, card["body"])
	})

	t.Run("adaptive card with action button", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "Check this out", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"url": "https://example.com/alert",
		}

		message, err := NewWebhookAdaptiveCard(notification)

		assert.NoError(t, err)
		assert.NotNil(t, message)

		// Check card has actions
		card, ok := message.Attachments[0].Content.(map[string]interface{})
		assert.True(t, ok)
		assert.NotNil(t, card["actions"])
	})

	t.Run("nil notification returns error", func(t *testing.T) {
		message, err := NewWebhookAdaptiveCard(nil)

		assert.Error(t, err)
		assert.Nil(t, message)
		assert.Contains(t, err.Error(), "nil")
	})
}

func TestWebhookMessage_JSON(t *testing.T) {
	t.Run("serialize and deserialize MessageCard", func(t *testing.T) {
		original := &WebhookMessage{
			Type:       "MessageCard",
			Context:    "http://schema.org/extensions",
			ThemeColor: "0076D7",
			Title:      "Test",
			Text:       "Test message",
		}

		// Serialize
		jsonData, err := original.ToJSON()
		require.NoError(t, err)
		assert.NotEmpty(t, jsonData)

		// Deserialize
		decoded := &WebhookMessage{}
		err = decoded.FromJSON(jsonData)
		require.NoError(t, err)

		assert.Equal(t, original.Type, decoded.Type)
		assert.Equal(t, original.Title, decoded.Title)
		assert.Equal(t, original.Text, decoded.Text)
	})

	t.Run("serialize and deserialize Adaptive Card", func(t *testing.T) {
		original := &WebhookMessage{
			Type: "message",
			Attachments: []WebhookAttachment{
				{
					ContentType: "application/vnd.microsoft.card.adaptive",
					Content: map[string]interface{}{
						"type":    "AdaptiveCard",
						"version": "1.4",
					},
				},
			},
		}

		// Serialize
		jsonData, err := original.ToJSON()
		require.NoError(t, err)
		assert.NotEmpty(t, jsonData)

		// Deserialize
		decoded := &WebhookMessage{}
		err = decoded.FromJSON(jsonData)
		require.NoError(t, err)

		assert.Equal(t, original.Type, decoded.Type)
		assert.Len(t, decoded.Attachments, 1)
	})
}

func TestWebhookMessage_CompleteFlow(t *testing.T) {
	t.Run("notification to MessageCard to JSON flow", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "System notification", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Priority = domain.PriorityHigh
		notification.Metadata = map[string]string{
			"environment": "production",
			"url":         "https://example.com/alert",
		}

		// Convert to MessageCard
		message, err := NewWebhookMessageCard(notification, "FF0000")
		require.NoError(t, err)
		require.NotNil(t, message)

		// Validate
		err = message.Validate()
		assert.NoError(t, err)

		// Serialize
		jsonData, err := message.ToJSON()
		require.NoError(t, err)
		assert.NotEmpty(t, jsonData)

		// Check JSON structure
		var jsonMap map[string]interface{}
		err = json.Unmarshal(jsonData, &jsonMap)
		require.NoError(t, err)

		assert.Equal(t, "MessageCard", jsonMap["@type"])
		assert.Equal(t, "Alert", jsonMap["title"])
	})

	t.Run("notification to Adaptive Card to JSON flow", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Alert", "System notification", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Priority = domain.PriorityHigh
		notification.Metadata = map[string]string{
			"environment": "production",
			"url":         "https://example.com/alert",
		}

		// Convert to Adaptive Card
		message, err := NewWebhookAdaptiveCard(notification)
		require.NoError(t, err)
		require.NotNil(t, message)

		// Validate
		err = message.Validate()
		assert.NoError(t, err)

		// Serialize
		jsonData, err := message.ToJSON()
		require.NoError(t, err)
		assert.NotEmpty(t, jsonData)

		// Check JSON structure - Adaptive Card messages have attachments
		var jsonMap map[string]interface{}
		err = json.Unmarshal(jsonData, &jsonMap)
		require.NoError(t, err)

		// The Type field may not be present in JSON but attachments should be
		assert.NotNil(t, jsonMap["attachments"])
		attachments, ok := jsonMap["attachments"].([]interface{})
		assert.True(t, ok)
		assert.Len(t, attachments, 1)
	})
}
