package webapi

import (
	"encoding/json"
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// SlackAPIMessage represents a message to be sent via Slack Web API.
type SlackAPIMessage struct {
	Channel        string    `json:"channel"`
	Text           string    `json:"text"`
	Blocks         []Block   `json:"blocks,omitempty"`
	ThreadTS       string    `json:"thread_ts,omitempty"`
	ReplyBroadcast bool      `json:"reply_broadcast,omitempty"`
	Metadata       *Metadata `json:"metadata,omitempty"`
}

// Block represents a Block Kit block.
type Block struct {
	Type      string        `json:"type"`
	Text      *TextObject   `json:"text,omitempty"`
	Fields    []TextObject  `json:"fields,omitempty"`
	Accessory interface{}   `json:"accessory,omitempty"`
	Elements  []interface{} `json:"elements,omitempty"`
}

// TextObject represents formatted text.
type TextObject struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Emoji    bool   `json:"emoji,omitempty"`
	Verbatim bool   `json:"verbatim,omitempty"`
}

// Metadata contains message metadata.
type Metadata struct {
	EventType    string                 `json:"event_type"`
	EventPayload map[string]interface{} `json:"event_payload"`
}

// APIResponse represents the response from Slack API.
type APIResponse struct {
	OK      bool        `json:"ok"`
	Error   string      `json:"error,omitempty"`
	Channel string      `json:"channel,omitempty"`
	TS      string      `json:"ts,omitempty"`
	Message *APIMessage `json:"message,omitempty"`
}

// APIMessage represents a message in the API response.
type APIMessage struct {
	Type        string `json:"type"`
	User        string `json:"user,omitempty"`
	Text        string `json:"text"`
	TS          string `json:"ts"`
	ClientMsgID string `json:"client_msg_id,omitempty"`
}

// NewSlackAPIMessage creates a Slack API message from a notification.
func NewSlackAPIMessage(notification *domain.Notification, channelID string) (*SlackAPIMessage, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification cannot be nil")
	}

	if channelID == "" {
		return nil, fmt.Errorf("channel ID is required")
	}

	msg := &SlackAPIMessage{
		Channel: channelID,
		Text:    notification.Body,
	}

	// Create rich blocks for better formatting
	blocks := []Block{}

	// Add header block if subject exists
	if notification.Subject != "" {
		blocks = append(blocks, Block{
			Type: "header",
			Text: &TextObject{
				Type:  "plain_text",
				Text:  notification.Subject,
				Emoji: true,
			},
		})
	}

	// Add section block for body
	blocks = append(blocks, Block{
		Type: "section",
		Text: &TextObject{
			Type: "mrkdwn",
			Text: notification.Body,
		},
	})

	// Add context block with metadata if present
	if len(notification.Metadata) > 0 {
		contextText := "*Metadata:*\n"
		for key, value := range notification.Metadata {
			contextText += fmt.Sprintf("• %s: %s\n", key, value)
		}

		blocks = append(blocks, Block{
			Type: "section",
			Text: &TextObject{
				Type: "mrkdwn",
				Text: contextText,
			},
		})
	}

	msg.Blocks = blocks

	return msg, nil
}

// ToJSON serializes the message to JSON.
func (m *SlackAPIMessage) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// Validate validates the Slack API message.
func (m *SlackAPIMessage) Validate() error {
	if m.Channel == "" {
		return fmt.Errorf("channel is required")
	}

	if m.Text == "" && len(m.Blocks) == 0 {
		return fmt.Errorf("message must have text or blocks")
	}

	return nil
}

// GetPriorityColor returns a color based on priority for visual formatting.
func GetPriorityColor(priority domain.Priority) string {
	switch priority {
	case domain.PriorityHigh:
		return "#FF0000" // Red
	case domain.PriorityMedium:
		return "#FFA500" // Orange
	case domain.PriorityLow:
		return "#36A64F" // Green
	default:
		return "#808080" // Gray
	}
}
