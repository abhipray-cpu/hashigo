package twilio

import (
	"testing"
	"time"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config with from number",
			config: &Config{
				AccountSID: "AC123456789",
				AuthToken:  "secret_token",
				FromNumber: "+15551234567",
			},
			wantErr: false,
		},
		{
			name: "valid config with messaging service",
			config: &Config{
				AccountSID:          "AC123456789",
				AuthToken:           "secret_token",
				MessagingServiceSID: "MG123456789",
			},
			wantErr: false,
		},
		{
			name: "missing account sid",
			config: &Config{
				AuthToken:  "secret_token",
				FromNumber: "+15551234567",
			},
			wantErr: true,
		},
		{
			name: "missing auth token",
			config: &Config{
				AccountSID: "AC123456789",
				FromNumber: "+15551234567",
			},
			wantErr: true,
		},
		{
			name: "missing both from number and messaging service",
			config: &Config{
				AccountSID: "AC123456789",
				AuthToken:  "secret_token",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Check defaults are set for valid configs
			if !tt.wantErr {
				if tt.config.Timeout == 0 {
					t.Error("Expected Timeout to be set to default")
				}
				if tt.config.MaxRetries == 0 {
					t.Error("Expected MaxRetries to be set to default")
				}
				if tt.config.MaxConcurrent == 0 {
					t.Error("Expected MaxConcurrent to be set to default")
				}
			}
		})
	}
}

func TestDefaultConfig(t *testing.T) {
	accountSID := "AC123456789"
	authToken := "secret_token"
	fromNumber := "+15551234567"

	config := DefaultConfig(accountSID, authToken, fromNumber)

	if config.AccountSID != accountSID {
		t.Errorf("Expected AccountSID %s, got %s", accountSID, config.AccountSID)
	}

	if config.AuthToken != authToken {
		t.Errorf("Expected AuthToken %s, got %s", authToken, config.AuthToken)
	}

	if config.FromNumber != fromNumber {
		t.Errorf("Expected FromNumber %s, got %s", fromNumber, config.FromNumber)
	}

	if config.Timeout != 30*time.Second {
		t.Errorf("Expected Timeout 30s, got %v", config.Timeout)
	}

	if config.MaxRetries != 3 {
		t.Errorf("Expected MaxRetries 3, got %d", config.MaxRetries)
	}

	if config.MaxConcurrent != 10 {
		t.Errorf("Expected MaxConcurrent 10, got %d", config.MaxConcurrent)
	}

	if config.RequestsPerSecond != 10 {
		t.Errorf("Expected RequestsPerSecond 10, got %d", config.RequestsPerSecond)
	}
}
