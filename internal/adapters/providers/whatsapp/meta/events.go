package meta

import (
	"fmt"
	"sort"
	"strings"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// NewWhatsAppMessage creates a WhatsApp message from a notification
func NewWhatsAppMessage(notification *domain.Notification, from string) (*WhatsAppMessage, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification is nil")
	}

	// Format recipient phone
	toPhone, err := FormatWhatsAppPhone(notification.Recipient.Phone)
	if err != nil {
		return nil, fmt.Errorf("invalid recipient phone: %w", err)
	}

	msg := &WhatsAppMessage{
		To: toPhone,
	}

	// Check if this is a template message
	if notification.TemplateID != "" {
		template, err := buildTemplateMessage(notification)
		if err != nil {
			return nil, fmt.Errorf("failed to build template message: %w", err)
		}
		msg.Type = MessageTypeTemplate
		msg.Template = template
	} else {
		// Regular text message
		msg.Type = MessageTypeText
		msg.Text = &TextMessage{
			Body: BuildMessageBody(notification),
		}
	}

	return msg, nil
}

// buildTemplateMessage creates a template message from notification
func buildTemplateMessage(notification *domain.Notification) (*TemplateMessage, error) {
	template := &TemplateMessage{
		Name: notification.TemplateID,
		Language: Language{
			Code: "en_US", // Default language
		},
	}

	// Check for custom language in metadata
	if lang, ok := notification.Metadata["template_language"]; ok && lang != "" {
		template.Language.Code = lang
	}

	// Extract template variables
	vars := ExtractTemplateVariables(notification.Metadata)

	// Also check TemplateData for variables
	if notification.TemplateData != nil {
		if template.Components == nil {
			template.Components = []TemplateComponent{}
		}

		// Convert TemplateData to parameters
		parameters := make([]TemplateParameter, 0, len(notification.TemplateData))
		for _, value := range notification.TemplateData {
			if strValue, ok := value.(string); ok {
				parameters = append(parameters, TemplateParameter{
					Type: "text",
					Text: strValue,
				})
			}
		}

		// Sort parameters by key order for consistency
		sort.Slice(parameters, func(i, j int) bool {
			return parameters[i].Text < parameters[j].Text
		})

		if len(parameters) > 0 {
			template.Components = append(template.Components, TemplateComponent{
				Type:       "body",
				Parameters: parameters,
			})
		}
	}

	// Add variables from metadata if any
	if len(vars) > 0 {
		if template.Components == nil {
			template.Components = []TemplateComponent{}
		}

		// Convert numbered variables to parameters
		parameters := make([]TemplateParameter, 0, len(vars))
		for _, value := range vars {
			parameters = append(parameters, TemplateParameter{
				Type: "text",
				Text: value,
			})
		}

		template.Components = append(template.Components, TemplateComponent{
			Type:       "body",
			Parameters: parameters,
		})
	}

	return template, nil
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
