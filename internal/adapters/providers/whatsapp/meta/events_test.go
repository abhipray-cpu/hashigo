package meta

import (
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWhatsAppMessage(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		from         string
		expected     *WhatsAppMessage
		wantError    bool
		errorMsg     string
	}{
		{
			name: "text message",
			notification: &domain.Notification{
				Recipient: domain.Recipient{Phone: "+1234567890"},
				Body:      "Hello World",
			},
			from: "+1555123456",
			expected: &WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeText,
				Text: &TextMessage{Body: "Hello World"},
			},
			wantError: false,
		},
		{
			name: "message with subject",
			notification: &domain.Notification{
				Recipient: domain.Recipient{Phone: "+1234567890"},
				Subject:   "Important",
				Body:      "This is important",
			},
			from: "+1555123456",
			expected: &WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeText,
				Text: &TextMessage{Body: "*Important*\n\nThis is important"},
			},
			wantError: false,
		},
		{
			name: "high priority message",
			notification: &domain.Notification{
				Recipient: domain.Recipient{Phone: "+1234567890"},
				Body:      "Urgent message",
				Priority:  domain.PriorityHigh,
			},
			from: "+1555123456",
			expected: &WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeText,
				Text: &TextMessage{Body: "Urgent message\n\n🔴 High Priority"},
			},
			wantError: false,
		},
		{
			name: "template message",
			notification: &domain.Notification{
				Recipient:  domain.Recipient{Phone: "+1234567890"},
				TemplateID: "welcome_template",
				TemplateData: map[string]interface{}{
					"name":    "John",
					"company": "ACME Corp",
				},
			},
			from: "+1555123456",
			expected: &WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeTemplate,
				Template: &TemplateMessage{
					Name:     "welcome_template",
					Language: Language{Code: "en_US"},
					Components: []TemplateComponent{
						{
							Type: "body",
							Parameters: []TemplateParameter{
								{Type: "text", Text: "John"},
								{Type: "text", Text: "ACME Corp"},
							},
						},
					},
				},
			},
			wantError: false,
		},
		{
			name: "template message with metadata",
			notification: &domain.Notification{
				Recipient:  domain.Recipient{Phone: "+1234567890"},
				TemplateID: "otp_template",
				Metadata: map[string]string{
					"template_language": "es_ES",
					"template_var_1":    "123456",
				},
			},
			from: "+1555123456",
			expected: &WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeTemplate,
				Template: &TemplateMessage{
					Name:     "otp_template",
					Language: Language{Code: "es_ES"},
					Components: []TemplateComponent{
						{
							Type: "body",
							Parameters: []TemplateParameter{
								{Type: "text", Text: "123456"},
							},
						},
					},
				},
			},
			wantError: false,
		},
		{
			name:         "nil notification",
			notification: nil,
			from:         "+1555123456",
			expected:     nil,
			wantError:    true,
			errorMsg:     "notification is nil",
		},
		{
			name: "invalid recipient phone",
			notification: &domain.Notification{
				Recipient: domain.Recipient{Phone: "invalid"},
				Body:      "Hello",
			},
			from:      "+1555123456",
			expected:  nil,
			wantError: true,
			errorMsg:  "invalid recipient phone",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NewWhatsAppMessage(tt.notification, tt.from)
			if tt.wantError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.To, result.To)
				assert.Equal(t, tt.expected.Type, result.Type)

				if tt.expected.Text != nil {
					assert.NotNil(t, result.Text)
					assert.Equal(t, tt.expected.Text.Body, result.Text.Body)
				}

				if tt.expected.Template != nil {
					assert.NotNil(t, result.Template)
					assert.Equal(t, tt.expected.Template.Name, result.Template.Name)
					assert.Equal(t, tt.expected.Template.Language.Code, result.Template.Language.Code)
					if len(tt.expected.Template.Components) > 0 {
						assert.Len(t, result.Template.Components, len(tt.expected.Template.Components))
						for i, comp := range tt.expected.Template.Components {
							assert.Equal(t, comp.Type, result.Template.Components[i].Type)
							assert.Len(t, result.Template.Components[i].Parameters, len(comp.Parameters))
						}
					}
				}
			}
		})
	}
}

func TestBuildMessageBody(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		expected     string
	}{
		{
			name: "simple body",
			notification: &domain.Notification{
				Body: "Hello World",
			},
			expected: "Hello World",
		},
		{
			name: "with subject",
			notification: &domain.Notification{
				Subject: "Important",
				Body:    "Check this out",
			},
			expected: "*Important*\n\nCheck this out",
		},
		{
			name: "high priority",
			notification: &domain.Notification{
				Body:     "Urgent!",
				Priority: domain.PriorityHigh,
			},
			expected: "Urgent!\n\n🔴 High Priority",
		},
		{
			name: "subject and high priority",
			notification: &domain.Notification{
				Subject:  "Alert",
				Body:     "System down",
				Priority: domain.PriorityHigh,
			},
			expected: "*Alert*\n\nSystem down\n\n🔴 High Priority",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildMessageBody(tt.notification)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestExtractTemplateVariables(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]string
		expected map[string]string
	}{
		{
			name: "no template variables",
			metadata: map[string]string{
				"other_key": "value",
			},
			expected: nil,
		},
		{
			name: "single template variable",
			metadata: map[string]string{
				"template_var_1": "John",
			},
			expected: map[string]string{
				"1": "John",
			},
		},
		{
			name: "multiple template variables",
			metadata: map[string]string{
				"template_var_1": "John",
				"template_var_2": "Doe",
				"template_var_3": "123",
			},
			expected: map[string]string{
				"1": "John",
				"2": "Doe",
				"3": "123",
			},
		},
		{
			name: "mixed metadata",
			metadata: map[string]string{
				"other_key":      "value",
				"template_var_1": "John",
				"another_key":    "value2",
				"template_var_2": "Doe",
			},
			expected: map[string]string{
				"1": "John",
				"2": "Doe",
			},
		},
		{
			name:     "nil metadata",
			metadata: nil,
			expected: nil,
		},
		{
			name:     "empty metadata",
			metadata: map[string]string{},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractTemplateVariables(tt.metadata)
			assert.Equal(t, tt.expected, result)
		})
	}
}
