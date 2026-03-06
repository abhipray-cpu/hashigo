package vonage

import (
	"testing"
	"time"
)

// TestConfig_Validate tests the Validate method
func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		shouldErr bool
		errMsg    string
	}{
		{
			name: "valid config with APIKey",
			config: &Config{
				APIKey:     "12345678",
				APISecret:  "abcdef1234567890abcdef1234567890",
				FromNumber: "+1234567890",
			},
			shouldErr: false,
		},
		{
			name: "missing APIKey and PrivateKey",
			config: &Config{
				APISecret:  "secret",
				FromNumber: "+1234567890",
			},
			shouldErr: true,
			errMsg:    "either APIKey or PrivateKey must be provided",
		},
		{
			name: "missing APISecret and PrivateKey",
			config: &Config{
				APIKey:     "key",
				FromNumber: "+1234567890",
			},
			shouldErr: true,
			errMsg:    "either APISecret or PrivateKey must be provided",
		},
		{
			name: "APISecret too short",
			config: &Config{
				APIKey:     "key",
				APISecret:  "short",
				FromNumber: "+1234567890",
			},
			shouldErr: true,
			errMsg:    "must be at least 16 characters",
		},
		{
			name: "missing FromNumber",
			config: &Config{
				APIKey:    "key",
				APISecret: "abcdef1234567890abcdef1234567890",
			},
			shouldErr: true,
			errMsg:    "FromNumber is required",
		},
		{
			name: "invalid FromNumber format (no plus)",
			config: &Config{
				APIKey:     "key",
				APISecret:  "abcdef1234567890abcdef1234567890",
				FromNumber: "1234567890",
			},
			shouldErr: true,
			errMsg:    "E.164 format",
		},
		{
			name: "invalid FromNumber format (too short)",
			config: &Config{
				APIKey:     "key",
				APISecret:  "abcdef1234567890abcdef1234567890",
				FromNumber: "+1",
			},
			shouldErr: true,
			errMsg:    "E.164 format",
		},
		{
			name: "invalid FromNumber format (too long)",
			config: &Config{
				APIKey:     "key",
				APISecret:  "abcdef1234567890abcdef1234567890",
				FromNumber: "+123456789012345678",
			},
			shouldErr: true,
			errMsg:    "E.164 format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.shouldErr {
				t.Errorf("Validate() error = %v, shouldErr %v", err, tt.shouldErr)
			}
			if tt.shouldErr && err != nil && tt.errMsg != "" {
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %q, want error containing %q", err.Error(), tt.errMsg)
				}
			}
		})
	}
}

// TestConfig_SetDefaults tests the SetDefaults method
func TestConfig_SetDefaults(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		verify    func(*Config) bool
		fieldName string
	}{
		{
			name:      "BaseURL default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.BaseURL == "https://api.vonage.com" },
			fieldName: "BaseURL",
		},
		{
			name:      "Timeout default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.Timeout == 30*time.Second },
			fieldName: "Timeout",
		},
		{
			name:      "MaxRetries default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.MaxRetries == 3 },
			fieldName: "MaxRetries",
		},
		{
			name:      "Voice default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.Voice == "Alice" },
			fieldName: "Voice",
		},
		{
			name:      "Language default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.Language == "en-US" },
			fieldName: "Language",
		},
		{
			name:      "EventMethod default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.EventMethod == "POST" },
			fieldName: "EventMethod",
		},
		{
			name:      "MachineDetection default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.MachineDetection == "hangup" },
			fieldName: "MachineDetection",
		},
		{
			name:      "MachineTimeout default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.MachineTimeout == 45 },
			fieldName: "MachineTimeout",
		},
		{
			name:      "RateLimitRequests default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.RateLimitRequests == 30 },
			fieldName: "RateLimitRequests",
		},
		{
			name:      "RateLimitBurst default",
			config:    &Config{},
			verify:    func(c *Config) bool { return c.RateLimitBurst == 30 },
			fieldName: "RateLimitBurst",
		},
		{
			name:      "existing BaseURL not overridden",
			config:    &Config{BaseURL: "https://custom.com"},
			verify:    func(c *Config) bool { return c.BaseURL == "https://custom.com" },
			fieldName: "BaseURL (custom)",
		},
		{
			name:      "existing Timeout not overridden",
			config:    &Config{Timeout: 60 * time.Second},
			verify:    func(c *Config) bool { return c.Timeout == 60*time.Second },
			fieldName: "Timeout (custom)",
		},
		{
			name:      "existing Voice not overridden",
			config:    &Config{Voice: "Emma"},
			verify:    func(c *Config) bool { return c.Voice == "Emma" },
			fieldName: "Voice (custom)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.config.SetDefaults()
			if !tt.verify(tt.config) {
				t.Errorf("SetDefaults() %s not set correctly", tt.fieldName)
			}
		})
	}
}

// TestConfig_GetAuthHeader tests the GetAuthHeader method
func TestConfig_GetAuthHeader(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		shouldErr bool
		prefix    string
	}{
		{
			name: "valid basic auth",
			config: &Config{
				APIKey:    "12345678",
				APISecret: "abcdef1234567890",
			},
			shouldErr: false,
			prefix:    "Basic ",
		},
		{
			name: "missing APIKey",
			config: &Config{
				APISecret: "abcdef1234567890",
			},
			shouldErr: true,
		},
		{
			name: "missing APISecret",
			config: &Config{
				APIKey: "12345678",
			},
			shouldErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth, err := tt.config.GetAuthHeader()
			if (err != nil) != tt.shouldErr {
				t.Errorf("GetAuthHeader() error = %v, shouldErr %v", err, tt.shouldErr)
			}
			if !tt.shouldErr && tt.prefix != "" && !contains(auth, tt.prefix) {
				t.Errorf("GetAuthHeader() = %q, want to contain %q", auth, tt.prefix)
			}
		})
	}
}

// TestConfig_String tests the String method
func TestConfig_String(t *testing.T) {
	config := &Config{
		APIKey:     "12345678",
		FromNumber: "+1234567890",
		BaseURL:    "https://api.vonage.com",
	}

	result := config.String()
	if !contains(result, "Config{") {
		t.Errorf("String() = %q, want to contain Config{", result)
	}
	if !contains(result, "+1234567890") {
		t.Errorf("String() = %q, want to contain phone number", result)
	}
}

// TestIsValidE164 tests the isValidE164 function
func TestIsValidE164(t *testing.T) {
	tests := []struct {
		name    string
		phone   string
		isValid bool
	}{
		{"+1234567890", "+1234567890", true},
		{"+441632960123", "+441632960123", true},
		{"+33123456789", "+33123456789", true},
		{"+1 234567890", "+1 234567890", false},
		{"1234567890", "1234567890", false},
		{"+1", "+1", false},
		{"+12345678901234567", "+12345678901234567", false},
		{"+0123456789", "+0123456789", false},
		{"", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidE164(tt.phone)
			if result != tt.isValid {
				t.Errorf("isValidE164(%q) = %v, want %v", tt.phone, result, tt.isValid)
			}
		})
	}
}

// contains checks if a string contains a substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
