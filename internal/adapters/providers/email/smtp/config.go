package smtp

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// Config holds the configuration for the SMTP provider.
type Config struct {
	// Host is the SMTP server hostname (required)
	Host string

	// Port is the SMTP server port (required)
	Port int

	// Username for SMTP authentication (required)
	Username string

	// Password for SMTP authentication (required)
	Password string

	// From is the default sender email address (required)
	From string

	// FromName is the default sender display name
	FromName string

	// UseTLS enables STARTTLS
	UseTLS bool

	// UseSSl enables SSL/TLS connection
	UseSSL bool

	// Timeout is the connection and send timeout
	// Deafault 30s if not set
	Timeout time.Duration

	// MaxAttachmentSize is the maximum total size of attachments in bytes (optional)
	MaxAttachmentSize int64

	// SkipTLSHandshake disables the STARTTLS handshake.
	// WARNING: This is intended for testing only (e.g. MailHog). Never use in production.
	SkipTLSHandshake bool
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	// Trim whitespace from string fields
	// Trim whitespace from string fields
	c.Host = strings.TrimSpace(c.Host)
	c.Username = strings.TrimSpace(c.Username)
	c.Password = strings.TrimSpace(c.Password)
	c.From = strings.TrimSpace(c.From)
	c.FromName = strings.TrimSpace(c.FromName)

	// Validate required fields
	if c.Host == "" {
		return errors.New("host is required")
	}

	if c.Port < 1 || c.Port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}

	if c.Username == "" {
		return errors.New("username is required")
	}

	if c.Password == "" {
		return errors.New("password is required")
	}

	if c.From == "" {
		return errors.New("from address is required")
	}

	// Validate From email format
	if err := c.validateEmail(c.From); err != nil {
		return fmt.Errorf("from address must be a valid email")
	}

	// Cannot use both TLS and SSL
	if c.UseTLS && c.UseSSL {
		return errors.New("cannot use both TLS and SSL")
	}

	// Validate timeout
	if c.Timeout < 0 {
		return errors.New("timeout must be positive")
	}

	// Set default timeout if not specified
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	return nil
}

// validateEmail checks if the email address is valid.
// Supports both simple format (user@example.com) and display name format (Name <user@example.com>).
func (c *Config) validateEmail(email string) error {
	// Try parsing as RFC 5322 address (handles both formats)
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return err
	}

	// Ensure the address part is valid
	if addr.Address == "" {
		return errors.New("email address is empty")
	}

	// Basic validation: must contain @ and domain
	parts := strings.Split(addr.Address, "@")
	if len(parts) != 2 {
		return errors.New("invalid email format")
	}

	if parts[0] == "" || parts[1] == "" {
		return errors.New("invalid email format")
	}

	return nil
}

// GetFromAddress returns the formatted From address with display name if set.
func (c *Config) GetFromAddress() string {
	if c.FromName != "" {
		return fmt.Sprintf("%s <%s>", c.FromName, c.From)
	}
	return c.From
}

// GetServerAddress returns the SMTP server address in host:port format.
func (c *Config) GetServerAddress() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// IsSecure returns true if TLS or SSL is enabled.
func (c *Config) IsSecure() bool {
	return c.UseTLS || c.UseSSL
}
