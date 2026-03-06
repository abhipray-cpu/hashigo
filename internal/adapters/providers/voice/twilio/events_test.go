package twilio

import (
	"strings"
	"testing"
)

func TestTwiMLBuilder_Say(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid text",
			text:    "Hello World",
			wantErr: false,
		},
		{
			name:    "empty text",
			text:    "",
			wantErr: true,
			errMsg:  "say text cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewTwiMLBuilder().Say(tt.text)
			_, err := builder.Build()
			
			if (err != nil) != tt.wantErr {
				t.Errorf("Say() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Say() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestTwiMLBuilder_WithVoice(t *testing.T) {
	tests := []struct {
		name    string
		voice   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid voice",
			voice:   "alice",
			wantErr: false,
		},
		{
			name:    "empty voice",
			voice:   "",
			wantErr: false, // Empty voice is allowed, it just won't be included in output
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewTwiMLBuilder().Say("Hello").WithVoice(tt.voice)
			result, err := builder.Build()
			
			if (err != nil) != tt.wantErr {
				t.Errorf("WithVoice() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if !tt.wantErr && tt.voice != "" {
				if !strings.Contains(result, `voice="`+tt.voice+`"`) {
					t.Errorf("WithVoice() result does not contain voice attribute: %s", result)
				}
			}
		})
	}
}

func TestTwiMLBuilder_WithVoice_NoSay(t *testing.T) {
	builder := NewTwiMLBuilder().WithVoice("alice")
	_, err := builder.Build()
	
	if err == nil {
		t.Error("WithVoice() without Say should error")
	}
	
	if !strings.Contains(err.Error(), "no Say verb") {
		t.Errorf("WithVoice() error = %v, want error containing 'no Say verb'", err)
	}
}

func TestTwiMLBuilder_WithLanguage(t *testing.T) {
	tests := []struct {
		name     string
		language string
		wantErr  bool
	}{
		{
			name:     "valid language",
			language: "en-US",
			wantErr:  false,
		},
		{
			name:     "empty language",
			language: "",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewTwiMLBuilder().Say("Hello").WithLanguage(tt.language)
			result, err := builder.Build()
			
			if (err != nil) != tt.wantErr {
				t.Errorf("WithLanguage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if !tt.wantErr && tt.language != "" {
				if !strings.Contains(result, `language="`+tt.language+`"`) {
					t.Errorf("WithLanguage() result does not contain language attribute: %s", result)
				}
			}
		})
	}
}

func TestTwiMLBuilder_WithLoop(t *testing.T) {
	tests := []struct {
		name    string
		loop    int
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid loop",
			loop:    2,
			wantErr: false,
		},
		{
			name:    "zero loop",
			loop:    0,
			wantErr: false,
		},
		{
			name:    "negative loop",
			loop:    -1,
			wantErr: true,
			errMsg:  "loop count must be non-negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewTwiMLBuilder().Say("Hello").WithLoop(tt.loop)
			result, err := builder.Build()
			
			if (err != nil) != tt.wantErr {
				t.Errorf("WithLoop() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("WithLoop() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
			
			if !tt.wantErr && tt.loop > 0 {
				if !strings.Contains(result, `loop="`) {
					t.Errorf("WithLoop() result does not contain loop attribute: %s", result)
				}
			}
		})
	}
}

func TestTwiMLBuilder_Play(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid URL",
			url:     "https://example.com/audio.mp3",
			wantErr: false,
		},
		{
			name:    "empty URL",
			url:     "",
			wantErr: true,
			errMsg:  "play URL cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewTwiMLBuilder().Play(tt.url)
			result, err := builder.Build()
			
			if (err != nil) != tt.wantErr {
				t.Errorf("Play() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Play() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
			
			if !tt.wantErr {
				if !strings.Contains(result, "<Play>"+tt.url+"</Play>") {
					t.Errorf("Play() result does not contain Play element: %s", result)
				}
			}
		})
	}
}

func TestTwiMLBuilder_WithPlayLoop(t *testing.T) {
	tests := []struct {
		name    string
		loop    int
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid loop",
			loop:    3,
			wantErr: false,
		},
		{
			name:    "zero loop",
			loop:    0,
			wantErr: false,
		},
		{
			name:    "negative loop",
			loop:    -1,
			wantErr: true,
			errMsg:  "loop count must be non-negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewTwiMLBuilder().Play("https://example.com/audio.mp3").WithPlayLoop(tt.loop)
			result, err := builder.Build()
			
			if (err != nil) != tt.wantErr {
				t.Errorf("WithPlayLoop() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("WithPlayLoop() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
			
			if !tt.wantErr && tt.loop > 0 {
				if !strings.Contains(result, `loop="`) {
					t.Errorf("WithPlayLoop() result does not contain loop attribute: %s", result)
				}
			}
		})
	}
}

