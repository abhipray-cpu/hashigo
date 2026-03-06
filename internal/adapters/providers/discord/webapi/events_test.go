package webapi

import (
	"strings"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDiscordAPIMessage(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		wantErr      bool
		validate     func(*testing.T, *DiscordAPIMessage)
	}{
		{
			name: "simple message without subject",
			notification: &domain.Notification{
				ID:        ulid.Make().String(),
				Body:      "Simple notification message",
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			},
			wantErr: false,
			validate: func(t *testing.T, msg *DiscordAPIMessage) {
				assert.Equal(t, "Simple notification message", msg.Content)
				assert.Empty(t, msg.Embeds)
			},
		},
		{
			name: "message with subject uses embeds",
			notification: &domain.Notification{
				ID:        ulid.Make().String(),
				Subject:   "Important Alert",
				Body:      "This is an important notification",
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityHigh,
				CreatedAt: time.Now(),
			},
			wantErr: false,
			validate: func(t *testing.T, msg *DiscordAPIMessage) {
				assert.NotEmpty(t, msg.Content)
				assert.Contains(t, msg.Content, "Important Alert")
				assert.Len(t, msg.Embeds, 1)
				assert.Equal(t, "Important Alert", msg.Embeds[0].Title)
				assert.Equal(t, "This is an important notification", msg.Embeds[0].Description)
				assert.Equal(t, 0xFF0000, msg.Embeds[0].Color) // Red for high priority
				assert.NotEmpty(t, msg.Embeds[0].Timestamp)
				assert.NotNil(t, msg.Embeds[0].Footer)
				assert.Equal(t, "Hashigo Notification", msg.Embeds[0].Footer.Text)
			},
		},
		{
			name: "message with metadata adds fields",
			notification: &domain.Notification{
				ID:       ulid.Make().String(),
				Subject:  "System Alert",
				Body:     "Service status update",
				Channel:  domain.ChannelDiscord,
				Priority: domain.PriorityMedium,
				Metadata: map[string]string{
					"service":     "api",
					"environment": "production",
					"status":      "degraded",
				},
				CreatedAt: time.Now(),
			},
			wantErr: false,
			validate: func(t *testing.T, msg *DiscordAPIMessage) {
				assert.Len(t, msg.Embeds, 1)
				assert.Len(t, msg.Embeds[0].Fields, 3)

				// Check that all metadata is present in fields
				fieldNames := make(map[string]string)
				for _, field := range msg.Embeds[0].Fields {
					fieldNames[field.Name] = field.Value
					assert.True(t, field.Inline)
				}
				assert.Equal(t, "api", fieldNames["service"])
				assert.Equal(t, "production", fieldNames["environment"])
				assert.Equal(t, "degraded", fieldNames["status"])
			},
		},
		{
			name:         "nil notification returns error",
			notification: nil,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := NewDiscordAPIMessage(tt.notification)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, msg)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, msg)
				if tt.validate != nil {
					tt.validate(t, msg)
				}
			}
		})
	}
}

func TestGetColorForPriority(t *testing.T) {
	tests := []struct {
		name     string
		priority domain.Priority
		want     int
	}{
		{"high priority", domain.PriorityHigh, 0xFF0000},
		{"medium priority", domain.PriorityMedium, 0xFFA500},
		{"low priority", domain.PriorityLow, 0x36A64F},
		{"unknown priority", domain.Priority(999), 0x808080},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			color := getColorForPriority(tt.priority)
			assert.Equal(t, tt.want, color)
		})
	}
}

func TestDiscordAPIMessage_ToJSON(t *testing.T) {
	msg := &DiscordAPIMessage{
		Content: "Test message",
		Embeds: []DiscordEmbed{
			{
				Title:       "Test Title",
				Description: "Test Description",
				Color:       0xFF0000,
			},
		},
	}

	data, err := msg.ToJSON()
	require.NoError(t, err)
	assert.NotEmpty(t, data)
	assert.Contains(t, string(data), "Test message")
	assert.Contains(t, string(data), "Test Title")
}

func TestDiscordAPIMessage_Validate(t *testing.T) {
	tests := []struct {
		name    string
		message *DiscordAPIMessage
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid message with content",
			message: &DiscordAPIMessage{Content: "Valid message"},
			wantErr: false,
		},
		{
			name: "valid message with embed",
			message: &DiscordAPIMessage{
				Embeds: []DiscordEmbed{{Title: "Title", Description: "Description"}},
			},
			wantErr: false,
		},
		{
			name:    "empty message",
			message: &DiscordAPIMessage{},
			wantErr: true,
			errMsg:  "must have content or embeds",
		},
		{
			name:    "content too long",
			message: &DiscordAPIMessage{Content: strings.Repeat("a", 2001)},
			wantErr: true,
			errMsg:  "exceeds 2000 characters",
		},
		{
			name:    "too many embeds",
			message: &DiscordAPIMessage{Embeds: make([]DiscordEmbed, 11)},
			wantErr: true,
			errMsg:  "cannot have more than 10 embeds",
		},
		{
			name: "embed title too long",
			message: &DiscordAPIMessage{
				Embeds: []DiscordEmbed{{Title: strings.Repeat("a", 257)}},
			},
			wantErr: true,
			errMsg:  "title exceeds 256 characters",
		},
		{
			name: "embed description too long",
			message: &DiscordAPIMessage{
				Embeds: []DiscordEmbed{{Description: strings.Repeat("a", 4097)}},
			},
			wantErr: true,
			errMsg:  "description exceeds 4096 characters",
		},
		{
			name: "too many fields",
			message: &DiscordAPIMessage{
				Embeds: []DiscordEmbed{
					{Title: "Title", Fields: make([]DiscordEmbedField, 26)},
				},
			},
			wantErr: true,
			errMsg:  "cannot have more than 25 fields",
		},
		{
			name: "field missing name",
			message: &DiscordAPIMessage{
				Embeds: []DiscordEmbed{
					{Title: "Title", Fields: []DiscordEmbedField{{Value: "value"}}},
				},
			},
			wantErr: true,
			errMsg:  "name is required",
		},
		{
			name: "field missing value",
			message: &DiscordAPIMessage{
				Embeds: []DiscordEmbed{
					{Title: "Title", Fields: []DiscordEmbedField{{Name: "name"}}},
				},
			},
			wantErr: true,
			errMsg:  "value is required",
		},
		{
			name: "field name too long",
			message: &DiscordAPIMessage{
				Embeds: []DiscordEmbed{
					{Title: "Title", Fields: []DiscordEmbedField{
						{Name: strings.Repeat("a", 257), Value: "value"},
					}},
				},
			},
			wantErr: true,
			errMsg:  "name exceeds 256 characters",
		},
		{
			name: "field value too long",
			message: &DiscordAPIMessage{
				Embeds: []DiscordEmbed{
					{Title: "Title", Fields: []DiscordEmbedField{
						{Name: "name", Value: strings.Repeat("a", 1025)},
					}},
				},
			},
			wantErr: true,
			errMsg:  "value exceeds 1024 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
