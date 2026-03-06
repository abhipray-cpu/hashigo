// internal/adapters/providers/push/fcm/fcm_test.go
package fcm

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
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid_config",
			config: &Config{
				ServerKey:  "test-server-key",
				Endpoint:   "https://fcm.googleapis.com/fcm/send",
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			wantErr: false,
		},
		{
			name: "missing_server_key",
			config: &Config{
				Endpoint:   "https://fcm.googleapis.com/fcm/send",
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			wantErr: true,
		},
		{
			name: "missing_endpoint",
			config: &Config{
				ServerKey:  "test-server-key",
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			wantErr: true,
		},
		{
			name: "invalid_timeout",
			config: &Config{
				ServerKey:  "test-server-key",
				Endpoint:   "https://fcm.googleapis.com/fcm/send",
				Timeout:    0,
				MaxRetries: 3,
			},
			wantErr: true,
		},
		{
			name: "negative_max_retries",
			config: &Config{
				ServerKey:  "test-server-key",
				Endpoint:   "https://fcm.googleapis.com/fcm/send",
				Timeout:    30 * time.Second,
				MaxRetries: -1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.config)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, provider)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, provider)
				assert.Equal(t, "fcm", provider.Name())
			}
		})
	}
}

func TestProvider_Name(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	assert.Equal(t, "fcm", provider.Name())
}

func TestProvider_Support(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{"push_channel", domain.ChannelPush, true},
		{"email_channel", domain.ChannelEmail, false},
		{"sms_channel", domain.ChannelSMS, false},
		{"voice_channel", domain.ChannelVoice, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, provider.Support(tt.channel))
		})
	}
}

func TestProvider_Send_Success(t *testing.T) {
	// Create mock FCM server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify headers
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Contains(t, r.Header.Get("Authorization"), "key=")

		// Verify request body
		var req FCMRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)
		assert.NotEmpty(t, req.To)
		assert.NotNil(t, req.Notification)

		// Return success response
		resp := FCMResponse{
			MulticastID: 123456789,
			Success:     1,
			Failure:     0,
			Results: []FCMResult{
				{MessageID: "msg-id-123"},
			},
		}
		require.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	defer server.Close()

	config := DefaultConfig("test-server-key")
	config.Endpoint = server.URL
	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		ID:      "test-id",
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 140), // Valid FCM token
		},
		Subject:  "Test Title",
		Body:     "Test Body",
		Priority: domain.PriorityHigh,
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)

	// Check stats
	stats := provider.GetStats()
	assert.Equal(t, int64(1), stats["send_count"])
	assert.Equal(t, int64(0), stats["error_count"])
}

func TestProvider_Send_NilNotification(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.Send(context.Background(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "notification cannot be nil")
}

func TestProvider_Send_UnsupportedChannel(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Body: "Test",
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported channel")
}

func TestProvider_Send_MissingDeviceToken(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel:   domain.ChannelPush,
		Recipient: domain.Recipient{},
		Body:      "Test",
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "device token is required")
}

func TestProvider_Send_WrongPlatform(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	// APNS token (64 hex chars)
	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 64),
		},
		Body: "Test",
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "appears to be apns")
}

func TestProvider_Send_FCMError(t *testing.T) {
	tests := []struct {
		name        string
		fcmError    string
		statusCode  int
		expectRetry bool
	}{
		{
			name:        "invalid_registration",
			fcmError:    "InvalidRegistration",
			statusCode:  200,
			expectRetry: false,
		},
		{
			name:        "not_registered",
			fcmError:    "NotRegistered",
			statusCode:  200,
			expectRetry: false,
		},
		{
			name:        "unavailable",
			fcmError:    "Unavailable",
			statusCode:  200,
			expectRetry: true,
		},
		{
			name:        "internal_server_error",
			fcmError:    "InternalServerError",
			statusCode:  200,
			expectRetry: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				resp := FCMResponse{
					Success: 0,
					Failure: 1,
					Results: []FCMResult{
						{Error: tt.fcmError},
					},
				}
				require.NoError(t, json.NewEncoder(w).Encode(resp))
			}))
			defer server.Close()

			config := DefaultConfig("test-key")
			config.Endpoint = server.URL
			config.MaxRetries = 0 // Disable retries for testing
			provider, err := NewProvider(config)
			require.NoError(t, err)

			notification := &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: strings.Repeat("a", 140),
				},
				Body: "Test",
			}

			err = provider.Send(context.Background(), notification)
			assert.Error(t, err)

			stats := provider.GetStats()
			assert.Equal(t, int64(0), stats["send_count"])
			assert.Equal(t, int64(1), stats["error_count"])
		})
	}
}

