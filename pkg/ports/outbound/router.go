package outbound

import (
	"context"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Router defines the interface for routing a notification to the appropriate provider.
// Implementations select a provider based on channel, health, and strategy.
type Router interface {
	// Route selects a provider for the given notification using a background context.
	Route(notification *domain.Notification) (Provider, error)

	// RouteWithContext selects a provider for the given notification, respecting
	// the supplied context for cancellation and deadline propagation.
	RouteWithContext(ctx context.Context, notification *domain.Notification) (Provider, error)
}
