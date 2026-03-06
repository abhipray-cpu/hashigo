package twilio

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// WhatsAppMessage represents a Twilio WhatsApp message
type WhatsAppMessage struct {
	From                string            // whatsapp:+14155238886
	To                  string            // whatsapp:+15005550006
	Body                string            // Message text
	ContentSid          string            // Template ID (optional)
	ContentVariables    map[string]string // Template variables
	MediaURL            []string          // Media attachments
	StatusCallback      string            // Callback URL for status updates
	MessagingServiceSid string            // Optional messaging service
}

// Validate checks if the message has required fields
func (m *WhatsAppMessage) Validate() error {
	if m.From == "" {
		return errors.New("from is required")
	}
	if m.To == "" {
		return errors.New("to is required")
	}

	// Validate From format
	if !strings.HasPrefix(m.From, "whatsapp:") {
		return errors.New("from must start with 'whatsapp:'")
	}

	// Validate To format
	if !strings.HasPrefix(m.To, "whatsapp:") {
		return errors.New("to must start with 'whatsapp:'")
	}

	// Either Body or ContentSid must be present
	if m.Body == "" && m.ContentSid == "" {
		return errors.New("either body or content_sid is required")
	}

	// Validate phone numbers in From and To
	fromPhone := strings.TrimPrefix(m.From, "whatsapp:")
	if err := ValidateE164(fromPhone); err != nil {
		return fmt.Errorf("invalid from phone: %w", err)
	}

	toPhone := strings.TrimPrefix(m.To, "whatsapp:")
	if err := ValidateE164(toPhone); err != nil {
		return fmt.Errorf("invalid to phone: %w", err)
	}

	return nil
}

// WhatsAppResponse represents Twilio API response
type WhatsAppResponse struct {
	Sid          string     `json:"sid"`
	Status       string     `json:"status"`
	ErrorCode    *int       `json:"error_code"`
	ErrorMessage string     `json:"error_message"`
	DateCreated  *time.Time `json:"date_created"`
	From         string     `json:"from"`
	To           string     `json:"to"`
	Body         string     `json:"body"`
	NumMedia     string     `json:"num_media,omitempty"`
	NumSegments  string     `json:"num_segments,omitempty"`
	Direction    string     `json:"direction,omitempty"`
	Price        *string    `json:"price,omitempty"`
	PriceUnit    string     `json:"price_unit,omitempty"`
}

// IsSuccess checks if the response indicates success
func (r *WhatsAppResponse) IsSuccess() bool {
	return r.ErrorCode == nil && r.Sid != ""
}

// TwilioError represents API error response
type TwilioError struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	MoreInfo string `json:"more_info"`
	Status   int    `json:"status"`
}

// Error implements the error interface
func (e *TwilioError) Error() string {
	return fmt.Sprintf("twilio error %d: %s", e.Code, e.Message)
}

// WhatsAppMetrics tracks provider metrics
type WhatsAppMetrics struct {
	TotalMessages     int64
	SentMessages      int64
	DeliveredMessages int64
	FailedMessages    int64
	AverageLatency    float64
	LastMessageTime   time.Time
}

// E.164 phone number regex pattern (minimum 8 digits, maximum 15)
var e164Regex = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)

// ValidateE164 checks if phone is in E.164 format
func ValidateE164(phone string) error {
	// Remove any whitespace
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.TrimSpace(phone)

	// Must start with +
	if !strings.HasPrefix(phone, "+") {
		return errors.New("phone must start with +")
	}

	// Validate with regex
	if !e164Regex.MatchString(phone) {
		return errors.New("invalid E.164 phone number format")
	}

	return nil
}

// FormatWhatsAppPhone ensures E.164 format with whatsapp: prefix
func FormatWhatsAppPhone(phone string) (string, error) {
	// Remove any whitespace
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.TrimSpace(phone)

	// Remove whatsapp: prefix if already present
	phone = strings.TrimPrefix(phone, "whatsapp:")

	// Add + if missing
	if !strings.HasPrefix(phone, "+") {
		phone = "+" + phone
	}

	// Validate E.164 format
	if err := ValidateE164(phone); err != nil {
		return "", err
	}

	// Add whatsapp: prefix
	return "whatsapp:" + phone, nil
}
