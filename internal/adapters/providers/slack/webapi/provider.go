package webapi

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the Slack Web API notification provider.
type Provider struct {
	name             string
	config           *Config
	client           *Client
	defaultChannelID string

	// Metrics
	sendCount  int64
	errorCount int64
}

// NewProvider creates a new Slack Web API provider.
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid slack webapi config: %w", err)
	}

	client, err := NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create slack webapi client: %w", err)
	}

	// Test authentication
	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	if _, err := client.TestAuth(ctx); err != nil {
		return nil, fmt.Errorf("slack authentication failed: %w", err)
	}

	return &Provider{
		name:             "slack-webapi",
		config:           config,
		client:           client,
		defaultChannelID: config.DefaultChannelID,
	}, nil
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return p.name
}

// Support checks if the provider supports the given channel.
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelSlack
}

// Send sends a notification via Slack Web API.
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	// Validate notification
	if notification == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	if notification.Channel != domain.ChannelSlack {
		return fmt.Errorf("unsupported channel: %s", notification.Channel.String())
	}

	if notification.Body == "" {
		return fmt.Errorf("notification body is required")
	}

	// Determine channel ID - use SlackChannel or default
	channelID := p.defaultChannelID
	if notification.Recipient.SlackChannel != "" {
		channelID = notification.Recipient.SlackChannel
	}

	if channelID == "" {
		return fmt.Errorf("channel ID is required")
	}

	// Create Slack API message
	message, err := NewSlackAPIMessage(notification, channelID)
	if err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return domain.NewProviderError("slack-webapi", "encode", err)
	}

	// Send message via Slack Web API
	if _, err := p.client.SendMessage(ctx, message); err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return domain.NewProviderError("slack-webapi", "send", err)
	}

	atomic.AddInt64(&p.sendCount, 1)

	return nil
}

// HealthCheck verifies the provider is healthy and can accept requests.
func (p *Provider) HealthCheck(ctx context.Context) error {
	if p.client == nil {
		return fmt.Errorf("slack webapi client is not initialized")
	}

	_, err := p.client.TestAuth(ctx)
	return err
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
