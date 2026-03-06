package signed

import (
	"encoding/json"
	"errors"
	"time"
)

// WebhookPayload represents the data sent to a signed webhook endpoint
type WebhookPayload struct {
	// Title of the notification
	Title string `json:"title,omitempty"`

	// Message body
	Message string `json:"message"`

	// Priority level (high, medium, low)
	Priority string `json:"priority,omitempty"`

	// Timestamp when the notification was created
	Timestamp time.Time `json:"timestamp"`

	// Data contains additional metadata
	Data map[string]interface{} `json:"data,omitempty"`
}

// Validate checks if the webhook payload is valid
func (w *WebhookPayload) Validate() error {
	if w.Message == "" {
		return errors.New("message is required")
	}
	return nil
}

// ToJSON serializes the webhook payload to JSON
func (w *WebhookPayload) ToJSON() ([]byte, error) {
	return json.Marshal(w)
}

// FromJSON deserializes JSON data into a webhook payload
func (w *WebhookPayload) FromJSON(data []byte) error {
	return json.Unmarshal(data, w)
}

// WebhookResponse represents the response from a webhook endpoint
type WebhookResponse struct {
	// StatusCode is the HTTP status code
	StatusCode int

	// Body is the response body
	Body []byte

	// Headers contains response headers
	Headers map[string][]string
}

// WebhookMetrics tracks webhook client metrics
type WebhookMetrics struct {
	// TotalRequests is the total number of webhook requests sent
	TotalRequests int64

	// SuccessfulRequests is the number of successful webhook requests
	SuccessfulRequests int64

	// FailedRequests is the number of failed webhook requests
	FailedRequests int64

	// AverageResponseTime is the average response time in milliseconds
	AverageResponseTime float64

	// LastRequestTime is the timestamp of the last request
	LastRequestTime time.Time
}
