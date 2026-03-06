package telebot

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Ensure Provider implements outbound.Provider interface
var _ outbound.Provider = (*Provider)(nil)

// Provider implements the Provider interface using Telebot framework
type Provider struct {
	name   string
	config *Config
	client TelebotClientInterface

	// Metrics (atomic operations for thread safety)
	sendCount  atomic.Int64
	errorCount atomic.Int64
}

// TelebotProvider is a deprecated alias for Provider.
// Deprecated: Use Provider instead.
type TelebotProvider = Provider

// NewProvider creates a new Telebot framework provider
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	client := NewTelebotClient(config)

	provider := &Provider{
		name:   "telegram-telebot",
		config: config,
		client: client,
	}

	// Register default callback handlers
	provider.registerDefaultHandlers()

	return provider, nil
}

// NewTelebotProvider is a deprecated alias for NewProvider.
// Deprecated: Use NewProvider instead.
var NewTelebotProvider = NewProvider

// registerDefaultHandlers sets up default callback handlers
func (p *Provider) registerDefaultHandlers() {
	// Handle acknowledgment callbacks
	p.client.HandleCallback("ack_*", func(q *CallbackQuery) error {
		// Extract notification ID from callback data
		_, notifID, err := ParseCallbackData(q.Data)
		if err != nil {
			return err
		}
		// In production, update notification status in database
		fmt.Printf("Acknowledged notification: %s by user: %d\n", notifID, q.From.ID)
		return nil
	})

	// Handle dismiss callbacks
	p.client.HandleCallback("dismiss_*", func(q *CallbackQuery) error {
		_, notifID, err := ParseCallbackData(q.Data)
		if err != nil {
			return err
		}
		fmt.Printf("Dismissed notification: %s by user: %d\n", notifID, q.From.ID)
		return nil
	})

	// Handle details callbacks
	p.client.HandleCallback("details_*", func(q *CallbackQuery) error {
		_, notifID, err := ParseCallbackData(q.Data)
		if err != nil {
			return err
		}
		fmt.Printf("Requested details for notification: %s by user: %d\n", notifID, q.From.ID)
		return nil
	})
}

// Name returns the provider name
func (p *Provider) Name() string {
	return p.name
}

// Support checks if the provider supports the given channel
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelTelegram
}

// Send sends a notification via Telebot framework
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

	// Create Telebot message from notification
	msg, err := NewTelebotMessage(notification, p.config)
	if err != nil {
		p.errorCount.Add(1)
		return fmt.Errorf("failed to create telebot message: %w", err)
	}

	// Send message
	err = p.client.SendMessage(ctx, msg)
	if err != nil {
		p.errorCount.Add(1)
		return fmt.Errorf("failed to send telebot message: %w", err)
	}

	p.sendCount.Add(1)
	return nil
}

// HealthCheck verifies the provider is healthy and can accept requests
func (p *Provider) HealthCheck(ctx context.Context) error {
	if p.client == nil {
		return fmt.Errorf("telebot client is not initialized")
	}

	// Call GetMe to verify bot token and connectivity
	_, err := p.client.GetMe()
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	return nil
}

// GetMetrics returns current provider metrics
func (p *Provider) GetMetrics() TelebotMetrics {
	// Get client metrics
	clientMetrics := p.client.GetMetrics()

	// Combine with provider metrics
	return TelebotMetrics{
		TotalMessages:    clientMetrics.TotalMessages,
		SentMessages:     clientMetrics.SentMessages + p.sendCount.Load(),
		FailedMessages:   clientMetrics.FailedMessages + p.errorCount.Load(),
		AverageLatency:   clientMetrics.AverageLatency,
		RateLimitHits:    clientMetrics.RateLimitHits,
		LastMessageTime:  clientMetrics.LastMessageTime,
		CallbacksHandled: clientMetrics.CallbacksHandled,
	}
}

// Start begins listening for updates (callbacks, etc.)
func (p *Provider) Start(ctx context.Context) error {
	return p.client.Start(ctx)
}

// Stop gracefully shuts down the provider
func (p *Provider) Stop() error {
	return p.client.Stop()
}

// HandleCallback allows custom callback handlers to be registered
func (p *Provider) HandleCallback(pattern string, handler CallbackHandler) {
	p.client.HandleCallback(pattern, handler)
}
