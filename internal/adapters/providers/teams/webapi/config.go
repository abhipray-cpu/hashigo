package webapi

import (
	"errors"
	"time"
)

// Config holds the configuration for the Teams Bot API provider
type Config struct {
	// BotToken is the Microsoft Bot Framework authentication token
	BotToken string `json:"bot_token" yaml:"bot_token"`
	
	// TenantID is the Azure AD tenant ID (optional)
	TenantID string `json:"tenant_id,omitempty" yaml:"tenant_id,omitempty"`
	
	// AppID is the Microsoft App ID (optional, for advanced scenarios)
	AppID string `json:"app_id,omitempty" yaml:"app_id,omitempty"`
	
	// BaseURL is the Teams Bot API endpoint (defaults to public cloud)
	// Options: DefaultBaseURL, GCCBaseURL, GCCHighBaseURL, DoDBaseURL
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	
	// MaxRetries is the maximum number of retry attempts
	MaxRetries int `json:"max_retries,omitempty" yaml:"max_retries,omitempty"`
	
	// Timeout is the HTTP client timeout
	Timeout time.Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`
	
	// DefaultChannelID is the default channel to send messages to (optional)
	DefaultChannelID string `json:"default_channel_id,omitempty" yaml:"default_channel_id,omitempty"`
	
	// DefaultUserAADID is the default user Azure AD ID for direct messages (optional)
	DefaultUserAADID string `json:"default_user_aad_id,omitempty" yaml:"default_user_aad_id,omitempty"`
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.BotToken == "" {
		return errors.New("bot_token is required")
	}
	
	if c.MaxRetries < 0 {
		return errors.New("max_retries cannot be negative")
	}
	
	if c.Timeout < 0 {
		return errors.New("timeout cannot be negative")
	}
	
	return nil
}

// SetDefaults sets default values for optional fields
func (c *Config) SetDefaults() {
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	
	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}
	
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
}
