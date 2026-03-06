package telebot

import (
	"strings"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestBuildMessageText(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		wantContains []string
	}{
		{
			name: "high priority notification",
			notification: &domain.Notification{
				Subject:  "System Alert",
				Body:     "Critical issue detected",
				Priority: domain.PriorityHigh,
			},
			wantContains: []string{"URGENT", "System Alert", "Critical issue detected"},
		},
		{
			name: "low priority notification",
			notification: &domain.Notification{
				Subject:  "Info",
				Body:     "Regular update",
				Priority: domain.PriorityLow,
			},
			wantContains: []string{"Info", "Regular update", "Low Priority"},
		},
		{
			name: "notification with metadata",
			notification: &domain.Notification{
				Subject:  "Update",
				Body:     "System updated",
				Priority: domain.PriorityMedium,
				Metadata: map[string]string{
					"version": "1.0.0",
					"server":  "prod-01",
				},
			},
			wantContains: []string{"Update", "System updated", "version", "1.0.0", "server", "prod-01"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildMessageText(tt.notification)
			for _, want := range tt.wantContains {
				if !strings.Contains(result, want) {
					t.Errorf("BuildMessageText() should contain %q, got: %s", want, result)
				}
			}
		})
	}
}

func TestParseCallbackData(t *testing.T) {
	tests := []struct {
		name          string
		data          string
		wantAction    string
		wantNotifID   string
		wantErr       bool
	}{
		{
			name:        "valid ack callback",
			data:        "ack_notif123",
			wantAction:  "ack",
			wantNotifID: "notif123",
			wantErr:     false,
		},
		{
			name:        "valid dismiss callback",
			data:        "dismiss_notif456",
			wantAction:  "dismiss",
			wantNotifID: "notif456",
			wantErr:     false,
		},
		{
			name:    "invalid format",
			data:    "invaliddata",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action, notifID, err := ParseCallbackData(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseCallbackData() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if action != tt.wantAction {
					t.Errorf("action = %s, want %s", action, tt.wantAction)
				}
				if notifID != tt.wantNotifID {
					t.Errorf("notifID = %s, want %s", notifID, tt.wantNotifID)
				}
			}
		})
	}
}

func TestFormatCallbackData(t *testing.T) {
	tests := []struct {
		name           string
		action         string
		notificationID string
		want           string
	}{
		{
			name:           "ack action",
			action:         "ack",
			notificationID: "notif123",
			want:           "ack_notif123",
		},
		{
			name:           "dismiss action",
			action:         "dismiss",
			notificationID: "notif456",
			want:           "dismiss_notif456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatCallbackData(tt.action, tt.notificationID); got != tt.want {
				t.Errorf("FormatCallbackData() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseChatID(t *testing.T) {
	tests := []struct {
		name       string
		identifier string
		want       string
		wantErr    bool
	}{
		{
			name:       "numeric ID",
			identifier: "123456789",
			want:       "123456789",
			wantErr:    false,
		},
		{
			name:       "username with @",
			identifier: "@testuser",
			want:       "@testuser",
			wantErr:    false,
		},
		{
			name:       "empty identifier",
			identifier: "",
			want:       "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseChatID(tt.identifier)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseChatID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseChatID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCreateReplyMarkup(t *testing.T) {
	notification := &domain.Notification{
		ID:       "test123",
		Priority: domain.PriorityHigh,
	}

	markup := CreateReplyMarkup(notification)

	if markup == nil {
		t.Fatal("CreateReplyMarkup() returned nil")
	}

	if len(markup.InlineKeyboard) < 2 {
		t.Errorf("Expected at least 2 rows for high priority, got %d", len(markup.InlineKeyboard))
	}

	// Check first row has Acknowledge and Details buttons
	if len(markup.InlineKeyboard[0]) < 2 {
		t.Error("First row should have at least 2 buttons")
	}

	// Verify callback data contains notification ID
	for _, row := range markup.InlineKeyboard {
		for _, button := range row {
			if !strings.Contains(button.CallbackData, "test123") {
				t.Errorf("Button callback should contain notification ID, got: %s", button.CallbackData)
			}
		}
	}
}
