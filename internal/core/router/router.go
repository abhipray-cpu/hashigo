package router

import (
	"context"
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Router selects the best provider for a notification based on channel and health status.
// It implements intelligent routing with fallback logic.
// 1. Prefer healthy providers.
// 2. Fall back to degraded providers if no healthy ones are available.
// 3. Skip unhealthy providers.
// 4. Return error if all providers are unhealthy.
type Router struct {
	registry      *Registry
	healthChecker *HealthChecker
}

// NewRouter creates a new Router with the given registry and health checker.
func NewRouter(registry *Registry, healthChecker *HealthChecker) *Router {
	return &Router{
		registry:      registry,
		healthChecker: healthChecker,
	}
}

// Route selects the best provider for the given notification.
// It considers both channel matching and provider health status.
func (r *Router) Route(notification *domain.Notification) (outbound.Provider, error) {
	return r.RouteWithContext(context.Background(), notification)
}

// RouteWithContext selects the best provider with context support.
// It allows cancellation and timeout handling.
func (r *Router) RouteWithContext(ctx context.Context, notification *domain.Notification) (outbound.Provider, error) {
	// Check context first
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Validate notification
	if notification == nil {
		return nil, fmt.Errorf("notification cannot be nil")
	}

	// Validate channel
	if !notification.Channel.IsValid() {
		return nil, fmt.Errorf("invalid channel: %d", notification.Channel)
	}

	// Platform-specific routing for push notifications
	if notification.Channel == domain.ChannelPush {
		provider, err := r.routePushNotification(ctx, notification)
		if provider != nil || err != nil {
			return provider, err
		}
		// Fall through to default routing if platform-specific routing didn't find a provider
	}

	// Get all providers for this channel
	providers, err := r.registry.GetAll(notification.Channel)
	if err != nil {
		return nil, err
	}

	// Select provider based on health status
	// Priority: Health > Degraded > Unhealthy (skip)
	var healthyProviders []outbound.Provider
	var degradedProviders []outbound.Provider

	for _, provider := range providers {
		health := r.healthChecker.GetHealth(provider)

		switch health.State {
		case HealthStateHealthy:
			healthyProviders = append(healthyProviders, provider)
		case HealthStateDegraded:
			degradedProviders = append(degradedProviders, provider)
		case HealthStateUnhealthy:
			// Skip unhealthy providers
			continue
		}
	}

	// Prefer healthy providers
	if len(healthyProviders) > 0 {
		return healthyProviders[0], nil
	}

	// Fall back to degraded providers
	if len(degradedProviders) > 0 {
		return degradedProviders[0], nil
	}

	// All providers are unhealthy
	return nil, domain.ErrProviderUnavailable
}

// routePushNotification handles platform-specific routing for push notifications.
// It detects the platform from the device token and routes to the appropriate provider.
// Returns (provider, nil) on success, (nil, nil) to fall back to default routing, or (nil, error) on error.
func (r *Router) routePushNotification(ctx context.Context, notification *domain.Notification) (outbound.Provider, error) {
	if notification.Recipient.DeviceToken == "" {
		return nil, nil // Fall back to default routing
	}

	// Respect context cancellation before doing work
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled during push routing: %w", err)
	}

	// Detect platform from device token
	platform := domain.DetectPushPlatform(notification.Recipient.DeviceToken)

	var preferredProviderName string
	switch platform {
	case domain.PushPlatformAPNS:
		preferredProviderName = "apns"
	case domain.PushPlatformFCM:
		preferredProviderName = "fcm"
	default:
		// Unknown platform, fall back to default routing
		return nil, nil
	}

	// Try to get the platform-specific provider
	provider := r.registry.GetByName(domain.ChannelPush, preferredProviderName)
	if provider == nil {
		// Platform-specific provider not available, fall back to default routing
		return nil, nil
	}

	// Check provider health
	health := r.healthChecker.GetHealth(provider)
	if health.State == HealthStateHealthy || health.State == HealthStateDegraded {
		return provider, nil
	}

	// Provider is unhealthy, fall back to default routing
	return nil, nil
}

// GetRegistry returns the registry instance.
// This allows inspection and testing of the routing configuration.
func (r *Router) GetRegistry() *Registry {
	return r.registry
}

// GetHealthChecker returns the health checker instance.
// This allows inspection and testing of provider health status.
func (r *Router) GetHealthChecker() *HealthChecker {
	return r.healthChecker
}
