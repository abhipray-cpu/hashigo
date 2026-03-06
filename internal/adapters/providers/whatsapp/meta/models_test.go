package meta

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhatsAppMessage_Validate(t *testing.T) {
	tests := []struct {
		name      string
		message   WhatsAppMessage
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid message with text",
			message: WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeText,
				Text: &TextMessage{Body: "Hello World"},
			},
			wantError: false,
		},
		{
			name: "valid message with template",
			message: WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeTemplate,
				Template: &TemplateMessage{
					Name:     "hello_world",
					Language: Language{Code: "en_US"},
				},
			},
			wantError: false,
		},
		{
			name: "missing recipient",
			message: WhatsAppMessage{
				Type: MessageTypeText,
				Text: &TextMessage{Body: "Hello"},
			},
			wantError: true,
			errorMsg:  "recipient is required",
		},
		{
			name: "invalid phone number",
			message: WhatsAppMessage{
				To:   "invalid",
				Type: MessageTypeText,
				Text: &TextMessage{Body: "Hello"},
			},
			wantError: true,
			errorMsg:  "invalid recipient phone",
		},
		{
			name: "missing message type",
			message: WhatsAppMessage{
				To: "+1234567890",
			},
			wantError: true,
			errorMsg:  "message type is required",
		},
		{
			name: "text message without text content",
			message: WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeText,
			},
			wantError: true,
			errorMsg:  "text content is required for text messages",
		},
		{
			name: "template message without template content",
			message: WhatsAppMessage{
				To:   "+1234567890",
				Type: MessageTypeTemplate,
			},
			wantError: true,
			errorMsg:  "template content is required for template messages",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()
			if tt.wantError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateE164(t *testing.T) {
	tests := []struct {
		name      string
		phone     string
		wantError bool
	}{
		{"valid US number", "+12345678901", false},
		{"valid international number", "+919876543210", false},
		{"too short", "+123", true},
		{"too long", "+1234567890123456", true},
		{"missing plus", "12345678901", true},
		{"with spaces", "+1 234 567 8901", true},
		{"with dashes", "+1-234-567-8901", true},
		{"empty string", "", true},
		{"non-numeric after plus", "+abc123456789", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateE164(tt.phone)
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestFormatWhatsAppPhone(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{"valid E164", "+12345678901", "+12345678901", false},
		{"with whatsapp prefix", "whatsapp:+12345678901", "+12345678901", false},
		{"invalid phone", "invalid", "", true},
		{"empty string", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := FormatWhatsAppPhone(tt.input)
			if tt.hasError {
				assert.Error(t, err)
				assert.Empty(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestWhatsAppResponse_IsSuccess(t *testing.T) {
	tests := []struct {
		name     string
		response WhatsAppResponse
		expected bool
	}{
		{
			name: "success response",
			response: WhatsAppResponse{
				Messages: []MessageResponse{
					{ID: "msg123"},
				},
			},
			expected: true,
		},
		{
			name: "error response",
			response: WhatsAppResponse{
				Error: &WhatsAppError{
					Code:    100,
					Message: "Invalid parameter",
				},
			},
			expected: false,
		},
		{
			name:     "empty response",
			response: WhatsAppResponse{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.response.IsSuccess())
		})
	}
}

func TestTemplateMessage_Validate(t *testing.T) {
	tests := []struct {
		name      string
		template  TemplateMessage
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid template",
			template: TemplateMessage{
				Name:     "hello_world",
				Language: Language{Code: "en_US"},
			},
			wantError: false,
		},
		{
			name:      "missing name",
			template:  TemplateMessage{Language: Language{Code: "en_US"}},
			wantError: true,
			errorMsg:  "template name is required",
		},
		{
			name: "missing language code",
			template: TemplateMessage{
				Name:     "hello_world",
				Language: Language{},
			},
			wantError: true,
			errorMsg:  "language code is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.template.Validate()
			if tt.wantError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
