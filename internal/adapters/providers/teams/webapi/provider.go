package webapi

import (
	"context"
	"fmt"
	"net/http"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the Provider interface for Microsoft Teams Bot API
type Provider struct {
	client *TeamsAPIClient
	config *Config
}

// TeamsProvider is a deprecated alias for Provider.
// Deprecated: Use Provider instead.
type TeamsProvider = Provider

// NewProvider creates a new Teams Bot API provider
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	client := NewTeamsAPIClient(
		config.BotToken,
		WithHTTPClient(httpClient),
		WithBaseURL(config.BaseURL),
		WithMaxRetries(config.MaxRetries),
	)

	return &Provider{
		client: client,
		config: config,
	}, nil
}

// NewTeamsProvider is a deprecated alias for NewProvider.
// Deprecated: Use NewProvider instead.
var NewTeamsProvider = NewProvider

// Send sends a notification through Teams Bot API
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	message := p.buildMessage(notification)

	// Determine destination
	channelID := p.getChannelID(notification)
	userAADID := p.getUserAADID(notification)

	var err error

	if userAADID != "" {
		// Send direct message to user
		_, err = p.client.SendDirectMessage(ctx, userAADID, message)
	} else if channelID != "" {
		// Send to channel
		_, err = p.client.SendChannelMessage(ctx, channelID, message)
	} else {
		// Send to default conversation
		_, err = p.client.SendMessage(ctx, message)
	}

	if err != nil {
		return fmt.Errorf("failed to send teams message: %w", err)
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

// buildMessage constructs a Teams message from a notification
func (p *Provider) buildMessage(notification *domain.Notification) *Message {
	message := &Message{
		Type: "message",
		Text: notification.Body,
	}

	// Check if we should use an Adaptive Card
	if p.shouldUseAdaptiveCard(notification) {
		card := p.buildAdaptiveCard(notification)
		message.Attachments = []Attachment{
			{
				ContentType: "application/vnd.microsoft.card.adaptive",
				Content:     card,
			},
		}
		message.Text = "" // Clear text when using card
	}

	return message
}

// shouldUseAdaptiveCard determines if the notification should use an Adaptive Card
func (p *Provider) shouldUseAdaptiveCard(notification *domain.Notification) bool {
	// Use Adaptive Card if we have metadata or the message is structured
	return len(notification.Metadata) > 0 || notification.Subject != ""
}

// buildAdaptiveCard creates an Adaptive Card from a notification
func (p *Provider) buildAdaptiveCard(notification *domain.Notification) *AdaptiveCard {
	card := &AdaptiveCard{
		Type:    "AdaptiveCard",
		Version: "1.4",
		Body:    []interface{}{},
	}

	// Add title if present
	if notification.Subject != "" {
		card.Body = append(card.Body, TextBlock{
			Type:   "TextBlock",
			Text:   notification.Subject,
			Size:   "Large",
			Weight: "Bolder",
			Wrap:   true,
		})
	}

	// Add message
	if notification.Body != "" {
		card.Body = append(card.Body, TextBlock{
			Type: "TextBlock",
			Text: notification.Body,
			Wrap: true,
		})
	}

	// Add metadata as facts
	if len(notification.Metadata) > 0 {
		facts := []Fact{}
		for key, value := range notification.Metadata {
			facts = append(facts, Fact{
				Title: key,
				Value: value,
			})
		}

		if len(facts) > 0 {
			card.Body = append(card.Body, FactSet{
				Type:  "FactSet",
				Facts: facts,
			})
		}
	}

	// Add action button if URL is provided in metadata
	if url, ok := notification.Metadata["url"]; ok && url != "" {
		card.Actions = []interface{}{
			ActionOpenURL{
				Type:  "Action.OpenUrl",
				Title: "View Details",
				URL:   url,
			},
		}
	}

	return card
}

// getChannelID extracts channel ID from notification metadata
func (p *Provider) getChannelID(notification *domain.Notification) string {
	if channelID, ok := notification.Metadata["channel_id"]; ok {
		return channelID
	}
	if channelID, ok := notification.Metadata["channelId"]; ok {
		return channelID
	}
	return p.config.DefaultChannelID
}

// getUserAADID extracts user Azure AD ID from notification metadata
func (p *Provider) getUserAADID(notification *domain.Notification) string {
	if userID, ok := notification.Metadata["user_aad_id"]; ok {
		return userID
	}
	if userID, ok := notification.Metadata["userAadId"]; ok {
		return userID
	}
	return p.config.DefaultUserAADID
}
