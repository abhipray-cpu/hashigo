package apn

import (
	"crypto/tls"
	"errors"
	"fmt"
	"time"
)

// AuthType represents the APNS authentication method
type AuthType string

const (
	// AuthTypeCertificate uses .p12 certificate authentication
	AuthTypeCertificate AuthType = "certificate"
	// AuthTypeToken uses JWT token-based authentication
	AuthTypeToken AuthType = "token"
)

// Config represents the configuration for APNS provider
type Config struct {
	// AuthType specifies the authentication method (certificate or token)
	AuthType AuthType

	// Certificate-based auth fields
	CertificateData     []byte // P12 certificate data
	CertificatePassword string // P12 certificate password

	// Token-based auth fields
	KeyID   string // APNS key ID
	TeamID  string // Apple team ID
	KeyData []byte // P8 private key data

	// Common fields
	BundleID string // App bundle ID
	Endpoint string // APNS endpoint (production or sandbox)
	// BaseURL overrides Endpoint for testing purposes
	// Leave empty to use Endpoint (ProductionEndpoint or SandboxEndpoint)
	BaseURL    string `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	Timeout    time.Duration
	MaxRetries int
}

// APNS endpoints
const (
	ProductionEndpoint = "https://api.push.apple.com"
	SandboxEndpoint    = "https://api.sandbox.push.apple.com"
)

// DefaultConfig returns a default APNS configuration
func DefaultConfig(authType AuthType) *Config {
	return &Config{
		AuthType:   authType,
		Endpoint:   ProductionEndpoint,
		Timeout:    30 * time.Second,
		MaxRetries: 2,
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.AuthType != AuthTypeCertificate && c.AuthType != AuthTypeToken {
		return errors.New("invalid auth type: must be 'certificate' or 'token'")
	}

	if c.AuthType == AuthTypeCertificate {
		if len(c.CertificateData) == 0 {
			return errors.New("certificate data is required for certificate auth")
		}
	}

	if c.AuthType == AuthTypeToken {
		if c.KeyID == "" {
			return errors.New("key ID is required for token auth")
		}
		if c.TeamID == "" {
			return errors.New("team ID is required for token auth")
		}
		if len(c.KeyData) == 0 {
			return errors.New("key data is required for token auth")
		}
	}

	if c.BundleID == "" {
		return errors.New("bundle ID is required")
	}

	if c.Endpoint == "" {
		return errors.New("endpoint is required")
	}

	if c.Timeout <= 0 {
		return errors.New("timeout must be positive")
	}

	if c.MaxRetries < 0 {
		return errors.New("max retries must be non-negative")
	}

	return nil
}

// LoadCertificate loads the TLS certificate from P12 data
func (c *Config) LoadCertificate() (tls.Certificate, error) {
	if c.AuthType != AuthTypeCertificate {
		return tls.Certificate{}, errors.New("not using certificate authentication")
	}

	// This is a placeholder - in production, you'd use crypto/x509 to parse P12
	return tls.Certificate{}, fmt.Errorf("certificate loading not implemented in this example")
}
