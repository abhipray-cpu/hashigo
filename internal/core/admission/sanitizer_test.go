// internal/core/admission/sanitizer_test.go
package admission

import (
	"strings"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestSanitizer_Sanitize_Email(t *testing.T) {
	sanitizer := NewSanitizer()

	tests := []struct {
		name     string
		notif    *domain.Notification
		validate func(*testing.T, *domain.Notification)
	}{
		{
			name: "trim_whitespace_from_subject_and_body",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "  test@example.com  ",
					Name:  "  John Doe  ",
				},
				Subject: "  Test Subject  ",
				Body:    "  Test Body  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Subject != "Test Subject" {
					t.Errorf("Subject not trimmed: got %q, want %q", n.Subject, "Test Subject")
				}
				if n.Body != "Test Body" {
					t.Errorf("Body not trimmed: got %q, want %q", n.Body, "Test Body")
				}
				if n.Recipient.Email != "test@example.com" {
					t.Errorf("Email not trimmed: got %q, want %q", n.Recipient.Email, "test@example.com")
				}
				if n.Recipient.Name != "John Doe" {
					t.Errorf("Name not trimmed: got %q, want %q", n.Recipient.Name, "John Doe")
				}
			},
		},
		{
			name: "preserve_html_in_body_html",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Subject:  "Test",
				Body:     "Plain text",
				BodyHTML: "<p>HTML content</p>",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.BodyHTML != "<p>HTML content</p>" {
					t.Errorf("BodyHTML changed: got %q, want %q", n.BodyHTML, "<p>HTML content</p>")
				}
			},
		},
		{
			name: "remove_dangerous_html_tags",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Subject:  "Test",
				Body:     "Plain text",
				BodyHTML: "<p>Safe content</p><script>alert('xss')</script><p>More content</p>",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if strings.Contains(n.BodyHTML, "<script>") {
					t.Errorf("BodyHTML contains script tag: %q", n.BodyHTML)
				}
				if strings.Contains(n.BodyHTML, "alert") {
					t.Errorf("BodyHTML contains script content: %q", n.BodyHTML)
				}
			},
		},
		{
			name: "sanitize_onclick_attributes",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Subject:  "Test",
				Body:     "Plain text",
				BodyHTML: "<p onclick='alert(1)'>Click me</p>",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if strings.Contains(n.BodyHTML, "onclick") {
					t.Errorf("BodyHTML contains onclick: %q", n.BodyHTML)
				}
			},
		},
		{
			name: "sanitize_cc_bcc_recipients",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Subject: "Test",
				Body:    "Test",
				CC: []domain.Recipient{
					{Email: "  cc1@example.com  "},
					{Email: "  cc2@example.com  "},
				},
				BCC: []domain.Recipient{
					{Email: "  bcc1@example.com  "},
				},
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.CC[0].Email != "cc1@example.com" {
					t.Errorf("CC[0] not trimmed: got %q", n.CC[0].Email)
				}
				if n.CC[1].Email != "cc2@example.com" {
					t.Errorf("CC[1] not trimmed: got %q", n.CC[1].Email)
				}
				if n.BCC[0].Email != "bcc1@example.com" {
					t.Errorf("BCC[0] not trimmed: got %q", n.BCC[0].Email)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sanitizer.Sanitize(tt.notif)
			if err != nil {
				t.Errorf("Sanitize() unexpected error = %v", err)
				return
			}
			tt.validate(t, tt.notif)
		})
	}
}

func TestSanitizer_Sanitize_SMS(t *testing.T) {
	sanitizer := NewSanitizer()

	tests := []struct {
		name     string
		notif    *domain.Notification
		validate func(*testing.T, *domain.Notification)
	}{
		{
			name: "trim_phone_and_body",
			notif: &domain.Notification{
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Phone: "  +1234567890  ",
					Name:  "  John  ",
				},
				Body: "  SMS message  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Recipient.Phone != "+1234567890" {
					t.Errorf("Phone not trimmed: got %q", n.Recipient.Phone)
				}
				if n.Body != "SMS message" {
					t.Errorf("Body not trimmed: got %q", n.Body)
				}
				if n.Recipient.Name != "John" {
					t.Errorf("Name not trimmed: got %q", n.Recipient.Name)
				}
			},
		},
		{
			name: "remove_html_tags_from_body",
			notif: &domain.Notification{
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Phone: "+1234567890",
				},
				Body: "<p>SMS with HTML</p>",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if strings.Contains(n.Body, "<p>") || strings.Contains(n.Body, "</p>") {
					t.Errorf("Body contains HTML tags: %q", n.Body)
				}
				if !strings.Contains(n.Body, "SMS with HTML") {
					t.Errorf("Body text missing: got %q", n.Body)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sanitizer.Sanitize(tt.notif)
			if err != nil {
				t.Errorf("Sanitize() unexpected error = %v", err)
				return
			}
			tt.validate(t, tt.notif)
		})
	}
}

