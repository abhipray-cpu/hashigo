package outbound

import (
	"context"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider defines the interface for notification delivery providers.
// Each provider adapter must implement this interface.
type Provider interface {
	// Send sends a notification through the provider.
	// Returns an error if the send fails.
	// The error should be wrapped in domain.
	Send(ctx context.Context, notification *domain.Notification) error

	// Name returns the unique name of the provider.
	Name() string

	// Support checks if the provider supports the given channel.
	Support(channel domain.Channel) bool

	// HealthCheck verifies the provider is healthy and can accept requests.
	// This is used by the circuit breaker to determine provider availability.
	HealthCheck(ctx context.Context) error
}
