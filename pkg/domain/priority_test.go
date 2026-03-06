package domain_test

import (
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestPriority_String(t *testing.T) {
	tests := []struct {
		name     string
		priority domain.Priority
		want     string
	}{
		{"High priority", domain.PriorityHigh, "high"},
		{"Medium priority", domain.PriorityMedium, "medium"},
		{"Low priority", domain.PriorityLow, "low"},
		{"Unknown priority", domain.Priority(99), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.priority.String(); got != tt.want {
				t.Errorf("Priority.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPriority_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		priority domain.Priority
		want     bool
	}{
		{"High is valid", domain.PriorityHigh, true},
		{"Medium is valid", domain.PriorityMedium, true},
		{"Low is valid", domain.PriorityLow, true},
		{"Zero is invalid", domain.Priority(0), false},
		{"Negative is invalid", domain.Priority(-1), false},
		{"Out of range is invalid", domain.Priority(99), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.priority.IsValid(); got != tt.want {
				t.Errorf("Priority.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsePriority(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    domain.Priority
		wantErr bool
	}{
		{"Parse high", "high", domain.PriorityHigh, false},
		{"Parse HIGH", "HIGH", domain.PriorityHigh, false},
		{"Parse High", "High", domain.PriorityHigh, false},
		{"Parse medium", "medium", domain.PriorityMedium, false},
		{"Parse MEDIUM", "MEDIUM", domain.PriorityMedium, false},
		{"Parse low", "low", domain.PriorityLow, false},
		{"Parse LOW", "LOW", domain.PriorityLow, false},
		{"Parse empty string", "", domain.Priority(0), true},
		{"Parse invalid", "invalid", domain.Priority(0), true},
		{"Parse unknown", "unknown", domain.Priority(0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.ParsePriority(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParsePriority() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParsePriority() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPriority_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		priority domain.Priority
		want     string
	}{
		{"Marshal high", domain.PriorityHigh, `"high"`},
		{"Marshal medium", domain.PriorityMedium, `"medium"`},
		{"Marshal low", domain.PriorityLow, `"low"`},
		{"Marshal unknown", domain.Priority(99), `"unknown"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.priority.MarshalJSON()
			if err != nil {
				t.Errorf("Priority.MarshalJSON() error = %v", err)
				return
			}
			if string(got) != tt.want {
				t.Errorf("Priority.MarshalJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestPriority_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		want    domain.Priority
		wantErr bool
	}{
		{"Unmarshal high", `"high"`, domain.PriorityHigh, false},
		{"Unmarshal HIGH", `"HIGH"`, domain.PriorityHigh, false},
		{"Unmarshal medium", `"medium"`, domain.PriorityMedium, false},
		{"Unmarshal low", `"low"`, domain.PriorityLow, false},
		{"Unmarshal invalid", `"invalid"`, domain.Priority(0), true},
		{"Unmarshal empty", `""`, domain.Priority(0), true},
		{"Unmarshal non-string", `123`, domain.Priority(0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p domain.Priority
			err := p.UnmarshalJSON([]byte(tt.json))
			if (err != nil) != tt.wantErr {
				t.Errorf("Priority.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && p != tt.want {
				t.Errorf("Priority.UnmarshalJSON() = %v, want %v", p, tt.want)
			}
		})
	}
}
