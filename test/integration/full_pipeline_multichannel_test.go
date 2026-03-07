//go:build integration

package integration

// TestFullPipeline_MultiChannel verifies that every supported channel can be
// routed end-to-end through the real hashigo stack (Redis queue → worker pool →
// stub provider) within a single test run.
//
// Each channel gets its own stubProvider wired into an independent Hashigo
// instance so there is zero cross-channel contamination.

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	redisdlq "github.com/abhipray-cpu/hashigo/internal/adapters/dlq/redis"
	redisqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/redis"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// channelCase describes one channel scenario.
type channelCase struct {
	name         string
	channel      domain.Channel
	notification func(stamp int64) *domain.Notification
}

// allChannelCases covers every domain.Channel constant.
var allChannelCases = []channelCase{
	{
		name:    "Email",
		channel: domain.ChannelEmail,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-email-%d", stamp),
				Channel:   domain.ChannelEmail,
				Priority:  domain.PriorityHigh,
				Recipient: domain.Recipient{Email: "mc@example.com"},
				Subject:   "Multi-channel email",
				Body:      "hello from email",
			}
		},
	},
	{
		name:    "SMS",
		channel: domain.ChannelSMS,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-sms-%d", stamp),
				Channel:   domain.ChannelSMS,
				Priority:  domain.PriorityHigh,
				Recipient: domain.Recipient{Phone: "+15005550010"},
				Subject:   "SMS subject",
				Body:      "hello from sms",
			}
		},
	},
	{
		name:    "Push",
		channel: domain.ChannelPush,
		notification: func(stamp int64) *domain.Notification {
			// FCM tokens must be ≥140 alphanumeric/underscore/dash characters.
			fcmToken := fmt.Sprintf("%s%016d", strings.Repeat("fcmtoken", 16), stamp%1000000)
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-push-%d", stamp),
				Channel:   domain.ChannelPush,
				Priority:  domain.PriorityHigh,
				Recipient: domain.Recipient{DeviceToken: fcmToken},
				Subject:   "Push title",
				Body:      "hello from push",
			}
		},
	},
	{
		name:    "InApp",
		channel: domain.ChannelInApp,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-inapp-%d", stamp),
				Channel:   domain.ChannelInApp,
				Priority:  domain.PriorityMedium,
				Recipient: domain.Recipient{UserID: "user-123"},
				Subject:   "In-app title",
				Body:      "hello from in-app",
			}
		},
	},
	{
		name:    "Webhook",
		channel: domain.ChannelWebhook,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-webhook-%d", stamp),
				Channel:   domain.ChannelWebhook,
				Priority:  domain.PriorityMedium,
				Recipient: domain.Recipient{WebhookURL: "http://localhost:8082/hook"},
				Subject:   "Webhook subject",
				Body:      "hello from webhook",
			}
		},
	},
	{
		name:    "Telegram",
		channel: domain.ChannelTelegram,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-telegram-%d", stamp),
				Channel:   domain.ChannelTelegram,
				Priority:  domain.PriorityHigh,
				Recipient: domain.Recipient{TelegramChatID: "-1001234567890"},
				Subject:   "Telegram subject",
				Body:      "hello from telegram",
			}
		},
	},
	{
		name:    "Slack",
		channel: domain.ChannelSlack,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-slack-%d", stamp),
				Channel:   domain.ChannelSlack,
				Priority:  domain.PriorityMedium,
				Recipient: domain.Recipient{SlackChannel: "#general"},
				Subject:   "Slack subject",
				Body:      "hello from slack",
			}
		},
	},
	{
		name:    "Discord",
		channel: domain.ChannelDiscord,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-discord-%d", stamp),
				Channel:   domain.ChannelDiscord,
				Priority:  domain.PriorityMedium,
				Recipient: domain.Recipient{DiscordChannel: "123456789012345678"},
				Subject:   "Discord subject",
				Body:      "hello from discord",
			}
		},
	},
	{
		name:    "Teams",
		channel: domain.ChannelTeams,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-teams-%d", stamp),
				Channel:   domain.ChannelTeams,
				Priority:  domain.PriorityLow,
				Recipient: domain.Recipient{TeamsChannel: "teams-channel-id"},
				Subject:   "Teams subject",
				Body:      "hello from teams",
			}
		},
	},
	{
		name:    "Voice",
		channel: domain.ChannelVoice,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-voice-%d", stamp),
				Channel:   domain.ChannelVoice,
				Priority:  domain.PriorityHigh,
				Recipient: domain.Recipient{Phone: "+15005550020"},
				Subject:   "Voice subject",
				Body:      "hello from voice",
			}
		},
	},
	{
		name:    "WhatsApp",
		channel: domain.ChannelWhatsApp,
		notification: func(stamp int64) *domain.Notification {
			return &domain.Notification{
				ID:        fmt.Sprintf("mc-whatsapp-%d", stamp),
				Channel:   domain.ChannelWhatsApp,
				Priority:  domain.PriorityHigh,
				Recipient: domain.Recipient{Phone: "+15005550030"},
				Subject:   "WhatsApp subject",
				Body:      "hello from whatsapp",
			}
		},
	},
}

