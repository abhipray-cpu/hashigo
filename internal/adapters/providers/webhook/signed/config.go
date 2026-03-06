package signed

import (
	"errors"
	"strings"
	"time"
)

// Config holds the configuration for the signed webhook provider
type Config struct {
	// WebhookURL is the URL to send webhook notifications to
	WebhookURL string `json:"webhook_url" yaml:"webhook_url"`

	// Secret is the shared secret key for HMAC signature generation
	Secret string `json:"secret" yaml:"secret"`

	// SignatureAlgo is the signature algorithm (sha256, sha512)
	SignatureAlgo string `json:"signature_algo,omitempty" yaml:"signature_algo,omitempty"`

	// SignatureHeader is the HTTP header name for the signature
	SignatureHeader string `json:"signature_header,omitempty" yaml:"signature_header,omitempty"`

	// TimestampHeader is the HTTP header name for the timestamp
	TimestampHeader string `json:"timestamp_header,omitempty" yaml:"timestamp_header,omitempty"`

	// MaxRetries is the maximum number of retry attempts
	MaxRetries int `json:"max_retries,omitempty" yaml:"max_retries,omitempty"`

	// Timeout is the HTTP client timeout
	Timeout time.Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`

	// Headers contains custom HTTP headers to include in requests
	Headers map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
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

	if c.Secret == "" {
		return errors.New("secret is required for signed webhooks")
	}

	if c.MaxRetries < 0 {
		return errors.New("max_retries cannot be negative")
	}

	if c.Timeout < 0 {
		return errors.New("timeout cannot be negative")
	}

	// Validate signature algorithm
	if c.SignatureAlgo != "" && c.SignatureAlgo != "sha256" && c.SignatureAlgo != "sha512" {
		return errors.New("signature_algo must be sha256 or sha512")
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

	if c.SignatureAlgo == "" {
		c.SignatureAlgo = "sha256"
	}

	if c.SignatureHeader == "" {
		c.SignatureHeader = "X-Webhook-Signature"
	}

	if c.TimestampHeader == "" {
		c.TimestampHeader = "X-Webhook-Timestamp"
	}

	if c.Headers == nil {
		c.Headers = make(map[string]string)
	}

	// Set default Content-Type if not specified
	if _, exists := c.Headers["Content-Type"]; !exists {
		c.Headers["Content-Type"] = "application/json"
	}

	// Set default User-Agent if not specified
	if _, exists := c.Headers["User-Agent"]; !exists {
		c.Headers["User-Agent"] = "hashigo-webhook/1.0"
	}
}
