package domain

import (
	"fmt"
	"strings"
)

// Priority represents the urgency level of a notification.
type Priority int

const (
	// PriorityHigh indicates highest priority notifications (processed first).
	PriorityHigh Priority = 1
	// PriorityMedium indicates medium priority notifications.
	PriorityMedium Priority = 2
	// PriorityLow indicates lowest priority notifications.
	PriorityLow Priority = 3
)

// String returns the string representation of the priority.
func (p Priority) String() string {
	switch p {
	case PriorityHigh:
		return "high"
	case PriorityMedium:
		return "medium"
	case PriorityLow:
		return "low"
	default:
		return "unknown"
	}
}

// IsValid checks if the priority value is valid.
func (p Priority) IsValid() bool {
	return p >= PriorityHigh && p <= PriorityLow
}

// ParsePriority parses a string into a Priority value.
// It is case-insensitive.
func ParsePriority(s string) (Priority, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "high":
		return PriorityHigh, nil
	case "medium":
		return PriorityMedium, nil
	case "low":
		return PriorityLow, nil
	default:
		return Priority(0), fmt.Errorf("invalid priority: %s", s)
	}
}

// MarshalJSON implements json.Marshaler interface.
func (p Priority) MarshalJSON() ([]byte, error) {
	return []byte(`"` + p.String() + `"`), nil
}

// UnmarshalJSON implements json.Unmarshaler interface.
func (p *Priority) UnmarshalJSON(data []byte) error {
	// Remove quotes from JSON string
	s := strings.Trim(string(data), `"`)

	parsed, err := ParsePriority(s)
	if err != nil {
		return err
	}

	*p = parsed
	return nil
}