func TestSanitizer_Sanitize_Push(t *testing.T) {
	sanitizer := NewSanitizer()

	tests := []struct {
		name     string
		notif    *domain.Notification
		validate func(*testing.T, *domain.Notification)
	}{
		{
			name: "trim_device_token_and_fields",
			notif: &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: "  abc123def456  ",
				},
				Subject: "  Push Title  ",
				Body:    "  Push message  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Recipient.DeviceToken != "abc123def456" {
					t.Errorf("DeviceToken not trimmed: got %q", n.Recipient.DeviceToken)
				}
				if n.Subject != "Push Title" {
					t.Errorf("Subject not trimmed: got %q", n.Subject)
				}
				if n.Body != "Push message" {
					t.Errorf("Body not trimmed: got %q", n.Body)
				}
			},
		},
		{
			name: "remove_html_from_body",
			notif: &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: "abc123",
				},
				Subject: "Title",
				Body:    "<b>Bold text</b>",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if strings.Contains(n.Body, "<b>") || strings.Contains(n.Body, "</b>") {
					t.Errorf("Body contains HTML: %q", n.Body)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sanitizer.Sanitize(tt.notif)
			if err != nil {
				t.Errorf("Sanitize() unexpected error = %v", err)
				return
			}
			tt.validate(t, tt.notif)
		})
	}
}

func TestSanitizer_Sanitize_Voice(t *testing.T) {
	sanitizer := NewSanitizer()

	notif := &domain.Notification{
		Channel: domain.ChannelVoice,
		Recipient: domain.Recipient{
			Phone: "  +1234567890  ",
		},
		Body: "  Voice message  ",
	}

	err := sanitizer.Sanitize(notif)
	if err != nil {
		t.Errorf("Sanitize() unexpected error = %v", err)
	}

	if notif.Recipient.Phone != "+1234567890" {
		t.Errorf("Phone not trimmed: got %q", notif.Recipient.Phone)
	}
	if notif.Body != "Voice message" {
		t.Errorf("Body not trimmed: got %q", notif.Body)
	}
}

func TestSanitizer_Sanitize_InApp(t *testing.T) {
	sanitizer := NewSanitizer()

	notif := &domain.Notification{
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "  user123  ",
		},
		Subject: "  InApp Title  ",
		Body:    "  InApp message  ",
	}

	err := sanitizer.Sanitize(notif)
	if err != nil {
		t.Errorf("Sanitize() unexpected error = %v", err)
	}

	if notif.Recipient.UserID != "user123" {
		t.Errorf("UserID not trimmed: got %q", notif.Recipient.UserID)
	}
	if notif.Subject != "InApp Title" {
		t.Errorf("Subject not trimmed: got %q", notif.Subject)
	}
	if notif.Body != "InApp message" {
		t.Errorf("Body not trimmed: got %q", notif.Body)
	}
}

func TestSanitizer_Sanitize_WhatsApp(t *testing.T) {
	sanitizer := NewSanitizer()

	notif := &domain.Notification{
		Channel: domain.ChannelWhatsApp,
		Recipient: domain.Recipient{
			Phone: "  +1234567890  ",
		},
		Body: "  WhatsApp message  ",
	}

	err := sanitizer.Sanitize(notif)
	if err != nil {
		t.Errorf("Sanitize() unexpected error = %v", err)
	}

	if notif.Recipient.Phone != "+1234567890" {
		t.Errorf("Phone not trimmed: got %q", notif.Recipient.Phone)
	}
	if notif.Body != "WhatsApp message" {
		t.Errorf("Body not trimmed: got %q", notif.Body)
	}
}

func TestSanitizer_Sanitize_Telegram(t *testing.T) {
	sanitizer := NewSanitizer()

	notif := &domain.Notification{
		Channel: domain.ChannelTelegram,
		Recipient: domain.Recipient{
			TelegramChatID: "  123456789  ",
		},
		Body: "  Telegram message  ",
	}

	err := sanitizer.Sanitize(notif)
	if err != nil {
		t.Errorf("Sanitize() unexpected error = %v", err)
	}

	if notif.Recipient.TelegramChatID != "123456789" {
		t.Errorf("TelegramChatID not trimmed: got %q", notif.Recipient.TelegramChatID)
	}
	if notif.Body != "Telegram message" {
		t.Errorf("Body not trimmed: got %q", notif.Body)
	}
}

func TestSanitizer_Sanitize_Slack(t *testing.T) {
	sanitizer := NewSanitizer()

	tests := []struct {
		name     string
		notif    *domain.Notification
		validate func(*testing.T, *domain.Notification)
	}{
		{
			name: "trim_slack_user_id",
			notif: &domain.Notification{
				Channel: domain.ChannelSlack,
				Recipient: domain.Recipient{
					SlackUserID: "  U1234567890  ",
				},
				Body: "  Slack message  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Recipient.SlackUserID != "U1234567890" {
					t.Errorf("SlackUserID not trimmed: got %q", n.Recipient.SlackUserID)
				}
				if n.Body != "Slack message" {
					t.Errorf("Body not trimmed: got %q", n.Body)
				}
			},
		},
		{
			name: "trim_slack_channel",
			notif: &domain.Notification{
				Channel: domain.ChannelSlack,
				Recipient: domain.Recipient{
					SlackChannel: "  #general  ",
				},
				Body: "  Slack message  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Recipient.SlackChannel != "#general" {
					t.Errorf("SlackChannel not trimmed: got %q", n.Recipient.SlackChannel)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sanitizer.Sanitize(tt.notif)
			if err != nil {
				t.Errorf("Sanitize() unexpected error = %v", err)
				return
			}
			tt.validate(t, tt.notif)
		})
	}
}

