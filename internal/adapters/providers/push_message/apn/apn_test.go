package apn

import (
	"context"
	"encoding/json"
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
	tests := []struct {
		name      string
		config    *Config
		wantError bool
	}{
		{
			name: "valid token auth config",
			config: &Config{
				AuthType:   AuthTypeToken,
				KeyID:      "test-key-id",
				TeamID:     "test-team-id",
				KeyData:    []byte("test-key-data"),
				BundleID:   "com.test.app",
				Endpoint:   ProductionEndpoint,
				Timeout:    30 * time.Second,
				MaxRetries: 2,
			},
			wantError: false,
		},
		{
			name: "missing bundle ID",
			config: &Config{
				AuthType: AuthTypeToken,
				KeyID:    "test-key-id",
				TeamID:   "test-team-id",
				KeyData:  []byte("test-key-data"),
				Endpoint: ProductionEndpoint,
				Timeout:  30 * time.Second,
			},
			wantError: true,
		},
		{
			name: "invalid auth type",
			config: &Config{
				AuthType: "invalid",
				BundleID: "com.test.app",
				Endpoint: ProductionEndpoint,
				Timeout:  30 * time.Second,
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.config)
			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, provider)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, provider)
			}
		})
	}
}

func TestProvider_Name(t *testing.T) {
	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"

	provider, err := NewProvider(config)
	require.NoError(t, err)

	assert.Equal(t, "apns", provider.Name())
}

func TestProvider_Support(t *testing.T) {
	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"

	provider, err := NewProvider(config)
	require.NoError(t, err)

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{"push channel", domain.ChannelPush, true},
		{"email channel", domain.ChannelEmail, false},
		{"sms channel", domain.ChannelSMS, false},
		{"voice channel", domain.ChannelVoice, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, provider.Support(tt.channel))
		})
	}
}

func TestProvider_Send_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.URL.Path, "/3/device/")
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "com.test.app", r.Header.Get("apns-topic"))

		// Return success
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"
	config.Endpoint = server.URL

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		ID:      "test-id",
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 64),
		},
		Subject: "Test Title",
		Body:    "Test Body",
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_NilNotification(t *testing.T) {
	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"

	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.Send(context.Background(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "notification is nil")
}

func TestProvider_Send_UnsupportedChannel(t *testing.T) {
	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported channel")
}

func TestProvider_Send_MissingDeviceToken(t *testing.T) {
	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel:   domain.ChannelPush,
		Recipient: domain.Recipient{},
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "device token is required")
}

func TestProvider_Send_WrongPlatform(t *testing.T) {
	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			// FCM token (140+ chars)
			DeviceToken: strings.Repeat("a", 150),
		},
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "fcm")
}

func TestProvider_Send_APNSErrors(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		reason     string
	}{
		{"bad device token", StatusBadRequest, ReasonBadDeviceToken},
		{"unregistered", StatusDeviceTokenInactive, ReasonUnregistered},
		{"payload too large", StatusPayloadTooLarge, ReasonPayloadTooLarge},
		{"bad topic", StatusBadRequest, ReasonBadTopic},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				resp := APNSResponse{Reason: tt.reason}
				require.NoError(t, json.NewEncoder(w).Encode(resp))
			}))
			defer server.Close()

			config := DefaultConfig(AuthTypeToken)
			config.KeyID = "test-key-id"
			config.TeamID = "test-team-id"
			config.KeyData = []byte("test-key-data")
			config.BundleID = "com.test.app"
			config.Endpoint = server.URL
			config.MaxRetries = 0

			provider, err := NewProvider(config)
			require.NoError(t, err)

			notification := &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: strings.Repeat("a", 64),
				},
				Body: "Test",
			}

			err = provider.Send(context.Background(), notification)
			assert.Error(t, err)

		})
	}
}

func TestProvider_Send_WithMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&payload)
		require.NoError(t, err)

		// Verify custom metadata is present at root level
		assert.Equal(t, "value1", payload["key1"])
		assert.Equal(t, "42", payload["key2"])
		// Verify aps is present
		assert.NotNil(t, payload["aps"])

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"
	config.Endpoint = server.URL

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 64),
		},
		Body: "Test",
		Metadata: map[string]string{
			"key1": "value1",
			"key2": "42",
		},
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_WithExpiration(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify expiration header
		expirationHeader := r.Header.Get("apns-expiration")
		assert.NotEmpty(t, expirationHeader)

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"
	config.Endpoint = server.URL

	provider, err := NewProvider(config)
	require.NoError(t, err)

	now := time.Now()
	expiresAt := now.Add(1 * time.Hour)
	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 64),
		},
		Body:      "Test",
		ExpiresAt: &expiresAt,
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_PriorityMapping(t *testing.T) {
	tests := []struct {
		name             string
		priority         domain.Priority
		expectedAPNSPrio string
	}{
		{"high priority", domain.PriorityHigh, "10"},
		{"medium priority", domain.PriorityMedium, "5"},
		{"low priority", domain.PriorityLow, "5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tt.expectedAPNSPrio, r.Header.Get("apns-priority"))
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			config := DefaultConfig(AuthTypeToken)
			config.KeyID = "test-key-id"
			config.TeamID = "test-team-id"
			config.KeyData = []byte("test-key-data")
			config.BundleID = "com.test.app"
			config.Endpoint = server.URL

			provider, err := NewProvider(config)
			require.NoError(t, err)

			notification := &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: strings.Repeat("a", 64),
				},
				Body:     "Test",
				Priority: tt.priority,
			}

			err = provider.Send(context.Background(), notification)
			assert.NoError(t, err)
		})
	}
}

