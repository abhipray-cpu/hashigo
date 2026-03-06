//go:build integration

package integration

// Provider E2E tests for SMS channels.
//
// Requires the docker-compose test stack to be running:
//
//	make test-containers-up
//
// Tests are skipped automatically when the required containers are not reachable.

import (
	"context"
	"testing"
	"time"

	nexmoprovider "github.com/abhipray-cpu/hashigo/internal/adapters/providers/sms/nexmo"
	twilioprovider "github.com/abhipray-cpu/hashigo/internal/adapters/providers/sms/twilio"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------------------------
// Twilio SMS → WireMock
// -------------------------------------------------------------------------

func TestTwilioSMSProvider_Send_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	const accountSID = "ACtest1234567890abcdef1234567890ab"
	cfg := &twilioprovider.Config{
		// WireMock stub matches /2010-04-01/Accounts/[^/]+/Messages.json
		// Client appends /Messages.json to BaseURL, so include the account path.
		AccountSID: accountSID,
		AuthToken:  "test_auth_token_1234567890abcdef",
		FromNumber: "+15005550001",
		BaseURL:    wmURL + "/2010-04-01/Accounts/" + accountSID,
	}

	provider, err := twilioprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := smsNotification("+15005550006", "Hello from hashigo Twilio test")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected Twilio SMS send to succeed (WireMock returns 201)")
}

func TestTwilioSMSProvider_HealthCheck_WireMock(t *testing.T) {
	// HealthCheck hardcodes api.twilio.com — cannot be redirected to WireMock.
	// This test just verifies the provider initialises correctly; the health
	// check itself will fail (no real Twilio creds) but must not panic.
	wmURL := testutil.RequireWireMock(t)
	_ = wmURL // container is up, ensuring the environment is sane

	const accountSID = "ACtest1234567890abcdef1234567890ab"
	cfg := &twilioprovider.Config{
		AccountSID: accountSID,
		AuthToken:  "test_auth_token_1234567890abcdef",
		FromNumber: "+15005550001",
		BaseURL:    wmURL + "/2010-04-01/Accounts/" + accountSID,
	}

	provider, err := twilioprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// HealthCheck uses the real Twilio endpoint — expected to fail with auth error,
	// not a panic or nil-pointer. We do not assert NoError here.
	_ = provider.HealthCheck(ctx)
}

func TestTwilioSMSProvider_BatchSend_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	const accountSID = "ACtest1234567890abcdef1234567890ab"
	cfg := &twilioprovider.Config{
		AccountSID: accountSID,
		AuthToken:  "test_auth_token_1234567890abcdef",
		FromNumber: "+15005550001",
		BaseURL:    wmURL + "/2010-04-01/Accounts/" + accountSID,
	}

	provider, err := twilioprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	phones := []string{"+15005550002", "+15005550003", "+15005550004"}
	for _, phone := range phones {
		n := smsNotification(phone, "Batch test message")
		err := provider.Send(ctx, n)
		assert.NoError(t, err, "expected send to %s to succeed", phone)
	}
} // -------------------------------------------------------------------------
// Nexmo/Vonage SMS → WireMock
// -------------------------------------------------------------------------

func TestNexmoSMSProvider_Send_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	cfg := &nexmoprovider.Config{
		// WireMock stub matches POST /sms/json
		APIKey:    "test_api_key",
		APISecret: "test_api_secret",
		FromName:  "HashigoTest",
		BaseURL:   wmURL, // client appends /sms/json
	}

	provider, err := nexmoprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := smsNotification("+15005550006", "Hello from hashigo Nexmo test")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected Nexmo SMS send to succeed (WireMock returns 200 status=0)")
}

func TestNexmoSMSProvider_BatchSend_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	cfg := &nexmoprovider.Config{
		APIKey:    "test_api_key",
		APISecret: "test_api_secret",
		FromName:  "HashigoTest",
		BaseURL:   wmURL,
	}

	provider, err := nexmoprovider.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	phones := []string{"+15005550002", "+15005550003", "+15005550004"}
	for _, phone := range phones {
		n := smsNotification(phone, "Nexmo batch test message")
		err := provider.Send(ctx, n)
		assert.NoError(t, err, "expected Nexmo send to %s to succeed", phone)
	}
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

// smsNotification creates a minimal SMS notification for testing.
func smsNotification(phone, body string) *domain.Notification {
	n, _ := domain.NewNotification(
		&domain.Recipient{Phone: phone},
		"",
		body,
		domain.ChannelSMS,
	)
	return n
}
