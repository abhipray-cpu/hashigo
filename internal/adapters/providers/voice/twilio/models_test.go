package twilio

import (
	"testing"
)

func TestCallStatus_String(t *testing.T) {
	tests := []struct {
		name   string
		status CallStatus
		want   string
	}{
		{
			name:   "queued status",
			status: CallStatusQueued,
			want:   "queued",
		},
		{
			name:   "initiated status",
			status: CallStatusInitiated,
			want:   "initiated",
		},
		{
			name:   "ringing status",
			status: CallStatusRinging,
			want:   "ringing",
		},
		{
			name:   "in-progress status",
			status: CallStatusInProgress,
			want:   "in-progress",
		},
		{
			name:   "completed status",
			status: CallStatusCompleted,
			want:   "completed",
		},
		{
			name:   "busy status",
			status: CallStatusBusy,
			want:   "busy",
		},
		{
			name:   "failed status",
			status: CallStatusFailed,
			want:   "failed",
		},
		{
			name:   "no-answer status",
			status: CallStatusNoAnswer,
			want:   "no-answer",
		},
		{
			name:   "canceled status",
			status: CallStatusCanceled,
			want:   "canceled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.String(); got != tt.want {
				t.Errorf("CallStatus.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCallStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		name   string
		status CallStatus
		want   bool
	}{
		{
			name:   "completed is terminal",
			status: CallStatusCompleted,
			want:   true,
		},
		{
			name:   "busy is terminal",
			status: CallStatusBusy,
			want:   true,
		},
		{
			name:   "failed is terminal",
			status: CallStatusFailed,
			want:   true,
		},
		{
			name:   "no-answer is terminal",
			status: CallStatusNoAnswer,
			want:   true,
		},
		{
			name:   "canceled is terminal",
			status: CallStatusCanceled,
			want:   true,
		},
		{
			name:   "queued is not terminal",
			status: CallStatusQueued,
			want:   false,
		},
		{
			name:   "initiated is not terminal",
			status: CallStatusInitiated,
			want:   false,
		},
		{
			name:   "ringing is not terminal",
			status: CallStatusRinging,
			want:   false,
		},
		{
			name:   "in-progress is not terminal",
			status: CallStatusInProgress,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.IsTerminal(); got != tt.want {
				t.Errorf("CallStatus.IsTerminal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestErrorResponse_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *ErrorResponse
		want string
	}{
		{
			name: "auth error",
			err: &ErrorResponse{
				Code:     20003,
				Message:  "Authentication error",
				MoreInfo: "https://www.twilio.com/docs/errors/20003",
				Status:   401,
			},
			want: "Authentication error",
		},
		{
			name: "invalid number error",
			err: &ErrorResponse{
				Code:     21211,
				Message:  "Invalid 'To' phone number",
				MoreInfo: "https://www.twilio.com/docs/errors/21211",
				Status:   400,
			},
			want: "Invalid 'To' phone number",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("ErrorResponse.Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestErrorResponse_IsTransient(t *testing.T) {
	tests := []struct {
		name string
		err  *ErrorResponse
		want bool
	}{
		{
			name: "rate limit error is transient",
			err: &ErrorResponse{
				Code:    20429,
				Message: "Too many requests",
				Status:  429,
			},
			want: true,
		},
		{
			name: "server error is transient",
			err: &ErrorResponse{
				Code:    20500,
				Message: "Internal server error",
				Status:  500,
			},
			want: true,
		},
		{
			name: "service unavailable is transient",
			err: &ErrorResponse{
				Code:    20503,
				Message: "Service unavailable",
				Status:  503,
			},
			want: true,
		},
		{
			name: "auth error is not transient",
			err: &ErrorResponse{
				Code:    20003,
				Message: "Authentication error",
				Status:  401,
			},
			want: false,
		},
		{
			name: "bad request is not transient",
			err: &ErrorResponse{
				Code:    21211,
				Message: "Invalid phone number",
				Status:  400,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.IsTransient(); got != tt.want {
				t.Errorf("ErrorResponse.IsTransient() = %v, want %v", got, tt.want)
			}
		})
	}
}
