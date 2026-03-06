package vonage

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func baseConfig() *Config {
	return &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+19876543210",
	}
}

// ---- ErrorResponse.Error() ----

func TestErrorResponse_Error_WithTitle(t *testing.T) {
	e := &ErrorResponse{Title: "Unauthorized", Detail: "Invalid credentials"}
	s := e.Error()
	if s == "" {
		t.Error("Error() returned empty string")
	}
	if s != "vonage error: Unauthorized - Invalid credentials" {
		t.Errorf("Error() = %q, unexpected format", s)
	}
}

func TestErrorResponse_Error_WithMessage(t *testing.T) {
	e := &ErrorResponse{Message: "Something went wrong"}
	s := e.Error()
	if s != "vonage error: Something went wrong" {
		t.Errorf("Error() = %q", s)
	}
}

func TestErrorResponse_Error_Unknown(t *testing.T) {
	e := &ErrorResponse{}
	s := e.Error()
	if s != "vonage error: unknown error" {
		t.Errorf("Error() = %q", s)
	}
}

// ---- NewProviderWithClient ----

func TestNewProviderWithClient_NilConfig(t *testing.T) {
	mockHTTP := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(baseConfig(), mockHTTP)
	_, err := NewProviderWithClient(nil, client)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func TestNewProviderWithClient_NilClient(t *testing.T) {
	_, err := NewProviderWithClient(baseConfig(), nil)
	if err == nil {
		t.Error("expected error for nil client")
	}
}

func TestNewProviderWithClient_Success(t *testing.T) {
	mockHTTP := &mockHTTPClient{}
	client, err := NewClientWithHTTPClient(baseConfig(), mockHTTP)
	if err != nil {
		t.Fatalf("NewClientWithHTTPClient() error: %v", err)
	}
	p, err := NewProviderWithClient(baseConfig(), client)
	if err != nil {
		t.Fatalf("NewProviderWithClient() error: %v", err)
	}
	if p == nil {
		t.Error("expected non-nil provider")
	}
}

// ---- Provider.GetCallStatus ----

func TestProvider_GetCallStatus_Success(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(200, &CallResponse{
				RequestUUID: "call-uuid-1",
				Status:      "0",
			}),
		},
	}
	client, _ := NewClientWithHTTPClient(baseConfig(), mockHTTP)
	p, _ := NewProviderWithClient(baseConfig(), client)

	status, err := p.GetCallStatus(context.Background(), "call-uuid-1")
	if err != nil {
		t.Fatalf("GetCallStatus() unexpected error: %v", err)
	}
	if status == "" {
		t.Error("GetCallStatus() returned empty status")
	}
}

func TestProvider_GetCallStatus_EmptyUUID(t *testing.T) {
	mockHTTP := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(baseConfig(), mockHTTP)
	p, _ := NewProviderWithClient(baseConfig(), client)

	_, err := p.GetCallStatus(context.Background(), "")
	if err == nil {
		t.Error("expected error for empty UUID")
	}
}

// ---- Provider.CancelCall ----

func TestProvider_CancelCall_Success(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(204, nil),
		},
	}
	client, _ := NewClientWithHTTPClient(baseConfig(), mockHTTP)
	p, _ := NewProviderWithClient(baseConfig(), client)

	err := p.CancelCall(context.Background(), "call-uuid-2")
	if err != nil {
		t.Errorf("CancelCall() unexpected error: %v", err)
	}
}

func TestProvider_CancelCall_Error(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(404, map[string]interface{}{
				"title":  "Not Found",
				"detail": "call does not exist",
			}),
		},
	}
	client, _ := NewClientWithHTTPClient(baseConfig(), mockHTTP)
	p, _ := NewProviderWithClient(baseConfig(), client)

	err := p.CancelCall(context.Background(), "bad-uuid")
	if err == nil {
		t.Error("expected error for 404 response")
	}
}

func TestProvider_CancelCall_EmptyUUID(t *testing.T) {
	mockHTTP := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(baseConfig(), mockHTTP)
	p, _ := NewProviderWithClient(baseConfig(), client)

	err := p.CancelCall(context.Background(), "")
	if err == nil {
		t.Error("expected error for empty UUID")
	}
}

// helper: ensure newMockResponse handles nil body for 204
func init() {
	_ = json.Marshal // ensure encoding/json is used
}
