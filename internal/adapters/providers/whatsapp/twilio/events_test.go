package twilio

import (
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestNewWhatsAppMessage(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		from         string
		wantErr      bool
		checkBody    bool
		expectedBody string
	}{
		{
			name: "simple text message",
			notification: &domain.Notification{
				Recipient: domain.Recipient{
					Phone: "+15005550006",
					Name:  "John Doe",
				},
				Subject: "",
				Body:    "Hello, World!",
			},
			from:         "+14155238886",
			wantErr:      false,
			checkBody:    true,
			expectedBody: "Hello, World!",
		},
		{
			name: "message with subject",
			notification: &domain.Notification{
				Recipient: domain.Recipient{
					Phone: "+15005550006",
					Name:  "John Doe",
				},
				Subject: "Order Confirmation",
				Body:    "Your order has been shipped!",
			},
			from:         "+14155238886",
			wantErr:      false,
			checkBody:    true,
			expectedBody: "*Order Confirmation*\n\nYour order has been shipped!",
		},
		{
			name: "high priority message",
			notification: &domain.Notification{
				Recipient: domain.Recipient{
					Phone: "+15005550006",
				},
				Body:     "System alert!",
				Priority: domain.PriorityHigh,
			},
			from:         "+14155238886",
			wantErr:      false,
			checkBody:    true,
			expectedBody: "System alert!\n\n🔴 High Priority",
		},
		{
			name: "message with template",
			notification: &domain.Notification{
				Recipient: domain.Recipient{
					Phone: "+15005550006",
				},
				Body: "This body is ignored when template is used",
				Metadata: map[string]string{
					"template_sid":   "HX1234567890abcdef1234567890ab",
					"template_var_1": "John",
					"template_var_2": "12345",
				},
			},
			from:    "+14155238886",
			wantErr: false,
		},
		{
			name: "message with media URLs",
			notification: &domain.Notification{
				Recipient: domain.Recipient{
					Phone: "+15005550006",
				},
				Body: "Check this out!",
				Metadata: map[string]string{
					"media_urls": "https://example.com/image.jpg,https://example.com/document.pdf",
				},
			},
			from:    "+14155238886",
			wantErr: false,
		},
		{
			name:         "nil notification",
			notification: nil,
			from:         "+14155238886",
			wantErr:      true,
		},
		{
			name: "invalid recipient phone",
			notification: &domain.Notification{
				Recipient: domain.Recipient{
					Phone: "invalid",
				},
				Body: "Test",
			},
			from:    "+14155238886",
			wantErr: true,
		},
		{
			name: "invalid from phone",
			notification: &domain.Notification{
				Recipient: domain.Recipient{
					Phone: "+15005550006",
				},
				Body: "Test",
			},
			from:    "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := NewWhatsAppMessage(tt.notification, tt.from)

			if (err != nil) != tt.wantErr {
				t.Errorf("NewWhatsAppMessage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if msg == nil {
				t.Fatal("expected message to be created")
			}

			if tt.checkBody && msg.Body != tt.expectedBody {
				t.Errorf("NewWhatsAppMessage() Body = %q, want %q", msg.Body, tt.expectedBody)
			}

			// Check template
			if tt.notification.Metadata != nil {
				if templateSid, ok := tt.notification.Metadata["template_sid"]; ok {
					if msg.ContentSid != templateSid {
						t.Errorf("ContentSid = %q, want %q", msg.ContentSid, templateSid)
					}
				}
			}

			// Check media URLs
			if tt.notification.Metadata != nil {
				if mediaURLs, ok := tt.notification.Metadata["media_urls"]; ok && mediaURLs != "" {
					if len(msg.MediaURL) == 0 {
						t.Error("expected MediaURL to be set")
					}
				}
			}
		})
	}
}

