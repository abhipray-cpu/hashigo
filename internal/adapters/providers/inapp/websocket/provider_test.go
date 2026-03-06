package websocket

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProvider(t *testing.T) {
	config := DefaultConfig()
	provider, err := NewProvider(config)
	require.NoError(t, err)
	assert.NotNil(t, provider)
	assert.Equal(t, "websocket", provider.Name())

	defer provider.Shutdown()
}

func TestNewProvider_InvalidConfig(t *testing.T) {
	config := DefaultConfig()
	config.MaxConnections = 0 // Invalid

	_, err := NewProvider(config)
	assert.Error(t, err)
}

func TestProvider_Name(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	assert.Equal(t, "websocket", provider.Name())
}

func TestProvider_Support(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	tests := []struct {
		channel  domain.Channel
		expected bool
	}{
		{domain.ChannelInApp, true},
		{domain.ChannelEmail, false},
		{domain.ChannelSMS, false},
		{domain.ChannelPush, false},
		{domain.ChannelSlack, false},
	}

	for _, tt := range tests {
		t.Run(tt.channel.String(), func(t *testing.T) {
			result := provider.Support(tt.channel)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestProvider_Send_NilNotification(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	ctx := context.Background()
	err := provider.Send(ctx, nil)
	assert.Error(t, err)
}

func TestProvider_Send_UnsupportedChannel(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Give the hub time to start
	time.Sleep(5 * time.Millisecond)

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Body: "Test",
	}

	err := provider.Send(ctx, notification)
	assert.Error(t, err)
}

func TestProvider_Send_MissingUserID(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Give the hub time to start
	time.Sleep(5 * time.Millisecond)

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "",
		},
		Body: "Test",
	}

	err := provider.Send(ctx, notification)
	assert.Error(t, err)
}

func TestProvider_Send_UserNotConnected(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Give the hub time to start
	time.Sleep(5 * time.Millisecond)

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test Subject",
		Body:      "Test body",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	// User is not connected, should return nil (no error)
	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
}

func TestProvider_Send_UserConnected(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Create and register a mock connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test Subject",
		Body:      "Test body",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
		Metadata:  map[string]string{"key": "value"},
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	// Check if message was sent
	time.Sleep(10 * time.Millisecond)
	select {
	case msg := <-conn.send:
		// Decode and verify message
		decoded, err := DecodeMessage(msg)
		require.NoError(t, err)
		assert.Equal(t, MessageTypeNotification, decoded.Type)
		assert.Equal(t, "notif123", decoded.ID)
	case <-time.After(100 * time.Millisecond):
		t.Error("expected to receive message")
	}
}

func TestProvider_HealthCheck(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	ctx := context.Background()
	err := provider.HealthCheck(ctx)
	assert.NoError(t, err)
}

func TestProvider_HealthCheck_MaxConnectionsReached(t *testing.T) {
	config := DefaultConfig()
	config.MaxConnections = 1
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register 1 connection (reaches max)
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	ctx := context.Background()
	err := provider.HealthCheck(ctx)
	assert.Error(t, err)
}

func TestProvider_GetMetrics(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(0), sendCount)
	assert.Equal(t, int64(0), errorCount)

	// Register connection and send notification
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Body:      "Test",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	_ = provider.Send(ctx, notification)
	time.Sleep(10 * time.Millisecond)

	sendCount, errorCount = provider.GetMetrics()
	assert.Equal(t, int64(1), sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_ConcurrentSend(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register multiple connections
	numConnections := 10
	for i := 0; i < numConnections; i++ {
		conn := &Connection{
			userID:       fmt.Sprintf("user%d", i),
			sessionID:    fmt.Sprintf("session%d", i),
			hub:          provider.Hub(),
			send:         make(chan []byte, 256),
			connectedAt:  time.Now(),
			lastActivity: time.Now(),
			closed:       false,
		}
		provider.Hub().Register(conn)
	}

	time.Sleep(20 * time.Millisecond)

	// Send notifications concurrently
	ctx := context.Background()
	done := make(chan bool)

	for i := 0; i < numConnections; i++ {
		go func(idx int) {
			notification := &domain.Notification{
				ID:      fmt.Sprintf("notif%d", idx),
				Channel: domain.ChannelInApp,
				Recipient: domain.Recipient{
					UserID: fmt.Sprintf("user%d", idx),
				},
				Body:      fmt.Sprintf("Test %d", idx),
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			}
			_ = provider.Send(ctx, notification)
			done <- true
		}(i)
	} // Wait for all sends
	for i := 0; i < numConnections; i++ {
		<-done
	}

	time.Sleep(20 * time.Millisecond)

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(numConnections), sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_Shutdown(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)

	// Register a connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}

	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 1, provider.Hub().ConnectionCount())

	// Shutdown provider
	provider.Shutdown()

	// After shutdown, no connections
	assert.Equal(t, 0, provider.Hub().ConnectionCount())
}

// ============================================================================
// Additional Rigorous Tests for Race Conditions and Edge Cases
// ============================================================================

func TestProvider_Send_MultipleUsersSameMessage(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connections for multiple users
	numUsers := 5
	conns := make([]*Connection, numUsers)
	for i := 0; i < numUsers; i++ {
		conn := &Connection{
			userID:       fmt.Sprintf("user%d", i),
			sessionID:    fmt.Sprintf("session%d", i),
			hub:          provider.Hub(),
			send:         make(chan []byte, 256),
			connectedAt:  time.Now(),
			lastActivity: time.Now(),
			closed:       false,
		}
		conns[i] = conn
		provider.Hub().Register(conn)
	}

	time.Sleep(20 * time.Millisecond)

	// Send message to each user
	ctx := context.Background()
	for i := 0; i < numUsers; i++ {
		notification := &domain.Notification{
			ID:      fmt.Sprintf("notif%d", i),
			Channel: domain.ChannelInApp,
			Recipient: domain.Recipient{
				UserID: fmt.Sprintf("user%d", i),
			},
			Body:      "Test message",
			Priority:  domain.PriorityHigh,
			CreatedAt: time.Now(),
		}

		err := provider.Send(ctx, notification)
		assert.NoError(t, err)
	}

	time.Sleep(20 * time.Millisecond)

	sendCount, _ := provider.GetMetrics()
	assert.Equal(t, int64(numUsers), sendCount)
}

func TestProvider_Send_MultipleSessionsSameUser(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register multiple sessions for same user
	numSessions := 3
	conns := make([]*Connection, numSessions)
	for i := 0; i < numSessions; i++ {
		conn := &Connection{
			userID:       "user123",
			sessionID:    fmt.Sprintf("session%d", i),
			hub:          provider.Hub(),
			send:         make(chan []byte, 256),
			connectedAt:  time.Now(),
			lastActivity: time.Now(),
			closed:       false,
		}
		conns[i] = conn
		provider.Hub().Register(conn)
	}

	time.Sleep(20 * time.Millisecond)

	// Send single message to user (should go to all sessions)
	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Body:      "Test message",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	time.Sleep(20 * time.Millisecond)

	// All sessions should receive the message
	for i := 0; i < numSessions; i++ {
		select {
		case msg := <-conns[i].send:
			decoded, err := DecodeMessage(msg)
			require.NoError(t, err)
			assert.Equal(t, MessageTypeNotification, decoded.Type)
		case <-time.After(100 * time.Millisecond):
			t.Errorf("expected session %d to receive message", i)
		}
	}

	sendCount, _ := provider.GetMetrics()
	assert.Equal(t, int64(1), sendCount)
}

func TestProvider_Send_RapidSequence(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	// Send multiple messages rapidly
	ctx := context.Background()
	numMessages := 50
	for i := 0; i < numMessages; i++ {
		notification := &domain.Notification{
			ID:      fmt.Sprintf("notif%d", i),
			Channel: domain.ChannelInApp,
			Recipient: domain.Recipient{
				UserID: "user123",
			},
			Body:      fmt.Sprintf("Message %d", i),
			Priority:  domain.PriorityMedium,
			CreatedAt: time.Now(),
		}

		err := provider.Send(ctx, notification)
		assert.NoError(t, err)
	}

	time.Sleep(50 * time.Millisecond)

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(numMessages), sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_Send_WithMetadata(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	// Send with metadata
	ctx := context.Background()
	metadata := map[string]string{
		"action":      "order_update",
		"order_id":    "ord_12345",
		"status":      "delivered",
		"tracking_id": "track_abc123",
	}

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Order Update",
		Body:      "Your order has been delivered",
		Priority:  domain.PriorityHigh,
		CreatedAt: time.Now(),
		Metadata:  metadata,
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	select {
	case msg := <-conn.send:
		decoded, err := DecodeMessage(msg)
		require.NoError(t, err)
		assert.Equal(t, MessageTypeNotification, decoded.Type)

		payload := decoded.Payload.(*NotificationPayload)
		assert.Equal(t, metadata, payload.Metadata)
	case <-time.After(100 * time.Millisecond):
		t.Error("expected to receive message")
	}
}

func TestProvider_Send_LargePayload(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	// Create large body (but under max message size)
	largeBody := ""
	for i := 0; i < 1000; i++ {
		largeBody += "This is a test message line. "
	}

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Body:      largeBody,
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	select {
	case msg := <-conn.send:
		decoded, err := DecodeMessage(msg)
		require.NoError(t, err)
		assert.Equal(t, MessageTypeNotification, decoded.Type)
		payload := decoded.Payload.(*NotificationPayload)
		assert.Equal(t, largeBody, payload.Body)
	case <-time.After(100 * time.Millisecond):
		t.Error("expected to receive message")
	}
}

func TestProvider_HealthCheck_Concurrent(t *testing.T) {
	config := DefaultConfig()
	config.MaxConnections = 1000
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register multiple connections concurrently
	numConns := 500
	done := make(chan bool)

	for i := 0; i < numConns; i++ {
		go func(idx int) {
			conn := &Connection{
				userID:       fmt.Sprintf("user%d", idx),
				sessionID:    fmt.Sprintf("session%d", idx),
				hub:          provider.Hub(),
				send:         make(chan []byte, 256),
				connectedAt:  time.Now(),
				lastActivity: time.Now(),
				closed:       false,
			}
			provider.Hub().Register(conn)
			done <- true
		}(i)
	}

	for i := 0; i < numConns; i++ {
		<-done
	}

	time.Sleep(50 * time.Millisecond)

	// Multiple concurrent health checks
	ctx := context.Background()
	healthDone := make(chan bool)
	numHealthChecks := 100

	for i := 0; i < numHealthChecks; i++ {
		go func() {
			err := provider.HealthCheck(ctx)
			assert.NoError(t, err)
			healthDone <- true
		}()
	}

	for i := 0; i < numHealthChecks; i++ {
		<-healthDone
	}

	// Provider should still be healthy
	err := provider.HealthCheck(ctx)
	assert.NoError(t, err)
}

func TestProvider_Send_ContextCancellation(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	// Create cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Body:      "Test",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	// Send should still work (context is only checked in connection read/write pumps)
	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
}

func TestProvider_Send_InvalidPriority(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Body:      "Test",
		Priority:  domain.Priority(999), // Invalid priority
		CreatedAt: time.Now(),
	}

	// Should still send (priority.String() will return some value)
	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	select {
	case msg := <-conn.send:
		decoded, err := DecodeMessage(msg)
		require.NoError(t, err)
		assert.Equal(t, MessageTypeNotification, decoded.Type)
	case <-time.After(100 * time.Millisecond):
		t.Error("expected to receive message")
	}
}

func TestProvider_Send_EmptySubject(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "", // Empty subject
		Body:      "Test body",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	select {
	case msg := <-conn.send:
		decoded, err := DecodeMessage(msg)
		require.NoError(t, err)
		payload := decoded.Payload.(*NotificationPayload)
		assert.Equal(t, "", payload.Subject)
	case <-time.After(100 * time.Millisecond):
		t.Error("expected to receive message")
	}
}

func TestProvider_Send_SpecialCharacters(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	ctx := context.Background()
	specialBody := "Test with special chars: 你好世界 🚀 <script>alert('xss')</script> \"quoted\" & more"
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Body:      specialBody,
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	select {
	case msg := <-conn.send:
		decoded, err := DecodeMessage(msg)
		require.NoError(t, err)
		payload := decoded.Payload.(*NotificationPayload)
		assert.Equal(t, specialBody, payload.Body)
	case <-time.After(100 * time.Millisecond):
		t.Error("expected to receive message")
	}
}

func TestProvider_Send_WithZeroTime(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	ctx := context.Background()
	zeroTime := time.Time{}
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Body:      "Test",
		Priority:  domain.PriorityMedium,
		CreatedAt: zeroTime,
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	select {
	case msg := <-conn.send:
		decoded, err := DecodeMessage(msg)
		require.NoError(t, err)
		payload := decoded.Payload.(*NotificationPayload)
		assert.Equal(t, zeroTime, payload.CreatedAt)
	case <-time.After(100 * time.Millisecond):
		t.Error("expected to receive message")
	}
}

func TestProvider_Metrics_AtomicIncrement(t *testing.T) {
	config := DefaultConfig()
	provider, _ := NewProvider(config)
	defer provider.Shutdown()

	// Register connection
	conn := &Connection{
		userID:       "user123",
		sessionID:    "session456",
		hub:          provider.Hub(),
		send:         make(chan []byte, 256),
		connectedAt:  time.Now(),
		lastActivity: time.Now(),
		closed:       false,
	}
	provider.Hub().Register(conn)
	time.Sleep(10 * time.Millisecond)

	// Send many messages concurrently and verify metrics
	ctx := context.Background()
	numGoroutines := 50
	msgsPerGoroutine := 10
	done := make(chan bool)

	for g := 0; g < numGoroutines; g++ {
		go func(goroutineID int) {
			for m := 0; m < msgsPerGoroutine; m++ {
				notification := &domain.Notification{
					ID:      fmt.Sprintf("notif_%d_%d", goroutineID, m),
					Channel: domain.ChannelInApp,
					Recipient: domain.Recipient{
						UserID: "user123",
					},
					Body:      "Test",
					Priority:  domain.PriorityMedium,
					CreatedAt: time.Now(),
				}
				_ = provider.Send(ctx, notification)
			}
			done <- true
		}(g)
	}

	for i := 0; i < numGoroutines; i++ {
		<-done
	}

	time.Sleep(100 * time.Millisecond)

	sendCount, errorCount := provider.GetMetrics()
	expectedCount := int64(numGoroutines * msgsPerGoroutine)
	assert.Equal(t, expectedCount, sendCount)
	assert.Equal(t, int64(0), errorCount)
}
