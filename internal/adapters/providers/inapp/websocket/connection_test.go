package websocket

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewConnection(t *testing.T) {
	hub := NewHub(DefaultConfig())

	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	assert.Equal(t, "user123", conn.UserID())
	assert.Equal(t, "session456", conn.SessionID())
	assert.False(t, conn.IsClosed())
}

func TestConnection_UpdateActivity(t *testing.T) {
	hub := NewHub(DefaultConfig())
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	initialActivity := conn.LastActivity()
	time.Sleep(10 * time.Millisecond)

	conn.updateActivity()

	updatedActivity := conn.LastActivity()
	assert.True(t, updatedActivity.After(initialActivity))
}

func TestConnection_MarkClosed(t *testing.T) {
	hub := NewHub(DefaultConfig())
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	assert.False(t, conn.IsClosed())

	conn.markClosed()

	assert.True(t, conn.IsClosed())
}

func TestConnection_ConnectedAt(t *testing.T) {
	hub := NewHub(DefaultConfig())
	now := time.Now()
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  now,
		lastActivity: now,
		closed:       false,
	}

	assert.Equal(t, now, conn.ConnectedAt())
}
