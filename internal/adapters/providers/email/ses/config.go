package ses

import (
	"errors"
	"time"
)

// Config holds the configuration for the SES email provider.
type Config struct {
	// AWSRegion is the AWS region for SES (e.g., "us-east-1", "eu-west-1")
	AWSRegion string

	// AccessKeyID is the AWS access key ID for authentication
	AccessKeyID string

	// SecretAccessKey is the AWS secret access key for authentication
	SecretAccessKey string

	// SessionToken is an optional AWS session token for temporary credentials
	SessionToken string

	// From is the sender email address
	From string

	// FromName is the optional sender name
	FromName string

	// ConfigurationSetName is an optional SES configuration set name for tracking
	ConfigurationSetName string

	// Timeout is the HTTP client timeout for SES API calls
	Timeout time.Duration

	// MaxAttachmentSize is the maximum total size of attachments in bytes
	// SES has a 10MB limit for the entire email including attachments
	MaxAttachmentSize int64

	// UseIAMRole indicates whether to use IAM role for authentication (no keys required)
	UseIAMRole bool

	// BaseURL overrides the default SES endpoint URL for testing
	// Leave empty to use the default regional endpoint (https://email.<region>.amazonaws.com/)
	BaseURL string `json:"base_url,omitempty" yaml:"base_url,omitempty"`
}

// Validate validates the SES configuration.
func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}

	if c.AWSRegion == "" {
		return errors.New("AWS region is required")
	}

	// If not using IAM role, require access key credentials
	if !c.UseIAMRole {
		if c.AccessKeyID == "" {
			return errors.New("AWS access key ID is required when not using IAM role")
		}

		if c.SecretAccessKey == "" {
			return errors.New("AWS secret access key is required when not using IAM role")
		}
	}

	if c.From == "" {
		return errors.New("from email address is required")
	}

	// Set default timeout if not specified
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	// Set default max attachment size if not specified (10MB for SES)
	if c.MaxAttachmentSize == 0 {
		c.MaxAttachmentSize = 10 * 1024 * 1024 // 10MB
	}

	return nil
}
