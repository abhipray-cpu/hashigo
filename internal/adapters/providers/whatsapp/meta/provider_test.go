package meta

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMetaWhatsAppProvider(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)

	require.NoError(t, err)
	assert.NotNil(t, provider)
	assert.Equal(t, "meta-whatsapp", provider.Name())
	assert.True(t, provider.Support(domain.ChannelWhatsApp))
	assert.False(t, provider.Support(domain.ChannelSMS))
}

func TestNewMetaWhatsAppProvider_InvalidConfig(t *testing.T) {
	config := &Config{
		// Missing required fields
	}

	provider, err := NewMetaWhatsAppProvider(config)

	require.Error(t, err)
	assert.Nil(t, provider)
	assert.Contains(t, err.Error(), "access_token is required")
}

func TestMetaWhatsAppProvider_Name(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, _ := NewMetaWhatsAppProvider(config)

	assert.Equal(t, "meta-whatsapp", provider.Name())
}

func TestMetaWhatsAppProvider_Support(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, _ := NewMetaWhatsAppProvider(config)

	assert.True(t, provider.Support(domain.ChannelWhatsApp))
	assert.False(t, provider.Support(domain.ChannelSMS))
	assert.False(t, provider.Support(domain.ChannelEmail))
	assert.False(t, provider.Support(domain.ChannelPush))
}

func TestMetaWhatsAppProvider_Send_Success(t *testing.T) {
	// Mock successful send
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
		BaseURL:       "http://mock-api",
		MaxRetries:    1,
		Timeout:       5 * time.Second,
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	// Mock the client to return success
	originalClient := provider.client
	defer func() { provider.client = originalClient }()

	provider.client = &mockWhatsAppClient{
		sendMessageFunc: func(ctx context.Context, msg *WhatsAppMessage) (*WhatsAppResponse, error) {
			return &WhatsAppResponse{
				MessagingProduct: "whatsapp",
				Messages: []MessageResponse{
					{ID: "msg_123"},
				},
			}, nil
		},
	}

	notification := &domain.Notification{
		Recipient: domain.Recipient{Phone: "+1234567890"},
		Body:      "Test message",
		Channel:   domain.ChannelWhatsApp,
	}

	err = provider.Send(context.Background(), notification)

	require.NoError(t, err)
	assert.Equal(t, int64(1), provider.sendCount.Load())
	assert.Equal(t, int64(0), provider.errorCount.Load())
}

func TestMetaWhatsAppProvider_Send_Failure(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	// Mock the client to return error
	originalClient := provider.client
	defer func() { provider.client = originalClient }()

	provider.client = &mockWhatsAppClient{
		sendMessageFunc: func(ctx context.Context, msg *WhatsAppMessage) (*WhatsAppResponse, error) {
			return nil, errors.New("API error")
		},
	}

	notification := &domain.Notification{
		Recipient: domain.Recipient{Phone: "+1234567890"},
		Body:      "Test message",
		Channel:   domain.ChannelWhatsApp,
	}

	err = provider.Send(context.Background(), notification)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "API error")
	assert.Equal(t, int64(0), provider.sendCount.Load())
	assert.Equal(t, int64(1), provider.errorCount.Load())
}

func TestMetaWhatsAppProvider_Send_InvalidChannel(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Recipient: domain.Recipient{Phone: "+1234567890"},
		Body:      "Test message",
		Channel:   domain.ChannelSMS, // Wrong channel
	}

	err = provider.Send(context.Background(), notification)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported channel")
	assert.Equal(t, int64(0), provider.sendCount.Load())
	assert.Equal(t, int64(1), provider.errorCount.Load())
}

func TestMetaWhatsAppProvider_Send_InvalidPhone(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	notification := &domain.Notification{
		Recipient: domain.Recipient{Phone: "invalid"},
		Body:      "Test message",
		Channel:   domain.ChannelWhatsApp,
	}

	err = provider.Send(context.Background(), notification)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid recipient phone")
	assert.Equal(t, int64(0), provider.sendCount.Load())
	assert.Equal(t, int64(1), provider.errorCount.Load())
}

