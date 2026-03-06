package plivo

import (
	"errors"
	"time"
)

// Config holds the configuration for the Plivo SMS provider.
type Config struct {
	// AuthID is the Plivo Auth ID (required)
	AuthID string

	// AuthToken is the Plivo Auth Token (required)
	AuthToken string

	// FromNumber is the sender phone number in E.164 format (required)
	// Must be a Plivo phone number or short code
	FromNumber string

	// BaseURL is the Plivo API base URL (optional, defaults to production)
	BaseURL string

	// Timeout is the HTTP client timeout (optional, defaults to 30s)
	Timeout time.Duration

	// StatusCallbackURL is the webhook URL for delivery reports (optional)
	StatusCallbackURL string

	// MaxRetries is the maximum number of retry attempts (optional, defaults to 3)
	MaxRetries int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig(authID, authToken, fromNumber string) *Config {
	return &Config{
		AuthID:     authID,
		AuthToken:  authToken,
		FromNumber: fromNumber,
		BaseURL:    "https://api.plivo.com/v1",
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.AuthID == "" {
		return errors.New("plivo: auth_id is required")
	}
	if c.AuthToken == "" {
		return errors.New("plivo: auth_token is required")
	}
	if c.FromNumber == "" {
		return errors.New("plivo: from_number is required")
	}
	if len(c.FromNumber) > 16 {
		return errors.New("plivo: from_number too long (max 16 characters)")
	}
	if c.BaseURL == "" {
		c.BaseURL = "https://api.plivo.com/v1"
	}
	if c.Timeout <= 0 {
		c.Timeout = 30 * time.Second
	}
	if c.MaxRetries < 0 {
		c.MaxRetries = 3
	}
	return nil
}
