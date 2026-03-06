package webapi

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// NewTeamsMessage creates a Teams Bot API message from a notification
func NewTeamsMessage(notification *domain.Notification) (*Message, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification cannot be nil")
	}

	msg := &Message{
		Type: "message",
		Text: notification.Body,
	}

	// If subject exists or metadata present, use Adaptive Card for better formatting
	if notification.Subject != "" || len(notification.Metadata) > 0 {
		card := buildAdaptiveCardFromNotification(notification)
		msg.Attachments = []Attachment{
			{
				ContentType: "application/vnd.microsoft.card.adaptive",
				Content:     card,
			},
		}
		// Clear text when using card
		msg.Text = ""
	}

	return msg, nil
}

// buildAdaptiveCardFromNotification creates an Adaptive Card from a notification
func buildAdaptiveCardFromNotification(notification *domain.Notification) *AdaptiveCard {
	card := &AdaptiveCard{
		Type:    "AdaptiveCard",
		Version: "1.4",
		Body:    []interface{}{},
	}

	// Add title if present
	if notification.Subject != "" {
		card.Body = append(card.Body, TextBlock{
			Type:   "TextBlock",
			Text:   notification.Subject,
			Size:   "Large",
			Weight: "Bolder",
			Wrap:   true,
			Color:  getColorForPriority(notification.Priority),
		})
	}

	// Add message body
	if notification.Body != "" {
		card.Body = append(card.Body, TextBlock{
			Type: "TextBlock",
			Text: notification.Body,
			Wrap: true,
		})
	}

	// Add metadata as facts
	if len(notification.Metadata) > 0 {
		facts := []Fact{}
		for key, value := range notification.Metadata {
			// Skip internal routing keys
			if key == "channel_id" || key == "channelId" || key == "user_aad_id" || key == "userAadId" {
				continue
			}
			facts = append(facts, Fact{
				Title: key,
				Value: value,
			})
		}

		if len(facts) > 0 {
			card.Body = append(card.Body, FactSet{
				Type:  "FactSet",
				Facts: facts,
			})
		}
	}

	// Add timestamp
	card.Body = append(card.Body, TextBlock{
		Type:   "TextBlock",
		Text:   fmt.Sprintf("Sent: %s", notification.CreatedAt.Format(time.RFC3339)),
		Size:   "Small",
		Color:  "default",
		Wrap:   true,
	})

	// Add action button if URL is provided in metadata
	if url, ok := notification.Metadata["url"]; ok && url != "" {
		card.Actions = []interface{}{
			ActionOpenURL{
				Type:  "Action.OpenUrl",
				Title: "View Details",
				URL:   url,
			},
		}
	}

	return card
}

// getColorForPriority returns a color string based on priority
func getColorForPriority(priority domain.Priority) string {
	switch priority {
	case domain.PriorityHigh:
		return "attention" // Red
	case domain.PriorityMedium:
		return "warning" // Orange/Yellow
	case domain.PriorityLow:
		return "good" // Green
	default:
		return "default" // Gray
	}
}

// ToJSON serializes the message to JSON
func (m *Message) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// FromJSON deserializes a message from JSON
func (m *Message) FromJSON(data []byte) error {
	return json.Unmarshal(data, m)
}

// ToJSON serializes the Adaptive Card to JSON
func (c *AdaptiveCard) ToJSON() ([]byte, error) {
	return json.Marshal(c)
}

// FromJSON deserializes an Adaptive Card from JSON
func (c *AdaptiveCard) FromJSON(data []byte) error {
	return json.Unmarshal(data, c)
}

// Validate validates the message structure
func (m *Message) Validate() error {
	if m.Text == "" && len(m.Attachments) == 0 {
		return fmt.Errorf("message must have either text or attachments")
	}
	return nil
}

// Validate validates the Adaptive Card structure
func (c *AdaptiveCard) Validate() error {
	if c.Type != "AdaptiveCard" {
		return fmt.Errorf("invalid card type: %s", c.Type)
	}
	if c.Version == "" {
		return fmt.Errorf("card version is required")
	}
	if len(c.Body) == 0 {
		return fmt.Errorf("card body cannot be empty")
	}
	return nil
}
