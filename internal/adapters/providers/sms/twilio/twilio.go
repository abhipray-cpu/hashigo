package twilio

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Ensure Provider implements outbound.Provider interface
var _ outbound.Provider = (*Provider)(nil)

// E.164 phone number regex: +[country code][number]
var phoneRegex = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)

// Provider implements the Twilio SMS provider.
type Provider struct {
	config *Config
	client *Client
}

// NewProvider creates a new Twilio SMS provider.
// Returns an error if config is nil or invalid.
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("twilio: config is nil")
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("twilio: invalid config: %w", err)
	}

	return &Provider{
		config: config,
		client: NewClient(config),
	}, nil
}

// New creates a new Twilio SMS provider.
// Deprecated: Use NewProvider instead. Panics if config is nil or invalid.
func New(config *Config) *Provider {
	p, err := NewProvider(config)
	if err != nil {
		panic(err.Error())
	}
	return p
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return "twilio"
}

// Support checks if the provider supports the given channel.
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelSMS
}

// Send sends an SMS notification via Twilio.
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	// Validation
	if notification == nil {
		return errors.New("notification is nil")
	}

	if !p.Support(notification.Channel) {
		return fmt.Errorf("unsupported channel: %s", notification.Channel)
	}

	if notification.Recipient.Phone == "" {
		return ErrInvalidRecipient
	}

	// Validate phone number format (E.164)
	if !phoneRegex.MatchString(notification.Recipient.Phone) {
		return ErrInvalidPhoneNumber
	}

	if notification.Body == "" {
		return ErrEmptyBody
	}

	// Check context before proceeding
	if err := ctx.Err(); err != nil {
		return ErrContextCanceled
	}

	// Determine sender
	from := p.config.FromNumber
	messagingServiceSID := p.config.MessagingServiceSID
	statusCallback := p.config.StatusCallbackURL

	// Override with notification-specific values if provided
	if callbackURL, ok := notification.Metadata["twilio_status_callback"]; ok {
		statusCallback = callbackURL
	}

	if from == "" && messagingServiceSID == "" {
		return ErrNoSender
	}

	// Build request
	req := &MessageRequest{
		To:                  notification.Recipient.Phone,
		From:                from,
		MessagingServiceSid: messagingServiceSID,
		Body:                notification.Body,
		StatusCallback:      statusCallback,
	}

	// Add validity period if expiration is set
	if notification.ExpiresAt != nil {
		validityPeriod := int(notification.ExpiresAt.Sub(notification.CreatedAt).Seconds())
		if validityPeriod > 0 && validityPeriod <= 14400 { // Max 4 hours
			req.ValidityPeriod = validityPeriod
		}
	}

	// Send message
	resp, err := p.client.SendMessage(ctx, req)
	if err != nil {
		return WrapError(err, "failed to send SMS")
	}

	// Store message SID in metadata for tracking
	if notification.Metadata == nil {
		notification.Metadata = make(map[string]string)
	}
	notification.Metadata["twilio_message_sid"] = resp.SID
	notification.Metadata["twilio_status"] = resp.Status
	notification.Metadata["twilio_segments"] = resp.NumSegments

	// Check for errors in response
	if resp.ErrorCode != nil && *resp.ErrorCode > 0 {
		return fmt.Errorf("twilio error %d: %s", *resp.ErrorCode, resp.ErrorMessage)
	}

	return nil
}

// HealthCheck checks if the Twilio API is reachable.
func (p *Provider) HealthCheck(ctx context.Context) error {
	// Use account info endpoint for health check
	endpoint := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s.json", p.config.AccountSID)
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	req.SetBasicAuth(p.config.AccountSID, p.config.AuthToken)

	resp, err := p.client.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: HTTP %d", resp.StatusCode)
	}

	return nil
}

// ValidatePhoneNumber validates a phone number format.
func ValidatePhoneNumber(phone string) error {
	if !phoneRegex.MatchString(phone) {
		return ErrInvalidPhoneNumber
	}
	return nil
}
