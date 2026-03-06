package sendgrid

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// mockRoundTripper implements http.RoundTripper for testing
type mockRoundTripper struct {
	resp        *http.Response
	err         error
	lastRequest *http.Request
	lastBody    []byte
}

func (m *mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	m.lastRequest = req
	if req.Body != nil {
		m.lastBody, _ = io.ReadAll(req.Body)
	}
	return m.resp, m.err
}

func newMockClient(resp *http.Response, err error) (*http.Client, *mockRoundTripper) {
	rt := &mockRoundTripper{resp: resp, err: err}
	return &http.Client{Transport: rt}, rt
}

func TestProvider_Send_HappyPath(t *testing.T) {
	// Simulate SendGrid 202 Accepted
	resp := &http.Response{
		StatusCode: 202,
		Body:       io.NopCloser(bytes.NewBufferString("")),
	}
	client, mockRT := newMockClient(resp, nil)
	config := &Config{
		APIKey:   "SG.test-api-key",
		From:     "noreply@example.com",
		FromName: "Hashigo",
	}
	provider := &Provider{config: config, client: client}
	ctx := context.Background()
	notification := &domain.Notification{
		ID:       "test-123",
		Subject:  "Test Subject",
		Body:     "Test body",
		BodyHTML: "<b>Test body</b>",
		Channel:  domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "user@example.com",
			Name:  "User Name",
		},
		CC:  []domain.Recipient{{Email: "cc@example.com", Name: "CC Name"}},
		BCC: []domain.Recipient{{Email: "bcc@example.com", Name: "BCC Name"}},
		Attachments: []domain.Attachment{{
			Filename:    "file.txt",
			ContentType: "text/plain",
			Data:        []byte("hello world"),
			Size:        11,
			Disposition: "attachment",
			ContentID:   "cid1",
		}},
		Metadata: map[string]string{"X-Custom": "value"},
	}
	err := provider.Send(ctx, notification)
	if err != nil {
		t.Errorf("Send() happy path returned error: %v", err)
	}
	// Check payload
	if mockRT.lastRequest == nil || mockRT.lastBody == nil {
		t.Error("Send() did not send HTTP request as expected")
	}
}

func TestProvider_Send_APIError(t *testing.T) {
	// Simulate SendGrid 400 Bad Request
	resp := &http.Response{
		StatusCode: 400,
		Body:       io.NopCloser(bytes.NewBufferString("bad request")),
	}
	client, _ := newMockClient(resp, nil)
	config := &Config{
		APIKey: "SG.test-api-key",
		From:   "noreply@example.com",
	}
	provider := &Provider{config: config, client: client}
	ctx := context.Background()
	notification := &domain.Notification{
		ID:        "test-123",
		Subject:   "Test",
		Body:      "Test body",
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "user@example.com"},
	}
	err := provider.Send(ctx, notification)
	if err == nil || !contains(err.Error(), "SendGrid API error") {
		t.Errorf("Send() expected API error, got: %v", err)
	}
}

func TestProvider_Send_CustomHeaders(t *testing.T) {
	resp := &http.Response{
		StatusCode: 202,
		Body:       io.NopCloser(bytes.NewBufferString("")),
	}
	client, mockRT := newMockClient(resp, nil)
	config := &Config{
		APIKey: "SG.test-api-key",
		From:   "noreply@example.com",
	}
	provider := &Provider{config: config, client: client}
	ctx := context.Background()
	notification := &domain.Notification{
		ID:        "test-123",
		Subject:   "Test",
		Body:      "Test body",
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "user@example.com"},
		Metadata:  map[string]string{"X-Trace": "abc123"},
	}
	err := provider.Send(ctx, notification)
	if err != nil {
		t.Errorf("Send() with custom headers returned error: %v", err)
	}
	// Check that custom header is in payload
	if !bytes.Contains(mockRT.lastBody, []byte("X-Trace")) {
		t.Error("Send() payload missing custom header X-Trace")
	}
}

