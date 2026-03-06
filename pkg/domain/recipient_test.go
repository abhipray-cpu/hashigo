package domain_test

import (
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestNewRecipient(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		phone     string
		recipName string
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "Valid email recipient",
			email:     "user@example.com",
			phone:     "",
			recipName: "John Doe",
			wantErr:   false,
		},
		{
			name:      "Valid phone recipient",
			email:     "",
			phone:     "+1234567890",
			recipName: "Jane Smith",
			wantErr:   false,
		},
		{
			name:      "Valid both email and phone",
			email:     "user@example.com",
			phone:     "+1234567890",
			recipName: "Bob Johnson",
			wantErr:   false,
		},
		{
			name:      "Empty recipient",
			email:     "",
			phone:     "",
			recipName: "Nobody",
			wantErr:   true,
			errMsg:    "at least one identifier must be provided",
		},
		{
			name:      "Invalid email format",
			email:     "invalid-email",
			phone:     "",
			recipName: "Test User",
			wantErr:   true,
			errMsg:    "invalid email format",
		},
		{
			name:      "Invalid phone format - too short",
			email:     "",
			phone:     "+123",
			recipName: "Test User",
			wantErr:   true,
			errMsg:    "invalid phone format",
		},
		{
			name:      "Invalid phone format - no plus",
			email:     "",
			phone:     "1234567890",
			recipName: "Test User",
			wantErr:   true,
			errMsg:    "invalid phone format",
		},
		{
			name:      "Invalid phone format - letters",
			email:     "",
			phone:     "+123abc7890",
			recipName: "Test User",
			wantErr:   true,
			errMsg:    "invalid phone format",
		},
		{
			name:      "Email with valid edge cases",
			email:     "user+tag@sub.example.co.uk",
			phone:     "",
			recipName: "Edge Case",
			wantErr:   false,
		},
		{
			name:      "Phone with country code",
			email:     "",
			phone:     "+447911123456",
			recipName: "UK User",
			wantErr:   false,
		},
		{
			name:      "Both valid with empty name",
			email:     "user@example.com",
			phone:     "+1234567890",
			recipName: "",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := domain.NewRecipient(tt.email, tt.phone, tt.recipName)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewRecipient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("NewRecipient() error message = %v, want to contain %v", err.Error(), tt.errMsg)
				}
				return
			}
			if r == nil {
				t.Error("NewRecipient() returned nil recipient")
				return
			}
			if r.Email != tt.email {
				t.Errorf("Recipient.Email = %v, want %v", r.Email, tt.email)
			}
			if r.Phone != tt.phone {
				t.Errorf("Recipient.Phone = %v, want %v", r.Phone, tt.phone)
			}
			if r.Name != tt.recipName {
				t.Errorf("Recipient.Name = %v, want %v", r.Name, tt.recipName)
			}
		})
	}
}

func TestNewRecipientWithFields(t *testing.T) {
	tests := []struct {
		name    string
		fields  map[string]string
		wantErr bool
		errMsg  string
	}{
		{
			name: "Valid device token for push",
			fields: map[string]string{
				"device_token": "fcm-token-123456",
				"name":         "Mobile User",
			},
			wantErr: false,
		},
		{
			name: "Valid webhook URL",
			fields: map[string]string{
				"webhook_url": "https://example.com/webhook",
			},
			wantErr: false,
		},
		{
			name: "Valid Slack user ID",
			fields: map[string]string{
				"slack_user_id": "U1234567890",
				"name":          "Slack User",
			},
			wantErr: false,
		},
		{
			name: "Valid Slack channel",
			fields: map[string]string{
				"slack_channel": "#general",
			},
			wantErr: false,
		},
		{
			name: "Valid Teams user ID",
			fields: map[string]string{
				"teams_user_id": "teams-user-123",
			},
			wantErr: false,
		},
		{
			name: "Valid Discord user ID",
			fields: map[string]string{
				"discord_user_id": "123456789012345678",
			},
			wantErr: false,
		},
		{
			name: "Valid Telegram chat ID",
			fields: map[string]string{
				"telegram_chat_id": "123456789",
			},
			wantErr: false,
		},
		{
			name: "Valid user ID for in-app",
			fields: map[string]string{
				"user_id": "user-12345",
			},
			wantErr: false,
		},
		{
			name:    "Empty fields",
			fields:  map[string]string{},
			wantErr: true,
			errMsg:  "at least one identifier must be provided",
		},
		{
			name: "Invalid webhook URL - no protocol",
			fields: map[string]string{
				"webhook_url": "example.com/webhook",
			},
			wantErr: true,
			errMsg:  "invalid webhook URL format",
		},
		{
			name: "Invalid email in fields",
			fields: map[string]string{
				"email": "not-an-email",
			},
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name: "Multiple valid identifiers",
			fields: map[string]string{
				"email":        "user@example.com",
				"phone":        "+1234567890",
				"device_token": "token-123",
				"name":         "Multi User",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := domain.NewRecipientWithFields(tt.fields)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewRecipientWithFields() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("NewRecipientWithFields() error message = %v, want to contain %v", err.Error(), tt.errMsg)
				}
				return
			}
			if r == nil {
				t.Error("NewRecipientWithFields() returned nil recipient")
			}
		})
	}
}

