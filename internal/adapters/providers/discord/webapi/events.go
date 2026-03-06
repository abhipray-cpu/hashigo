package webapi

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// DiscordAPIMessage represents a Discord API message payload.
type DiscordAPIMessage struct {
	Content string         `json:"content,omitempty"`
	Embeds  []DiscordEmbed `json:"embeds,omitempty"`
	TTS     bool           `json:"tts,omitempty"`
}

// DiscordEmbed represents a Discord embed object.
type DiscordEmbed struct {
	Title       string              `json:"title,omitempty"`
	Description string              `json:"description,omitempty"`
	URL         string              `json:"url,omitempty"`
	Color       int                 `json:"color,omitempty"`
	Timestamp   string              `json:"timestamp,omitempty"`
	Footer      *DiscordEmbedFooter `json:"footer,omitempty"`
	Author      *DiscordEmbedAuthor `json:"author,omitempty"`
	Fields      []DiscordEmbedField `json:"fields,omitempty"`
}

// DiscordEmbedFooter represents the footer of a Discord embed.
type DiscordEmbedFooter struct {
	Text    string `json:"text"`
	IconURL string `json:"icon_url,omitempty"`
}

// DiscordEmbedAuthor represents the author of a Discord embed.
type DiscordEmbedAuthor struct {
	Name    string `json:"name"`
	URL     string `json:"url,omitempty"`
	IconURL string `json:"icon_url,omitempty"`
}

// DiscordEmbedField represents a field in a Discord embed.
type DiscordEmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// APIResponse represents a Discord API response.
type APIResponse struct {
	ID        string `json:"id,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	Content   string `json:"content,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	// Error fields
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// NewDiscordAPIMessage creates a Discord API message from a notification.
func NewDiscordAPIMessage(notification *domain.Notification) (*DiscordAPIMessage, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification cannot be nil")
	}

	msg := &DiscordAPIMessage{}

	// If subject exists, use embeds for better formatting
	if notification.Subject != "" {
		embed := DiscordEmbed{
			Title:       notification.Subject,
			Description: notification.Body,
			Color:       getColorForPriority(notification.Priority),
			Timestamp:   notification.CreatedAt.Format(time.RFC3339),
			Footer: &DiscordEmbedFooter{
				Text: "Hashigo Notification",
			},
		}

		// Add metadata as fields if present
		if len(notification.Metadata) > 0 {
			fields := make([]DiscordEmbedField, 0, len(notification.Metadata))
			for key, value := range notification.Metadata {
				fields = append(fields, DiscordEmbedField{
					Name:   key,
					Value:  value,
					Inline: true,
				})
			}
			embed.Fields = fields
		}

		msg.Embeds = []DiscordEmbed{embed}
		// Set content as fallback for notifications
		msg.Content = fmt.Sprintf("**%s**\n%s", notification.Subject, notification.Body)
	} else {
		// Simple message without embeds
		msg.Content = notification.Body
	}

	return msg, nil
}

// getColorForPriority returns a Discord embed color based on priority.
func getColorForPriority(priority domain.Priority) int {
	switch priority {
	case domain.PriorityHigh:
		return 0xFF0000 // Red
	case domain.PriorityMedium:
		return 0xFFA500 // Orange
	case domain.PriorityLow:
		return 0x36A64F // Green
	default:
		return 0x808080 // Gray
	}
}

// ToJSON serializes the message to JSON.
func (m *DiscordAPIMessage) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// Validate validates the Discord API message.
func (m *DiscordAPIMessage) Validate() error {
	if m.Content == "" && len(m.Embeds) == 0 {
		return fmt.Errorf("message must have content or embeds")
	}

	// Validate Discord limits
	if len(m.Content) > 2000 {
		return fmt.Errorf("content exceeds 2000 characters")
	}

	if len(m.Embeds) > 10 {
		return fmt.Errorf("message cannot have more than 10 embeds")
	}

	// Validate each embed
	for i, embed := range m.Embeds {
		if err := validateEmbed(&embed); err != nil {
			return fmt.Errorf("embed %d: %w", i, err)
		}
	}

	return nil
}

// validateEmbed validates a single Discord embed.
func validateEmbed(embed *DiscordEmbed) error {
	if embed.Title != "" && len(embed.Title) > 256 {
		return fmt.Errorf("title exceeds 256 characters")
	}

	if embed.Description != "" && len(embed.Description) > 4096 {
		return fmt.Errorf("description exceeds 4096 characters")
	}

	if len(embed.Fields) > 25 {
		return fmt.Errorf("embed cannot have more than 25 fields")
	}

	for i, field := range embed.Fields {
		if field.Name == "" {
			return fmt.Errorf("field %d: name is required", i)
		}
		if len(field.Name) > 256 {
			return fmt.Errorf("field %d: name exceeds 256 characters", i)
		}
		if field.Value == "" {
			return fmt.Errorf("field %d: value is required", i)
		}
		if len(field.Value) > 1024 {
			return fmt.Errorf("field %d: value exceeds 1024 characters", i)
		}
	}

	return nil
}
