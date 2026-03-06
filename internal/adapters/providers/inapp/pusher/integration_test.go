package pusher

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_FullWorkflow tests the complete workflow from notification to Pusher API.
func TestIntegration_FullWorkflow(t *testing.T) {
	var capturedEvent Event
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and path
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/events", r.URL.Path)

		// Verify auth parameters
		assert.NotEmpty(t, r.URL.Query().Get("auth_key"))
		assert.NotEmpty(t, r.URL.Query().Get("auth_timestamp"))
		assert.NotEmpty(t, r.URL.Query().Get("auth_signature"))
		assert.NotEmpty(t, r.URL.Query().Get("body_md5"))

		// Read and parse request body
		body, _ := io.ReadAll(r.Body)
		var batchPayload map[string]interface{}
		_ = json.Unmarshal(body, &batchPayload)

		// Extract first event from batch
		batch := batchPayload["batch"].([]interface{})
		eventMap := batch[0].(map[string]interface{})
		capturedEvent.Name = eventMap["name"].(string)
		capturedEvent.Channel = eventMap["channel"].(string)
		capturedEvent.Data = eventMap["data"].(string)

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Secure:     false,
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		RetryDelay: 0,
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
		Metadata:  map[string]string{"source": "test"},
		CreatedAt: time.Now(),
	}

	err = provider.Send(ctx, notification)
	require.NoError(t, err)

	// Verify captured event
	assert.Equal(t, "notification", capturedEvent.Name)
	assert.Equal(t, "private-user-user123", capturedEvent.Channel)
	assert.Contains(t, capturedEvent.Data, "notif123")
	assert.Contains(t, capturedEvent.Data, "Test Subject")
	assert.Contains(t, capturedEvent.Data, "Test Body")
	assert.Contains(t, capturedEvent.Data, "high")
	assert.Contains(t, capturedEvent.Data, "source")
}

// TestIntegration_AuthSignature tests the authentication signature generation.
func TestIntegration_AuthSignature(t *testing.T) {
	var capturedSignature string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedSignature = r.URL.Query().Get("auth_signature")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Secure:     false,
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		RetryDelay: 0,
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
		Body:      "Test",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	err = provider.Send(ctx, notification)
	require.NoError(t, err)

	// Verify signature is a valid hex string
	assert.NotEmpty(t, capturedSignature)
	assert.Equal(t, 64, len(capturedSignature)) // SHA256 hex
	assert.True(t, isHex(capturedSignature))
}

// TestIntegration_ErrorHandling tests error scenarios.
func TestIntegration_ErrorHandling(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		responseBody  string
		expectRetry   bool
		expectedError string
	}{
		{
			name:          "400 Bad Request",
			statusCode:    http.StatusBadRequest,
			responseBody:  `{"error":"Invalid request"}`,
			expectRetry:   false,
			expectedError: "400",
		},
		{
			name:          "401 Unauthorized",
			statusCode:    http.StatusUnauthorized,
			responseBody:  `{"error":"Unauthorized"}`,
			expectRetry:   false,
			expectedError: "401",
		},
		{
			name:          "403 Forbidden",
			statusCode:    http.StatusForbidden,
			responseBody:  `{"error":"Forbidden"}`,
			expectRetry:   false,
			expectedError: "403",
		},
		{
			name:          "500 Internal Server Error",
			statusCode:    http.StatusInternalServerError,
			responseBody:  `{"error":"Server error"}`,
			expectRetry:   true,
			expectedError: "500",
		},
		{
			name:          "503 Service Unavailable",
			statusCode:    http.StatusServiceUnavailable,
			responseBody:  `{"error":"Service unavailable"}`,
			expectRetry:   true,
			expectedError: "503",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestCount := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount++
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()

			config := &Config{
				AppID:      "123456",
				Key:        "test-key",
				Secret:     "test-secret",
				Cluster:    "us2",
				Secure:     false,
				Timeout:    5 * time.Second,
				MaxRetries: 2,
				RetryDelay: 10 * time.Millisecond,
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
				Body:      "Test",
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			}

			err = provider.Send(ctx, notification)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedError)

			// Verify retry behavior
			if tt.expectRetry {
				assert.Greater(t, requestCount, 1, "Expected retries for 5xx errors")
			} else {
				assert.Equal(t, 1, requestCount, "Should not retry for 4xx errors")
			}
		})
	}
}

