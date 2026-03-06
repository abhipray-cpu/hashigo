package sendgrid

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

// Config holds the configuration for the SendGrid provider.
type Config struct {
	// APIKey is the SendGrid API key (required)
	APIKey string

	// From is the default sender email address (required)
	From string

	// FromName is the default sender display name (optional)
	FromName string

	// BaseURL overrides the default SendGrid API endpoint. Used for testing (e.g. WireMock).
	// Leave empty to use the production endpoint (https://api.sendgrid.com/v3/mail/send).
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`

	// Timeout is the HTTP request timeout
	// Default: 30 seconds if not set
	Timeout time.Duration

	// MaxAttachmentSize is the maximum total size of attachments in bytes (optional)
	// Default: 0 (no limit, SendGrid limit is 30MB)
	MaxAttachmentSize int64
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	// Trim whitespace
	c.APIKey = strings.TrimSpace(c.APIKey)
	c.From = strings.TrimSpace(c.From)
	c.FromName = strings.TrimSpace(c.FromName)

	// Validate required fields
	if c.APIKey == "" {
		return errors.New("API key is required")
	}

	if c.From == "" {
		return errors.New("from address is required")
	}

	// Validate From email format
	if _, err := mail.ParseAddress(c.From); err != nil {
		return errors.New("from address must be a valid email")
	}

	// Validate timeout
	if c.Timeout < 0 {
		return errors.New("timeout must be positive")
	}

	// Set default timeout if not specified
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	return nil
}
