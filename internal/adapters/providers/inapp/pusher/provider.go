package pusher

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the Pusher in-app notification provider.
type Provider struct {
	name   string
	config *Config
	client *Client

	// Metrics
	sendCount  int64
	errorCount int64
}

// NewProvider creates a new Pusher provider.
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid pusher config: %w", err)
	}

	client, err := NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create pusher client: %w", err)
	}

	return &Provider{
		name:   "pusher",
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
	return channel == domain.ChannelInApp
}

// Send sends an in-app notification via Pusher.
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	// Validate notification
	if notification == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	if notification.Channel != domain.ChannelInApp {
		return fmt.Errorf("unsupported channel: %s", notification.Channel.String())
	}

	if notification.Recipient.UserID == "" {
		return fmt.Errorf("user ID is required for in-app notifications")
	}

	// Create notification data
	notifData := &NotificationData{
		ID:        notification.ID,
		Subject:   notification.Subject,
		Body:      notification.Body,
		Priority:  notification.Priority.String(),
		Metadata:  notification.Metadata,
		CreatedAt: notification.CreatedAt,
	}

	// Create event
	event, err := NewNotificationEvent(notification.Recipient.UserID, notifData)
	if err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return domain.NewProviderError("pusher", "encode", err)
	}

	// Trigger event via Pusher
	if err := p.client.TriggerEvent(ctx, event); err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return domain.NewProviderError("pusher", "trigger", err)
	}

	atomic.AddInt64(&p.sendCount, 1)

	return nil
}

// HealthCheck verifies the provider is healthy and can accept requests.
func (p *Provider) HealthCheck(ctx context.Context) error {
	// For Pusher, we don't have a direct health check endpoint
	// We can verify the client is initialized
	if p.client == nil {
		return fmt.Errorf("pusher client is not initialized")
	}
	return nil
}

// GetMetrics returns provider metrics.
func (p *Provider) GetMetrics() (sendCount, errorCount int64) {
	return atomic.LoadInt64(&p.sendCount), atomic.LoadInt64(&p.errorCount)
}

// Shutdown gracefully shuts down the provider.
func (p *Provider) Shutdown() error {
	if p.client != nil {
		return p.client.Close()
	}
	return nil
}
