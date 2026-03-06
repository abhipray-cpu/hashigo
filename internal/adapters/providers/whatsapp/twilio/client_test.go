package twilio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTwilioWhatsAppClient_NewClient(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
	}
	config.SetDefaults()

	client := NewTwilioWhatsAppClient(config)

	if client == nil {
		t.Fatal("expected client to be created")
	}

	if client.config != config {
		t.Error("expected config to be set")
	}
}

func TestTwilioWhatsAppClient_SendMessage_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}

		// Check Basic Auth
		username, _, ok := r.BasicAuth()
		if !ok {
			t.Error("expected Basic Auth")
		}
		if !strings.HasPrefix(username, "AC") {
			t.Errorf("expected username to start with AC, got %s", username)
		}

		// Check Content-Type
		contentType := r.Header.Get("Content-Type")
		if contentType != "application/x-www-form-urlencoded" {
			t.Errorf("expected application/x-www-form-urlencoded, got %s", contentType)
		}

		// Parse form
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse form: %v", err)
		}

		from := r.FormValue("From")
		to := r.FormValue("To")
		body := r.FormValue("Body")

		if !strings.HasPrefix(from, "whatsapp:") {
			t.Errorf("expected From to start with whatsapp:, got %s", from)
		}
		if !strings.HasPrefix(to, "whatsapp:") {
			t.Errorf("expected To to start with whatsapp:, got %s", to)
		}
		if body == "" {
			t.Error("expected Body to be set")
		}

		// Return success response
		response := WhatsAppResponse{
			Sid:         "SM" + strings.Repeat("x", 32),
			Status:      "queued",
			From:        from,
			To:          to,
			Body:        body,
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

	client := NewTwilioWhatsAppClient(config)

	msg := &WhatsAppMessage{
		From: "whatsapp:+14155238886",
		To:   "whatsapp:+15005550006",
		Body: "Test message",
	}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, msg)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp == nil {
		t.Fatal("expected response")
	}

	if !strings.HasPrefix(resp.Sid, "SM") {
		t.Errorf("expected Sid to start with SM, got %s", resp.Sid)
	}

	if resp.Status != "queued" {
		t.Errorf("expected status queued, got %s", resp.Status)
	}
}

func TestTwilioWhatsAppClient_SendMessage_InvalidPhoneNumber(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}
	config.SetDefaults()

	client := NewTwilioWhatsAppClient(config)

	msg := &WhatsAppMessage{
		From: "whatsapp:+14155238886",
		To:   "whatsapp:invalid",
		Body: "Test message",
	}

	ctx := context.Background()
	_, err := client.SendMessage(ctx, msg)

	if err == nil {
		t.Fatal("expected error for invalid phone number")
	}
}

func TestTwilioWhatsAppClient_SendMessage_RateLimiting(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++

		if attempts < 3 {
			// Return 429 for first 2 attempts
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code": 20429, "message": "Too Many Requests"}`))
			return
		}

		// Success on 3rd attempt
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
		Timeout:    10 * time.Second,
	}

	client := NewTwilioWhatsAppClient(config)

	msg := &WhatsAppMessage{
		From: "whatsapp:+14155238886",
		To:   "whatsapp:+15005550006",
		Body: "Test message",
	}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, msg)

	if err != nil {
		t.Fatalf("unexpected error after retries: %v", err)
	}

	if resp == nil {
		t.Fatal("expected response after retries")
	}

	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestTwilioWhatsAppClient_SendMessage_ServerError_Retry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++

		if attempts < 2 {
			// Return 500 for first attempt
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code": 20500, "message": "Internal Server Error"}`))
			return
		}

		// Success on 2nd attempt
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
		Timeout:    10 * time.Second,
	}

	client := NewTwilioWhatsAppClient(config)

	msg := &WhatsAppMessage{
		From: "whatsapp:+14155238886",
		To:   "whatsapp:+15005550006",
		Body: "Test message",
	}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, msg)

	if err != nil {
		t.Fatalf("unexpected error after retries: %v", err)
	}

	if resp == nil {
		t.Fatal("expected response after retries")
	}

	if attempts != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts)
	}
}

func TestTwilioWhatsAppClient_SendMessage_ClientError_NoRetry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++

		// Return 400 Bad Request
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
		Timeout:    10 * time.Second,
	}

	client := NewTwilioWhatsAppClient(config)

	msg := &WhatsAppMessage{
		From: "whatsapp:+14155238886",
		To:   "whatsapp:+15005550006",
		Body: "Test message",
	}

	ctx := context.Background()
	_, err := client.SendMessage(ctx, msg)

	if err == nil {
		t.Fatal("expected error for bad request")
	}

	// Should not retry 4xx errors (except 429)
	if attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", attempts)
	}
}

