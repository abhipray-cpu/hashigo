package webhook

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSlackMessage(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		wantErr      bool
		validate     func(t *testing.T, msg *SlackMessage)
	}{
		{
			name: "simple message without subject",
			notification: &domain.Notification{
				ID:        ulid.Make().String(),
				Body:      "Hello, World!",
				Channel:   domain.ChannelSlack,
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			},
			wantErr: false,
			validate: func(t *testing.T, msg *SlackMessage) {
				assert.Equal(t, "Hello, World!", msg.Text)
				assert.True(t, msg.Mrkdwn)
				assert.Empty(t, msg.Blocks)
			},
		},
		{
			name: "message with subject and body",
			notification: &domain.Notification{
				ID:        ulid.Make().String(),
				Subject:   "Important Alert",
				Body:      "This is the message body",
				Channel:   domain.ChannelSlack,
				Priority:  domain.PriorityHigh,
				CreatedAt: time.Now(),
			},
			wantErr: false,
			validate: func(t *testing.T, msg *SlackMessage) {
				assert.Equal(t, "Important Alert\nThis is the message body", msg.Text)
				assert.Len(t, msg.Blocks, 2)
				assert.Equal(t, "header", msg.Blocks[0].Type)
				assert.Equal(t, "Important Alert", msg.Blocks[0].Text.Text)
				assert.Equal(t, "section", msg.Blocks[1].Type)
				assert.Equal(t, "This is the message body", msg.Blocks[1].Text.Text)
			},
		},
		{
			name: "message with metadata",
			notification: &domain.Notification{
				ID:       ulid.Make().String(),
				Body:     "Message with metadata",
				Channel:  domain.ChannelSlack,
				Priority: domain.PriorityLow,
				Metadata: map[string]string{
					"user_id": "12345",
					"action":  "login",
				},
				CreatedAt: time.Now(),
			},
			wantErr: false,
			validate: func(t *testing.T, msg *SlackMessage) {
				assert.Len(t, msg.Attachments, 1)
				assert.Equal(t, "#36a64f", msg.Attachments[0].Color)
				assert.Len(t, msg.Attachments[0].Fields, 2)
			},
		},
		{
			name:         "nil notification",
			notification: nil,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := NewSlackMessage(tt.notification)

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

func TestSlackMessage_ToJSON(t *testing.T) {
	msg := &SlackMessage{
		Text:   "Test message",
		Mrkdwn: true,
	}

	data, err := msg.ToJSON()
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	var decoded map[string]interface{}
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, "Test message", decoded["text"])
}

func TestSlackMessage_Validate(t *testing.T) {
	tests := []struct {
		name    string
		msg     *SlackMessage
		wantErr bool
	}{
		{
			name: "valid message with text",
			msg: &SlackMessage{
				Text: "Hello",
			},
			wantErr: false,
		},
		{
			name: "valid message with blocks",
			msg: &SlackMessage{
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
			name: "valid message with attachments",
			msg: &SlackMessage{
				Attachments: []Attachment{
					{
						Text: "Hello",
					},
				},
			},
			wantErr: false,
		},
		{
			name:    "empty message",
			msg:     &SlackMessage{},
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

func TestGetColorForPriority(t *testing.T) {
	tests := []struct {
		priority domain.Priority
		want     string
	}{
		{domain.PriorityHigh, "#ff0000"},
		{domain.PriorityMedium, "#ffa500"},
		{domain.PriorityLow, "#36a64f"},
		{domain.Priority(99), "#808080"},
	}

	for _, tt := range tests {
		t.Run(tt.priority.String(), func(t *testing.T) {
			color := getColorForPriority(tt.priority)
			assert.Equal(t, tt.want, color)
		})
	}
}

func TestCreateMetadataAttachment(t *testing.T) {
	now := time.Now()
	notification := &domain.Notification{
		ID:       ulid.Make().String(),
		Body:     "Test",
		Priority: domain.PriorityHigh,
		Metadata: map[string]string{
			"key1": "value1",
			"key2": "123",
		},
		CreatedAt: now,
	}

	attachment := createMetadataAttachment(notification)

	assert.Equal(t, "#ff0000", attachment.Color)
	assert.Len(t, attachment.Fields, 2)
	assert.Equal(t, "Hashigo Notification", attachment.Footer)
	assert.Equal(t, now.Unix(), attachment.Timestamp)
}

func TestSlackMessage_JSONSerialization(t *testing.T) {
	notification := &domain.Notification{
		ID:        ulid.Make().String(),
		Subject:   "Test Subject",
		Body:      "Test Body",
		Channel:   domain.ChannelSlack,
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	msg, err := NewSlackMessage(notification)
	require.NoError(t, err)

	data, err := msg.ToJSON()
	require.NoError(t, err)

	var decoded SlackMessage
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, msg.Text, decoded.Text)
	assert.Equal(t, msg.Mrkdwn, decoded.Mrkdwn)
	assert.Len(t, decoded.Blocks, len(msg.Blocks))
}
