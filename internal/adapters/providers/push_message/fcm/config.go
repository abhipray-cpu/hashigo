// internal/adapters/providers/push/fcm/config.go
package fcm

import (
	"errors"
	"time"
)

// Config holds the configuration for FCM provider.
type Config struct {
	// ServerKey is the FCM server key (legacy) or service account key
	ServerKey string

	// ProjectID is the Firebase project ID (for FCMv1 API)
	ProjectID string

	// Endpoint is the FCM API endpoint
	Endpoint string

	// BaseURL overrides the FCM API endpoint for testing (alias for Endpoint)
	// Leave empty to use the Endpoint value or the default FCM endpoint
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`

	// Timeout is the HTTP request timeout
	Timeout time.Duration

	// MaxRetries is the maximum number of retries for transient errors
	MaxRetries int

	// DryRun enables dry run mode (for testing)
	DryRun bool

	// ValidateOnly validates the notification without sending
	ValidateOnly bool
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig(serverKey string) *Config {
	return &Config{
		ServerKey:    serverKey,
		Endpoint:     "https://fcm.googleapis.com/fcm/send",
		Timeout:      30 * time.Second,
		MaxRetries:   3,
		DryRun:       false,
		ValidateOnly: false,
	}
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.ServerKey == "" {
		return errors.New("server key is required")
	}

	if c.Endpoint == "" {
		return errors.New("endpoint is required")
	}

	if c.Timeout <= 0 {
		return errors.New("timeout must be positive")
	}

	if c.MaxRetries < 0 {
		return errors.New("max retries cannot be negative")
	}

	return nil
}
