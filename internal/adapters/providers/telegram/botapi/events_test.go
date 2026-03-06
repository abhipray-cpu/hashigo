package botapi

import (
	"strings"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestBuildMessageText(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		want         []string
	}{
		{
			name: "high priority",
			notification: &domain.Notification{
				Subject:  "Alert",
				Body:     "Critical issue",
				Priority: domain.PriorityHigh,
			},
			want: []string{"Alert", "Critical issue", "High Priority"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildMessageText(tt.notification)
			for _, wantStr := range tt.want {
				if !strings.Contains(result, wantStr) {
					t.Errorf("BuildMessageText() = %v, should contain %v", result, wantStr)
				}
			}
		})
	}
}

func TestParseChatID(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "numeric ID",
			input: "123456789",
			want:  "123456789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseChatID(tt.input)
			if err != nil {
				t.Errorf("ParseChatID() error = %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("ParseChatID() = %v, want %v", got, tt.want)
			}
		})
	}
}
