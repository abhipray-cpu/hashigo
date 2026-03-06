package vonage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

// mockHTTPClient is a mock implementation of HTTPClient
type mockHTTPClient struct {
	responses []*http.Response
	errors    []error
	calls     int
}

// Do implements HTTPClient interface
func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if m.calls < len(m.errors) && m.errors[m.calls] != nil {
		m.calls++
		return nil, m.errors[m.calls-1]
	}

	if m.calls < len(m.responses) {
		resp := m.responses[m.calls]
		m.calls++
		return resp, nil
	}

	return nil, fmt.Errorf("mock client exhausted")
}

// newMockResponse creates a mock HTTP response
func newMockResponse(statusCode int, body interface{}) *http.Response {
	var bodyBytes []byte
	if body != nil {
		bodyBytes, _ = json.Marshal(body)
	}

	return &http.Response{
		StatusCode: statusCode,
		Body:       io.NopCloser(bytes.NewReader(bodyBytes)),
		Header:     make(http.Header),
	}
}

// TestNewClient tests client creation
func TestNewClient(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		shouldErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				APIKey:     "12345678",
				APISecret:  "abcdef1234567890abcdef1234567890",
				FromNumber: "+1234567890",
			},
			shouldErr: false,
		},
		{
			name:      "nil config",
			config:    nil,
			shouldErr: true,
		},
		{
			name: "invalid config",
			config: &Config{
				APIKey:     "key",
				APISecret:  "secret",
				FromNumber: "invalid",
			},
			shouldErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if (err != nil) != tt.shouldErr {
				t.Errorf("NewClient() error = %v, shouldErr %v", err, tt.shouldErr)
			}
			if !tt.shouldErr && client == nil {
				t.Errorf("NewClient() returned nil client")
			}
		})
	}
}

// TestNewClientWithHTTPClient tests client creation with custom HTTP client
func TestNewClientWithHTTPClient(t *testing.T) {
	mockClient := &mockHTTPClient{}
	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, err := NewClientWithHTTPClient(config, mockClient)
	if err != nil {
		t.Errorf("NewClientWithHTTPClient() unexpected error: %v", err)
	}

	if client == nil {
		t.Errorf("NewClientWithHTTPClient() returned nil client")
	}
}

// TestClient_MakeCall_Success tests successful call creation
func TestClient_MakeCall_Success(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(201, &CallResponse{
				RequestUUID: "test-uuid-123",
				Status:      "0",
				Direction:   "outbound",
				To:          "+1234567890",
				From:        "+19876543210",
			}),
		},
	}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+19876543210",
	}

	client, err := NewClientWithHTTPClient(config, mockHTTP)

	request := &CallRequest{
		To:   "+1234567890",
		From: "+19876543210",
		NCCO: NCCO{
			Actions: []Action{
				&TalkAction{Action: "talk", Text: "Hello"},
			},
		},
	}

	if err != nil {
		t.Fatalf("NewClientWithHTTPClient() error = %v", err)
	}

	ctx := context.Background()
	resp, err := client.MakeCall(ctx, request)

	if err != nil {
		t.Errorf("MakeCall() unexpected error: %v", err)
		return
	}

	if resp == nil {
		t.Errorf("MakeCall() returned nil response")
		return
	}

	if resp.RequestUUID != "test-uuid-123" {
		t.Errorf("MakeCall() UUID = %q, want test-uuid-123", resp.RequestUUID)
	}
}

// TestClient_MakeCall_ValidationErrors tests validation errors
func TestClient_MakeCall_ValidationErrors(t *testing.T) {
	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	mockHTTP := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(config, mockHTTP)

	tests := []struct {
		name    string
		request *CallRequest
	}{
		{"nil request", nil},
		{"empty To", &CallRequest{
			To:   "",
			From: "+1234567890",
			NCCO: NCCO{Actions: []Action{&TalkAction{Action: "talk", Text: "Hi"}}},
		}},
		{"empty From", &CallRequest{
			To:   "+1234567890",
			From: "",
			NCCO: NCCO{Actions: []Action{&TalkAction{Action: "talk", Text: "Hi"}}},
		}},
		{"empty NCCO", &CallRequest{
			To:   "+1234567890",
			From: "+19876543210",
			NCCO: NCCO{Actions: []Action{}},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			_, err := client.MakeCall(ctx, tt.request)
			if err == nil {
				t.Errorf("MakeCall() expected error for %s", tt.name)
			}
		})
	}
}

