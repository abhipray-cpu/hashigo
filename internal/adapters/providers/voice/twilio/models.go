package twilio

import "time"

// CallRequest represents Twilio call creation request
type CallRequest struct {
	To                   string `json:"To"`
	From                 string `json:"From"`
	Twiml                string `json:"Twiml,omitempty"`
	StatusCallback       string `json:"StatusCallback,omitempty"`
	StatusCallbackMethod string `json:"StatusCallbackMethod,omitempty"`
}

// CallResponse represents Twilio call creation response
type CallResponse struct {
	Sid         string     `json:"sid"`
	Status      CallStatus `json:"status"`
	To          string     `json:"to"`
	From        string     `json:"from"`
	Direction   string     `json:"direction"`
	DateCreated time.Time  `json:"date_created"`
	Price       string     `json:"price,omitempty"`
	PriceUnit   string     `json:"price_unit,omitempty"`
}

// CallStatus represents possible call statuses
type CallStatus string

const (
	CallStatusQueued     CallStatus = "queued"
	CallStatusInitiated  CallStatus = "initiated"
	CallStatusRinging    CallStatus = "ringing"
	CallStatusInProgress CallStatus = "in-progress"
	CallStatusCompleted  CallStatus = "completed"
	CallStatusBusy       CallStatus = "busy"
	CallStatusFailed     CallStatus = "failed"
	CallStatusNoAnswer   CallStatus = "no-answer"
	CallStatusCanceled   CallStatus = "canceled"
)

// String returns the string representation of call status
func (cs CallStatus) String() string {
	return string(cs)
}

// IsTerminal checks if the call status is terminal
func (cs CallStatus) IsTerminal() bool {
	switch cs {
	case CallStatusCompleted, CallStatusBusy, CallStatusFailed, CallStatusNoAnswer, CallStatusCanceled:
		return true
	default:
		return false
	}
}

// ErrorResponse represents Twilio API error
type ErrorResponse struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	MoreInfo string `json:"more_info"`
	Status   int    `json:"status"`
}

// Error implements the error interface
func (e *ErrorResponse) Error() string {
	return e.Message
}

// IsTransient checks if error is retryable
func (e *ErrorResponse) IsTransient() bool {
	// Retry on rate limit and server errors
	return e.Status == 429 || e.Status >= 500
}
