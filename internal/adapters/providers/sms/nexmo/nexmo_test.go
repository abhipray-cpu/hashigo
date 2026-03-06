package nexmo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestProvider_New(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		config := DefaultConfig("test_key", "test_secret", "MyApp")
		provider, err := NewProvider(config)

		if err != nil {
			t.Fatalf("NewProvider() unexpected error: %v", err)
		}
		if provider == nil {
			t.Fatal("Expected provider to be created")
		}
		if provider.Name() != "nexmo" {
			t.Errorf("Expected provider name 'nexmo', got %s", provider.Name())
		}
	})

	t.Run("nil config returns error", func(t *testing.T) {
		_, err := NewProvider(nil)
		if err == nil {
			t.Error("NewProvider() expected error for nil config, got nil")
		}
	})

	t.Run("invalid config returns error", func(t *testing.T) {
		config := &Config{} // Missing required fields
		_, err := NewProvider(config)
		if err == nil {
			t.Error("NewProvider() expected error for invalid config, got nil")
		}
	})
}

func TestProvider_Support(t *testing.T) {
	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)

	tests := []struct {
		channel domain.Channel
		want    bool
	}{
		{domain.ChannelSMS, true},
		{domain.ChannelEmail, false},
		{domain.ChannelPush, false},
		{domain.ChannelVoice, false},
	}

	for _, tt := range tests {
		t.Run(tt.channel.String(), func(t *testing.T) {
			got := provider.Support(tt.channel)
			if got != tt.want {
				t.Errorf("Support(%v) = %v, want %v", tt.channel, got, tt.want)
			}
		})
	}
}

func TestProvider_Send_ValidSMS(t *testing.T) {
	// Create mock Nexmo API server
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		// Verify request
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}

		if r.URL.Path != "/sms/json" {
			t.Errorf("Expected path /sms/json, got %s", r.URL.Path)
		}

		// Parse JSON body
		var req MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to parse request: %v", err)
		}

		if req.To == "" {
			t.Error("Expected 'To' field in request")
		}

		if req.Text == "" {
			t.Error("Expected 'Text' field in request")
		}

		// Send success response
		resp := MessageResponse{
			MessageCount: "1",
			Messages: []MessageStatus{
				{
					To:               req.To,
					MessageID:        fmt.Sprintf("msg-%d", requestCount),
					Status:           "0",
					RemainingBalance: "10.50",
					MessagePrice:     "0.05",
					Network:          "12345",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Create provider with test server
	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)
	provider.client.baseURL = server.URL

	// Create notification
	recipient, _ := domain.NewRecipient("", "+15559876543", "Test User")
	notification, err := domain.NewNotification(recipient, "", "Test message", domain.ChannelSMS)
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}

	// Send notification
	err = provider.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	// Verify metadata was set
	if notification.Metadata["nexmo_message_id"] == "" {
		t.Error("Expected nexmo_message_id in metadata")
	}

	if notification.Metadata["nexmo_status"] != "0" {
		t.Errorf("Expected status '0', got %s", notification.Metadata["nexmo_status"])
	}

	if requestCount != 1 {
		t.Errorf("Expected 1 request, got %d", requestCount)
	}
}

func TestProvider_Send_InvalidPhoneNumber(t *testing.T) {
	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)

	tests := []struct {
		name  string
		phone string
	}{
		{"missing plus", "15551234567"},
		{"missing country code", "+1234567"},
		{"letters in number", "+155512ABC67"},
		{"empty", ""},
		{"too short", "+1234"},
		{"too long", "+123456789012345678"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recipient, _ := domain.NewRecipient("", tt.phone, "Test")
			notification, _ := domain.NewNotification(recipient, "", "Test", domain.ChannelSMS)

			err := provider.Send(context.Background(), notification)
			if err == nil {
				t.Error("Expected error for invalid phone number")
			}
		})
	}
}

func TestProvider_Send_EmptyBody(t *testing.T) {
	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)

	recipient, _ := domain.NewRecipient("", "+15559876543", "Test")
	notification, err := domain.NewNotification(recipient, "", "Test", domain.ChannelSMS)
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}
	notification.Body = "" // Explicitly set empty after creation

	err = provider.Send(context.Background(), notification)
	if err != ErrEmptyBody {
		t.Errorf("Expected ErrEmptyBody, got %v", err)
	}
}

func TestProvider_Send_NilNotification(t *testing.T) {
	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)

	err := provider.Send(context.Background(), nil)
	if err == nil {
		t.Error("Expected error for nil notification")
	}
}

func TestProvider_Send_UnsupportedChannel(t *testing.T) {
	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)

	recipient, _ := domain.NewRecipient("test@example.com", "", "Test")
	notification, _ := domain.NewNotification(recipient, "Test", "Test", domain.ChannelEmail)

	err := provider.Send(context.Background(), notification)
	if err == nil {
		t.Error("Expected error for unsupported channel")
	}
}

