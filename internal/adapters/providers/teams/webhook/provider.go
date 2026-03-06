package webhook

import (
	"context"
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the Provider interface for Microsoft Teams Incoming Webhooks
type Provider struct {
	client *TeamsWebhookClient
	config *Config
}

// TeamsWebhookProvider is a deprecated alias for Provider.
// Deprecated: Use Provider instead.
type TeamsWebhookProvider = Provider

// NewProvider creates a new Teams Webhook provider
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	client := NewTeamsWebhookClient(
		config.WebhookURL,
		WithTimeout(config.Timeout),
		WithMaxRetries(config.MaxRetries),
	)

	return &Provider{
		client: client,
		config: config,
	}, nil
}

// NewTeamsWebhookProvider is a deprecated alias for NewProvider.
// Deprecated: Use NewProvider instead.
var NewTeamsWebhookProvider = NewProvider

// Send sends a notification through Teams Incoming Webhook
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	var message *WebhookMessage

	if p.config.UseMessageCard {
		message = p.buildMessageCard(notification)
	} else {
		message = p.buildAdaptiveCardMessage(notification)
	}

	if err := p.client.SendMessage(ctx, message); err != nil {
		return fmt.Errorf("failed to send teams webhook message: %w", err)
	}

	return nil
}

// HealthCheck verifies the provider is healthy
func (p *Provider) HealthCheck(ctx context.Context) error {
	return p.client.HealthCheck(ctx)
}

// GetMetrics returns provider metrics
func (p *Provider) GetMetrics() interface{} {
	return p.client.GetMetrics()
}

// buildMessageCard creates a MessageCard format message
func (p *Provider) buildMessageCard(notification *domain.Notification) *WebhookMessage {
	message := &WebhookMessage{
		Type:       "MessageCard",
		Context:    "http://schema.org/extensions",
		ThemeColor: p.getThemeColorForPriority(notification.Priority),
		Summary:    notification.Subject,
		Title:      notification.Subject,
		Text:       notification.Body,
	}

	// Add metadata as facts
	if len(notification.Metadata) > 0 {
		section := MessageCardSection{
			Facts: []MessageCardFact{},
		}

		for key, value := range notification.Metadata {
			section.Facts = append(section.Facts, MessageCardFact{
				Name:  key,
				Value: value,
			})
		}

		message.Sections = []MessageCardSection{section}
	}

	// Add action button if URL is provided
	if url, ok := notification.Metadata["url"]; ok && url != "" {
		message.Actions = []MessageCardAction{
			{
				Type: "OpenUri",
				Name: "View Details",
				Targets: []MessageCardActionTarget{
					{
						OS:  "default",
						URI: url,
					},
				},
			},
		}
	}

	return message
}

// buildAdaptiveCardMessage creates an Adaptive Card format message
func (p *Provider) buildAdaptiveCardMessage(notification *domain.Notification) *WebhookMessage {
	cardBody := []interface{}{}

	// Add title
	if notification.Subject != "" {
		cardBody = append(cardBody, map[string]interface{}{
			"type":   "TextBlock",
			"text":   notification.Subject,
			"size":   "Large",
			"weight": "Bolder",
			"wrap":   true,
			"color":  p.getAdaptiveCardColorForPriority(notification.Priority),
		})
	}

	// Add body text
	if notification.Body != "" {
		cardBody = append(cardBody, map[string]interface{}{
			"type": "TextBlock",
			"text": notification.Body,
			"wrap": true,
		})
	}

	// Add metadata as facts
	if len(notification.Metadata) > 0 {
		facts := []map[string]string{}
		for key, value := range notification.Metadata {
			// Skip internal routing keys
			if key == "url" {
				continue
			}
			facts = append(facts, map[string]string{
				"title": key,
				"value": value,
			})
		}

		if len(facts) > 0 {
			cardBody = append(cardBody, map[string]interface{}{
				"type":  "FactSet",
				"facts": facts,
			})
		}
	}

	card := map[string]interface{}{
		"type":    "AdaptiveCard",
		"version": "1.4",
		"body":    cardBody,
	}

	// Add action button if URL is provided
	if url, ok := notification.Metadata["url"]; ok && url != "" {
		card["actions"] = []interface{}{
			map[string]interface{}{
				"type":  "Action.OpenUrl",
				"title": "View Details",
				"url":   url,
			},
		}
	}

	message := &WebhookMessage{
		Type: "message",
		Attachments: []WebhookAttachment{
			{
				ContentType: "application/vnd.microsoft.card.adaptive",
				Content:     card,
			},
		},
	}

	return message
}

// getThemeColorForPriority returns a hex color for MessageCard based on priority
func (p *Provider) getThemeColorForPriority(priority domain.Priority) string {
	switch priority {
	case domain.PriorityHigh:
		return "FF0000" // Red
	case domain.PriorityMedium:
		return "FFA500" // Orange
	case domain.PriorityLow:
		return "36A64F" // Green
	default:
		return p.config.ThemeColor // Default
	}
}

// getAdaptiveCardColorForPriority returns a color string for Adaptive Cards
func (p *Provider) getAdaptiveCardColorForPriority(priority domain.Priority) string {
	switch priority {
	case domain.PriorityHigh:
		return "attention"
	case domain.PriorityMedium:
		return "warning"
	case domain.PriorityLow:
		return "good"
	default:
		return "default"
	}
}