func TestSanitizer_Sanitize_Teams(t *testing.T) {
	sanitizer := NewSanitizer()

	tests := []struct {
		name     string
		notif    *domain.Notification
		validate func(*testing.T, *domain.Notification)
	}{
		{
			name: "trim_teams_user_id",
			notif: &domain.Notification{
				Channel: domain.ChannelTeams,
				Recipient: domain.Recipient{
					TeamsUserID: "  user@domain.com  ",
				},
				Body: "  Teams message  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Recipient.TeamsUserID != "user@domain.com" {
					t.Errorf("TeamsUserID not trimmed: got %q", n.Recipient.TeamsUserID)
				}
			},
		},
		{
			name: "trim_teams_channel",
			notif: &domain.Notification{
				Channel: domain.ChannelTeams,
				Recipient: domain.Recipient{
					TeamsChannel: "  19:abc@thread.tacv2  ",
				},
				Body: "  Teams message  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Recipient.TeamsChannel != "19:abc@thread.tacv2" {
					t.Errorf("TeamsChannel not trimmed: got %q", n.Recipient.TeamsChannel)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sanitizer.Sanitize(tt.notif)
			if err != nil {
				t.Errorf("Sanitize() unexpected error = %v", err)
				return
			}
			tt.validate(t, tt.notif)
		})
	}
}

func TestSanitizer_Sanitize_Discord(t *testing.T) {
	sanitizer := NewSanitizer()

	tests := []struct {
		name     string
		notif    *domain.Notification
		validate func(*testing.T, *domain.Notification)
	}{
		{
			name: "trim_discord_user_id",
			notif: &domain.Notification{
				Channel: domain.ChannelDiscord,
				Recipient: domain.Recipient{
					DiscordUserID: "  123456789012345678  ",
				},
				Body: "  Discord message  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Recipient.DiscordUserID != "123456789012345678" {
					t.Errorf("DiscordUserID not trimmed: got %q", n.Recipient.DiscordUserID)
				}
			},
		},
		{
			name: "trim_discord_channel",
			notif: &domain.Notification{
				Channel: domain.ChannelDiscord,
				Recipient: domain.Recipient{
					DiscordChannel: "  987654321098765432  ",
				},
				Body: "  Discord message  ",
			},
			validate: func(t *testing.T, n *domain.Notification) {
				if n.Recipient.DiscordChannel != "987654321098765432" {
					t.Errorf("DiscordChannel not trimmed: got %q", n.Recipient.DiscordChannel)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sanitizer.Sanitize(tt.notif)
			if err != nil {
				t.Errorf("Sanitize() unexpected error = %v", err)
				return
			}
			tt.validate(t, tt.notif)
		})
	}
}

func TestSanitizer_Sanitize_Webhook(t *testing.T) {
	sanitizer := NewSanitizer()

	notif := &domain.Notification{
		Channel: domain.ChannelWebhook,
		Recipient: domain.Recipient{
			WebhookURL: "  https://example.com/webhook  ",
		},
		Body: "  Webhook payload  ",
	}

	err := sanitizer.Sanitize(notif)
	if err != nil {
		t.Errorf("Sanitize() unexpected error = %v", err)
	}

	if notif.Recipient.WebhookURL != "https://example.com/webhook" {
		t.Errorf("WebhookURL not trimmed: got %q", notif.Recipient.WebhookURL)
	}
	if notif.Body != "Webhook payload" {
		t.Errorf("Body not trimmed: got %q", notif.Body)
	}
}

func TestSanitizer_Sanitize_Metadata(t *testing.T) {
	sanitizer := NewSanitizer()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
		Metadata: map[string]string{
			"key1": "  value1  ",
			"key2": "  value2  ",
		},
	}

	err := sanitizer.Sanitize(notif)
	if err != nil {
		t.Errorf("Sanitize() unexpected error = %v", err)
	}

	if notif.Metadata["key1"] != "value1" {
		t.Errorf("Metadata[key1] not trimmed: got %q", notif.Metadata["key1"])
	}
	if notif.Metadata["key2"] != "value2" {
		t.Errorf("Metadata[key2] not trimmed: got %q", notif.Metadata["key2"])
	}
}

func TestSanitizer_Sanitize_NilNotification(t *testing.T) {
	sanitizer := NewSanitizer()

	err := sanitizer.Sanitize(nil)
	if err == nil {
		t.Error("Sanitize() expected error for nil notification, got nil")
	}
}
