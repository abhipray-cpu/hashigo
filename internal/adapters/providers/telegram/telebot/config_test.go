package telebot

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
				BotToken:          "123456789:ABCdefGHIjklMNOpqrsTUVwxyz123456789abcd",
				BaseURL:           "https://api.telegram.org",
				Timeout:           30 * time.Second,
				PollTimeout:       10 * time.Second,
				MaxRetries:        3,
				RateLimitRequests: 30,
				RateLimitBurst:    30,
				UpdatesBufferSize: 100,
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
			name: "invalid bot token format",
			config: Config{
				BotToken: "123:ABC",
			},
			wantErr: true,
		},
		{
			name: "webhook without URL",
			config: Config{
				BotToken:      "123456789:ABCdefGHIjklMNOpqrsTUVwxyz123456789abcd",
				BaseURL:       "https://api.telegram.org",
				Timeout:       30 * time.Second,
				EnableWebhook: true,
				WebhookURL:    "",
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
	config := Config{
		BotToken: "123456:ABC",
	}
	config.SetDefaults()

	if config.BaseURL != "https://api.telegram.org" {
		t.Errorf("BaseURL = %s, want https://api.telegram.org", config.BaseURL)
	}
	if config.Timeout != 30*time.Second {
		t.Errorf("Timeout = %v, want 30s", config.Timeout)
	}
	if config.PollTimeout != 10*time.Second {
		t.Errorf("PollTimeout = %v, want 10s", config.PollTimeout)
	}
	if config.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", config.MaxRetries)
	}
	if config.RateLimitRequests != 30 {
		t.Errorf("RateLimitRequests = %d, want 30", config.RateLimitRequests)
	}
	if config.RateLimitBurst != 30 {
		t.Errorf("RateLimitBurst = %d, want 30", config.RateLimitBurst)
	}
	if config.UpdatesBufferSize != 100 {
		t.Errorf("UpdatesBufferSize = %d, want 100", config.UpdatesBufferSize)
	}
}
