package ably

import (
	"fmt"
	"time"
)

// Config holds the configuration for Ably provider.
type Config struct {
	// API Key for authentication (format: <key_name>:<key_secret>)
	APIKey string

	// Environment (e.g., "production", "sandbox")
	Environment string

	// Secure enables TLS/SSL connections
	Secure bool

	// Timeout for HTTP requests
	Timeout time.Duration

	// MaxRetries for failed requests
	MaxRetries int

	// RetryDelay between retry attempts
	RetryDelay time.Duration

	// ClientID for the connection (optional)
	ClientID string

	// BaseURL overrides the Ably REST API endpoint for testing
	// Leave empty to use the default environment-based endpoint
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`
}

// Validate validates the Ably configuration.
func (c *Config) Validate() error {
	if c.APIKey == "" {
		return fmt.Errorf("API key is required")
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	if c.MaxRetries < 0 {
		return fmt.Errorf("max retries cannot be negative")
	}

	if c.RetryDelay < 0 {
		return fmt.Errorf("retry delay cannot be negative")
	}

	return nil
}

// DefaultConfig returns a default configuration.
func DefaultConfig(apiKey string) *Config {
	return &Config{
		APIKey:      apiKey,
		Environment: "production",
		Secure:      true,
		Timeout:     10 * time.Second,
		MaxRetries:  3,
		RetryDelay:  1 * time.Second,
		ClientID:    "",
	}
}
