package twilio

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// mockHTTPClient is a mock implementation of HTTPClient
type mockHTTPClient struct {
	responses []*http.Response
	errors    []error
	callCount int
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if m.callCount >= len(m.responses) {
		if len(m.errors) > m.callCount {
			return nil, m.errors[m.callCount]
		}
		return nil, fmt.Errorf("unexpected call %d", m.callCount)
	}
	
	resp := m.responses[m.callCount]
	var err error
	if len(m.errors) > m.callCount {
		err = m.errors[m.callCount]
	}
	m.callCount++
	
	return resp, err
}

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

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: false,
		},
		{
			name: "invalid config",
			config: &Config{
				AccountSID: "",
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Error("NewClient() returned nil client")
			}
		})
	}
}

func TestClient_MakeCall_Success(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	callResp := &CallResponse{
		Sid:    "CA123456",
		Status: CallStatusQueued,
	}

	mockClient := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(201, callResp),
		},
		errors: []error{nil},
	}

	client, err := NewClientWithHTTPClient(config, mockClient)
	if err != nil {
		t.Fatalf("NewClientWithHTTPClient() error = %v", err)
	}

	req := &CallRequest{
		To:     "+0987654321",
		From:   "+1234567890",
		Twiml:  "<Response><Say>Hello</Say></Response>",
	}

	resp, err := client.MakeCall(context.Background(), req)
	if err != nil {
		t.Fatalf("MakeCall() error = %v", err)
	}

	if resp.Sid != "CA123456" {
		t.Errorf("MakeCall() Sid = %v, want CA123456", resp.Sid)
	}
	if resp.Status != CallStatusQueued {
		t.Errorf("MakeCall() Status = %v, want %v", resp.Status, CallStatusQueued)
	}
}

func TestClient_MakeCall_ValidationErrors(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	mockClient := &mockHTTPClient{
		responses: []*http.Response{},
		errors:    []error{},
	}

	client, _ := NewClientWithHTTPClient(config, mockClient)

	tests := []struct {
		name    string
		req     *CallRequest
		wantErr string
	}{
		{
			name:    "nil request",
			req:     nil,
			wantErr: "cannot be nil",
		},
		{
			name: "empty To",
			req: &CallRequest{
				To:    "",
				From:  "+1234567890",
				Twiml: "<Response></Response>",
			},
			wantErr: "'To' phone number is required",
		},
		{
			name: "empty From",
			req: &CallRequest{
				To:    "+0987654321",
				From:  "",
				Twiml: "<Response></Response>",
			},
			wantErr: "'From' phone number is required",
		},
		{
			name: "empty Twiml",
			req: &CallRequest{
				To:    "+0987654321",
				From:  "+1234567890",
				Twiml: "",
			},
			wantErr: "'Twiml' content is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.MakeCall(context.Background(), tt.req)
			if err == nil {
				t.Error("MakeCall() expected error, got nil")
				return
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("MakeCall() error = %v, want error containing %v", err, tt.wantErr)
			}
		})
	}
}

func TestClient_MakeCall_ErrorResponse(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	errResp := &ErrorResponse{
		Code:    20003,
		Message: "Authentication Error",
		Status:  401,
	}

	mockClient := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(401, errResp),
		},
		errors: []error{nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockClient)

	req := &CallRequest{
		To:    "+0987654321",
		From:  "+1234567890",
		Twiml: "<Response><Say>Hello</Say></Response>",
	}

	_, err := client.MakeCall(context.Background(), req)
	if err == nil {
		t.Fatal("MakeCall() expected error, got nil")
	}

	twilioErr, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("MakeCall() error type = %T, want *ErrorResponse", err)
	}

	if twilioErr.Code != 20003 {
		t.Errorf("ErrorResponse.Code = %d, want 20003", twilioErr.Code)
	}
}

