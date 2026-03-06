package smtp

import (
	"context"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config creates provider",
			config: &Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "password",
				From:     "noreply@example.com",
				UseTLS:   true,
			},
			wantErr: false,
		},
		{
			name:    "nil config returns error",
			config:  nil,
			wantErr: true,
		},
		{
			name: "invalid config returns error",
			config: &Config{
				Host: "smtp.gmail.com",
				Port: 0, // Invalid port
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewProvider() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("NewProvider() unexpected error: %v", err)
			}
			if provider == nil {
				t.Errorf("NewProvider() returned nil provider")
			}
		})
	}
}

func TestProvider_Name(t *testing.T) {
	config := &Config{
		Host:     "smtp.gmail.com",
		Port:     587,
		Username: "test@gmail.com",
		Password: "password",
		From:     "noreply@example.com",
		UseTLS:   true,
	}

	provider := New(config)
	name := provider.Name()

	expectedName := "smtp"
	if name != expectedName {
		t.Errorf("Name() = %q, want %q", name, expectedName)
	}
}

func TestProvider_Support(t *testing.T) {
	config := &Config{
		Host:     "smtp.gmail.com",
		Port:     587,
		Username: "test@gmail.com",
		Password: "password",
		From:     "noreply@example.com",
		UseTLS:   true,
	}

	provider := New(config)

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{
			name:    "supports Email channel",
			channel: domain.ChannelEmail,
			want:    true,
		},
		{
			name:    "does not support SMS channel",
			channel: domain.ChannelSMS,
			want:    false,
		},
		{
			name:    "does not support Push channel",
			channel: domain.ChannelPush,
			want:    false,
		},
		{
			name:    "does not support Voice channel",
			channel: domain.ChannelVoice,
			want:    false,
		},
		{
			name:    "does not support InApp channel",
			channel: domain.ChannelInApp,
			want:    false,
		},
		{
			name:    "does not support WhatsApp channel",
			channel: domain.ChannelWhatsApp,
			want:    false,
		},
		{
			name:    "does not support Telegram channel",
			channel: domain.ChannelTelegram,
			want:    false,
		},
		{
			name:    "does not support Slack channel",
			channel: domain.ChannelSlack,
			want:    false,
		},
		{
			name:    "does not support Teams channel",
			channel: domain.ChannelTeams,
			want:    false,
		},
		{
			name:    "does not support Discord channel",
			channel: domain.ChannelDiscord,
			want:    false,
		},
		{
			name:    "does not support Webhook channel",
			channel: domain.ChannelWebhook,
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := provider.Support(tt.channel)
			if got != tt.want {
				t.Errorf("Support(%v) = %v, want %v", tt.channel, got, tt.want)
			}
		})
	}
}

