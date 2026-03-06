package nexmo

// MessageRequest represents a Nexmo SMS API request.
type MessageRequest struct {
	APIKey          string `json:"api_key"`
	APISecret       string `json:"api_secret"`
	From            string `json:"from"`
	To              string `json:"to"`
	Text            string `json:"text,omitempty"`
	Type            string `json:"type,omitempty"`
	StatusReportReq int    `json:"status-report-req,omitempty"`
	Callback        string `json:"callback,omitempty"`
	ClientRef       string `json:"client-ref,omitempty"`
	TTL             int64  `json:"ttl,omitempty"`
}

// MessageResponse represents a Nexmo SMS API response.
type MessageResponse struct {
	MessageCount string          `json:"message-count"`
	Messages     []MessageStatus `json:"messages"`
}

// MessageStatus represents the status of a single message part.
type MessageStatus struct {
	To               string `json:"to"`
	MessageID        string `json:"message-id"`
	Status           string `json:"status"`
	RemainingBalance string `json:"remaining-balance"`
	MessagePrice     string `json:"message-price"`
	Network          string `json:"network"`
	ClientRef        string `json:"client-ref,omitempty"`
	ErrorText        string `json:"error-text,omitempty"`
}

// IsSuccess checks if the message was sent successfully.
func (m *MessageStatus) IsSuccess() bool {
	return m.Status == "0"
}

// ErrorResponse represents a Nexmo API error response.
type ErrorResponse struct {
	Status    string `json:"status"`
	ErrorText string `json:"error-text"`
}

// Error implements the error interface.
func (e *ErrorResponse) Error() string {
	return e.ErrorText
}

// IsPermanentError checks if the error is permanent (should not retry).
func (e *ErrorResponse) IsPermanentError() bool {
	permanentStatuses := map[string]bool{
		"3":  true, // Invalid to parameter
		"4":  true, // Invalid from parameter
		"5":  true, // Invalid body
		"6":  true, // Invalid message type
		"7":  true, // Invalid signature
		"14": true, // Invalid sender address
		"15": true, // Invalid TTL
		"22": true, // Invalid message class
	}
	return permanentStatuses[e.Status]
}

// IsRateLimitError checks if the error is a rate limit error.
func (e *ErrorResponse) IsRateLimitError() bool {
	return e.Status == "1" // Throttled
}
