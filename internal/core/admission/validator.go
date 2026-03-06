// internal/core/admission/validator.go
package admission

import (
	"fmt"
	"strings"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Validator validates notifications before admission.
type Validator struct{}

// NewValidator creates a new Validator instance.
func NewValidator() *Validator {
	return &Validator{}
}

// Validate performs channel-specific validation on a notification.
// It ensures that the notification has all required fields for its channel.
func (v *Validator) Validate(n *domain.Notification) error {
	// Basic validation
	if n == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	// Validate channel
	if !n.Channel.IsValid() {
		return fmt.Errorf("invalid channel: %d", n.Channel)
	}

	// Body is required for all channels
	if strings.TrimSpace(n.Body) == "" {
		return fmt.Errorf("body required")
	}

	// Channel-specific validation
	switch n.Channel {
	case domain.ChannelEmail:
		return v.validateEmail(n)
	case domain.ChannelSMS:
		return v.validateSMS(n)
	case domain.ChannelPush:
		return v.validatePush(n)
	case domain.ChannelVoice:
		return v.validateVoice(n)
	case domain.ChannelInApp:
		return v.validateInApp(n)
	case domain.ChannelWhatsApp:
		return v.validateWhatsApp(n)
	case domain.ChannelTelegram:
		return v.validateTelegram(n)
	case domain.ChannelSlack:
		return v.validateSlack(n)
	case domain.ChannelTeams:
		return v.validateTeams(n)
	case domain.ChannelDiscord:
		return v.validateDiscord(n)
	case domain.ChannelWebhook:
		return v.validateWebhook(n)
	default:
		return fmt.Errorf("unsupported channel: %s", n.Channel.String())
	}
}

// validateEmail validates email-specific requirements.
func (v *Validator) validateEmail(n *domain.Notification) error {
	if n.Recipient.Email == "" {
		return fmt.Errorf("email address required for email channel")
	}

	// Validate email format using recipient's validation
	if err := (&n.Recipient).Validate(); err != nil {
		return fmt.Errorf("invalid email format: %w", err)
	}

	// Subject is required for email
	if strings.TrimSpace(n.Subject) == "" {
		return fmt.Errorf("subject required for email notifications")
	}

	return nil
}

// validateSMS validates SMS-specific requirements.
func (v *Validator) validateSMS(n *domain.Notification) error {
	if n.Recipient.Phone == "" {
		return fmt.Errorf("phone number required for sms channel")
	}

	// Validate phone format using recipient's validation
	if err := (&n.Recipient).Validate(); err != nil {
		return fmt.Errorf("invalid phone format: %w", err)
	}

	return nil
}

// validatePush validates push notification-specific requirements.
func (v *Validator) validatePush(n *domain.Notification) error {
	if n.Recipient.DeviceToken == "" {
		return fmt.Errorf("device token required for push channel")
	}

	// Validate device token format
	if err := domain.ValidateDeviceToken(n.Recipient.DeviceToken); err != nil {
		return fmt.Errorf("invalid device token: %w", err)
	}

	return nil
}

// validateVoice validates voice call-specific requirements.
func (v *Validator) validateVoice(n *domain.Notification) error {
	if n.Recipient.Phone == "" {
		return fmt.Errorf("phone number required for voice channel")
	}

	// Validate phone format using recipient's validation
	if err := (&n.Recipient).Validate(); err != nil {
		return fmt.Errorf("invalid phone format: %w", err)
	}

	return nil
}

// validateInApp validates in-app notification-specific requirements.
func (v *Validator) validateInApp(n *domain.Notification) error {
	if n.Recipient.UserID == "" {
		return fmt.Errorf("user id required for in_app channel")
	}

	return nil
}

// validateWhatsApp validates WhatsApp-specific requirements.
func (v *Validator) validateWhatsApp(n *domain.Notification) error {
	if n.Recipient.Phone == "" {
		return fmt.Errorf("phone number required for whatsapp channel")
	}

	// Validate phone format using recipient's validation
	if err := (&n.Recipient).Validate(); err != nil {
		return fmt.Errorf("invalid phone format: %w", err)
	}

	return nil
}

// validateTelegram validates Telegram-specific requirements.
func (v *Validator) validateTelegram(n *domain.Notification) error {
	if n.Recipient.TelegramChatID == "" {
		return fmt.Errorf("telegram chat id required for telegram channel")
	}

	return nil
}

// validateSlack validates Slack-specific requirements.
func (v *Validator) validateSlack(n *domain.Notification) error {
	if n.Recipient.SlackUserID == "" && n.Recipient.SlackChannel == "" {
		return fmt.Errorf("slack user id or channel required for slack channel")
	}

	return nil
}

// validateTeams validates Microsoft Teams-specific requirements.
func (v *Validator) validateTeams(n *domain.Notification) error {
	if n.Recipient.TeamsUserID == "" && n.Recipient.TeamsChannel == "" {
		return fmt.Errorf("teams user id or channel required for teams channel")
	}

	return nil
}

// validateDiscord validates Discord-specific requirements.
func (v *Validator) validateDiscord(n *domain.Notification) error {
	if n.Recipient.DiscordUserID == "" && n.Recipient.DiscordChannel == "" {
		return fmt.Errorf("discord user id or channel required for discord channel")
	}

	return nil
}

// validateWebhook validates webhook-specific requirements.
func (v *Validator) validateWebhook(n *domain.Notification) error {
	if n.Recipient.WebhookURL == "" {
		return fmt.Errorf("webhook url required for webhook channel")
	}

	// Validate webhook URL format using recipient's validation
	if err := (&n.Recipient).Validate(); err != nil {
		return fmt.Errorf("invalid webhook URL format: %w", err)
	}

	return nil
}
