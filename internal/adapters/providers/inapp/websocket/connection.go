package websocket

import (
	"context"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Connection represents a WebSocket connection wrapper.
type Connection struct {
	// conn is the underlying WebSocket connection
	conn *websocket.Conn

	// userID is the authenticated user ID for this connection
	userID string

	// sessionID is the session identifier
	sessionID string

	// hub is the connection hub
	hub *Hub

	// send is the channel for outbound messages
	send chan []byte

	// mu protects the connection during writes
	mu sync.Mutex

	// connectedAt is when the connection was established
	connectedAt time.Time

	// lastActivity tracks the last activity time
	lastActivity time.Time

	// activityMu protects lastActivity
	activityMu sync.RWMutex

	// closed indicates if the connection is closed
	closed bool

	// closedMu protects closed flag
	closedMu sync.RWMutex
}

// NewConnection creates a new WebSocket connection wrapper.
func NewConnection(conn *websocket.Conn, userID, sessionID string, hub *Hub) *Connection {
	now := time.Now()
	return &Connection{
		conn:         conn,
		userID:       userID,
		sessionID:    sessionID,
		hub:          hub,
		send:         make(chan []byte, 256),
		connectedAt:  now,
		lastActivity: now,
		closed:       false,
	}
}

// UserID returns the user ID associated with this connection.
func (c *Connection) UserID() string {
	return c.userID
}

// SessionID returns the session ID associated with this connection.
func (c *Connection) SessionID() string {
	return c.sessionID
}

// ConnectedAt returns when the connection was established.
func (c *Connection) ConnectedAt() time.Time {
	return c.connectedAt
}

// LastActivity returns the last activity time.
func (c *Connection) LastActivity() time.Time {
	c.activityMu.RLock()
	defer c.activityMu.RUnlock()
	return c.lastActivity
}

// updateActivity updates the last activity time.
func (c *Connection) updateActivity() {
	c.activityMu.Lock()
	defer c.activityMu.Unlock()
	c.lastActivity = time.Now()
}

// IsClosed returns true if the connection is closed.
func (c *Connection) IsClosed() bool {
	c.closedMu.RLock()
	defer c.closedMu.RUnlock()
	return c.closed
}

// markClosed marks the connection as closed.
func (c *Connection) markClosed() {
	c.closedMu.Lock()
	defer c.closedMu.Unlock()
	c.closed = true
}

// ReadPump pumps messages from the WebSocket connection to the hub.
func (c *Connection) ReadPump(ctx context.Context, config *Config) {
	defer func() {
		c.hub.Unregister(c)
		_ = c.Close()
	}()

	c.conn.SetReadLimit(config.MaxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(config.ReadTimeout))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(config.ReadTimeout))
		c.updateActivity()
		return nil
	})

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		_, message, err := c.conn.ReadMessage()
		if err != nil {
			// Connection closed or error reading
			return
		}

		c.updateActivity()

		// Decode message
		msg, err := DecodeMessage(message)
		if err != nil {
			// Failed to decode, continue
			continue
		}

		// Handle different message types
		switch msg.Type {
		case MessageTypePong:
			// Pong received, connection is alive

		case MessageTypeAck:
			// Client acknowledged a notification

		default:
			// Unknown message type
		}
	}
}

// WritePump pumps messages from the hub to the WebSocket connection.
func (c *Connection) WritePump(ctx context.Context, config *Config) {
	ticker := time.NewTicker(config.PingInterval)
	defer func() {
		ticker.Stop()
		_ = c.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			return

		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(config.WriteTimeout))
			if !ok {
				// Hub closed the channel
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.mu.Lock()
			err := c.conn.WriteMessage(websocket.TextMessage, message)
			c.mu.Unlock()

			if err != nil {
				return
			}

			c.updateActivity()

		case <-ticker.C:
			// Send ping
			_ = c.conn.SetWriteDeadline(time.Now().Add(config.WriteTimeout))

			c.mu.Lock()
			err := c.conn.WriteMessage(websocket.PingMessage, nil)
			c.mu.Unlock()

			if err != nil {
				return
			}
		}
	}
}

// Send sends a message to the client.
func (c *Connection) Send(message []byte) error {
	if c.IsClosed() {
		return websocket.ErrCloseSent
	}

	select {
	case c.send <- message:
		return nil
	default:
		// Channel is full, close connection
		_ = c.Close()
		return websocket.ErrCloseSent
	}
}

// Close closes the WebSocket connection.
func (c *Connection) Close() error {
	if c.IsClosed() {
		return nil
	}

	c.markClosed()
	close(c.send)
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
