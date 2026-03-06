package domain_test

import (
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestStatus_String(t *testing.T) {
	tests := []struct {
		name   string
		status domain.Status
		want   string
	}{
		{"Pending status", domain.StatusPending, "pending"},
		{"Sent status", domain.StatusSent, "sent"},
		{"Failed status", domain.StatusFailed, "failed"},
		{"Retrying status", domain.StatusRetrying, "retrying"},
		{"Dead status", domain.StatusDead, "dead"},
		{"Unknown status", domain.Status(99), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.String(); got != tt.want {
				t.Errorf("Status.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatus_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		status domain.Status
		want   bool
	}{
		{"Pending is valid", domain.StatusPending, true},
		{"Sent is valid", domain.StatusSent, true},
		{"Failed is valid", domain.StatusFailed, true},
		{"Retrying is valid", domain.StatusRetrying, true},
		{"Dead is valid", domain.StatusDead, true},
		{"Zero is invalid", domain.Status(0), false},
		{"Negative is invalid", domain.Status(-1), false},
		{"Out of range is invalid", domain.Status(99), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.IsValid(); got != tt.want {
				t.Errorf("Status.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseStatus(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    domain.Status
		wantErr bool
	}{
		{"Parse pending", "pending", domain.StatusPending, false},
		{"Parse PENDING", "PENDING", domain.StatusPending, false},
		{"Parse sent", "sent", domain.StatusSent, false},
		{"Parse SENT", "SENT", domain.StatusSent, false},
		{"Parse failed", "failed", domain.StatusFailed, false},
		{"Parse FAILED", "FAILED", domain.StatusFailed, false},
		{"Parse retrying", "retrying", domain.StatusRetrying, false},
		{"Parse RETRYING", "RETRYING", domain.StatusRetrying, false},
		{"Parse dead", "dead", domain.StatusDead, false},
		{"Parse DEAD", "DEAD", domain.StatusDead, false},
		{"Parse empty string", "", domain.Status(0), true},
		{"Parse invalid", "invalid", domain.Status(0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.ParseStatus(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseStatus() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatus_CanTransitionTo(t *testing.T) {
	tests := []struct {
		name string
		from domain.Status
		to   domain.Status
		want bool
	}{
		// Valid transitions from Pending
		{"Pending -> Sent", domain.StatusPending, domain.StatusSent, true},
		{"Pending -> Failed", domain.StatusPending, domain.StatusFailed, true},
		{"Pending -> Retrying", domain.StatusPending, domain.StatusRetrying, true},

		// Invalid transitions from Pending
		{"Pending -> Dead", domain.StatusPending, domain.StatusDead, false},
		{"Pending -> Pending", domain.StatusPending, domain.StatusPending, false},

		// Valid transitions from Failed
		{"Failed -> Retrying", domain.StatusFailed, domain.StatusRetrying, true},
		{"Failed -> Dead", domain.StatusFailed, domain.StatusDead, true},

		// Invalid transitions from Failed
		{"Failed -> Sent", domain.StatusFailed, domain.StatusSent, false},
		{"Failed -> Pending", domain.StatusFailed, domain.StatusPending, false},
		{"Failed -> Failed", domain.StatusFailed, domain.StatusFailed, false},

		// Valid transitions from Retrying
		{"Retrying -> Sent", domain.StatusRetrying, domain.StatusSent, true},
		{"Retrying -> Failed", domain.StatusRetrying, domain.StatusFailed, true},
		{"Retrying -> Dead", domain.StatusRetrying, domain.StatusDead, true},

		// Invalid transitions from Retrying
		{"Retrying -> Pending", domain.StatusRetrying, domain.StatusPending, false},
		{"Retrying -> Retrying", domain.StatusRetrying, domain.StatusRetrying, false},

		// Terminal states (no transitions allowed)
		{"Sent -> any", domain.StatusSent, domain.StatusFailed, false},
		{"Sent -> Pending", domain.StatusSent, domain.StatusPending, false},
		{"Sent -> Sent", domain.StatusSent, domain.StatusSent, false},
		{"Dead -> any", domain.StatusDead, domain.StatusPending, false},
		{"Dead -> Retrying", domain.StatusDead, domain.StatusRetrying, false},
		{"Dead -> Dead", domain.StatusDead, domain.StatusDead, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.CanTransitionTo(tt.to); got != tt.want {
				t.Errorf("Status.CanTransitionTo() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		name   string
		status domain.Status
		want   bool
	}{
		{"Sent is terminal", domain.StatusSent, true},
		{"Dead is terminal", domain.StatusDead, true},
		{"Pending is not terminal", domain.StatusPending, false},
		{"Failed is not terminal", domain.StatusFailed, false},
		{"Retrying is not terminal", domain.StatusRetrying, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.IsTerminal(); got != tt.want {
				t.Errorf("Status.IsTerminal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatus_MarshalJSON(t *testing.T) {
	tests := []struct {
		name   string
		status domain.Status
		want   string
	}{
		{"Marshal pending", domain.StatusPending, `"pending"`},
		{"Marshal sent", domain.StatusSent, `"sent"`},
		{"Marshal failed", domain.StatusFailed, `"failed"`},
		{"Marshal retrying", domain.StatusRetrying, `"retrying"`},
		{"Marshal dead", domain.StatusDead, `"dead"`},
		{"Marshal unknown", domain.Status(99), `"unknown"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.status.MarshalJSON()
			if err != nil {
				t.Errorf("Status.MarshalJSON() error = %v", err)
				return
			}
			if string(got) != tt.want {
				t.Errorf("Status.MarshalJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestStatus_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		want    domain.Status
		wantErr bool
	}{
		{"Unmarshal pending", `"pending"`, domain.StatusPending, false},
		{"Unmarshal PENDING", `"PENDING"`, domain.StatusPending, false},
		{"Unmarshal sent", `"sent"`, domain.StatusSent, false},
		{"Unmarshal failed", `"failed"`, domain.StatusFailed, false},
		{"Unmarshal retrying", `"retrying"`, domain.StatusRetrying, false},
		{"Unmarshal dead", `"dead"`, domain.StatusDead, false},
		{"Unmarshal invalid", `"invalid"`, domain.Status(0), true},
		{"Unmarshal empty", `""`, domain.Status(0), true},
		{"Unmarshal non-string", `123`, domain.Status(0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s domain.Status
			err := s.UnmarshalJSON([]byte(tt.json))
			if (err != nil) != tt.wantErr {
				t.Errorf("Status.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && s != tt.want {
				t.Errorf("Status.UnmarshalJSON() = %v, want %v", s, tt.want)
			}
		})
	}
}
