package twilio

import (
	"encoding/xml"
	"fmt"
)

// TwiML represents the root of a TwiML document
type TwiML struct {
	XMLName xml.Name `xml:"Response"`
	Say     *Say     `xml:"Say,omitempty"`
	Play    *Play    `xml:"Play,omitempty"`
	Pause   *Pause   `xml:"Pause,omitempty"`
}

// Say represents a TwiML <Say> verb
type Say struct {
	Text     string `xml:",chardata"`
	Voice    string `xml:"voice,attr,omitempty"`
	Language string `xml:"language,attr,omitempty"`
	Loop     int    `xml:"loop,attr,omitempty"`
}

// Play represents a TwiML <Play> verb
type Play struct {
	URL  string `xml:",chardata"`
	Loop int    `xml:"loop,attr,omitempty"`
}

// Pause represents a TwiML <Pause> verb
type Pause struct {
	Length int `xml:"length,attr,omitempty"`
}

// TwiMLBuilder provides a fluent interface for building TwiML documents
type TwiMLBuilder struct {
	twiml *TwiML
	err   error
}

// NewTwiMLBuilder creates a new TwiMLBuilder
func NewTwiMLBuilder() *TwiMLBuilder {
	return &TwiMLBuilder{
		twiml: &TwiML{},
	}
}

// Say adds a <Say> verb to the TwiML document
func (b *TwiMLBuilder) Say(text string) *TwiMLBuilder {
	if b.err != nil {
		return b
	}
	if text == "" {
		b.err = fmt.Errorf("say text cannot be empty")
		return b
	}
	b.twiml.Say = &Say{
		Text: text,
	}
	return b
}

// WithVoice sets the voice for the Say verb
func (b *TwiMLBuilder) WithVoice(voice string) *TwiMLBuilder {
	if b.err != nil {
		return b
	}
	if b.twiml.Say == nil {
		b.err = fmt.Errorf("no Say verb to apply voice to")
		return b
	}
	b.twiml.Say.Voice = voice
	return b
}

// WithLanguage sets the language for the Say verb
func (b *TwiMLBuilder) WithLanguage(language string) *TwiMLBuilder {
	if b.err != nil {
		return b
	}
	if b.twiml.Say == nil {
		b.err = fmt.Errorf("no Say verb to apply language to")
		return b
	}
	b.twiml.Say.Language = language
	return b
}

// WithLoop sets the loop count for the Say verb
func (b *TwiMLBuilder) WithLoop(loop int) *TwiMLBuilder {
	if b.err != nil {
		return b
	}
	if b.twiml.Say == nil {
		b.err = fmt.Errorf("no Say verb to apply loop to")
		return b
	}
	if loop < 0 {
		b.err = fmt.Errorf("loop count must be non-negative")
		return b
	}
	b.twiml.Say.Loop = loop
	return b
}

// Play adds a <Play> verb to the TwiML document
func (b *TwiMLBuilder) Play(url string) *TwiMLBuilder {
	if b.err != nil {
		return b
	}
	if url == "" {
		b.err = fmt.Errorf("play URL cannot be empty")
		return b
	}
	b.twiml.Play = &Play{
		URL: url,
	}
	return b
}

// WithPlayLoop sets the loop count for the Play verb
func (b *TwiMLBuilder) WithPlayLoop(loop int) *TwiMLBuilder {
	if b.err != nil {
		return b
	}
	if b.twiml.Play == nil {
		b.err = fmt.Errorf("no Play verb to apply loop to")
		return b
	}
	if loop < 0 {
		b.err = fmt.Errorf("loop count must be non-negative")
		return b
	}
	b.twiml.Play.Loop = loop
	return b
}

// Pause adds a <Pause> verb to the TwiML document
func (b *TwiMLBuilder) Pause(seconds int) *TwiMLBuilder {
	if b.err != nil {
		return b
	}
	if seconds < 0 {
		b.err = fmt.Errorf("pause length must be non-negative")
		return b
	}
	b.twiml.Pause = &Pause{
		Length: seconds,
	}
	return b
}

// Build returns the final TwiML XML string
func (b *TwiMLBuilder) Build() (string, error) {
	if b.err != nil {
		return "", b.err
	}
	
	// Validate that at least one verb is present
	if b.twiml.Say == nil && b.twiml.Play == nil && b.twiml.Pause == nil {
		return "", fmt.Errorf("TwiML must contain at least one verb")
	}
	
	xmlData, err := xml.MarshalIndent(b.twiml, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal TwiML: %w", err)
	}
	
	return xml.Header + string(xmlData), nil
}

// BuildSimpleSay is a convenience function for creating a simple Say TwiML
func BuildSimpleSay(text, voice, language string) (string, error) {
	builder := NewTwiMLBuilder().Say(text)
	
	if voice != "" {
		builder = builder.WithVoice(voice)
	}
	
	if language != "" {
		builder = builder.WithLanguage(language)
	}
	
	return builder.Build()
}
