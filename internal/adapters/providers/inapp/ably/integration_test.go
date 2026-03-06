package ably

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_FullWorkflow(t *testing.T) {
	var capturedMessages []*Message
	var capturedChannel string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.Header.Get("Authorization"), "Basic")
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		capturedChannel = r.URL.Path

		var messages []*Message
		err := json.NewDecoder(r.Body).Decode(&messages)
		assert.NoError(t, err)
		capturedMessages = messages

		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("{}"))
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test Subject",
		Body:      "Test Body",
		Priority:  domain.PriorityHigh,
		Metadata:  map[string]string{"key": "value"},
		CreatedAt: time.Now(),
	}

	err = provider.Send(ctx, notification)
	require.NoError(t, err)

	assert.Contains(t, capturedChannel, "notifications:user:user123")
	assert.Len(t, capturedMessages, 1)
	assert.Equal(t, "notification", capturedMessages[0].Name)
	assert.Contains(t, capturedMessages[0].Data, "notif123")
}

func TestIntegration_AuthSignature(t *testing.T) {
	var capturedAuth string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "mykey:mysecret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject: "Test",
		Body:    "Body",
	}

	err = provider.Send(context.Background(), notification)
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(capturedAuth, "Basic "))

	authValue := strings.TrimPrefix(capturedAuth, "Basic ")
	decoded, err := base64.StdEncoding.DecodeString(authValue)
	require.NoError(t, err)
	assert.Equal(t, "mykey:mysecret", string(decoded))
}

func TestIntegration_ErrorHandling(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		shouldFail bool
	}{
		{"400 Bad Request", http.StatusBadRequest, true},
		{"401 Unauthorized", http.StatusUnauthorized, true},
		{"403 Forbidden", http.StatusForbidden, true},
		{"500 Internal Server Error", http.StatusInternalServerError, true},
		{"503 Service Unavailable", http.StatusServiceUnavailable, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, _ = fmt.Fprintf(w, "{\"error\": \"error %d\"}", tt.statusCode)
			}))
			defer server.Close()

			config := &Config{
				APIKey:     "test-key:test-secret",
				Timeout:    5 * time.Second,
				MaxRetries: 1,
				RetryDelay: 10 * time.Millisecond,
				Secure:     false,
			}

			provider, err := NewProvider(config)
			require.NoError(t, err)
			defer func() {
				_ = provider.Shutdown()
			}()

			provider.client.baseURL = server.URL

			notification := &domain.Notification{
				ID:      "notif123",
				Channel: domain.ChannelInApp,
				Recipient: domain.Recipient{
					UserID: "user123",
				},
				Subject: "Test",
				Body:    "Body",
			}

			err = provider.Send(context.Background(), notification)

			if tt.shouldFail {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIntegration_ChannelFormat(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		expectedInPath string
	}{
		{"simple user ID", "user123", "notifications:user:user123"},
		{"UUID user ID", "550e8400-e29b-41d4-a716-446655440000", "notifications:user:550e8400-e29b-41d4-a716-446655440000"},
		{"email as user ID", "user@example.com", "notifications:user:user@example.com"},
		{"special characters", "user-123_test", "notifications:user:user-123_test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedPath string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				capturedPath = r.URL.Path
				w.WriteHeader(http.StatusCreated)
			}))
			defer server.Close()

			config := &Config{
				APIKey:     "test-key:test-secret",
				Timeout:    5 * time.Second,
				MaxRetries: 0,
				Secure:     false,
			}

			provider, err := NewProvider(config)
			require.NoError(t, err)
			defer func() {
				_ = provider.Shutdown()
			}()

			provider.client.baseURL = server.URL

			notification := &domain.Notification{
				ID:      "notif123",
				Channel: domain.ChannelInApp,
				Recipient: domain.Recipient{
					UserID: tt.userID,
				},
				Subject: "Test",
				Body:    "Body",
			}

			err = provider.Send(context.Background(), notification)
			require.NoError(t, err)

			assert.Contains(t, capturedPath, tt.expectedInPath)
		})
	}
}

func TestIntegration_MetricsTracking(t *testing.T) {
	requestCount := int64(0)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requestCount, 1)
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	const numMessages = 10

	for i := 0; i < numMessages; i++ {
		notification := &domain.Notification{
			ID:      fmt.Sprintf("notif-%d", i),
			Channel: domain.ChannelInApp,
			Recipient: domain.Recipient{
				UserID: "user123",
			},
			Subject: fmt.Sprintf("Subject %d", i),
			Body:    fmt.Sprintf("Body %d", i),
		}

		err := provider.Send(context.Background(), notification)
		require.NoError(t, err)
	}

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(numMessages), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
	assert.Equal(t, int64(numMessages), atomic.LoadInt64(&requestCount))
}

func TestIntegration_TimeoutHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject: "Test",
		Body:    "Body",
	}

	err = provider.Send(ctx, notification)
	assert.Error(t, err)

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(1), metrics["error_count"])
}

