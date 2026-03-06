package webhook

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the Discord webhook notification provider.
type Provider struct {
	name   string
	config *Config
	client *Client

	// Metrics
	sendCount  int64
	errorCount int64
}

// NewProvider creates a new Discord webhook provider.
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid discord webhook config: %w", err)
	}

	client, err := NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create discord webhook client: %w", err)
	}

	return &Provider{
		name:   "discord-webhook",
		config: config,
		client: client,
	}, nil
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return p.name
}

// Support checks if the provider supports the given channel.
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelDiscord
}

// Send sends a notification via Discord webhook.
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	// Validate notification
	if notification == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	if notification.Channel != domain.ChannelDiscord {
		return fmt.Errorf("unsupported channel: %s", notification.Channel.String())
	}

	if notification.Body == "" {
		return fmt.Errorf("notification body is required")
	}

	// Create Discord message
	message, err := NewDiscordMessage(notification, p.config)
	if err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return domain.NewProviderError("discord-webhook", "encode", err)
	}

	// Send message via webhook
	if _, err := p.client.SendMessage(ctx, message); err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return domain.NewProviderError("discord-webhook", "send", err)
	}

	atomic.AddInt64(&p.sendCount, 1)

	return nil
}

// HealthCheck verifies the provider is healthy and can accept requests.
func (p *Provider) HealthCheck(ctx context.Context) error {
	if p.client == nil {
		return fmt.Errorf("discord webhook client is not initialized")
	}
	return nil
}

// GetMetrics returns the provider metrics.
func (p *Provider) GetMetrics() map[string]int64 {
	return map[string]int64{
		"send_count":  atomic.LoadInt64(&p.sendCount),
		"error_count": atomic.LoadInt64(&p.errorCount),
	}
}

// Shutdown shuts down the provider and releases resources.
func (p *Provider) Shutdown() error {
	if p.client != nil {
		return p.client.Close()
	}
	return nil
}
