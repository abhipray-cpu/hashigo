package domain

import (
	"fmt"
	"strings"
)

// Status represents the current state of a notification.
type Status int

const (
	// StatusPending indicates the notification is queued and waiting to be sent.
	StatusPending Status = 1
	// StatusSent indicates the notification was successfully sent.
	StatusSent Status = 2
	// StatusFailed indicates the notification failed to send.
	StatusFailed Status = 3
	// StatusRetrying indicates the notification is being retried after a failure.
	StatusRetrying Status = 4
	// StatusDead indicates the notification has permanently failed and will not be retried.
	StatusDead Status = 5
)

// String returns the string representation of the status.
func (s Status) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusSent:
		return "sent"
	case StatusFailed:
		return "failed"
	case StatusRetrying:
		return "retrying"
	case StatusDead:
		return "dead"
	default:
		return "unknown"
	}
}

// IsValid checks if the status value is valid.
func (s Status) IsValid() bool {
	return s >= StatusPending && s <= StatusDead
}

// IsTerminal returns true if the status is a terminal state (no further transitions allowed).
func (s Status) IsTerminal() bool {
	return s == StatusSent || s == StatusDead
}

// CanTransitionTo checks if a transition from current status to target status is valid.
// Valid state transitions:
//   - Pending -> Sent, Failed, Retrying
//   - Failed -> Retrying, Dead
//   - Retrying -> Sent, Failed, Dead
//   - Sent -> (terminal, no transitions)
//   - Dead -> (terminal, no transitions)
func (s Status) CanTransitionTo(target Status) bool {
	// No self-transitions allowed
	if s == target {
		return false
	}

	// Terminal states cannot transition
	if s.IsTerminal() {
		return false
	}

	switch s {
	case StatusPending:
		return target == StatusSent || target == StatusFailed || target == StatusRetrying
	case StatusFailed:
		return target == StatusRetrying || target == StatusDead
	case StatusRetrying:
		return target == StatusSent || target == StatusFailed || target == StatusDead
	default:
		return false
	}
}

// ParseStatus parses a string into a Status value.
// It is case-insensitive.
func ParseStatus(str string) (Status, error) {
	switch strings.ToLower(strings.TrimSpace(str)) {
	case "pending":
		return StatusPending, nil
	case "sent":
		return StatusSent, nil
	case "failed":
		return StatusFailed, nil
	case "retrying":
		return StatusRetrying, nil
	case "dead":
		return StatusDead, nil
	default:
		return Status(0), fmt.Errorf("invalid status: %s", str)
	}
}

// MarshalJSON implements json.Marshaler interface.
func (s Status) MarshalJSON() ([]byte, error) {
	return []byte(`"` + s.String() + `"`), nil
}

// UnmarshalJSON implements json.Unmarshaler interface.
func (s *Status) UnmarshalJSON(data []byte) error {
	// Remove quotes from JSON string
	str := strings.Trim(string(data), `"`)

	parsed, err := ParseStatus(str)
	if err != nil {
		return err
	}

	*s = parsed
	return nil
}
