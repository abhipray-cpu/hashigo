package websocket

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewHub(t *testing.T) {
	config := DefaultConfig()
	hub := NewHub(config)

	assert.NotNil(t, hub)
	assert.NotNil(t, hub.connections)
	assert.Equal(t, config, hub.config)
}

func TestHub_RegisterUnregister(t *testing.T) {
	config := DefaultConfig()
	hub := NewHub(config)

	go hub.Run()
	defer hub.Shutdown()

	time.Sleep(10 * time.Millisecond)

	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	hub.Register(conn)
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 1, hub.ConnectionCount())
	assert.Equal(t, 1, hub.UserCount())
	assert.True(t, hub.IsUserConnected("user123"))

	hub.Unregister(conn)
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 0, hub.ConnectionCount())
	assert.Equal(t, 0, hub.UserCount())
	assert.False(t, hub.IsUserConnected("user123"))
}

func TestHub_MultipleSessionsSameUser(t *testing.T) {
	config := DefaultConfig()
	hub := NewHub(config)

	go hub.Run()
	defer hub.Shutdown()

	time.Sleep(10 * time.Millisecond)

	conn1 := &Connection{
		userID:       "user123",
		sessionID:    "session1",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	conn2 := &Connection{
		userID:       "user123",
		sessionID:    "session2",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	hub.Register(conn1)
	hub.Register(conn2)
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 2, hub.ConnectionCount())
	assert.Equal(t, 1, hub.UserCount())

	hub.Unregister(conn1)
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 1, hub.ConnectionCount())
	assert.Equal(t, 1, hub.UserCount())

	hub.Unregister(conn2)
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 0, hub.ConnectionCount())
	assert.Equal(t, 0, hub.UserCount())
}

func TestHub_SendToUser(t *testing.T) {
	config := DefaultConfig()
	hub := NewHub(config)

	go hub.Run()
	defer hub.Shutdown()

	time.Sleep(10 * time.Millisecond)

	sendChan := make(chan []byte, 256)
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          hub,
		send:         sendChan,
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	hub.Register(conn)
	time.Sleep(10 * time.Millisecond)

	message := []byte("test message")
	err := hub.SendToUser("user123", message)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	select {
	case msg := <-sendChan:
		assert.Equal(t, "test message", string(msg))
	case <-time.After(100 * time.Millisecond):
		t.Error("expected to receive message")
	}
}

func TestHub_SendToUser_NotConnected(t *testing.T) {
	config := DefaultConfig()
	hub := NewHub(config)

	go hub.Run()
	defer hub.Shutdown()

	time.Sleep(10 * time.Millisecond)

	message := []byte("test message")
	err := hub.SendToUser("nonexistent", message)
	assert.NoError(t, err)
}

func TestHub_Broadcast(t *testing.T) {
	config := DefaultConfig()
	hub := NewHub(config)

	go hub.Run()
	defer hub.Shutdown()

	time.Sleep(10 * time.Millisecond)

	conn1 := &Connection{
		userID:       "user1",
		sessionID:    "session1",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	conn2 := &Connection{
		userID:       "user2",
		sessionID:    "session2",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	hub.Register(conn1)
	hub.Register(conn2)
	time.Sleep(10 * time.Millisecond)

	message := []byte("broadcast message")
	hub.Broadcast(message)

	time.Sleep(10 * time.Millisecond)

	select {
	case msg := <-conn1.send:
		assert.Equal(t, "broadcast message", string(msg))
	case <-time.After(100 * time.Millisecond):
		t.Error("expected conn1 to receive message")
	}

	select {
	case msg := <-conn2.send:
		assert.Equal(t, "broadcast message", string(msg))
	case <-time.After(100 * time.Millisecond):
		t.Error("expected conn2 to receive message")
	}
}

func TestHub_Shutdown(t *testing.T) {
	config := DefaultConfig()
	hub := NewHub(config)

	go hub.Run()

	time.Sleep(10 * time.Millisecond)

	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	hub.Register(conn)
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 1, hub.ConnectionCount())

	hub.Shutdown()

	assert.Equal(t, 0, hub.ConnectionCount())
}

func TestHub_ConcurrentOperations(t *testing.T) {
	config := DefaultConfig()
	hub := NewHub(config)

	go hub.Run()
	defer hub.Shutdown()

	time.Sleep(10 * time.Millisecond)

	done := make(chan bool)
	numConnections := 100

	for i := 0; i < numConnections; i++ {
		go func(idx int) {
			conn := &Connection{
				userID:       "user123",
				sessionID:    fmt.Sprintf("session%d", idx),
				hub:          hub,
				send:         make(chan []byte, 256),
				connectedAt:  time.Now(),
				lastActivity: time.Now(),
				closed:       false,
			}
			hub.Register(conn)
			time.Sleep(5 * time.Millisecond)
			hub.Unregister(conn)
			done <- true
		}(i)
	}

	for i := 0; i < numConnections; i++ {
		<-done
	}

	time.Sleep(50 * time.Millisecond)

	assert.Equal(t, 0, hub.ConnectionCount())
}
