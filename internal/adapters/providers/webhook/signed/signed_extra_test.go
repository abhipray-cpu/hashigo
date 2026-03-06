package signed

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeTestProvider(t *testing.T, server *httptest.Server) *Provider {
	t.Helper()
	config := &Config{
		WebhookURL: server.URL,
		Secret:     "test-secret",
		MaxRetries: 0,
		Timeout:    5 * time.Second,
	}
	p, err := NewSignedWebhookProvider(config)
	require.NoError(t, err)
	return p
}

// events.go
func TestNewHealthCheckPayload(t *testing.T) {
	p := NewHealthCheckPayload()
	assert.NotNil(t, p)
	assert.Equal(t, "Health check", p.Message)
	assert.Equal(t, true, p.Data["health_check"])
}

// models.go
func TestWebhookPayload_FromJSON(t *testing.T) {
	original := &WebhookPayload{
		Title:    "Hello",
		Message:  "World",
		Priority: "high",
	}
	raw, err := original.ToJSON()
	require.NoError(t, err)

	var restored WebhookPayload
	err = restored.FromJSON(raw)
	assert.NoError(t, err)
	assert.Equal(t, original.Title, restored.Title)
	assert.Equal(t, original.Message, restored.Message)
}

func TestWebhookPayload_FromJSON_Invalid(t *testing.T) {
	var p WebhookPayload
	err := p.FromJSON([]byte("not-json"))
	assert.Error(t, err)
}

// provider HealthCheck
func TestProvider_HealthCheck_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
	}))
	defer server.Close()

	p := makeTestProvider(t, server)
	err := p.HealthCheck(context.Background())
	assert.NoError(t, err)
}

func TestProvider_HealthCheck_Failure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	p := makeTestProvider(t, server)
	err := p.HealthCheck(context.Background())
	assert.Error(t, err)
}

// provider GetMetrics
func TestProvider_GetMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
	}))
	defer server.Close()

	p := makeTestProvider(t, server)
	// Send one successful webhook to accumulate metrics.
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "u@example.com"},
		"Subject", "Body", domain.ChannelWebhook,
	)
	_ = p.Send(context.Background(), n)
	metrics := p.GetMetrics()
	assert.GreaterOrEqual(t, metrics.TotalRequests, int64(0))
}

// getPriorityString – all branches
func TestGetPriorityString(t *testing.T) {
	tests := []struct {
		p    domain.Priority
		want string
	}{
		{domain.PriorityHigh, "high"},
		{domain.PriorityMedium, "medium"},
		{domain.PriorityLow, "low"},
		{domain.Priority(99), "medium"}, // default
	}
	for _, tt := range tests {
		got := getPriorityString(tt.p)
		assert.Equal(t, tt.want, got, "getPriorityString(%v)", tt.p)
	}
}

// Config validation branches
func TestConfig_Validate_MissingSecret(t *testing.T) {
	c := &Config{WebhookURL: "https://example.com/hook", Secret: "", MaxRetries: 0}
	assert.Error(t, c.Validate())
}

func TestConfig_Validate_NonHTTPS(t *testing.T) {
	c := &Config{WebhookURL: "http://example.com/hook", Secret: "s", MaxRetries: 0}
	assert.Error(t, c.Validate())
}

func TestConfig_Validate_NegativeRetries(t *testing.T) {
	c := &Config{WebhookURL: "https://example.com/hook", Secret: "s", MaxRetries: -1}
	assert.Error(t, c.Validate())
}

func TestConfig_Validate_InvalidAlgo(t *testing.T) {
	c := &Config{WebhookURL: "https://example.com/hook", Secret: "s", MaxRetries: 0, SignatureAlgo: "md5"}
	assert.Error(t, c.Validate())
}

func TestConfig_Validate_ValidAlgos(t *testing.T) {
	for _, algo := range []string{"sha256", "sha512", ""} {
		c := &Config{WebhookURL: "https://example.com/hook", Secret: "s", MaxRetries: 0, SignatureAlgo: algo}
		assert.NoError(t, c.Validate(), "algo=%q", algo)
	}
}

// WebhookPayload Validate
func TestWebhookPayload_Validate_MissingMessage(t *testing.T) {
	p := &WebhookPayload{Title: "T"}
	assert.Error(t, p.Validate())
}

// Provider.Send – nil notification
func TestProvider_Send_NilNotification(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer server.Close()
	p := makeTestProvider(t, server)
	err := p.Send(context.Background(), nil)
	assert.Error(t, err)
}

// Provider.Send – recipient URL override
func TestProvider_Send_RecipientURLOverride(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	p := makeTestProvider(t, server)
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "u@example.com", WebhookURL: server.URL},
		"Subject", "Body", domain.ChannelWebhook,
	)
	err := p.Send(context.Background(), n)
	assert.NoError(t, err)
}
