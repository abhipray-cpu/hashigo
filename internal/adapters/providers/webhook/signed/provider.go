package signed

import (
	"context"
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the Provider interface for signed webhooks
type Provider struct {
	config *Config
	client *SignedWebhookClient
}

// SignedWebhookProvider is a deprecated alias for Provider.
// Deprecated: Use Provider instead.
type SignedWebhookProvider = Provider

// NewProvider creates a new signed webhook provider
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	client := NewSignedWebhookClient(config)

	return &Provider{
		config: config,
		client: client,
	}, nil
}

// NewSignedWebhookProvider is a deprecated alias for NewProvider.
// Deprecated: Use NewProvider instead.
var NewSignedWebhookProvider = NewProvider

// Name returns the name of the provider
func (p *Provider) Name() string {
	return "signed-webhook"
}

// Send sends a notification via signed webhook
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	if notification == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	// Get the webhook URL - recipient URL takes precedence over config URL
	webhookURL := p.config.WebhookURL
	if notification.Recipient.WebhookURL != "" {
		webhookURL = notification.Recipient.WebhookURL
	}

	// Create a new client if using recipient's URL
	client := p.client
	if webhookURL != p.config.WebhookURL {
		tempConfig := &Config{
			WebhookURL:      webhookURL,
			Secret:          p.config.Secret,
			SignatureAlgo:   p.config.SignatureAlgo,
			SignatureHeader: p.config.SignatureHeader,
			TimestampHeader: p.config.TimestampHeader,
			MaxRetries:      p.config.MaxRetries,
			Timeout:         p.config.Timeout,
			Headers:         p.config.Headers,
		}
		client = NewSignedWebhookClient(tempConfig)
	}

	// Build the webhook payload
	payload := buildWebhookPayload(notification)

	// Send the webhook
	resp, err := client.SendWebhook(ctx, payload)
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned non-2xx status: %d", resp.StatusCode)
	}

	return nil
}

// HealthCheck performs a health check on the webhook endpoint
func (p *Provider) HealthCheck(ctx context.Context) error {
	return p.client.HealthCheck(ctx)
}

// GetMetrics returns metrics for the webhook provider
func (p *Provider) GetMetrics() WebhookMetrics {
	return p.client.GetMetrics()
}

// buildWebhookPayload creates a webhook payload from a notification
func buildWebhookPayload(notification *domain.Notification) *WebhookPayload {
	payload := &WebhookPayload{
		Title:     notification.Subject,
		Message:   notification.Body,
		Priority:  getPriorityString(notification.Priority),
		Timestamp: notification.CreatedAt,
		Data:      make(map[string]interface{}),
	}

	// Add metadata
	if notification.Metadata != nil {
		for key, value := range notification.Metadata {
			payload.Data[key] = value
		}
	}

	// Add notification ID
	payload.Data["notification_id"] = notification.ID

	// Add channel info
	payload.Data["channel"] = notification.Channel.String()

	return payload
}

// getPriorityString converts domain.Priority to a string
func getPriorityString(priority domain.Priority) string {
	switch priority {
	case domain.PriorityHigh:
		return "high"
	case domain.PriorityMedium:
		return "medium"
	case domain.PriorityLow:
		return "low"
	default:
		return "medium"
	}
}
