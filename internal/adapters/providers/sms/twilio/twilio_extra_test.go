package twilio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_GetMessageStatus_Success(t *testing.T) {
	want := &MessageResponse{SID: "SM123", Status: "delivered", Body: "Hello"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(want)
	}))
	defer server.Close()

	config := DefaultConfig("AC123", "secret", "+15551234567")
	provider, err := NewProvider(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	provider.client.baseURL = server.URL

	got, err := provider.client.GetMessageStatus(context.Background(), "SM123")
	if err != nil {
		t.Fatalf("GetMessageStatus() unexpected error: %v", err)
	}
	if got.SID != want.SID {
		t.Errorf("SID: got %q, want %q", got.SID, want.SID)
	}
	if got.Status != want.Status {
		t.Errorf("Status: got %q, want %q", got.Status, want.Status)
	}
}

func TestClient_GetMessageStatus_ErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(&ErrorResponse{Code: 21211, Message: "Invalid To number", Status: 400})
	}))
	defer server.Close()

	config := DefaultConfig("AC123", "secret", "+15551234567")
	provider, _ := NewProvider(config)
	provider.client.baseURL = server.URL

	_, err := provider.client.GetMessageStatus(context.Background(), "SM999")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestClient_GetMessageStatus_ContextCancelled(t *testing.T) {
	config := DefaultConfig("AC123", "secret", "+15551234567")
	provider, _ := NewProvider(config)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := provider.client.GetMessageStatus(ctx, "SM123")
	if err == nil {
		t.Fatal("expected error for cancelled context, got nil")
	}
}

func TestErrorResponse_Error(t *testing.T) {
	e := &ErrorResponse{Code: 21211, Message: "Invalid 'To' phone number", Status: 400}
	if e.Error() != "Invalid 'To' phone number" {
		t.Errorf("Error() = %q, want %q", e.Error(), "Invalid 'To' phone number")
	}
}

func TestErrorResponse_IsPermanentError(t *testing.T) {
	permanentCodes := []int{21211, 21408, 21610, 21614, 30003, 30005, 30006}
	for _, code := range permanentCodes {
		e := &ErrorResponse{Code: code}
		if !e.IsPermanentError() {
			t.Errorf("IsPermanentError() = false for code %d, want true", code)
		}
	}

	e := &ErrorResponse{Code: 99999}
	if e.IsPermanentError() {
		t.Errorf("IsPermanentError() = true for code 99999, want false")
	}
}

func TestErrorResponse_IsRateLimitError(t *testing.T) {
	tests := []struct {
		code   int
		status int
		want   bool
	}{
		{20429, 200, true},
		{0, 429, true},
		{21211, 400, false},
	}
	for _, tt := range tests {
		e := &ErrorResponse{Code: tt.code, Status: tt.status}
		if e.IsRateLimitError() != tt.want {
			t.Errorf("IsRateLimitError() code=%d status=%d = %v, want %v", tt.code, tt.status, e.IsRateLimitError(), tt.want)
		}
	}
}
