// Package testutil provides helpers for container-based integration tests.
// Each helper checks that the target service is reachable and calls t.Skip()
// if it is not, so tests are silently skipped in environments where the
// docker-compose stack is not running.
package testutil

import (
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

const (
	// DefaultRedisAddr is the address used by the test Redis container.
	DefaultRedisAddr = "localhost:6379"

	// DefaultMailHogSMTPAddr is the SMTP address used by the MailHog container.
	DefaultMailHogSMTPAddr = "localhost:1025"

	// DefaultMailHogAPIURL is the HTTP API URL used by the MailHog container.
	DefaultMailHogAPIURL = "http://localhost:8025"

	// DefaultWireMockURL is the base URL used by the WireMock container.
	DefaultWireMockURL = "http://localhost:8081"

	// DefaultWebhookReceiverURL is the base URL used by the webhook-tester container.
	DefaultWebhookReceiverURL = "http://localhost:8082"

	// containerDialTimeout is how long to wait when probing a container port.
	containerDialTimeout = 2 * time.Second
)

// RequireRedis returns the Redis URL (redis://<addr>/0) and skips the test if
// the Redis container is not reachable.
func RequireRedis(t *testing.T) string {
	t.Helper()
	requireTCPPort(t, "Redis", DefaultRedisAddr)
	return fmt.Sprintf("redis://%s/0", DefaultRedisAddr)
}

// RequireMailHog returns the MailHog SMTP address and HTTP API URL, and skips
// the test if the MailHog container is not reachable.
func RequireMailHog(t *testing.T) (smtpAddr, apiURL string) {
	t.Helper()
	requireTCPPort(t, "MailHog SMTP", DefaultMailHogSMTPAddr)
	requireHTTP(t, "MailHog API", DefaultMailHogAPIURL+"/api/v2/messages")
	return DefaultMailHogSMTPAddr, DefaultMailHogAPIURL
}

// RequireWireMock returns the WireMock base URL and skips the test if the
// WireMock container is not reachable.
func RequireWireMock(t *testing.T) string {
	t.Helper()
	requireHTTP(t, "WireMock", DefaultWireMockURL+"/__admin/mappings")
	return DefaultWireMockURL
}

// RequireWebhookReceiver returns the webhook-tester base URL and skips the
// test if the container is not reachable.
func RequireWebhookReceiver(t *testing.T) string {
	t.Helper()
	requireHTTP(t, "webhook-receiver", DefaultWebhookReceiverURL)
	return DefaultWebhookReceiverURL
}

// requireTCPPort skips t if addr is not reachable within containerDialTimeout.
func requireTCPPort(t *testing.T, name, addr string) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, containerDialTimeout)
	if err != nil {
		t.Skipf("skipping: %s container not reachable at %s — run 'make test-containers-up'", name, addr)
	}
	_ = conn.Close()
}

// requireHTTP skips t if url does not return a 2xx response within containerDialTimeout.
func requireHTTP(t *testing.T, name, url string) {
	t.Helper()
	client := &http.Client{Timeout: containerDialTimeout}
	resp, err := client.Get(url) //nolint:noctx
	if err != nil {
		t.Skipf("skipping: %s container not reachable at %s — run 'make test-containers-up'", name, url)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		t.Skipf("skipping: %s returned unexpected status %d — run 'make test-containers-up'", name, resp.StatusCode)
	}
}
