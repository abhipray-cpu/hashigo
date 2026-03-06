package nexmo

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
				APIKey:    "test_api_key",
				APISecret: "test_api_secret",
				FromName:  "MyApp",
			},
			wantErr: false,
		},
		{
			name: "valid config with phone number",
			config: &Config{
				APIKey:    "test_api_key",
				APISecret: "test_api_secret",
				FromName:  "+15551234567",
			},
			wantErr: false,
		},
		{
			name: "missing api key",
			config: &Config{
				APISecret: "test_api_secret",
				FromName:  "MyApp",
			},
			wantErr: true,
		},
		{
			name: "missing api secret",
			config: &Config{
				APIKey:   "test_api_key",
				FromName: "MyApp",
			},
			wantErr: true,
		},
		{
			name: "missing from name",
			config: &Config{
				APIKey:    "test_api_key",
				APISecret: "test_api_secret",
			},
			wantErr: true,
		},
		{
			name: "from name too long",
			config: &Config{
				APIKey:    "test_api_key",
				APISecret: "test_api_secret",
				FromName:  "ThisIsAVeryLongSenderName",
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
	apiKey := "test_api_key"
	apiSecret := "test_api_secret"
	fromName := "MyApp"

	config := DefaultConfig(apiKey, apiSecret, fromName)

	if config.APIKey != apiKey {
		t.Errorf("Expected APIKey %s, got %s", apiKey, config.APIKey)
	}

	if config.APISecret != apiSecret {
		t.Errorf("Expected APISecret %s, got %s", apiSecret, config.APISecret)
	}

	if config.FromName != fromName {
		t.Errorf("Expected FromName %s, got %s", fromName, config.FromName)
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