func TestIntegration_DataPayloadFormat(t *testing.T) {
	var capturedData *NotificationData

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var messages []*Message
		err := json.NewDecoder(r.Body).Decode(&messages)
		require.NoError(t, err)
		require.Len(t, messages, 1)

		data, err := DecodeNotificationData(messages[0].Data)
		require.NoError(t, err)
		capturedData = data

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	now := time.Now().Truncate(time.Second)
	metadata := map[string]string{"key1": "value1", "key2": "value2"}

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test Subject",
		Body:      "Test Body",
		Priority:  domain.PriorityHigh,
		Metadata:  metadata,
		CreatedAt: now,
	}

	err = provider.Send(context.Background(), notification)
	require.NoError(t, err)

	assert.Equal(t, "notif123", capturedData.ID)
	assert.Equal(t, "Test Subject", capturedData.Subject)
	assert.Equal(t, "Test Body", capturedData.Body)
	assert.Equal(t, "high", capturedData.Priority)
	assert.Equal(t, metadata, capturedData.Metadata)
	assert.True(t, now.Equal(capturedData.CreatedAt.Truncate(time.Second)))
}

func TestIntegration_ConcurrentRequests(t *testing.T) {
	requestCount := int64(0)
	var mu sync.Mutex
	userRequests := make(map[string]int)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requestCount, 1)

		mu.Lock()
		userRequests[r.URL.Path]++
		mu.Unlock()

		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	const numGoroutines = 20
	const messagesPerGoroutine = 5

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(goroutineID int) {
			defer wg.Done()
			for j := 0; j < messagesPerGoroutine; j++ {
				notification := &domain.Notification{
					ID:      fmt.Sprintf("notif-%d-%d", goroutineID, j),
					Channel: domain.ChannelInApp,
					Recipient: domain.Recipient{
						UserID: fmt.Sprintf("user%d", goroutineID),
					},
					Subject:   fmt.Sprintf("Subject %d", j),
					Body:      fmt.Sprintf("Body %d", j),
					Priority:  domain.PriorityMedium,
					CreatedAt: time.Now(),
				}

				err := provider.Send(context.Background(), notification)
				assert.NoError(t, err)
			}
		}(i)
	}

	wg.Wait()

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(numGoroutines*messagesPerGoroutine), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
	assert.Equal(t, int64(numGoroutines*messagesPerGoroutine), atomic.LoadInt64(&requestCount))

	mu.Lock()
	assert.Equal(t, numGoroutines, len(userRequests))
	mu.Unlock()
}

func TestIntegration_RetryMechanism(t *testing.T) {
	attemptCount := 0
	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		attemptCount++
		currentAttempt := attemptCount
		mu.Unlock()

		if currentAttempt < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("{\"error\": \"server error\"}"))
		} else {
			w.WriteHeader(http.StatusCreated)
		}
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 3,
		RetryDelay: 10 * time.Millisecond,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:  "Test",
		Body:     "Body",
		Priority: domain.PriorityMedium,
	}

	err = provider.Send(context.Background(), notification)
	require.NoError(t, err)

	mu.Lock()
	assert.Equal(t, 3, attemptCount)
	mu.Unlock()

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(1), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
}

func TestIntegration_LargePayload(t *testing.T) {
	var capturedSize int

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var messages []*Message
		err := json.NewDecoder(r.Body).Decode(&messages)
		require.NoError(t, err)
		capturedSize = len(messages[0].Data)

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    10 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	largeBody := strings.Repeat("A", 50000)

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Large Notification",
		Body:      largeBody,
		Priority:  domain.PriorityLow,
		CreatedAt: time.Now(),
	}

	err = provider.Send(context.Background(), notification)
	require.NoError(t, err)

	assert.Greater(t, capturedSize, 50000)
}

func TestIntegration_SpecialCharactersInPayload(t *testing.T) {
	var capturedData *NotificationData

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var messages []*Message
		err := json.NewDecoder(r.Body).Decode(&messages)
		require.NoError(t, err)

		data, err := DecodeNotificationData(messages[0].Data)
		require.NoError(t, err)
		capturedData = data

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif-123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user@example.com",
		},
		Subject:  "Test: Special chars! @#$%^&*()",
		Body:     "Body with émojis 🚀🎉 and unicode ñáéíóú",
		Priority: domain.PriorityHigh,
		Metadata: map[string]string{
			"special": "!@#$%^&*()",
			"unicode": "ñáéíóú",
			"emoji":   "🚀🎉",
		},
		CreatedAt: time.Now(),
	}

	err = provider.Send(context.Background(), notification)
	require.NoError(t, err)

	assert.Contains(t, capturedData.Subject, "@#$%^&*()")
	assert.Contains(t, capturedData.Body, "🚀")
	assert.Contains(t, capturedData.Body, "ñáéíóú")
	assert.Equal(t, "!@#$%^&*()", capturedData.Metadata["special"])
}
