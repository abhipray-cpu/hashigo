package twilio

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the Provider interface for Twilio WhatsApp
type Provider struct {
	name   string
	config *Config
	client *TwilioWhatsAppClient

	// Metrics
	sendCount  int64
	errorCount int64
}

// TwilioWhatsAppProvider is a deprecated alias for Provider.
// Deprecated: Use Provider instead.
type TwilioWhatsAppProvider = Provider

// NewProvider creates a new Twilio WhatsApp provider
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	client := NewTwilioWhatsAppClient(config)

	return &Provider{
		name:   "twilio-whatsapp",
		config: config,
		client: client,
	}, nil
}

// NewTwilioWhatsAppProvider is a deprecated alias for NewProvider.
// Deprecated: Use NewProvider instead.
var NewTwilioWhatsAppProvider = NewProvider

// Name returns the provider name
func (p *Provider) Name() string {
	return p.name
}

// Support checks if the provider supports the given channel
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelWhatsApp
}

// Send sends a notification via Twilio WhatsApp
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	if notification == nil {
		atomic.AddInt64(&p.errorCount, 1)
		return fmt.Errorf("notification is nil")
	}

	// Create WhatsApp message from notification
	msg, err := NewWhatsAppMessage(notification, p.config.From)
	if err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return fmt.Errorf("failed to create whatsapp message: %w", err)
	}

	// Add status callback if configured
	if p.config.StatusCallbackURL != "" {
		msg.StatusCallback = p.config.StatusCallbackURL
	}

	// Add messaging service SID if configured
	if p.config.MessagingServiceSid != "" {
		msg.MessagingServiceSid = p.config.MessagingServiceSid
	}

	// Send message
	resp, err := p.client.SendMessage(ctx, msg)
	if err != nil {
		atomic.AddInt64(&p.errorCount, 1)
		return fmt.Errorf("failed to send whatsapp message: %w", err)
	}

	// Check if response indicates success
	if !resp.IsSuccess() {
		atomic.AddInt64(&p.errorCount, 1)
		if resp.ErrorCode != nil {
			return fmt.Errorf("twilio error %d: %s", *resp.ErrorCode, resp.ErrorMessage)
		}
		return fmt.Errorf("whatsapp message failed: %s", resp.Status)
	}

	atomic.AddInt64(&p.sendCount, 1)
	return nil
}

// HealthCheck verifies the provider is healthy and can accept requests
func (p *Provider) HealthCheck(ctx context.Context) error {
	if p.client == nil {
		return fmt.Errorf("twilio whatsapp client is not initialized")
	}

	return p.client.HealthCheck(ctx)
}

// GetMetrics returns the provider metrics
func (p *Provider) GetMetrics() map[string]int64 {
	clientMetrics := p.client.GetMetrics()

	return map[string]int64{
		"send_count":         atomic.LoadInt64(&p.sendCount),
		"error_count":        atomic.LoadInt64(&p.errorCount),
		"total_messages":     clientMetrics.TotalMessages,
		"sent_messages":      clientMetrics.SentMessages,
		"failed_messages":    clientMetrics.FailedMessages,
		"delivered_messages": clientMetrics.DeliveredMessages,
	}
}

// Shutdown shuts down the provider and releases resources
func (p *Provider) Shutdown() error {
	// Nothing to clean up for HTTP client
	return nil
}
