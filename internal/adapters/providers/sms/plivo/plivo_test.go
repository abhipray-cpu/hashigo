package plivo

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
		config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
		provider, err := NewProvider(config)

		if err != nil {
			t.Fatalf("NewProvider() unexpected error: %v", err)
		}
		if provider == nil {
			t.Fatal("Expected provider to be created")
		}
		if provider.Name() != "plivo" {
			t.Errorf("Expected provider name 'plivo', got %s", provider.Name())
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
	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	provider := New(config)

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{"sms", domain.ChannelSMS, true},
		{"email", domain.ChannelEmail, false},
		{"push", domain.ChannelPush, false},
		{"voice", domain.ChannelVoice, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := provider.Support(tt.channel)
			if got != tt.want {
				t.Errorf("Support(%s) = %v, want %v", tt.channel, got, tt.want)
			}
		})
	}
}

func TestProvider_Send_ValidSMS(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}

		var req MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.Src != "+15551234567" {
			t.Errorf("Expected src '+15551234567', got %s", req.Src)
		}
		if req.Dst != "+15559876543" {
			t.Errorf("Expected dst '+15559876543', got %s", req.Dst)
		}
		if req.Text != "Test message" {
			t.Errorf("Expected text 'Test message', got %s", req.Text)
		}

		resp := MessageResponse{
			APIID:        "api-123",
			Message:      "message(s) queued",
			MessageUUIDs: []string{"msg-uuid-123"},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	config.BaseURL = server.URL
	provider := New(config)

	notification := &domain.Notification{
		ID:      "test-123",
		Channel: domain.ChannelSMS,
		Recipient: domain.Recipient{
			Phone: "+15559876543",
		},
		Body:      "Test message",
		CreatedAt: time.Now(),
		Metadata:  make(map[string]string),
	}

	err := provider.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if notification.Metadata["plivo_api_id"] != "api-123" {
		t.Errorf("Expected plivo_api_id 'api-123', got %s", notification.Metadata["plivo_api_id"])
	}
	if notification.Metadata["plivo_message_uuid"] != "msg-uuid-123" {
		t.Errorf("Expected plivo_message_uuid 'msg-uuid-123', got %s", notification.Metadata["plivo_message_uuid"])
	}
}

func TestProvider_Send_InvalidPhoneNumber(t *testing.T) {
	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	provider := New(config)

	tests := []struct {
		name  string
		phone string
	}{
		{"missing plus", "15551234567"},
		{"missing country code", "+5551234567"},
		{"letters in number", "+155512ABC67"},
		{"empty", ""},
		{"too short", "+123"},
		{"too long", "+123456789012345678"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notification := &domain.Notification{
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Phone: tt.phone,
				},
				Body: "Test",
			}

			err := provider.Send(context.Background(), notification)
			if err == nil {
				t.Error("Expected error for invalid phone number")
			}
		})
	}
}

func TestProvider_Send_EmptyBody(t *testing.T) {
	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	provider := New(config)

	notification := &domain.Notification{
		Channel: domain.ChannelSMS,
		Recipient: domain.Recipient{
			Phone: "+15559876543",
		},
		Body: "",
	}

	err := provider.Send(context.Background(), notification)
	if err != ErrEmptyBody {
		t.Errorf("Expected ErrEmptyBody, got %v", err)
	}
}

func TestProvider_Send_NilNotification(t *testing.T) {
	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	provider := New(config)

	err := provider.Send(context.Background(), nil)
	if err == nil || err.Error() != "notification is nil" {
		t.Errorf("Expected 'notification is nil' error, got %v", err)
	}
}

func TestProvider_Send_UnsupportedChannel(t *testing.T) {
	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	provider := New(config)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
	}

	err := provider.Send(context.Background(), notification)
	if err == nil {
		t.Error("Expected error for unsupported channel")
	}
}

func TestProvider_Send_ConcurrentSends(t *testing.T) {
	successCount := 0
	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		successCount++
		currentCount := successCount
		mu.Unlock()

		resp := MessageResponse{
			APIID:        fmt.Sprintf("api-%d", currentCount),
			Message:      "message(s) queued",
			MessageUUIDs: []string{fmt.Sprintf("msg-uuid-%d", currentCount)},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	config.BaseURL = server.URL
	provider := New(config)

	const numGoroutines = 50
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	errChan := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			defer wg.Done()

			notification := &domain.Notification{
				ID:      fmt.Sprintf("test-%d", index),
				Channel: domain.ChannelSMS,
				Recipient: domain.Recipient{
					Phone: "+15559876543",
				},
				Body:      fmt.Sprintf("Test message %d", index),
				CreatedAt: time.Now(),
				Metadata:  make(map[string]string),
			}

			err := provider.Send(context.Background(), notification)
			if err != nil {
				errChan <- err
			}
		}(i)
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		t.Errorf("Concurrent send failed: %v", err)
	}

	mu.Lock()
	if successCount != numGoroutines {
		t.Errorf("Expected %d successful sends, got %d", numGoroutines, successCount)
	}
	mu.Unlock()
}

func TestProvider_Send_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	config.BaseURL = server.URL
	config.Timeout = 1 * time.Second
	provider := New(config)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	notification := &domain.Notification{
		Channel: domain.ChannelSMS,
		Recipient: domain.Recipient{
			Phone: "+15559876543",
		},
		Body: "Test",
	}

	err := provider.Send(ctx, notification)
	if err != ErrContextCanceled {
		t.Errorf("Expected ErrContextCanceled, got %v", err)
	}
}

func TestProvider_Send_PlivoAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errResp := ErrorResponse{
			APIID: "api-error-123",
			Error: "invalid credentials",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(errResp)
	}))
	defer server.Close()

	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
	config.BaseURL = server.URL
	provider := New(config)

	notification := &domain.Notification{
		Channel: domain.ChannelSMS,
		Recipient: domain.Recipient{
			Phone: "+15559876543",
		},
		Body: "Test",
	}

	err := provider.Send(context.Background(), notification)
	if err == nil {
		t.Fatal("Expected error for Plivo API error")
	}
}

func TestProvider_HealthCheck(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"account": "test"}`))
		}))
		defer server.Close()

		config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
		config.BaseURL = server.URL
		provider := New(config)

		err := provider.HealthCheck(context.Background())
		if err != nil {
			t.Errorf("HealthCheck failed: %v", err)
		}
	})

	t.Run("context cancellation", func(t *testing.T) {
		config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")
		provider := New(config)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := provider.HealthCheck(ctx)
		if err == nil {
			t.Error("Expected error for canceled context")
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
