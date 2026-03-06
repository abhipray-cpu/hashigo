package nexmo

import (
	"errors"
	"time"
)

// Config holds the configuration for the Nexmo (Vonage) SMS provider.
type Config struct {
	APIKey            string
	APISecret         string
	FromName          string
	StatusCallbackURL string
	Timeout           time.Duration
	MaxRetries        int
	RetryDelay        time.Duration
	MaxConcurrent     int
	RequestsPerSecond int

	// BaseURL overrides the default Vonage REST API endpoint. Used for testing.
	// Leave empty to use the production endpoint (https://rest.nexmo.com).
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.APIKey == "" {
		return errors.New("nexmo: api_key is required")
	}
	if c.APISecret == "" {
		return errors.New("nexmo: api_secret is required")
	}
	if c.FromName == "" {
		return errors.New("nexmo: from_name is required")
	}
	if len(c.FromName) > 15 {
		return errors.New("nexmo: from_name must be 15 characters or less")
	}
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
func DefaultConfig(apiKey, apiSecret, fromName string) *Config {
	return &Config{
		APIKey:            apiKey,
		APISecret:         apiSecret,
		FromName:          fromName,
		Timeout:           30 * time.Second,
		MaxRetries:        3,
		RetryDelay:        time.Second,
		MaxConcurrent:     10,
		RequestsPerSecond: 10,
	}
}
