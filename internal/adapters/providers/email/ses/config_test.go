package ses

import (
	"testing"
	"time"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		wantErr     bool
		errContains string
	}{
		{
			name: "valid config with access keys",
			config: &Config{
				AWSRegion:       "us-east-1",
				AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
				SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
				From:            "noreply@example.com",
			},
			wantErr: false,
		},
		{
			name: "valid config with IAM role",
			config: &Config{
				AWSRegion:  "us-east-1",
				From:       "noreply@example.com",
				UseIAMRole: true,
			},
			wantErr: false,
		},
		{
			name: "valid config with all fields",
			config: &Config{
				AWSRegion:            "eu-west-1",
				AccessKeyID:          "AKIAIOSFODNN7EXAMPLE",
				SecretAccessKey:      "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
				SessionToken:         "token123",
				From:                 "noreply@example.com",
				FromName:             "Example Team",
				ConfigurationSetName: "my-config-set",
				Timeout:              10 * time.Second,
				MaxAttachmentSize:    5 * 1024 * 1024,
			},
			wantErr: false,
		},
		{
			name:        "nil config",
			config:      nil,
			wantErr:     true,
			errContains: "config is nil",
		},
		{
			name: "missing AWS region",
			config: &Config{
				AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
				SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
				From:            "noreply@example.com",
			},
			wantErr:     true,
			errContains: "AWS region is required",
		},
		{
			name: "missing access key ID when not using IAM role",
			config: &Config{
				AWSRegion:       "us-east-1",
				SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
				From:            "noreply@example.com",
				UseIAMRole:      false,
			},
			wantErr:     true,
			errContains: "AWS access key ID is required",
		},
		{
			name: "missing secret access key when not using IAM role",
			config: &Config{
				AWSRegion:   "us-east-1",
				AccessKeyID: "AKIAIOSFODNN7EXAMPLE",
				From:        "noreply@example.com",
				UseIAMRole:  false,
			},
			wantErr:     true,
			errContains: "AWS secret access key is required",
		},
		{
			name: "missing from email",
			config: &Config{
				AWSRegion:       "us-east-1",
				AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
				SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
			},
			wantErr:     true,
			errContains: "from email address is required",
		},
		{
			name: "sets default timeout",
			config: &Config{
				AWSRegion:       "us-east-1",
				AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
				SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
				From:            "noreply@example.com",
				Timeout:         0,
			},
			wantErr: false,
		},
		{
			name: "sets default max attachment size",
			config: &Config{
				AWSRegion:         "us-east-1",
				AccessKeyID:       "AKIAIOSFODNN7EXAMPLE",
				SecretAccessKey:   "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
				From:              "noreply@example.com",
				MaxAttachmentSize: 0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errContains)
					return
				}
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Validate() error = %q, want error containing %q", err.Error(), tt.errContains)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}

				// Check defaults are set
				if tt.config.Timeout == 0 {
					t.Error("Validate() should set default timeout")
				}
				if tt.config.MaxAttachmentSize == 0 {
					t.Error("Validate() should set default max attachment size")
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
