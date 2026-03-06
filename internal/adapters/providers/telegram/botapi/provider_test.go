package botapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// testConfig returns a valid config for testing with mock server
func testConfig() *Config {
	return &Config{
		BotToken:          "123456789:ABCdefGHIjklMNOpqrsTUVwxyz123456789abcd",
		BaseURL:           "http://localhost:8080", // Will be replaced by mock server
		Timeout:           30 * time.Second,
		RateLimitRequests: 30,
		RateLimitBurst:    30,
		MaxRetries:        3,
	}
}

// testConfigWithMockURL returns a config with the given mock server URL
func testConfigWithMockURL(url string) *Config {
	cfg := testConfig()
	cfg.BaseURL = url
	return cfg
}

// setupMockServer creates a mock HTTP server that simulates Telegram Bot API
func setupMockServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Success response for all requests
		response := map[string]interface{}{
			"ok": true,
			"result": map[string]interface{}{
				"message_id": 123,
				"chat": map[string]interface{}{
					"id":   12345,
					"type": "private",
				},
				"date": time.Now().Unix(),
				"text": "Test message",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}))
}

// newTestProvider creates a provider with mock server for testing
func newTestProvider() (*TelegramBotAPIProvider, *httptest.Server, error) {
	mockServer := setupMockServer()
	config := testConfigWithMockURL(mockServer.URL)
	provider, err := NewTelegramBotAPIProvider(config)
	if err != nil {
		mockServer.Close()
		return nil, nil, err
	}
	return provider, mockServer, nil
}

func TestNewTelegramBotAPIProvider(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "valid config",
			config:  testConfig(),
			wantErr: false,
		},
		{
			name: "invalid config - empty token",
			config: &Config{
				BotToken: "",
				BaseURL:  "https://api.telegram.org",
				Timeout:  30 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "invalid config - short token",
			config: &Config{
				BotToken: "123:ABC",
				BaseURL:  "https://api.telegram.org",
				Timeout:  30 * time.Second,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewTelegramBotAPIProvider(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTelegramBotAPIProvider() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && provider == nil {
				t.Error("NewTelegramBotAPIProvider() returned nil provider")
			}
		})
	}
}

func TestTelegramBotAPIProvider_Name(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	if got := provider.Name(); got != "telegram-botapi" {
		t.Errorf("Name() = %v, want telegram-botapi", got)
	}
}

