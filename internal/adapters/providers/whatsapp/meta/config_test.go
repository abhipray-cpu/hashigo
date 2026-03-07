package meta

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name      string
		config    Config
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid config",
			config: Config{
				AccessToken:   "valid_token_123",
				PhoneNumberID: "123456789",
				APIVersion:    "v18.0",
			},
			wantError: false,
		},
		{
			name: "missing access token",
			config: Config{
				PhoneNumberID: "123456789",
				APIVersion:    "v18.0",
			},
			wantError: true,
			errorMsg:  "access_token is required",
		},
		{
			name: "missing phone number ID",
			config: Config{
				AccessToken: "valid_token_123",
				APIVersion:  "v18.0",
			},
			wantError: true,
			errorMsg:  "phone_number_id is required",
		},
		{
			name: "invalid phone number ID",
			config: Config{
				AccessToken:   "valid_token_123",
				PhoneNumberID: "invalid",
				APIVersion:    "v18.0",
			},
			wantError: true,
			errorMsg:  "phone_number_id must be numeric",
		},
		{
			name: "negative max retries",
			config: Config{
				AccessToken:   "valid_token_123",
				PhoneNumberID: "123456789",
				APIVersion:    "v18.0",
				MaxRetries:    -1,
			},
			wantError: true,
			errorMsg:  "max_retries must be >= 0",
		},
		{
			name: "negative timeout",
			config: Config{
				AccessToken:   "valid_token_123",
				PhoneNumberID: "123456789",
				APIVersion:    "v18.0",
				Timeout:       -1 * time.Second,
			},
			wantError: true,
			errorMsg:  "timeout must be >= 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestConfig_SetDefaults(t *testing.T) {
	config := Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	config.SetDefaults()

	assert.Equal(t, "https://graph.facebook.com", config.BaseURL)
	assert.Equal(t, "v18.0", config.APIVersion)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 30*time.Second, config.Timeout)
}

func TestConfig_SetDefaults_WithExistingValues(t *testing.T) {
	config := Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       "https://custom.api.com",
		APIVersion:    "v19.0",
		MaxRetries:    5,
		Timeout:       60 * time.Second,
	}

	config.SetDefaults()

	// Existing values should not be overridden
	assert.Equal(t, "https://custom.api.com", config.BaseURL)
	assert.Equal(t, "v19.0", config.APIVersion)
	assert.Equal(t, 5, config.MaxRetries)
	assert.Equal(t, 60*time.Second, config.Timeout)
}
