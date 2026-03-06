package twilio

import (
	"context"
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the Provider interface for Twilio voice calls
type Provider struct {
	client *Client
	config *Config
	name   string
}

// NewProvider creates a new Twilio voice provider
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	client, err := NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return &Provider{
		client: client,
		config: config,
		name:   "twilio-voice",
	}, nil
}

// NewProviderWithClient creates a provider with a custom client (for testing)
func NewProviderWithClient(config *Config, client *Client, name string) *Provider {
	if name == "" {
		name = "twilio-voice"
	}
	return &Provider{
		client: client,
		config: config,
		name:   name,
	}
}

// Send sends a voice notification via Twilio
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	if notification == nil {
		return domain.NewValidationError("notification", "notification cannot be nil")
	}

	// Validate channel
	if notification.Channel != domain.ChannelVoice {
		return domain.NewValidationError("channel",
			fmt.Sprintf("unsupported channel: %s, expected %s", notification.Channel, domain.ChannelVoice))
	}

	// Validate recipient phone
	phone := notification.Recipient.Phone
	if phone == "" {
		return domain.NewValidationError("phone", "recipient phone number is required for voice notifications")
	}

	// Validate body content
	body := notification.Body
	if body == "" {
		return domain.NewValidationError("body", "notification body is required for voice notifications")
	}

	// Build TwiML from content
	twiml, err := BuildSimpleSay(body, p.config.Voice, p.config.Language)
	if err != nil {
		return domain.NewProviderError(p.name, "failed to build TwiML", err)
	}

	// Create call request
	callReq := &CallRequest{
		To:    phone,
		From:  p.config.FromNumber,
		Twiml: twiml,
	}

	// Add status callback if configured
	if p.config.StatusCallback != "" {
		callReq.StatusCallback = p.config.StatusCallback
		callReq.StatusCallbackMethod = p.config.StatusCallbackMethod
	}

	// Make the call
	resp, err := p.client.MakeCall(ctx, callReq)
	if err != nil {
		// Check if it's a Twilio error
		if twilioErr, ok := err.(*ErrorResponse); ok {
			if twilioErr.IsTransient() {
				return domain.NewRetryableError(
					domain.NewProviderError(p.name, "twilio API error", twilioErr),
					30, // Retry after 30 seconds for transient errors
				)
			}
			return domain.NewProviderError(p.name, "twilio API error", twilioErr)
		}
		return domain.NewProviderError(p.name, "failed to make call", err)
	}

	// Store call SID in notification metadata for tracking
	if notification.Metadata == nil {
		notification.Metadata = make(map[string]string)
	}
	notification.Metadata["twilio_call_sid"] = resp.Sid
	notification.Metadata["twilio_status"] = string(resp.Status)

	return nil
}

// Name returns the provider name
func (p *Provider) Name() string {
	return p.name
}

// Support checks if the provider supports the given channel
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelVoice
}

// HealthCheck verifies the provider can accept requests
func (p *Provider) HealthCheck(ctx context.Context) error {
	// For Twilio, we can validate config and check if we can construct URLs
	if p.client == nil {
		return domain.NewProviderError(p.name, "client not initialized", nil)
	}

	if p.config == nil {
		return domain.NewProviderError(p.name, "config not initialized", nil)
	}

	if err := p.config.Validate(); err != nil {
		return domain.NewProviderError(p.name, "invalid config", err)
	}

	// We could optionally make a test API call here, but that would consume resources
	// For now, just verify the configuration is valid
	return nil
}

// GetCallStatus retrieves the status of a call by SID
func (p *Provider) GetCallStatus(ctx context.Context, callSid string) (*CallResponse, error) {
	resp, err := p.client.GetCallStatus(ctx, callSid)
	if err != nil {
		if twilioErr, ok := err.(*ErrorResponse); ok {
			if twilioErr.IsTransient() {
				return nil, domain.NewRetryableError(
					domain.NewProviderError(p.name, "twilio API error", twilioErr),
					30,
				)
			}
			return nil, domain.NewProviderError(p.name, "twilio API error", twilioErr)
		}
		return nil, domain.NewProviderError(p.name, "failed to get call status", err)
	}
	return resp, nil
}

// CancelCall cancels an in-progress call
func (p *Provider) CancelCall(ctx context.Context, callSid string) (*CallResponse, error) {
	resp, err := p.client.CancelCall(ctx, callSid)
	if err != nil {
		if twilioErr, ok := err.(*ErrorResponse); ok {
			if twilioErr.IsTransient() {
				return nil, domain.NewRetryableError(
					domain.NewProviderError(p.name, "twilio API error", twilioErr),
					30,
				)
			}
			return nil, domain.NewProviderError(p.name, "twilio API error", twilioErr)
		}
		return nil, domain.NewProviderError(p.name, "failed to cancel call", err)
	}
	return resp, nil
}
