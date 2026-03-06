package plivo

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
			name: "valid config",
			config: &Config{
				AuthID:     "test_auth_id",
				AuthToken:  "test_auth_token",
				FromNumber: "+15551234567",
				BaseURL:    "https://api.plivo.com/v1",
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			wantErr: false,
		},
		{
			name: "valid config with phone number",
			config: &Config{
				AuthID:     "test_auth_id",
				AuthToken:  "test_auth_token",
				FromNumber: "+15551234567",
			},
			wantErr: false,
		},
		{
			name: "missing auth_id",
			config: &Config{
				AuthToken:  "test_auth_token",
				FromNumber: "+15551234567",
			},
			wantErr: true,
		},
		{
			name: "missing auth_token",
			config: &Config{
				AuthID:     "test_auth_id",
				FromNumber: "+15551234567",
			},
			wantErr: true,
		},
		{
			name: "missing from_number",
			config: &Config{
				AuthID:    "test_auth_id",
				AuthToken: "test_auth_token",
			},
			wantErr: true,
		},
		{
			name: "from_number too long",
			config: &Config{
				AuthID:     "test_auth_id",
				AuthToken:  "test_auth_token",
				FromNumber: "+12345678901234567", // 17 characters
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
		})
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig("test_auth_id", "test_auth_token", "+15551234567")

	if config.AuthID != "test_auth_id" {
		t.Errorf("Expected AuthID 'test_auth_id', got %s", config.AuthID)
	}

	if config.AuthToken != "test_auth_token" {
		t.Errorf("Expected AuthToken 'test_auth_token', got %s", config.AuthToken)
	}

	if config.FromNumber != "+15551234567" {
		t.Errorf("Expected FromNumber '+15551234567', got %s", config.FromNumber)
	}

	if config.BaseURL != "https://api.plivo.com/v1" {
		t.Errorf("Expected BaseURL 'https://api.plivo.com/v1', got %s", config.BaseURL)
	}

	if config.Timeout != 30*time.Second {
		t.Errorf("Expected Timeout 30s, got %v", config.Timeout)
	}

	if config.MaxRetries != 3 {
		t.Errorf("Expected MaxRetries 3, got %d", config.MaxRetries)
	}

	if err := config.Validate(); err != nil {
		t.Errorf("Expected valid config, got error: %v", err)
	}
}
