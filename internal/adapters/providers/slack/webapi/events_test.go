package webapi

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSlackAPIMessage(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		channelID    string
		wantErr      bool
		validate     func(t *testing.T, msg *SlackAPIMessage)
	}{
		{
			name: "simple message",
			notification: &domain.Notification{
				ID:        ulid.Make().String(),
				Body:      "Hello, Slack!",
				Channel:   domain.ChannelSlack,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			},
			channelID: "C123456",
			wantErr:   false,
			validate: func(t *testing.T, msg *SlackAPIMessage) {
				assert.Equal(t, "C123456", msg.Channel)
				assert.Equal(t, "Hello, Slack!", msg.Text)
				assert.NotEmpty(t, msg.Blocks)
			},
		},
		{
			name: "message with subject",
			notification: &domain.Notification{
				ID:        ulid.Make().String(),
				Subject:   "Important Update",
				Body:      "Details here",
				Channel:   domain.ChannelSlack,
				Priority:  domain.PriorityHigh,
				CreatedAt: time.Now(),
			},
			channelID: "C123456",
			wantErr:   false,
			validate: func(t *testing.T, msg *SlackAPIMessage) {
				assert.Equal(t, "C123456", msg.Channel)
				assert.Len(t, msg.Blocks, 2) // header + section
				assert.Equal(t, "header", msg.Blocks[0].Type)
			},
		},
		{
			name: "message with metadata",
			notification: &domain.Notification{
				ID:       ulid.Make().String(),
				Body:     "Message",
				Channel:  domain.ChannelSlack,
				Priority: domain.PriorityMedium,
				Metadata: map[string]string{
					"user_id": "12345",
					"action":  "login",
				},
				CreatedAt: time.Now(),
			},
			channelID: "C123456",
			wantErr:   false,
			validate: func(t *testing.T, msg *SlackAPIMessage) {
				assert.Len(t, msg.Blocks, 2) // section + context
			},
		},
		{
			name:         "nil notification",
			notification: nil,
			channelID:    "C123456",
			wantErr:      true,
		},
		{
			name: "empty channel ID",
			notification: &domain.Notification{
				ID:        ulid.Make().String(),
				Body:      "Hello",
				Channel:   domain.ChannelSlack,
				CreatedAt: time.Now(),
			},
			channelID: "",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := NewSlackAPIMessage(tt.notification, tt.channelID)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, msg)

			if tt.validate != nil {
				tt.validate(t, msg)
			}
		})
	}
}

func TestSlackAPIMessage_ToJSON(t *testing.T) {
	msg := &SlackAPIMessage{
		Channel: "C123456",
		Text:    "Test message",
		Blocks: []Block{
			{
				Type: "section",
				Text: &TextObject{
					Type: "mrkdwn",
					Text: "Test",
				},
			},
		},
	}

	data, err := msg.ToJSON()
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	var decoded SlackAPIMessage
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, "C123456", decoded.Channel)
	assert.Equal(t, "Test message", decoded.Text)
}

func TestSlackAPIMessage_Validate(t *testing.T) {
	tests := []struct {
		name    string
		msg     *SlackAPIMessage
		wantErr bool
	}{
		{
			name: "valid message",
			msg: &SlackAPIMessage{
				Channel: "C123456",
				Text:    "Hello",
			},
			wantErr: false,
		},
		{
			name: "valid message with blocks",
			msg: &SlackAPIMessage{
				Channel: "C123456",
				Blocks: []Block{
					{
						Type: "section",
						Text: &TextObject{
							Type: "mrkdwn",
							Text: "Hello",
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name:    "missing channel",
			msg:     &SlackAPIMessage{Text: "Hello"},
			wantErr: true,
		},
		{
			name: "missing text and blocks",
			msg: &SlackAPIMessage{
				Channel: "C123456",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.Validate()
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestGetPriorityColor(t *testing.T) {
	tests := []struct {
		priority domain.Priority
		want     string
	}{
		{domain.PriorityHigh, "#FF0000"},
		{domain.PriorityMedium, "#FFA500"},
		{domain.PriorityLow, "#36A64F"},
		{domain.Priority(99), "#808080"},
	}

	for _, tt := range tests {
		t.Run(tt.priority.String(), func(t *testing.T) {
			color := GetPriorityColor(tt.priority)
			assert.Equal(t, tt.want, color)
		})
	}
}
