package pusher

import (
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
		Body:      "Test Body",
		CreatedAt: time.Now(),
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)
	assert.NotEmpty(t, encoded)
}

func TestDecodeNotificationData_InvalidJSON(t *testing.T) {
	decoded, err := DecodeNotificationData("invalid json")
	assert.Error(t, err)
	assert.Nil(t, decoded)
}

func TestNewNotificationEvent(t *testing.T) {
	data := &NotificationData{
		ID:        "notif123",
		Subject:   "Test",
		Body:      "Body",
		Priority:  "medium",
		CreatedAt: time.Now(),
	}

	event, err := NewNotificationEvent("user123", data)
	require.NoError(t, err)
	assert.NotNil(t, event)
	assert.Equal(t, "notification", event.Name)
	assert.Equal(t, "private-user-user123", event.Channel)
	assert.NotEmpty(t, event.Data)
	assert.Contains(t, event.Data, "notif123")
}

func TestNewNotificationEvent_LargePayload(t *testing.T) {
	largeBody := ""
	for i := 0; i < 1000; i++ {
		largeBody += "This is line\n"
	}

	data := &NotificationData{
		ID:        "notif123",
		Body:      largeBody,
		CreatedAt: time.Now(),
	}

	event, err := NewNotificationEvent("user123", data)
	require.NoError(t, err)
	assert.NotNil(t, event)
	assert.Greater(t, len(event.Data), 10000)
}

func TestNewNotificationEvent_SpecialCharacters(t *testing.T) {
	data := &NotificationData{
		ID:        "notif123",
		Subject:   "Test 你好 🚀",
		Body:      "<script>alert('xss')</script>",
		Priority:  "high",
		CreatedAt: time.Now(),
	}

	event, err := NewNotificationEvent("user-special-@#$", data)
	require.NoError(t, err)
	assert.NotNil(t, event)
	assert.Contains(t, event.Channel, "user-special-@#$")
}

func TestNotificationData_EmptySubject(t *testing.T) {
	data := &NotificationData{
		ID:        "notif123",
		Body:      "Body only",
		CreatedAt: time.Now(),
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)

	decoded, err := DecodeNotificationData(encoded)
	require.NoError(t, err)
	assert.Empty(t, decoded.Subject)
	assert.Equal(t, "Body only", decoded.Body)
}

func TestNotificationData_ZeroTime(t *testing.T) {
	data := &NotificationData{
		ID:        "notif123",
		Body:      "Test",
		CreatedAt: time.Time{},
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)

	decoded, err := DecodeNotificationData(encoded)
	require.NoError(t, err)
	assert.True(t, decoded.CreatedAt.IsZero())
}

func TestNotificationData_MetadataTypes(t *testing.T) {
	data := &NotificationData{
		ID:   "notif123",
		Body: "Test",
		Metadata: map[string]string{
			"string": "value",
			"number": "123",
			"bool":   "true",
			"empty":  "",
		},
		CreatedAt: time.Now(),
	}

	encoded, err := EncodeNotificationData(data)
	require.NoError(t, err)

	decoded, err := DecodeNotificationData(encoded)
	require.NoError(t, err)
	assert.Equal(t, 4, len(decoded.Metadata))
	assert.Equal(t, "value", decoded.Metadata["string"])
	assert.Equal(t, "123", decoded.Metadata["number"])
	assert.Equal(t, "true", decoded.Metadata["bool"])
	assert.Equal(t, "", decoded.Metadata["empty"])
}