// TestClient_MakeCall_Retry tests retry logic on server error
func TestClient_MakeCall_Retry(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(500, nil),
			newMockResponse(201, &CallResponse{
				RequestUUID: "test-uuid-456",
				Status:      "0",
			}),
		},
	}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
		MaxRetries: 3,
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)

	request := &CallRequest{
		To:   "+9876543210",
		From: "+1234567890",
		NCCO: NCCO{
			Actions: []Action{
				&TalkAction{Action: "talk", Text: "Hello"},
			},
		},
	}

	ctx := context.Background()
	resp, err := client.MakeCall(ctx, request)

	if err != nil {
		t.Errorf("MakeCall() unexpected error after retry: %v", err)
	}

	if resp.RequestUUID != "test-uuid-456" {
		t.Errorf("MakeCall() UUID = %q, want test-uuid-456", resp.RequestUUID)
	}
}

// TestClient_MakeCall_MaxRetriesExceeded tests max retries exceeded
func TestClient_MakeCall_MaxRetriesExceeded(t *testing.T) {
	responses := []*http.Response{
		newMockResponse(500, nil),
		newMockResponse(500, nil),
		newMockResponse(500, nil),
		newMockResponse(500, nil),
	}

	mockHTTP := &mockHTTPClient{responses: responses}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
		MaxRetries: 3,
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)

	request := &CallRequest{
		To:   "+9876543210",
		From: "+1234567890",
		NCCO: NCCO{
			Actions: []Action{
				&TalkAction{Action: "talk", Text: "Hello"},
			},
		},
	}

	ctx := context.Background()
	_, err := client.MakeCall(ctx, request)

	if err == nil {
		t.Errorf("MakeCall() expected error for max retries exceeded")
	}
}

// TestClient_GetCallStatus tests getting call status
func TestClient_GetCallStatus(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(200, &CallResponse{
				RequestUUID: "test-uuid-789",
				Status:      "completed",
			}),
		},
	}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)

	ctx := context.Background()
	resp, err := client.GetCallStatus(ctx, "test-uuid-789")

	if err != nil {
		t.Errorf("GetCallStatus() unexpected error: %v", err)
	}

	if resp.Status != "completed" {
		t.Errorf("GetCallStatus() status = %q, want completed", resp.Status)
	}
}

// TestClient_GetCallStatus_EmptySID tests validation of empty UUID
func TestClient_GetCallStatus_EmptySID(t *testing.T) {
	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	mockHTTP := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(config, mockHTTP)

	ctx := context.Background()
	_, err := client.GetCallStatus(ctx, "")

	if err == nil {
		t.Errorf("GetCallStatus() expected error for empty UUID")
	}
}

// TestClient_CancelCall tests canceling a call
func TestClient_CancelCall(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(204, nil),
		},
	}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)

	ctx := context.Background()
	err := client.CancelCall(ctx, "test-uuid-xyz")

	if err != nil {
		t.Errorf("CancelCall() unexpected error: %v", err)
	}
}

// TestClient_CancelCall_EmptySID tests validation of empty UUID
func TestClient_CancelCall_EmptySID(t *testing.T) {
	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
	}

	mockHTTP := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(config, mockHTTP)

	ctx := context.Background()
	err := client.CancelCall(ctx, "")

	if err == nil {
		t.Errorf("CancelCall() expected error for empty UUID")
	}
}

// TestClient_ContextCancellation tests context cancellation during retry
func TestClient_ContextCancellation(t *testing.T) {
	mockHTTP := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(500, nil),
			newMockResponse(500, nil),
		},
	}

	config := &Config{
		APIKey:     "12345678",
		APISecret:  "abcdef1234567890abcdef1234567890",
		FromNumber: "+1234567890",
		MaxRetries: 3,
	}

	client, _ := NewClientWithHTTPClient(config, mockHTTP)

	request := &CallRequest{
		To:   "+9876543210",
		From: "+1234567890",
		NCCO: NCCO{
			Actions: []Action{
				&TalkAction{Action: "talk", Text: "Hello"},
			},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.MakeCall(ctx, request)

	if err == nil {
		t.Errorf("MakeCall() expected error for context cancellation")
	}
}
