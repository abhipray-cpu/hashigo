// internal/core/router/registry.go
package router

import (
	"fmt"
	"sync"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Registry is a thread-safe provider registry.
// It maps channels to their registered providers and supports multiple providers per channel.
type Registry struct {
	// providers maps channel to a list of providers (for fallback/load balancing)
	providers map[domain.Channel][]outbound.Provider

	// mu protects concurrent access to the providers map
	mu sync.RWMutex
}

// NewRegistry creates a new Registry instance.
func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[domain.Channel][]outbound.Provider),
	}
}

// Register adds a provider for a specific channel.
// Multiple providers can be registered for the same channel (for fallback).
// Providers are returned in registration order.
func (r *Registry) Register(channel domain.Channel, provider outbound.Provider) error {
	if provider == nil {
		return fmt.Errorf("provider cannot be nil")
	}

	if !channel.IsValid() {
		return fmt.Errorf("invalid channel: %d", channel)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Append to existing providers for this channel
	r.providers[channel] = append(r.providers[channel], provider)

	return nil
}

// Get returns the first registered provider for a channel.
// If multiple providers are registered, returns the first one (primary).
func (r *Registry) Get(channel domain.Channel) (outbound.Provider, error) {
	if !channel.IsValid() {
		return nil, fmt.Errorf("invalid channel: %d", channel)
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	providers, exists := r.providers[channel]
	if !exists || len(providers) == 0 {
		return nil, domain.ErrProviderNotFound
	}

	return providers[0], nil
}

// GetAll returns all registered providers for a channel.
// Providers are returned in registration order (for fallback logic).
func (r *Registry) GetAll(channel domain.Channel) ([]outbound.Provider, error) {
	if !channel.IsValid() {
		return nil, fmt.Errorf("invalid channel: %d", channel)
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	providers, exists := r.providers[channel]
	if !exists || len(providers) == 0 {
		return nil, domain.ErrProviderNotFound
	}

	// Return a copy to prevent external modification
	result := make([]outbound.Provider, len(providers))
	copy(result, providers)

	return result, nil
}

// Unregister removes a specific provider by name from a channel.
func (r *Registry) Unregister(channel domain.Channel, providerName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	providers, exists := r.providers[channel]
	if !exists || len(providers) == 0 {
		return fmt.Errorf("no providers registered for channel %s", channel.String())
	}

	// Find and remove the provider
	found := false
	newProviders := make([]outbound.Provider, 0, len(providers))
	for _, p := range providers {
		if p.Name() != providerName {
			newProviders = append(newProviders, p)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("provider %s not found for channel %s", providerName, channel.String())
	}

	// Update or remove the channel entry
	if len(newProviders) == 0 {
		delete(r.providers, channel)
	} else {
		r.providers[channel] = newProviders
	}

	return nil
}

// Has checks if a channel has at least one registered provider.
func (r *Registry) Has(channel domain.Channel) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providers, exists := r.providers[channel]
	return exists && len(providers) > 0
}

// ListChannels returns a list of all channels that have registered providers.
func (r *Registry) ListChannels() []domain.Channel {
	r.mu.RLock()
	defer r.mu.RUnlock()

	channels := make([]domain.Channel, 0, len(r.providers))
	for channel := range r.providers {
		if len(r.providers[channel]) > 0 {
			channels = append(channels, channel)
		}
	}

	return channels
}

// Count returns the total number of registered channels (not providers).
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	count := 0
	for _, providers := range r.providers {
		if len(providers) > 0 {
			count++
		}
	}

	return count
}

// AllProviders returns all registered providers across all channels.
func (r *Registry) AllProviders() []outbound.Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var all []outbound.Provider
	for _, providers := range r.providers {
		all = append(all, providers...)
	}

	return all
}

// GetByName returns a provider by its name for a specific channel.
// Returns nil if no provider with that name is registered for the channel.
func (r *Registry) GetByName(channel domain.Channel, providerName string) outbound.Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providers, exists := r.providers[channel]
	if !exists {
		return nil
	}

	for _, provider := range providers {
		if provider.Name() == providerName {
			return provider
		}
	}

	return nil
}
