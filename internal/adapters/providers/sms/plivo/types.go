package plivo

// MessageRequest represents a Plivo SMS message request.
type MessageRequest struct {
	// Src is the sender phone number (E.164 format)
	Src string `json:"src"`

	// Dst is the destination phone number (E.164 format)
	Dst string `json:"dst"`

	// Text is the message content
	Text string `json:"text"`

	// Type is the message type (SMS or MMS, optional)
	Type string `json:"type,omitempty"`

	// URL is the callback URL for delivery reports (optional)
	URL string `json:"url,omitempty"`

	// Method is the HTTP method for the callback (optional, defaults to POST)
	Method string `json:"method,omitempty"`

	// Log is whether to log the message (optional, defaults to true)
	Log bool `json:"log,omitempty"`

	// Powerpack UUID (optional, alternative to Src)
	PowerpackUUID string `json:"powerpack_uuid,omitempty"`
}

// MessageResponse represents a Plivo SMS API response.
type MessageResponse struct {
	// APIId is the unique identifier for the API request
	APIID string `json:"api_id"`

	// Message is the response message
	Message string `json:"message"`

	// MessageUUIDs is the list of message UUIDs
	MessageUUIDs []string `json:"message_uuid"`

	// Error is the error message if the request failed
	Error string `json:"error,omitempty"`
}

// ErrorResponse represents a Plivo API error response.
type ErrorResponse struct {
	// APIID is the unique identifier for the API request
	APIID string `json:"api_id"`

	// Error is the error message
	Error string `json:"error"`
}
