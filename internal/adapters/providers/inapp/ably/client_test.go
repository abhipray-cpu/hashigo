package ably

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	config := &Config{
		APIKey:      "test-key:test-secret",
		Environment: "production",
		Secure:      true,
		Timeout:     10 * time.Second,
		MaxRetries:  3,
		RetryDelay:  1 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "https://rest.ably.io", client.baseURL)
	assert.Contains(t, client.authHeader, "Basic")
}

func TestNewClient_InvalidConfig(t *testing.T) {
	config := &Config{
		Environment: "production",
		Timeout:     10 * time.Second,
	}

	client, err := NewClient(config)
	assert.Error(t, err)
	assert.Nil(t, client)
}

func TestNewClient_SandboxEnvironment(t *testing.T) {
	config := &Config{
		APIKey:      "test-key:test-secret",
		Environment: "sandbox",
		Secure:      true,
		Timeout:     10 * time.Second,
		MaxRetries:  3,
		RetryDelay:  1 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "https://sandbox-rest.ably.io", client.baseURL)
}

func TestNewClient_InsecureURL(t *testing.T) {
	config := &Config{
		APIKey:      "test-key:test-secret",
		Environment: "production",
		Secure:      false,
		Timeout:     10 * time.Second,
		MaxRetries:  3,
		RetryDelay:  1 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "http://rest.ably.io", client.baseURL)
}

func TestClient_PublishMessage_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.URL.Path, "/channels/")
		assert.Contains(t, r.URL.Path, "/messages")
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Contains(t, r.Header.Get("Authorization"), "Basic")

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	message := &Message{
		Name: "test-event",
		Data: "test-data",
	}

	err = client.PublishMessage(context.Background(), "test-channel", message)
	assert.NoError(t, err)
}

func TestClient_PublishMessage_ServerError(t *testing.T) {
	retryCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		retryCount++
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("{\"error\": \"internal server error\"}"))
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 2,
		RetryDelay: 10 * time.Millisecond,
		Secure:     false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	message := &Message{
		Name: "test-event",
		Data: "test-data",
	}

	err = client.PublishMessage(context.Background(), "test-channel", message)
	assert.Error(t, err)
	assert.Equal(t, 3, retryCount)
}

func TestClient_PublishMessage_ClientError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("{\"error\": \"bad request\"}"))
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 2,
		RetryDelay: 10 * time.Millisecond,
		Secure:     false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	message := &Message{
		Name: "test-event",
		Data: "test-data",
	}

	err = client.PublishMessage(context.Background(), "test-channel", message)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "400")
}

func TestClient_PublishMessage_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 3,
		RetryDelay: 50 * time.Millisecond,
		Secure:     false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	message := &Message{
		Name: "test-event",
		Data: "test-data",
	}

	err = client.PublishMessage(ctx, "test-channel", message)
	assert.Error(t, err)
}

func TestClient_PublishMessages_Empty(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	err = client.PublishMessages(context.Background(), "test-channel", []*Message{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no messages")
}

func TestClient_PublishMessages_EmptyChannel(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	messages := []*Message{{Name: "test", Data: "data"}}
	err = client.PublishMessages(context.Background(), "", messages)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "channel name")
}

func TestClient_PublishMessages_Batch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var messages []*Message
		err := json.NewDecoder(r.Body).Decode(&messages)
		assert.NoError(t, err)
		assert.Len(t, messages, 3)

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    5 * time.Second,
		MaxRetries: 0,
		Secure:     false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	messages := []*Message{
		{Name: "event1", Data: "data1"},
		{Name: "event2", Data: "data2"},
		{Name: "event3", Data: "data3"},
	}

	err = client.PublishMessages(context.Background(), "test-channel", messages)
	assert.NoError(t, err)
}

func TestClient_GetChannelStatus_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Contains(t, r.URL.Path, "/channels/")
		assert.Contains(t, r.Header.Get("Authorization"), "Basic")

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{\"status\": \"active\"}"))
	}))
	defer server.Close()

	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	err = client.GetChannelStatus(context.Background(), "test-channel")
	assert.NoError(t, err)
}

func TestClient_GetChannelStatus_EmptyChannel(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	err = client.GetChannelStatus(context.Background(), "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "channel name")
}

func TestClient_Close(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 5 * time.Second,
		Secure:  false,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	err = client.Close()
	assert.NoError(t, err)
}

func TestSanitizeChannelName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", "simple"},
		{"With Spaces", "with-spaces"},
		{"UPPERCASE", "uppercase"},
		{"user@example.com", "user@example.com"},
		{"channel-123", "channel-123"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := sanitizeChannelName(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestClient_PublishMessage_AuthHeader(t *testing.T) {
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

	client, err := NewClient(config)
	require.NoError(t, err)
	client.baseURL = server.URL

	message := &Message{Name: "test", Data: "data"}
	err = client.PublishMessage(context.Background(), "channel", message)
	require.NoError(t, err)

	assert.Contains(t, capturedAuth, "Basic")
	assert.NotEmpty(t, capturedAuth)
}
