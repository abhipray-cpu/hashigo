package webhook

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
				WebhookURL:   "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX",
				Timeout:      10 * time.Second,
				MaxRetries:   3,
				RetryBackoff: 1 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "valid config with defaults",
			config: &Config{
				WebhookURL: "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX",
			},
			wantErr: false,
		},
		{
			name: "missing webhook URL",
			config: &Config{
				Timeout:      10 * time.Second,
				MaxRetries:   3,
				RetryBackoff: 1 * time.Second,
			},
			wantErr: true,
			errMsg:  "webhook URL is required",
		},
		{
			name: "invalid URL format",
			config: &Config{
				WebhookURL: "not-a-url",
			},
			wantErr: true,
			errMsg:  "webhook URL scheme must be HTTP or HTTPS",
		},
		{
			name: "non-https URL",
			config: &Config{
				WebhookURL: "http://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX",
			},
			wantErr: true,
			errMsg:  "webhook URL must use HTTPS for hooks.slack.com",
		},
		{
			name: "wrong host",
			config: &Config{
				WebhookURL: "https://wrong-host.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX",
			},
			wantErr: true,
			errMsg:  "webhook URL must be from hooks.slack.com",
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
				assert.Equal(t, 10*time.Second, tt.config.Timeout)
				assert.Equal(t, 3, tt.config.MaxRetries)
				assert.Equal(t, 1*time.Second, tt.config.RetryBackoff)
			}
		})
	}
}

func TestDefaultConfig(t *testing.T) {
	webhookURL := "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX"
	config := DefaultConfig(webhookURL)

	assert.Equal(t, webhookURL, config.WebhookURL)
	assert.Equal(t, 10*time.Second, config.Timeout)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 1*time.Second, config.RetryBackoff)

	err := config.Validate()
	require.NoError(t, err)
}

func TestConfig_Validate_SetsDefaults(t *testing.T) {
	config := &Config{
		WebhookURL: "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX",
	}

	err := config.Validate()
	require.NoError(t, err)

	assert.Equal(t, 10*time.Second, config.Timeout)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 1*time.Second, config.RetryBackoff)
}

func TestConfig_Validate_PreservesCustomValues(t *testing.T) {
	config := &Config{
		WebhookURL:   "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX",
		Timeout:      30 * time.Second,
		MaxRetries:   5,
		RetryBackoff: 2 * time.Second,
	}

	err := config.Validate()
	require.NoError(t, err)

	assert.Equal(t, 30*time.Second, config.Timeout)
	assert.Equal(t, 5, config.MaxRetries)
	assert.Equal(t, 2*time.Second, config.RetryBackoff)
}
