package twilio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestNewTwilioWhatsAppProvider(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
	}

	provider, err := NewTwilioWhatsAppProvider(config)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if provider == nil {
		t.Fatal("expected provider to be created")
	}

	if provider.Name() != "twilio-whatsapp" {
		t.Errorf("expected name 'twilio-whatsapp', got %s", provider.Name())
	}
}

func TestNewTwilioWhatsAppProvider_InvalidConfig(t *testing.T) {
	config := &Config{
		// Missing required fields
		From: "whatsapp:+14155238886",
	}

	_, err := NewTwilioWhatsAppProvider(config)

	if err == nil {
		t.Fatal("expected error for invalid config")
	}
}

func TestProvider_Name(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	if provider.Name() != "twilio-whatsapp" {
		t.Errorf("expected name 'twilio-whatsapp', got %s", provider.Name())
	}
}

func TestProvider_Support(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{
			name:    "WhatsApp channel",
			channel: domain.ChannelWhatsApp,
			want:    true,
		},
		{
			name:    "SMS channel",
			channel: domain.ChannelSMS,
			want:    false,
		},
		{
			name:    "Email channel",
			channel: domain.ChannelEmail,
			want:    false,
		},
		{
			name:    "Discord channel",
			channel: domain.ChannelDiscord,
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

func TestProvider_Send_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := WhatsAppResponse{
			Sid:         "SM" + strings.Repeat("x", 32),
			Status:      "queued",
			DateCreated: timePtr(time.Now()),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, err := NewTwilioWhatsAppProvider(config)
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	notification := &domain.Notification{
		Recipient: domain.Recipient{
			Phone: "+15005550006",
			Name:  "John Doe",
		},
		Subject: "Test Subject",
		Body:    "Test message",
		Channel: domain.ChannelWhatsApp,
	}

	ctx := context.Background()
	err = provider.Send(ctx, notification)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check metrics
	metrics := provider.GetMetrics()
	if metrics["send_count"] != 1 {
		t.Errorf("expected send_count 1, got %d", metrics["send_count"])
	}
	if metrics["error_count"] != 0 {
		t.Errorf("expected error_count 0, got %d", metrics["error_count"])
	}
}

func TestProvider_Send_NilNotification(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	ctx := context.Background()
	err := provider.Send(ctx, nil)

	if err == nil {
		t.Fatal("expected error for nil notification")
	}

	// Check metrics
	metrics := provider.GetMetrics()
	if metrics["error_count"] != 1 {
		t.Errorf("expected error_count 1, got %d", metrics["error_count"])
	}
}

func TestProvider_Send_InvalidPhone(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	notification := &domain.Notification{
		Recipient: domain.Recipient{
			Phone: "invalid",
			Name:  "John Doe",
		},
		Body:    "Test message",
		Channel: domain.ChannelWhatsApp,
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err == nil {
		t.Fatal("expected error for invalid phone")
	}

	// Check metrics
	metrics := provider.GetMetrics()
	if metrics["error_count"] != 1 {
		t.Errorf("expected error_count 1, got %d", metrics["error_count"])
	}
}

func TestProvider_Send_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		twilioErr := TwilioError{
			Code:     21211,
			Message:  "Invalid 'To' Phone Number",
			Status:   400,
			MoreInfo: "https://www.twilio.com/docs/errors/21211",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(twilioErr)
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	notification := &domain.Notification{
		Recipient: domain.Recipient{
			Phone: "+15005550006",
			Name:  "John Doe",
		},
		Body:    "Test message",
		Channel: domain.ChannelWhatsApp,
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err == nil {
		t.Fatal("expected error for API error")
	}

	// Check metrics
	metrics := provider.GetMetrics()
	if metrics["error_count"] < 1 {
		t.Errorf("expected error_count >= 1, got %d", metrics["error_count"])
	}
}

func TestProvider_Send_WithTemplate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse form: %v", err)
		}

		contentSid := r.FormValue("ContentSid")
		if contentSid == "" {
			t.Error("expected ContentSid to be set")
		}

		response := WhatsAppResponse{
			Sid:         "SM" + strings.Repeat("x", 32),
			Status:      "queued",
			DateCreated: timePtr(time.Now()),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	notification := &domain.Notification{
		Recipient: domain.Recipient{
			Phone: "+15005550006",
			Name:  "John Doe",
		},
		Body:    "This will be ignored when template is used",
		Channel: domain.ChannelWhatsApp,
		Metadata: map[string]string{
			"template_sid":   "HX1234567890abcdef1234567890ab",
			"template_var_1": "John",
			"template_var_2": "12345",
		},
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProvider_Send_WithMedia(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse form: %v", err)
		}

		mediaURL := r.Form["MediaUrl"]
		if len(mediaURL) == 0 {
			t.Error("expected MediaUrl to be set")
		}

		response := WhatsAppResponse{
			Sid:         "SM" + strings.Repeat("x", 32),
			Status:      "queued",
			NumMedia:    "1",
			DateCreated: timePtr(time.Now()),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	notification := &domain.Notification{
		Recipient: domain.Recipient{
			Phone: "+15005550006",
			Name:  "John Doe",
		},
		Body:    "Check this image!",
		Channel: domain.ChannelWhatsApp,
		Metadata: map[string]string{
			"media_urls": "https://example.com/image.jpg",
		},
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProvider_HealthCheck_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account := map[string]interface{}{
			"sid":    "AC" + strings.Repeat("a", 32),
			"status": "active",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(account)
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	ctx := context.Background()
	err := provider.HealthCheck(ctx)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProvider_HealthCheck_Failure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code": 20003, "message": "Authenticate"}`))
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("x", 32), // Invalid but correct length
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, err := NewTwilioWhatsAppProvider(config)
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	ctx := context.Background()
	err = provider.HealthCheck(ctx)

	if err == nil {
		t.Fatal("expected error for health check failure")
	}
}

func TestProvider_GetMetrics(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	// Initial metrics should be zero
	metrics := provider.GetMetrics()
	if metrics["send_count"] != 0 {
		t.Errorf("expected send_count 0, got %d", metrics["send_count"])
	}
	if metrics["error_count"] != 0 {
		t.Errorf("expected error_count 0, got %d", metrics["error_count"])
	}
}

func TestProvider_Shutdown(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	err := provider.Shutdown()
	if err != nil {
		t.Errorf("unexpected error during shutdown: %v", err)
	}
}

func TestProvider_Send_WithStatusCallback(t *testing.T) {
	callbackURL := "https://example.com/callback"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse form: %v", err)
		}

		statusCallback := r.FormValue("StatusCallback")
		if statusCallback != callbackURL {
			t.Errorf("expected StatusCallback %s, got %s", callbackURL, statusCallback)
		}

		response := WhatsAppResponse{
			Sid:         "SM" + strings.Repeat("x", 32),
			Status:      "queued",
			DateCreated: timePtr(time.Now()),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := &Config{
		AccountSID:        "AC" + strings.Repeat("a", 32),
		AuthToken:         strings.Repeat("b", 32),
		From:              "whatsapp:+14155238886",
		BaseURL:           server.URL,
		StatusCallbackURL: callbackURL,
		MaxRetries:        3,
		Timeout:           5 * time.Second,
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	notification := &domain.Notification{
		Recipient: domain.Recipient{
			Phone: "+15005550006",
		},
		Body:    "Test message with callback",
		Channel: domain.ChannelWhatsApp,
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProvider_Send_HighPriority(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse form: %v", err)
		}

		body := r.FormValue("Body")
		if !strings.Contains(body, "🔴 High Priority") {
			t.Error("expected body to contain high priority indicator")
		}

		response := WhatsAppResponse{
			Sid:         "SM" + strings.Repeat("x", 32),
			Status:      "queued",
			DateCreated: timePtr(time.Now()),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	provider, _ := NewTwilioWhatsAppProvider(config)

	notification := &domain.Notification{
		Recipient: domain.Recipient{
			Phone: "+15005550006",
		},
		Body:     "Alert! System down",
		Priority: domain.PriorityHigh,
		Channel:  domain.ChannelWhatsApp,
	}

	ctx := context.Background()
	err := provider.Send(ctx, notification)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
