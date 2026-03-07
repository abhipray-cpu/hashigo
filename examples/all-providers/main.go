// Package main demonstrates registering one provider per channel and sending
// a notification through each channel.
//
// All API credentials are read from environment variables so the example
// compiles and runs without hard-coded secrets. When an env var is missing the
// corresponding provider is skipped with a warning.
//
// Run:
//
// SMTP_HOST=localhost SMTP_PORT=1025 \
// TWILIO_ACCOUNT_SID=ACxxx TWILIO_AUTH_TOKEN=xxx TWILIO_FROM_NUMBER=+15005550006 \
// SLACK_WEBHOOK_URL=https://hooks.slack.com/services/xxx \
// DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/xxx \
// TELEGRAM_BOT_TOKEN=xxx \
//
//	FCM_SERVER_KEY=xxx \
//	 go run ./examples/all-providers
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	discordwebhook "github.com/abhipray-cpu/hashigo/internal/adapters/providers/discord/webhook"
	"github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/smtp"
	"github.com/abhipray-cpu/hashigo/internal/adapters/providers/push_message/fcm"
	slackwebhook "github.com/abhipray-cpu/hashigo/internal/adapters/providers/slack/webhook"
	"github.com/abhipray-cpu/hashigo/internal/adapters/providers/sms/twilio"
	"github.com/abhipray-cpu/hashigo/internal/adapters/providers/telegram/botapi"
	memqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/memory"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
)

