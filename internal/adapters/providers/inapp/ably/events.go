package ably

import (
	"encoding/json"
	"fmt"
	"time"
)

// Message represents an Ably channel message.
type Message struct {
	Name      string                 `json:"name"`
	Data      string                 `json:"data"`
	ClientID  string                 `json:"clientId,omitempty"`
	Timestamp int64                  `json:"timestamp,omitempty"`
	Extras    map[string]interface{} `json:"extras,omitempty"`
}

// NotificationData represents the notification payload.
type NotificationData struct {
	ID        string            `json:"id"`
	Subject   string            `json:"subject"`
	Body      string            `json:"body"`
	Priority  string            `json:"priority"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

// EncodeNotificationData encodes notification data to JSON string.
func EncodeNotificationData(data *NotificationData) (string, error) {
	bytes, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("failed to encode notification data: %w", err)
	}
	return string(bytes), nil
}

// DecodeNotificationData decodes JSON string to notification data.
func DecodeNotificationData(jsonStr string) (*NotificationData, error) {
	var data NotificationData
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, fmt.Errorf("failed to decode notification data: %w", err)
	}
	return &data, nil
}

// NewNotificationMessage creates a new Ably message for notification.
func NewNotificationMessage(userID string, data *NotificationData) (*Message, error) {
	encoded, err := EncodeNotificationData(data)
	if err != nil {
		return nil, err
	}

	return &Message{
		Name:      "notification",
		Data:      encoded,
		ClientID:  userID,
		Timestamp: time.Now().UnixMilli(),
		Extras:    nil,
	}, nil
}
