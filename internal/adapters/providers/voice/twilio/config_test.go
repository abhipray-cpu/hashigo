package twilio

import (
	"strings"
	"testing"
	"time"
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
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: false,
		},
		{
			name: "empty AccountSID",
			config: &Config{
				AccountSID: "",
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: true,
			errMsg:  "AccountSID is required",
		},
		{
			name: "AccountSID without AC prefix",
			config: &Config{
				AccountSID: "XX" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: true,
			errMsg:  "AccountSID must start with 'AC'",
		},
		{
			name: "AccountSID wrong length - too short",
			config: &Config{
				AccountSID: "AC123",
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: true,
			errMsg:  "AccountSID must be 34 characters",
		},
		{
			name: "AccountSID wrong length - too long",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 40),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567890",
			},
			wantErr: true,
			errMsg:  "AccountSID must be 34 characters",
		},
		{
			name: "empty AuthToken",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  "",
				FromNumber: "+1234567890",
			},
			wantErr: true,
			errMsg:  "AuthToken is required",
		},
		{
			name: "AuthToken wrong length - too short",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  "short",
				FromNumber: "+1234567890",
			},
			wantErr: true,
			errMsg:  "AuthToken must be 32 characters",
		},
		{
			name: "AuthToken wrong length - too long",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 40),
				FromNumber: "+1234567890",
			},
			wantErr: true,
			errMsg:  "AuthToken must be 32 characters",
		},
		{
			name: "empty FromNumber",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "",
			},
			wantErr: true,
			errMsg:  "FromNumber is required",
		},
		{
			name: "FromNumber without + prefix",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "1234567890",
			},
			wantErr: true,
			errMsg:  "FromNumber must be in E.164 format",
		},
		{
			name: "FromNumber too short",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+123",
			},
			wantErr: true,
			errMsg:  "FromNumber length must be between 8 and 16 characters",
		},
		{
			name: "FromNumber too long",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+12345678901234567890",
			},
			wantErr: true,
			errMsg:  "FromNumber length must be between 8 and 16 characters",
		},
		{
			name: "valid with minimum length phone",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+1234567",
			},
			wantErr: false,
		},
		{
			name: "valid with maximum length phone",
			config: &Config{
				AccountSID: "AC" + strings.Repeat("a", 32),
				AuthToken:  strings.Repeat("t", 32),
				FromNumber: "+123456789012345",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Config.Validate() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestConfig_SetDefaults(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
		check  func(*testing.T, *Config)
	}{
		{
			name:   "sets BaseURL default",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.BaseURL != "https://api.twilio.com/2010-04-01" {
					t.Errorf("BaseURL = %v, want https://api.twilio.com/2010-04-01", c.BaseURL)
				}
			},
		},
		{
			name: "does not override existing BaseURL",
			config: &Config{
				BaseURL: "https://custom.api.com",
			},
			check: func(t *testing.T, c *Config) {
				if c.BaseURL != "https://custom.api.com" {
					t.Errorf("BaseURL = %v, want https://custom.api.com", c.BaseURL)
				}
			},
		},
		{
			name:   "sets Timeout default",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.Timeout != 30*time.Second {
					t.Errorf("Timeout = %v, want 30s", c.Timeout)
				}
			},
		},
		{
			name: "does not override existing Timeout",
			config: &Config{
				Timeout: 60 * time.Second,
			},
			check: func(t *testing.T, c *Config) {
				if c.Timeout != 60*time.Second {
					t.Errorf("Timeout = %v, want 60s", c.Timeout)
				}
			},
		},
		{
			name:   "sets MaxRetries default",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.MaxRetries != 3 {
					t.Errorf("MaxRetries = %v, want 3", c.MaxRetries)
				}
			},
		},
		{
			name: "does not override existing MaxRetries",
			config: &Config{
				MaxRetries: 5,
			},
			check: func(t *testing.T, c *Config) {
				if c.MaxRetries != 5 {
					t.Errorf("MaxRetries = %v, want 5", c.MaxRetries)
				}
			},
		},
		{
			name:   "sets Voice default",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.Voice != "alice" {
					t.Errorf("Voice = %v, want alice", c.Voice)
				}
			},
		},
		{
			name: "does not override existing Voice",
			config: &Config{
				Voice: "man",
			},
			check: func(t *testing.T, c *Config) {
				if c.Voice != "man" {
					t.Errorf("Voice = %v, want man", c.Voice)
				}
			},
		},
		{
			name:   "sets Language default",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.Language != "en-US" {
					t.Errorf("Language = %v, want en-US", c.Language)
				}
			},
		},
		{
			name: "does not override existing Language",
			config: &Config{
				Language: "es-ES",
			},
			check: func(t *testing.T, c *Config) {
				if c.Language != "es-ES" {
					t.Errorf("Language = %v, want es-ES", c.Language)
				}
			},
		},
		{
			name:   "sets StatusCallbackMethod default",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.StatusCallbackMethod != "POST" {
					t.Errorf("StatusCallbackMethod = %v, want POST", c.StatusCallbackMethod)
				}
			},
		},
		{
			name: "does not override existing StatusCallbackMethod",
			config: &Config{
				StatusCallbackMethod: "GET",
			},
			check: func(t *testing.T, c *Config) {
				if c.StatusCallbackMethod != "GET" {
					t.Errorf("StatusCallbackMethod = %v, want GET", c.StatusCallbackMethod)
				}
			},
		},
		{
			name:   "sets RateLimitRequests default",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.RateLimitRequests != 30 {
					t.Errorf("RateLimitRequests = %v, want 30", c.RateLimitRequests)
				}
			},
		},
		{
			name: "does not override existing RateLimitRequests",
			config: &Config{
				RateLimitRequests: 10,
			},
			check: func(t *testing.T, c *Config) {
				if c.RateLimitRequests != 10 {
					t.Errorf("RateLimitRequests = %v, want 10", c.RateLimitRequests)
				}
			},
		},
		{
			name:   "sets RateLimitBurst default",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.RateLimitBurst != 30 {
					t.Errorf("RateLimitBurst = %v, want 30", c.RateLimitBurst)
				}
			},
		},
		{
			name: "does not override existing RateLimitBurst",
			config: &Config{
				RateLimitBurst: 50,
			},
			check: func(t *testing.T, c *Config) {
				if c.RateLimitBurst != 50 {
					t.Errorf("RateLimitBurst = %v, want 50", c.RateLimitBurst)
				}
			},
		},
		{
			name:   "sets all defaults together",
			config: &Config{},
			check: func(t *testing.T, c *Config) {
				if c.BaseURL != "https://api.twilio.com/2010-04-01" {
					t.Errorf("BaseURL not set correctly")
				}
				if c.Timeout != 30*time.Second {
					t.Errorf("Timeout not set correctly")
				}
				if c.MaxRetries != 3 {
					t.Errorf("MaxRetries not set correctly")
				}
				if c.Voice != "alice" {
					t.Errorf("Voice not set correctly")
				}
				if c.Language != "en-US" {
					t.Errorf("Language not set correctly")
				}
				if c.StatusCallbackMethod != "POST" {
					t.Errorf("StatusCallbackMethod not set correctly")
				}
				if c.RateLimitRequests != 30 {
					t.Errorf("RateLimitRequests not set correctly")
				}
				if c.RateLimitBurst != 30 {
					t.Errorf("RateLimitBurst not set correctly")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.config.SetDefaults()
			tt.check(t, tt.config)
		})
	}
}
