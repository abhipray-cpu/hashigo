package e2e

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	discordwebapi "github.com/abhipray-cpu/hashigo/internal/adapters/providers/discord/webapi"
	discordwebhook "github.com/abhipray-cpu/hashigo/internal/adapters/providers/discord/webhook"
	emailsendgrid "github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/sendgrid"
	emailses "github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/ses"
	emailsmtp "github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/smtp"
	inappably "github.com/abhipray-cpu/hashigo/internal/adapters/providers/inapp/ably"
	inapppusher "github.com/abhipray-cpu/hashigo/internal/adapters/providers/inapp/pusher"
	inappwebsocket "github.com/abhipray-cpu/hashigo/internal/adapters/providers/inapp/websocket"
	pushapn "github.com/abhipray-cpu/hashigo/internal/adapters/providers/push_message/apn"
	pushfcm "github.com/abhipray-cpu/hashigo/internal/adapters/providers/push_message/fcm"
	slackwebapi "github.com/abhipray-cpu/hashigo/internal/adapters/providers/slack/webapi"
	slackwebhook "github.com/abhipray-cpu/hashigo/internal/adapters/providers/slack/webhook"
	smsnexmo "github.com/abhipray-cpu/hashigo/internal/adapters/providers/sms/nexmo"
	smsplivo "github.com/abhipray-cpu/hashigo/internal/adapters/providers/sms/plivo"
	smstwilio "github.com/abhipray-cpu/hashigo/internal/adapters/providers/sms/twilio"
	teamswebapi "github.com/abhipray-cpu/hashigo/internal/adapters/providers/teams/webapi"
	teamswebhook "github.com/abhipray-cpu/hashigo/internal/adapters/providers/teams/webhook"
	telegrambotapi "github.com/abhipray-cpu/hashigo/internal/adapters/providers/telegram/botapi"
	telegramtelebot "github.com/abhipray-cpu/hashigo/internal/adapters/providers/telegram/telebot"
	voicetwilio "github.com/abhipray-cpu/hashigo/internal/adapters/providers/voice/twilio"
	voicevonage "github.com/abhipray-cpu/hashigo/internal/adapters/providers/voice/vonage"
	webhooksigned "github.com/abhipray-cpu/hashigo/internal/adapters/providers/webhook/signed"
	webhookstandard "github.com/abhipray-cpu/hashigo/internal/adapters/providers/webhook/standard"
	whatsappmeta "github.com/abhipray-cpu/hashigo/internal/adapters/providers/whatsapp/meta"
	whatsapptwilio "github.com/abhipray-cpu/hashigo/internal/adapters/providers/whatsapp/twilio"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

type ProviderConfig[T any] struct {
	Enabled bool `yaml:"enabled"`
	Config  T    `yaml:",inline"`
}

type TestConfig struct {
	Email    EmailConfig    `yaml:"email"`
	SMS      SMSConfig      `yaml:"sms"`
	Voice    VoiceConfig    `yaml:"voice"`
	Push     PushConfig     `yaml:"push"`
	WhatsApp WhatsAppConfig `yaml:"whatsapp"`
	Telegram TelegramConfig `yaml:"telegram"`
	Slack    SlackConfig    `yaml:"slack"`
	Teams    TeamsConfig    `yaml:"teams"`
	Discord  DiscordConfig  `yaml:"discord"`
	InApp    InAppConfig    `yaml:"inapp"`
	Webhook  WebhookConfig  `yaml:"webhook"`
}

type EmailConfig struct {
	Enabled       bool                                 `yaml:"enabled"`
	TestRecipient string                               `yaml:"test_recipient"`
	SendGrid      ProviderConfig[emailsendgrid.Config] `yaml:"sendgrid"`
	SES           ProviderConfig[emailses.Config]      `yaml:"ses"`
	SMTP          ProviderConfig[emailsmtp.Config]     `yaml:"smtp"`
}

type SMSConfig struct {
	Enabled       bool                             `yaml:"enabled"`
	TestRecipient string                           `yaml:"test_recipient"`
	Twilio        ProviderConfig[smstwilio.Config] `yaml:"twilio"`
	Nexmo         ProviderConfig[smsnexmo.Config]  `yaml:"nexmo"`
	Plivo         ProviderConfig[smsplivo.Config]  `yaml:"plivo"`
}

