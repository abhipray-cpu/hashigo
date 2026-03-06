package vonage

import (
	"fmt"
)

// NCCO represents a Vonage Call Control Object (voice script)
type NCCO struct {
	Actions []Action `json:"actions"`
}

// Action represents a single action in an NCCO
type Action interface{}

// TalkAction represents a text-to-speech action
type TalkAction struct {
	Action         string `json:"action"`
	Text           string `json:"text"`
	VoiceName      string `json:"voiceName,omitempty"`
	BargeIn        bool   `json:"bargeIn,omitempty"`
	Loop           int    `json:"loop,omitempty"`
	Style          int    `json:"style,omitempty"`
	PremiumEnabled bool   `json:"premiumEnabled,omitempty"`
	TextType       string `json:"textType,omitempty"`
}

// StreamAction represents a play audio stream action
type StreamAction struct {
	Action    string   `json:"action"`
	StreamURL []string `json:"streamUrl"`
	Loop      int      `json:"loop,omitempty"`
	BargeIn   bool     `json:"bargeIn,omitempty"`
}

// PauseAction represents a pause in the call script
type PauseAction struct {
	Action   string `json:"action"`
	Duration int    `json:"duration"`
}

// CallRequest represents a request to make a voice call
type CallRequest struct {
	To                       string                    `json:"to"`
	From                     string                    `json:"from"`
	NCCO                     NCCO                      `json:"ncco"`
	EventURL                 []string                  `json:"eventUrl,omitempty"`
	EventMethod              string                    `json:"eventMethod,omitempty"`
	MachineDetection         string                    `json:"machineDetection,omitempty"`
	MachineTimeout           int                       `json:"machineTimeout,omitempty"`
	AdvancedMachineDetection *AdvancedMachineDetection `json:"advancedMachineDetection,omitempty"`
	RandomFromNumber         bool                      `json:"randomFromNumber,omitempty"`
}

// AdvancedMachineDetection represents advanced machine detection settings
type AdvancedMachineDetection struct {
	Behavior string `json:"behavior"`
}

// CallResponse represents a response from the Vonage Voice API
type CallResponse struct {
	RequestUUID      string `json:"request_uuid"`
	Status           string `json:"status"`
	Direction        string `json:"direction,omitempty"`
	ConversationUUID string `json:"conversation_uuid,omitempty"`
	To               string `json:"to,omitempty"`
	From             string `json:"from,omitempty"`
	Price            string `json:"price,omitempty"`
	Duration         int    `json:"duration,omitempty"`
	Network          string `json:"network,omitempty"`
}

// CallStatus represents the status of a voice call
type CallStatus string

// Call status constants
const (
	CallStatusPending         CallStatus = "pending"
	CallStatusInProgress      CallStatus = "in-progress"
	CallStatusCompleted       CallStatus = "completed"
	CallStatusFailed          CallStatus = "failed"
	CallStatusBusy            CallStatus = "busy"
	CallStatusNoAnswer        CallStatus = "no-answer"
	CallStatusCanceled        CallStatus = "canceled"
	CallStatusRejected        CallStatus = "rejected"
	CallStatusMachineDetected CallStatus = "machine-detected"
)

// String returns the string representation of CallStatus
func (cs CallStatus) String() string {
	return string(cs)
}

// IsTerminal returns true if the call status is a terminal state
func (cs CallStatus) IsTerminal() bool {
	switch cs {
	case CallStatusCompleted, CallStatusFailed, CallStatusBusy,
		CallStatusNoAnswer, CallStatusCanceled, CallStatusRejected:
		return true
	default:
		return false
	}
}

// ErrorResponse represents an error response from Vonage API
type ErrorResponse struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Detail    string `json:"detail"`
	Instance  string `json:"instance"`
	ErrorCode int    `json:"error_code,omitempty"`
	Code      int    `json:"code,omitempty"`
	Status    int    `json:"status,omitempty"`
	Message   string `json:"message,omitempty"`
}

// Error implements the error interface
func (er *ErrorResponse) Error() string {
	if er.Title != "" {
		return fmt.Sprintf("vonage error: %s - %s", er.Title, er.Detail)
	}
	if er.Message != "" {
		return fmt.Sprintf("vonage error: %s", er.Message)
	}
	return "vonage error: unknown error"
}

// IsTransient returns true if the error is transient (can be retried)
func (er *ErrorResponse) IsTransient() bool {
	// Transient errors: rate limit (429) and server errors (5xx)
	statusCode := er.Code
	if statusCode == 0 {
		statusCode = er.Status
	}
	if statusCode == 0 && er.ErrorCode != 0 {
		// Map Vonage error codes to HTTP status codes
		// 1: Throttled - similar to 429
		if er.ErrorCode == 1 {
			return true
		}
		// 6-99: Server error
		if er.ErrorCode >= 6 && er.ErrorCode <= 99 {
			return true
		}
	}
	return statusCode == 429 || (statusCode >= 500 && statusCode < 600)
}
