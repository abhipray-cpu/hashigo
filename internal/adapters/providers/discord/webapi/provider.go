package webapi

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// DiscordUserID is a recipient type for Discord user DMs
type DiscordUserID string

// DiscordChannelID is a recipient type for Discord channel messages
type DiscordChannelID string

// Provider implements the notification provider for Discord Web API
type Provider struct {
	client          *DiscordAPIClient
	config          *Config
	messagesSent    atomic.Uint64
	messagesFailed  atomic.Uint64
	validationError atomic.Bool
}

// NewProvider creates a new Discord Web API provider
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	// Set defaults
	if config.APIBase == "" {
		config.APIBase = DefaultAPIBase
	}
	if config.Timeout == 0 {
		config.Timeout = DefaultTimeout
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = DefaultMaxRetries
	}
	if config.RetryBackoff == 0 {
		config.RetryBackoff = DefaultRetryBackoff
	}
	if config.RateLimitWait == 0 {
		config.RateLimitWait = DefaultRateLimitWait
	}

	client, err := NewDiscordAPIClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Discord API client: %w", err)
	}

	provider := &Provider{
		client: client,
		config: config,
	}

	// Validate bot token on startup
	ctx := context.Background()
	if err := client.ValidateAuth(ctx); err != nil {
		provider.validationError.Store(true)
		return nil, fmt.Errorf("bot token validation failed: %w", err)
	}

	return provider, nil
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "discord-webapi"
}

// Channel returns the channel this provider handles
func (p *Provider) Channel() domain.Channel {
	return domain.ChannelDiscord
}

// Send sends a notification via Discord Web API
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	if notification == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	// Convert notification to Discord message
	message, err := NewDiscordAPIMessage(notification)
	if err != nil {
		p.messagesFailed.Add(1)
		return fmt.Errorf("failed to create Discord message: %w", err)
	}

	// Determine recipient type and send accordingly
	var sendErr error

	// Check if there's a Discord-specific recipient
	if notification.Recipient.DiscordUserID != "" {
		// Send as DM
		_, sendErr = p.client.SendDirectMessage(ctx, notification.Recipient.DiscordUserID, message)
	} else if notification.Recipient.DiscordChannel != "" {
		// Send to channel
		_, sendErr = p.client.SendMessage(ctx, notification.Recipient.DiscordChannel, message)
	} else if p.config.DefaultChannelID != "" {
		// Use default channel
		_, sendErr = p.client.SendMessage(ctx, p.config.DefaultChannelID, message)
	} else {
		p.messagesFailed.Add(1)
		return fmt.Errorf("no Discord recipient (user ID or channel ID) specified and no default channel configured")
	}

	if sendErr != nil {
		p.messagesFailed.Add(1)
		return fmt.Errorf("failed to send Discord message: %w", sendErr)
	}

	p.messagesSent.Add(1)
	return nil
}

// HealthCheck checks if the provider is healthy
func (p *Provider) HealthCheck(ctx context.Context) error {
	if p.validationError.Load() {
		return fmt.Errorf("provider has validation error")
	}

	// Validate auth as health check
	if err := p.client.ValidateAuth(ctx); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	return nil
}

// Close closes the provider (no-op for Discord Web API)
func (p *Provider) Close() error {
	return nil
}

// Stats returns provider statistics
func (p *Provider) Stats() map[string]interface{} {
	return map[string]interface{}{
		"messages_sent":   p.messagesSent.Load(),
		"messages_failed": p.messagesFailed.Load(),
	}
}
