package ably

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeNotificationData(t *testing.T) {
	now := time.Now()
	data := &NotificationData{
		ID:        "notif123",
		Subject:   "Test Subject",
		Body:      "Test Body",
		Priority:  "high",
		Metadata:  map[string]string{"key": "value"},
		CreatedAt: now,
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)
	assert.NotEmpty(t, encoded)
	assert.Contains(t, encoded, "notif123")
	assert.Contains(t, encoded, "Test Subject")
}

func TestDecodeNotificationData(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	originalData := &NotificationData{
		ID:        "notif123",
		Subject:   "Test Subject",
		Body:      "Test Body",
		Priority:  "high",
		Metadata:  map[string]string{"key": "value"},
		CreatedAt: now,
	}

	encoded, err := EncodeNotificationData(originalData)
	require.NoError(t, err)

	decoded, err := DecodeNotificationData(encoded)
	require.NoError(t, err)
	assert.Equal(t, originalData.ID, decoded.ID)
	assert.Equal(t, originalData.Subject, decoded.Subject)
	assert.Equal(t, originalData.Body, decoded.Body)
	assert.Equal(t, originalData.Priority, decoded.Priority)
	assert.Equal(t, originalData.Metadata, decoded.Metadata)
	assert.True(t, now.Equal(decoded.CreatedAt.Truncate(time.Second)))
}

func TestEncodeNotificationData_EmptyMetadata(t *testing.T) {
	data := &NotificationData{
		ID:        "notif123",
		Subject:   "Test",
		Body:      "Body",
		Priority:  "low",
		CreatedAt: time.Now(),
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)
	assert.NotEmpty(t, encoded)
}

func TestDecodeNotificationData_InvalidJSON(t *testing.T) {
	invalidJSON := "not a valid json"

	decoded, err := DecodeNotificationData(invalidJSON)
	assert.Error(t, err)
	assert.Nil(t, decoded)
}

func TestNewNotificationMessage(t *testing.T) {
	data := &NotificationData{
		ID:        "notif123",
		Subject:   "Test",
		Body:      "Body",
		Priority:  "medium",
		Metadata:  map[string]string{"foo": "bar"},
		CreatedAt: time.Now(),
	}

	message, err := NewNotificationMessage("user123", data)
	require.NoError(t, err)
	assert.NotNil(t, message)
	assert.Equal(t, "notification", message.Name)
	assert.Equal(t, "user123", message.ClientID)
	assert.Contains(t, message.Data, "notif123")
	assert.Greater(t, message.Timestamp, int64(0))
}

func TestNewNotificationMessage_LargePayload(t *testing.T) {
	largeBody := strings.Repeat("A", 10000)
	data := &NotificationData{
		ID:        "notif123",
		Subject:   "Large",
		Body:      largeBody,
		Priority:  "low",
		CreatedAt: time.Now(),
	}

	message, err := NewNotificationMessage("user123", data)
	require.NoError(t, err)
	assert.NotNil(t, message)
	assert.Contains(t, message.Data, largeBody)
}

func TestNewNotificationMessage_SpecialCharacters(t *testing.T) {
	data := &NotificationData{
		ID:        "notif-123",
		Subject:   "Test: Special chars! @#$%^&*()",
		Body:      "Body with émojis 🚀 and unicode ñ",
		Priority:  "high",
		Metadata:  map[string]string{"key": "value with spaces & symbols"},
		CreatedAt: time.Now(),
	}

	message, err := NewNotificationMessage("user@example.com", data)
	require.NoError(t, err)
	assert.NotNil(t, message)
	assert.Contains(t, message.Data, "🚀")
}

func TestNotificationData_EmptySubject(t *testing.T) {
	data := &NotificationData{
		ID:        "notif123",
		Subject:   "",
		Body:      "Body",
		Priority:  "low",
		CreatedAt: time.Now(),
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)
	assert.NotEmpty(t, encoded)
}

func TestNotificationData_ZeroTime(t *testing.T) {
	data := &NotificationData{
		ID:        "notif123",
		Subject:   "Test",
		Body:      "Body",
		Priority:  "low",
		CreatedAt: time.Time{},
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)

	decoded, err := DecodeNotificationData(encoded)
	require.NoError(t, err)
	assert.True(t, decoded.CreatedAt.IsZero())
}

func TestNotificationData_MetadataTypes(t *testing.T) {
	metadata := map[string]string{
		"number":  "123",
		"boolean": "true",
		"text":    "hello world",
		"empty":   "",
	}

	data := &NotificationData{
		ID:        "notif123",
		Subject:   "Test",
		Body:      "Body",
		Priority:  "medium",
		Metadata:  metadata,
		CreatedAt: time.Now(),
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)

	decoded, err := DecodeNotificationData(encoded)
	require.NoError(t, err)
	assert.Equal(t, metadata, decoded.Metadata)
}

func TestMessage_JSONMarshaling(t *testing.T) {
	msg := &Message{
		Name:      "test-event",
		Data:      "test-data",
		ClientID:  "client123",
		Timestamp: 1234567890,
		Extras:    map[string]interface{}{"key": "value"},
	}

	// Marshal to JSON and back to verify all fields survive the round-trip
	data, err := json.Marshal(msg)
	require.NoError(t, err)

	var decoded Message
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, msg.Name, decoded.Name)
	assert.Equal(t, msg.Data, decoded.Data)
	assert.Equal(t, msg.ClientID, decoded.ClientID)
	assert.Equal(t, msg.Timestamp, decoded.Timestamp)
	assert.Equal(t, "value", decoded.Extras["key"])

	encoded, err := EncodeNotificationData(&NotificationData{
		ID:        "test",
		Subject:   "subj",
		Body:      "body",
		Priority:  "low",
		CreatedAt: time.Now(),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, encoded)
}
