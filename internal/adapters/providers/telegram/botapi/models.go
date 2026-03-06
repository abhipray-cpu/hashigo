package botapi

import (
	"time"
)

// TelegramMessage represents a message to be sent via Telegram Bot API
type TelegramMessage struct {
	ChatID                string          `json:"chat_id"`
	Text                  string          `json:"text,omitempty"`
	ParseMode             string          `json:"parse_mode,omitempty"`
	ReplyMarkup           *InlineKeyboard `json:"reply_markup,omitempty"`
	DisableNotification   bool            `json:"disable_notification,omitempty"`
	ProtectContent        bool            `json:"protect_content,omitempty"`
	DisableWebPagePreview bool            `json:"disable_web_page_preview,omitempty"`
}

// TelegramResponse represents the response from Telegram Bot API
type TelegramResponse struct {
	OK          bool     `json:"ok"`
	Result      *Message `json:"result,omitempty"`
	Description string   `json:"description,omitempty"`
	ErrorCode   int      `json:"error_code,omitempty"`
}

// IsSuccess checks if the response indicates success
func (r *TelegramResponse) IsSuccess() bool {
	return r.OK
}

// Message represents a Telegram message object
type Message struct {
	MessageID int    `json:"message_id"`
	From      *User  `json:"from,omitempty"`
	Chat      *Chat  `json:"chat"`
	Date      int    `json:"date"`
	Text      string `json:"text,omitempty"`
	Caption   string `json:"caption,omitempty"`
}

// User represents a Telegram user
type User struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Username  string `json:"username,omitempty"`
}

// Chat represents a Telegram chat
type Chat struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title,omitempty"`
	Username string `json:"username,omitempty"`
}

// InlineKeyboard represents inline keyboard markup
type InlineKeyboard struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

// InlineKeyboardButton represents an inline keyboard button
type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
	URL          string `json:"url,omitempty"`
}

// TelegramMetrics tracks provider metrics
type TelegramMetrics struct {
	TotalMessages   int64         `json:"total_messages"`
	SentMessages    int64         `json:"sent_messages"`
	FailedMessages  int64         `json:"failed_messages"`
	AverageLatency  time.Duration `json:"average_latency"`
	LastMessageTime time.Time     `json:"last_message_time"`
	RateLimitHits   int64         `json:"rate_limit_hits"`
}
