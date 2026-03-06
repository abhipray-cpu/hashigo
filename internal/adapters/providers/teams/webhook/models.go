package webhook

import "fmt"

// WebhookMessage represents a Teams Incoming Webhook message
// Supports both MessageCard and Adaptive Card formats
type WebhookMessage struct {
	// For MessageCard format
	Type       string                   `json:"@type,omitempty"`
	Context    string                   `json:"@context,omitempty"`
	ThemeColor string                   `json:"themeColor,omitempty"`
	Summary    string                   `json:"summary,omitempty"`
	Title      string                   `json:"title,omitempty"`
	Text       string                   `json:"text,omitempty"`
	Sections   []MessageCardSection     `json:"sections,omitempty"`
	Actions    []MessageCardAction      `json:"potentialAction,omitempty"`

	// For Adaptive Card format
	Attachments []WebhookAttachment `json:"attachments,omitempty"`
}

// MessageCardSection represents a section in a MessageCard
type MessageCardSection struct {
	ActivityTitle    string                  `json:"activityTitle,omitempty"`
	ActivitySubtitle string                  `json:"activitySubtitle,omitempty"`
	ActivityImage    string                  `json:"activityImage,omitempty"`
	Facts            []MessageCardFact       `json:"facts,omitempty"`
	Text             string                  `json:"text,omitempty"`
	Markdown         bool                    `json:"markdown,omitempty"`
}

// MessageCardFact represents a fact (key-value pair) in a MessageCard
type MessageCardFact struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// MessageCardAction represents an action in a MessageCard
type MessageCardAction struct {
	Type    string                   `json:"@type"`
	Name    string                   `json:"name"`
	Targets []MessageCardActionTarget `json:"targets,omitempty"`
}

// MessageCardActionTarget represents an action target
type MessageCardActionTarget struct {
	OS  string `json:"os"`
	URI string `json:"uri"`
}

// WebhookAttachment represents an attachment (for Adaptive Cards)
type WebhookAttachment struct {
	ContentType string      `json:"contentType"`
	ContentURL  string      `json:"contentUrl,omitempty"`
	Content     interface{} `json:"content,omitempty"`
}

// ClientMetrics represents client performance metrics
type ClientMetrics struct {
	TotalRequests      int64
	SuccessfulRequests int64
	FailedRequests     int64
}

// Validate validates the webhook message
func (m *WebhookMessage) Validate() error {
	// Must have either text/sections for MessageCard or attachments for Adaptive Card
	if m.Text == "" && len(m.Sections) == 0 && len(m.Attachments) == 0 {
		return fmt.Errorf("message must have text, sections, or attachments")
	}

	// If using MessageCard format, Type should be set
	if (m.Text != "" || len(m.Sections) > 0) && m.Type == "" {
		return fmt.Errorf("MessageCard format requires @type field")
	}

	return nil
}
