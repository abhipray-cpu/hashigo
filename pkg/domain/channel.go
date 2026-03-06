package domain

import (
	"fmt"
	"strings"
)

// Channel represents the delivery method for a notification.
type Channel int

const (
	// ChannelEmail indicates email delivery via SMTP.
	ChannelEmail Channel = 1
	// ChannelSMS indicates SMS delivery via Twilio.
	ChannelSMS Channel = 2
	// ChannelPush indicates push notification delivery via FCM/APNS.
	ChannelPush Channel = 3
	// ChannelVoice indicates voice call delivery via Twilio Voice.
	ChannelVoice Channel = 4
	// ChannelInApp indicates in-app notification delivery.
	ChannelInApp Channel = 5
	// ChannelWhatsApp indicates WhatsApp message delivery.
	ChannelWhatsApp Channel = 6
	// ChannelTelegram indicates Telegram message delivery.
	ChannelTelegram Channel = 7
	// ChannelSlack indicates Slack message delivery.
	ChannelSlack Channel = 8
	// ChannelTeams indicates Microsoft Teams message delivery.
	ChannelTeams Channel = 9
	// ChannelDiscord indicates Discord message delivery.
	ChannelDiscord Channel = 10
	// ChannelWebhook indicates webhook/HTTP delivery.
	ChannelWebhook Channel = 11
)

// String returns the string representation of the channel.
func (c Channel) String() string {
	switch c {
	case ChannelEmail:
		return "email"
	case ChannelSMS:
		return "sms"
	case ChannelPush:
		return "push"
	case ChannelVoice:
		return "voice"
	case ChannelInApp:
		return "in_app"
	case ChannelWhatsApp:
		return "whatsapp"
	case ChannelTelegram:
		return "telegram"
	case ChannelSlack:
		return "slack"
	case ChannelTeams:
		return "teams"
	case ChannelDiscord:
		return "discord"
	case ChannelWebhook:
		return "webhook"
	default:
		return "unknown"
	}
}

// IsValid checks if the channel value is valid.
func (c Channel) IsValid() bool {
	return c >= ChannelEmail && c <= ChannelWebhook
}

// ParseChannel parses a string into a Channel value.
// It is case-insensitive and accepts variants like "in-app" or "inapp" for InApp.
func ParseChannel(s string) (Channel, error) {
	// Normalize: lowercase, trim, replace dashes/spaces with underscores
	normalized := strings.ToLower(strings.TrimSpace(s))
	normalized = strings.ReplaceAll(normalized, "-", "_")
	normalized = strings.ReplaceAll(normalized, " ", "_")

	switch normalized {
	case "email":
		return ChannelEmail, nil
	case "sms":
		return ChannelSMS, nil
	case "push":
		return ChannelPush, nil
	case "voice":
		return ChannelVoice, nil
	case "in_app", "inapp":
		return ChannelInApp, nil
	case "whatsapp":
		return ChannelWhatsApp, nil
	case "telegram":
		return ChannelTelegram, nil
	case "slack":
		return ChannelSlack, nil
	case "teams":
		return ChannelTeams, nil
	case "discord":
		return ChannelDiscord, nil
	case "webhook":
		return ChannelWebhook, nil
	default:
		return Channel(0), fmt.Errorf("invalid channel: %s", s)
	}
}

// MarshalJSON implements json.Marshaler interface.
func (c Channel) MarshalJSON() ([]byte, error) {
	return []byte(`"` + c.String() + `"`), nil
}

// UnmarshalJSON implements json.Unmarshaler interface.
func (c *Channel) UnmarshalJSON(data []byte) error {
	// Remove quotes from JSON string
	s := strings.Trim(string(data), `"`)

	parsed, err := ParseChannel(s)
	if err != nil {
		return err
	}

	*c = parsed
	return nil
}
