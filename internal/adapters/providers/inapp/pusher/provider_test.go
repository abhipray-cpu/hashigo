package pusher

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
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
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Secure:     true,
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	provider, err := NewProvider(config)
	require.NoError(t, err)
	assert.NotNil(t, provider)
	assert.Equal(t, "pusher", provider.Name())
}

func TestNewProvider_InvalidConfig(t *testing.T) {
	config := &Config{
		Key:     "test-key",
		Secret:  "test-secret",
		Cluster: "us2",
		Timeout: 10 * time.Second,
	}

	provider, err := NewProvider(config)
	assert.Error(t, err)
	assert.Nil(t, provider)
}

func TestProvider_Name(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	provider, _ := NewProvider(config)
	assert.Equal(t, "pusher", provider.Name())
}

func TestProvider_Support(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	provider, _ := NewProvider(config)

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
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 0,
		RetryDelay: 0,
	}

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	ctx := context.Background()
	err := provider.Send(ctx, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nil")
}

func TestProvider_Send_UnsupportedChannel(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 0,
		RetryDelay: 0,
	}

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	// Give the client time to initialize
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
	assert.Contains(t, err.Error(), "unsupported channel")
}

func TestProvider_Send_MissingUserID(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 0,
		RetryDelay: 0,
	}

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	// Give the client time to initialize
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
	assert.Contains(t, err.Error(), "user ID")
}

func TestProvider_Send_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	// Override base URL for testing
	provider.client.baseURL = server.URL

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

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(1), sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_Send_PusherError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"Internal Server Error"}`))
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

	provider, _ := NewProvider(config)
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

	err := provider.Send(ctx, notification)
	assert.Error(t, err)

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(0), sendCount)
	assert.Equal(t, int64(1), errorCount)
}

func TestProvider_HealthCheck(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	ctx := context.Background()
	err := provider.HealthCheck(ctx)
	assert.NoError(t, err)
}

func TestProvider_HealthCheck_NoClient(t *testing.T) {
	provider := &Provider{
		name:   "pusher",
		client: nil,
	}

	ctx := context.Background()
	err := provider.HealthCheck(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")
}

func TestProvider_GetMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(0), sendCount)
	assert.Equal(t, int64(0), errorCount)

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

	sendCount, errorCount = provider.GetMetrics()
	assert.Equal(t, int64(1), sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_Shutdown(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	provider, _ := NewProvider(config)

	err := provider.Shutdown()
	assert.NoError(t, err)
}

func TestProvider_Send_WithMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	metadata := map[string]string{
		"key1": "value1",
		"key2": "value2",
	}

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Test",
		Body:      "Test body",
		Priority:  domain.PriorityHigh,
		Metadata:  metadata,
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
}

func TestProvider_Send_LargePayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	largeBody := ""
	for i := 0; i < 1000; i++ {
		largeBody += fmt.Sprintf("This is line %d with some content.\n", i)
	}

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user123",
		},
		Subject:   "Large Payload Test",
		Body:      largeBody,
		Priority:  domain.PriorityMedium,
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
}

func TestProvider_Send_SpecialCharacters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	ctx := context.Background()
	notification := &domain.Notification{
		ID:      "notif123",
		Channel: domain.ChannelInApp,
		Recipient: domain.Recipient{
			UserID: "user-special-@#$",
		},
		Subject:   "Test 你好 🚀",
		Body:      "<script>alert('xss')</script>",
		Priority:  domain.PriorityHigh,
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
}

func TestProvider_Send_EmptySubject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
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
		Body:      "Body only",
		Priority:  domain.PriorityLow,
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
}

func TestProvider_Send_ZeroTime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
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
		CreatedAt: time.Time{},
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
}

func TestProvider_Send_InvalidPriority(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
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
		Priority:  domain.Priority(999),
		CreatedAt: time.Now(),
	}

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
}

func TestProvider_Send_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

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

	err := provider.Send(ctx, notification)
	assert.Error(t, err)

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(0), sendCount)
	assert.Equal(t, int64(1), errorCount)
}

func TestProvider_Send_ConcurrentSends(t *testing.T) {
	requestCount := int64(0)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requestCount, 1)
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	numGoroutines := 10
	done := make(chan bool, numGoroutines)

	ctx := context.Background()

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

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(numGoroutines), sendCount)
	assert.Equal(t, int64(0), errorCount)
	assert.Equal(t, int64(numGoroutines), atomic.LoadInt64(&requestCount))
}

func TestProvider_Send_RapidSequence(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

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

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(numMessages), sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_Metrics_AtomicIncrement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	numGoroutines := 50
	msgsPerGoroutine := 10
	done := make(chan bool, numGoroutines)

	ctx := context.Background()

	var wg sync.WaitGroup
	for g := 0; g < numGoroutines; g++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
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

	wg.Wait()
	time.Sleep(100 * time.Millisecond)

	sendCount, errorCount := provider.GetMetrics()
	expectedCount := int64(numGoroutines * msgsPerGoroutine)
	assert.Equal(t, expectedCount, sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_Send_MultipleUsers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	ctx := context.Background()
	users := []string{"user1", "user2", "user3", "user4", "user5"}

	for _, userID := range users {
		notification := &domain.Notification{
			ID:      "notif123",
			Channel: domain.ChannelInApp,
			Recipient: domain.Recipient{
				UserID: userID,
			},
			Subject:   "Test",
			Body:      "Same message to multiple users",
			Priority:  domain.PriorityMedium,
			CreatedAt: time.Now(),
		}
		err := provider.Send(ctx, notification)
		assert.NoError(t, err)
	}

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(len(users)), sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_Send_Retry(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"server error"}`))
		} else {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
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
		MaxRetries: 3,
		RetryDelay: 10 * time.Millisecond,
	}

	provider, _ := NewProvider(config)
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

	err := provider.Send(ctx, notification)
	assert.NoError(t, err)
	assert.Equal(t, 3, requestCount)

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(1), sendCount)
	assert.Equal(t, int64(0), errorCount)
}

func TestProvider_Send_AllPriorities(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	provider, _ := NewProvider(config)
	defer func() {
		_ = provider.Shutdown()
	}()

	provider.client.baseURL = server.URL

	ctx := context.Background()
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
			Body:      "Test",
			Priority:  priority,
			CreatedAt: time.Now(),
		}
		err := provider.Send(ctx, notification)
		assert.NoError(t, err)
	}

	sendCount, errorCount := provider.GetMetrics()
	assert.Equal(t, int64(len(priorities)), sendCount)
	assert.Equal(t, int64(0), errorCount)
}