func TestClient_MakeCall_Retry(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
		MaxRetries: 2,
	}

	callResp := &CallResponse{
		Sid:    "CA123456",
		Status: CallStatusQueued,
	}

	// First call fails with 500, second call succeeds
	mockClient := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(500, nil),
			newMockResponse(201, callResp),
		},
		errors: []error{nil, nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockClient)

	req := &CallRequest{
		To:    "+0987654321",
		From:  "+1234567890",
		Twiml: "<Response><Say>Hello</Say></Response>",
	}

	resp, err := client.MakeCall(context.Background(), req)
	if err != nil {
		t.Fatalf("MakeCall() error = %v", err)
	}

	if resp.Sid != "CA123456" {
		t.Errorf("MakeCall() after retry Sid = %v, want CA123456", resp.Sid)
	}

	if mockClient.callCount != 2 {
		t.Errorf("Expected 2 HTTP calls, got %d", mockClient.callCount)
	}
}

func TestClient_MakeCall_MaxRetriesExceeded(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
		MaxRetries: 2,
	}

	// All calls fail with 500
	mockClient := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(500, nil),
			newMockResponse(500, nil),
			newMockResponse(500, nil),
		},
		errors: []error{nil, nil, nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockClient)

	req := &CallRequest{
		To:    "+0987654321",
		From:  "+1234567890",
		Twiml: "<Response><Say>Hello</Say></Response>",
	}

	_, err := client.MakeCall(context.Background(), req)
	if err == nil {
		t.Fatal("MakeCall() expected error after max retries")
	}

	if !strings.Contains(err.Error(), "max retries exceeded") {
		t.Errorf("MakeCall() error = %v, want error containing 'max retries exceeded'", err)
	}

	if mockClient.callCount != 3 {
		t.Errorf("Expected 3 HTTP calls (initial + 2 retries), got %d", mockClient.callCount)
	}
}

func TestClient_GetCallStatus(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	callResp := &CallResponse{
		Sid:    "CA123456",
		Status: CallStatusCompleted,
	}

	mockClient := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(200, callResp),
		},
		errors: []error{nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockClient)

	resp, err := client.GetCallStatus(context.Background(), "CA123456")
	if err != nil {
		t.Fatalf("GetCallStatus() error = %v", err)
	}

	if resp.Status != CallStatusCompleted {
		t.Errorf("GetCallStatus() Status = %v, want %v", resp.Status, CallStatusCompleted)
	}
}

func TestClient_GetCallStatus_EmptySID(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	mockClient := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(config, mockClient)

	_, err := client.GetCallStatus(context.Background(), "")
	if err == nil {
		t.Error("GetCallStatus() with empty SID should error")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("GetCallStatus() error = %v, want error containing 'cannot be empty'", err)
	}
}

func TestClient_CancelCall(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	callResp := &CallResponse{
		Sid:    "CA123456",
		Status: CallStatusCanceled,
	}

	mockClient := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(200, callResp),
		},
		errors: []error{nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockClient)

	resp, err := client.CancelCall(context.Background(), "CA123456")
	if err != nil {
		t.Fatalf("CancelCall() error = %v", err)
	}

	if resp.Status != CallStatusCanceled {
		t.Errorf("CancelCall() Status = %v, want %v", resp.Status, CallStatusCanceled)
	}
}

func TestClient_CancelCall_EmptySID(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
	}

	mockClient := &mockHTTPClient{}
	client, _ := NewClientWithHTTPClient(config, mockClient)

	_, err := client.CancelCall(context.Background(), "")
	if err == nil {
		t.Error("CancelCall() with empty SID should error")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("CancelCall() error = %v, want error containing 'cannot be empty'", err)
	}
}

func TestClient_ContextCancellation(t *testing.T) {
	config := &Config{
		AccountSID: "AC" + strings.Repeat("a", 32),
		AuthToken:  strings.Repeat("t", 32),
		FromNumber: "+1234567890",
		MaxRetries: 3,
	}

	// Mock will always return 500, forcing retries
	mockClient := &mockHTTPClient{
		responses: []*http.Response{
			newMockResponse(500, nil),
			newMockResponse(500, nil),
		},
		errors: []error{nil, nil},
	}

	client, _ := NewClientWithHTTPClient(config, mockClient)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	req := &CallRequest{
		To:    "+0987654321",
		From:  "+1234567890",
		Twiml: "<Response><Say>Hello</Say></Response>",
	}

	_, err := client.MakeCall(ctx, req)
	if err == nil {
		t.Fatal("MakeCall() expected context cancellation error")
	}

	if !strings.Contains(err.Error(), "context") {
		t.Errorf("MakeCall() error = %v, want context cancellation error", err)
	}
}