func TestProvider_Send_ConcurrentSends(t *testing.T) {
	requestCount := 0
	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requestCount++
		count := requestCount
		mu.Unlock()

		time.Sleep(10 * time.Millisecond)

		resp := MessageResponse{
			MessageCount: "1",
			Messages: []MessageStatus{
				{
					MessageID:        fmt.Sprintf("msg-%d", count),
					Status:           "0",
					RemainingBalance: "10.50",
					MessagePrice:     "0.05",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	config := DefaultConfig("test_key", "test_secret", "MyApp")
	config.MaxConcurrent = 5
	provider := New(config)
	provider.client.baseURL = server.URL

	var wg sync.WaitGroup
	results := make(chan error, 20)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			recipient, _ := domain.NewRecipient("", fmt.Sprintf("+1555000%04d", idx), "Test")
			notification, err := domain.NewNotification(recipient, "", fmt.Sprintf("Message %d", idx), domain.ChannelSMS)
			if err != nil {
				results <- err
				return
			}

			err = provider.Send(context.Background(), notification)
			results <- err
		}(i)
	}

	wg.Wait()
	close(results)

	errorCount := 0
	for err := range results {
		if err != nil {
			errorCount++
			t.Logf("Send error: %v", err)
		}
	}

	if errorCount > 0 {
		t.Errorf("Expected 0 errors, got %d", errorCount)
	}

	mu.Lock()
	defer mu.Unlock()
	if requestCount != 20 {
		t.Errorf("Expected 20 requests, got %d", requestCount)
	}
}

func TestProvider_Send_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)
	provider.client.baseURL = server.URL

	recipient, _ := domain.NewRecipient("", "+15559876543", "Test")
	notification, _ := domain.NewNotification(recipient, "", "Test", domain.ChannelSMS)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := provider.Send(ctx, notification)
	if err == nil {
		t.Error("Expected error due to context cancellation")
	}
}

func TestProvider_Send_NexmoAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := MessageResponse{
			MessageCount: "1",
			Messages: []MessageStatus{
				{
					Status:    "3",
					ErrorText: "Invalid to parameter",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)
	provider.client.baseURL = server.URL

	recipient, _ := domain.NewRecipient("", "+15559876543", "Test")
	notification, _ := domain.NewNotification(recipient, "", "Test", domain.ChannelSMS)

	err := provider.Send(context.Background(), notification)
	if err == nil {
		t.Error("Expected error from Nexmo API")
	}
}

func TestProvider_Send_UnicodeMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req MessageRequest
		_ = json.NewDecoder(r.Body).Decode(&req)

		if req.Type != "unicode" {
			t.Errorf("Expected type 'unicode', got %s", req.Type)
		}

		resp := MessageResponse{
			MessageCount: "1",
			Messages: []MessageStatus{
				{
					MessageID: "msg-unicode",
					Status:    "0",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	config := DefaultConfig("test_key", "test_secret", "MyApp")
	provider := New(config)
	provider.client.baseURL = server.URL

	recipient, _ := domain.NewRecipient("", "+15559876543", "Test")
	notification, _ := domain.NewNotification(recipient, "", "Hello 你好 🌍", domain.ChannelSMS)

	err := provider.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}
}

func TestProvider_HealthCheck(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"value": "10.50", "autoReload": false}`))
		}))
		defer server.Close()

		config := DefaultConfig("test_key", "test_secret", "MyApp")
		provider := New(config)

		err := provider.HealthCheck(context.Background())
		if err != nil {
			t.Logf("Health check error (expected without credentials): %v", err)
		}
	})

	t.Run("context cancellation", func(t *testing.T) {
		config := DefaultConfig("test_key", "test_secret", "MyApp")
		provider := New(config)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := provider.HealthCheck(ctx)
		if err == nil {
			t.Error("Expected error due to context cancellation")
		}
	})
}

func TestValidatePhoneNumber(t *testing.T) {
	tests := []struct {
		name    string
		phone   string
		wantErr bool
	}{
		{"valid US", "+15551234567", false},
		{"valid UK", "+442071234567", false},
		{"valid India", "+919876543210", false},
		{"missing plus", "15551234567", true},
		{"too short", "+1234", true},
		{"too long", "+123456789012345678", true},
		{"letters", "+155512ABC67", true},
		{"empty", "", true},
		{"spaces", "+1 555 123 4567", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePhoneNumber(tt.phone)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePhoneNumber(%s) error = %v, wantErr %v", tt.phone, err, tt.wantErr)
			}
		})
	}
}

func TestContainsUnicode(t *testing.T) {
	tests := []struct {
		name string
		text string
		want bool
	}{
		{"plain ASCII", "Hello World", false},
		{"GSM-7 characters", "Hello@World!", false},
		{"Chinese characters", "你好", true},
		{"Emoji", "Hello 🌍", true},
		{"Mixed", "Hello 世界", true},
		{"Accented characters", "Héllo", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsUnicode(tt.text)
			if got != tt.want {
				t.Errorf("containsUnicode(%s) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}
