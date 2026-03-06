package webapi

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	botToken := "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyAAA"
	config := DefaultConfig(botToken)

	assert.Equal(t, botToken, config.BotToken)
	assert.Equal(t, DefaultAPIBase, config.APIBase)
	assert.Equal(t, DefaultTimeout, config.Timeout)
	assert.Equal(t, DefaultMaxRetries, config.MaxRetries)
	assert.Equal(t, DefaultRetryBackoff, config.RetryBackoff)
	assert.Equal(t, DefaultRateLimitWait, config.RateLimitWait)
	assert.Empty(t, config.DefaultChannelID)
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
				BotToken:         "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyAAA",
				DefaultChannelID: "123456789012345678",
				APIBase:          DefaultAPIBase,
				Timeout:          10 * time.Second,
				MaxRetries:       3,
				RetryBackoff:     1 * time.Second,
				RateLimitWait:    5 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "valid config with Bot prefix",
			config: &Config{
				BotToken:      "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyAAA",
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
				BotToken: "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyAAA",
			},
			wantErr: false,
		},
		{
			name: "missing bot token",
			config: &Config{
				Timeout: 10 * time.Second,
			},
			wantErr: true,
			errMsg:  "bot token is required",
		},
		{
			name: "invalid bot token - too short",
			config: &Config{
				BotToken: "short_token",
			},
			wantErr: true,
			errMsg:  "too short",
		},
		{
			name: "invalid bot token - wrong format",
			config: &Config{
				BotToken: "abcdefghijklmnopqrstuvwxyz0123456789012345678901234567890",
			},
			wantErr: true,
			errMsg:  "format is invalid",
		},
		{
			name: "empty bot token",
			config: &Config{
				BotToken: "",
			},
			wantErr: true,
			errMsg:  "bot token is required",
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
				assert.NotEmpty(t, tt.config.APIBase)
				assert.Greater(t, tt.config.Timeout, time.Duration(0))
				assert.GreaterOrEqual(t, tt.config.MaxRetries, 0)
				assert.Greater(t, tt.config.RetryBackoff, time.Duration(0))
				assert.Greater(t, tt.config.RateLimitWait, time.Duration(0))
			}
		})
	}
}

func TestValidateBotToken(t *testing.T) {
	tests := []struct {
		name     string
		botToken string
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "valid token",
			botToken: "dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyAAA",
			wantErr:  false,
		},
		{
			name:     "valid token with Bot prefix",
			botToken: "Bot dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyAAA",
			wantErr:  false,
		},
		{
			name:     "empty token",
			botToken: "",
			wantErr:  true,
			errMsg:   "cannot be empty",
		},
		{
			name:     "token too short",
			botToken: "short",
			wantErr:  true,
			errMsg:   "too short",
		},
		{
			name:     "token without dots",
			botToken: "abcdefghijklmnopqrstuvwxyz0123456789012345678901234567890",
			wantErr:  true,
			errMsg:   "format is invalid",
		},
		{
			name:     "token with only one dot",
			botToken: "dGVzdA.onlyOneDotXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX",
			wantErr:  true,
			errMsg:   "format is invalid",
		},
		{
			name:     "valid token with extra whitespace",
			botToken: "  dGVzdA.fakeTimestamp.fakeHmacSignatureForTestingOnlyAAA  ",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateBotToken(tt.botToken)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
