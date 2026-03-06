package vonage

import (
	"context"
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the voice.Provider interface for Vonage
type Provider struct {
	client *Client
	config *Config
	name   string
}

// NewProvider creates a new Vonage voice provider
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	client, err := NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create vonage client: %w", err)
	}

	return &Provider{
		client: client,
		config: config,
		name:   "vonage-voice",
	}, nil
}

// NewProviderWithClient creates a new provider with a custom client (for testing)
func NewProviderWithClient(config *Config, client *Client) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	if client == nil {
		return nil, fmt.Errorf("client cannot be nil")
	}

	return &Provider{
		client: client,
		config: config,
		name:   "vonage-voice",
	}, nil
}

// Send implements the Provider interface to send voice notifications
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	// Validate notification
	if notification == nil {
		return domain.NewValidationError("notification", "cannot be nil")
	}

	// Verify it's a voice channel notification
	if notification.Channel != domain.ChannelVoice {
		return domain.NewValidationError("channel", "must be voice channel")
	}

	// Validate recipient phone number
	if notification.Recipient.Phone == "" {
		return domain.NewValidationError("phone", "cannot be empty for voice channel")
	}

	// Validate body/message content
	if notification.Body == "" {
		return domain.NewValidationError("body", "cannot be empty")
	}

	// Build NCCO from message body
	ncco, err := BuildSimpleTalk(notification.Body, p.config.Voice, p.config.Language)
	if err != nil {
		return domain.NewValidationError("body", fmt.Sprintf("failed to build voice script: %v", err))
	}

	// Create call request
	callRequest := &CallRequest{
		To:   notification.Recipient.Phone,
		From: p.config.FromNumber,
		NCCO: *ncco,
	}

	if len(p.config.EventURL) > 0 {
		callRequest.EventURL = p.config.EventURL
		callRequest.EventMethod = p.config.EventMethod
	}

	// Make the call
	callResponse, err := p.client.MakeCall(ctx, callRequest)
	if err != nil {
		// Classify the error
		if errResp, ok := err.(*ErrorResponse); ok {
			if errResp.IsTransient() {
				return domain.NewRetryableError(
					domain.NewProviderError(p.name, "vonage API error", errResp),
					30, // Retry after 30 seconds for transient errors
				)
			}
			return domain.NewProviderError(p.name, "vonage API error", errResp)
		}

		// Check if it's a validation error
		if _, ok := err.(*domain.ValidationError); ok {
			return err
		}

		// Unknown error - treat as provider error
		return domain.NewProviderError(p.name, "failed to make call", err)
	}

	// Store call metadata in notification
	if notification.Metadata == nil {
		notification.Metadata = make(map[string]string)
	}
	notification.Metadata["call_id"] = callResponse.RequestUUID
	notification.Metadata["call_status"] = callResponse.Status
	notification.Metadata["provider"] = p.name

	return nil
}

// Name returns the name of the provider
func (p *Provider) Name() string {
	return p.name
}

// Support returns true if the provider supports the given channel
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelVoice
}

// HealthCheck verifies the provider is properly configured
func (p *Provider) HealthCheck(ctx context.Context) error {
	if p.config == nil {
		return fmt.Errorf("provider not properly initialized")
	}

	if err := p.config.Validate(); err != nil {
		return fmt.Errorf("provider configuration invalid: %w", err)
	}

	return nil
}

// GetCallStatus retrieves the status of a call by UUID
func (p *Provider) GetCallStatus(ctx context.Context, callID string) (string, error) {
	if callID == "" {
		return "", fmt.Errorf("call ID cannot be empty")
	}

	resp, err := p.client.GetCallStatus(ctx, callID)
	if err != nil {
		if errResp, ok := err.(*ErrorResponse); ok {
			if errResp.IsTransient() {
				return "", domain.NewRetryableError(
					domain.NewProviderError(p.name, "vonage API error", errResp),
					30,
				)
			}
			return "", domain.NewProviderError(p.name, "vonage API error", errResp)
		}
		return "", domain.NewProviderError(p.name, "failed to get call status", err)
	}

	return resp.Status, nil
}

// CancelCall cancels an in-progress call
func (p *Provider) CancelCall(ctx context.Context, callID string) error {
	if callID == "" {
		return fmt.Errorf("call ID cannot be empty")
	}

	err := p.client.CancelCall(ctx, callID)
	if err != nil {
		if errResp, ok := err.(*ErrorResponse); ok {
			if errResp.IsTransient() {
				return domain.NewRetryableError(
					domain.NewProviderError(p.name, "vonage API error", errResp),
					30,
				)
			}
			return domain.NewProviderError(p.name, "vonage API error", errResp)
		}
		return domain.NewProviderError(p.name, "failed to cancel call", err)
	}

	return nil
}
