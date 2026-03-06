package webapi

import (
	"fmt"
	"strings"
	"time"
)

const (
	// DefaultAPIBase is the default Discord API base URL.
	DefaultAPIBase = "https://discord.com/api/v10"

	// DefaultTimeout is the default HTTP timeout for Discord API requests.
	DefaultTimeout = 10 * time.Second

	// DefaultMaxRetries is the default number of retries for failed requests.
	DefaultMaxRetries = 3

	// DefaultRetryBackoff is the default backoff duration between retries.
	DefaultRetryBackoff = 1 * time.Second

	// DefaultRateLimitWait is the default wait duration when rate limited.
	DefaultRateLimitWait = 5 * time.Second
)

// Config holds configuration for the Discord Web API provider.
type Config struct {
	// BotToken is the Discord bot token (required).
	// Format: Bot {token} or just the token
	BotToken string

	// DefaultChannelID is the default Discord channel ID for messages (optional).
	// Format: Discord snowflake ID (e.g., "123456789012345678")
	DefaultChannelID string

	// APIBase is the Discord API base URL (optional, defaults to v10).
	APIBase string

	// BaseURL overrides APIBase for testing purposes
	// Leave empty to use APIBase or DefaultAPIBase
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`

	// Timeout is the HTTP request timeout.
	Timeout time.Duration

	// MaxRetries is the maximum number of retries for failed requests.
	MaxRetries int

	// RetryBackoff is the initial backoff duration between retries.
	// Exponential backoff is applied: backoff * 2^retry
	RetryBackoff time.Duration

	// RateLimitWait is the duration to wait when rate limited.
	RateLimitWait time.Duration
}

// DefaultConfig returns a Config with default values.
func DefaultConfig(botToken string) *Config {
	return &Config{
		BotToken:      botToken,
		APIBase:       DefaultAPIBase,
		Timeout:       DefaultTimeout,
		MaxRetries:    DefaultMaxRetries,
		RetryBackoff:  DefaultRetryBackoff,
		RateLimitWait: DefaultRateLimitWait,
	}
}

// Validate validates the configuration.
func (c *Config) Validate() error {
	if c.BotToken == "" {
		return fmt.Errorf("bot token is required")
	}

	if err := validateBotToken(c.BotToken); err != nil {
		return fmt.Errorf("invalid bot token: %w", err)
	}

	if c.APIBase == "" {
		c.APIBase = DefaultAPIBase
	}

	// BaseURL overrides APIBase when set (for testing)
	if c.BaseURL != "" {
		c.APIBase = c.BaseURL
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

// validateBotToken validates the Discord bot token format.
func validateBotToken(token string) error {
	if token == "" {
		return fmt.Errorf("bot token cannot be empty")
	}

	// Remove "Bot " prefix if present for validation
	cleanToken := strings.TrimPrefix(token, "Bot ")
	cleanToken = strings.TrimSpace(cleanToken)

	// Discord bot tokens are typically 59+ characters
	// Format: base64-encoded user ID . timestamp . HMAC
	if len(cleanToken) < 50 {
		return fmt.Errorf("bot token is too short (minimum 50 characters)")
	}

	// Basic format check: should contain at least 2 dots (3 parts)
	parts := strings.Split(cleanToken, ".")
	if len(parts) < 3 {
		return fmt.Errorf("bot token format is invalid (should have 3 parts separated by dots)")
	}

	return nil
}