// TestIntegration_ChannelFormat tests that channels are correctly formatted.
func TestIntegration_ChannelFormat(t *testing.T) {
	tests := []struct {
		name            string
		userID          string
		expectedChannel string
	}{
		{
			name:            "simple user ID",
			userID:          "user123",
			expectedChannel: "private-user-user123",
		},
		{
			name:            "UUID user ID",
			userID:          "550e8400-e29b-41d4-a716-446655440000",
			expectedChannel: "private-user-550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:            "email as user ID",
			userID:          "user@example.com",
			expectedChannel: "private-user-user@example.com",
		},
		{
			name:            "special characters",
			userID:          "user-@#$",
			expectedChannel: "private-user-user-@#$",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedChannel string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				var batchPayload map[string]interface{}
				_ = json.Unmarshal(body, &batchPayload)

				batch := batchPayload["batch"].([]interface{})
				eventMap := batch[0].(map[string]interface{})
				capturedChannel = eventMap["channel"].(string)

				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()

			config := &Config{
				AppID:      "123456",
				Key:        "test-key",
				Secret:     "test-secret",
				Cluster:    "us2",
				Secure:     false,
				Timeout:    5 * time.Second,
				MaxRetries: 0,
				RetryDelay: 0,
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
					UserID: tt.userID,
				},
				Body:      "Test",
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			}

			err = provider.Send(ctx, notification)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedChannel, capturedChannel)
		})
	}
}

// TestIntegration_MetricsTracking tests metrics are correctly tracked across operations.
func TestIntegration_MetricsTracking(t *testing.T) {
	successCount := 0
	failCount := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// First 3 succeed, next 2 fail
		if successCount < 3 {
			successCount++
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		} else {
			failCount++
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"Bad Request"}`))
		}
	}))
	defer server.Close()

	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Secure:     false,
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		RetryDelay: 0,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	ctx := context.Background()

	// Send 5 notifications
	for i := 0; i < 5; i++ {
		notification := &domain.Notification{
			ID:      fmt.Sprintf("notif%d", i),
			Channel: domain.ChannelInApp,
			Recipient: domain.Recipient{
				UserID: "user123",
			},
			Body:      fmt.Sprintf("Test %d", i),
			Priority:  domain.PriorityMedium,
			CreatedAt: time.Now(),
		}
		_ = provider.Send(ctx, notification)
	}

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(3), sendCount)
	assert.Equal(t, int64(2), errorCount)
	assert.Equal(t, 3, successCount)
	assert.Equal(t, 2, failCount)
}

// TestIntegration_TimeoutHandling tests timeout scenarios.
func TestIntegration_TimeoutHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate slow response
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Secure:     false,
		Timeout:    50 * time.Millisecond, // Short timeout
		MaxRetries: 0,
		RetryDelay: 0,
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
		Body:      "Test",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	err = provider.Send(ctx, notification)
	assert.Error(t, err)

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(0), sendCount)
	assert.Equal(t, int64(1), errorCount)
}

// TestIntegration_DataPayloadFormat tests the notification data is correctly formatted.
func TestIntegration_DataPayloadFormat(t *testing.T) {
	var capturedData NotificationData
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var batchPayload map[string]interface{}
		_ = json.Unmarshal(body, &batchPayload)

		batch := batchPayload["batch"].([]interface{})
		eventMap := batch[0].(map[string]interface{})
		dataStr := eventMap["data"].(string)

		_ = json.Unmarshal([]byte(dataStr), &capturedData)

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Secure:     false,
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		RetryDelay: 0,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	now := time.Now()
	metadata := map[string]string{"key1": "value1", "key2": "value2"}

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
		Metadata:  metadata,
		CreatedAt: now,
	}

	err = provider.Send(ctx, notification)
	require.NoError(t, err)

	// Verify captured data
	assert.Equal(t, "notif123", capturedData.ID)
	assert.Equal(t, "Test Subject", capturedData.Subject)
	assert.Equal(t, "Test Body", capturedData.Body)
	assert.Equal(t, "high", capturedData.Priority)
	assert.Equal(t, metadata, capturedData.Metadata)
	assert.True(t, now.Truncate(time.Second).Equal(capturedData.CreatedAt.Truncate(time.Second)))
}

// Helper function to check if a string is valid hex
func isHex(s string) bool {
	for _, c := range s {
		if c < '0' || (c > '9' && c < 'A') || (c > 'F' && c < 'a') || c > 'f' {
			return false
		}
	}
	return true
}

// TestIntegration_ConcurrentRequests tests concurrent notifications are handled correctly.
func TestIntegration_ConcurrentRequests(t *testing.T) {
	requestCount := 0
	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requestCount++
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Secure:     false,
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		RetryDelay: 0,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	ctx := context.Background()
	numGoroutines := 20
	done := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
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
	}

	for i := 0; i < numGoroutines; i++ {
		<-done
	}

	time.Sleep(50 * time.Millisecond)

	sendCount, _ := provider.GetMetrics()
	assert.Equal(t, int64(numGoroutines), sendCount)

	mu.Lock()
	assert.Equal(t, numGoroutines, requestCount)
	mu.Unlock()
}
