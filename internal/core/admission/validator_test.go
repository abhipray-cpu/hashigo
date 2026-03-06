// internal/core/admission/validator_test.go
package admission

import (
	"strings"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestValidator_Validate_Email(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_email_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Subject: "Test",
				Body:    "Test body",
			},
			wantErr: false,
		},
		{
			name: "email_missing_recipient_email",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Phone: "+1234567890",
				},
				Subject: "Test",
				Body:    "Test body",
			},
			wantErr: true,
			errMsg:  "email address required for email channel",
		},
		{
			name: "email_invalid_format",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "invalid-email",
				},
				Subject: "Test",
				Body:    "Test body",
			},
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name: "email_missing_subject",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Test body",
			},
			wantErr: true,
			errMsg:  "subject required for email notifications",
		},
		{
			name: "email_missing_body",
			notif: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Subject: "Test",
			},
			wantErr: true,
			errMsg:  "body required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_SMS(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_sms_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Phone: "+1234567890",
				},
				Body: "Test SMS",
			},
			wantErr: false,
		},
		{
			name: "sms_missing_phone",
			notif: &domain.Notification{
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Test SMS",
			},
			wantErr: true,
			errMsg:  "phone number required for sms channel",
		},
		{
			name: "sms_invalid_phone_format",
			notif: &domain.Notification{
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Phone: "123456",
				},
				Body: "Test SMS",
			},
			wantErr: true,
			errMsg:  "invalid phone format",
		},
		{
			name: "sms_missing_body",
			notif: &domain.Notification{
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Phone: "+1234567890",
				},
			},
			wantErr: true,
			errMsg:  "body required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_Push(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_push_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: strings.Repeat("a", 140), // Valid FCM token format
				},
				Subject: "Push Title",
				Body:    "Push message",
			},
			wantErr: false,
		},
		{
			name: "push_missing_device_token",
			notif: &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Push message",
			},
			wantErr: true,
			errMsg:  "device token required for push channel",
		},
		{
			name: "push_missing_body",
			notif: &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: "abc123",
				},
			},
			wantErr: true,
			errMsg:  "body required",
		},
		// Add to TestValidator_Validate_Push test cases:
		{
			name: "push_invalid_device_token_format",
			notif: &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: "invalid-token",
				},
				Body: "Push message",
			},
			wantErr: true,
			errMsg:  "invalid device token",
		},
		{
			name: "push_valid_fcm_token",
			notif: &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: strings.Repeat("a", 140), // Valid FCM token
				},
				Body: "Push message",
			},
			wantErr: false,
		},
		{
			name: "push_valid_apns_token",
			notif: &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
				Body: "Push message",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_Voice(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_voice_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelVoice,
				Recipient: domain.Recipient{
					Phone: "+1234567890",
				},
				Body: "Voice message",
			},
			wantErr: false,
		},
		{
			name: "voice_missing_phone",
			notif: &domain.Notification{
				Channel: domain.ChannelVoice,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Voice message",
			},
			wantErr: true,
			errMsg:  "phone number required for voice channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_InApp(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_inapp_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelInApp,
				Recipient: domain.Recipient{
					UserID: "user123",
				},
				Body: "InApp message",
			},
			wantErr: false,
		},
		{
			name: "inapp_missing_userid",
			notif: &domain.Notification{
				Channel: domain.ChannelInApp,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "InApp message",
			},
			wantErr: true,
			errMsg:  "user id required for in_app channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_WhatsApp(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_whatsapp_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelWhatsApp,
				Recipient: domain.Recipient{
					Phone: "+1234567890",
				},
				Body: "WhatsApp message",
			},
			wantErr: false,
		},
		{
			name: "whatsapp_missing_phone",
			notif: &domain.Notification{
				Channel: domain.ChannelWhatsApp,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "WhatsApp message",
			},
			wantErr: true,
			errMsg:  "phone number required for whatsapp channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_Telegram(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_telegram_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelTelegram,
				Recipient: domain.Recipient{
					TelegramChatID: "123456789",
				},
				Body: "Telegram message",
			},
			wantErr: false,
		},
		{
			name: "telegram_missing_chatid",
			notif: &domain.Notification{
				Channel: domain.ChannelTelegram,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Telegram message",
			},
			wantErr: true,
			errMsg:  "telegram chat id required for telegram channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_Slack(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_slack_user_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelSlack,
				Recipient: domain.Recipient{
					SlackUserID: "U1234567890",
				},
				Body: "Slack message",
			},
			wantErr: false,
		},
		{
			name: "valid_slack_channel_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelSlack,
				Recipient: domain.Recipient{
					SlackChannel: "#general",
				},
				Body: "Slack message",
			},
			wantErr: false,
		},
		{
			name: "slack_missing_identifier",
			notif: &domain.Notification{
				Channel: domain.ChannelSlack,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Slack message",
			},
			wantErr: true,
			errMsg:  "slack user id or channel required for slack channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_Teams(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_teams_user_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelTeams,
				Recipient: domain.Recipient{
					TeamsUserID: "user@domain.com",
				},
				Body: "Teams message",
			},
			wantErr: false,
		},
		{
			name: "valid_teams_channel_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelTeams,
				Recipient: domain.Recipient{
					TeamsChannel: "19:abc@thread.tacv2",
				},
				Body: "Teams message",
			},
			wantErr: false,
		},
		{
			name: "teams_missing_identifier",
			notif: &domain.Notification{
				Channel: domain.ChannelTeams,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Teams message",
			},
			wantErr: true,
			errMsg:  "teams user id or channel required for teams channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_Discord(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_discord_user_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelDiscord,
				Recipient: domain.Recipient{
					DiscordUserID: "123456789012345678",
				},
				Body: "Discord message",
			},
			wantErr: false,
		},
		{
			name: "valid_discord_channel_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelDiscord,
				Recipient: domain.Recipient{
					DiscordChannel: "987654321098765432",
				},
				Body: "Discord message",
			},
			wantErr: false,
		},
		{
			name: "discord_missing_identifier",
			notif: &domain.Notification{
				Channel: domain.ChannelDiscord,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Discord message",
			},
			wantErr: true,
			errMsg:  "discord user id or channel required for discord channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_Webhook(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name    string
		notif   *domain.Notification
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_webhook_notification",
			notif: &domain.Notification{
				Channel: domain.ChannelWebhook,
				Recipient: domain.Recipient{
					WebhookURL: "https://example.com/webhook",
				},
				Body: "Webhook payload",
			},
			wantErr: false,
		},
		{
			name: "webhook_missing_url",
			notif: &domain.Notification{
				Channel: domain.ChannelWebhook,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Body: "Webhook payload",
			},
			wantErr: true,
			errMsg:  "webhook url required for webhook channel",
		},
		{
			name: "webhook_invalid_url_format",
			notif: &domain.Notification{
				Channel: domain.ChannelWebhook,
				Recipient: domain.Recipient{
					WebhookURL: "invalid-url",
				},
				Body: "Webhook payload",
			},
			wantErr: true,
			errMsg:  "invalid webhook URL format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.notif)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestValidator_Validate_NilNotification(t *testing.T) {
	validator := NewValidator()

	err := validator.Validate(nil)
	if err == nil {
		t.Error("Validate() expected error for nil notification, got nil")
	}
	if !contains(err.Error(), "notification cannot be nil") {
		t.Errorf("Validate() error = %v, want error containing 'notification cannot be nil'", err)
	}
}

func TestValidator_Validate_InvalidChannel(t *testing.T) {
	validator := NewValidator()

	notif := &domain.Notification{
		Channel: domain.Channel(999),
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Body: "Test",
	}

	err := validator.Validate(notif)
	if err == nil {
		t.Error("Validate() expected error for invalid channel, got nil")
	}
	if !contains(err.Error(), "invalid channel") {
		t.Errorf("Validate() error = %v, want error containing 'invalid channel'", err)
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
