package telebot

import (
	"fmt"
	"strings"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// NewTelebotMessage creates a Telebot message from a domain notification
func NewTelebotMessage(notification *domain.Notification, config *Config) (*TelebotMessage, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification is nil")
	}

	chatID, err := ParseChatID(notification.Recipient.TelegramChatID)
	if err != nil {
		return nil, fmt.Errorf("invalid chat ID: %w", err)
	}

	msg := &TelebotMessage{
		ChatID:              chatID,
		Text:                BuildMessageText(notification),
		ParseMode:           "HTML",
		DisableNotification: config.DisableNotification,
	}

	// Add inline keyboard if priority is high or if metadata indicates actions
	if notification.Priority == domain.PriorityHigh {
		msg.ReplyMarkup = CreateReplyMarkup(notification)
	}

	return msg, nil
}

// BuildMessageText formats the notification content with HTML markup
func BuildMessageText(notification *domain.Notification) string {
	var sb strings.Builder

	// Add priority indicator at the top for high priority
	switch notification.Priority {
	case domain.PriorityHigh:
		sb.WriteString("🚨 <b>URGENT</b> 🚨\n\n")
	}

	// Add subject if present
	if notification.Subject != "" {
		sb.WriteString(fmt.Sprintf("<b>%s</b>\n\n", escapeHTML(notification.Subject)))
	}

	// Add body
	sb.WriteString(escapeHTML(notification.Body))

	// Add metadata if present
	if len(notification.Metadata) > 0 {
		sb.WriteString("\n\n<i>Details:</i>")
		for key, value := range notification.Metadata {
			sb.WriteString(fmt.Sprintf("\n• %s: %s", escapeHTML(key), escapeHTML(value)))
		}
	}

	// Add priority indicator at the bottom for low priority
	switch notification.Priority {
	case domain.PriorityLow:
		sb.WriteString("\n\n📝 <i>Low Priority</i>")
	}

	return sb.String()
}

// CreateReplyMarkup creates inline keyboard markup for actionable notifications
func CreateReplyMarkup(notification *domain.Notification) *ReplyMarkup {
	markup := &ReplyMarkup{
		InlineKeyboard: [][]InlineButton{
			{
				{
					Text:         "✅ Acknowledge",
					CallbackData: fmt.Sprintf("ack_%s", notification.ID),
				},
				{
					Text:         "📋 Details",
					CallbackData: fmt.Sprintf("details_%s", notification.ID),
				},
			},
		},
	}

	// Add dismiss button for high priority
	if notification.Priority == domain.PriorityHigh {
		markup.InlineKeyboard = append(markup.InlineKeyboard, []InlineButton{
			{
				Text:         "❌ Dismiss",
				CallbackData: fmt.Sprintf("dismiss_%s", notification.ID),
			},
		})
	}

	return markup
}

// ParseChatID validates and formats a Telegram chat identifier
func ParseChatID(identifier string) (string, error) {
	if identifier == "" {
		return "", fmt.Errorf("chat identifier is empty")
	}

	identifier = strings.TrimSpace(identifier)

	// Telegram chat IDs can be:
	// - Username: @username
	// - Numeric ID: 123456789
	// - Group ID: -1001234567890 (negative)
	// - Channel ID: @channelname

	// Accept as-is (validation is done by Telegram API)
	return identifier, nil
}

// escapeHTML escapes HTML characters for safe display in Telegram messages
func escapeHTML(text string) string {
	// Order matters: escape & first, then other characters
	result := strings.ReplaceAll(text, "&", "&amp;")
	result = strings.ReplaceAll(result, "<", "&lt;")
	result = strings.ReplaceAll(result, ">", "&gt;")
	result = strings.ReplaceAll(result, "\"", "&quot;")
	result = strings.ReplaceAll(result, "'", "&#39;")
	return result
}

// FormatCallbackData formats callback data with action and notification ID
func FormatCallbackData(action, notificationID string) string {
	return fmt.Sprintf("%s_%s", action, notificationID)
}

// ParseCallbackData parses callback data into action and notification ID
func ParseCallbackData(data string) (action string, notificationID string, err error) {
	parts := strings.SplitN(data, "_", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid callback data format: %s", data)
	}
	return parts[0], parts[1], nil
}
