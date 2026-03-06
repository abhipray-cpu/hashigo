package webhook

import (
	"encoding/json"
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// SlackMessage represents a Slack webhook message payload.
type SlackMessage struct {
	Text        string       `json:"text"`
	Blocks      []Block      `json:"blocks,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
	ThreadTS    string       `json:"thread_ts,omitempty"`
	Mrkdwn      bool         `json:"mrkdwn,omitempty"`
}

// Block represents a Slack Block Kit element.
type Block struct {
	Type string                 `json:"type"`
	Text *TextObject            `json:"text,omitempty"`
	Fields []TextObject         `json:"fields,omitempty"`
	Accessory interface{}       `json:"accessory,omitempty"`
}

// TextObject represents formatted text in Slack.
type TextObject struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	Emoji bool   `json:"emoji,omitempty"`
}

// Attachment represents a Slack message attachment (legacy).
type Attachment struct {
	Color      string   `json:"color,omitempty"`
	Title      string   `json:"title,omitempty"`
	Text       string   `json:"text,omitempty"`
	Fields     []Field  `json:"fields,omitempty"`
	Footer     string   `json:"footer,omitempty"`
	FooterIcon string   `json:"footer_icon,omitempty"`
	Timestamp  int64    `json:"ts,omitempty"`
}

// Field represents an attachment field.
type Field struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// NewSlackMessage creates a Slack webhook message from a notification.
func NewSlackMessage(notification *domain.Notification) (*SlackMessage, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification cannot be nil")
	}

	msg := &SlackMessage{
		Mrkdwn: true,
	}

	// If subject exists, use blocks for better formatting
	if notification.Subject != "" {
		msg.Blocks = []Block{
			{
				Type: "header",
				Text: &TextObject{
					Type:  "plain_text",
					Text:  notification.Subject,
					Emoji: true,
				},
			},
			{
				Type: "section",
				Text: &TextObject{
					Type: "mrkdwn",
					Text: notification.Body,
				},
			},
		}
		msg.Text = fmt.Sprintf("%s\n%s", notification.Subject, notification.Body)
	} else {
		msg.Text = notification.Body
	}

	// Add metadata as attachment if present
	if len(notification.Metadata) > 0 {
		attachment := createMetadataAttachment(notification)
		msg.Attachments = []Attachment{attachment}
	}

	return msg, nil
}

// createMetadataAttachment creates an attachment from notification metadata.
func createMetadataAttachment(notification *domain.Notification) Attachment {
	fields := make([]Field, 0, len(notification.Metadata))
	
	for key, value := range notification.Metadata {
		fields = append(fields, Field{
			Title: key,
			Value: value,
			Short: true,
		})
	}

	color := getColorForPriority(notification.Priority)

	return Attachment{
		Color:     color,
		Fields:    fields,
		Footer:    "Hashigo Notification",
		Timestamp: notification.CreatedAt.Unix(),
	}
}

// getColorForPriority returns a color hex code based on priority.
func getColorForPriority(priority domain.Priority) string {
	switch priority {
	case domain.PriorityHigh:
		return "#ff0000" // Red
	case domain.PriorityMedium:
		return "#ffa500" // Orange
	case domain.PriorityLow:
		return "#36a64f" // Green
	default:
		return "#808080" // Gray
	}
}

// ToJSON serializes the message to JSON.
func (m *SlackMessage) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// Validate validates the Slack message.
func (m *SlackMessage) Validate() error {
	if m.Text == "" && len(m.Blocks) == 0 && len(m.Attachments) == 0 {
		return fmt.Errorf("message must have text, blocks, or attachments")
	}
	return nil
}