func TestTwilioWhatsAppClient_SendMessage_Unauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		twilioErr := TwilioError{
			Code:     20003,
			Message:  "Authenticate",
			Status:   401,
			MoreInfo: "https://www.twilio.com/docs/errors/20003",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(twilioErr)
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  "invalid_token_" + strings.Repeat("x", 20),
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	client := NewTwilioWhatsAppClient(config)

	msg := &WhatsAppMessage{
		From: "whatsapp:+14155238886",
		To:   "whatsapp:+15005550006",
		Body: "Test message",
	}

	ctx := context.Background()
	_, err := client.SendMessage(ctx, msg)

	if err == nil {
		t.Fatal("expected error for unauthorized")
	}

	if !strings.Contains(err.Error(), "401") && !strings.Contains(err.Error(), "Authenticate") {
		t.Errorf("expected authentication error, got: %v", err)
	}
}

func TestTwilioWhatsAppClient_SendTemplate_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse form: %v", err)
		}

		contentSid := r.FormValue("ContentSid")
		contentVariables := r.FormValue("ContentVariables")

		if contentSid == "" {
			t.Error("expected ContentSid to be set")
		}

		if contentVariables != "" {
			// Validate it's valid JSON
			var vars map[string]string
			if err := json.Unmarshal([]byte(contentVariables), &vars); err != nil {
				t.Errorf("ContentVariables should be valid JSON: %v", err)
			}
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

	client := NewTwilioWhatsAppClient(config)

	ctx := context.Background()
	templateVars := map[string]string{
		"1": "John",
		"2": "12345",
	}

	resp, err := client.SendTemplate(ctx, "whatsapp:+15005550006", "HXaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", templateVars)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp == nil {
		t.Fatal("expected response")
	}

	if resp.Status != "queued" {
		t.Errorf("expected status queued, got %s", resp.Status)
	}
}

func TestTwilioWhatsAppClient_SendMediaMessage_Success(t *testing.T) {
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

	client := NewTwilioWhatsAppClient(config)

	msg := &WhatsAppMessage{
		From:     "whatsapp:+14155238886",
		To:       "whatsapp:+15005550006",
		Body:     "Check this image!",
		MediaURL: []string{"https://example.com/image.jpg"},
	}

	ctx := context.Background()
	resp, err := client.SendMessage(ctx, msg)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp == nil {
		t.Fatal("expected response")
	}

	if resp.NumMedia != "1" {
		t.Errorf("expected NumMedia to be 1, got %s", resp.NumMedia)
	}
}

func TestTwilioWhatsAppClient_HealthCheck_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return account info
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

	client := NewTwilioWhatsAppClient(config)

	ctx := context.Background()
	err := client.HealthCheck(ctx)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTwilioWhatsAppClient_HealthCheck_Failure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code": 20003, "message": "Authenticate"}`))
	}))
	defer server.Close()

	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  "invalid_token_" + strings.Repeat("x", 20),
		From:       "whatsapp:+14155238886",
		BaseURL:    server.URL,
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}

	client := NewTwilioWhatsAppClient(config)

	ctx := context.Background()
	err := client.HealthCheck(ctx)

	if err == nil {
		t.Fatal("expected error for health check failure")
	}
}

func TestTwilioWhatsAppClient_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate slow response
		time.Sleep(2 * time.Second)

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
		Timeout:    10 * time.Second,
	}

	client := NewTwilioWhatsAppClient(config)

	msg := &WhatsAppMessage{
		From: "whatsapp:+14155238886",
		To:   "whatsapp:+15005550006",
		Body: "Test message",
	}

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_, err := client.SendMessage(ctx, msg)

	if err == nil {
		t.Fatal("expected error for context cancellation")
	}

	if !strings.Contains(err.Error(), "context") && !strings.Contains(err.Error(), "deadline") {
		t.Errorf("expected context cancellation error, got: %v", err)
	}
}

func TestTwilioWhatsAppClient_GetMetrics(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("b", 32),
		From:       "whatsapp:+14155238886",
		MaxRetries: 3,
		Timeout:    5 * time.Second,
	}
	config.SetDefaults()

	client := NewTwilioWhatsAppClient(config)

	// Increment some metrics
	client.totalMessages.Add(10)
	client.sentMessages.Add(8)
	client.failedMessages.Add(2)

	metrics := client.GetMetrics()

	if metrics.TotalMessages != 10 {
		t.Errorf("expected TotalMessages 10, got %d", metrics.TotalMessages)
	}

	if metrics.SentMessages != 8 {
		t.Errorf("expected SentMessages 8, got %d", metrics.SentMessages)
	}

	if metrics.FailedMessages != 2 {
		t.Errorf("expected FailedMessages 2, got %d", metrics.FailedMessages)
	}
}

// Helper function
func timePtr(t time.Time) *time.Time {
	return &t
}
