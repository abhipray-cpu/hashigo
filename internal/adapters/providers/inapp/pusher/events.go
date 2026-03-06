package pusher

import (
	"encoding/json"
	"time"
)

// Event represents a Pusher event payload.
type Event struct {
	// Name is the event name
	Name string `json:"name"`

	// Channel is the channel to publish to
	Channel string `json:"channel"`

	// Data is the event data
	Data string `json:"data"`

	// SocketID is an optional socket ID to exclude
	SocketID string `json:"socket_id,omitempty"`
}

// NotificationData represents the data payload for a notification event.
type NotificationData struct {
	// ID is the notification ID
	ID string `json:"id"`

	// Subject is the notification subject
	Subject string `json:"subject,omitempty"`

	// Body is the notification body
	Body string `json:"body"`

	// Priority is the notification priority
	Priority string `json:"priority,omitempty"`

	// Metadata contains additional notification data
	Metadata map[string]string `json:"metadata,omitempty"`

	// CreatedAt is when the notification was created
	CreatedAt time.Time `json:"created_at"`
}

// EncodeNotificationData encodes notification data to JSON string.
func EncodeNotificationData(data *NotificationData) (string, error) {
	bytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// DecodeNotificationData decodes notification data from JSON string.
func DecodeNotificationData(data string) (*NotificationData, error) {
	var notifData NotificationData
	if err := json.Unmarshal([]byte(data), &notifData); err != nil {
		return nil, err
	}
	return &notifData, nil
}

// NewNotificationEvent creates a new notification event for a user.
func NewNotificationEvent(userID string, data *NotificationData) (*Event, error) {
	dataJSON, err := EncodeNotificationData(data)
	if err != nil {
		return nil, err
	}

	return &Event{
		Name:    "notification",
		Channel: "private-user-" + userID,
		Data:    dataJSON,
	}, nil
}
