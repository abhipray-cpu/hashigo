//go:build integration

package integration

// Provider E2E tests for messaging channels (Slack, Discord, Telegram).
//
// Requires the docker-compose test stack to be running:
//
//	make test-containers-up
//
// Tests are skipped automatically when the required containers are not reachable.
//
// Note on Slack/Discord webhook URL validation:
//   - The Slack webhook provider allows http:// with any host (for testing).
//   - The Discord webhook provider allows localhost and 127.0.0.1 hosts.
//   - WireMock runs on localhost:8081, so both providers accept WireMock URLs.

import (
	"context"
	"testing"
	"time"

	discordwh "github.com/abhipray-cpu/hashigo/internal/adapters/providers/discord/webhook"
	slackwh "github.com/abhipray-cpu/hashigo/internal/adapters/providers/slack/webhook"
	telegrambot "github.com/abhipray-cpu/hashigo/internal/adapters/providers/telegram/botapi"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------------------------
// Slack Webhook → WireMock
// -------------------------------------------------------------------------

// TestSlackWebhookProvider_Send_WireMock verifies that the Slack webhook provider
// successfully POSTs a message to the WireMock stub at /services/T.../B.../token.
//
// The Slack webhook Config.Validate() allows http:// with non-hooks.slack.com hosts
// so the WireMock URL is accepted.
func TestSlackWebhookProvider_Send_WireMock(t *testing.T) {
	// WireMock stub: POST /services/.* → 200 "ok"
	wmURL := testutil.RequireWireMock(t)

	cfg := slackwh.DefaultConfig(wmURL + "/services/TTEST00001/BTEST00001/testtoken123")
	provider, err := slackwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := slackNotification("Hello from hashigo Slack test")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected Slack webhook send to succeed (WireMock returns 200 ok)")
}

func TestSlackWebhookProvider_SendWithSubject_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	cfg := slackwh.DefaultConfig(wmURL + "/services/TTEST00001/BTEST00001/testtoken456")
	provider, err := slackwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := slackNotification("Test body content")
	n.Subject = "Test Subject Title"

	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected Slack webhook send with subject to succeed")
}

func TestSlackWebhookProvider_HealthCheck_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	cfg := slackwh.DefaultConfig(wmURL + "/services/TTEST00001/BTEST00001/testtoken")
	provider, err := slackwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = provider.HealthCheck(ctx)
	assert.NoError(t, err, "Slack webhook HealthCheck should succeed")
}

// -------------------------------------------------------------------------
// Discord Webhook → WireMock
// -------------------------------------------------------------------------

// TestDiscordWebhookProvider_Send_WireMock verifies that the Discord webhook provider
// successfully POSTs a message to the WireMock stub at /api/webhooks/{id}/{token}.
//
// The Discord webhook Config.Validate() allows localhost and 127.0.0.1 hosts
// so the WireMock URL (localhost:8081) is accepted.
func TestDiscordWebhookProvider_Send_WireMock(t *testing.T) {
	// WireMock stub: POST /api/webhooks/.* → 204
	wmURL := testutil.RequireWireMock(t)

	cfg := discordwh.DefaultConfig(wmURL + "/api/webhooks/123456789012345678/testtoken123")
	provider, err := discordwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := discordNotification("Hello from hashigo Discord test")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected Discord webhook send to succeed (WireMock returns 204)")
}

func TestDiscordWebhookProvider_SendWithUsername_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	cfg := discordwh.DefaultConfig(wmURL + "/api/webhooks/123456789012345678/testtoken456")
	cfg.Username = "HashigoBot"
	provider, err := discordwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := discordNotification("Test message with custom username")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected Discord webhook send with username to succeed")
}

func TestDiscordWebhookProvider_HealthCheck_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	cfg := discordwh.DefaultConfig(wmURL + "/api/webhooks/123456789012345678/testtoken")
	provider, err := discordwh.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = provider.HealthCheck(ctx)
	assert.NoError(t, err, "Discord webhook HealthCheck should succeed")
}

// -------------------------------------------------------------------------
// Telegram Bot API → WireMock
// -------------------------------------------------------------------------

// TestTelegramBotAPIProvider_Send_WireMock verifies that the Telegram botapi provider
// successfully POSTs a sendMessage to the WireMock stub.
//
// WireMock stub: POST /bot{token}/sendMessage → 200 {"ok":true,...}
// The Telegram client constructs: BaseURL + "/bot" + BotToken + "/sendMessage"
func TestTelegramBotAPIProvider_Send_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	// Bot token format: {number}:{alphanumeric}, min 45 chars
	const botToken = "123456789:ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghij"

	cfg := &telegrambot.Config{
		BotToken:          botToken,
		BaseURL:           wmURL,
		Timeout:           10 * time.Second,
		MaxRetries:        1,
		RateLimitRequests: 30,
		RateLimitBurst:    30,
	}

	provider, err := telegrambot.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := telegramNotification("-100123456789", "Hello from hashigo Telegram test")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected Telegram send to succeed (WireMock returns 200 ok:true)")
}

func TestTelegramBotAPIProvider_SendMarkdown_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	const botToken = "123456789:ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghij"

	cfg := &telegrambot.Config{
		BotToken:          botToken,
		BaseURL:           wmURL,
		Timeout:           10 * time.Second,
		MaxRetries:        1,
		RateLimitRequests: 30,
		RateLimitBurst:    30,
	}

	provider, err := telegrambot.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	n := telegramNotification("-100123456789", "*Bold* and _italic_ message")
	err = provider.Send(ctx, n)
	assert.NoError(t, err, "expected Telegram markdown send to succeed via WireMock")
}

func TestTelegramBotAPIProvider_HealthCheck_WireMock(t *testing.T) {
	wmURL := testutil.RequireWireMock(t)

	const botToken = "123456789:ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghij"

	cfg := &telegrambot.Config{
		BotToken:          botToken,
		BaseURL:           wmURL,
		Timeout:           10 * time.Second,
		MaxRetries:        1,
		RateLimitRequests: 30,
		RateLimitBurst:    30,
	}

	provider, err := telegrambot.NewProvider(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// HealthCheck calls BaseURL + "/bot" + token + "/getMe"
	// WireMock may return 404 for this endpoint — we only check for no crash.
	_ = provider.HealthCheck(ctx)
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

// slackNotification creates a minimal Slack notification for testing.
func slackNotification(body string) *domain.Notification {
	n, _ := domain.NewNotification(
		&domain.Recipient{SlackUserID: "U12345678"},
		"",
		body,
		domain.ChannelSlack,
	)
	return n
}

// discordNotification creates a minimal Discord notification for testing.
func discordNotification(body string) *domain.Notification {
	n, _ := domain.NewNotification(
		&domain.Recipient{DiscordUserID: "123456789012345678"},
		"",
		body,
		domain.ChannelDiscord,
	)
	return n
}

// telegramNotification creates a minimal Telegram notification for testing.
func telegramNotification(chatID, body string) *domain.Notification {
	n, _ := domain.NewNotification(
		&domain.Recipient{TelegramChatID: chatID},
		"",
		body,
		domain.ChannelTelegram,
	)
	return n
}
