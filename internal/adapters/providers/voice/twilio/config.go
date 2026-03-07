package twilio

import (
	"fmt"
	"strings"
	"time"
)

// Config holds Twilio Voice API configuration
type Config struct {
	// Required fields
	AccountSID string // Twilio Account SID (starts with AC, 34 chars)
	AuthToken  string // Twilio Auth Token (32 chars)
	FromNumber string // Calling phone number (E.164 format)

	// Optional fields
	BaseURL    string        // API base URL (default: https://api.twilio.com/2010-04-01)
	Timeout    time.Duration // Request timeout (default: 30s)
	MaxRetries int           // Max retry attempts (default: 3)

	// TTS Configuration
	Voice    string // Voice name (default: "alice")
	Language string // Language code (default: "en-US")

	// Webhook Configuration
	StatusCallback       string // Webhook URL for call status
	StatusCallbackMethod string // HTTP method (default: "POST")

	// Rate Limiting
	RateLimitRequests int // Requests per second (default: 30)
	RateLimitBurst    int // Burst size (default: 30)
}

// Validate checks configuration validity
func (c *Config) Validate() error {
	if c.AccountSID == "" {
		return fmt.Errorf("AccountSID is required")
	}
	if !strings.HasPrefix(c.AccountSID, "AC") {
		return fmt.Errorf("AccountSID must start with 'AC'")
	}
	if len(c.AccountSID) != 34 {
		return fmt.Errorf("AccountSID must be 34 characters, got %d", len(c.AccountSID))
	}

	if c.AuthToken == "" {
		return fmt.Errorf("AuthToken is required")
	}
	if len(c.AuthToken) != 32 {
		return fmt.Errorf("AuthToken must be 32 characters, got %d", len(c.AuthToken))
	}

	if c.FromNumber == "" {
		return fmt.Errorf("FromNumber is required")
	}
	if !strings.HasPrefix(c.FromNumber, "+") {
		return fmt.Errorf("FromNumber must be in E.164 format (start with +)")
	}
	if len(c.FromNumber) < 8 || len(c.FromNumber) > 16 {
		return fmt.Errorf("FromNumber length must be between 8 and 16 characters")
	}

	return nil
}

// SetDefaults applies default configuration values
func (c *Config) SetDefaults() {
	if c.BaseURL == "" {
		c.BaseURL = "https://api.twilio.com/2010-04-01"
	}
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}
	if c.Voice == "" {
		c.Voice = "alice"
	}
	if c.Language == "" {
		c.Language = "en-US"
	}
	if c.StatusCallbackMethod == "" {
		c.StatusCallbackMethod = "POST"
	}
	if c.RateLimitRequests == 0 {
		c.RateLimitRequests = 30
	}
	if c.RateLimitBurst == 0 {
		c.RateLimitBurst = 30
	}
}
