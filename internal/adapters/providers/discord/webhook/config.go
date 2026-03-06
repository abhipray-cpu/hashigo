package webhook

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultTimeout is the default HTTP timeout for Discord webhook requests.
	DefaultTimeout = 10 * time.Second

	// DefaultMaxRetries is the default number of retries for failed requests.
	DefaultMaxRetries = 3

	// DefaultRetryBackoff is the default backoff duration between retries.
	DefaultRetryBackoff = 1 * time.Second

	// DefaultRateLimitWait is the default wait duration when rate limited.
	DefaultRateLimitWait = 5 * time.Second
)

// Config holds configuration for the Discord webhook provider.
type Config struct {
	// WebhookURL is the Discord webhook URL (required).
	// Format: https://discord.com/api/webhooks/{webhook.id}/{webhook.token}
	WebhookURL string

	// Timeout is the HTTP request timeout.
	Timeout time.Duration

	// MaxRetries is the maximum number of retries for failed requests.
	MaxRetries int

	// RetryBackoff is the initial backoff duration between retries.
	// Exponential backoff is applied: backoff * 2^retry
	RetryBackoff time.Duration

	// RateLimitWait is the duration to wait when rate limited.
	RateLimitWait time.Duration

	// Username is the default username override for webhook messages (optional).
	Username string

	// AvatarURL is the default avatar URL override for webhook messages (optional).
	AvatarURL string
}

// DefaultConfig returns a Config with default values.
func DefaultConfig(webhookURL string) *Config {
	return &Config{
		WebhookURL:    webhookURL,
		Timeout:       DefaultTimeout,
		MaxRetries:    DefaultMaxRetries,
		RetryBackoff:  DefaultRetryBackoff,
		RateLimitWait: DefaultRateLimitWait,
	}
}

// Validate validates the configuration.
func (c *Config) Validate() error {
	if c.WebhookURL == "" {
		return fmt.Errorf("webhook URL is required")
	}

	if err := validateWebhookURL(c.WebhookURL); err != nil {
		return fmt.Errorf("invalid webhook URL: %w", err)
	}

	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}

	if c.MaxRetries < 0 {
		c.MaxRetries = DefaultMaxRetries
	}

	if c.RetryBackoff <= 0 {
		c.RetryBackoff = DefaultRetryBackoff
	}

	if c.RateLimitWait <= 0 {
		c.RateLimitWait = DefaultRateLimitWait
	}

	return nil
}

// validateWebhookURL validates the Discord webhook URL format.
func validateWebhookURL(webhookURL string) error {
	if webhookURL == "" {
		return fmt.Errorf("webhook URL cannot be empty")
	}

	// Parse URL
	parsedURL, err := url.Parse(webhookURL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}

	// Check scheme
	if parsedURL.Scheme != "https" && parsedURL.Scheme != "http" {
		return fmt.Errorf("webhook URL must use http or https scheme")
	}

	// Check host (allow both discord.com and discordapp.com for compatibility)
	// Also allow localhost and 127.0.0.1 for testing
	host := strings.ToLower(parsedURL.Host)
	isDiscordHost := strings.HasSuffix(host, "discord.com") || strings.HasSuffix(host, "discordapp.com")
	isLocalHost := strings.HasPrefix(host, "localhost") || strings.HasPrefix(host, "127.0.0.1")

	if !isDiscordHost && !isLocalHost {
		return fmt.Errorf("webhook URL must be a Discord webhook (discord.com or discordapp.com)")
	}

	// Check path format: /api/webhooks/{id}/{token}
	// Only validate this for actual Discord hosts, not test servers
	if isDiscordHost {
		pathParts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
		if len(pathParts) < 4 || pathParts[0] != "api" || pathParts[1] != "webhooks" {
			return fmt.Errorf("webhook URL must follow format: /api/webhooks/{id}/{token}")
		}
	}

	return nil
}
