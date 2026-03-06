package websocket

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	gorillaWS "github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var upgrader = gorillaWS.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func newTestWSServer(t *testing.T) (*httptest.Server, *gorillaWS.Conn) {
	t.Helper()
	connCh := make(chan *gorillaWS.Conn, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		connCh <- conn
		// keep alive
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	clientConn, _, err := gorillaWS.DefaultDialer.Dial(url, nil)
	require.NoError(t, err)

	serverConn := <-connCh
	t.Cleanup(func() {
		_ = clientConn.Close()
		_ = serverConn.Close()
		server.Close()
	})
	return server, serverConn
}

// TestNewConnection exercises the NewConnection constructor.
func TestNewConnection_Constructor(t *testing.T) {
	_, serverConn := newTestWSServer(t)
	hub := NewHub(DefaultConfig())
	conn := NewConnection(serverConn, "u1", "s1", hub)

	assert.Equal(t, "u1", conn.UserID())
	assert.Equal(t, "s1", conn.SessionID())
	assert.False(t, conn.IsClosed())
	assert.WithinDuration(t, time.Now(), conn.ConnectedAt(), 2*time.Second)
	assert.WithinDuration(t, time.Now(), conn.LastActivity(), 2*time.Second)
}

// TestConnection_Send exercises the Send happy path and closed path.
func TestConnection_Send(t *testing.T) {
	_, serverConn := newTestWSServer(t)
	hub := NewHub(DefaultConfig())
	conn := NewConnection(serverConn, "u2", "s2", hub)

	err := conn.Send([]byte("hello"))
	assert.NoError(t, err)
}

func TestConnection_Send_WhenClosed(t *testing.T) {
	hub := NewHub(DefaultConfig())
	conn := &Connection{
		userID:    "u3",
		sessionID: "s3",
		hub:       hub,
		send:      make(chan []byte, 1),
		closed:    false,
	}
	conn.markClosed()

	err := conn.Send([]byte("msg"))
	assert.Error(t, err)
}

// TestNewPingMessage covers messages.go constructors.
func TestNewPingMessage(t *testing.T) {
	msg := NewPingMessage()
	assert.Equal(t, MessageTypePing, msg.Type)
	assert.WithinDuration(t, time.Now(), msg.Timestamp, time.Second)
}

func TestNewPongMessage(t *testing.T) {
	msg := NewPongMessage()
	assert.Equal(t, MessageTypePong, msg.Type)
	assert.WithinDuration(t, time.Now(), msg.Timestamp, time.Second)
}

func TestNewErrorMessage(t *testing.T) {
	msg := NewErrorMessage("ERR_001", "something went wrong")
	assert.Equal(t, MessageTypeError, msg.Type)
	ep, ok := msg.Payload.(*ErrorPayload)
	require.True(t, ok)
	assert.Equal(t, "ERR_001", ep.Code)
	assert.Equal(t, "something went wrong", ep.Message)
}

// TestConnection_ReadPump_ContextCancel starts ReadPump and cancels context then closes connection.
func TestConnection_ReadPump_ContextCancel(t *testing.T) {
	_, serverConn := newTestWSServer(t)
	hub := NewHub(DefaultConfig())
	go hub.Run() // Hub must be running so Unregister doesn't block.
	conn := NewConnection(serverConn, "u4", "s4", hub)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn.ReadPump(ctx, DefaultConfig())
	}()

	// Cancel context, then close the underlying connection so ReadMessage unblocks.
	cancel()
	_ = serverConn.Close()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Error("ReadPump did not return after context cancel + conn close")
	}
}

// TestConnection_WritePump_ContextCancel starts WritePump and cancels context.
func TestConnection_WritePump_ContextCancel(t *testing.T) {
	_, serverConn := newTestWSServer(t)
	hub := NewHub(DefaultConfig())
	conn := NewConnection(serverConn, "u5", "s5", hub)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn.WritePump(ctx, DefaultConfig())
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Error("WritePump did not return after context cancel")
	}
}

// TestConnection_WritePump_SendMessage exercises the write path.
func TestConnection_WritePump_SendMessage(t *testing.T) {
	_, serverConn := newTestWSServer(t)
	hub := NewHub(DefaultConfig())
	conn := NewConnection(serverConn, "u6", "s6", hub)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go conn.WritePump(ctx, DefaultConfig())

	err := conn.Send([]byte("test-message"))
	assert.NoError(t, err)
}
