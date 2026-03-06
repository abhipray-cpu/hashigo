package websocket

import (
	"fmt"
	"sync"
)

// Hub maintains the set of active connections and broadcasts messages to connections.
type Hub struct {
	connections map[string]map[string]*Connection
	mu          sync.RWMutex
	register    chan *Connection
	unregister  chan *Connection
	broadcast   chan *BroadcastMessage
	send        chan *UserMessage
	config      *Config
	done        chan struct{}
	ready       chan struct{}
	wg          sync.WaitGroup
}

// BroadcastMessage represents a message to broadcast to all connections.
type BroadcastMessage struct {
	Message []byte
}

// UserMessage represents a message to send to a specific user.
type UserMessage struct {
	UserID  string
	Message []byte
}

// NewHub creates a new Hub.
func NewHub(config *Config) *Hub {
	return &Hub{
		connections: make(map[string]map[string]*Connection),
		register:    make(chan *Connection, 256),
		unregister:  make(chan *Connection, 256),
		broadcast:   make(chan *BroadcastMessage, 256),
		send:        make(chan *UserMessage, 256),
		config:      config,
		done:        make(chan struct{}),
		ready:       make(chan struct{}),
	}
}

// Run starts the hub's main event loop.
func (h *Hub) Run() {
	h.wg.Add(1)
	defer h.wg.Done()

	// Signal that the hub is ready
	close(h.ready)

	for {
		select {
		case <-h.done:
			return

		case conn := <-h.register:
			h.mu.Lock()
			if _, ok := h.connections[conn.userID]; !ok {
				h.connections[conn.userID] = make(map[string]*Connection)
			}
			h.connections[conn.userID][conn.sessionID] = conn
			h.mu.Unlock()

		case conn := <-h.unregister:
			h.mu.Lock()
			if sessions, ok := h.connections[conn.userID]; ok {
				if _, ok := sessions[conn.sessionID]; ok {
					delete(sessions, conn.sessionID)
					if len(sessions) == 0 {
						delete(h.connections, conn.userID)
					}
				}
			}
			h.mu.Unlock()

		case msg := <-h.broadcast:
			h.mu.RLock()
			for _, sessions := range h.connections {
				for _, conn := range sessions {
					select {
					case conn.send <- msg.Message:
					default:
					}
				}
			}
			h.mu.RUnlock()

		case msg := <-h.send:
			h.mu.RLock()
			if sessions, ok := h.connections[msg.UserID]; ok {
				for _, conn := range sessions {
					select {
					case conn.send <- msg.Message:
					default:
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Register registers a new connection.
func (h *Hub) Register(conn *Connection) {
	<-h.ready
	select {
	case h.register <- conn:
	case <-h.done:
	}
}

// Unregister unregisters a connection.
func (h *Hub) Unregister(conn *Connection) {
	<-h.ready
	select {
	case h.unregister <- conn:
	case <-h.done:
	}
}

// Broadcast sends a message to all connected clients.
func (h *Hub) Broadcast(message []byte) {
	<-h.ready
	select {
	case h.broadcast <- &BroadcastMessage{Message: message}:
	case <-h.done:
	}
}

// SendToUser sends a message to all sessions of a specific user.
func (h *Hub) SendToUser(userID string, message []byte) error {
	<-h.ready
	select {
	case h.send <- &UserMessage{UserID: userID, Message: message}:
		return nil
	case <-h.done:
		return fmt.Errorf("hub is shutting down")
	}
}

// ConnectionCount returns the total number of active connections.
func (h *Hub) ConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	count := 0
	for _, sessions := range h.connections {
		count += len(sessions)
	}
	return count
}

// UserCount returns the number of unique connected users.
func (h *Hub) UserCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.connections)
}

// IsUserConnected checks if a user has any active connections.
func (h *Hub) IsUserConnected(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	sessions, ok := h.connections[userID]
	return ok && len(sessions) > 0
}

// Shutdown gracefully shuts down the hub.
func (h *Hub) Shutdown() {
	// Wait for the hub to be ready before closing
	<-h.ready
	close(h.done)
	h.wg.Wait()
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, sessions := range h.connections {
		for _, conn := range sessions {
			_ = conn.Close()
		}
	}
	h.connections = make(map[string]map[string]*Connection)
}
