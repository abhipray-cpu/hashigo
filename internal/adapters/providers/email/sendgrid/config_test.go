package sendgrid

import (
	"testing"
	"time"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: Config{
				APIKey:  "SG.test-api-key",
				From:    "noreply@example.com",
				Timeout: 30 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "valid config with default timeout",
			config: Config{
				APIKey: "SG.test-api-key",
				From:   "noreply@example.com",
			},
			wantErr: false,
		},
		{
			name: "valid config with from name",
			config: Config{
				APIKey:   "SG.test-api-key",
				From:     "noreply@example.com",
				FromName: "Support Team",
			},
			wantErr: false,
		},
		{
			name: "missing API key",
			config: Config{
				APIKey: "",
				From:   "noreply@example.com",
			},
			wantErr: true,
			errMsg:  "API key is required",
		},
		{
			name: "whitespace API key",
			config: Config{
				APIKey: "  ",
				From:   "noreply@example.com",
			},
			wantErr: true,
			errMsg:  "API key is required",
		},
		{
			name: "missing from address",
			config: Config{
				APIKey: "SG.test-api-key",
				From:   "",
			},
			wantErr: true,
			errMsg:  "from address is required",
		},
		{
			name: "invalid from email",
			config: Config{
				APIKey: "SG.test-api-key",
				From:   "invalid-email",
			},
			wantErr: true,
			errMsg:  "from address must be a valid email",
		},
		{
			name: "negative timeout",
			config: Config{
				APIKey:  "SG.test-api-key",
				From:    "noreply@example.com",
				Timeout: -1 * time.Second,
			},
			wantErr: true,
			errMsg:  "timeout must be positive",
		},
		{
			name: "from with display name format",
			config: Config{
				APIKey: "SG.test-api-key",
				From:   "Support <support@example.com>",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("Config.Validate() expected error containing %q, got nil", tt.errMsg)
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("Config.Validate() error = %q, want %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Config.Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestConfig_Validate_DefaultTimeout(t *testing.T) {
	config := Config{
		APIKey:  "SG.test-api-key",
		From:    "noreply@example.com",
		Timeout: 0,
	}

	err := config.Validate()
	if err != nil {
		t.Fatalf("Config.Validate() unexpected error = %v", err)
	}

	expectedTimeout := 30 * time.Second
	if config.Timeout != expectedTimeout {
		t.Errorf("Config.Timeout = %v, want %v", config.Timeout, expectedTimeout)
	}
}
