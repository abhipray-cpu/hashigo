package vonage

import (
	"context"
	"net/http"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// TestNewProvider tests provider creation
func TestNewProvider(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		shouldErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				APIKey:     "12345678",
				APISecret:  "abcdef1234567890abcdef1234567890",
				FromNumber: "+1234567890",
			},
			shouldErr: false,
		},
		{
			name:      "nil config",
			config:    nil,
			shouldErr: true,
		},
		{
			name: "invalid config",
			config: &Config{
				APIKey:     "key",
				APISecret:  "secret",
				FromNumber: "invalid",
			},
			shouldErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.config)
			if (err != nil) != tt.shouldErr {
				t.Errorf("NewProvider() error = %v, shouldErr %v", err, tt.shouldErr)
			}
			if !tt.shouldErr && provider == nil {
				t.Errorf("NewProvider() returned nil provider")
			}
		})
	}
}

// TestProvider_Name tests the Name method
func TestProvider_Name(t *testing.T) {
	mockHTTP := &mockHTTPClient{}
	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider, _ := NewProviderWithClient(config, client)

	if provider.Name() != "vonage-voice" {
		t.Errorf("Name() = %q, want vonage-voice", provider.Name())
	}
}

// TestProvider_Support tests the Support method
func TestProvider_Support(t *testing.T) {
	mockHTTP := &mockHTTPClient{}
	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider, _ := NewProviderWithClient(config, client)

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{"voice channel supported", domain.ChannelVoice, true},
		{"email not supported", domain.ChannelEmail, false},
		{"SMS not supported", domain.ChannelSMS, false},
		{"push not supported", domain.ChannelPush, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := provider.Support(tt.channel); got != tt.want {
				t.Errorf("Support(%v) = %v, want %v", tt.channel, got, tt.want)
			}
		})
	}
}

// TestProvider_HealthCheck tests the HealthCheck method
func TestProvider_HealthCheck(t *testing.T) {
	mockHTTP := &mockHTTPClient{}
	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider, _ := NewProviderWithClient(config, client)

	ctx := context.Background()
	err := provider.HealthCheck(ctx)
	if err != nil {
		t.Errorf("HealthCheck() unexpected error: %v", err)
	}
}

// TestProvider_Send_Success tests successful notification send
func TestProvider_Send_Success(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(201, &CallResponse{
				RequestUUID: "call-uuid-123",
				Status:      "0",
			}),
		},
	}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider, _ := NewProviderWithClient(config, client)

	notification := &domain.Notification{
		Channel: domain.ChannelVoice,
		Recipient: domain.Recipient{
			Phone: "+19876543210",
		},
		Body:     "Hello world",
		Metadata: make(map[string]string),
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err != nil {
		t.Errorf("Send() unexpected error: %v", err)
	}

	if notification.Metadata["call_id"] != "call-uuid-123" {
		t.Errorf("Send() call_id = %q, want call-uuid-123", notification.Metadata["call_id"])
	}
}

// TestProvider_Send_ValidationErrors tests validation errors
func TestProvider_Send_ValidationErrors(t *testing.T) {
	mockHTTP := &mockHTTPClient{}
	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider, _ := NewProviderWithClient(config, client)

	tests := []struct {
		name         string
		notification *domain.Notification
	}{
		{"nil notification", nil},
		{"wrong channel", &domain.Notification{Channel: domain.ChannelEmail}},
		{"empty phone", &domain.Notification{
			Channel:   domain.ChannelVoice,
			Recipient: domain.Recipient{Phone: ""},
			Body:      "Hello",
		}},
		{"empty body", &domain.Notification{
			Channel:   domain.ChannelVoice,
			Recipient: domain.Recipient{Phone: "+19876543210"},
			Body:      "",
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			err := provider.Send(ctx, tt.notification)
			if err == nil {
				t.Errorf("Send() expected error for %s", tt.name)
			}
		})
	}
}

// TestProvider_Send_RetryableError tests transient error handling
func TestProvider_Send_RetryableError(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(429, &ErrorResponse{
				Code:  429,
				Title: "Too Many Requests",
			}),
			newMockResponse(429, &ErrorResponse{
				Code:  429,
				Title: "Too Many Requests",
			}),
			newMockResponse(429, &ErrorResponse{
				Code:  429,
				Title: "Too Many Requests",
			}),
			newMockResponse(429, &ErrorResponse{
				Code:  429,
				Title: "Too Many Requests",
			}),
		},
	}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
		MaxRetries: 3,
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider, _ := NewProviderWithClient(config, client)

	notification := &domain.Notification{
		Channel:   domain.ChannelVoice,
		Recipient: domain.Recipient{Phone: "+19876543210"},
		Body:      "Hello",
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err == nil {
		t.Errorf("Send() expected retryable error")
	}

	if _, ok := err.(*domain.RetryableError); !ok {
		t.Errorf("Send() error type = %T, want RetryableError", err)
	}
}

// TestProvider_Send_ProviderError tests permanent error handling
func TestProvider_Send_ProviderError(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(401, &ErrorResponse{
				Code:  401,
				Title: "Unauthorized",
			}),
		},
	}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)
	provider, _ := NewProviderWithClient(config, client)

	notification := &domain.Notification{
		Channel:   domain.ChannelVoice,
		Recipient: domain.Recipient{Phone: "+19876543210"},
		Body:      "Hello",
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err == nil {
		t.Errorf("Send() expected provider error")
	}

	if _, ok := err.(*domain.ProviderError); !ok {
		t.Errorf("Send() error type = %T, want ProviderError", err)
	}
}
