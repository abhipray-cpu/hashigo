package plivo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

var _ outbound.Provider = (*Provider)(nil)

var phoneRegex = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)

type Provider struct {
	config *Config
	client *Client
}

// NewProvider creates a new Plivo SMS provider.
// Returns an error if config is nil or invalid.
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("plivo: config is nil")
	}
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("plivo: invalid config: %w", err)
	}
	return &Provider{
		config: config,
		client: NewClient(config),
	}, nil
}

// New creates a new Plivo SMS provider.
// Deprecated: Use NewProvider instead. Panics if config is nil or invalid.
func New(config *Config) *Provider {
	p, err := NewProvider(config)
	if err != nil {
		panic(err.Error())
	}
	return p
}

func (p *Provider) Name() string {
	return "plivo"
}

func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelSMS
}

func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	if notification == nil {
		return errors.New("notification is nil")
	}
	if !p.Support(notification.Channel) {
		return fmt.Errorf("unsupported channel: %s", notification.Channel)
	}
	if notification.Recipient.Phone == "" {
		return ErrInvalidRecipient
	}
	if !phoneRegex.MatchString(notification.Recipient.Phone) {
		return ErrInvalidPhoneNumber
	}
	if notification.Body == "" {
		return ErrEmptyBody
	}

	if err := ctx.Err(); err != nil {
		return ErrContextCanceled
	}

	statusCallback := p.config.StatusCallbackURL
	if callbackURL, ok := notification.Metadata["plivo_status_callback"]; ok {
		statusCallback = callbackURL
	}

	req := &MessageRequest{
		Src:    p.config.FromNumber,
		Dst:    notification.Recipient.Phone,
		Text:   notification.Body,
		Type:   "sms",
		URL:    statusCallback,
		Method: "POST",
		Log:    true,
	}

	resp, err := p.client.SendMessage(ctx, req)
	if err != nil {
		return WrapError(err, "failed to send SMS")
	}

	if notification.Metadata == nil {
		notification.Metadata = make(map[string]string)
	}

	notification.Metadata["plivo_api_id"] = resp.APIID
	notification.Metadata["plivo_message"] = resp.Message
	if len(resp.MessageUUIDs) > 0 {
		notification.Metadata["plivo_message_uuid"] = resp.MessageUUIDs[0]
	}

	if resp.Error != "" {
		return fmt.Errorf("plivo error: %s", resp.Error)
	}

	return nil
}

func (p *Provider) HealthCheck(ctx context.Context) error {
	endpoint := fmt.Sprintf("%s/Account/%s/", p.config.BaseURL, p.config.AuthID)

	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	req.SetBasicAuth(p.config.AuthID, p.config.AuthToken)

	resp, err := p.client.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: HTTP %d", resp.StatusCode)
	}

	return nil
}

func ValidatePhoneNumber(phone string) error {
	if !phoneRegex.MatchString(phone) {
		return ErrInvalidPhoneNumber
	}
	return nil
}
