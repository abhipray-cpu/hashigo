package pusher

import (
	"errors"
	"time"
)

// Config holds the configuration for Pusher provider.
type Config struct {
	// AppID is the Pusher application ID
	AppID string

	// Key is the Pusher application key
	Key string

	// Secret is the Pusher application secret
	Secret string

	// Cluster is the Pusher cluster (e.g., "us2", "eu", "ap1")
	Cluster string

	// Secure indicates whether to use HTTPS
	Secure bool

	// Timeout is the HTTP request timeout
	Timeout time.Duration

	// MaxRetries is the maximum number of retry attempts
	MaxRetries int

	// RetryDelay is the delay between retries
	RetryDelay time.Duration

	// BaseURL overrides the computed Pusher API endpoint for testing
	// Leave empty to use the default cluster-based endpoint
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`
}

// Validate validates the Pusher configuration.
func (c *Config) Validate() error {
	if c.AppID == "" {
		return errors.New("app ID is required")
	}

	if c.Key == "" {
		return errors.New("key is required")
	}

	if c.Secret == "" {
		return errors.New("secret is required")
	}

	if c.Cluster == "" {
		return errors.New("cluster is required")
	}

	if c.Timeout <= 0 {
		return errors.New("timeout must be positive")
	}

	if c.MaxRetries < 0 {
		return errors.New("max retries cannot be negative")
	}

	if c.RetryDelay < 0 {
		return errors.New("retry delay cannot be negative")
	}

	return nil
}

// DefaultConfig returns a default Pusher configuration.
func DefaultConfig() *Config {
	return &Config{
		Secure:     true,
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}
}
