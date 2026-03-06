package webapi

import (
	"errors"
	"time"
)

// Config holds configuration for the Slack Web API provider.
type Config struct {
	// BotToken is the OAuth token for the Slack bot
	// Format: xoxb-XXXX-XXXX-XXXX
	BotToken string

	// DefaultChannelID is the default channel to post to if not specified
	DefaultChannelID string

	// APIBase is the base URL for the Slack API (for testing/overrides)
	// Default: https://slack.com/api
	APIBase string

	// BaseURL overrides APIBase for testing purposes
	// Leave empty to use APIBase or the default Slack API endpoint
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`

	// Timeout for HTTP requests (default: 15s)
	Timeout time.Duration

	// MaxRetries for failed requests (default: 3)
	MaxRetries int

	// RetryBackoff is the initial backoff duration for retries (default: 1s)
	RetryBackoff time.Duration

	// RateLimitWait is the time to wait when rate limited (default: 5s)
	RateLimitWait time.Duration
}

// Validate validates the configuration.
func (c *Config) Validate() error {
	if c.BotToken == "" {
		return errors.New("bot token is required")
	}

	if !validateBotToken(c.BotToken) {
		return errors.New("invalid bot token format")
	}

	// Set defaults
	if c.Timeout == 0 {
		c.Timeout = 15 * time.Second
	}

	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}

	if c.RetryBackoff == 0 {
		c.RetryBackoff = 1 * time.Second
	}

	if c.RateLimitWait == 0 {
		c.RateLimitWait = 5 * time.Second
	}

	if c.APIBase == "" {
		c.APIBase = "https://slack.com/api"
	}

	// BaseURL overrides APIBase when set (for testing)
	if c.BaseURL != "" {
		c.APIBase = c.BaseURL
	}

	return nil
}

// DefaultConfig returns a configuration with default values.
func DefaultConfig(botToken string) *Config {
	return &Config{
		BotToken:      botToken,
		Timeout:       15 * time.Second,
		MaxRetries:    3,
		RetryBackoff:  1 * time.Second,
		RateLimitWait: 5 * time.Second,
	}
}

// validateBotToken validates the bot token format.
func validateBotToken(token string) bool {
	// Bot tokens start with xoxb-
	if len(token) < 6 || token[:5] != "xoxb-" {
		return false
	}
	return true
}
