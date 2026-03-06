package pusher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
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

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "https://api-us2.pusher.com/apps/123456", client.baseURL)
}

func TestNewClient_InvalidConfig(t *testing.T) {
	config := &Config{
		Key:     "test-key",
		Secret:  "test-secret",
		Cluster: "us2",
		Timeout: 10 * time.Second,
	}

	client, err := NewClient(config)
	assert.Error(t, err)
	assert.Nil(t, client)
}

func TestNewClient_InsecureURL(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "eu",
		Secure:     false,
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "http://api-eu.pusher.com/apps/123456", client.baseURL)
}

func TestClient_TriggerEvent_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/events", r.URL.Path)
		assert.Contains(t, r.URL.Query().Get("auth_key"), "test-key")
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

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	event := &Event{
		Name:    "test-event",
		Channel: "test-channel",
		Data:    `{"message":"hello"}`,
	}

	ctx := context.Background()
	err = client.TriggerEvent(ctx, event)
	assert.NoError(t, err)
}

func TestClient_TriggerEvent_ServerError(t *testing.T) {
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
		MaxRetries: 2,
		RetryDelay: 10 * time.Millisecond,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	event := &Event{
		Name:    "test-event",
		Channel: "test-channel",
		Data:    `{"message":"hello"}`,
	}

	ctx := context.Background()
	err = client.TriggerEvent(ctx, event)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestClient_TriggerEvent_ClientError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"Bad Request"}`))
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

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	event := &Event{
		Name:    "test-event",
		Channel: "test-channel",
		Data:    `{"message":"hello"}`,
	}

	ctx := context.Background()
	err = client.TriggerEvent(ctx, event)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "400")
}

func TestClient_TriggerEvent_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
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

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	event := &Event{
		Name:    "test-event",
		Channel: "test-channel",
		Data:    `{"message":"hello"}`,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	err = client.TriggerEvent(ctx, event)
	assert.Error(t, err)
}

func TestClient_TriggerEvents_Empty(t *testing.T) {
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

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	err = client.TriggerEvents(ctx, []*Event{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no events")
}

func TestClient_TriggerEvents_Batch(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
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

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	events := []*Event{
		{Name: "event1", Channel: "channel1", Data: `{"msg":"1"}`},
		{Name: "event2", Channel: "channel2", Data: `{"msg":"2"}`},
		{Name: "event3", Channel: "channel3", Data: `{"msg":"3"}`},
	}

	ctx := context.Background()
	err = client.TriggerEvents(ctx, events)
	assert.NoError(t, err)
	assert.Equal(t, 1, requestCount)
}

func TestClient_TriggerEvent_Retry(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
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

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	event := &Event{
		Name:    "test-event",
		Channel: "test-channel",
		Data:    `{"message":"hello"}`,
	}

	ctx := context.Background()
	err = client.TriggerEvent(ctx, event)
	assert.NoError(t, err)
	assert.Equal(t, 3, requestCount)
}

func TestClient_CreateSignature(t *testing.T) {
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

	client, err := NewClient(config)
	require.NoError(t, err)

	signature := client.createSignature("POST", "/events", "1234567890", "abc123", nil)
	assert.NotEmpty(t, signature)
	assert.Equal(t, 64, len(signature)) // SHA256 hex is 64 chars
}

func TestClient_Close(t *testing.T) {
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

	client, err := NewClient(config)
	require.NoError(t, err)

	err = client.Close()
	assert.NoError(t, err)
}

func TestMD5Sum(t *testing.T) {
	data := []byte("test data")
	hash := md5sum(data)
	assert.NotEmpty(t, hash)
	assert.Equal(t, 32, len(hash)) // MD5 hex is 32 chars
}
