package vonage

import (
	"encoding/json"
	"testing"
)

// TestNCCOBuilder_Talk tests the Talk method
func TestNCCOBuilder_Talk(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		shouldErr bool
	}{
		{"valid text", "Hello world", false},
		{"empty text", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewNCCOBuilder().Talk(tt.text)
			if (builder.err != nil) != tt.shouldErr {
				t.Errorf("Talk() err = %v, shouldErr %v", builder.err, tt.shouldErr)
			}
			if !tt.shouldErr && len(builder.actions) != 1 {
				t.Errorf("Talk() action count = %d, want 1", len(builder.actions))
			}
		})
	}
}

// TestNCCOBuilder_WithVoice tests the WithVoice method
func TestNCCOBuilder_WithVoice(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		voice     string
		shouldErr bool
	}{
		{"valid voice", "Hello", "Alice", false},
		{"empty voice", "Hello", "", true},
		{"without talk action", "", "Alice", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewNCCOBuilder()
			if tt.text != "" {
				builder = builder.Talk(tt.text)
			}
			builder = builder.WithVoice(tt.voice)

			if (builder.err != nil) != tt.shouldErr {
				t.Errorf("WithVoice() err = %v, shouldErr %v", builder.err, tt.shouldErr)
			}
		})
	}
}

// TestNCCOBuilder_WithLanguage tests the WithLanguage method
func TestNCCOBuilder_WithLanguage(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		language  string
		shouldErr bool
	}{
		{"valid language", "Hello", "en-US", false},
		{"empty language", "Hello", "", true},
		{"without talk action", "", "en-US", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewNCCOBuilder()
			if tt.text != "" {
				builder = builder.Talk(tt.text)
			}
			builder = builder.WithLanguage(tt.language)

			if (builder.err != nil) != tt.shouldErr {
				t.Errorf("WithLanguage() err = %v, shouldErr %v", builder.err, tt.shouldErr)
			}
		})
	}
}

// TestNCCOBuilder_WithLoop tests the WithLoop method
func TestNCCOBuilder_WithLoop(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		loop      int
		shouldErr bool
	}{
		{"valid loop", "Hello", 3, false},
		{"loop zero", "Hello", 0, true},
		{"negative loop", "Hello", -1, true},
		{"without talk action", "", 2, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewNCCOBuilder()
			if tt.text != "" {
				builder = builder.Talk(tt.text)
			}
			builder = builder.WithLoop(tt.loop)

			if (builder.err != nil) != tt.shouldErr {
				t.Errorf("WithLoop() err = %v, shouldErr %v", builder.err, tt.shouldErr)
			}
		})
	}
}

// TestNCCOBuilder_Stream tests the Stream method
func TestNCCOBuilder_Stream(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		shouldErr bool
	}{
		{"valid URL", "https://example.com/audio.mp3", false},
		{"empty URL", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewNCCOBuilder().Stream(tt.url)
			if (builder.err != nil) != tt.shouldErr {
				t.Errorf("Stream() err = %v, shouldErr %v", builder.err, tt.shouldErr)
			}
			if !tt.shouldErr && len(builder.actions) != 1 {
				t.Errorf("Stream() action count = %d, want 1", len(builder.actions))
			}
		})
	}
}

// TestNCCOBuilder_WithStreamLoop tests the WithStreamLoop method
func TestNCCOBuilder_WithStreamLoop(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		loop      int
		shouldErr bool
	}{
		{"valid stream loop", "https://example.com/audio.mp3", 2, false},
		{"stream loop zero", "https://example.com/audio.mp3", 0, true},
		{"negative stream loop", "https://example.com/audio.mp3", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewNCCOBuilder().Stream(tt.url).WithStreamLoop(tt.loop)
			if (builder.err != nil) != tt.shouldErr {
				t.Errorf("WithStreamLoop() err = %v, shouldErr %v", builder.err, tt.shouldErr)
			}
		})
	}
}

// TestNCCOBuilder_Pause tests the Pause method
func TestNCCOBuilder_Pause(t *testing.T) {
	tests := []struct {
		name      string
		duration  int
		shouldErr bool
	}{
		{"valid pause", 2, false},
		{"pause zero", 0, true},
		{"negative pause", -1, true},
		{"pause too long", 301, true},
		{"max valid pause", 300, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewNCCOBuilder().Pause(tt.duration)
			if (builder.err != nil) != tt.shouldErr {
				t.Errorf("Pause() err = %v, shouldErr %v", builder.err, tt.shouldErr)
			}
			if !tt.shouldErr && len(builder.actions) != 1 {
				t.Errorf("Pause() action count = %d, want 1", len(builder.actions))
			}
		})
	}
}

