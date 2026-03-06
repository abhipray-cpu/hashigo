package admission

import (
	"fmt"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
)

// EnricherConfigs hold configuration for the Enricher.
type EnricherConfig struct {
	// DefaultPriority is the priority assigned when not specified.
	DefaultPriority domain.Priority

	// DefaultMaxRetries is the maximum retry attempts when not specified.
	DefaultMaxRetries int

	// DefaultStatus is the initial status (typically Pending)
	DefaultStatus domain.Status

	// IDGenerator is a function to generate unique IDs (allow custom implementation)
	IDGenerator func() string

	// TimeProvider is a function to get current time (allow mocking in test)
	TimeProvider func() time.Time
}

// DefaultEnricherConfig returns the default configurations for the Enricher.
func DefaultEnricherConfig() *EnricherConfig {
	return &EnricherConfig{
		DefaultPriority:   domain.PriorityMedium,
		DefaultMaxRetries: 5,
		DefaultStatus:     domain.StatusPending,
		IDGenerator:       generateULID,
		TimeProvider:      time.Now,
	}
}

// Enricher enriches notifications with default values.
// It's designed to be extensible for the future channels and customizable defaults.
type Enricher struct {
	config *EnricherConfig
}

// NewEnricher creates a new Enricher with default configuration.
func NewEnricher() *Enricher {
	return &Enricher{
		config: DefaultEnricherConfig(),
	}
}

// NewEnricherWithDefaults creates a new Enricher with custom default priority and max retries.
// This allows users to configure defaults without modifying the core logic.
func NewEnricherWithDefaults(defaultPriority domain.Priority, defaultMaxRetries int) *Enricher {
	config := DefaultEnricherConfig()
	config.DefaultPriority = defaultPriority
	config.DefaultMaxRetries = defaultMaxRetries
	return &Enricher{
		config: config,
	}
}

// NewEnricherWithConfig creates a new Enricher with custom configuration.
// This provides maximum flexibility for extension and customization.
func NewEnricherWithConfig(config *EnricherConfig) *Enricher {
	if config == nil {
		config = DefaultEnricherConfig()
	}
	return &Enricher{
		config: config,
	}
}

// Enrich adds default values to the notification if not already set.
// It's designed to be channel-agnostic and work with any current or future channel.
func (e *Enricher) Enrich(n *domain.Notification) error {
	if n == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	// Generate ID if not present
	if n.ID == "" {
		n.ID = e.config.IDGenerator()
	}

	// Set default priority if not speicified(0 means unset)
	if n.Priority == 0 {
		n.Priority = e.config.DefaultPriority
	}

	// Set default status if not specified (0 means unset)
	if n.Status == 0 {
		n.Status = e.config.DefaultStatus
	}

	// Set timestamps if not present
	now := e.config.TimeProvider()
	if n.CreatedAt.IsZero() {
		n.CreatedAt = now
	}
	if n.UpdatedAt.IsZero() {
		n.UpdatedAt = now
	}

	// Set default max retries if not specified
	if n.MaxRetries == 0 {
		n.MaxRetries = e.config.DefaultMaxRetries
	}

	// Initialize retry count (should be 0 for new notifications)
	// This is explicit to show intent, even though Go defaults to 0
	if n.RetryCount < 0 {
		n.RetryCount = 0
	}

	return nil
}

// generateULID generates a unique ULID (Universally Unique Lexicographically Sortable Identifier).
// ULIDs are:
// - Sortable by creation time
// - 26 characters (vs UUID's 36)
// - Case-insensitive
// - URL-safe
// - Monotonic (time-ordered)
func generateULID() string {
	return ulid.Make().String()
}