func TestProvider_Send_Validation(t *testing.T) {
	config := &Config{
		Host:     "smtp.gmail.com",
		Port:     587,
		Username: "test@gmail.com",
		Password: "password",
		From:     "noreply@example.com",
		UseTLS:   true,
	}

	provider := New(config)
	ctx := context.Background()

	tests := []struct {
		name         string
		notification *domain.Notification
		wantErr      bool
		errContains  string
	}{
		{
			name:         "nil notification",
			notification: nil,
			wantErr:      true,
			errContains:  "notification is nil",
		},
		{
			name: "missing recipient email",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "",
				},
			},
			wantErr:     true,
			errContains: "recipient email is required",
		},
		{
			name: "invalid recipient email",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "invalid-email",
				},
			},
			wantErr:     true,
			errContains: "invalid recipient email",
		},
		{
			name: "missing subject and body",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "",
				Body:    "",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
			},
			wantErr:     true,
			errContains: "subject or body is required",
		},
		{
			name: "wrong channel",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
			},
			wantErr:     true,
			errContains: "unsupported channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := provider.Send(ctx, tt.notification)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Send() expected error containing %q, got nil", tt.errContains)
					return
				}
				if tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("Send() error = %q, want error containing %q", err.Error(), tt.errContains)
				}
			} else {
				if err != nil {
					t.Errorf("Send() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestProvider_Send_AttachmentValidation(t *testing.T) {
	config := &Config{
		Host:              "smtp.gmail.com",
		Port:              587,
		Username:          "test@gmail.com",
		Password:          "password",
		From:              "noreply@example.com",
		UseTLS:            true,
		MaxAttachmentSize: 10 * 1024 * 1024, // 10MB
	}

	provider := New(config)
	ctx := context.Background()

	tests := []struct {
		name        string
		attachments []domain.Attachment
		wantErr     bool
		errContains string
	}{
		{
			name: "valid attachment",
			attachments: []domain.Attachment{
				{
					Filename:    "test.pdf",
					ContentType: "application/pdf",
					Data:        []byte("test data"),
					Size:        9,
				},
			},
			wantErr: false,
		},
		{
			name: "attachment exceeds size limit",
			attachments: []domain.Attachment{
				{
					Filename:    "large.pdf",
					ContentType: "application/pdf",
					Data:        make([]byte, 11*1024*1024), // 11MB
					Size:        11 * 1024 * 1024,
				},
			},
			wantErr:     true,
			errContains: "exceeds limit",
		},
		{
			name: "multiple attachments exceed total size",
			attachments: []domain.Attachment{
				{
					Filename:    "file1.pdf",
					ContentType: "application/pdf",
					Data:        make([]byte, 6*1024*1024), // 6MB
					Size:        6 * 1024 * 1024,
				},
				{
					Filename:    "file2.pdf",
					ContentType: "application/pdf",
					Data:        make([]byte, 5*1024*1024), // 5MB
					Size:        5 * 1024 * 1024,
				},
			},
			wantErr:     true,
			errContains: "exceeds limit",
		},
		{
			name: "inline attachment with content ID",
			attachments: []domain.Attachment{
				{
					Filename:    "image.png",
					ContentType: "image/png",
					Data:        []byte("image data"),
					Size:        10,
					ContentID:   "image1",
					Disposition: "inline",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notification := &domain.Notification{
				ID:      "test-123",
				Subject: "Test with attachments",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
				Attachments: tt.attachments,
			}

			err := provider.Send(ctx, notification)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Send() expected error containing %q, got nil", tt.errContains)
					return
				}
				if tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("Send() error = %q, want error containing %q", err.Error(), tt.errContains)
				}
			} else {
				// Note: Will fail because SMTP server is not available
				// This is validation test only - skip authentication and connection errors
				if err != nil && !contains(err.Error(), "dial tcp") && !contains(err.Error(), "connection") && !contains(err.Error(), "Username and Password") && !contains(err.Error(), "BadCredentials") {
					t.Errorf("Send() unexpected validation error = %v", err)
				}
			}
		})
	}
}

func TestProvider_Send_Recipients(t *testing.T) {
	config := &Config{
		Host:     "smtp.gmail.com",
		Port:     587,
		Username: "test@gmail.com",
		Password: "password",
		From:     "noreply@example.com",
		UseTLS:   true,
	}

	provider := New(config)
	ctx := context.Background()

	tests := []struct {
		name         string
		notification *domain.Notification
		wantErr      bool
		errContains  string
	}{
		{
			name: "single recipient",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
					Name:  "John Doe",
				},
			},
			wantErr: false,
		},
		{
			name: "with CC recipients",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
				CC: []domain.Recipient{
					{Email: "cc1@example.com"},
					{Email: "cc2@example.com"},
				},
			},
			wantErr: false,
		},
		{
			name: "with BCC recipients",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
				BCC: []domain.Recipient{
					{Email: "bcc1@example.com"},
					{Email: "bcc2@example.com"},
				},
			},
			wantErr: false,
		},
		{
			name: "with CC and BCC recipients",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
				CC: []domain.Recipient{
					{Email: "cc@example.com"},
				},
				BCC: []domain.Recipient{
					{Email: "bcc@example.com"},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid CC email",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
				CC: []domain.Recipient{
					{Email: "invalid-email"},
				},
			},
			wantErr:     true,
			errContains: "invalid CC email",
		},
		{
			name: "invalid BCC email",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Test body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
				BCC: []domain.Recipient{
					{Email: "invalid-email"},
				},
			},
			wantErr:     true,
			errContains: "invalid BCC email",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := provider.Send(ctx, tt.notification)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Send() expected error containing %q, got nil", tt.errContains)
					return
				}
				if tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("Send() error = %q, want error containing %q", err.Error(), tt.errContains)
				}
			} else {
				// Note: Will fail because SMTP server is not available
				// This is validation test only - skip authentication and connection errors
				if err != nil && !contains(err.Error(), "dial tcp") && !contains(err.Error(), "connection") && !contains(err.Error(), "Username and Password") && !contains(err.Error(), "BadCredentials") {
					t.Errorf("Send() unexpected validation error = %v", err)
				}
			}
		})
	}
}

