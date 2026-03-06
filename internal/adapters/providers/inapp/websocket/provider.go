package websocket

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the WebSocket in-app notification provider.
type Provider struct {
	name   string
	config *Config
	hub    *Hub

	// Metrics
	sendCount  int64
	errorCount int64
}

// NewProvider creates a new WebSocket provider.
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid websocket config: %w", err)
	}

	hub := NewHub(config)

	// Start the hub
	go hub.Run()

	return &Provider{
		name:   "websocket",
		config: config,
		hub:    hub,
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

// Send sends an in-app notification via WebSocket.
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

	// Check if user is connected
	if !p.hub.IsUserConnected(notification.Recipient.UserID) {
		// User is not connected, this is not an error
		// The notification will be stored by the service layer for later delivery
		return nil
	}

	// Create notification message
	msg := NewNotificationMessage(
		notification.ID,
		notification.Subject,
		notification.Body,
		notification.Priority.String(),
		notification.Metadata,
		notification.CreatedAt,
	)

	// Encode message
	data, err := EncodeMessage(msg)
	if err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return domain.NewProviderError("websocket", "encode", err)
	}

	// Send to user
	if err := p.hub.SendToUser(notification.Recipient.UserID, data); err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return domain.NewProviderError("websocket", "send", err)
	}

	atomic.AddInt64(&p.sendCount, 1)

	return nil
}

// HealthCheck verifies the provider is healthy and can accept requests.
func (p *Provider) HealthCheck(ctx context.Context) error {
	// Check if we've reached max connections
	connectionCount := p.hub.ConnectionCount()
	if connectionCount >= p.config.MaxConnections {
		return fmt.Errorf("max connections reached: %d/%d", connectionCount, p.config.MaxConnections)
	}

	return nil
}

// Hub returns the underlying hub for WebSocket connection management.
// This is used by HTTP handlers to upgrade connections.
func (p *Provider) Hub() *Hub {
	return p.hub
}

// GetMetrics returns provider metrics.
func (p *Provider) GetMetrics() (sendCount, errorCount int64) {
	return atomic.LoadInt64(&p.sendCount), atomic.LoadInt64(&p.errorCount)
}

// Shutdown gracefully shuts down the provider.
func (p *Provider) Shutdown() {
	p.hub.Shutdown()
}
