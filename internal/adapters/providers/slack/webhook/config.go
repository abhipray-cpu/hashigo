package webhook

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

// Config holds configuration for the Slack webhook provider.
type Config struct {
	// WebhookURL is the Slack incoming webhook URL
	// Format: https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX
	WebhookURL string

	// Timeout for HTTP requests (default: 10s)
	Timeout time.Duration

	// MaxRetries for failed requests (default: 3)
	MaxRetries int

	// RetryBackoff is the initial backoff duration for retries (default: 1s)
	RetryBackoff time.Duration
}

// Validate validates the configuration.
func (c *Config) Validate() error {
	if c.WebhookURL == "" {
		return errors.New("webhook URL is required")
	}

	// Validate webhook URL format
	parsedURL, err := url.Parse(c.WebhookURL)
	if err != nil {
		return fmt.Errorf("invalid webhook URL: %w", err)
	}

	// Require HTTPS for production, allow HTTP for localhost testing
	if parsedURL.Scheme != "https" && parsedURL.Scheme != "http" {
		return errors.New("webhook URL scheme must be HTTP or HTTPS")
	}

	// For production URLs, require HTTPS and hooks.slack.com
	if parsedURL.Host == "hooks.slack.com" && parsedURL.Scheme != "https" {
		return errors.New("webhook URL must use HTTPS for hooks.slack.com")
	}

	// For testing, allow any host with http, but production Slack URLs must be HTTPS
	if parsedURL.Scheme == "https" && parsedURL.Host != "hooks.slack.com" {
		return errors.New("webhook URL must be from hooks.slack.com for HTTPS URLs")
	}

	// Set defaults
	if c.Timeout == 0 {
		c.Timeout = 10 * time.Second
	}

	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}

	if c.RetryBackoff == 0 {
		c.RetryBackoff = 1 * time.Second
	}

	return nil
}

// DefaultConfig returns a configuration with default values.
func DefaultConfig(webhookURL string) *Config {
	return &Config{
		WebhookURL:   webhookURL,
		Timeout:      10 * time.Second,
		MaxRetries:   3,
		RetryBackoff: 1 * time.Second,
	}
}
