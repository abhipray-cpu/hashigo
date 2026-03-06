package telebot

import (
	"time"
)

// TelebotMessage represents a message to be sent via telebot framework
type TelebotMessage struct {
	ChatID              string
	Text                string
	ParseMode           string
	DisableNotification bool
	ReplyMarkup         *ReplyMarkup
}

// ReplyMarkup represents keyboard markup options
type ReplyMarkup struct {
	InlineKeyboard  [][]InlineButton
	ReplyKeyboard   [][]ReplyButton
	RemoveKeyboard  bool
	OneTimeKeyboard bool
	Selective       bool
}

// InlineButton represents an inline keyboard button
type InlineButton struct {
	Text         string
	URL          string
	CallbackData string
	SwitchInline string
}

// ReplyButton represents a reply keyboard button
type ReplyButton struct {
	Text     string
	Contact  bool
	Location bool
	Poll     string
	WebApp   string
}

// TelebotMetrics tracks provider performance metrics
type TelebotMetrics struct {
	TotalMessages    int64         `json:"total_messages"`
	SentMessages     int64         `json:"sent_messages"`
	FailedMessages   int64         `json:"failed_messages"`
	AverageLatency   time.Duration `json:"average_latency"`
	LastMessageTime  time.Time     `json:"last_message_time"`
	RateLimitHits    int64         `json:"rate_limit_hits"`
	CallbacksHandled int64         `json:"callbacks_handled"`
}

// CallbackHandler defines a function to handle button callbacks
type CallbackHandler func(callbackQuery *CallbackQuery) error

// CallbackQuery represents a callback query from an inline button
type CallbackQuery struct {
	ID              string
	From            *User
	Message         *Message
	InlineMessageID string
	Data            string
	ChatInstance    string
}

// User represents a Telegram user
type User struct {
	ID           int64
	IsBot        bool
	FirstName    string
	LastName     string
	Username     string
	LanguageCode string
}

// Message represents a Telegram message
type Message struct {
	ID      int
	From    *User
	Chat    *Chat
	Date    int64
	Text    string
	ReplyTo *Message
}

// Chat represents a Telegram chat
type Chat struct {
	ID        int64
	Type      string
	Title     string
	Username  string
	FirstName string
	LastName  string
}

// SendOptions contains options for sending messages
type SendOptions struct {
	ParseMode           string
	DisableNotification bool
	DisableWebPreview   bool
	ReplyTo             int
	ReplyMarkup         *ReplyMarkup
}

// BotInfo represents information about the bot
type BotInfo struct {
	ID                      int64
	FirstName               string
	Username                string
	CanJoinGroups           bool
	CanReadAllGroupMessages bool
	SupportsInlineQueries   bool
}
