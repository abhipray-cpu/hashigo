package smtp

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
			name: "valid config with TLS",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "noreply@example.com",
				UseTLS:   true,
				Timeout:  30 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "valid config with SSL",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     465,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "noreply@example.com",
				UseSSL:   true,
				Timeout:  30 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "valid config with default timeout",
			config: Config{
				Host:     "smtp.example.com",
				Port:     587,
				Username: "user",
				Password: "pass",
				From:     "sender@example.com",
				UseTLS:   true,
			},
			wantErr: false,
		},
		{
			name: "missing host",
			config: Config{
				Host:     "",
				Port:     587,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "noreply@example.com",
			},
			wantErr: true,
			errMsg:  "host is required",
		},
		{
			name: "invalid port - zero",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     0,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "noreply@example.com",
			},
			wantErr: true,
			errMsg:  "port must be between 1 and 65535",
		},
		{
			name: "invalid port - too high",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     70000,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "noreply@example.com",
			},
			wantErr: true,
			errMsg:  "port must be between 1 and 65535",
		},
		{
			name: "missing username",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "",
				Password: "app-password",
				From:     "noreply@example.com",
			},
			wantErr: true,
			errMsg:  "username is required",
		},
		{
			name: "missing password",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "",
				From:     "noreply@example.com",
			},
			wantErr: true,
			errMsg:  "password is required",
		},
		{
			name: "missing from address",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "",
			},
			wantErr: true,
			errMsg:  "from address is required",
		},
		{
			name: "invalid from email format",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "invalid-email",
			},
			wantErr: true,
			errMsg:  "from address must be a valid email",
		},
		{
			name: "both TLS and SSL enabled",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "noreply@example.com",
				UseTLS:   true,
				UseSSL:   true,
			},
			wantErr: true,
			errMsg:  "cannot use both TLS and SSL",
		},
		{
			name: "negative timeout",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "app-password",
				From:     "noreply@example.com",
				Timeout:  -1 * time.Second,
			},
			wantErr: true,
			errMsg:  "timeout must be positive",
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
		Host:     "smtp.example.com",
		Port:     587,
		Username: "user",
		Password: "pass",
		From:     "sender@example.com",
		UseTLS:   true,
		Timeout:  0, // No timeout set
	}

	err := config.Validate()
	if err != nil {
		t.Fatalf("Config.Validate() unexpected error = %v", err)
	}

	// After validation, timeout should be set to default (30s)
	expectedTimeout := 30 * time.Second
	if config.Timeout != expectedTimeout {
		t.Errorf("Config.Timeout = %v, want %v", config.Timeout, expectedTimeout)
	}
}

func TestConfig_Validate_CommonSMTPConfigs(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{
			name: "Gmail SMTP",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "user@gmail.com",
				Password: "app-password",
				From:     "noreply@example.com",
				UseTLS:   true,
			},
		},
		{
			name: "Outlook SMTP",
			config: Config{
				Host:     "smtp-mail.outlook.com",
				Port:     587,
				Username: "user@outlook.com",
				Password: "password",
				From:     "noreply@example.com",
				UseTLS:   true,
			},
		},
		{
			name: "Office365 SMTP",
			config: Config{
				Host:     "smtp.office365.com",
				Port:     587,
				Username: "user@company.com",
				Password: "password",
				From:     "noreply@company.com",
				UseTLS:   true,
			},
		},
		{
			name: "Custom SMTP with SSL",
			config: Config{
				Host:     "mail.example.com",
				Port:     465,
				Username: "admin",
				Password: "secret",
				From:     "system@example.com",
				UseSSL:   true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if err != nil {
				t.Errorf("Config.Validate() for %s failed: %v", tt.name, err)
			}
		})
	}
}

func TestConfig_Validate_EdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config without TLS/SSL (plain SMTP)",
			config: Config{
				Host:     "localhost",
				Port:     25,
				Username: "user",
				Password: "pass",
				From:     "sender@localhost",
				UseTLS:   false,
				UseSSL:   false,
			},
			wantErr: false,
		},
		{
			name: "from address with display name",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "test@gmail.com",
				Password: "password",
				From:     "Support Team <support@example.com>",
				UseTLS:   true,
			},
			wantErr: false,
		},
		{
			name: "whitespace in host",
			config: Config{
				Host:     "  ",
				Port:     587,
				Username: "user",
				Password: "pass",
				From:     "sender@example.com",
			},
			wantErr: true,
			errMsg:  "host is required",
		},
		{
			name: "whitespace in username",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "  ",
				Password: "pass",
				From:     "sender@example.com",
			},
			wantErr: true,
			errMsg:  "username is required",
		},
		{
			name: "whitespace in password",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "user",
				Password: "  ",
				From:     "sender@example.com",
			},
			wantErr: true,
			errMsg:  "password is required",
		},
		{
			name: "extremely long timeout (valid)",
			config: Config{
				Host:     "smtp.gmail.com",
				Port:     587,
				Username: "user",
				Password: "pass",
				From:     "sender@example.com",
				Timeout:  5 * time.Minute,
				UseTLS:   true,
			},
			wantErr: false,
		},
		{
			name: "common port 25 (SMTP)",
			config: Config{
				Host:     "mail.example.com",
				Port:     25,
				Username: "user",
				Password: "pass",
				From:     "sender@example.com",
			},
			wantErr: false,
		},
		{
			name: "common port 465 (SMTPS)",
			config: Config{
				Host:     "mail.example.com",
				Port:     465,
				Username: "user",
				Password: "pass",
				From:     "sender@example.com",
				UseSSL:   true,
			},
			wantErr: false,
		},
		{
			name: "common port 2525 (alternative)",
			config: Config{
				Host:     "mail.example.com",
				Port:     2525,
				Username: "user",
				Password: "pass",
				From:     "sender@example.com",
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

func TestConfig_Validate_EmailFormats(t *testing.T) {
	tests := []struct {
		name    string
		from    string
		wantErr bool
	}{
		{
			name:    "simple email",
			from:    "user@example.com",
			wantErr: false,
		},
		{
			name:    "email with subdomain",
			from:    "user@mail.example.com",
			wantErr: false,
		},
		{
			name:    "email with plus",
			from:    "user+tag@example.com",
			wantErr: false,
		},
		{
			name:    "email with dots",
			from:    "first.last@example.com",
			wantErr: false,
		},
		{
			name:    "email with display name",
			from:    "John Doe <john@example.com>",
			wantErr: false,
		},
		{
			name:    "email with display name and quotes",
			from:    "\"John Doe\" <john@example.com>",
			wantErr: false,
		},
		{
			name:    "missing @ symbol",
			from:    "userexample.com",
			wantErr: true,
		},
		{
			name:    "missing domain",
			from:    "user@",
			wantErr: true,
		},
		{
			name:    "missing local part",
			from:    "@example.com",
			wantErr: true,
		},
		{
			name:    "multiple @ symbols",
			from:    "user@@example.com",
			wantErr: true,
		},
		{
			name:    "spaces without quotes",
			from:    "user name@example.com",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config{
				Host:     "smtp.example.com",
				Port:     587,
				Username: "user",
				Password: "pass",
				From:     tt.from,
				UseTLS:   true,
			}
			err := config.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("Config.Validate() with from=%q expected error, got nil", tt.from)
				}
			} else {
				if err != nil {
					t.Errorf("Config.Validate() with from=%q unexpected error = %v", tt.from, err)
				}
			}
		})
	}
}
