package botapi

import (
	"testing"
	"time"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config with defaults",
			config: Config{
				BotToken:          "123456789:ABCdefGHIjklMNOpqrsTUVwxyz123456789abcd", // 45+ chars
				BaseURL:           "https://api.telegram.org",
				Timeout:           30 * time.Second,
				MaxRetries:        3,
				RateLimitRequests: 30,
				RateLimitBurst:    30,
			},
			wantErr: false,
		},
		{
			name: "empty bot token",
			config: Config{
				BotToken: "",
			},
			wantErr: true,
		},
		{
			name: "invalid bot token format - no colon",
			config: Config{
				BotToken: "invalidtokenwithnocolonbutlongenoughstring123456",
			},
			wantErr: true,
		},
		{
			name: "invalid bot token format - too short",
			config: Config{
				BotToken: "123:ABC",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfig_SetDefaults(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		check  func(*testing.T, *Config)
	}{
		{
			name: "set all defaults",
			config: Config{
				BotToken: "123456:ABC",
			},
			check: func(t *testing.T, c *Config) {
				if c.BaseURL != "https://api.telegram.org" {
					t.Errorf("BaseURL = %s, want https://api.telegram.org", c.BaseURL)
				}
				if c.Timeout != 30*time.Second {
					t.Errorf("Timeout = %v, want 30s", c.Timeout)
				}
				if c.MaxRetries != 3 {
					t.Errorf("MaxRetries = %d, want 3", c.MaxRetries)
				}
				if c.RateLimitRequests != 30 {
					t.Errorf("RateLimitRequests = %d, want 30", c.RateLimitRequests)
				}
				if c.RateLimitBurst != 30 {
					t.Errorf("RateLimitBurst = %d, want 30", c.RateLimitBurst)
				}
			},
		},
		{
			name: "preserve custom values",
			config: Config{
				BotToken:          "123456:ABC",
				BaseURL:           "https://custom.api.telegram.org",
				Timeout:           60 * time.Second,
				MaxRetries:        5,
				RateLimitRequests: 20,
				RateLimitBurst:    10,
			},
			check: func(t *testing.T, c *Config) {
				if c.BaseURL != "https://custom.api.telegram.org" {
					t.Errorf("BaseURL = %s, want custom URL", c.BaseURL)
				}
				if c.Timeout != 60*time.Second {
					t.Errorf("Timeout = %v, want 60s", c.Timeout)
				}
				if c.MaxRetries != 5 {
					t.Errorf("MaxRetries = %d, want 5", c.MaxRetries)
				}
				if c.RateLimitRequests != 20 {
					t.Errorf("RateLimitRequests = %d, want 20", c.RateLimitRequests)
				}
				if c.RateLimitBurst != 10 {
					t.Errorf("RateLimitBurst = %d, want 10", c.RateLimitBurst)
				}
			},
		},
		{
			name: "partial custom values",
			config: Config{
				BotToken:   "123456:ABC",
				BaseURL:    "https://custom.api.telegram.org",
				MaxRetries: 5,
			},
			check: func(t *testing.T, c *Config) {
				if c.BaseURL != "https://custom.api.telegram.org" {
					t.Errorf("BaseURL = %s, want custom URL", c.BaseURL)
				}
				if c.MaxRetries != 5 {
					t.Errorf("MaxRetries = %d, want 5", c.MaxRetries)
				}
				// These should be defaults
				if c.Timeout != 30*time.Second {
					t.Errorf("Timeout = %v, want 30s", c.Timeout)
				}
				if c.RateLimitRequests != 30 {
					t.Errorf("RateLimitRequests = %d, want 30", c.RateLimitRequests)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.config.SetDefaults()
			tt.check(t, &tt.config)
		})
	}
}

func TestContainsColon(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "contains colon",
			input: "123:456",
			want:  true,
		},
		{
			name:  "no colon",
			input: "123456",
			want:  false,
		},
		{
			name:  "multiple colons",
			input: "123:456:789",
			want:  true,
		},
		{
			name:  "empty string",
			input: "",
			want:  false,
		},
		{
			name:  "colon at start",
			input: ":123",
			want:  true,
		},
		{
			name:  "colon at end",
			input: "123:",
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsColon(tt.input); got != tt.want {
				t.Errorf("containsColon() = %v, want %v", got, tt.want)
			}
		})
	}
}
