package webapi

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTeamsMessage(t *testing.T) {
	t.Run("simple text message", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "", "Simple test message", domain.ChannelTeams)
		require.NoError(t, err)

		msg, err := NewTeamsMessage(notification)

		assert.NoError(t, err)
		assert.NotNil(t, msg)
		assert.Equal(t, "message", msg.Type)
		assert.Equal(t, "Simple test message", msg.Text)
		assert.Empty(t, msg.Attachments)
	})

	t.Run("message with subject uses adaptive card", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Important Alert", "This is the message body", domain.ChannelTeams)
		require.NoError(t, err)

		msg, err := NewTeamsMessage(notification)

		assert.NoError(t, err)
		assert.NotNil(t, msg)
		assert.Empty(t, msg.Text) // Text cleared when using card
		assert.Len(t, msg.Attachments, 1)
		assert.Equal(t, "application/vnd.microsoft.card.adaptive", msg.Attachments[0].ContentType)
	})

	t.Run("message with metadata uses adaptive card", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "", "Server alert", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"server":   "prod-01",
			"severity": "high",
		}

		msg, err := NewTeamsMessage(notification)

		assert.NoError(t, err)
		assert.NotNil(t, msg)
		assert.Empty(t, msg.Text)
		assert.Len(t, msg.Attachments, 1)
	})

	t.Run("nil notification returns error", func(t *testing.T) {
		msg, err := NewTeamsMessage(nil)

		assert.Error(t, err)
		assert.Nil(t, msg)
		assert.Contains(t, err.Error(), "nil")
	})
}

func TestBuildAdaptiveCardFromNotification(t *testing.T) {
	t.Run("card with all elements", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Test Subject", "Test Body", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Priority = domain.PriorityHigh
		notification.Metadata = map[string]string{
			"key1": "value1",
			"key2": "value2",
			"url":  "https://example.com",
		}

		card := buildAdaptiveCardFromNotification(notification)

		assert.NotNil(t, card)
		assert.Equal(t, "AdaptiveCard", card.Type)
		assert.Equal(t, "1.4", card.Version)
		assert.NotEmpty(t, card.Body)
		assert.NotEmpty(t, card.Actions)
	})

	t.Run("card filters routing metadata", func(t *testing.T) {
		recipient := domain.Recipient{
			TeamsUserID: "test-user",
			Name:        "Test User",
		}

		notification, err := domain.NewNotification(&recipient, "Test", "Body", domain.ChannelTeams)
		require.NoError(t, err)

		notification.Metadata = map[string]string{
			"channel_id":   "should-be-filtered",
			"user_aad_id":  "should-be-filtered",
			"actual_field": "should-appear",
		}

		card := buildAdaptiveCardFromNotification(notification)

		// Serialize and check that routing keys are filtered
		jsonData, err := card.ToJSON()
		require.NoError(t, err)

		jsonStr := string(jsonData)
		assert.Contains(t, jsonStr, "actual_field")
		assert.NotContains(t, jsonStr, "should-be-filtered")
	})

	t.Run("priority colors", func(t *testing.T) {
		assert.Equal(t, "attention", getColorForPriority(domain.PriorityHigh))
		assert.Equal(t, "warning", getColorForPriority(domain.PriorityMedium))
		assert.Equal(t, "good", getColorForPriority(domain.PriorityLow))
		assert.Equal(t, "default", getColorForPriority(domain.Priority(99))) // Unknown priority
	})
}

