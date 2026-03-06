package ably

import (
	"context"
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

func TestNewProvider(t *testing.T) {
	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	assert.NotNil(t, provider)
	assert.Equal(t, "ably", provider.Name())
}

func TestNewProvider_InvalidConfig(t *testing.T) {
	config := &Config{
		Timeout: 10 * time.Second,
	}

	provider, err := NewProvider(config)
	assert.Error(t, err)
	assert.Nil(t, provider)
}

func TestProvider_Name(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 10 * time.Second,
		Secure:  false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	assert.Equal(t, "ably", provider.Name())
}

func TestProvider_Support(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 10 * time.Second,
		Secure:  false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	tests := []struct {
		name     string
		channel  domain.Channel
		expected bool
	}{
		{"in_app", domain.ChannelInApp, true},
		{"email", domain.ChannelEmail, false},
		{"sms", domain.ChannelSMS, false},
		{"push", domain.ChannelPush, false},
		{"slack", domain.ChannelSlack, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := provider.Support(tt.channel)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestProvider_Send_NilNotification(t *testing.T) {
	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.Send(context.Background(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be nil")
}

func TestProvider_Send_UnsupportedChannel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported channel")
}

func TestProvider_Send_MissingUserID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user ID is required")
}

func TestProvider_Send_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.URL.Path, "/channels/notifications:user:user123/messages")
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
	provider.client.baseURL = server.URL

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

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(1), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
}

func TestProvider_Send_AblyError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("{\"error\": \"server error\"}"))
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
	assert.Error(t, err)

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(0), metrics["send_count"])
	assert.Equal(t, int64(1), metrics["error_count"])
}

func TestProvider_HealthCheck(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.HealthCheck(context.Background())
	assert.NoError(t, err)
}

func TestProvider_HealthCheck_NoClient(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	provider.client = nil

	err = provider.HealthCheck(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")
}

func TestProvider_GetMetrics(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(0), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
}

func TestProvider_Shutdown(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.Shutdown()
	assert.NoError(t, err)
}

func TestProvider_Send_WithMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		Metadata: map[string]string{
			"key1": "value1",
			"key2": "value2",
			"key3": "value3",
		},
		CreatedAt: time.Now(),
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_LargePayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	largeBody := strings.Repeat("A", 10000)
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
	assert.NoError(t, err)
}

func TestProvider_Send_SpecialCharacters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif-123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user@example.com",
		},
		Subject:   "Test: Special chars! @#$%^&*()",
		Body:      "Body with émojis 🚀 and unicode ñ",
		Priority:  domain.PriorityHigh,
		Metadata:  map[string]string{"key": "value with spaces & symbols"},
		CreatedAt: time.Now(),
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_EmptySubject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "",
		Body:      "Body without subject",
		Priority:  domain.PriorityLow,
		CreatedAt: time.Now(),
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_ZeroTime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test",
		Body:      "Body",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Time{},
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_InvalidPriority(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test",
		Body:      "Body",
		Priority:  domain.Priority(999),
		CreatedAt: time.Now(),
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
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
	provider.client.baseURL = server.URL

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test",
		Body:      "Body",
		Priority:  domain.PriorityHigh,
		CreatedAt: time.Now(),
	}

	err = provider.Send(ctx, notification)
	assert.Error(t, err)

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(1), metrics["error_count"])
}

func TestProvider_Send_ConcurrentSends(t *testing.T) {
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
	provider.client.baseURL = server.URL

	const numGoroutines = 50
	const messagesPerGoroutine = 10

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
}

func TestProvider_Send_RapidSequence(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	const numMessages = 100

	for i := 0; i < numMessages; i++ {
		notification := &domain.Notification{
			ID:      fmt.Sprintf("notif-%d", i),
			Channel: domain.ChannelInApp,
			Recipient: domain.Recipient{
				UserID: "user123",
			},
			Subject:   fmt.Sprintf("Subject %d", i),
			Body:      fmt.Sprintf("Body %d", i),
			Priority:  domain.PriorityLow,
			CreatedAt: time.Now(),
		}

		err := provider.Send(context.Background(), notification)
		assert.NoError(t, err)
	}

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(numMessages), metrics["send_count"])
}

func TestProvider_Metrics_AtomicIncrement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	const numGoroutines = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			notification := &domain.Notification{
				ID:      fmt.Sprintf("notif-%d", id),
				Channel: domain.ChannelInApp,
				Recipient: domain.Recipient{
					UserID: "user123",
				},
				Subject:   "Test",
				Body:      "Body",
				Priority:  domain.PriorityMedium,
				CreatedAt: time.Now(),
			}

			err := provider.Send(context.Background(), notification)
			assert.NoError(t, err)
		}(i)
	}

	wg.Wait()

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(numGoroutines), metrics["send_count"])
	assert.Equal(t, int64(0), metrics["error_count"])
}

func TestProvider_Send_MultipleUsers(t *testing.T) {
	userChannels := make(map[string]int)
	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		path := r.URL.Path
		userChannels[path]++
		mu.Unlock()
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
	provider.client.baseURL = server.URL

	users := []string{"user1", "user2", "user3"}

	for _, userID := range users {
		notification := &domain.Notification{
			ID:      "notif123",
			Channel: domain.ChannelInApp,
			Recipient: domain.Recipient{
				UserID: userID,
			},
			Subject:   "Test",
			Body:      "Body",
			Priority:  domain.PriorityMedium,
			CreatedAt: time.Now(),
		}

		err := provider.Send(context.Background(), notification)
		assert.NoError(t, err)
	}

	mu.Lock()
	assert.Len(t, userChannels, 3)
	mu.Unlock()
}

func TestProvider_Send_Retry(t *testing.T) {
	retryCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		retryCount++
		if retryCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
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
	provider.client.baseURL = server.URL

	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test",
		Body:      "Body",
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
	assert.Equal(t, 3, retryCount)
}

func TestProvider_Send_AllPriorities(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	provider.client.baseURL = server.URL

	priorities := []domain.Priority{
		domain.PriorityLow,
		domain.PriorityMedium,
		domain.PriorityHigh,
	}

	for _, priority := range priorities {
		notification := &domain.Notification{
			ID:      "notif123",
			Channel: domain.ChannelInApp,
			Recipient: domain.Recipient{
				UserID: "user123",
			},
			Subject:   "Test",
			Body:      "Body",
			Priority:  priority,
			CreatedAt: time.Now(),
		}

		err := provider.Send(context.Background(), notification)
		assert.NoError(t, err)
	}

	metrics := provider.GetMetrics()
	assert.Equal(t, int64(3), metrics["send_count"])
}
