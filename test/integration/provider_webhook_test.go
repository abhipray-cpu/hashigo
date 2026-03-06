//go:build integration

package integration

// Provider E2E tests for webhook channels.
//
// These tests use httptest.NewServer as the receiving endpoint so they run
// without any external container.  The webhook-receiver container
// (http://localhost:8082) is used only for the live-receiver test which is
// skipped when the container is not running.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	signedwh "github.com/abhipray-cpu/hashigo/internal/adapters/providers/webhook/signed"
	standardwh "github.com/abhipray-cpu/hashigo/internal/adapters/providers/webhook/standard"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------------------------
// Standard Webhook → httptest server
// -------------------------------------------------------------------------

func TestStandardWebhookProvider_Send_HTTPTest(t *testing.T) {
	var received int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if len(body) > 0 {
			atomic.AddInt32(&received, 1)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &standardwh.Config{
		WebhookURL: srv.URL + "/webhook",
		MaxRetries: 1,
		Timeout:    5 * time.Second,
	}

	provider, err := standardwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := webhookNotification(srv.URL+"/webhook", "Webhook integration test body")
	err = provider.Send(ctx, n)
	require.NoError(t, err)

	assert.EqualValues(t, 1, atomic.LoadInt32(&received), "expected webhook receiver to get exactly 1 request")
}

func TestStandardWebhookProvider_PayloadContainsBody_HTTPTest(t *testing.T) {
	var capturedBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &standardwh.Config{
		WebhookURL: srv.URL + "/webhook",
		MaxRetries: 1,
		Timeout:    5 * time.Second,
	}

	provider, err := standardwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := webhookNotification(srv.URL+"/webhook", "Payload verification body")
	err = provider.Send(ctx, n)
	require.NoError(t, err)

	require.NotEmpty(t, capturedBody, "webhook receiver should have received a body")

	var payload map[string]interface{}
	err = json.Unmarshal(capturedBody, &payload)
	require.NoError(t, err, "webhook payload should be valid JSON")

	assert.NotEmpty(t, payload, "webhook payload should not be empty")
}

func TestStandardWebhookProvider_CustomHeaders_HTTPTest(t *testing.T) {
	var capturedHeader string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedHeader = r.Header.Get("X-Hashigo-Source")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &standardwh.Config{
		WebhookURL: srv.URL + "/webhook",
		MaxRetries: 1,
		Timeout:    5 * time.Second,
		Headers:    map[string]string{"X-Hashigo-Source": "integration-test"},
	}

	provider, err := standardwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := webhookNotification(srv.URL+"/webhook", "Custom header test")
	err = provider.Send(ctx, n)
	require.NoError(t, err)

	assert.Equal(t, "integration-test", capturedHeader, "custom header should be forwarded to receiver")
}

func TestStandardWebhookProvider_HealthCheck_HTTPTest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &standardwh.Config{
		WebhookURL: srv.URL + "/webhook",
		MaxRetries: 1,
		Timeout:    5 * time.Second,
	}

	provider, err := standardwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = provider.HealthCheck(ctx)
	assert.NoError(t, err, "HealthCheck should succeed when endpoint is reachable")
}

// -------------------------------------------------------------------------
// Standard Webhook → webhook-receiver container (optional)
// -------------------------------------------------------------------------

func TestStandardWebhookProvider_Send_WebhookReceiver(t *testing.T) {
	receiverURL := testutil.RequireWebhookReceiver(t)

	cfg := &standardwh.Config{
		WebhookURL: receiverURL + "/",
		MaxRetries: 1,
		Timeout:    5 * time.Second,
	}

	provider, err := standardwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := webhookNotification(receiverURL+"/", "Live webhook receiver test")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected webhook send to live webhook-receiver to succeed")
}

// -------------------------------------------------------------------------
// Signed Webhook → httptest server
// -------------------------------------------------------------------------

func TestSignedWebhookProvider_Send_HTTPTest(t *testing.T) {
	var received int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			atomic.AddInt32(&received, 1)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &signedwh.Config{
		WebhookURL: srv.URL + "/webhook",
		Secret:     "super-secret-test-key",
		MaxRetries: 1,
		Timeout:    5 * time.Second,
	}

	provider, err := signedwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := webhookNotification(srv.URL+"/webhook", "Signed webhook integration test")
	err = provider.Send(ctx, n)
	require.NoError(t, err)

	assert.EqualValues(t, 1, atomic.LoadInt32(&received), "expected signed webhook receiver to get exactly 1 request")
}

func TestSignedWebhookProvider_SignatureHeaderPresent_HTTPTest(t *testing.T) {
	var sigHeader, tsHeader string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sigHeader = r.Header.Get("X-Webhook-Signature")
		tsHeader = r.Header.Get("X-Webhook-Timestamp")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &signedwh.Config{
		WebhookURL:      srv.URL + "/webhook",
		Secret:          "super-secret-test-key",
		SignatureHeader: "X-Webhook-Signature",
		TimestampHeader: "X-Webhook-Timestamp",
		MaxRetries:      1,
		Timeout:         5 * time.Second,
	}

	provider, err := signedwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := webhookNotification(srv.URL+"/webhook", "Signature verification test")
	err = provider.Send(ctx, n)
	require.NoError(t, err)

	assert.NotEmpty(t, sigHeader, "HMAC signature header should be present in the request")
	assert.NotEmpty(t, tsHeader, "timestamp header should be present in the request")
}

func TestSignedWebhookProvider_SignatureIsHMACSHA256_HTTPTest(t *testing.T) {
	var sigHeader string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sigHeader = r.Header.Get("X-Webhook-Signature")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &signedwh.Config{
		WebhookURL:    srv.URL + "/webhook",
		Secret:        "super-secret-test-key",
		SignatureAlgo: "sha256",
		MaxRetries:    1,
		Timeout:       5 * time.Second,
	}

	provider, err := signedwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := webhookNotification(srv.URL+"/webhook", "SHA-256 HMAC test")
	err = provider.Send(ctx, n)
	require.NoError(t, err)

	// SHA-256 HMAC hex string is 64 characters
	assert.NotEmpty(t, sigHeader, "HMAC signature should be present")
	// Common convention: "sha256=<hex>" or just the hex value
	sig := strings.TrimPrefix(sigHeader, "sha256=")
	assert.Len(t, sig, 64, "SHA-256 HMAC hex digest should be 64 characters")
}

func TestSignedWebhookProvider_HealthCheck_HTTPTest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &signedwh.Config{
		WebhookURL: srv.URL + "/webhook",
		Secret:     "super-secret-test-key",
		MaxRetries: 1,
		Timeout:    5 * time.Second,
	}

	provider, err := signedwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = provider.HealthCheck(ctx)
	assert.NoError(t, err, "signed webhook HealthCheck should succeed")
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

// webhookNotification creates a minimal webhook notification for testing.
func webhookNotification(webhookURL, body string) *domain.Notification {
	n, _ := domain.NewNotification(
		&domain.Recipient{WebhookURL: webhookURL},
		"",
		body,
		domain.ChannelWebhook,
	)
	return n
}
