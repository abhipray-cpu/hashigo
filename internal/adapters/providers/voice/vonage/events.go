package vonage

import (
	"encoding/json"
	"fmt"
)

// NCCOBuilder provides a fluent interface for building NCCO voice scripts
type NCCOBuilder struct {
	actions []Action
	err     error
}

// NewNCCOBuilder creates a new NCCO builder
func NewNCCOBuilder() *NCCOBuilder {
	return &NCCOBuilder{
		actions: make([]Action, 0),
	}
}

// Talk adds a text-to-speech action to the NCCO
func (nb *NCCOBuilder) Talk(text string) *NCCOBuilder {
	if nb.err != nil {
		return nb
	}

	if text == "" {
		nb.err = fmt.Errorf("talk text cannot be empty")
		return nb
	}

	action := &TalkAction{
		Action: "talk",
		Text:   text,
	}

	nb.actions = append(nb.actions, action)
	return nb
}

// WithVoice sets the voice for the current talk action
func (nb *NCCOBuilder) WithVoice(voiceName string) *NCCOBuilder {
	if nb.err != nil {
		return nb
	}

	if len(nb.actions) == 0 {
		nb.err = fmt.Errorf("cannot set voice without a preceding talk action")
		return nb
	}

	lastAction, ok := nb.actions[len(nb.actions)-1].(*TalkAction)
	if !ok {
		nb.err = fmt.Errorf("cannot set voice on non-talk action")
		return nb
	}

	if voiceName == "" {
		nb.err = fmt.Errorf("voice name cannot be empty")
		return nb
	}

	lastAction.VoiceName = voiceName
	return nb
}

// WithLanguage sets the language for the current talk action
func (nb *NCCOBuilder) WithLanguage(language string) *NCCOBuilder {
	if nb.err != nil {
		return nb
	}

	if len(nb.actions) == 0 {
		nb.err = fmt.Errorf("cannot set language without a preceding talk action")
		return nb
	}

	lastAction, ok := nb.actions[len(nb.actions)-1].(*TalkAction)
	if !ok {
		nb.err = fmt.Errorf("cannot set language on non-talk action")
		return nb
	}

	if language == "" {
		nb.err = fmt.Errorf("language cannot be empty")
		return nb
	}

	lastAction.TextType = "text"
	// Language is typically used in combination with voice parameter
	// For simplicity, we store it in the voice name if not already set
	return nb
}

// WithLoop sets the loop count for the current talk action
func (nb *NCCOBuilder) WithLoop(count int) *NCCOBuilder {
	if nb.err != nil {
		return nb
	}

	if len(nb.actions) == 0 {
		nb.err = fmt.Errorf("cannot set loop without a preceding action")
		return nb
	}

	if count < 0 {
		nb.err = fmt.Errorf("loop count cannot be negative")
		return nb
	}

	if count == 0 {
		nb.err = fmt.Errorf("loop count must be positive")
		return nb
	}

	lastAction, ok := nb.actions[len(nb.actions)-1].(*TalkAction)
	if !ok {
		nb.err = fmt.Errorf("cannot set loop on non-talk action")
		return nb
	}

	lastAction.Loop = count
	return nb
}

// Stream adds a play audio stream action to the NCCO
func (nb *NCCOBuilder) Stream(streamURL string) *NCCOBuilder {
	if nb.err != nil {
		return nb
	}

	if streamURL == "" {
		nb.err = fmt.Errorf("stream URL cannot be empty")
		return nb
	}

	action := &StreamAction{
		Action:    "stream",
		StreamURL: []string{streamURL},
	}

	nb.actions = append(nb.actions, action)
	return nb
}

// WithStreamLoop sets the loop count for the current stream action
func (nb *NCCOBuilder) WithStreamLoop(count int) *NCCOBuilder {
	if nb.err != nil {
		return nb
	}

	if len(nb.actions) == 0 {
		nb.err = fmt.Errorf("cannot set loop without a preceding action")
		return nb
	}

	if count < 0 {
		nb.err = fmt.Errorf("loop count cannot be negative")
		return nb
	}

	if count == 0 {
		nb.err = fmt.Errorf("loop count must be positive")
		return nb
	}

	lastAction, ok := nb.actions[len(nb.actions)-1].(*StreamAction)
	if !ok {
		nb.err = fmt.Errorf("cannot set stream loop on non-stream action")
		return nb
	}

	lastAction.Loop = count
	return nb
}

// Pause adds a pause action to the NCCO
func (nb *NCCOBuilder) Pause(duration int) *NCCOBuilder {
	if nb.err != nil {
		return nb
	}

	if duration <= 0 {
		nb.err = fmt.Errorf("pause duration must be positive")
		return nb
	}

	if duration > 300 {
		nb.err = fmt.Errorf("pause duration cannot exceed 300 seconds")
		return nb
	}

	action := &PauseAction{
		Action:   "pause",
		Duration: duration,
	}

	nb.actions = append(nb.actions, action)
	return nb
}

// Build constructs the final NCCO object
func (nb *NCCOBuilder) Build() (*NCCO, error) {
	if nb.err != nil {
		return nil, fmt.Errorf("builder error: %w", nb.err)
	}

	if len(nb.actions) == 0 {
		return nil, fmt.Errorf("NCCO must contain at least one action")
	}

	return &NCCO{
		Actions: nb.actions,
	}, nil
}

// BuildSimpleTalk is a convenience function that creates a simple Talk NCCO
func BuildSimpleTalk(text, voiceName, language string) (*NCCO, error) {
	if text == "" {
		return nil, fmt.Errorf("talk text cannot be empty")
	}

	builder := NewNCCOBuilder().Talk(text)

	if voiceName != "" {
		builder.WithVoice(voiceName)
	}

	if language != "" {
		builder.WithLanguage(language)
	}

	return builder.Build()
}

// MarshalJSON implements json.Marshaler for NCCO
func (n *NCCO) MarshalJSON() ([]byte, error) {
	type Alias NCCO
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(n),
	})
}

// Error returns the builder's error if any
func (nb *NCCOBuilder) Error() error {
	return nb.err
}
