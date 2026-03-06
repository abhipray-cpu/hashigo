package twilio

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestNewProvider(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: false,
		},
		{
			name:    "nil config",
			config:  nil,
			wantErr: true,
		},
		{
			name: "invalid config",
			config: &Config{
				AccountSID: "",
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewProvider() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && provider == nil {
				t.Error("NewProvider() returned nil provider")
			}
		})
	}
}

func TestProvider_Name(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	provider, _ := NewProvider(config)
	if provider.Name() != "twilio-voice" {
		t.Errorf("Name() = %v, want twilio-voice", provider.Name())
	}
}

func TestProvider_Support(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	provider, _ := NewProvider(config)

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{
			name:    "supports voice",
			channel: domain.ChannelVoice,
			want:    true,
		},
		{
			name:    "does not support email",
			channel: domain.ChannelEmail,
			want:    false,
		},
		{
			name:    "does not support sms",
			channel: domain.ChannelSMS,
			want:    false,
		},
		{
			name:    "does not support push",
			channel: domain.ChannelPush,
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := provider.Support(tt.channel); got != tt.want {
				t.Errorf("Support(%v) = %v, want %v", tt.channel, got, tt.want)
			}
		})
	}
}

func TestProvider_HealthCheck(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	provider, _ := NewProvider(config)

	err := provider.HealthCheck(context.Background())
	if err != nil {
		t.Errorf("HealthCheck() error = %v, want nil", err)
	}
}

func TestProvider_Send_Success(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	callResp := &CallResponse{
		Sid:    "CA123456",
		Status: CallStatusQueued,
	}

	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(201, callResp),
		},
		errors: []error{nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider := NewProviderWithClient(config, client, "twilio-voice-test")

	notification := &domain.Notification{
		Channel: domain.ChannelVoice,
		Recipient: domain.Recipient{
			Phone: "+0987654321",
		},
		Body:     "Hello, this is a test call",
		Metadata: make(map[string]string),
	}

	err := provider.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	// Check metadata was set
	if callSid, ok := notification.Metadata["twilio_call_sid"]; !ok || callSid != "CA123456" {
		t.Errorf("Expected twilio_call_sid = CA123456, got %v", callSid)
	}

	if status, ok := notification.Metadata["twilio_status"]; !ok || status != "queued" {
		t.Errorf("Expected twilio_status = queued, got %v", status)
	}
}

func TestProvider_Send_ValidationErrors(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	mockHTTP := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider := NewProviderWithClient(config, client, "twilio-voice-test")

	tests := []struct {
		name         string
		notification *domain.Notification
		wantErrType  string
	}{
		{
			name:         "nil notification",
			notification: nil,
			wantErrType:  "validation",
		},
		{
			name: "wrong channel",
			notification: &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Phone: "+0987654321",
				},
				Body: "Test",
			},
			wantErrType: "validation",
		},
		{
			name: "empty phone",
			notification: &domain.Notification{
				Channel: domain.ChannelVoice,
				Recipient: domain.Recipient{
					Phone: "",
				},
				Body: "Test",
			},
			wantErrType: "validation",
		},
		{
			name: "empty body",
			notification: &domain.Notification{
				Channel: domain.ChannelVoice,
				Recipient: domain.Recipient{
					Phone: "+0987654321",
				},
				Body: "",
			},
			wantErrType: "validation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := provider.Send(context.Background(), tt.notification)
			if err == nil {
				t.Fatal("Send() expected error, got nil")
			}

			if _, ok := err.(*domain.ValidationError); !ok && tt.wantErrType == "validation" {
				t.Errorf("Send() error type = %T, want *domain.ValidationError", err)
			}
		})
	}
}

func TestProvider_Send_RetryableError(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
		MaxRetries: 0, // No retries to speed up test
	}

	// Return a transient error (429 rate limit)
	errResp := &ErrorResponse{
		Code:    20003,
		Message: "Rate limit exceeded",
		Status:  429,
	}

	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(429, errResp),
		},
		errors: []error{nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider := NewProviderWithClient(config, client, "twilio-voice-test")

	notification := &domain.Notification{
		Channel: domain.ChannelVoice,
		Recipient: domain.Recipient{
			Phone: "+0987654321",
		},
		Body: "Test",
	}

	err := provider.Send(context.Background(), notification)
	if err == nil {
		t.Fatal("Send() expected error, got nil")
	}

	// When MaxRetries is 0, the error is wrapped in RetryableError then returned as max retries exceeded
	// So we check for either RetryableError or ProviderError (both are acceptable)
	_, isRetryable := err.(*domain.RetryableError)
	_, isProvider := err.(*domain.ProviderError)
	if !isRetryable && !isProvider {
		t.Errorf("Send() error type = %T, want *domain.RetryableError or *domain.ProviderError", err)
	}
}

func TestProvider_Send_ProviderError(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
		MaxRetries: 0,
	}

	// Return a non-transient error (401 auth error)
	errResp := &ErrorResponse{
		Code:    20003,
		Message: "Authentication failed",
		Status:  401,
	}

	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(401, errResp),
		},
		errors: []error{nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider := NewProviderWithClient(config, client, "twilio-voice-test")

	notification := &domain.Notification{
		Channel: domain.ChannelVoice,
		Recipient: domain.Recipient{
			Phone: "+0987654321",
		},
		Body: "Test",
	}

	err := provider.Send(context.Background(), notification)
	if err == nil {
		t.Fatal("Send() expected error, got nil")
	}

	if _, ok := err.(*domain.ProviderError); !ok {
		t.Errorf("Send() error type = %T, want *domain.ProviderError", err)
	}
}
