package twilio

import (
	"time"
)

// MessageRequest represents a Twilio SMS API request.
type MessageRequest struct {
	// To is the recipient phone number in E.164 format (required)
	To string `json:"To"`

	// From is the sender phone number in E.164 format (optional if MessagingServiceSid is set)
	From string `json:"From,omitempty"`

	// MessagingServiceSid is the Messaging Service SID (optional if From is set)
	MessagingServiceSid string `json:"MessagingServiceSid,omitempty"`

	// Body is the message text (required)
	Body string `json:"Body"`

	// MediaUrl is a list of media URLs for MMS (optional)
	MediaUrl []string `json:"MediaUrl,omitempty"`

	// StatusCallback is the webhook URL for delivery receipts (optional)
	StatusCallback string `json:"StatusCallback,omitempty"`

	// ValidityPeriod is the message TTL in seconds (optional, max 14400 = 4 hours)
	ValidityPeriod int `json:"ValidityPeriod,omitempty"`
}

// MessageResponse represents a Twilio SMS API response.
type MessageResponse struct {
	// SID is the unique message identifier
	SID string `json:"sid"`

	// AccountSid is the account that sent the message
	AccountSid string `json:"account_sid"`

	// MessagingServiceSid is the messaging service used (if any)
	MessagingServiceSid string `json:"messaging_service_sid,omitempty"`

	// To is the recipient phone number
	To string `json:"to"`

	// From is the sender phone number
	From string `json:"from"`

	// Body is the message text
	Body string `json:"body"`

	// Status is the message status (queued, sending, sent, delivered, failed, etc.)
	Status string `json:"status"`

	// Direction is the message direction (outbound-api, inbound, etc.)
	Direction string `json:"direction"`

	// Price is the message cost (negative value)
	Price string `json:"price"`

	// PriceUnit is the currency (e.g., "USD")
	PriceUnit string `json:"price_unit"`

	// NumSegments is the number of SMS segments
	NumSegments string `json:"num_segments"`

	// NumMedia is the number of media attachments
	NumMedia string `json:"num_media"`

	// DateCreated is when the message was created
	DateCreated time.Time `json:"date_created"`

	// DateUpdated is when the message was last updated
	DateUpdated time.Time `json:"date_updated"`

	// DateSent is when the message was sent (may be null)
	DateSent *time.Time `json:"date_sent"`

	// ErrorCode is the error code if the message failed (may be null)
	ErrorCode *int `json:"error_code"`

	// ErrorMessage is the error description if the message failed
	ErrorMessage string `json:"error_message"`

	// URI is the API resource URI
	URI string `json:"uri"`

	// SubresourceUris contains URIs for related resources
	SubresourceUris map[string]string `json:"subresource_uris"`
}

// ErrorResponse represents a Twilio API error response.
type ErrorResponse struct {
	// Code is the Twilio error code
	Code int `json:"code"`

	// Message is the error message
	Message string `json:"message"`

	// MoreInfo is a URL with more information about the error
	MoreInfo string `json:"more_info"`

	// Status is the HTTP status code
	Status int `json:"status"`
}

// Error implements the error interface.
func (e *ErrorResponse) Error() string {
	return e.Message
}

// IsPermanentError checks if the error is permanent (should not retry).
func (e *ErrorResponse) IsPermanentError() bool {
	// Permanent error codes that should not be retried
	permanentCodes := map[int]bool{
		21211: true, // Invalid 'To' phone number
		21408: true, // Permission to send SMS has not been enabled
		21610: true, // Message cannot be sent to unsubscribed recipient
		21614: true, // 'To' number is not a valid mobile number
		30003: true, // Unreachable destination handset
		30005: true, // Unknown destination handset
		30006: true, // Landline or unreachable carrier
	}

	return permanentCodes[e.Code]
}

// IsRateLimitError checks if the error is a rate limit error.
func (e *ErrorResponse) IsRateLimitError() bool {
	return e.Code == 20429 || e.Status == 429
}
