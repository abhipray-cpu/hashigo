package meta

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// E.164 phone number regex: +[country code][number]
var e164Regex = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)

// MessageType represents the type of WhatsApp message
type MessageType string

const (
	MessageTypeText     MessageType = "text"
	MessageTypeTemplate MessageType = "template"
	MessageTypeImage    MessageType = "image"
	MessageTypeDocument MessageType = "document"
	MessageTypeAudio    MessageType = "audio"
	MessageTypeVideo    MessageType = "video"
)

// WhatsAppMessage represents a message to be sent via Meta WhatsApp Cloud API
type WhatsAppMessage struct {
	To       string           `json:"to"`
	Type     MessageType      `json:"type"`
	Text     *TextMessage     `json:"text,omitempty"`
	Template *TemplateMessage `json:"template,omitempty"`
	Image    *MediaMessage    `json:"image,omitempty"`
	Document *MediaMessage    `json:"document,omitempty"`
	Audio    *MediaMessage    `json:"audio,omitempty"`
	Video    *MediaMessage    `json:"video,omitempty"`
}

// Validate checks if the message has required fields
func (m *WhatsAppMessage) Validate() error {
	if m.To == "" {
		return errors.New("recipient is required")
	}

	if err := ValidateE164(m.To); err != nil {
		return fmt.Errorf("invalid recipient phone: %w", err)
	}

	if m.Type == "" {
		return errors.New("message type is required")
	}

	switch m.Type {
	case MessageTypeText:
		if m.Text == nil || m.Text.Body == "" {
			return errors.New("text content is required for text messages")
		}
	case MessageTypeTemplate:
		if m.Template == nil {
			return errors.New("template content is required for template messages")
		}
		if err := m.Template.Validate(); err != nil {
			return fmt.Errorf("invalid template: %w", err)
		}
	case MessageTypeImage:
		if m.Image == nil || m.Image.Link == "" {
			return errors.New("image content is required for image messages")
		}
	case MessageTypeDocument:
		if m.Document == nil || m.Document.Link == "" {
			return errors.New("document content is required for document messages")
		}
	case MessageTypeAudio:
		if m.Audio == nil || m.Audio.Link == "" {
			return errors.New("audio content is required for audio messages")
		}
	case MessageTypeVideo:
		if m.Video == nil || m.Video.Link == "" {
			return errors.New("video content is required for video messages")
		}
	default:
		return fmt.Errorf("unsupported message type: %s", m.Type)
	}

	return nil
}

// TextMessage represents a text message
type TextMessage struct {
	Body string `json:"body"`
}

// TemplateMessage represents a template message
type TemplateMessage struct {
	Name       string              `json:"name"`
	Language   Language            `json:"language"`
	Components []TemplateComponent `json:"components,omitempty"`
}

// Validate checks if the template message is valid
func (t *TemplateMessage) Validate() error {
	if t.Name == "" {
		return errors.New("template name is required")
	}

	if t.Language.Code == "" {
		return errors.New("language code is required")
	}

	return nil
}

// Language represents the language for template messages
type Language struct {
	Code string `json:"code"`
}

// TemplateComponent represents a component in a template
type TemplateComponent struct {
	Type       string              `json:"type"`
	Parameters []TemplateParameter `json:"parameters,omitempty"`
}

// TemplateParameter represents a parameter in a template component
type TemplateParameter struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// MediaMessage represents a media message
type MediaMessage struct {
	Link     string `json:"link"`
	Caption  string `json:"caption,omitempty"`
	Filename string `json:"filename,omitempty"`
}

// WhatsAppResponse represents the response from Meta WhatsApp Cloud API
type WhatsAppResponse struct {
	MessagingProduct string            `json:"messaging_product"`
	Contacts         []ContactResponse `json:"contacts"`
	Messages         []MessageResponse `json:"messages"`
	Error            *WhatsAppError    `json:"error,omitempty"`
}

// IsSuccess checks if the response indicates success
func (r *WhatsAppResponse) IsSuccess() bool {
	return r.Error == nil && len(r.Messages) > 0 && r.Messages[0].ID != ""
}

// ContactResponse represents contact information in the response
type ContactResponse struct {
	Input string `json:"input"`
	WaID  string `json:"wa_id"`
}

// MessageResponse represents message information in the response
type MessageResponse struct {
	ID string `json:"id"`
}

// WhatsAppError represents an error from the Meta WhatsApp Cloud API
type WhatsAppError struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Type      string `json:"type"`
	FbTraceID string `json:"fbtrace_id,omitempty"`
}

// Error implements the error interface
func (e *WhatsAppError) Error() string {
	return fmt.Sprintf("WhatsApp API error %d: %s", e.Code, e.Message)
}

// ValidateE164 validates an E.164 phone number format
func ValidateE164(phone string) error {
	if !e164Regex.MatchString(phone) {
		return errors.New("phone number must be in E.164 format (+[country code][number], 8-15 digits total)")
	}
	return nil
}

// FormatWhatsAppPhone formats a phone number for WhatsApp API
// Accepts both "whatsapp:+123..." and "+123..." formats
func FormatWhatsAppPhone(phone string) (string, error) {
	if phone == "" {
		return "", errors.New("phone number is required")
	}

	// Remove whatsapp: prefix if present
	cleanPhone := strings.TrimPrefix(phone, "whatsapp:")

	// Validate the cleaned phone number
	if err := ValidateE164(cleanPhone); err != nil {
		return "", err
	}

	return cleanPhone, nil
}

// WhatsAppMetrics tracks provider metrics
type WhatsAppMetrics struct {
	TotalMessages     int64
	SentMessages      int64
	DeliveredMessages int64
	FailedMessages    int64
	ReadMessages      int64
}
