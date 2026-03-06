package apn

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Provider implements the outbound.Provider interface for APNS
type Provider struct {
	config     *Config
	client     *Client
	sendCount  int64
	errorCount int64
}

// NewProvider creates a new APNS provider
func NewProvider(config *Config) (outbound.Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid APNS config: %w", err)
	}

	client, err := NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create APNS client: %w", err)
	}

	return &Provider{
		config: config,
		client: client,
	}, nil
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "apns"
}

// Support checks if the provider supports the given channel
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelPush
}

// Send sends a push notification via APNS
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	if notification == nil {
		return domain.NewProviderError("apns", "send", fmt.Errorf("notification is nil"))
	}

	if !p.Support(notification.Channel) {
		return domain.NewProviderError("apns", "send", fmt.Errorf("unsupported channel: %s", notification.Channel))
	}

	// Validate device token
	if notification.Recipient.DeviceToken == "" {
		return domain.NewProviderError("apns", "send", fmt.Errorf("device token is required"))
	}

	// Detect platform - APNS should only handle APNS tokens
	platform := domain.DetectPushPlatform(notification.Recipient.DeviceToken)
	if platform != domain.PushPlatformAPNS && platform != domain.PushPlatformUnknown {
		return domain.NewProviderError("apns", "send", fmt.Errorf("token format appears to be %s, not APNS", platform))
	}

	// Build APNS request
	req := p.buildAPNSRequest(notification)

	// Calculate expiration
	var expiration int64
	if notification.ExpiresAt != nil {
		expiration = notification.ExpiresAt.Unix()
	}

	// Map priority
	priority := p.mapPriority(notification.Priority)

	// Retry logic
	var lastErr error
	for attempt := 0; attempt <= p.config.MaxRetries; attempt++ {
		resp, err := p.client.Send(ctx, notification.Recipient.DeviceToken, req, notification.ID, priority, expiration)
		if err != nil {
			lastErr = err

			// Check if error is retryable
			if apnsErr, ok := err.(*APNSError); ok && !apnsErr.Retryable {
				atomic.AddInt64(&p.errorCount, 1)
				return domain.NewProviderError("apns", "send", err)
			}

			// Check if we should retry
			if attempt < p.config.MaxRetries {
				continue
			}

			atomic.AddInt64(&p.errorCount, 1)
			return domain.NewProviderError("apns", "send", err)
		}

		// Check response status
		if resp.StatusCode != StatusSuccess {
			err := ParseErrorResponse(resp)
			lastErr = err

			// Check if error is retryable
			if apnsErr, ok := err.(*APNSError); ok && !apnsErr.Retryable {
				atomic.AddInt64(&p.errorCount, 1)
				return domain.NewProviderError("apns", "send", err)
			}

			// Check if we should retry
			if attempt < p.config.MaxRetries {
				continue
			}

			atomic.AddInt64(&p.errorCount, 1)
			return domain.NewProviderError("apns", "send", err)
		}

		// Success - close response body
		_ = resp.Body.Close()
		atomic.AddInt64(&p.sendCount, 1)
		return nil
	}

	atomic.AddInt64(&p.errorCount, 1)
	return domain.NewProviderError("apns", "send", lastErr)
}

// buildAPNSRequest builds an APNS request from a notification
func (p *Provider) buildAPNSRequest(notification *domain.Notification) *APNSRequest {
	req := &APNSRequest{
		APS: APSPayload{
			Sound: "default",
		},
		CustomData: make(map[string]interface{}),
	}

	// Set alert
	if notification.Subject != "" || notification.Body != "" {
		req.APS.Alert = &APNSAlert{
			Title: notification.Subject,
			Body:  notification.Body,
		}
	} else if notification.Body != "" {
		req.APS.Alert = notification.Body
	}

	// Add custom metadata
	for k, v := range notification.Metadata {
		req.CustomData[k] = v
	}

	return req
}

// mapPriority maps domain priority to APNS priority
func (p *Provider) mapPriority(priority domain.Priority) int {
	switch priority {
	case domain.PriorityHigh:
		return 10
	case domain.PriorityMedium, domain.PriorityLow:
		return 5
	default:
		return 10
	}
}

// HealthCheck performs a health check
func (p *Provider) HealthCheck(ctx context.Context) error {
	// For APNS, we can't really do a health check without sending a notification
	// So we just validate the config
	return p.config.Validate()
}

// GetStats returns provider statistics
func (p *Provider) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"send_count":  atomic.LoadInt64(&p.sendCount),
		"error_count": atomic.LoadInt64(&p.errorCount),
	}
}

// Close closes the provider
func (p *Provider) Close(ctx context.Context) error {
	// Nothing to close for APNS
	return nil
}