func TestMessage_JSON(t *testing.T) {
	t.Run("serialize and deserialize message", func(t *testing.T) {
		original := &Message{
			Type: "message",
			Text: "Test message",
			Attachments: []Attachment{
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
		decoded := &Message{}
		err = decoded.FromJSON(jsonData)
		require.NoError(t, err)

		assert.Equal(t, original.Type, decoded.Type)
		assert.Equal(t, original.Text, decoded.Text)
		assert.Len(t, decoded.Attachments, 1)
	})
}

func TestAdaptiveCard_JSON(t *testing.T) {
	t.Run("serialize and deserialize adaptive card", func(t *testing.T) {
		original := &AdaptiveCard{
			Type:    "AdaptiveCard",
			Version: "1.4",
			Body: []interface{}{
				TextBlock{
					Type: "TextBlock",
					Text: "Hello",
				},
			},
			Actions: []interface{}{
				ActionOpenURL{
					Type:  "Action.OpenUrl",
					Title: "View",
					URL:   "https://example.com",
				},
			},
		}

		// Serialize
		jsonData, err := original.ToJSON()
		require.NoError(t, err)
		assert.NotEmpty(t, jsonData)

		// Deserialize
		decoded := &AdaptiveCard{}
		err = decoded.FromJSON(jsonData)
		require.NoError(t, err)

		assert.Equal(t, original.Type, decoded.Type)
		assert.Equal(t, original.Version, decoded.Version)
		assert.NotEmpty(t, decoded.Body)
	})
}

func TestMessage_Validate(t *testing.T) {
	tests := []struct {
		name      string
		message   *Message
		wantError bool
	}{
		{
			name: "valid message with text",
			message: &Message{
				Type: "message",
				Text: "Test",
			},
			wantError: false,
		},
		{
			name: "valid message with attachments",
			message: &Message{
				Type: "message",
				Attachments: []Attachment{
					{ContentType: "application/vnd.microsoft.card.adaptive"},
				},
			},
			wantError: false,
		},
		{
			name: "invalid message - no text or attachments",
			message: &Message{
				Type: "message",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAdaptiveCard_Validate(t *testing.T) {
	tests := []struct {
		name      string
		card      *AdaptiveCard
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid card",
			card: &AdaptiveCard{
				Type:    "AdaptiveCard",
				Version: "1.4",
				Body: []interface{}{
					TextBlock{Type: "TextBlock", Text: "Test"},
				},
			},
			wantError: false,
		},
		{
			name: "invalid type",
			card: &AdaptiveCard{
				Type:    "InvalidCard",
				Version: "1.4",
				Body: []interface{}{
					TextBlock{Type: "TextBlock", Text: "Test"},
				},
			},
			wantError: true,
			errorMsg:  "invalid card type",
		},
		{
			name: "missing version",
			card: &AdaptiveCard{
				Type: "AdaptiveCard",
				Body: []interface{}{
					TextBlock{Type: "TextBlock", Text: "Test"},
				},
			},
			wantError: true,
			errorMsg:  "version is required",
		},
		{
			name: "empty body",
			card: &AdaptiveCard{
				Type:    "AdaptiveCard",
				Version: "1.4",
				Body:    []interface{}{},
			},
			wantError: true,
			errorMsg:  "body cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.card.Validate()

			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAdaptiveCardComponents(t *testing.T) {
	t.Run("TextBlock serialization", func(t *testing.T) {
		block := TextBlock{
			Type:   "TextBlock",
			Text:   "Test",
			Size:   "Large",
			Weight: "Bolder",
			Color:  "attention",
			Wrap:   true,
		}

		data, err := json.Marshal(block)
		require.NoError(t, err)

		var decoded TextBlock
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, block.Type, decoded.Type)
		assert.Equal(t, block.Text, decoded.Text)
		assert.Equal(t, block.Size, decoded.Size)
	})

	t.Run("FactSet serialization", func(t *testing.T) {
		factSet := FactSet{
			Type: "FactSet",
			Facts: []Fact{
				{Title: "Key1", Value: "Value1"},
				{Title: "Key2", Value: "Value2"},
			},
		}

		data, err := json.Marshal(factSet)
		require.NoError(t, err)

		var decoded FactSet
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, factSet.Type, decoded.Type)
		assert.Len(t, decoded.Facts, 2)
	})

	t.Run("ActionOpenURL serialization", func(t *testing.T) {
		action := ActionOpenURL{
			Type:  "Action.OpenUrl",
			Title: "View Details",
			URL:   "https://example.com",
		}

		data, err := json.Marshal(action)
		require.NoError(t, err)

		var decoded ActionOpenURL
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, action.Type, decoded.Type)
		assert.Equal(t, action.Title, decoded.Title)
		assert.Equal(t, action.URL, decoded.URL)
	})
}

func TestMessage_CompleteFlow(t *testing.T) {
	t.Run("notification to message to JSON flow", func(t *testing.T) {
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
		notification.CreatedAt = time.Now()

		// Convert to Teams message
		msg, err := NewTeamsMessage(notification)
		require.NoError(t, err)
		require.NotNil(t, msg)

		// Validate
		err = msg.Validate()
		assert.NoError(t, err)

		// Serialize
		jsonData, err := msg.ToJSON()
		require.NoError(t, err)
		assert.NotEmpty(t, jsonData)

		// Check JSON structure
		var jsonMap map[string]interface{}
		err = json.Unmarshal(jsonData, &jsonMap)
		require.NoError(t, err)

		assert.Equal(t, "message", jsonMap["type"])
		assert.NotNil(t, jsonMap["attachments"])
	})
}