func TestProvider_Send_ContentTypes(t *testing.T) {
	config := &Config{
		Host:     "smtp.gmail.com",
		Port:     587,
		Username: "test@gmail.com",
		Password: "password",
		From:     "noreply@example.com",
		UseTLS:   true,
	}

	provider := New(config)
	ctx := context.Background()

	tests := []struct {
		name         string
		notification *domain.Notification
		wantErr      bool
	}{
		{
			name: "plain text only",
			notification: &domain.Notification{
				ID:      "test-123",
				Subject: "Test",
				Body:    "Plain text body",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
			},
			wantErr: false,
		},
		{
			name: "HTML only",
			notification: &domain.Notification{
				ID:       "test-123",
				Subject:  "Test",
				BodyHTML: "<html><body><h1>HTML Body</h1></body></html>",
				Channel:  domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
			},
			wantErr: false,
		},
		{
			name: "multipart (text + HTML)",
			notification: &domain.Notification{
				ID:       "test-123",
				Subject:  "Test",
				Body:     "Plain text body",
				BodyHTML: "<html><body><h1>HTML Body</h1></body></html>",
				Channel:  domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
			},
			wantErr: false,
		},
		{
			name: "HTML with inline image",
			notification: &domain.Notification{
				ID:       "test-123",
				Subject:  "Test",
				BodyHTML: `<html><body><img src="cid:image1"/></body></html>`,
				Channel:  domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "user@example.com",
				},
				Attachments: []domain.Attachment{
					{
						Filename:    "image.png",
						ContentType: "image/png",
						Data:        []byte("image data"),
						Size:        10,
						ContentID:   "image1",
						Disposition: "inline",
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := provider.Send(ctx, tt.notification)

			// Note: Will fail because SMTP server is not available
			// This is validation test only - skip authentication and connection errors
			if err != nil && !contains(err.Error(), "dial tcp") && !contains(err.Error(), "connection") && !contains(err.Error(), "Username and Password") && !contains(err.Error(), "BadCredentials") {
				t.Errorf("Send() unexpected validation error = %v", err)
			}
		})
	}
}

func TestProvider_Send_ContextTimeout(t *testing.T) {
	config := &Config{
		Host:     "smtp.gmail.com",
		Port:     587,
		Username: "test@gmail.com",
		Password: "password",
		From:     "noreply@example.com",
		UseTLS:   true,
		Timeout:  1 * time.Second,
	}

	provider := New(config)

	// Create a context that's already expired
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(10 * time.Millisecond) // Ensure context is expired

	notification := &domain.Notification{
		ID:      "test-123",
		Subject: "Test",
		Body:    "Test body",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "user@example.com",
		},
	}

	err := provider.Send(ctx, notification)
	if err == nil {
		t.Error("Send() expected error for expired context, got nil")
	}
}

func TestProvider_HealthCheck(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config - will fail without real server",
			config: &Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "password",
				From:     "noreply@example.com",
				UseTLS:   true,
			},
			wantErr: false, // Health check only verifies connection, not authentication
		},
		{
			name: "invalid host - should fail",
			config: &Config{
				Host:     "invalid-host-that-does-not-exist.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "password",
				From:     "noreply@example.com",
				UseTLS:   true,
				Timeout:  2 * time.Second,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := New(tt.config)
			ctx := context.Background()

			err := provider.HealthCheck(ctx)

			if tt.wantErr {
				if err == nil {
					t.Error("HealthCheck() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("HealthCheck() unexpected error = %v", err)
				}
			}
		})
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
