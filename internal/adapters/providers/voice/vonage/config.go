package vonage

import (
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"regexp"
	"time"
)

// Config represents the configuration for Vonage voice provider
type Config struct {
	// Required fields
	APIKey     string
	APISecret  string
	FromNumber string

	// Optional fields with defaults
	BaseURL           string
	Timeout           time.Duration
	MaxRetries        int
	Voice             string
	Language          string
	EventURL          []string
	EventMethod       string
	MachineDetection  string
	MachineTimeout    int
	RateLimitRequests int
	RateLimitBurst    int

	// JWT authentication (alternative to APIKey/APISecret)
	PrivateKey    *rsa.PrivateKey
	ApplicationID string
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Check required fields
	if c.APIKey == "" && c.PrivateKey == nil {
		return fmt.Errorf("either APIKey or PrivateKey must be provided")
	}

	if c.APIKey != "" {
		// APIKey should be 8 characters (Vonage format: 8-digit number)
		if len(c.APIKey) < 1 || len(c.APIKey) > 20 {
			return fmt.Errorf("invalid APIKey: must be 1-20 characters")
		}
	}

	if c.APISecret == "" && c.PrivateKey == nil {
		return fmt.Errorf("either APISecret or PrivateKey must be provided")
	}

	if c.APISecret != "" && len(c.APISecret) < 16 {
		return fmt.Errorf("invalid APISecret: must be at least 16 characters")
	}

	// Validate FromNumber (E.164 format: +1-15 digits)
	if c.FromNumber == "" {
		return fmt.Errorf("FromNumber is required")
	}

	if !isValidE164(c.FromNumber) {
		return fmt.Errorf("invalid FromNumber: must be in E.164 format (+1-15 digits)")
	}

	if c.PrivateKey != nil && c.ApplicationID == "" {
		return fmt.Errorf("ApplicationID is required when using PrivateKey authentication")
	}

	return nil
}

// SetDefaults sets default values for optional configuration fields
func (c *Config) SetDefaults() {
	if c.BaseURL == "" {
		c.BaseURL = "https://api.vonage.com"
	}

	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}

	if c.Voice == "" {
		c.Voice = "Alice"
	}

	if c.Language == "" {
		c.Language = "en-US"
	}

	if c.EventMethod == "" {
		c.EventMethod = "POST"
	}

	if c.MachineDetection == "" {
		c.MachineDetection = "hangup"
	}

	if c.MachineTimeout == 0 {
		c.MachineTimeout = 45
	}

	if c.RateLimitRequests == 0 {
		// Vonage allows 30 requests per second by default
		c.RateLimitRequests = 30
	}

	if c.RateLimitBurst == 0 {
		c.RateLimitBurst = 30
	}
}

// isValidE164 checks if a phone number is in valid E.164 format
func isValidE164(phone string) bool {
	// E.164 format: +1 to +15 digits, no spaces or special characters (except +)
	pattern := `^\+[1-9]\d{1,14}$`
	matched, _ := regexp.MatchString(pattern, phone)
	return matched
}

// GetAuthHeader returns the Authorization header value
// Uses APIKey/APISecret for basic auth or JWT for private key
func (c *Config) GetAuthHeader() (string, error) {
	if c.PrivateKey != nil && c.ApplicationID != "" {
		// JWT auth would be implemented here
		// For now, return error as JWT implementation is complex
		return "", fmt.Errorf("JWT authentication not yet implemented")
	}

	if c.APIKey != "" && c.APISecret != "" {
		// Basic auth: base64(APIKey:APISecret)
		credentials := fmt.Sprintf("%s:%s", c.APIKey, c.APISecret)
		encoded := base64.StdEncoding.EncodeToString([]byte(credentials))
		return "Basic " + encoded, nil
	}

	return "", fmt.Errorf("no valid authentication credentials provided")
}

// String returns a sanitized string representation of the config
func (c *Config) String() string {
	return fmt.Sprintf("Config{APIKey:%s, FromNumber:%s, BaseURL:%s}",
		maskString(c.APIKey, 4),
		c.FromNumber,
		c.BaseURL)
}

// maskString masks a string showing only the first n characters
func maskString(s string, showChars int) string {
	if len(s) <= showChars {
		return "***"
	}
	return s[:showChars] + "***"
}