func TestMetaWhatsAppProvider_Send_NilNotification(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	err = provider.Send(context.Background(), nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "notification is nil")
	assert.Equal(t, int64(0), provider.sendCount.Load())
	assert.Equal(t, int64(1), provider.errorCount.Load())
}

func TestMetaWhatsAppProvider_Send_TemplateMessage(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	// Mock the client
	originalClient := provider.client
	defer func() { provider.client = originalClient }()

	provider.client = &mockWhatsAppClient{
		sendMessageFunc: func(ctx context.Context, msg *WhatsAppMessage) (*WhatsAppResponse, error) {
			// Verify it's a template message
			assert.Equal(t, MessageTypeTemplate, msg.Type)
			assert.NotNil(t, msg.Template)
			assert.Equal(t, "welcome_template", msg.Template.Name)
			return &WhatsAppResponse{
				MessagingProduct: "whatsapp",
				Messages: []MessageResponse{
					{ID: "msg_template_123"},
				},
			}, nil
		},
	}

	notification := &domain.Notification{
		Recipient:  domain.Recipient{Phone: "+1234567890"},
		TemplateID: "welcome_template",
		TemplateData: map[string]interface{}{
			"name": "John",
		},
		Channel: domain.ChannelWhatsApp,
	}

	err = provider.Send(context.Background(), notification)

	require.NoError(t, err)
	assert.Equal(t, int64(1), provider.sendCount.Load())
}

func TestMetaWhatsAppProvider_HealthCheck(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	// Mock the client
	originalClient := provider.client
	defer func() { provider.client = originalClient }()

	provider.client = &mockWhatsAppClient{
		healthCheckFunc: func(ctx context.Context) error {
			return nil // Success
		},
	}

	err = provider.HealthCheck(context.Background())

	require.NoError(t, err)
}

func TestMetaWhatsAppProvider_HealthCheck_Failure(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	// Mock the client
	originalClient := provider.client
	defer func() { provider.client = originalClient }()

	provider.client = &mockWhatsAppClient{
		healthCheckFunc: func(ctx context.Context) error {
			return errors.New("health check failed")
		},
	}

	err = provider.HealthCheck(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "health check failed")
}

func TestMetaWhatsAppProvider_GetMetrics(t *testing.T) {
	config := &Config{
		AccessToken:   "test_token",
		PhoneNumberID: "123456789",
	}

	provider, err := NewMetaWhatsAppProvider(config)
	require.NoError(t, err)

	// Initially all metrics should be 0
	metrics := provider.GetMetrics()
	assert.Equal(t, int64(0), metrics.TotalMessages)
	assert.Equal(t, int64(0), metrics.SentMessages)
	assert.Equal(t, int64(0), metrics.FailedMessages)

	// Update provider metrics
	provider.sendCount.Add(5)
	provider.errorCount.Add(2)

	metrics = provider.GetMetrics()
	assert.Equal(t, int64(5), metrics.SentMessages)
	assert.Equal(t, int64(2), metrics.FailedMessages)
}

// mockWhatsAppClient implements WhatsAppClient interface for testing
type mockWhatsAppClient struct {
	sendMessageFunc func(ctx context.Context, msg *WhatsAppMessage) (*WhatsAppResponse, error)
	healthCheckFunc func(ctx context.Context) error
}

func (m *mockWhatsAppClient) SendMessage(ctx context.Context, msg *WhatsAppMessage) (*WhatsAppResponse, error) {
	if m.sendMessageFunc != nil {
		return m.sendMessageFunc(ctx, msg)
	}
	return nil, errors.New("not implemented")
}

func (m *mockWhatsAppClient) SendTemplate(ctx context.Context, to, templateName string, params map[string]string) error {
	return errors.New("not implemented")
}

func (m *mockWhatsAppClient) HealthCheck(ctx context.Context) error {
	if m.healthCheckFunc != nil {
		return m.healthCheckFunc(ctx)
	}
	return errors.New("not implemented")
}

func (m *mockWhatsAppClient) GetMetrics() WhatsAppMetrics {
	return WhatsAppMetrics{}
}
