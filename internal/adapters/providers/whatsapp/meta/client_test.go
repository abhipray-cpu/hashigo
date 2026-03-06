package meta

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

func TestNewWhatsAppClient(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       "https://graph.facebook.com",
		APIVersion:    "v18.0",
		MaxRetries:    3,
		Timeout:       30 * time.Second,
	}

	client := NewWhatsAppClient(config)

	assert.NotNil(t, client)
	assert.Equal(t, config, client.config)
	assert.NotNil(t, client.httpClient)
	assert.Equal(t, 30*time.Second, client.httpClient.Timeout)
}

func TestWhatsAppClient_SendMessage_Success(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/v18.0/123456789/messages", r.URL.Path)
		assert.Equal(t, "Bearer test_token", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Verify request body
		var reqBody map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&reqBody)
		require.NoError(t, err)
		assert.Equal(t, "+1234567890", reqBody["to"])
		assert.Equal(t, "text", reqBody["type"])
		assert.Equal(t, "Hello World", reqBody["text"].(map[string]interface{})["body"])

		// Return success response
		response := WhatsAppResponse{
			MessagingProduct: "whatsapp",
			Contacts: []ContactResponse{
				{Input: "+1234567890", WaID: "1234567890"},
			},
			Messages: []MessageResponse{
				{ID: "msg_1234567890"},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(response))
	}))
	defer server.Close()

	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       server.URL,
		APIVersion:    "v18.0",
		MaxRetries:    1,
		Timeout:       5 * time.Second,
	}

	client := NewWhatsAppClient(config)

	message := &WhatsAppMessage{
		To:   "+1234567890",
		Type: MessageTypeText,
		Text: &TextMessage{Body: "Hello World"},
	}

	response, err := client.SendMessage(context.Background(), message)

	require.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.IsSuccess())
	assert.Equal(t, "msg_1234567890", response.Messages[0].ID)
	assert.Equal(t, int64(1), client.metrics.TotalMessages.Load())
	assert.Equal(t, int64(1), client.metrics.SentMessages.Load())
}

func TestWhatsAppClient_SendMessage_APIError(t *testing.T) {
	// Mock server returning error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		response := WhatsAppResponse{
			Error: &WhatsAppError{
				Code:    100,
				Message: "Invalid parameter",
				Type:    "OAuthException",
			},
		}
		require.NoError(t, json.NewEncoder(w).Encode(response))
	}))
	defer server.Close()

	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       server.URL,
		APIVersion:    "v18.0",
		MaxRetries:    1,
		Timeout:       5 * time.Second,
	}

	client := NewWhatsAppClient(config)

	message := &WhatsAppMessage{
		To:   "+1234567890",
		Type: MessageTypeText,
		Text: &TextMessage{Body: "Hello World"},
	}

	response, err := client.SendMessage(context.Background(), message)

	require.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "WhatsApp API error 100: Invalid parameter")
	assert.Equal(t, int64(1), client.metrics.TotalMessages.Load())
	assert.Equal(t, int64(1), client.metrics.FailedMessages.Load())
}

func TestWhatsAppClient_SendMessage_RetryOnServerError(t *testing.T) {
	attemptCount := 0

	// Mock server that fails twice then succeeds
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		if attemptCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// Success on third attempt
		response := WhatsAppResponse{
			MessagingProduct: "whatsapp",
			Messages: []MessageResponse{
				{ID: "msg_1234567890"},
			},
		}
		require.NoError(t, json.NewEncoder(w).Encode(response))
	}))
	defer server.Close()

	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       server.URL,
		APIVersion:    "v18.0",
		MaxRetries:    3,
		Timeout:       5 * time.Second,
	}

	client := NewWhatsAppClient(config)

	message := &WhatsAppMessage{
		To:   "+1234567890",
		Type: MessageTypeText,
		Text: &TextMessage{Body: "Hello World"},
	}

	response, err := client.SendMessage(context.Background(), message)

	require.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.IsSuccess())
	assert.Equal(t, 3, attemptCount)
}

