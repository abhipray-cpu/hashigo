package twilio

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// NewWhatsAppMessage creates a WhatsApp message from a notification
func NewWhatsAppMessage(notification *domain.Notification, from string) (*WhatsAppMessage, error) {
	if notification == nil {
		return nil, errors.New("notification is nil")
	}

	// Format recipient phone
	toPhone, err := FormatWhatsAppPhone(notification.Recipient.Phone)
	if err != nil {
		return nil, fmt.Errorf("invalid recipient phone: %w", err)
	}

	// Format from phone
	fromPhone, err := FormatWhatsAppPhone(from)
	if err != nil {
		return nil, fmt.Errorf("invalid from phone: %w", err)
	}

	msg := &WhatsAppMessage{
		From: fromPhone,
		To:   toPhone,
		Body: BuildMessageBody(notification),
	}

	// Check if this is a template message
	if templateSid, ok := notification.Metadata["template_sid"]; ok && templateSid != "" {
		msg.ContentSid = templateSid
		msg.ContentVariables = ExtractTemplateVariables(notification.Metadata)
	}

	// Check for media URLs
	if mediaURLs, ok := notification.Metadata["media_urls"]; ok && mediaURLs != "" {
		// Parse comma-separated URLs
		urls := strings.Split(mediaURLs, ",")
		for _, url := range urls {
			trimmed := strings.TrimSpace(url)
			if trimmed != "" {
				msg.MediaURL = append(msg.MediaURL, trimmed)
			}
		}
	}

	return msg, nil
}

// NewWhatsAppTemplateMessage creates a template message from notification
func NewWhatsAppTemplateMessage(notification *domain.Notification, from string, templateSid string) (*WhatsAppMessage, error) {
	if notification == nil {
		return nil, errors.New("notification is nil")
	}

	// Format phones
	toPhone, err := FormatWhatsAppPhone(notification.Recipient.Phone)
	if err != nil {
		return nil, fmt.Errorf("invalid recipient phone: %w", err)
	}

	fromPhone, err := FormatWhatsAppPhone(from)
	if err != nil {
		return nil, fmt.Errorf("invalid from phone: %w", err)
	}

	msg := &WhatsAppMessage{
		From:             fromPhone,
		To:               toPhone,
		ContentSid:       templateSid,
		ContentVariables: ExtractTemplateVariables(notification.Metadata),
	}

	return msg, nil
}

// BuildMessageBody creates the message body from notification
func BuildMessageBody(notification *domain.Notification) string {
	var body strings.Builder

	// Add subject if present (as bold header)
	if notification.Subject != "" {
		body.WriteString("*")
		body.WriteString(notification.Subject)
		body.WriteString("*\n\n")
	}

	// Add main body
	body.WriteString(notification.Body)

	// Add priority indicator if high priority
	if notification.Priority == domain.PriorityHigh {
		body.WriteString("\n\n🔴 High Priority")
	}

	return body.String()
}

// ExtractTemplateVariables extracts template variables from metadata
// Template variables should be prefixed with "template_var_"
// Example: template_var_1=John, template_var_2=12345
func ExtractTemplateVariables(metadata map[string]string) map[string]string {
	if metadata == nil {
		return nil
	}

	vars := make(map[string]string)
	const prefix = "template_var_"

	for key, value := range metadata {
		if strings.HasPrefix(key, prefix) {
			// Extract variable number or name
			varName := strings.TrimPrefix(key, prefix)
			vars[varName] = value
		}
	}

	if len(vars) == 0 {
		return nil
	}

	return vars
}

// ParseContentVariables parses a JSON string into a map
// This is used when template variables are provided as JSON
func ParseContentVariables(jsonStr string) (map[string]string, error) {
	if jsonStr == "" {
		return nil, nil
	}

	var vars map[string]string
	if err := json.Unmarshal([]byte(jsonStr), &vars); err != nil {
		return nil, fmt.Errorf("failed to parse content variables: %w", err)
	}

	return vars, nil
}