// TestNCCOBuilder_Build_Empty tests building an empty NCCO
func TestNCCOBuilder_Build_Empty(t *testing.T) {
	builder := NewNCCOBuilder()
	ncco, err := builder.Build()

	if err == nil {
		t.Errorf("Build() with empty actions should return error, got %v", ncco)
	}
}

// TestNCCOBuilder_Build_ValidNCCO tests building a valid NCCO
func TestNCCOBuilder_Build_ValidNCCO(t *testing.T) {
	builder := NewNCCOBuilder().Talk("Hello world").WithVoice("Alice")
	ncco, err := builder.Build()

	if err != nil {
		t.Errorf("Build() unexpected error: %v", err)
	}

	if ncco == nil {
		t.Errorf("Build() returned nil NCCO")
		return
	}

	if len(ncco.Actions) != 1 {
		t.Errorf("Build() action count = %d, want 1", len(ncco.Actions))
	}
}

// TestNCCOBuilder_Build_MultipleActions tests building NCCO with multiple actions
func TestNCCOBuilder_Build_MultipleActions(t *testing.T) {
	builder := NewNCCOBuilder().
		Talk("Hello").
		WithVoice("Alice").
		Pause(2).
		Talk("Goodbye").
		WithVoice("Bob")

	ncco, err := builder.Build()

	if err != nil {
		t.Errorf("Build() unexpected error: %v", err)
	}

	if len(ncco.Actions) != 3 {
		t.Errorf("Build() action count = %d, want 3", len(ncco.Actions))
	}
}

// TestNCCOBuilder_ErrorPropagation tests that errors propagate through the builder chain
func TestNCCOBuilder_ErrorPropagation(t *testing.T) {
	builder := NewNCCOBuilder().
		Talk("").           // This creates an error
		WithVoice("Alice"). // This should not execute
		Pause(2)            // This should not execute

	if builder.err == nil {
		t.Errorf("ErrorPropagation expected error, got nil")
	}

	ncco, err := builder.Build()
	if err == nil {
		t.Errorf("Build() should propagate error, got nil")
	}

	if ncco != nil {
		t.Errorf("Build() should return nil on error, got %v", ncco)
	}
}

// TestBuildSimpleTalk tests the BuildSimpleTalk convenience function
func TestBuildSimpleTalk(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		voice     string
		language  string
		shouldErr bool
	}{
		{"all params", "Hello", "Alice", "en-US", false},
		{"text only", "Hello", "", "", false},
		{"text and voice", "Hello", "Alice", "", false},
		{"empty text", "", "Alice", "en-US", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ncco, err := BuildSimpleTalk(tt.text, tt.voice, tt.language)
			if (err != nil) != tt.shouldErr {
				t.Errorf("BuildSimpleTalk() err = %v, shouldErr %v", err, tt.shouldErr)
			}

			if !tt.shouldErr && ncco == nil {
				t.Errorf("BuildSimpleTalk() returned nil NCCO")
			}

			if !tt.shouldErr && len(ncco.Actions) != 1 {
				t.Errorf("BuildSimpleTalk() action count = %d, want 1", len(ncco.Actions))
			}
		})
	}
}

// TestNCCO_JSONMarshaling tests JSON marshaling of NCCO
func TestNCCO_JSONMarshaling(t *testing.T) {
	ncco := &NCCO{
		Actions: []Action{
			&TalkAction{
				Action:    "talk",
				Text:      "Hello",
				VoiceName: "Alice",
			},
		},
	}

	data, err := json.Marshal(ncco)
	if err != nil {
		t.Errorf("MarshalJSON() unexpected error: %v", err)
	}

	// Verify JSON contains expected fields
	jsonStr := string(data)
	if !contains(jsonStr, "\"actions\"") {
		t.Errorf("JSON missing 'actions' field: %s", jsonStr)
	}
	if !contains(jsonStr, "\"talk\"") {
		t.Errorf("JSON missing 'talk' action: %s", jsonStr)
	}
	if !contains(jsonStr, "\"Hello\"") {
		t.Errorf("JSON missing text: %s", jsonStr)
	}
}

// TestNCCOBuilder_ChainableInterface tests that builder is chainable
func TestNCCOBuilder_ChainableInterface(t *testing.T) {
	builder := NewNCCOBuilder()
	result := builder.Talk("Hello").WithVoice("Alice").Pause(2)

	if result != builder {
		t.Errorf("Builder methods should return same builder instance for chaining")
	}
}
