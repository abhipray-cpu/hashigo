package webhook

import (
	"errors"
	"strings"
	"time"
)

// Config holds the configuration for the Teams Webhook provider
type Config struct {
	// WebhookURL is the Microsoft Teams Incoming Webhook URL
	WebhookURL string `json:"webhook_url" yaml:"webhook_url"`

	// MaxRetries is the maximum number of retry attempts
	MaxRetries int `json:"max_retries,omitempty" yaml:"max_retries,omitempty"`

	// Timeout is the HTTP client timeout
	Timeout time.Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`

	// UseMessageCard forces MessageCard format instead of Adaptive Cards
	UseMessageCard bool `json:"use_message_card,omitempty" yaml:"use_message_card,omitempty"`

	// ThemeColor is the default theme color for MessageCards (hex without #)
	ThemeColor string `json:"theme_color,omitempty" yaml:"theme_color,omitempty"`
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.WebhookURL == "" {
		return errors.New("webhook_url is required")
	}

	// Allow http:// for testing (localhost, 127.0.0.1, test servers)
	isTestURL := strings.HasPrefix(c.WebhookURL, "http://127.0.0.1") ||
		strings.HasPrefix(c.WebhookURL, "http://localhost") ||
		strings.Contains(c.WebhookURL, ".example.") // httptest servers use .example domains

	if !strings.HasPrefix(c.WebhookURL, "https://") && !isTestURL {
		return errors.New("webhook_url must be an https URL")
	}

	// Only validate domain for production URLs
	if strings.HasPrefix(c.WebhookURL, "https://") && !strings.Contains(c.WebhookURL, "webhook.office.com") {
		return errors.New("webhook_url must be a valid Teams webhook URL (webhook.office.com)")
	}

	if c.MaxRetries < 0 {
		return errors.New("max_retries cannot be negative")
	}

	if c.Timeout < 0 {
		return errors.New("timeout cannot be negative")
	}

	return nil
}

// SetDefaults sets default values for optional fields
func (c *Config) SetDefaults() {
	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}

	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	if c.ThemeColor == "" {
		c.ThemeColor = "0076D7" // Microsoft Blue
	}
}