func TestNewWhatsAppTemplateMessage(t *testing.T) {
	notification := &domain.Notification{
		Recipient: domain.Recipient{
			Phone: "+15005550006",
			Name:  "John Doe",
		},
		Metadata: map[string]string{
			"template_var_1": "John",
			"template_var_2": "12345",
		},
	}

	msg, err := NewWhatsAppTemplateMessage(notification, "+14155238886", "HX1234567890abcdef1234567890ab")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if msg.ContentSid != "HX1234567890abcdef1234567890ab" {
		t.Errorf("ContentSid = %q, want %q", msg.ContentSid, "HX1234567890abcdef1234567890ab")
	}

	if len(msg.ContentVariables) != 2 {
		t.Errorf("expected 2 content variables, got %d", len(msg.ContentVariables))
	}

	if msg.ContentVariables["1"] != "John" {
		t.Errorf("ContentVariables[1] = %q, want %q", msg.ContentVariables["1"], "John")
	}
}

func TestBuildMessageBody(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		want         string
	}{
		{
			name: "body only",
			notification: &domain.Notification{
				Body: "Simple message",
			},
			want: "Simple message",
		},
		{
			name: "with subject",
			notification: &domain.Notification{
				Subject: "Important",
				Body:    "This is important",
			},
			want: "*Important*\n\nThis is important",
		},
		{
			name: "high priority",
			notification: &domain.Notification{
				Body:     "Alert!",
				Priority: domain.PriorityHigh,
			},
			want: "Alert!\n\n🔴 High Priority",
		},
		{
			name: "complete message",
			notification: &domain.Notification{
				Subject:  "System Alert",
				Body:     "Database backup completed",
				Priority: domain.PriorityHigh,
			},
			want: "*System Alert*\n\nDatabase backup completed\n\n🔴 High Priority",
		},
		{
			name: "medium priority (no indicator)",
			notification: &domain.Notification{
				Body:     "Regular message",
				Priority: domain.PriorityMedium,
			},
			want: "Regular message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildMessageBody(tt.notification)
			if got != tt.want {
				t.Errorf("BuildMessageBody() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractTemplateVariables(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]string
		want     map[string]string
	}{
		{
			name: "extract numbered variables",
			metadata: map[string]string{
				"template_var_1": "John",
				"template_var_2": "12345",
				"other_key":      "ignored",
			},
			want: map[string]string{
				"1": "John",
				"2": "12345",
			},
		},
		{
			name: "extract named variables",
			metadata: map[string]string{
				"template_var_name":  "John Doe",
				"template_var_order": "ORD-12345",
			},
			want: map[string]string{
				"name":  "John Doe",
				"order": "ORD-12345",
			},
		},
		{
			name: "no template variables",
			metadata: map[string]string{
				"other_key": "value",
			},
			want: nil,
		},
		{
			name:     "nil metadata",
			metadata: nil,
			want:     nil,
		},
		{
			name:     "empty metadata",
			metadata: map[string]string{},
			want:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractTemplateVariables(tt.metadata)

			if tt.want == nil {
				if got != nil {
					t.Errorf("ExtractTemplateVariables() = %v, want nil", got)
				}
				return
			}

			if len(got) != len(tt.want) {
				t.Errorf("ExtractTemplateVariables() length = %d, want %d", len(got), len(tt.want))
				return
			}

			for key, value := range tt.want {
				if got[key] != value {
					t.Errorf("ExtractTemplateVariables()[%s] = %q, want %q", key, got[key], value)
				}
			}
		})
	}
}

func TestParseContentVariables(t *testing.T) {
	tests := []struct {
		name    string
		jsonStr string
		want    map[string]string
		wantErr bool
	}{
		{
			name:    "valid JSON",
			jsonStr: `{"1":"John","2":"12345"}`,
			want: map[string]string{
				"1": "John",
				"2": "12345",
			},
			wantErr: false,
		},
		{
			name:    "empty string",
			jsonStr: "",
			want:    nil,
			wantErr: false,
		},
		{
			name:    "invalid JSON",
			jsonStr: `{"1":"John",`,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty object",
			jsonStr: `{}`,
			want:    map[string]string{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseContentVariables(tt.jsonStr)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseContentVariables() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if tt.want == nil {
				if got != nil {
					t.Errorf("ParseContentVariables() = %v, want nil", got)
				}
				return
			}

			if len(got) != len(tt.want) {
				t.Errorf("ParseContentVariables() length = %d, want %d", len(got), len(tt.want))
				return
			}

			for key, value := range tt.want {
				if got[key] != value {
					t.Errorf("ParseContentVariables()[%s] = %q, want %q", key, got[key], value)
				}
			}
		})
	}
}
