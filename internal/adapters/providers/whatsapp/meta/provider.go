package meta

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Ensure Provider implements outbound.Provider interface
var _ outbound.Provider = (*Provider)(nil)

// WhatsAppClientInterface defines the interface for WhatsApp API client
type WhatsAppClientInterface interface {
	SendMessage(ctx context.Context, msg *WhatsAppMessage) (*WhatsAppResponse, error)
	SendTemplate(ctx context.Context, to, templateName string, params map[string]string) error
	HealthCheck(ctx context.Context) error
	GetMetrics() WhatsAppMetrics
}

// Provider implements the Provider interface for Meta WhatsApp Cloud API
type Provider struct {
	name   string
	config *Config
	client WhatsAppClientInterface

	// Metrics (atomic operations for thread safety)
	sendCount  atomic.Int64
	errorCount atomic.Int64
}

// MetaWhatsAppProvider is a deprecated alias for Provider.
// Deprecated: Use Provider instead.
type MetaWhatsAppProvider = Provider

// NewProvider creates a new Meta WhatsApp provider
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	client := NewWhatsAppClient(config)

	return &Provider{
		name:   "meta-whatsapp",
		config: config,
		client: client,
	}, nil
}

// NewMetaWhatsAppProvider is a deprecated alias for NewProvider.
// Deprecated: Use NewProvider instead.
var NewMetaWhatsAppProvider = NewProvider

// Name returns the provider name
func (p *Provider) Name() string {
	return p.name
}

// Support checks if the provider supports the given channel
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelWhatsApp
}

// Send sends a notification via Meta WhatsApp Cloud API
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	if notification == nil {
		p.errorCount.Add(1)
		return fmt.Errorf("notification is nil")
	}

	if !p.Support(notification.Channel) {
		p.errorCount.Add(1)
		return fmt.Errorf("unsupported channel: %s", notification.Channel)
	}

	// Create WhatsApp message from notification
	msg, err := NewWhatsAppMessage(notification, p.config.PhoneNumberID)
	if err != nil {
		p.errorCount.Add(1)
		return fmt.Errorf("failed to create whatsapp message: %w", err)
	}

	// Send message
	resp, err := p.client.SendMessage(ctx, msg)
	if err != nil {
		p.errorCount.Add(1)
		return fmt.Errorf("failed to send whatsapp message: %w", err)
	}

	// Check if response indicates success
	if !resp.IsSuccess() {
		p.errorCount.Add(1)
		if resp.Error != nil {
			return fmt.Errorf("whatsapp API error %d: %s", resp.Error.Code, resp.Error.Message)
		}
		return fmt.Errorf("whatsapp message failed")
	}

	p.sendCount.Add(1)
	return nil
}

// HealthCheck verifies the provider is healthy and can accept requests
func (p *Provider) HealthCheck(ctx context.Context) error {
	if p.client == nil {
		return fmt.Errorf("whatsapp client is not initialized")
	}

	return p.client.HealthCheck(ctx)
}

// GetMetrics returns current provider metrics
func (p *Provider) GetMetrics() WhatsAppMetrics {
	// Get client metrics
	clientMetrics := p.client.GetMetrics()

	// Combine with provider metrics
	return WhatsAppMetrics{
		TotalMessages:     clientMetrics.TotalMessages,
		SentMessages:      clientMetrics.SentMessages + p.sendCount.Load(),
		DeliveredMessages: clientMetrics.DeliveredMessages,
		FailedMessages:    clientMetrics.FailedMessages + p.errorCount.Load(),
		ReadMessages:      clientMetrics.ReadMessages,
	}
}
