package twilio

import (
	"testing"
)

func TestValidateE164(t *testing.T) {
	tests := []struct {
		name    string
		phone   string
		wantErr bool
	}{
		{
			name:    "valid US number",
			phone:   "+15005550006",
			wantErr: false,
		},
		{
			name:    "valid UK number",
			phone:   "+442071838750",
			wantErr: false,
		},
		{
			name:    "valid India number",
			phone:   "+919876543210",
			wantErr: false,
		},
		{
			name:    "missing plus sign",
			phone:   "15005550006",
			wantErr: true,
		},
		{
			name:    "too short",
			phone:   "+1234",
			wantErr: true,
		},
		{
			name:    "too long",
			phone:   "+1234567890123456",
			wantErr: true,
		},
		{
			name:    "contains letters",
			phone:   "+1500555abc6",
			wantErr: true,
		},
		{
			name:    "starts with zero after plus",
			phone:   "+01234567890",
			wantErr: true,
		},
		{
			name:    "empty string",
			phone:   "",
			wantErr: true,
		},
		{
			name:    "just plus sign",
			phone:   "+",
			wantErr: true,
		},
		{
			name:    "with spaces (should be stripped and pass)",
			phone:   "+1 500 555 0006",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateE164(tt.phone)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateE164() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFormatWhatsAppPhone(t *testing.T) {
	tests := []struct {
		name    string
		phone   string
		want    string
		wantErr bool
	}{
		{
			name:    "valid with plus",
			phone:   "+15005550006",
			want:    "whatsapp:+15005550006",
			wantErr: false,
		},
		{
			name:    "valid without plus",
			phone:   "15005550006",
			want:    "whatsapp:+15005550006",
			wantErr: false,
		},
		{
			name:    "already formatted",
			phone:   "whatsapp:+15005550006",
			want:    "whatsapp:+15005550006",
			wantErr: false,
		},
		{
			name:    "with spaces",
			phone:   " +15005550006 ",
			want:    "whatsapp:+15005550006",
			wantErr: false,
		},
		{
			name:    "UK number",
			phone:   "+442071838750",
			want:    "whatsapp:+442071838750",
			wantErr: false,
		},
		{
			name:    "invalid - too short",
			phone:   "+123",
			want:    "",
			wantErr: true,
		},
		{
			name:    "invalid - contains letters",
			phone:   "+1500555abc6",
			want:    "",
			wantErr: true,
		},
		{
			name:    "empty string",
			phone:   "",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FormatWhatsAppPhone(tt.phone)
			if (err != nil) != tt.wantErr {
				t.Errorf("FormatWhatsAppPhone() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("FormatWhatsAppPhone() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWhatsAppMessage_Validate(t *testing.T) {
	tests := []struct {
		name    string
		msg     *WhatsAppMessage
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid message with body",
			msg: &WhatsAppMessage{
				From: "whatsapp:+14155238886",
				To:   "whatsapp:+15005550006",
				Body: "Test message",
			},
			wantErr: false,
		},
		{
			name: "valid message with template",
			msg: &WhatsAppMessage{
				From:       "whatsapp:+14155238886",
				To:         "whatsapp:+15005550006",
				ContentSid: "HX1234567890abcdef1234567890ab",
			},
			wantErr: false,
		},
		{
			name: "missing from",
			msg: &WhatsAppMessage{
				To:   "whatsapp:+15005550006",
				Body: "Test message",
			},
			wantErr: true,
			errMsg:  "from is required",
		},
		{
			name: "missing to",
			msg: &WhatsAppMessage{
				From: "whatsapp:+14155238886",
				Body: "Test message",
			},
			wantErr: true,
			errMsg:  "to is required",
		},
		{
			name: "missing body and contentSid",
			msg: &WhatsAppMessage{
				From: "whatsapp:+14155238886",
				To:   "whatsapp:+15005550006",
			},
			wantErr: true,
			errMsg:  "either body or content_sid is required",
		},
		{
			name: "from without whatsapp prefix",
			msg: &WhatsAppMessage{
				From: "+14155238886",
				To:   "whatsapp:+15005550006",
				Body: "Test message",
			},
			wantErr: true,
			errMsg:  "from must start with 'whatsapp:'",
		},
		{
			name: "to without whatsapp prefix",
			msg: &WhatsAppMessage{
				From: "whatsapp:+14155238886",
				To:   "+15005550006",
				Body: "Test message",
			},
			wantErr: true,
			errMsg:  "to must start with 'whatsapp:'",
		},
		{
			name: "invalid from phone number",
			msg: &WhatsAppMessage{
				From: "whatsapp:+123",
				To:   "whatsapp:+15005550006",
				Body: "Test message",
			},
			wantErr: true,
			errMsg:  "invalid from phone",
		},
		{
			name: "invalid to phone number",
			msg: &WhatsAppMessage{
				From: "whatsapp:+14155238886",
				To:   "whatsapp:invalid",
				Body: "Test message",
			},
			wantErr: true,
			errMsg:  "invalid to phone",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" && err != nil {
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestWhatsAppResponse_IsSuccess(t *testing.T) {
	tests := []struct {
		name string
		resp *WhatsAppResponse
		want bool
	}{
		{
			name: "success response",
			resp: &WhatsAppResponse{
				Sid:       "SM1234567890abcdef1234567890abcd",
				Status:    "queued",
				ErrorCode: nil,
			},
			want: true,
		},
		{
			name: "response with error code",
			resp: &WhatsAppResponse{
				Sid:          "SM1234567890abcdef1234567890abcd",
				Status:       "failed",
				ErrorCode:    intPtr(21211),
				ErrorMessage: "Invalid 'To' Phone Number",
			},
			want: false,
		},
		{
			name: "response without sid",
			resp: &WhatsAppResponse{
				Sid:       "",
				Status:    "queued",
				ErrorCode: nil,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.resp.IsSuccess(); got != tt.want {
				t.Errorf("IsSuccess() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTwilioError_Error(t *testing.T) {
	err := &TwilioError{
		Code:     21211,
		Message:  "Invalid 'To' Phone Number",
		Status:   400,
		MoreInfo: "https://www.twilio.com/docs/errors/21211",
	}

	expected := "twilio error 21211: Invalid 'To' Phone Number"
	if err.Error() != expected {
		t.Errorf("Error() = %v, want %v", err.Error(), expected)
	}
}

// Helper functions
func intPtr(i int) *int {
	return &i
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && anyIndexOf(s, substr) >= 0)
}

func anyIndexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