func TestRecipient_Validate(t *testing.T) {
	tests := []struct {
		name      string
		recipient domain.Recipient
		wantErr   bool
	}{
		{
			name: "Valid email recipient",
			recipient: domain.Recipient{
				Email: "user@example.com",
				Name:  "Test User",
			},
			wantErr: false,
		},
		{
			name: "Valid phone recipient",
			recipient: domain.Recipient{
				Phone: "+1234567890",
				Name:  "Test User",
			},
			wantErr: false,
		},
		{
			name: "Valid device token",
			recipient: domain.Recipient{
				DeviceToken: "fcm-token-123",
			},
			wantErr: false,
		},
		{
			name: "Valid webhook URL",
			recipient: domain.Recipient{
				WebhookURL: "https://example.com/hook",
			},
			wantErr: false,
		},
		{
			name: "Valid Slack user",
			recipient: domain.Recipient{
				SlackUserID: "U1234567890",
			},
			wantErr: false,
		},
		{
			name: "Valid user ID",
			recipient: domain.Recipient{
				UserID: "user-123",
			},
			wantErr: false,
		},
		{
			name:      "Empty recipient",
			recipient: domain.Recipient{},
			wantErr:   true,
		},
		{
			name: "Invalid email",
			recipient: domain.Recipient{
				Email: "invalid",
			},
			wantErr: true,
		},
		{
			name: "Invalid phone",
			recipient: domain.Recipient{
				Phone: "123",
			},
			wantErr: true,
		},
		{
			name: "Invalid webhook URL",
			recipient: domain.Recipient{
				WebhookURL: "not-a-url",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.recipient.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Recipient.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRecipient_IsEmail(t *testing.T) {
	tests := []struct {
		name      string
		recipient domain.Recipient
		want      bool
	}{
		{
			name: "Has email",
			recipient: domain.Recipient{
				Email: "user@example.com",
			},
			want: true,
		},
		{
			name: "No email",
			recipient: domain.Recipient{
				Phone: "+1234567890",
			},
			want: false,
		},
		{
			name: "Has both",
			recipient: domain.Recipient{
				Email: "user@example.com",
				Phone: "+1234567890",
			},
			want: true,
		},
		{
			name:      "Empty recipient",
			recipient: domain.Recipient{},
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.recipient.IsEmail(); got != tt.want {
				t.Errorf("Recipient.IsEmail() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRecipient_IsPhone(t *testing.T) {
	tests := []struct {
		name      string
		recipient domain.Recipient
		want      bool
	}{
		{
			name: "Has phone",
			recipient: domain.Recipient{
				Phone: "+1234567890",
			},
			want: true,
		},
		{
			name: "No phone",
			recipient: domain.Recipient{
				Email: "user@example.com",
			},
			want: false,
		},
		{
			name: "Has both",
			recipient: domain.Recipient{
				Email: "user@example.com",
				Phone: "+1234567890",
			},
			want: true,
		},
		{
			name:      "Empty recipient",
			recipient: domain.Recipient{},
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.recipient.IsPhone(); got != tt.want {
				t.Errorf("Recipient.IsPhone() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRecipient_GetIdentifier(t *testing.T) {
	tests := []struct {
		name      string
		recipient domain.Recipient
		want      string
	}{
		{
			name: "Email priority",
			recipient: domain.Recipient{
				Email: "user@example.com",
				Phone: "+1234567890",
			},
			want: "user@example.com",
		},
		{
			name: "Phone when no email",
			recipient: domain.Recipient{
				Phone: "+1234567890",
			},
			want: "+1234567890",
		},
		{
			name: "Device token when no email/phone",
			recipient: domain.Recipient{
				DeviceToken: "fcm-token-123",
			},
			want: "fcm-token-123",
		},
		{
			name: "User ID fallback",
			recipient: domain.Recipient{
				UserID: "user-123",
			},
			want: "user-123",
		},
		{
			name: "Slack user ID",
			recipient: domain.Recipient{
				SlackUserID: "U1234567890",
			},
			want: "U1234567890",
		},
		{
			name: "Webhook URL",
			recipient: domain.Recipient{
				WebhookURL: "https://example.com/hook",
			},
			want: "https://example.com/hook",
		},
		{
			name:      "Empty recipient",
			recipient: domain.Recipient{},
			want:      "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.recipient.GetIdentifier(); got != tt.want {
				t.Errorf("Recipient.GetIdentifier() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRecipient_String(t *testing.T) {
	tests := []struct {
		testName  string
		recipient domain.Recipient
		want      string
	}{
		{
			testName: "Email with name",
			recipient: domain.Recipient{
				Email: "user@example.com",
				Name:  "John Doe",
			},
			want: "John Doe <user@example.com>",
		},
		{
			testName: "Email without name",
			recipient: domain.Recipient{
				Email: "user@example.com",
			},
			want: "user@example.com",
		},
		{
			testName: "Phone with name",
			recipient: domain.Recipient{
				Phone: "+1234567890",
				Name:  "Jane Smith",
			},
			want: "Jane Smith <+1234567890>",
		},
		{
			testName: "Device token without name",
			recipient: domain.Recipient{
				DeviceToken: "fcm-token-123",
			},
			want: "fcm-token-123",
		},
		{
			testName: "Slack user with name",
			recipient: domain.Recipient{
				SlackUserID: "U1234567890",
				Name:        "Slack User",
			},
			want: "Slack User <U1234567890>",
		},
		{
			testName: "Webhook URL",
			recipient: domain.Recipient{
				WebhookURL: "https://example.com/hook",
			},
			want: "https://example.com/hook",
		},
		{
			testName:  "Empty recipient",
			recipient: domain.Recipient{},
			want:      "<empty>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			if got := tt.recipient.String(); got != tt.want {
				t.Errorf("Recipient.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && indexSubstring(s, substr) >= 0))
}

func indexSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
