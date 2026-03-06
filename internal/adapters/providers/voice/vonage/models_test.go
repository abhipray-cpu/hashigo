package vonage

import (
	"testing"
)

// TestCallStatus_String tests the String method for CallStatus
func TestCallStatus_String(t *testing.T) {
	tests := []struct {
		name     string
		status   CallStatus
		expected string
	}{
		{"pending", CallStatusPending, "pending"},
		{"in-progress", CallStatusInProgress, "in-progress"},
		{"completed", CallStatusCompleted, "completed"},
		{"failed", CallStatusFailed, "failed"},
		{"busy", CallStatusBusy, "busy"},
		{"no-answer", CallStatusNoAnswer, "no-answer"},
		{"canceled", CallStatusCanceled, "canceled"},
		{"rejected", CallStatusRejected, "rejected"},
		{"machine-detected", CallStatusMachineDetected, "machine-detected"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.status.String()
			if result != tt.expected {
				t.Errorf("String() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// TestCallStatus_IsTerminal tests the IsTerminal method for CallStatus
func TestCallStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		name       string
		status     CallStatus
		isTerminal bool
	}{
		{"completed is terminal", CallStatusCompleted, true},
		{"failed is terminal", CallStatusFailed, true},
		{"busy is terminal", CallStatusBusy, true},
		{"no-answer is terminal", CallStatusNoAnswer, true},
		{"canceled is terminal", CallStatusCanceled, true},
		{"rejected is terminal", CallStatusRejected, true},
		{"pending is not terminal", CallStatusPending, false},
		{"in-progress is not terminal", CallStatusInProgress, false},
		{"machine-detected is not terminal", CallStatusMachineDetected, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.status.IsTerminal()
			if result != tt.isTerminal {
				t.Errorf("IsTerminal() = %v, want %v", result, tt.isTerminal)
			}
		})
	}
}

// TestErrorResponse_Error tests the Error method for ErrorResponse
func TestErrorResponse_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *ErrorResponse
		expected string
	}{
		{
			"error with title and detail",
			&ErrorResponse{
				Title:  "Bad Request",
				Detail: "Invalid parameter",
			},
			"vonage error: Bad Request - Invalid parameter",
		},
		{
			"error with message only",
			&ErrorResponse{
				Message: "Server error",
			},
			"vonage error: Server error",
		},
		{
			"error with title takes precedence",
			&ErrorResponse{
				Title:   "Bad Request",
				Detail:  "Invalid parameter",
				Message: "Server error",
			},
			"vonage error: Bad Request - Invalid parameter",
		},
		{
			"unknown error",
			&ErrorResponse{},
			"vonage error: unknown error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.err.Error()
			if result != tt.expected {
				t.Errorf("Error() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// TestErrorResponse_IsTransient tests the IsTransient method for ErrorResponse
func TestErrorResponse_IsTransient(t *testing.T) {
	tests := []struct {
		name        string
		err         *ErrorResponse
		isTransient bool
	}{
		{
			"429 rate limit is transient",
			&ErrorResponse{Code: 429},
			true,
		},
		{
			"500 server error is transient",
			&ErrorResponse{Code: 500},
			true,
		},
		{
			"503 service unavailable is transient",
			&ErrorResponse{Code: 503},
			true,
		},
		{
			"400 bad request is not transient",
			&ErrorResponse{Code: 400},
			false,
		},
		{
			"401 unauthorized is not transient",
			&ErrorResponse{Code: 401},
			false,
		},
		{
			"vonage error code 1 (throttled) is transient",
			&ErrorResponse{ErrorCode: 1},
			true,
		},
		{
			"vonage error code 6+ (server errors) is transient",
			&ErrorResponse{ErrorCode: 6},
			true,
		},
		{
			"vonage error code 2 (invalid params) is not transient",
			&ErrorResponse{ErrorCode: 2},
			false,
		},
		{
			"status field fallback for transient",
			&ErrorResponse{Status: 429},
			true,
		},
		{
			"unknown error is not transient",
			&ErrorResponse{},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.err.IsTransient()
			if result != tt.isTransient {
				t.Errorf("IsTransient() = %v, want %v", result, tt.isTransient)
			}
		})
	}
}

// TestTalkAction_Creation tests creation of TalkAction
func TestTalkAction_Creation(t *testing.T) {
	action := &TalkAction{
		Action:    "talk",
		Text:      "Hello world",
		VoiceName: "Joanna",
	}

	if action.Action != "talk" {
		t.Errorf("Action = %q, want %q", action.Action, "talk")
	}
	if action.Text != "Hello world" {
		t.Errorf("Text = %q, want %q", action.Text, "Hello world")
	}
	if action.VoiceName != "Joanna" {
		t.Errorf("VoiceName = %q, want %q", action.VoiceName, "Joanna")
	}
}

// TestNCCO_Creation tests creation of NCCO
func TestNCCO_Creation(t *testing.T) {
	actions := []Action{
		&TalkAction{
			Action: "talk",
			Text:   "Hello",
		},
	}

	ncco := &NCCO{Actions: actions}
	if len(ncco.Actions) != 1 {
		t.Errorf("len(Actions) = %d, want 1", len(ncco.Actions))
	}
}

// TestCallRequest_Creation tests creation of CallRequest
func TestCallRequest_Creation(t *testing.T) {
	req := &CallRequest{
		To:   "+1234567890",
		From: "+0987654321",
		NCCO: NCCO{
			Actions: []Action{
				&TalkAction{
					Action: "talk",
					Text:   "Hello",
				},
			},
		},
	}

	if req.To != "+1234567890" {
		t.Errorf("To = %q, want %q", req.To, "+1234567890")
	}
	if req.From != "+0987654321" {
		t.Errorf("From = %q, want %q", req.From, "+0987654321")
	}
	if len(req.NCCO.Actions) != 1 {
		t.Errorf("len(NCCO.Actions) = %d, want 1", len(req.NCCO.Actions))
	}
}

// TestCallResponse_Creation tests creation of CallResponse
func TestCallResponse_Creation(t *testing.T) {
	resp := &CallResponse{
		RequestUUID: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
		Status:      "0",
		Direction:   "outbound",
		To:          "+1234567890",
		From:        "+0987654321",
	}

	if resp.RequestUUID != "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee" {
		t.Errorf("RequestUUID = %q, want %q", resp.RequestUUID, "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	}
	if resp.Status != "0" {
		t.Errorf("Status = %q, want %q", resp.Status, "0")
	}
	if resp.Direction != "outbound" {
		t.Errorf("Direction = %q, want %q", resp.Direction, "outbound")
	}
	if resp.To != "+1234567890" {
		t.Errorf("To = %q, want %q", resp.To, "+1234567890")
	}
	if resp.From != "+0987654321" {
		t.Errorf("From = %q, want %q", resp.From, "+0987654321")
	}
}