func TestProvider_Send_Retries(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			// Return retryable error
			w.WriteHeader(StatusServiceUnavailable)
			resp := APNSResponse{Reason: ReasonServiceUnavailable}
			require.NoError(t, json.NewEncoder(w).Encode(resp))
			return
		}

		// Success on 3rd attempt
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"
	config.Endpoint = server.URL
	config.MaxRetries = 3

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 64),
		},
		Body: "Test",
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
	assert.Equal(t, 3, attempts)
}

func TestProvider_Send_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"
	config.Endpoint = server.URL

	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 64),
		},
		Body: "Test",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	err = provider.Send(ctx, notification)
	assert.Error(t, err)
}

func TestProvider_Send_ConcurrentRequests(t *testing.T) {
	requestCount := int32(0)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requestCount, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"
	config.Endpoint = server.URL

	provider, err := NewProvider(config)
	require.NoError(t, err)

	const goroutines = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()

			notification := &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: strings.Repeat("a", 64),
				},
				Body: "Test",
			}

			err := provider.Send(context.Background(), notification)
			assert.NoError(t, err)
		}()
	}

	wg.Wait()
	assert.Equal(t, int32(goroutines), atomic.LoadInt32(&requestCount))

}

func TestProvider_HealthCheck(t *testing.T) {
	config := DefaultConfig(AuthTypeToken)
	config.KeyID = "test-key-id"
	config.TeamID = "test-team-id"
	config.KeyData = []byte("test-key-data")
	config.BundleID = "com.test.app"

	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.HealthCheck(context.Background())
	assert.NoError(t, err)
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig(AuthTypeToken)
	assert.Equal(t, AuthTypeToken, config.AuthType)
	assert.Equal(t, ProductionEndpoint, config.Endpoint)
	assert.Equal(t, 30*time.Second, config.Timeout)
	assert.Equal(t, 2, config.MaxRetries)
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		wantError bool
	}{
		{
			name: "valid token auth",
			config: &Config{
				AuthType: AuthTypeToken,
				KeyID:    "test-key-id",
				TeamID:   "test-team-id",
				KeyData:  []byte("test-key-data"),
				BundleID: "com.test.app",
				Endpoint: ProductionEndpoint,
				Timeout:  30 * time.Second,
			},
			wantError: false,
		},
		{
			name: "missing key ID",
			config: &Config{
				AuthType: AuthTypeToken,
				TeamID:   "test-team-id",
				KeyData:  []byte("test-key-data"),
				BundleID: "com.test.app",
				Endpoint: ProductionEndpoint,
				Timeout:  30 * time.Second,
			},
			wantError: true,
		},
		{
			name: "zero timeout",
			config: &Config{
				AuthType: AuthTypeToken,
				KeyID:    "test-key-id",
				TeamID:   "test-team-id",
				KeyData:  []byte("test-key-data"),
				BundleID: "com.test.app",
				Endpoint: ProductionEndpoint,
				Timeout:  0,
			},
			wantError: true,
		},
		{
			name: "negative max retries",
			config: &Config{
				AuthType:   AuthTypeToken,
				KeyID:      "test-key-id",
				TeamID:     "test-team-id",
				KeyData:    []byte("test-key-data"),
				BundleID:   "com.test.app",
				Endpoint:   ProductionEndpoint,
				Timeout:    30 * time.Second,
				MaxRetries: -1,
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestParseAPNSError(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		reason        string
		wantRetryable bool
	}{
		{"bad device token", StatusBadRequest, ReasonBadDeviceToken, false},
		{"unregistered", StatusDeviceTokenInactive, ReasonUnregistered, false},
		{"service unavailable", StatusServiceUnavailable, ReasonServiceUnavailable, true},
		{"internal server error", StatusInternalServerError, ReasonInternalServerError, true},
		{"too many requests", StatusTooManyRequests, ReasonTooManyRequests, true},
		{"payload too large", StatusPayloadTooLarge, ReasonPayloadTooLarge, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ParseAPNSError(tt.statusCode, tt.reason, 0)
			require.Error(t, err)

			if tt.wantRetryable {
				_, ok := err.(*domain.RetryableError)
				assert.True(t, ok, "expected RetryableError")
			} else {
				apnsErr, ok := err.(*APNSError)
				assert.True(t, ok, "expected APNSError")
				assert.False(t, apnsErr.Retryable)
			}
		})
	}
}
