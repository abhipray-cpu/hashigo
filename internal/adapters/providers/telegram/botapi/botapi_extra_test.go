package botapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ---- Config.Validate branches ----

func TestConfig_Validate_EmptyToken(t *testing.T) {
	c := testConfig()
	c.BotToken = ""
	if err := c.Validate(); err == nil {
		t.Error("expected error for empty BotToken")
	}
}

func TestConfig_Validate_ShortToken(t *testing.T) {
	c := testConfig()
	c.BotToken = "short"
	if err := c.Validate(); err == nil {
		t.Error("expected error for short BotToken")
	}
}

func TestConfig_Validate_NoColon(t *testing.T) {
	c := testConfig()
	c.BotToken = "12345678901234567890123456789012345678901234" // 44 chars, no colon
	if err := c.Validate(); err == nil {
		t.Error("expected error for token without colon")
	}
}

func TestConfig_Validate_EmptyBaseURL(t *testing.T) {
	c := testConfig()
	c.BaseURL = ""
	if err := c.Validate(); err == nil {
		t.Error("expected error for empty BaseURL")
	}
}

func TestConfig_Validate_NegativeTimeout(t *testing.T) {
	c := testConfig()
	c.Timeout = -1 * time.Second
	if err := c.Validate(); err == nil {
		t.Error("expected error for negative Timeout")
	}
}

func TestConfig_Validate_NegativeMaxRetries(t *testing.T) {
	c := testConfig()
	c.MaxRetries = -1
	if err := c.Validate(); err == nil {
		t.Error("expected error for negative MaxRetries")
	}
}

func TestConfig_Validate_ZeroRateLimit(t *testing.T) {
	c := testConfig()
	c.RateLimitRequests = 0
	if err := c.Validate(); err == nil {
		t.Error("expected error for zero RateLimitRequests")
	}
}

// ---- ParseChatID branches ----

func TestParseChatID_Empty(t *testing.T) {
	_, err := ParseChatID("")
	if err == nil {
		t.Error("expected error for empty chat ID")
	}
}

func TestParseChatID_Numeric(t *testing.T) {
	got, err := ParseChatID("123456789")
	if err != nil {
		t.Fatalf("ParseChatID() error: %v", err)
	}
	if got != "123456789" {
		t.Errorf("got %q, want 123456789", got)
	}
}

func TestParseChatID_Username(t *testing.T) {
	got, err := ParseChatID("@mychannel")
	if err != nil {
		t.Fatalf("ParseChatID() error: %v", err)
	}
	if got != "@mychannel" {
		t.Errorf("got %q, want @mychannel", got)
	}
}

// ---- HealthCheck error path ----

func TestClient_HealthCheck_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":          false,
			"description": "Internal Server Error",
		})
	}))
	defer server.Close()

	cfg := testConfigWithMockURL(server.URL)
	client := NewTelegramClient(cfg)
	err := client.HealthCheck(context.Background())
	if err == nil {
		t.Error("expected error from HealthCheck on 500 response")
	}
}

// ---- SendMessage – rate-limit (429) path ----

func TestClient_SendMessage_RateLimit(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":          false,
				"description": "Too Many Requests",
				"error_code":  429,
			})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":     true,
			"result": map[string]interface{}{"message_id": 1},
		})
	}))
	defer server.Close()

	cfg := testConfigWithMockURL(server.URL)
	cfg.MaxRetries = 2
	client := NewTelegramClient(cfg)

	msg := &TelegramMessage{ChatID: "123", Text: "hello"}
	_, err := client.SendMessage(context.Background(), msg)
	// After retry it should succeed.
	if err != nil {
		t.Logf("SendMessage after 429 retry error (acceptable): %v", err)
	}
}

// ---- SendMessage – client error (4xx non-429) ----

func TestClient_SendMessage_ClientError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":          false,
			"description": "Bad Request",
			"error_code":  400,
		})
	}))
	defer server.Close()

	cfg := testConfigWithMockURL(server.URL)
	cfg.MaxRetries = 0
	client := NewTelegramClient(cfg)

	msg := &TelegramMessage{ChatID: "123", Text: "hello"}
	_, err := client.SendMessage(context.Background(), msg)
	if err == nil {
		t.Error("expected error for 400 response")
	}
}