func TestWhatsAppClient_SendMessage_Timeout(t *testing.T) {
	// Mock server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond) // Delay longer than timeout
		response := WhatsAppResponse{
			MessagingProduct: "whatsapp",
			Messages: []MessageResponse{
				{ID: "msg_1234567890"},
			},
		}
		require.NoError(t, json.NewEncoder(w).Encode(response))
	}))
	defer server.Close()

	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       server.URL,
		APIVersion:    "v18.0",
		MaxRetries:    1,
		Timeout:       50 * time.Millisecond, // Very short timeout
	}

	client := NewWhatsAppClient(config)

	message := &WhatsAppMessage{
		To:   "+1234567890",
		Type: MessageTypeText,
		Text: &TextMessage{Body: "Hello World"},
	}

	_, err := client.SendMessage(context.Background(), message)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "context deadline exceeded")
}

func TestWhatsAppClient_SendMessage_InvalidMessage(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		MaxRetries:    1,
		Timeout:       5 * time.Second,
	}

	client := NewWhatsAppClient(config)

	// Invalid message (missing recipient)
	message := &WhatsAppMessage{
		Type: MessageTypeText,
		Text: &TextMessage{Body: "Hello World"},
	}

	response, err := client.SendMessage(context.Background(), message)

	require.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "recipient is required")
	assert.Equal(t, int64(1), client.metrics.TotalMessages.Load())
	assert.Equal(t, int64(1), client.metrics.FailedMessages.Load())
}

func TestWhatsAppClient_SendTemplate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request body contains template data
		var reqBody map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&reqBody))

		template := reqBody["template"].(map[string]interface{})
		assert.Equal(t, "hello_world", template["name"])
		assert.Equal(t, "en_US", template["language"].(map[string]interface{})["code"])

		response := WhatsAppResponse{
			MessagingProduct: "whatsapp",
			Messages: []MessageResponse{
				{ID: "msg_template_123"},
			},
		}
		require.NoError(t, json.NewEncoder(w).Encode(response))
	}))
	defer server.Close()

	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       server.URL,
		APIVersion:    "v18.0",
		MaxRetries:    1,
		Timeout:       5 * time.Second,
	}

	client := NewWhatsAppClient(config)

	err := client.SendTemplate(context.Background(), "+1234567890", "hello_world", map[string]string{})

	require.NoError(t, err)
	assert.Equal(t, int64(1), client.metrics.TotalMessages.Load())
	assert.Equal(t, int64(1), client.metrics.SentMessages.Load())
}

func TestWhatsAppClient_HealthCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v18.0/123456789", r.URL.Path)
		assert.Equal(t, "Bearer test_token", r.Header.Get("Authorization"))

		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"id": "123456789"}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       server.URL,
		APIVersion:    "v18.0",
		MaxRetries:    1,
		Timeout:       5 * time.Second,
	}

	client := NewWhatsAppClient(config)

	err := client.HealthCheck(context.Background())

	require.NoError(t, err)
}

func TestWhatsAppClient_GetMetrics(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	client := NewWhatsAppClient(config)

	// Initially all metrics should be 0
	metrics := client.GetMetrics()
	assert.Equal(t, int64(0), metrics.TotalMessages)
	assert.Equal(t, int64(0), metrics.SentMessages)
	assert.Equal(t, int64(0), metrics.FailedMessages)

	// Update metrics
	client.metrics.TotalMessages.Add(5)
	client.metrics.SentMessages.Add(3)
	client.metrics.FailedMessages.Add(2)

	metrics = client.GetMetrics()
	assert.Equal(t, int64(5), metrics.TotalMessages)
	assert.Equal(t, int64(3), metrics.SentMessages)
	assert.Equal(t, int64(2), metrics.FailedMessages)
}
