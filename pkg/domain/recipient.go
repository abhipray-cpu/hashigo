package domain

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// emailRegex validates email format (RFC 5322 simplified)
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

	// phoneRegex validates E.164 format: +[country code][number] (8-15 digits total)
	phoneRegex = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)
)

// Recipient represents the destination for a notification.
// Different channels require different identifiers:
// - Email: Email field
// - SMS/Voice: Phone field
// - Push: DeviceToken field
// - Slack: SlackUserID or SlackChannel field
// - Teams: TeamsUserID or TeamsChannel field
// - Discord: DiscordUserID or DiscordChannel field
// - Telegram: TelegramChatID field
// - WhatsApp: Phone field (E.164 format)
// - InApp: UserID field
// - Webhook: WebhookURL field
type Recipient struct {
	// Email address (for Email channel)
	Email string `json:"email,omitempty"`

	// Phone number in E.164 format (for SMS, Voice, WhatsApp channels)
	Phone string `json:"phone,omitempty"`

	// DeviceToken for push notifications (FCM/APNS)
	DeviceToken string `json:"device_token,omitempty"`

	// UserID for in-app notifications
	UserID string `json:"user_id,omitempty"`

	// WebhookURL for webhook delivery
	WebhookURL string `json:"webhook_url,omitempty"`

	// SlackUserID for direct Slack messages (format: U1234567890)
	SlackUserID string `json:"slack_user_id,omitempty"`

	// SlackChannel for Slack channel messages (format: #channel or C1234567890)
	SlackChannel string `json:"slack_channel,omitempty"`

	// TeamsUserID for direct Teams messages
	TeamsUserID string `json:"teams_user_id,omitempty"`

	// TeamsChannel for Teams channel messages
	TeamsChannel string `json:"teams_channel,omitempty"`

	// DiscordUserID for direct Discord messages (format: snowflake ID)
	DiscordUserID string `json:"discord_user_id,omitempty"`

	// DiscordChannel for Discord channel messages (format: snowflake ID)
	DiscordChannel string `json:"discord_channel,omitempty"`

	// TelegramChatID for Telegram messages
	TelegramChatID string `json:"telegram_chat_id,omitempty"`

	// Name of the recipient (optional, used for display)
	Name string `json:"name,omitempty"`
}

// NewRecipient creates a new Recipient with validation.
// At least one identifier must be provided.
func NewRecipient(email, phone, name string) (*Recipient, error) {
	r := &Recipient{
		Email: strings.TrimSpace(email),
		Phone: strings.TrimSpace(phone),
		Name:  strings.TrimSpace(name),
	}

	if err := r.Validate(); err != nil {
		return nil, err
	}

	return r, nil
}

// NewRecipientWithFields creates a Recipient with custom fields.
// Use this for non-email/phone channels.
func NewRecipientWithFields(fields map[string]string) (*Recipient, error) {
	r := &Recipient{
		Email:          strings.TrimSpace(fields["email"]),
		Phone:          strings.TrimSpace(fields["phone"]),
		DeviceToken:    strings.TrimSpace(fields["device_token"]),
		UserID:         strings.TrimSpace(fields["user_id"]),
		WebhookURL:     strings.TrimSpace(fields["webhook_url"]),
		SlackUserID:    strings.TrimSpace(fields["slack_user_id"]),
		SlackChannel:   strings.TrimSpace(fields["slack_channel"]),
		TeamsUserID:    strings.TrimSpace(fields["teams_user_id"]),
		TeamsChannel:   strings.TrimSpace(fields["teams_channel"]),
		DiscordUserID:  strings.TrimSpace(fields["discord_user_id"]),
		DiscordChannel: strings.TrimSpace(fields["discord_channel"]),
		TelegramChatID: strings.TrimSpace(fields["telegram_chat_id"]),
		Name:           strings.TrimSpace(fields["name"]),
	}

	if err := r.Validate(); err != nil {
		return nil, err
	}

	return r, nil
}

// Validate checks if the recipient has at least one valid identifier.
func (r *Recipient) Validate() error {
	// At least one identifier must be provided
	if r.Email == "" && r.Phone == "" && r.DeviceToken == "" && r.UserID == "" &&
		r.WebhookURL == "" && r.SlackUserID == "" && r.SlackChannel == "" &&
		r.TeamsUserID == "" && r.TeamsChannel == "" && r.DiscordUserID == "" &&
		r.DiscordChannel == "" && r.TelegramChatID == "" {
		return fmt.Errorf("at least one identifier must be provided")
	}

	// Validate email if provided
	if r.Email != "" && !emailRegex.MatchString(r.Email) {
		return fmt.Errorf("invalid email format: %s", r.Email)
	}

	// Validate phone if provided
	if r.Phone != "" && !phoneRegex.MatchString(r.Phone) {
		return fmt.Errorf("invalid phone format: %s (must be E.164 format: +[country code][number])", r.Phone)
	}

	// Basic webhook URL validation
	if r.WebhookURL != "" && !strings.HasPrefix(r.WebhookURL, "http://") && !strings.HasPrefix(r.WebhookURL, "https://") {
		return fmt.Errorf("invalid webhook URL format: %s (must start with http:// or https://)", r.WebhookURL)
	}

	return nil
}

// IsEmail returns true if the recipient has an email address.
func (r *Recipient) IsEmail() bool {
	return r.Email != ""
}

// IsPhone returns true if the recipient has a phone number.
func (r *Recipient) IsPhone() bool {
	return r.Phone != ""
}

// GetIdentifier returns the primary identifier for the recipient based on available fields.
func (r *Recipient) GetIdentifier() string {
	if r.Email != "" {
		return r.Email
	}
	if r.Phone != "" {
		return r.Phone
	}
	if r.DeviceToken != "" {
		return r.DeviceToken
	}
	if r.UserID != "" {
		return r.UserID
	}
	if r.SlackUserID != "" {
		return r.SlackUserID
	}
	if r.SlackChannel != "" {
		return r.SlackChannel
	}
	if r.TeamsUserID != "" {
		return r.TeamsUserID
	}
	if r.TeamsChannel != "" {
		return r.TeamsChannel
	}
	if r.DiscordUserID != "" {
		return r.DiscordUserID
	}
	if r.DiscordChannel != "" {
		return r.DiscordChannel
	}
	if r.TelegramChatID != "" {
		return r.TelegramChatID
	}
	if r.WebhookURL != "" {
		return r.WebhookURL
	}
	return ""
}

// String returns a human-readable representation of the recipient.
func (r *Recipient) String() string {
	identifier := r.GetIdentifier()
	if identifier == "" {
		return "<empty>"
	}

	// Add name if present
	if r.Name != "" {
		return r.Name + " <" + identifier + ">"
	}

	return identifier
}
