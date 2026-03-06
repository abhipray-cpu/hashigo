package botapi

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Ensure Provider implements outbound.Provider interface
var _ outbound.Provider = (*Provider)(nil)

// Provider implements the Provider interface for Telegram Bot API
type Provider struct {
	name   string
	config *Config
	client TelegramClientInterface

	// Metrics (atomic operations for thread safety)
	sendCount  atomic.Int64
	errorCount atomic.Int64
}

// TelegramBotAPIProvider is a deprecated alias for Provider.
// Deprecated: Use Provider instead.
type TelegramBotAPIProvider = Provider

// NewProvider creates a new Telegram Bot API provider
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	client := NewTelegramClient(config)

	return &Provider{
		name:   "telegram-botapi",
		config: config,
		client: client,
	}, nil
}

// NewTelegramBotAPIProvider is a deprecated alias for NewProvider.
// Deprecated: Use NewProvider instead.
var NewTelegramBotAPIProvider = NewProvider

// Name returns the provider name
func (p *Provider) Name() string {
	return p.name
}

// Support checks if the provider supports the given channel
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelTelegram
}

// Send sends a notification via Telegram Bot API
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	if notification == nil {
		p.errorCount.Add(1)
		return fmt.Errorf("notification is nil")
	}

	if !p.Support(notification.Channel) {
		p.errorCount.Add(1)
		return fmt.Errorf("unsupported channel: %s", notification.Channel)
	}

	// Validate recipient has Telegram chat ID
	if notification.Recipient.TelegramChatID == "" {
		p.errorCount.Add(1)
		return fmt.Errorf("recipient telegram_chat_id is empty")
	}

	// Create Telegram message from notification
	msg, err := NewTelegramMessage(notification, p.config)
	if err != nil {
		p.errorCount.Add(1)
		return fmt.Errorf("failed to create telegram message: %w", err)
	}

	// Send message
	resp, err := p.client.SendMessage(ctx, msg)
	if err != nil {
		p.errorCount.Add(1)
		return fmt.Errorf("failed to send telegram message: %w", err)
	}

	// Check if response indicates success
	if !resp.IsSuccess() {
		p.errorCount.Add(1)
		return fmt.Errorf("telegram API error: %s", resp.Description)
	}

	p.sendCount.Add(1)
	return nil
}

// HealthCheck verifies the provider is healthy and can accept requests
func (p *Provider) HealthCheck(ctx context.Context) error {
	if p.client == nil {
		return fmt.Errorf("telegram client is not initialized")
	}

	return p.client.HealthCheck(ctx)
}

// GetMetrics returns current provider metrics
func (p *Provider) GetMetrics() TelegramMetrics {
	// Get client metrics
	clientMetrics := p.client.GetMetrics()

	// Combine with provider metrics
	return TelegramMetrics{
		TotalMessages:   clientMetrics.TotalMessages,
		SentMessages:    clientMetrics.SentMessages + p.sendCount.Load(),
		FailedMessages:  clientMetrics.FailedMessages + p.errorCount.Load(),
		AverageLatency:  clientMetrics.AverageLatency,
		RateLimitHits:   clientMetrics.RateLimitHits,
		LastMessageTime: clientMetrics.LastMessageTime,
	}
}
