// Package domain contains the core types shared across the entire Hashigo library.
//
// These types form the ubiquitous language of the notification domain and are
// intentionally free from infrastructure concerns (no database tags, no HTTP
// serialisation helpers beyond JSON struct tags).
//
// # Key types
//
//   - [Notification] — the central value object. Every send, retry, and DLQ
//     entry is represented as a *Notification.
//   - [Recipient] — union-style struct holding the delivery address for every
//     supported channel (email, phone, device token, Slack user/channel, etc.).
//   - [Channel] — typed integer constant identifying the delivery channel.
//   - [Priority] — three-level priority (High / Medium / Low) controlling
//     worker selection and queue ordering.
//   - [Status] — lifecycle state of a notification (Pending → Sent | Failed →
//     Retrying → Dead).
//
// # Channels
//
// Channel constants are defined as [Channel] values:
//
// domain.ChannelEmail
// domain.ChannelSMS
// domain.ChannelPush
// domain.ChannelSlack
// domain.ChannelDiscord
// domain.ChannelTelegram
// domain.ChannelWhatsApp
// domain.ChannelTeams
// domain.ChannelVoice
// domain.ChannelInApp
// domain.ChannelWebhook
//
// # Immutability contract
//
// Callers MUST NOT mutate a *Notification after passing it to Hashigo.Send or
// Hashigo.SendBatch. Internal workers may read the notification concurrently.
package domain