func TestTwiMLBuilder_Pause(t *testing.T) {
	tests := []struct {
		name    string
		seconds int
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid pause",
			seconds: 5,
			wantErr: false,
		},
		{
			name:    "zero pause",
			seconds: 0,
			wantErr: false,
		},
		{
			name:    "negative pause",
			seconds: -1,
			wantErr: true,
			errMsg:  "pause length must be non-negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewTwiMLBuilder().Pause(tt.seconds)
			result, err := builder.Build()
			
			if (err != nil) != tt.wantErr {
				t.Errorf("Pause() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Pause() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
			
			if !tt.wantErr {
				if !strings.Contains(result, "<Pause") {
					t.Errorf("Pause() result does not contain Pause element: %s", result)
				}
			}
		})
	}
}

func TestTwiMLBuilder_Build_Empty(t *testing.T) {
	builder := NewTwiMLBuilder()
	_, err := builder.Build()
	
	if err == nil {
		t.Error("Build() with no verbs should error")
	}
	
	if !strings.Contains(err.Error(), "must contain at least one verb") {
		t.Errorf("Build() error = %v, want error containing 'must contain at least one verb'", err)
	}
}

func TestTwiMLBuilder_Build_XMLFormat(t *testing.T) {
	builder := NewTwiMLBuilder().Say("Hello World")
	result, err := builder.Build()
	
	if err != nil {
		t.Fatalf("Build() unexpected error: %v", err)
	}
	
	// Check XML declaration
	if !strings.HasPrefix(result, `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Error("Build() result does not have XML declaration")
	}
	
	// Check Response tag
	if !strings.Contains(result, "<Response>") || !strings.Contains(result, "</Response>") {
		t.Error("Build() result does not have Response tags")
	}
	
	// Check Say tag
	if !strings.Contains(result, "<Say>Hello World</Say>") {
		t.Error("Build() result does not have correct Say content")
	}
}

func TestTwiMLBuilder_Build_ComplexSay(t *testing.T) {
	builder := NewTwiMLBuilder().
		Say("Hello World").
		WithVoice("alice").
		WithLanguage("en-US").
		WithLoop(2)
	
	result, err := builder.Build()
	
	if err != nil {
		t.Fatalf("Build() unexpected error: %v", err)
	}
	
	// Check all attributes are present
	if !strings.Contains(result, `voice="alice"`) {
		t.Error("Build() result missing voice attribute")
	}
	
	if !strings.Contains(result, `language="en-US"`) {
		t.Error("Build() result missing language attribute")
	}
	
	if !strings.Contains(result, `loop="2"`) {
		t.Error("Build() result missing loop attribute")
	}
	
	if !strings.Contains(result, "Hello World") {
		t.Error("Build() result missing text content")
	}
}

func TestTwiMLBuilder_ErrorPropagation(t *testing.T) {
	// Test that errors propagate through the chain
	builder := NewTwiMLBuilder().
		Say(""). // This will cause an error
		WithVoice("alice"). // This should be skipped
		WithLanguage("en-US") // This should be skipped
	
	_, err := builder.Build()
	
	if err == nil {
		t.Error("Build() should propagate error from Say")
	}
	
	if !strings.Contains(err.Error(), "say text cannot be empty") {
		t.Errorf("Build() error = %v, want error containing 'say text cannot be empty'", err)
	}
}

func TestBuildSimpleSay(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		voice    string
		language string
		wantErr  bool
	}{
		{
			name:     "with all parameters",
			text:     "Hello World",
			voice:    "alice",
			language: "en-US",
			wantErr:  false,
		},
		{
			name:     "with text only",
			text:     "Hello World",
			voice:    "",
			language: "",
			wantErr:  false,
		},
		{
			name:     "with text and voice",
			text:     "Hello World",
			voice:    "man",
			language: "",
			wantErr:  false,
		},
		{
			name:     "with text and language",
			text:     "Hello World",
			voice:    "",
			language: "es-ES",
			wantErr:  false,
		},
		{
			name:     "empty text",
			text:     "",
			voice:    "alice",
			language: "en-US",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := BuildSimpleSay(tt.text, tt.voice, tt.language)
			
			if (err != nil) != tt.wantErr {
				t.Errorf("BuildSimpleSay() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if !tt.wantErr {
				if !strings.Contains(result, tt.text) {
					t.Errorf("BuildSimpleSay() result does not contain text: %s", result)
				}
				
				if tt.voice != "" && !strings.Contains(result, `voice="`+tt.voice+`"`) {
					t.Errorf("BuildSimpleSay() result does not contain voice: %s", result)
				}
				
				if tt.language != "" && !strings.Contains(result, `language="`+tt.language+`"`) {
					t.Errorf("BuildSimpleSay() result does not contain language: %s", result)
				}
			}
		})
	}
}