// TestFullPipeline_MultiChannel_AllChannels sends one notification per channel
// through an isolated Hashigo instance and asserts the stub provider is called.
func TestFullPipeline_MultiChannel_AllChannels(t *testing.T) {
	for _, tc := range allChannelCases {
		tc := tc // capture
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stamp := time.Now().UnixNano()
			provider := &stubProvider{name: tc.name + "-stub", channel: tc.channel}

			// Use newHashigoInstanceMulti so the provider is registered under
			// its own channel rather than the fixed 5-channel list in newHashigoInstance.
			h := newHashigoInstanceMulti(t,
				fmt.Sprintf("mc:q:%s:%d", tc.name, stamp),
				fmt.Sprintf("mc:dlq:%s:%d", tc.name, stamp),
				provider,
			)

			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			n := tc.notification(stamp)
			_, err := h.Send(ctx, n)
			require.NoError(t, err, "Send should enqueue without error")

			require.Eventually(t, func() bool {
				return atomic.LoadInt64(&provider.sendCount) >= 1
			}, 12*time.Second, 100*time.Millisecond,
				"[%s] provider should be called within 12 s", tc.name)

			assert.GreaterOrEqual(t, atomic.LoadInt64(&provider.sendCount), int64(1))
		})
	}
}

// TestFullPipeline_MultiChannel_BatchAllChannels enqueues a small batch for
// every channel simultaneously and verifies all notifications are consumed.
func TestFullPipeline_MultiChannel_BatchAllChannels(t *testing.T) {
	const batchPerChannel = 3
	stamp := time.Now().UnixNano()

	// Build one provider per channel, all registered in a single Hashigo instance.
	providers := make([]*stubProvider, len(allChannelCases))
	for i, tc := range allChannelCases {
		providers[i] = &stubProvider{name: tc.name + "-batch", channel: tc.channel}
	}

	// newHashigoInstance only adds providers that match the known channels list;
	// convert to the variadic interface.
	providerIfaces := make([]interface{}, len(providers))
	for i, p := range providers {
		providerIfaces[i] = p
	}

	// Build the hashigo instance directly so we can register all channels.
	redisURL := testutil.RequireRedis(t)
	h := newHashigoInstanceMulti(t,
		fmt.Sprintf("mcb:q:%d", stamp),
		fmt.Sprintf("mcb:dlq:%d", stamp),
		providers...,
	)

	_, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_ = redisURL // used inside newHashigoInstanceMulti via testutil

	for i, tc := range allChannelCases {
		for j := 0; j < batchPerChannel; j++ {
			n := tc.notification(stamp + int64(i*100+j))
			n.ID = fmt.Sprintf("%s-batch-%d-%d", tc.name, stamp, j)
			sendCtx, sendCancel := context.WithTimeout(context.Background(), 15*time.Second)
			_, err := h.Send(sendCtx, n)
			sendCancel()
			require.NoError(t, err)
		}
	}

	for i, tc := range allChannelCases {
		i, tc := i, tc
		t.Run("consume_"+tc.name, func(t *testing.T) {
			require.Eventually(t, func() bool {
				return atomic.LoadInt64(&providers[i].sendCount) >= int64(batchPerChannel)
			}, 25*time.Second, 200*time.Millisecond,
				"[%s] all %d notifications should be consumed", tc.name, batchPerChannel)
		})
	}
}

// newHashigoInstanceMulti is like newHashigoInstance but accepts any number of
// stubProviders spanning multiple channels.
func newHashigoInstanceMulti(t *testing.T, queuePrefix, dlqPrefix string, providers ...*stubProvider) *hashigo.Hashigo {
	t.Helper()

	redisURL := testutil.RequireRedis(t)
	opts, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	q := redisqueue.NewRedisQueue(client, queuePrefix)
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, dlqPrefix, q)

	providerMap := make(map[domain.Channel][]outbound.Provider)
	for _, p := range providers {
		providerMap[p.channel] = append(providerMap[p.channel], p)
	}

	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProviders(providerMap),
		hashigo.WithDLQ(dlqInst),
		hashigo.WithWorkerCounts(4, 4, 4), // extra workers to handle 11-channel batch test
		hashigo.WithDLQRetryConfig(&hashigo.DLQRetryConfig{
			Enabled:      true,
			PollInterval: "500ms",
			MaxRetries:   2,
			RetryDelay:   "50ms",
		}),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Close(ctx)
	})
	return h
}
