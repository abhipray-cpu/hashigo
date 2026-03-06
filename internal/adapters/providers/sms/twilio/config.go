package twilio

import (
	"errors"
	"time"
)

// Config holds the configuration for the Twilio SMS provider.
type Config struct {
	// AccountSID is your Twilio Account SID (required)
	AccountSID string `json:"account_sid"`

	// AuthToken is your Twilio Auth Token (required)
	AuthToken string `json:"auth_token"`

	// FromNumber is the default sender phone number in E.164 format (optional if MessagingServiceSID is set)
	FromNumber string `json:"from_number,omitempty"`

	// MessagingServiceSID is the Messaging Service SID for phone number pools (optional)
	MessagingServiceSID string `json:"messaging_service_sid,omitempty"`

	// StatusCallbackURL is the default webhook URL for delivery receipts (optional)
	StatusCallbackURL string `json:"status_callback_url,omitempty"`

	// BaseURL overrides the default Twilio API endpoint. Used for testing (e.g. WireMock).
	// Leave empty to use the production endpoint (https://api.twilio.com/2010-04-01).
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`

	// Timeout is the HTTP client timeout for API requests
	Timeout time.Duration `json:"timeout"`

	// MaxRetries is the maximum number of retry attempts for failed API calls
	MaxRetries int `json:"max_retries"`

	// RetryDelay is the initial delay between retry attempts
	RetryDelay time.Duration `json:"retry_delay"`

	// MaxConcurrent is the maximum number of concurrent API requests
	MaxConcurrent int `json:"max_concurrent"`

	// RequestsPerSecond is the rate limit for API requests
	RequestsPerSecond int `json:"requests_per_second"`
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.AccountSID == "" {
		return errors.New("twilio: account_sid is required")
	}

	if c.AuthToken == "" {
		return errors.New("twilio: auth_token is required")
	}

	// Either FromNumber or MessagingServiceSID must be provided
	if c.FromNumber == "" && c.MessagingServiceSID == "" {
		return errors.New("twilio: either from_number or messaging_service_sid is required")
	}

	// Set defaults
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}

	if c.RetryDelay == 0 {
		c.RetryDelay = time.Second
	}

	if c.MaxConcurrent == 0 {
		c.MaxConcurrent = 10
	}

	if c.RequestsPerSecond == 0 {
		c.RequestsPerSecond = 10
	}

	return nil
}

// DefaultConfig returns a Config with default values.
func DefaultConfig(accountSID, authToken, fromNumber string) *Config {
	return &Config{
		AccountSID:        accountSID,
		AuthToken:         authToken,
		FromNumber:        fromNumber,
		Timeout:           30 * time.Second,
		MaxRetries:        3,
		RetryDelay:        time.Second,
		MaxConcurrent:     10,
		RequestsPerSecond: 10,
	}
}
