package webhook

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	webhookURL := "https://discord.com/api/webhooks/123456789/abcdefghijklmnop"
	config := DefaultConfig(webhookURL)

	assert.Equal(t, webhookURL, config.WebhookURL)
	assert.Equal(t, DefaultTimeout, config.Timeout)
	assert.Equal(t, DefaultMaxRetries, config.MaxRetries)
	assert.Equal(t, DefaultRetryBackoff, config.RetryBackoff)
	assert.Equal(t, DefaultRateLimitWait, config.RateLimitWait)
	assert.Empty(t, config.Username)
	assert.Empty(t, config.AvatarURL)
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: &Config{
				WebhookURL:    "https://discord.com/api/webhooks/123456789/abcdefghijklmnop",
				Timeout:       10 * time.Second,
				MaxRetries:    3,
				RetryBackoff:  1 * time.Second,
				RateLimitWait: 5 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "valid config with discordapp.com",
			config: &Config{
				WebhookURL:    "https://discordapp.com/api/webhooks/123456789/abcdefghijklmnop",
				Timeout:       10 * time.Second,
				MaxRetries:    3,
				RetryBackoff:  1 * time.Second,
				RateLimitWait: 5 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "valid config with defaults",
			config: &Config{
				WebhookURL: "https://discord.com/api/webhooks/123456789/abcdefghijklmnop",
			},
			wantErr: false,
		},
		{
			name: "missing webhook URL",
			config: &Config{
				Timeout: 10 * time.Second,
			},
			wantErr: true,
			errMsg:  "webhook URL is required",
		},
		{
			name: "invalid webhook URL format",
			config: &Config{
				WebhookURL: "not-a-url",
			},
			wantErr: true,
			errMsg:  "invalid webhook URL",
		},
		{
			name: "wrong domain",
			config: &Config{
				WebhookURL: "https://example.com/api/webhooks/123456789/abcdefghijklmnop",
			},
			wantErr: true,
			errMsg:  "must be a Discord webhook",
		},
		{
			name: "wrong path format",
			config: &Config{
				WebhookURL: "https://discord.com/webhooks/123456789/abcdefghijklmnop",
			},
			wantErr: true,
			errMsg:  "must follow format",
		},
		{
			name: "http scheme allowed",
			config: &Config{
				WebhookURL: "http://discord.com/api/webhooks/123456789/abcdefghijklmnop",
			},
			wantErr: false,
		},
		{
			name: "invalid scheme",
			config: &Config{
				WebhookURL: "ftp://discord.com/api/webhooks/123456789/abcdefghijklmnop",
			},
			wantErr: true,
			errMsg:  "must use http or https scheme",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
				// Check defaults are applied
				assert.Greater(t, tt.config.Timeout, time.Duration(0))
				assert.GreaterOrEqual(t, tt.config.MaxRetries, 0)
				assert.Greater(t, tt.config.RetryBackoff, time.Duration(0))
				assert.Greater(t, tt.config.RateLimitWait, time.Duration(0))
			}
		})
	}
}

func TestValidateWebhookURL(t *testing.T) {
	tests := []struct {
		name       string
		webhookURL string
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "valid discord.com webhook",
			webhookURL: "https://discord.com/api/webhooks/123456789012345678/abcdefghijklmnopqrstuvwxyz",
			wantErr:    false,
		},
		{
			name:       "valid discordapp.com webhook",
			webhookURL: "https://discordapp.com/api/webhooks/987654321098765432/zyxwvutsrqponmlkjihgfedcba",
			wantErr:    false,
		},
		{
			name:       "valid with query parameters",
			webhookURL: "https://discord.com/api/webhooks/123456789/abcdefg?wait=true",
			wantErr:    false,
		},
		{
			name:       "empty URL",
			webhookURL: "",
			wantErr:    true,
			errMsg:     "cannot be empty",
		},
		{
			name:       "invalid URL format - no scheme",
			webhookURL: "not a url",
			wantErr:    true,
			errMsg:     "must use http or https scheme",
		},
		{
			name:       "wrong scheme",
			webhookURL: "ftp://discord.com/api/webhooks/123/abc",
			wantErr:    true,
			errMsg:     "must use http or https scheme",
		},
		{
			name:       "wrong domain",
			webhookURL: "https://slack.com/api/webhooks/123/abc",
			wantErr:    true,
			errMsg:     "must be a Discord webhook",
		},
		{
			name:       "missing /api/webhooks path",
			webhookURL: "https://discord.com/webhooks/123/abc",
			wantErr:    true,
			errMsg:     "must follow format",
		},
		{
			name:       "incomplete path",
			webhookURL: "https://discord.com/api/webhooks/123",
			wantErr:    true,
			errMsg:     "must follow format",
		},
		{
			name:       "subdomain allowed",
			webhookURL: "https://canary.discord.com/api/webhooks/123456789/abcdefghijk",
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWebhookURL(tt.webhookURL)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