func main() {
	ctx := context.Background()
	opts := []hashigo.Option{
		hashigo.WithQueue(memqueue.NewMemoryQueue()),
	}

	// ── Email (SMTP) ─────────────────────────────────────────────────────────────
	if host := os.Getenv("SMTP_HOST"); host != "" {
		port, _ := strconv.Atoi(getenv("SMTP_PORT", "1025"))
		p, err := smtp.NewProvider(&smtp.Config{
			Host:     host,
			Port:     port,
			Username: os.Getenv("SMTP_USER"),
			Password: os.Getenv("SMTP_PASS"),
			From:     getenv("SMTP_FROM", "noreply@example.com"),
			FromName: "Hashigo All-Providers",
			UseTLS:   false,
		})
		if err != nil {
			log.Printf("WARN smtp: %v", err)
		} else {
			opts = append(opts, hashigo.WithProvider(domain.ChannelEmail, p))
			log.Println("Registered: Email (SMTP)")
		}
	} else {
		log.Println("SKIP Email — set SMTP_HOST")
	}

	// ── SMS (Twilio) ─────────────────────────────────────────────────────────────
	if sid := os.Getenv("TWILIO_ACCOUNT_SID"); sid != "" {
		p, err := twilio.NewProvider(&twilio.Config{
			AccountSID: sid,
			AuthToken:  os.Getenv("TWILIO_AUTH_TOKEN"),
			FromNumber: os.Getenv("TWILIO_FROM_NUMBER"),
		})
		if err != nil {
			log.Printf("WARN twilio: %v", err)
		} else {
			opts = append(opts, hashigo.WithProvider(domain.ChannelSMS, p))
			log.Println("Registered: SMS (Twilio)")
		}
	} else {
		log.Println("SKIP SMS — set TWILIO_ACCOUNT_SID")
	}

	// ── Slack (Webhook) ───────────────────────────────────────────────────────────
	if webhookURL := os.Getenv("SLACK_WEBHOOK_URL"); webhookURL != "" {
		p, err := slackwebhook.NewProvider(&slackwebhook.Config{
			WebhookURL: webhookURL,
		})
		if err != nil {
			log.Printf("WARN slack: %v", err)
		} else {
			opts = append(opts, hashigo.WithProvider(domain.ChannelSlack, p))
			log.Println("Registered: Slack (Webhook)")
		}
	} else {
		log.Println("SKIP Slack — set SLACK_WEBHOOK_URL")
	}

	// ── Discord (Webhook) ─────────────────────────────────────────────────────────
	if webhookURL := os.Getenv("DISCORD_WEBHOOK_URL"); webhookURL != "" {
		p, err := discordwebhook.NewProvider(&discordwebhook.Config{
			WebhookURL: webhookURL,
		})
		if err != nil {
			log.Printf("WARN discord: %v", err)
		} else {
			opts = append(opts, hashigo.WithProvider(domain.ChannelDiscord, p))
			log.Println("Registered: Discord (Webhook)")
		}
	} else {
		log.Println("SKIP Discord — set DISCORD_WEBHOOK_URL")
	}

	// ── Telegram (Bot API) ────────────────────────────────────────────────────────
	if token := os.Getenv("TELEGRAM_BOT_TOKEN"); token != "" {
		p, err := botapi.NewProvider(&botapi.Config{
			BotToken: token,
		})
		if err != nil {
			log.Printf("WARN telegram: %v", err)
		} else {
			opts = append(opts, hashigo.WithProvider(domain.ChannelTelegram, p))
			log.Println("Registered: Telegram (Bot API)")
		}
	} else {
		log.Println("SKIP Telegram — set TELEGRAM_BOT_TOKEN")
	}

	// ── Push (FCM) ────────────────────────────────────────────────────────────────
	if key := os.Getenv("FCM_SERVER_KEY"); key != "" {
		p, err := fcm.NewProvider(&fcm.Config{
			ServerKey: key,
			Endpoint:  "https://fcm.googleapis.com/fcm/send",
			Timeout:   30 * time.Second,
		})
		if err != nil {
			log.Printf("WARN fcm: %v", err)
		} else {
			opts = append(opts, hashigo.WithProvider(domain.ChannelPush, p))
			log.Println("Registered: Push (FCM)")
		}
	} else {
		log.Println("SKIP Push — set FCM_SERVER_KEY")
	}

	// Require at least one provider beyond the queue.
	h, err := hashigo.New(opts...)
	if err != nil {
		log.Fatalf("hashigo.New: %v\n\nSet at least one provider env var and retry.", err)
	}

	// ── Send one notification per registered channel ──────────────────────────────
	type demo struct {
		channel   domain.Channel
		name      string
		recipient domain.Recipient
		subject   string
		body      string
	}
	demos := []demo{
		{
			channel:   domain.ChannelEmail,
			name:      "Email",
			recipient: domain.Recipient{Email: "recipient@example.com", Name: "Alice"},
			subject:   "Hello from Hashigo",
			body:      "This is an email sent via hashigo.",
		},
		{
			channel:   domain.ChannelSMS,
			name:      "SMS",
			recipient: domain.Recipient{Phone: "+15005550010"},
			body:      "Hello from Hashigo via SMS!",
		},
		{
			channel:   domain.ChannelSlack,
			name:      "Slack",
			recipient: domain.Recipient{SlackChannel: "#general"},
			body:      ":bell: Hello from Hashigo!",
		},
		{
			channel:   domain.ChannelDiscord,
			name:      "Discord",
			recipient: domain.Recipient{DiscordChannel: "general"},
			body:      "Hello from Hashigo via Discord!",
		},
		{
			channel:   domain.ChannelTelegram,
			name:      "Telegram",
			recipient: domain.Recipient{TelegramChatID: os.Getenv("TELEGRAM_CHAT_ID")},
			body:      "Hello from Hashigo via Telegram!",
		},
		{
			channel:   domain.ChannelPush,
			name:      "Push",
			recipient: domain.Recipient{DeviceToken: os.Getenv("FCM_DEVICE_TOKEN")},
			subject:   "Push notification",
			body:      "Hello from Hashigo via FCM!",
		},
	}

	fmt.Println("\n── Sending notifications ────────────────────────────────")
	for _, d := range demos {
		id, sendErr := h.Send(ctx, &domain.Notification{
			Channel:        d.channel,
			Recipient:      d.recipient,
			Subject:        d.subject,
			Body:           d.body,
			IdempotencyKey: fmt.Sprintf("all-providers-%d-%s", time.Now().UnixNano(), d.name),
		})
		if sendErr != nil {
			fmt.Printf("  %-10s  SKIP  (%v)\n", d.name, sendErr)
			continue
		}
		fmt.Printf("  %-10s  queued  id=%s\n", d.name, id)
	}

	// Allow workers to deliver.
	time.Sleep(3 * time.Second)

	fmt.Println("\n── Final health ─────────────────────────────────────────")
	h2, _ := h.Health(ctx)
	if h2 != nil {
		fmt.Printf("  Overall: %s\n", h2.Status)
		for name, ph := range h2.Providers {
			fmt.Printf("  provider=%-20s  healthy=%v  msg=%s\n", name, ph.Healthy, ph.Message)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = h.Close(shutdownCtx)
	fmt.Println("Done.")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
