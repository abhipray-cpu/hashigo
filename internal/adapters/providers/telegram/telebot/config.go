package telebot

import (
	"fmt"
	"time"
)

// Config holds configuration for Telebot framework provider
type Config struct {
	// BotToken is the Telegram bot token obtained from BotFather (required)
	BotToken string `json:"bot_token" yaml:"bot_token"`

	// BaseURL is the Telegram API base URL (default: https://api.telegram.org)
	BaseURL string `json:"base_url" yaml:"base_url"`

	// Timeout is the HTTP client timeout (default: 30s)
	Timeout time.Duration `json:"timeout" yaml:"timeout"`

	// PollTimeout is the long polling timeout (default: 10s)
	PollTimeout time.Duration `json:"poll_timeout" yaml:"poll_timeout"`

	// MaxRetries is the maximum number of retries for failed requests (default: 3)
	MaxRetries int `json:"max_retries" yaml:"max_retries"`

	// RateLimitRequests is the number of requests per second (default: 30)
	RateLimitRequests int `json:"rate_limit_requests" yaml:"rate_limit_requests"`

	// RateLimitBurst is the burst size for rate limiting (default: 30)
	RateLimitBurst int `json:"rate_limit_burst" yaml:"rate_limit_burst"`

	// DisableNotification sends messages silently (default: false)
	DisableNotification bool `json:"disable_notification" yaml:"disable_notification"`

	// EnableWebhook enables webhook mode instead of polling (default: false)
	EnableWebhook bool `json:"enable_webhook" yaml:"enable_webhook"`

	// WebhookURL is the URL for webhook callbacks (required if EnableWebhook=true)
	WebhookURL string `json:"webhook_url" yaml:"webhook_url"`

	// WebhookSecret is the secret token for webhook validation
	WebhookSecret string `json:"webhook_secret" yaml:"webhook_secret"`

	// Updates channel buffer size (default: 100)
	UpdatesBufferSize int `json:"updates_buffer_size" yaml:"updates_buffer_size"`
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.BotToken == "" {
		return fmt.Errorf("bot_token is required")
	}

	// Basic bot token format validation
	if len(c.BotToken) < 45 || !containsColon(c.BotToken) {
		return fmt.Errorf("invalid bot_token format: must be in format 'number:alphanumeric'")
	}

	if c.BaseURL == "" {
		return fmt.Errorf("base_url cannot be empty")
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive, got: %v", c.Timeout)
	}

	if c.PollTimeout < 0 {
		return fmt.Errorf("poll_timeout cannot be negative, got: %v", c.PollTimeout)
	}

	if c.MaxRetries < 0 {
		return fmt.Errorf("max_retries cannot be negative, got: %d", c.MaxRetries)
	}

	if c.RateLimitRequests <= 0 {
		return fmt.Errorf("rate_limit_requests must be positive, got: %d", c.RateLimitRequests)
	}

	if c.RateLimitBurst <= 0 {
		return fmt.Errorf("rate_limit_burst must be positive, got: %d", c.RateLimitBurst)
	}

	if c.EnableWebhook && c.WebhookURL == "" {
		return fmt.Errorf("webhook_url is required when enable_webhook is true")
	}

	if c.UpdatesBufferSize < 0 {
		return fmt.Errorf("updates_buffer_size cannot be negative, got: %d", c.UpdatesBufferSize)
	}

	return nil
}

// SetDefaults sets default values for the configuration
func (c *Config) SetDefaults() {
	if c.BaseURL == "" {
		c.BaseURL = "https://api.telegram.org"
	}

	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	if c.PollTimeout == 0 {
		c.PollTimeout = 10 * time.Second
	}

	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}

	if c.RateLimitRequests == 0 {
		c.RateLimitRequests = 30 // 30 requests per second as per Telegram limits
	}

	if c.RateLimitBurst == 0 {
		c.RateLimitBurst = 30
	}

	if c.UpdatesBufferSize == 0 {
		c.UpdatesBufferSize = 100
	}
}

// containsColon checks if string contains a colon
func containsColon(s string) bool {
	for _, r := range s {
		if r == ':' {
			return true
		}
	}
	return false
}