func TestProvider_Send_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, err := w.Write([]byte(`{"error": "InternalServerError"}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	config := DefaultConfig("test-key")
	config.Endpoint = server.URL
	config.MaxRetries = 0
	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 140),
		},
		Body: "Test",
	}

	err = provider.Send(context.Background(), notification)
	assert.Error(t, err)
}

func TestProvider_Send_WithMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req FCMRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)

		// Verify metadata is in data payload
		assert.NotNil(t, req.Data)
		assert.Equal(t, "value1", req.Data["key1"])
		assert.Equal(t, "42", req.Data["key2"])

		resp := FCMResponse{
			Success: 1,
			Results: []FCMResult{{MessageID: "msg-123"}},
		}
		require.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	defer server.Close()

	config := DefaultConfig("test-key")
	config.Endpoint = server.URL
	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 140),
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
		var req FCMRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)

		// Verify TTL is set
		assert.Greater(t, req.TimeToLive, 0)

		resp := FCMResponse{
			Success: 1,
			Results: []FCMResult{{MessageID: "msg-123"}},
		}
		require.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	defer server.Close()

	config := DefaultConfig("test-key")
	config.Endpoint = server.URL
	provider, err := NewProvider(config)
	require.NoError(t, err)

	now := time.Now()
	expiresAt := now.Add(1 * time.Hour)
	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 140),
		},
		Body:      "Test",
		CreatedAt: now,
		ExpiresAt: &expiresAt,
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_PriorityMapping(t *testing.T) {
	tests := []struct {
		name                string
		priority            domain.Priority
		expectedFCMPriority string
	}{
		{"high_priority", domain.PriorityHigh, "high"},
		{"medium_priority", domain.PriorityMedium, "normal"},
		{"low_priority", domain.PriorityLow, "normal"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req FCMRequest
				err := json.NewDecoder(r.Body).Decode(&req)
				require.NoError(t, err)

				assert.Equal(t, tt.expectedFCMPriority, req.Priority)

				resp := FCMResponse{
					Success: 1,
					Results: []FCMResult{{MessageID: "msg-123"}},
				}
				require.NoError(t, json.NewEncoder(w).Encode(resp))
			}))
			defer server.Close()

			config := DefaultConfig("test-key")
			config.Endpoint = server.URL
			provider, err := NewProvider(config)
			require.NoError(t, err)

			notification := &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: strings.Repeat("a", 140),
				},
				Body:     "Test",
				Priority: tt.priority,
			}

			err = provider.Send(context.Background(), notification)
			assert.NoError(t, err)
		})
	}
}

func TestProvider_Send_DryRun(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req FCMRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)

		// Verify dry run mode
		assert.True(t, req.DryRun)

		resp := FCMResponse{
			Success: 1,
			Results: []FCMResult{{MessageID: "msg-123"}},
		}
		require.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	defer server.Close()

	config := DefaultConfig("test-key")
	config.Endpoint = server.URL
	config.DryRun = true
	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 140),
		},
		Body: "Test",
	}

	err = provider.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestProvider_Send_Retries(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			// Return retryable error
			resp := FCMResponse{
				Success: 0,
				Failure: 1,
				Results: []FCMResult{{Error: "Unavailable"}},
			}
			require.NoError(t, json.NewEncoder(w).Encode(resp))
			return
		}

		// Success on 3rd attempt
		resp := FCMResponse{
			Success: 1,
			Results: []FCMResult{{MessageID: "msg-123"}},
		}
		require.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	defer server.Close()

	config := DefaultConfig("test-key")
	config.Endpoint = server.URL
	config.MaxRetries = 3
	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 140),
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
		resp := FCMResponse{
			Success: 1,
			Results: []FCMResult{{MessageID: "msg-123"}},
		}
		require.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	defer server.Close()

	config := DefaultConfig("test-key")
	config.Endpoint = server.URL
	provider, err := NewProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Channel: domain.ChannelPush,
		Recipient: domain.Recipient{
			DeviceToken: strings.Repeat("a", 140),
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
		resp := FCMResponse{
			Success: 1,
			Results: []FCMResult{{MessageID: "msg-123"}},
		}
		require.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	defer server.Close()

	config := DefaultConfig("test-key")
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
					DeviceToken: strings.Repeat("a", 140),
				},
				Body: "Test",
			}

			err := provider.Send(context.Background(), notification)
			assert.NoError(t, err)
		}()
	}

	wg.Wait()

	stats := provider.GetStats()
	assert.Equal(t, int64(goroutines), stats["send_count"])
	assert.Equal(t, int64(0), stats["error_count"])
	assert.Equal(t, int32(goroutines), atomic.LoadInt32(&requestCount))
}

func TestProvider_HealthCheck(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.HealthCheck(context.Background())
	assert.NoError(t, err)
}

func TestProvider_HealthCheck_InvalidConfig(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	// Invalidate config
	provider.config.ServerKey = ""

	err = provider.HealthCheck(context.Background())
	assert.Error(t, err)
}

func TestProvider_Close(t *testing.T) {
	config := DefaultConfig("test-key")
	provider, err := NewProvider(config)
	require.NoError(t, err)

	err = provider.Close()
	assert.NoError(t, err)
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig("test-key")

	assert.Equal(t, "test-key", config.ServerKey)
	assert.Equal(t, "https://fcm.googleapis.com/fcm/send", config.Endpoint)
	assert.Equal(t, 30*time.Second, config.Timeout)
	assert.Equal(t, 3, config.MaxRetries)
	assert.False(t, config.DryRun)
	assert.False(t, config.ValidateOnly)
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_config",
			config: &Config{
				ServerKey:  "test-key",
				Endpoint:   "https://fcm.googleapis.com/fcm/send",
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			wantErr: false,
		},
		{
			name: "missing_server_key",
			config: &Config{
				Endpoint:   "https://fcm.googleapis.com/fcm/send",
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			wantErr: true,
			errMsg:  "server key is required",
		},
		{
			name: "missing_endpoint",
			config: &Config{
				ServerKey:  "test-key",
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			wantErr: true,
			errMsg:  "endpoint is required",
		},
		{
			name: "zero_timeout",
			config: &Config{
				ServerKey:  "test-key",
				Endpoint:   "https://fcm.googleapis.com/fcm/send",
				Timeout:    0,
				MaxRetries: 3,
			},
			wantErr: true,
			errMsg:  "timeout must be positive",
		},
		{
			name: "negative_max_retries",
			config: &Config{
				ServerKey:  "test-key",
				Endpoint:   "https://fcm.googleapis.com/fcm/send",
				Timeout:    30 * time.Second,
				MaxRetries: -1,
			},
			wantErr: true,
			errMsg:  "max retries cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestParseFCMError(t *testing.T) {
	tests := []struct {
		name       string
		errorCode  string
		statusCode int
		retryable  bool
	}{
		{"invalid_registration", "InvalidRegistration", 200, false},
		{"not_registered", "NotRegistered", 200, false},
		{"unavailable", "Unavailable", 200, true},
		{"internal_server_error", "InternalServerError", 500, true},
		{"rate_limit_exceeded", "DeviceMessageRateExceeded", 200, true},
		{"message_too_big", "MessageTooBig", 200, false},
		{"unknown_error", "UnknownError", 200, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ParseFCMError(tt.errorCode, tt.statusCode)
			assert.Error(t, err)

			// Check if retryable
			if tt.retryable {
				assert.True(t, domain.IsRetryable(err))
			}
		})
	}
}
