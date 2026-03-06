package nexmo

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

// NewProvider creates a new Nexmo SMS provider.
// Returns an error if config is nil or invalid.
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("nexmo: config is nil")
	}
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("nexmo: invalid config: %w", err)
	}
	return &Provider{
		config: config,
		client: NewClient(config),
	}, nil
}

// New creates a new Nexmo SMS provider.
// Deprecated: Use NewProvider instead. Panics if config is nil or invalid.
func New(config *Config) *Provider {
	p, err := NewProvider(config)
	if err != nil {
		panic(err.Error())
	}
	return p
}

func (p *Provider) Name() string {
	return "nexmo"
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
	messageType := "text"
	if containsUnicode(notification.Body) {
		messageType = "unicode"
	}
	from := p.config.FromName
	statusCallback := p.config.StatusCallbackURL
	if callbackURL, ok := notification.Metadata["nexmo_status_callback"]; ok {
		statusCallback = callbackURL
	}
	req := &MessageRequest{
		From:            from,
		To:              notification.Recipient.Phone,
		Text:            notification.Body,
		Type:            messageType,
		StatusReportReq: 0,
		Callback:        statusCallback,
	}
	if statusCallback != "" {
		req.StatusReportReq = 1
	}
	if notification.ExpiresAt != nil {
		ttl := notification.ExpiresAt.Sub(notification.CreatedAt).Milliseconds()
		if ttl > 20000 && ttl <= 604800000 {
			req.TTL = ttl
		}
	}
	if notification.ID != "" && len(notification.ID) <= 40 {
		req.ClientRef = notification.ID
	}
	resp, err := p.client.SendMessage(ctx, req)
	if err != nil {
		return WrapError(err, "failed to send SMS")
	}
	if notification.Metadata == nil {
		notification.Metadata = make(map[string]string)
	}
	if len(resp.Messages) > 0 {
		msg := resp.Messages[0]
		notification.Metadata["nexmo_message_id"] = msg.MessageID
		notification.Metadata["nexmo_status"] = msg.Status
		notification.Metadata["nexmo_message_count"] = resp.MessageCount
		notification.Metadata["nexmo_network"] = msg.Network
		notification.Metadata["nexmo_price"] = msg.MessagePrice
		notification.Metadata["nexmo_balance"] = msg.RemainingBalance
		if !msg.IsSuccess() {
			return fmt.Errorf("nexmo error %s: %s", msg.Status, msg.ErrorText)
		}
	}
	return nil
}

func (p *Provider) HealthCheck(ctx context.Context) error {
	endpoint := fmt.Sprintf("https://rest.nexmo.com/account/get-balance?api_key=%s&api_secret=%s",
		p.config.APIKey, p.config.APISecret)
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}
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

func containsUnicode(s string) bool {
	for _, r := range s {
		if r > 127 {
			return true
		}
	}
	return false
}
