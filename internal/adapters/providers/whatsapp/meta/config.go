package meta

import (
	"errors"
	"regexp"
	"time"
)

// Config holds the configuration for Meta WhatsApp Cloud API provider
type Config struct {
	// AccessToken is the permanent access token for Meta Graph API
	AccessToken string `json:"access_token" yaml:"access_token"`

	// PhoneNumberID is the WhatsApp Business phone number ID
	PhoneNumberID string `json:"phone_number_id" yaml:"phone_number_id"`

	// BaseURL is the base URL for the Graph API (default: https://graph.facebook.com)
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`

	// APIVersion is the Graph API version to use (default: v18.0)
	APIVersion string `json:"api_version,omitempty" yaml:"api_version,omitempty"`

	// MaxRetries is the maximum number of retry attempts (default: 3)
	MaxRetries int `json:"max_retries,omitempty" yaml:"max_retries,omitempty"`

	// Timeout is the HTTP request timeout (default: 30s)
	Timeout time.Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`
}

// Validate checks if the config is valid
func (c *Config) Validate() error {
	if c.AccessToken == "" {
		return errors.New("access_token is required")
	}

	if c.PhoneNumberID == "" {
		return errors.New("phone_number_id is required")
	}

	// Validate phone number ID is numeric
	if !regexp.MustCompile(`^\d+$`).MatchString(c.PhoneNumberID) {
		return errors.New("phone_number_id must be numeric")
	}

	if c.MaxRetries < 0 {
		return errors.New("max_retries must be >= 0")
	}

	if c.Timeout < 0 {
		return errors.New("timeout must be >= 0")
	}

	return nil
}

// SetDefaults sets default values for optional fields
func (c *Config) SetDefaults() {
	if c.BaseURL == "" {
		c.BaseURL = "https://graph.facebook.com"
	}

	if c.APIVersion == "" {
		c.APIVersion = "v18.0"
	}

	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}

	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
}
