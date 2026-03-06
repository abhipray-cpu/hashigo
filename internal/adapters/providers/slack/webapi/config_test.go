package webapi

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
				BotToken:      "xoxb-test-000000000-000000000-testslackbottoken000000000",
				Timeout:       15 * time.Second,
				MaxRetries:    3,
				RetryBackoff:  1 * time.Second,
				RateLimitWait: 5 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "valid config with defaults",
			config: &Config{
				BotToken: "xoxb-test-000000000-000000000-testslackbottoken000000000",
			},
			wantErr: false,
		},
		{
			name: "missing bot token",
			config: &Config{
				Timeout:    15 * time.Second,
				MaxRetries: 3,
			},
			wantErr: true,
			errMsg:  "bot token is required",
		},
		{
			name: "invalid bot token format",
			config: &Config{
				BotToken: "invalid-token",
			},
			wantErr: true,
			errMsg:  "invalid bot token format",
		},
		{
			name: "short bot token",
			config: &Config{
				BotToken: "xoxb",
			},
			wantErr: true,
			errMsg:  "invalid bot token format",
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
				assert.Equal(t, 15*time.Second, tt.config.Timeout)
				assert.Equal(t, 3, tt.config.MaxRetries)
				assert.Equal(t, 1*time.Second, tt.config.RetryBackoff)
				assert.Equal(t, 5*time.Second, tt.config.RateLimitWait)
			}
		})
	}
}

func TestDefaultConfig(t *testing.T) {
	botToken := "xoxb-test-000000000-000000000-testslackbottoken000000000"
	config := DefaultConfig(botToken)

	assert.Equal(t, botToken, config.BotToken)
	assert.Equal(t, 15*time.Second, config.Timeout)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 1*time.Second, config.RetryBackoff)
	assert.Equal(t, 5*time.Second, config.RateLimitWait)

	err := config.Validate()
	require.NoError(t, err)
}

func TestValidateBotToken(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  bool
	}{
		{"valid token", "xoxb-test-000000000-000000000-testslackbottoken000000000", true},
		{"missing prefix", "123456789-123456789-AbCdEfGhIjKlMnOpQrStUvWxYz", false},
		{"wrong prefix", "xoxp-test-000000000-000000000-testslackusertoken00000000", false},
		{"empty token", "", false},
		{"too short", "xoxb", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateBotToken(tt.token)
			assert.Equal(t, tt.want, result)
		})
	}
}