type VoiceConfig struct {
	Enabled       bool                               `yaml:"enabled"`
	TestRecipient string                             `yaml:"test_recipient"`
	Twilio        ProviderConfig[voicetwilio.Config] `yaml:"twilio"`
	Vonage        ProviderConfig[voicevonage.Config] `yaml:"vonage"`
}

type PushConfig struct {
	Enabled         bool                           `yaml:"enabled"`
	TestDeviceToken string                         `yaml:"test_device_token"`
	FCM             ProviderConfig[pushfcm.Config] `yaml:"fcm"`
	APN             ProviderConfig[pushapn.Config] `yaml:"apn"`
}

type WhatsAppConfig struct {
	Enabled       bool                                  `yaml:"enabled"`
	TestRecipient string                                `yaml:"test_recipient"`
	Meta          ProviderConfig[whatsappmeta.Config]   `yaml:"meta"`
	Twilio        ProviderConfig[whatsapptwilio.Config] `yaml:"twilio"`
}

type TelegramConfig struct {
	Enabled    bool                                   `yaml:"enabled"`
	TestChatID string                                 `yaml:"test_chat_id"`
	BotAPI     ProviderConfig[telegrambotapi.Config]  `yaml:"botapi"`
	Telebot    ProviderConfig[telegramtelebot.Config] `yaml:"telebot"`
}

type SlackConfig struct {
	Enabled     bool                                `yaml:"enabled"`
	TestChannel string                              `yaml:"test_channel"`
	WebAPI      ProviderConfig[slackwebapi.Config]  `yaml:"webapi"`
	Webhook     ProviderConfig[slackwebhook.Config] `yaml:"webhook"`
}

type TeamsConfig struct {
	Enabled     bool                                `yaml:"enabled"`
	TestChannel string                              `yaml:"test_channel"`
	WebAPI      ProviderConfig[teamswebapi.Config]  `yaml:"webapi"`
	Webhook     ProviderConfig[teamswebhook.Config] `yaml:"webhook"`
}

type DiscordConfig struct {
	Enabled     bool                                  `yaml:"enabled"`
	TestChannel string                                `yaml:"test_channel"`
	WebAPI      ProviderConfig[discordwebapi.Config]  `yaml:"webapi"`
	Webhook     ProviderConfig[discordwebhook.Config] `yaml:"webhook"`
}

type InAppConfig struct {
	Enabled    bool                                  `yaml:"enabled"`
	TestUserID string                                `yaml:"test_user_id"`
	WebSocket  ProviderConfig[inappwebsocket.Config] `yaml:"websocket"`
	Pusher     ProviderConfig[inapppusher.Config]    `yaml:"pusher"`
	Ably       ProviderConfig[inappably.Config]      `yaml:"ably"`
}

type WebhookConfig struct {
	Enabled  bool                                   `yaml:"enabled"`
	TestURL  string                                 `yaml:"test_url"`
	Standard ProviderConfig[webhookstandard.Config] `yaml:"standard"`
	Signed   ProviderConfig[webhooksigned.Config]   `yaml:"signed"`
}

func loadTestConfig() (*TestConfig, error) {
	configPaths := []string{
		"config/test_accounts.yaml",
		"test/e2e/config/test_accounts.yaml",
		"config/test_accounts.example.yaml",
		"test/e2e/config/test_accounts.example.yaml",
	}

	var data []byte
	var err error
	var usedPath string

	for _, path := range configPaths {
		data, err = os.ReadFile(path)
		if err == nil {
			usedPath = path
			break
		}
	}

	if err != nil {
		return nil, fmt.Errorf("could not find config file in any of: %v", configPaths)
	}

	config := &TestConfig{}
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config from %s: %w", usedPath, err)
	}

	return config, nil
}

func TestEmailProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.Email.Enabled {
		t.Skip("Email tests disabled in config")
	}

	ctx := context.Background()

	t.Run("SendGrid", func(t *testing.T) {
		if !config.Email.SendGrid.Enabled {
			t.Skip("SendGrid disabled in config")
		}

		provider, err := emailsendgrid.NewProvider(&config.Email.SendGrid.Config)
		if err != nil {
			t.Fatalf("Failed to create SendGrid provider: %v", err)
		}
		notification, err := domain.NewNotification(
			&domain.Recipient{Email: config.Email.TestRecipient},
			"Hashigo Test - SendGrid",
			fmt.Sprintf("Test email sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelEmail,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("SendGrid send failed: %v", err)
		} else {
			t.Log("✓ SendGrid email sent successfully")
		}
	})

	t.Run("SES", func(t *testing.T) {
		if !config.Email.SES.Enabled {
			t.Skip("SES disabled in config")
		}

		provider, err := emailses.NewProvider(&config.Email.SES.Config)
		if err != nil {
			t.Fatalf("Failed to create SES provider: %v", err)
		}
		notification, err := domain.NewNotification(
			&domain.Recipient{Email: config.Email.TestRecipient},
			"Hashigo Test - AWS SES",
			fmt.Sprintf("Test email sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelEmail,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("SES send failed: %v", err)
		} else {
			t.Log("✓ SES email sent successfully")
		}
	})

	t.Run("SMTP", func(t *testing.T) {
		if !config.Email.SMTP.Enabled {
			t.Skip("SMTP disabled in config")
		}

		provider, err := emailsmtp.NewProvider(&config.Email.SMTP.Config)
		if err != nil {
			t.Fatalf("Failed to create SMTP provider: %v", err)
		}
		notification, err := domain.NewNotification(
			&domain.Recipient{Email: config.Email.TestRecipient},
			"Hashigo Test - SMTP",
			fmt.Sprintf("Test email sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelEmail,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("SMTP send failed: %v", err)
		} else {
			t.Log("✓ SMTP email sent successfully")
		}
	})
}

func TestSMSProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.SMS.Enabled {
		t.Skip("SMS tests disabled in config")
	}

	ctx := context.Background()

	t.Run("Twilio", func(t *testing.T) {
		if !config.SMS.Twilio.Enabled {
			t.Skip("Twilio SMS disabled in config")
		}

		provider, err := smstwilio.NewProvider(&config.SMS.Twilio.Config)
		if err != nil {
			t.Fatalf("Failed to create Twilio provider: %v", err)
		}
		notification, err := domain.NewNotification(
			&domain.Recipient{Phone: config.SMS.TestRecipient},
			"",
			fmt.Sprintf("Hashigo Test - Twilio SMS sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelSMS,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Twilio SMS send failed: %v", err)
		} else {
			t.Log("✓ Twilio SMS sent successfully")
		}
	})

	t.Run("Nexmo", func(t *testing.T) {
		if !config.SMS.Nexmo.Enabled {
			t.Skip("Nexmo SMS disabled in config")
		}

		provider, err := smsnexmo.NewProvider(&config.SMS.Nexmo.Config)
		if err != nil {
			t.Fatalf("Failed to create Nexmo provider: %v", err)
		}
		notification, err := domain.NewNotification(
			&domain.Recipient{Phone: config.SMS.TestRecipient},
			"",
			fmt.Sprintf("Hashigo Test - Nexmo SMS sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelSMS,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Nexmo SMS send failed: %v", err)
		} else {
			t.Log("✓ Nexmo SMS sent successfully")
		}
	})

	t.Run("Plivo", func(t *testing.T) {
		if !config.SMS.Plivo.Enabled {
			t.Skip("Plivo SMS disabled in config")
		}

		provider, err := smsplivo.NewProvider(&config.SMS.Plivo.Config)
		if err != nil {
			t.Fatalf("Failed to create Plivo provider: %v", err)
		}
		notification, err := domain.NewNotification(
			&domain.Recipient{Phone: config.SMS.TestRecipient},
			"",
			fmt.Sprintf("Hashigo Test - Plivo SMS sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelSMS,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Plivo SMS send failed: %v", err)
		} else {
			t.Log("✓ Plivo SMS sent successfully")
		}
	})
}

func TestVoiceProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.Voice.Enabled {
		t.Skip("Voice tests disabled in config")
	}

	ctx := context.Background()

	t.Run("Twilio", func(t *testing.T) {
		if !config.Voice.Twilio.Enabled {
			t.Skip("Twilio Voice disabled in config")
		}

		provider, err := voicetwilio.NewProvider(&config.Voice.Twilio.Config)
		if err != nil {
			t.Fatalf("Failed to create Twilio voice provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{Phone: config.Voice.TestRecipient},
			"",
			"Test voice call",
			domain.ChannelVoice,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		notification.Metadata = map[string]string{
			"twiml": `<Response><Say>This is a test call from Hashigo using Twilio.</Say></Response>`,
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Twilio Voice send failed: %v", err)
		} else {
			t.Log("✓ Twilio Voice call initiated successfully")
		}
	})

	t.Run("Vonage", func(t *testing.T) {
		if !config.Voice.Vonage.Enabled {
			t.Skip("Vonage Voice disabled in config")
		}

		provider, err := voicevonage.NewProvider(&config.Voice.Vonage.Config)
		if err != nil {
			t.Fatalf("Failed to create Vonage voice provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{Phone: config.Voice.TestRecipient},
			"",
			"This is a test call from Hashigo using Vonage.",
			domain.ChannelVoice,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Vonage Voice send failed: %v", err)
		} else {
			t.Log("✓ Vonage Voice call initiated successfully")
		}
	})
}

func TestPushProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.Push.Enabled {
		t.Skip("Push tests disabled in config")
	}

	ctx := context.Background()

	t.Run("FCM", func(t *testing.T) {
		if !config.Push.FCM.Enabled {
			t.Skip("FCM disabled in config")
		}

		provider, err := pushfcm.NewProvider(&config.Push.FCM.Config)
		if err != nil {
			t.Fatalf("Failed to create FCM provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{DeviceToken: config.Push.TestDeviceToken},
			"Hashigo Test - FCM",
			fmt.Sprintf("Test push notification sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelPush,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("FCM send failed: %v", err)
		} else {
			t.Log("✓ FCM push notification sent successfully")
		}
	})

	t.Run("APN", func(t *testing.T) {
		if !config.Push.APN.Enabled {
			t.Skip("APN disabled in config")
		}

		provider, err := pushapn.NewProvider(&config.Push.APN.Config)
		if err != nil {
			t.Fatalf("Failed to create APN provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{DeviceToken: config.Push.TestDeviceToken},
			"Hashigo Test - APN",
			fmt.Sprintf("Test push notification sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelPush,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("APN send failed: %v", err)
		} else {
			t.Log("✓ APN push notification sent successfully")
		}
	})
}

func TestWhatsAppProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.WhatsApp.Enabled {
		t.Skip("WhatsApp tests disabled in config")
	}

	ctx := context.Background()

	t.Run("Meta", func(t *testing.T) {
		if !config.WhatsApp.Meta.Enabled {
			t.Skip("Meta WhatsApp disabled in config")
		}

		provider, err := whatsappmeta.NewProvider(&config.WhatsApp.Meta.Config)
		if err != nil {
			t.Fatalf("Failed to create Meta WhatsApp provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{Phone: config.WhatsApp.TestRecipient},
			"",
			fmt.Sprintf("Hashigo Test - Meta WhatsApp sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelWhatsApp,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Meta WhatsApp send failed: %v", err)
		} else {
			t.Log("✓ Meta WhatsApp message sent successfully")
		}
	})

	t.Run("Twilio", func(t *testing.T) {
		if !config.WhatsApp.Twilio.Enabled {
			t.Skip("Twilio WhatsApp disabled in config")
		}

		provider, err := whatsapptwilio.NewProvider(&config.WhatsApp.Twilio.Config)
		if err != nil {
			t.Fatalf("Failed to create Twilio WhatsApp provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{Phone: config.WhatsApp.TestRecipient},
			"",
			fmt.Sprintf("Hashigo Test - Twilio WhatsApp sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelWhatsApp,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Twilio WhatsApp send failed: %v", err)
		} else {
			t.Log("✓ Twilio WhatsApp message sent successfully")
		}
	})
}

func TestTelegramProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.Telegram.Enabled {
		t.Skip("Telegram tests disabled in config")
	}

	ctx := context.Background()

	t.Run("BotAPI", func(t *testing.T) {
		if !config.Telegram.BotAPI.Enabled {
			t.Skip("Telegram BotAPI disabled in config")
		}

		provider, err := telegrambotapi.NewProvider(&config.Telegram.BotAPI.Config)
		if err != nil {
			t.Fatalf("Failed to create Telegram BotAPI provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{TelegramChatID: config.Telegram.TestChatID},
			"",
			fmt.Sprintf("Hashigo Test - Telegram BotAPI sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelTelegram,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Telegram BotAPI send failed: %v", err)
		} else {
			t.Log("✓ Telegram BotAPI message sent successfully")
		}
	})

	t.Run("Telebot", func(t *testing.T) {
		if !config.Telegram.Telebot.Enabled {
			t.Skip("Telegram Telebot disabled in config")
		}

		provider, err := telegramtelebot.NewProvider(&config.Telegram.Telebot.Config)
		if err != nil {
			t.Fatalf("Failed to create Telegram Telebot provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{TelegramChatID: config.Telegram.TestChatID},
			"",
			fmt.Sprintf("Hashigo Test - Telegram Telebot sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelTelegram,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Telegram Telebot send failed: %v", err)
		} else {
			t.Log("✓ Telegram Telebot message sent successfully")
		}
	})
}

func TestSlackProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.Slack.Enabled {
		t.Skip("Slack tests disabled in config")
	}

	ctx := context.Background()

	t.Run("WebAPI", func(t *testing.T) {
		if !config.Slack.WebAPI.Enabled {
			t.Skip("Slack WebAPI disabled in config")
		}

		provider, err := slackwebapi.NewProvider(&config.Slack.WebAPI.Config)
		if err != nil {
			t.Fatalf("Failed to create Slack WebAPI provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{SlackChannel: config.Slack.TestChannel},
			"",
			fmt.Sprintf("Hashigo Test - Slack WebAPI sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelSlack,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Slack WebAPI send failed: %v", err)
		} else {
			t.Log("✓ Slack WebAPI message sent successfully")
		}
	})

	t.Run("Webhook", func(t *testing.T) {
		if !config.Slack.Webhook.Enabled {
			t.Skip("Slack Webhook disabled in config")
		}

		provider, err := slackwebhook.NewProvider(&config.Slack.Webhook.Config)
		if err != nil {
			t.Fatalf("Failed to create Slack Webhook provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{SlackChannel: config.Slack.TestChannel},
			"",
			fmt.Sprintf("Hashigo Test - Slack Webhook sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelSlack,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Slack Webhook send failed: %v", err)
		} else {
			t.Log("✓ Slack Webhook message sent successfully")
		}
	})
}

func TestTeamsProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.Teams.Enabled {
		t.Skip("Teams tests disabled in config")
	}

	ctx := context.Background()

	t.Run("WebAPI", func(t *testing.T) {
		if !config.Teams.WebAPI.Enabled {
			t.Skip("Teams WebAPI disabled in config")
		}

		provider, err := teamswebapi.NewProvider(&config.Teams.WebAPI.Config)
		if err != nil {
			t.Fatalf("Failed to create Teams WebAPI provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{TeamsChannel: config.Teams.TestChannel},
			"",
			fmt.Sprintf("Hashigo Test - Teams WebAPI sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelTeams,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Teams WebAPI send failed: %v", err)
		} else {
			t.Log("✓ Teams WebAPI message sent successfully")
		}
	})

	t.Run("Webhook", func(t *testing.T) {
		if !config.Teams.Webhook.Enabled {
			t.Skip("Teams Webhook disabled in config")
		}

		provider, err := teamswebhook.NewProvider(&config.Teams.Webhook.Config)
		if err != nil {
			t.Fatalf("Failed to create Teams Webhook provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{TeamsChannel: config.Teams.TestChannel},
			"",
			fmt.Sprintf("Hashigo Test - Teams Webhook sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelTeams,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Teams Webhook send failed: %v", err)
		} else {
			t.Log("✓ Teams Webhook message sent successfully")
		}
	})
}

func TestDiscordProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.Discord.Enabled {
		t.Skip("Discord tests disabled in config")
	}

	ctx := context.Background()

	t.Run("WebAPI", func(t *testing.T) {
		if !config.Discord.WebAPI.Enabled {
			t.Skip("Discord WebAPI disabled in config")
		}

		provider, err := discordwebapi.NewProvider(&config.Discord.WebAPI.Config)
		if err != nil {
			t.Fatalf("Failed to create Discord WebAPI provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{DiscordChannel: config.Discord.TestChannel},
			"",
			fmt.Sprintf("Hashigo Test - Discord WebAPI sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelDiscord,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Discord WebAPI send failed: %v", err)
		} else {
			t.Log("✓ Discord WebAPI message sent successfully")
		}
	})

	t.Run("Webhook", func(t *testing.T) {
		if !config.Discord.Webhook.Enabled {
			t.Skip("Discord Webhook disabled in config")
		}

		provider, err := discordwebhook.NewProvider(&config.Discord.Webhook.Config)
		if err != nil {
			t.Fatalf("Failed to create Discord Webhook provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{DiscordChannel: config.Discord.TestChannel},
			"",
			fmt.Sprintf("Hashigo Test - Discord Webhook sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelDiscord,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Discord Webhook send failed: %v", err)
		} else {
			t.Log("✓ Discord Webhook message sent successfully")
		}
	})
}

func TestInAppProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.InApp.Enabled {
		t.Skip("InApp tests disabled in config")
	}

	ctx := context.Background()

	t.Run("WebSocket", func(t *testing.T) {
		if !config.InApp.WebSocket.Enabled {
			t.Skip("WebSocket disabled in config")
		}

		provider, err := inappwebsocket.NewProvider(&config.InApp.WebSocket.Config)
		if err != nil {
			t.Fatalf("Failed to create WebSocket provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{UserID: config.InApp.TestUserID},
			"Hashigo Test - WebSocket",
			fmt.Sprintf("Test in-app notification sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelInApp,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("WebSocket send failed: %v", err)
		} else {
			t.Log("✓ WebSocket notification sent successfully")
		}
	})

	t.Run("Pusher", func(t *testing.T) {
		if !config.InApp.Pusher.Enabled {
			t.Skip("Pusher disabled in config")
		}

		provider, err := inapppusher.NewProvider(&config.InApp.Pusher.Config)
		if err != nil {
			t.Fatalf("Failed to create Pusher provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{UserID: config.InApp.TestUserID},
			"Hashigo Test - Pusher",
			fmt.Sprintf("Test in-app notification sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelInApp,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Pusher send failed: %v", err)
		} else {
			t.Log("✓ Pusher notification sent successfully")
		}
	})

	t.Run("Ably", func(t *testing.T) {
		if !config.InApp.Ably.Enabled {
			t.Skip("Ably disabled in config")
		}

		provider, err := inappably.NewProvider(&config.InApp.Ably.Config)
		if err != nil {
			t.Fatalf("Failed to create Ably provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{UserID: config.InApp.TestUserID},
			"Hashigo Test - Ably",
			fmt.Sprintf("Test in-app notification sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelInApp,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Ably send failed: %v", err)
		} else {
			t.Log("✓ Ably notification sent successfully")
		}
	})
}

func TestWebhookProviders(t *testing.T) {
	config, err := loadTestConfig()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	if !config.Webhook.Enabled {
		t.Skip("Webhook tests disabled in config")
	}

	ctx := context.Background()

	t.Run("Standard", func(t *testing.T) {
		if !config.Webhook.Standard.Enabled {
			t.Skip("Standard Webhook disabled in config")
		}

		provider, err := webhookstandard.NewProvider(&config.Webhook.Standard.Config)
		if err != nil {
			t.Fatalf("Failed to create Standard Webhook provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{WebhookURL: config.Webhook.TestURL},
			"Hashigo Test - Standard Webhook",
			fmt.Sprintf("Test webhook sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelWebhook,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Standard Webhook send failed: %v", err)
		} else {
			t.Log("✓ Standard Webhook sent successfully")
		}
	})

	t.Run("Signed", func(t *testing.T) {
		if !config.Webhook.Signed.Enabled {
			t.Skip("Signed Webhook disabled in config")
		}

		provider, err := webhooksigned.NewProvider(&config.Webhook.Signed.Config)
		if err != nil {
			t.Fatalf("Failed to create Signed Webhook provider: %v", err)
		}

		notification, err := domain.NewNotification(
			&domain.Recipient{WebhookURL: config.Webhook.TestURL},
			"Hashigo Test - Signed Webhook",
			fmt.Sprintf("Test signed webhook sent at %s", time.Now().Format(time.RFC3339)),
			domain.ChannelWebhook,
		)
		if err != nil {
			t.Fatalf("Failed to create notification: %v", err)
		}

		err = provider.Send(ctx, notification)
		if err != nil {
			t.Errorf("Signed Webhook send failed: %v", err)
		} else {
			t.Log("✓ Signed Webhook sent successfully")
		}
	})
}
