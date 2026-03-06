package websocket

import (
	"encoding/json"
	"time"
)

// MessageType represents the type of WebSocket message.
type MessageType string

const (
	// MessageTypeNotification is a notification message from server to client
	MessageTypeNotification MessageType = "notification"

	// MessageTypePing is a ping message to keep connection alive
	MessageTypePing MessageType = "ping"

	// MessageTypePong is a pong response to a ping
	MessageTypePong MessageType = "pong"

	// MessageTypeAck is an acknowledgment from client
	MessageTypeAck MessageType = "ack"

	// MessageTypeError is an error message
	MessageTypeError MessageType = "error"
)

// Message represents a WebSocket message envelope.
type Message struct {
	// Type is the message type
	Type MessageType `json:"type"`

	// ID is the unique message identifier (matches notification ID)
	ID string `json:"id,omitempty"`

	// Timestamp is when the message was created
	Timestamp time.Time `json:"timestamp"`

	// Payload contains the message data
	Payload interface{} `json:"payload,omitempty"`
}

// NotificationPayload represents the payload for a notification message.
type NotificationPayload struct {
	// ID is the notification ID
	ID string `json:"id"`

	// Subject is the notification subject/title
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

// ErrorPayload represents the payload for an error message.
type ErrorPayload struct {
	// Code is the error code
	Code string `json:"code"`

	// Message is the error message
	Message string `json:"message"`
}

// EncodeMessage encodes a message to JSON bytes.
func EncodeMessage(msg *Message) ([]byte, error) {
	return json.Marshal(msg)
}

// DecodeMessage decodes JSON bytes to a message.
func DecodeMessage(data []byte) (*Message, error) {
	var rawMsg struct {
		Type      MessageType            `json:"type"`
		ID        string                 `json:"id,omitempty"`
		Timestamp time.Time              `json:"timestamp"`
		Payload   map[string]interface{} `json:"payload,omitempty"`
	}

	if err := json.Unmarshal(data, &rawMsg); err != nil {
		return nil, err
	}

	msg := &Message{
		Type:      rawMsg.Type,
		ID:        rawMsg.ID,
		Timestamp: rawMsg.Timestamp,
	}

	// Convert payload based on message type
	if rawMsg.Payload != nil {
		switch rawMsg.Type {
		case MessageTypeNotification:
			// Re-marshal and unmarshal to convert to NotificationPayload
			payloadData, _ := json.Marshal(rawMsg.Payload)
			var notifPayload NotificationPayload
			if err := json.Unmarshal(payloadData, &notifPayload); err == nil {
				msg.Payload = &notifPayload
			} else {
				msg.Payload = rawMsg.Payload
			}
		default:
			msg.Payload = rawMsg.Payload
		}
	}

	return msg, nil
}

// NewNotificationMessage creates a new notification message.
func NewNotificationMessage(notifID, subject, body, priority string, metadata map[string]string, createdAt time.Time) *Message {
	return &Message{
		Type:      MessageTypeNotification,
		ID:        notifID,
		Timestamp: time.Now(),
		Payload: &NotificationPayload{
			ID:        notifID,
			Subject:   subject,
			Body:      body,
			Priority:  priority,
			Metadata:  metadata,
			CreatedAt: createdAt,
		},
	}
}

// NewPingMessage creates a new ping message.
func NewPingMessage() *Message {
	return &Message{
		Type:      MessageTypePing,
		Timestamp: time.Now(),
	}
}

// NewPongMessage creates a new pong message.
func NewPongMessage() *Message {
	return &Message{
		Type:      MessageTypePong,
		Timestamp: time.Now(),
	}
}

// NewErrorMessage creates a new error message.
func NewErrorMessage(code, message string) *Message {
	return &Message{
		Type:      MessageTypeError,
		Timestamp: time.Now(),
		Payload: &ErrorPayload{
			Code:    code,
			Message: message,
		},
	}
}