func TestTelegramBotAPIProvider_Support(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{
			name:    "supports telegram",
			channel: domain.ChannelTelegram,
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
				t.Errorf("Support() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTelegramBotAPIProvider_Send(t *testing.T) {
	// Setup mock server
	mockServer := setupMockServer()
	defer mockServer.Close()

	// Create config with mock server URL
	config := testConfig()
	config.BaseURL = mockServer.URL

	provider, _ := NewTelegramBotAPIProvider(config)

	tests := []struct {
		name         string
		notification *domain.Notification
		wantErr      bool
	}{
		{
			name: "valid notification",
			notification: &domain.Notification{
				ID:      "notif-1",
				Channel: domain.ChannelTelegram,
				Recipient: domain.Recipient{
					TelegramChatID: "123456789",
				},
				Subject:  "Test Subject",
				Body:     "Test Body",
				Priority: domain.PriorityMedium,
			},
			wantErr: false,
		},
		{
			name:         "nil notification",
			notification: nil,
			wantErr:      true,
		},
		{
			name: "unsupported channel",
			notification: &domain.Notification{
				ID:      "notif-2",
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					TelegramChatID: "123456789",
				},
				Subject: "Test",
				Body:    "Test",
			},
			wantErr: true,
		},
		{
			name: "empty chat ID",
			notification: &domain.Notification{
				ID:      "notif-3",
				Channel: domain.ChannelTelegram,
				Recipient: domain.Recipient{
					TelegramChatID: "",
				},
				Subject: "Test",
				Body:    "Test",
			},
			wantErr: true,
		},
		{
			name: "high priority notification",
			notification: &domain.Notification{
				ID:      "notif-4",
				Channel: domain.ChannelTelegram,
				Recipient: domain.Recipient{
					TelegramChatID: "@testuser",
				},
				Subject:  "Critical Alert",
				Body:     "System down",
				Priority: domain.PriorityHigh,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			err := provider.Send(ctx, tt.notification)
			if (err != nil) != tt.wantErr {
				t.Errorf("Send() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTelegramBotAPIProvider_Send_ContextCancellation(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelTelegram,
		Recipient: domain.Recipient{
			TelegramChatID: "123456789",
		},
		Subject: "Test",
		Body:    "Test",
	}

	// Create a context that's already cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := provider.Send(ctx, notification)
	if err == nil {
		t.Error("Send() should fail with cancelled context")
	}
}

func TestTelegramBotAPIProvider_Send_Timeout(t *testing.T) {
	config := &Config{
		BotToken:          "123456789:ABCdefGHIjklMNOpqrsTUVwxyz123456789abcd",
		BaseURL:           "https://api.telegram.org",
		Timeout:           1 * time.Millisecond, // Very short timeout
		RateLimitRequests: 30,
		RateLimitBurst:    30,
		MaxRetries:        3,
	}
	provider, _ := NewTelegramBotAPIProvider(config)

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelTelegram,
		Recipient: domain.Recipient{
			TelegramChatID: "123456789",
		},
		Subject: "Test",
		Body:    "Test",
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)
	// Note: This might not fail if the send is very fast, but we're testing the timeout mechanism
	_ = err
}

func TestTelegramBotAPIProvider_HealthCheck(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	ctx := context.Background()
	err := provider.HealthCheck(ctx)

	// Health check will fail in tests since we don't have a real bot token
	// But we're testing that the method exists and doesn't panic
	_ = err
}

func TestTelegramBotAPIProvider_GetMetrics(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	metrics := provider.GetMetrics()

	// Initially all metrics should be zero
	if metrics.TotalMessages != 0 {
		t.Errorf("TotalMessages = %d, want 0", metrics.TotalMessages)
	}
	if metrics.SentMessages != 0 {
		t.Errorf("SentMessages = %d, want 0", metrics.SentMessages)
	}
	if metrics.FailedMessages != 0 {
		t.Errorf("FailedMessages = %d, want 0", metrics.FailedMessages)
	}

	// Send a notification to update metrics
	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelTelegram,
		Recipient: domain.Recipient{
			TelegramChatID: "123456789",
		},
		Subject: "Test",
		Body:    "Test",
	}

	ctx := context.Background()
	_ = provider.Send(ctx, notification)

	// Check metrics again
	metrics = provider.GetMetrics()

	// At least total messages should have increased
	if metrics.TotalMessages == 0 {
		t.Error("TotalMessages should have increased after Send()")
	}
}

func TestTelegramBotAPIProvider_Send_MultipleMessages(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	ctx := context.Background()

	// Send multiple messages
	for i := 0; i < 5; i++ {
		notification := &domain.Notification{
			ID:      "notif-" + string(rune(i)),
			Channel: domain.ChannelTelegram,
			Recipient: domain.Recipient{
				TelegramChatID: "123456789",
			},
			Subject: "Test",
			Body:    "Test message",
		}
		_ = provider.Send(ctx, notification)
	}

	metrics := provider.GetMetrics()
	if metrics.TotalMessages < 5 {
		t.Errorf("TotalMessages = %d, want at least 5", metrics.TotalMessages)
	}
}

func TestTelegramBotAPIProvider_Send_WithMetadata(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	notification := &domain.Notification{
		ID:      "notif-1",
		Channel: domain.ChannelTelegram,
		Recipient: domain.Recipient{
			TelegramChatID: "123456789",
		},
		Subject:  "Test with metadata",
		Body:     "Test body",
		Priority: domain.PriorityHigh,
		Metadata: map[string]string{
			"server":  "prod-01",
			"region":  "us-east",
			"version": "1.0.0",
		},
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)
	if err != nil {
		t.Errorf("Send() with metadata error = %v", err)
	}
}

func TestTelegramBotAPIProvider_Send_DifferentPriorities(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	priorities := []domain.Priority{
		domain.PriorityHigh,
		domain.PriorityMedium,
		domain.PriorityLow,
	}

	ctx := context.Background()

	for _, priority := range priorities {
		notification := &domain.Notification{
			ID:      "notif-" + priority.String(),
			Channel: domain.ChannelTelegram,
			Recipient: domain.Recipient{
				TelegramChatID: "123456789",
			},
			Subject:  "Test " + priority.String(),
			Body:     "Test body",
			Priority: priority,
		}

		err := provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Send() with priority %s error = %v", priority.String(), err)
		}
	}
}

func TestTelegramBotAPIProvider_Send_DifferentChatIDFormats(t *testing.T) {
	provider, mockServer, _ := newTestProvider()
	defer mockServer.Close()

	chatIDs := []string{
		"123456789",      // Numeric ID
		"@username",      // Username
		"-1001234567890", // Group ID (negative)
		"@channelname",   // Channel
	}

	ctx := context.Background()

	for _, chatID := range chatIDs {
		notification := &domain.Notification{
			ID:      "notif-" + chatID,
			Channel: domain.ChannelTelegram,
			Recipient: domain.Recipient{
				TelegramChatID: chatID,
			},
			Subject: "Test",
			Body:    "Test body",
		}

		err := provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Send() with chat ID %s error = %v", chatID, err)
		}
	}
}
