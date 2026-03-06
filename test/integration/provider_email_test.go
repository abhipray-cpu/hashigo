//go:build integration

package integration

// Provider E2E tests for email channels.
//
// Requires the docker-compose test stack to be running:
//
//	make test-containers-up
//
// Tests are skipped automatically when the required containers are not reachable.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	sendgridprovider "github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/sendgrid"
	smtpprovider "github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/smtp"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------------------------
// SMTP → MailHog
// -------------------------------------------------------------------------

func TestSMTPProvider_SendEmail_MailHog(t *testing.T) {
	smtpAddr, apiURL := testutil.RequireMailHog(t)

	host, _, _ := splitHostPort(smtpAddr)
	cfg := &smtpprovider.Config{
		Host:             host,
		Port:             1025,
		Username:         "test", // MailHog accepts any credentials
		Password:         "test", // MailHog accepts any credentials
		From:             "sender@hashigo.dev",
		SkipTLSHandshake: true, // MailHog does not support STARTTLS
	}

	provider, err := smtpprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := emailNotification("to@hashigo.dev", "SMTP Integration Test", "Hello from hashigo SMTP test")
	err = provider.Send(ctx, n)
	require.NoError(t, err, "expected SMTP send to succeed via MailHog")

	// Give MailHog a moment to ingest the message
	time.Sleep(200 * time.Millisecond)

	// Verify via MailHog HTTP API
	msgs := mailhogMessages(t, apiURL)
	require.NotEmpty(t, msgs, "expected at least one message in MailHog")

	found := false
	for _, m := range msgs {
		if m.Content.Headers["Subject"] != nil {
			for _, subj := range m.Content.Headers["Subject"] {
				if subj == "SMTP Integration Test" {
					found = true
					break
				}
			}
		}
		if found {
			break
		}
	}
	assert.True(t, found, "expected to find the test email in MailHog inbox")
}

func TestSMTPProvider_HealthCheck_MailHog(t *testing.T) {
	smtpAddr, _ := testutil.RequireMailHog(t)

	host, _, _ := splitHostPort(smtpAddr)
	cfg := &smtpprovider.Config{
		Host:             host,
		Port:             1025,
		Username:         "test",
		Password:         "test",
		From:             "sender@hashigo.dev",
		SkipTLSHandshake: true,
	}

	provider, err := smtpprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = provider.HealthCheck(ctx)
	assert.NoError(t, err, "SMTP HealthCheck should succeed when MailHog is running")
}

func TestSMTPProvider_MultiRecipient_MailHog(t *testing.T) {
	smtpAddr, apiURL := testutil.RequireMailHog(t)

	host, _, _ := splitHostPort(smtpAddr)
	cfg := &smtpprovider.Config{
		Host:             host,
		Port:             1025,
		Username:         "test",
		Password:         "test",
		From:             "sender@hashigo.dev",
		SkipTLSHandshake: true,
	}

	provider, err := smtpprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := emailNotification("primary@hashigo.dev", "Multi-Recipient Test", "CC/BCC test body")
	n.CC = []domain.Recipient{{Email: "cc@hashigo.dev"}}
	n.BCC = []domain.Recipient{{Email: "bcc@hashigo.dev"}}

	err = provider.Send(ctx, n)
	require.NoError(t, err, "expected multi-recipient SMTP send to succeed")

	time.Sleep(200 * time.Millisecond)

	msgs := mailhogMessages(t, apiURL)
	require.NotEmpty(t, msgs)

	found := false
	for _, m := range msgs {
		for _, subj := range m.Content.Headers["Subject"] {
			if subj == "Multi-Recipient Test" {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	assert.True(t, found, "expected multi-recipient email in MailHog inbox")
}

// -------------------------------------------------------------------------
// SendGrid → WireMock
// -------------------------------------------------------------------------

func TestSendGridProvider_SendEmail_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	cfg := &sendgridprovider.Config{
		APIKey:  "SG.test-api-key",
		From:    "sender@hashigo.dev",
		BaseURL: wmURL + "/v3/mail/send",
	}

	provider, err := sendgridprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := emailNotification("to@hashigo.dev", "SendGrid Integration Test", "Hello from hashigo SendGrid test")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected SendGrid send to succeed (WireMock returns 202)")
}

func TestSendGridProvider_SendHTML_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	cfg := &sendgridprovider.Config{
		APIKey:  "SG.test-api-key",
		From:    "sender@hashigo.dev",
		BaseURL: wmURL + "/v3/mail/send",
	}

	provider, err := sendgridprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := emailNotification("to@hashigo.dev", "SendGrid HTML Test", "Plain text fallback")
	n.BodyHTML = "<h1>Hello from hashigo!</h1>"

	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected SendGrid HTML send to succeed via WireMock")
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

// emailNotification creates a minimal email notification for testing.
func emailNotification(to, subject, body string) *domain.Notification {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: to},
		subject,
		body,
		domain.ChannelEmail,
	)
	return n
}

// splitHostPort splits "host:port" into host and port strings.
// Returns ("host", "port", nil) or ("host", "", err).
func splitHostPort(addr string) (host, port string, err error) {
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			return addr[:i], addr[i+1:], nil
		}
	}
	return addr, "", fmt.Errorf("no port in address %s", addr)
}

// mailhogMessages fetches all messages from the MailHog API.
func mailhogMessages(t *testing.T, apiURL string) []mailhogMessage {
	t.Helper()
	resp, err := http.Get(apiURL + "/api/v2/messages") //nolint:noctx
	require.NoError(t, err, "failed to query MailHog API")
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var result struct {
		Items []mailhogMessage `json:"items"`
	}
	require.NoError(t, json.Unmarshal(data, &result))
	return result.Items
}

type mailhogMessage struct {
	Content struct {
		Headers map[string][]string `json:"Headers"`
		Body    string              `json:"Body"`
	} `json:"Content"`
}
