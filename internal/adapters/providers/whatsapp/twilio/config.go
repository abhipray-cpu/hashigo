package twilio

import (
	"errors"
	"strings"
	"time"
)

// Config holds the configuration for Twilio WhatsApp provider
type Config struct {
	// Twilio credentials
	AccountSID string `json:"account_sid" yaml:"account_sid"`
	AuthToken  string `json:"auth_token" yaml:"auth_token"`

	// WhatsApp sender (your registered WhatsApp number)
	From string `json:"from" yaml:"from"` // whatsapp:+14155238886

	// Optional settings
	MessagingServiceSid string        `json:"messaging_service_sid,omitempty" yaml:"messaging_service_sid,omitempty"`
	StatusCallbackURL   string        `json:"status_callback_url,omitempty" yaml:"status_callback_url,omitempty"`
	BaseURL             string        `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	MaxRetries          int           `json:"max_retries,omitempty" yaml:"max_retries,omitempty"`
	Timeout             time.Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`
}

// Validate checks if the config is valid
func (c *Config) Validate() error {
	if c.AccountSID == "" {
		return errors.New("account_sid is required")
	}

	// Twilio Account SID starts with "AC"
	if !strings.HasPrefix(c.AccountSID, "AC") {
		return errors.New("account_sid must start with 'AC'")
	}

	if len(c.AccountSID) != 34 {
		return errors.New("account_sid must be 34 characters long")
	}

	if c.AuthToken == "" {
		return errors.New("auth_token is required")
	}

	if len(c.AuthToken) != 32 {
		return errors.New("auth_token must be 32 characters long")
	}

	if c.From == "" {
		return errors.New("from is required")
	}

	// Validate From format
	if !strings.HasPrefix(c.From, "whatsapp:") {
		return errors.New("from must start with 'whatsapp:'")
	}

	// Validate phone number in From
	phone := strings.TrimPrefix(c.From, "whatsapp:")
	if err := ValidateE164(phone); err != nil {
		return errors.New("from must contain a valid E.164 phone number")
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
		c.BaseURL = "https://api.twilio.com/2010-04-01"
	}

	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}

	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
}
