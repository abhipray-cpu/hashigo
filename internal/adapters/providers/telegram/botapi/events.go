package botapi

import (
	"fmt"
	"strings"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// NewTelegramMessage creates a TelegramMessage from a domain.Notification
func NewTelegramMessage(notification *domain.Notification, config *Config) (*TelegramMessage, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification is nil")
	}

	// Parse chat ID from recipient
	chatID, err := ParseChatID(notification.Recipient.TelegramChatID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse chat ID: %w", err)
	}

	// Build message text
	text := BuildMessageText(notification)

	msg := &TelegramMessage{
		ChatID:              chatID,
		Text:                text,
		ParseMode:           "HTML", // Use HTML formatting
		DisableNotification: config.DisableNotification,
	}

	// Add inline keyboard for high priority notifications
	if notification.Priority == domain.PriorityHigh {
		msg.ReplyMarkup = CreateInlineKeyboard(notification)
	}

	return msg, nil
}

// BuildMessageText constructs the message text from notification
func BuildMessageText(notification *domain.Notification) string {
	var sb strings.Builder

	// Add subject if present
	if notification.Subject != "" {
		sb.WriteString(fmt.Sprintf("<b>%s</b>\n\n", escapeHTML(notification.Subject)))
	}

	// Add body
	sb.WriteString(escapeHTML(notification.Body))

	// Add priority indicator
	switch notification.Priority {
	case domain.PriorityHigh:
		sb.WriteString("\n\n🚨 <b>High Priority</b>")
	case domain.PriorityLow:
		sb.WriteString("\n\n📝 Low Priority")
	}

	return sb.String()
}

// CreateInlineKeyboard creates an inline keyboard for interactive notifications
func CreateInlineKeyboard(notification *domain.Notification) *InlineKeyboard {
	keyboard := &InlineKeyboard{
		InlineKeyboard: [][]InlineKeyboardButton{
			{
				{
					Text:         "✅ Acknowledge",
					CallbackData: fmt.Sprintf("ack_%s", notification.ID),
				},
				{
					Text:         "❌ Dismiss",
					CallbackData: fmt.Sprintf("dismiss_%s", notification.ID),
				},
			},
		},
	}

	return keyboard
}

// ParseChatID parses and validates a Telegram chat ID
func ParseChatID(identifier string) (string, error) {
	if identifier == "" {
		return "", fmt.Errorf("chat identifier is empty")
	}

	// Telegram chat IDs can be:
	// - Username: @username
	// - Numeric ID: 123456789
	// - Group ID: -1001234567890 (negative)
	// - Channel ID: @channelname

	identifier = strings.TrimSpace(identifier)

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
