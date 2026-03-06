package webapi

import "fmt"

// Message represents a Teams Bot API message
type Message struct {
	Type        string       `json:"type,omitempty"`
	Text        string       `json:"text,omitempty"`
	TextFormat  string       `json:"textFormat,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
	Entities    []Entity     `json:"entities,omitempty"`
}

// Attachment represents a message attachment (like Adaptive Cards)
type Attachment struct {
	ContentType string      `json:"contentType"`
	ContentURL  string      `json:"contentUrl,omitempty"`
	Content     interface{} `json:"content,omitempty"`
}

// Entity represents additional message metadata
type Entity struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}

// MessageResponse represents the API response after sending a message
type MessageResponse struct {
	ID string `json:"id"`
}

// TeamsErrorResponse represents an error from the Teams API
type TeamsErrorResponse struct {
	StatusCode   int `json:"-"`
	ErrorDetails struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// Error implements the error interface
func (e *TeamsErrorResponse) Error() string {
	return fmt.Sprintf("teams api error (status %d, code: %s): %s",
		e.StatusCode, e.ErrorDetails.Code, e.ErrorDetails.Message)
}

// ClientMetrics represents client performance metrics
type ClientMetrics struct {
	TotalRequests      int64
	SuccessfulRequests int64
	FailedRequests     int64
}

// AdaptiveCard represents an Adaptive Card structure
type AdaptiveCard struct {
	Type    string        `json:"type"`
	Version string        `json:"version"`
	Body    []interface{} `json:"body,omitempty"`
	Actions []interface{} `json:"actions,omitempty"`
}

// TextBlock is an Adaptive Card text block
type TextBlock struct {
	Type   string `json:"type"`
	Text   string `json:"text"`
	Size   string `json:"size,omitempty"`
	Weight string `json:"weight,omitempty"`
	Color  string `json:"color,omitempty"`
	Wrap   bool   `json:"wrap,omitempty"`
}

// FactSet is an Adaptive Card fact set
type FactSet struct {
	Type  string `json:"type"`
	Facts []Fact `json:"facts"`
}

// Fact represents a key-value pair in a FactSet
type Fact struct {
	Title string `json:"title"`
	Value string `json:"value"`
}

// ActionOpenURL is an Adaptive Card action that opens a URL
type ActionOpenURL struct {
	Type  string `json:"type"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// ActionSubmit is an Adaptive Card action that submits data
type ActionSubmit struct {
	Type  string      `json:"type"`
	Title string      `json:"title"`
	Data  interface{} `json:"data,omitempty"`
}
