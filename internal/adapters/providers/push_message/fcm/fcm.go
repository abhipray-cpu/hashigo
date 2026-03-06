// internal/adapters/providers/push/fcm/fcm.go
package fcm

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Provider implements the FCM push notification provider.
type Provider struct {
	name       string
	client     *Client
	config     *Config
	sendCount  int64
	errorCount int64
}

// NewProvider creates a new FCM provider.
func NewProvider(config *Config) (*Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid FCM config: %w", err)
	}

	return &Provider{
		name:   "fcm",
		client: NewClient(config),
		config: config,
	}, nil
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return p.name
}

// Support checks if the provider supports the given channel.
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelPush
}

// Send sends a push notification via FCM.
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	// Validate notification
	if notification == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	if notification.Channel != domain.ChannelPush {
		return fmt.Errorf("unsupported channel: %s", notification.Channel.String())
	}

	if notification.Recipient.DeviceToken == "" {
		return fmt.Errorf("device token is required for FCM")
	}

	// Detect platform - FCM should only handle FCM tokens
	platform := domain.DetectPushPlatform(notification.Recipient.DeviceToken)
	if platform != domain.PushPlatformFCM && platform != domain.PushPlatformUnknown {
		return fmt.Errorf("token format appears to be %s, not FCM", platform.String())
	}

	// Build FCM request
	req := p.buildFCMRequest(notification)

	// Send with retries
	var lastErr error
	for attempt := 0; attempt <= p.config.MaxRetries; attempt++ {
		resp, err := p.client.Send(ctx, req)
		if err != nil {
			lastErr = err

			// Check if error is retryable
			if fcmErr, ok := err.(*FCMError); ok && !fcmErr.Retryable {
				atomic.AddInt64(&p.errorCount, 1)
				return domain.NewProviderError("fcm", "send", err)
			}

			// Check if we should retry
			if attempt < p.config.MaxRetries {
				continue
			}

			atomic.AddInt64(&p.errorCount, 1)
			return domain.NewProviderError("fcm", "send", err)
		}

		// Check if send was successful
		if resp.Failure > 0 && len(resp.Results) > 0 {
			result := resp.Results[0]
			if result.Error != "" {
				err := ParseFCMError(result.Error, 200)
				lastErr = err

				// Check if error is retryable
				if fcmErr, ok := err.(*FCMError); ok && !fcmErr.Retryable {
					atomic.AddInt64(&p.errorCount, 1)
					return domain.NewProviderError("fcm", "send", err)
				}

				// Check if we should retry
				if attempt < p.config.MaxRetries {
					continue
				}

				atomic.AddInt64(&p.errorCount, 1)
				return domain.NewProviderError("fcm", "send", err)
			}
		}

		// Success
		atomic.AddInt64(&p.sendCount, 1)
		return nil
	}

	atomic.AddInt64(&p.errorCount, 1)
	return domain.NewProviderError("fcm", "send", lastErr)
}

// buildFCMRequest builds an FCM request from a notification.
func (p *Provider) buildFCMRequest(notification *domain.Notification) *FCMRequest {
	req := &FCMRequest{
		To: notification.Recipient.DeviceToken,
		Notification: &FCMNotification{
			Title: notification.Subject,
			Body:  notification.Body,
		},
		Priority: "high",
	}

	// Add metadata as data payload
	if len(notification.Metadata) > 0 {
		req.Data = make(map[string]interface{})
		for k, v := range notification.Metadata {
			req.Data[k] = v
		}
	}

	// Set TTL if expiration is set
	if notification.ExpiresAt != nil && !notification.ExpiresAt.IsZero() {
		ttl := int(notification.ExpiresAt.Sub(notification.CreatedAt).Seconds())
		if ttl > 0 {
			req.TimeToLive = ttl
		}
	}

	// Set priority based on notification priority
	switch notification.Priority {
	case domain.PriorityHigh:
		req.Priority = "high"
	case domain.PriorityMedium, domain.PriorityLow:
		req.Priority = "normal"
	}

	return req
}

// HealthCheck performs a health check on the FCM provider.
func (p *Provider) HealthCheck(ctx context.Context) error {
	// For FCM, we can't really do a health check without sending a message
	// So we just validate the configuration
	if err := p.config.Validate(); err != nil {
		return fmt.Errorf("FCM health check failed: %w", err)
	}
	return nil
}

// GetStats returns provider statistics.
func (p *Provider) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"provider":    p.name,
		"send_count":  atomic.LoadInt64(&p.sendCount),
		"error_count": atomic.LoadInt64(&p.errorCount),
		"endpoint":    p.config.Endpoint,
		"dry_run":     p.config.DryRun,
		"max_retries": p.config.MaxRetries,
	}
}

// Close closes the provider and releases resources.
func (p *Provider) Close() error {
	// Nothing to close for HTTP client
	return nil
}

// Ensure Provider implements the outbound.Provider interface.
var _ outbound.Provider = (*Provider)(nil)