func TestProvider_Send_MultipleAttachmentsAndInline(t *testing.T) {
	resp := &http.Response{
		StatusCode: 202,
		Body:       io.NopCloser(bytes.NewBufferString("")),
	}
	client, mockRT := newMockClient(resp, nil)
	config := &Config{
		APIKey: "SG.test-api-key",
		From:   "noreply@example.com",
	}
	provider := &Provider{config: config, client: client}
	ctx := context.Background()
	notification := &domain.Notification{
		ID:        "test-123",
		Subject:   "Test",
		Body:      "Test body",
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "user@example.com"},
		Attachments: []domain.Attachment{
			{
				Filename:    "file1.txt",
				ContentType: "text/plain",
				Data:        []byte("file1"),
				Size:        5,
				Disposition: "attachment",
			},
			{
				Filename:    "image.png",
				ContentType: "image/png",
				Data:        []byte("imgdata"),
				Size:        7,
				Disposition: "inline",
				ContentID:   "img1",
			},
		},
	}
	err := provider.Send(ctx, notification)
	if err != nil {
		t.Errorf("Send() with multiple attachments/inline returned error: %v", err)
	}
	// Check both attachments present
	if !bytes.Contains(mockRT.lastBody, []byte("file1.txt")) || !bytes.Contains(mockRT.lastBody, []byte("image.png")) {
		t.Error("Send() payload missing expected attachments")
	}
	if !bytes.Contains(mockRT.lastBody, []byte("inline")) || !bytes.Contains(mockRT.lastBody, []byte("img1")) {
		t.Error("Send() payload missing inline disposition or ContentID")
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config creates provider",
			config: &Config{
				APIKey: "SG.test-api-key",
				From:   "noreply@example.com",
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
				APIKey: "",
				From:   "noreply@example.com",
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
		APIKey: "SG.test-api-key",
		From:   "noreply@example.com",
	}

	provider := New(config)
	name := provider.Name()

	expectedName := "sendgrid"
	if name != expectedName {
		t.Errorf("Name() = %q, want %q", name, expectedName)
	}
}

func TestProvider_Support(t *testing.T) {
	config := &Config{
		APIKey: "SG.test-api-key",
		From:   "noreply@example.com",
	}

	provider := New(config)

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{"supports Email channel", domain.ChannelEmail, true},
		{"does not support SMS channel", domain.ChannelSMS, false},
		{"does not support Push channel", domain.ChannelPush, false},
		{"does not support Voice channel", domain.ChannelVoice, false},
		{"does not support InApp channel", domain.ChannelInApp, false},
		{"does not support WhatsApp channel", domain.ChannelWhatsApp, false},
		{"does not support Telegram channel", domain.ChannelTelegram, false},
		{"does not support Slack channel", domain.ChannelSlack, false},
		{"does not support Teams channel", domain.ChannelTeams, false},
		{"does not support Discord channel", domain.ChannelDiscord, false},
		{"does not support Webhook channel", domain.ChannelWebhook, false},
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
		APIKey: "SG.test-api-key",
		From:   "noreply@example.com",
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
					{Email: "invalid-cc"},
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
					{Email: "invalid-bcc"},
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
				if !contains(err.Error(), tt.errContains) {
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
		APIKey:            "SG.test-api-key",
		From:              "noreply@example.com",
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
					Data:        make([]byte, 11*1024*1024),
					Size:        11 * 1024 * 1024,
				},
			},
			wantErr:     true,
			errContains: "exceeds limit",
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
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Send() error = %q, want error containing %q", err.Error(), tt.errContains)
				}
			}
		})
	}
}

func TestProvider_Send_ContextTimeout(t *testing.T) {
	config := &Config{
		APIKey:  "SG.test-api-key",
		From:    "noreply@example.com",
		Timeout: 1 * time.Second,
	}

	provider := New(config)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(10 * time.Millisecond)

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
	config := &Config{
		APIKey: "SG.invalid-key",
		From:   "noreply@example.com",
	}

	provider := New(config)
	ctx := context.Background()

	err := provider.HealthCheck(ctx)
	// With invalid API key, health check should fail
	if err == nil {
		t.Error("HealthCheck() expected error with invalid API key, got nil")
	}
}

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
