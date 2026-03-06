package outbound

import "github.com/abhipray-cpu/hashigo/pkg/domain"

// Pipeline defines the interface for a notification admission pipeline.
// Implementations can apply validation, enrichment, or filtering stages
// before a notification is routed and dispatched.
type Pipeline interface {
	// Process runs a single notification through the pipeline.
	// Returns an error if any stage rejects the notification.
	Process(notification *domain.Notification) error

	// ProcessBatch runs multiple notifications through the pipeline.
	// Returns a slice of errors (one per notification; nil means success).
	ProcessBatch(notifications []*domain.Notification) []error
}
