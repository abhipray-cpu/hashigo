# Telegram Telebot Framework Provider

Production-grade Telegram provider using the Telebot framework for hashigo notification service.

## Overview

This provider implements Telegram messaging using a framework-based approach with enhanced features like callback handlers, webhook support, and interactive button management. It's designed for applications requiring bidirectional communication with users.

## Features

- ✅ **Framework Integration**: Built for extensibility and easy bot development
- ✅ **Callback Handlers**: Interactive button responses with pattern matching
- ✅ **Webhook Support**: Both polling and webhook modes
- ✅ **Rate Limiting**: Token bucket algorithm (30 req/sec, configurable)
- ✅ **Interactive Buttons**: Enhanced inline keyboards with callbacks
- ✅ **Priority Indicators**: Visual urgency indicators (🚨 URGENT, 📝 Low Priority)
- ✅ **Bidirectional**: Handle user responses and callbacks
- ✅ **Metrics Tracking**: Callbacks, messages, latency tracking
- ✅ **Pattern Matching**: Wildcard support for callback handlers
- ✅ **Context Support**: Full context.Context for cancellation
- ✅ **Thread-Safe**: Safe for concurrent operations

## Architecture

```
telegram/telebot/
├── models.go          # Enhanced data structures with callback support
├── config.go          # Configuration with webhook options
├── events.go          # Message builders with callback handlers
├── client.go          # Framework client with polling/webhook
├── provider.go        # Provider with callback management
├── config_test.go     # Configuration tests
└── events_test.go     # Event and callback tests
```

## Comparison: Bot API vs Telebot

| Feature | Bot API Provider | Telebot Provider |
|---------|-----------------|------------------|
| **Use Case** | Simple outbound notifications | Interactive bots with callbacks |
| **Callbacks** | Manual handling | Built-in pattern matching |
| **Webhooks** | Manual setup | Integrated support |
| **Complexity** | Lower (direct HTTP) | Higher (framework features) |
| **Interactive** | Basic | Advanced (buttons, menus) |
| **Dependencies** | None (pure HTTP) | Framework mindset |
| **Best For** | Alerts, broadcasts | Chat bots, 2-way comm |

## Usage

### Basic Setup

```go
import (
    "context"
    "github.com/abhipray-cpu/hashigo/internal/adapters/providers/telegram/telebot"
    "github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Create provider
config := &telebot.Config{
    BotToken: "123456789:ABCdefGHIjklMNOpqrsTUVwxyz",
}
provider, err := telebot.NewTelebotProvider(config)
if err != nil {
    log.Fatal(err)
}

// Start listening for callbacks
ctx := context.Background()
go provider.Start(ctx)
defer provider.Stop()

// Send notification
notification := &domain.Notification{
    ID:      "notif-123",
    Channel: domain.ChannelTelegram,
    Recipient: domain.Recipient{
        TelegramChatID: "@username",
    },
    Subject:  "Critical Alert",
    Body:     "Immediate action required",
    Priority: domain.PriorityHigh,
}

err = provider.Send(context.Background(), notification)
```

### Configuration Options

```go
config := &telebot.Config{
    // Required
    BotToken: "your-bot-token",
    
    // Optional - HTTP
    BaseURL:           "https://api.telegram.org",
    Timeout:           30 * time.Second,
    MaxRetries:        3,
    
    // Optional - Polling
    PollTimeout:       10 * time.Second,
    UpdatesBufferSize: 100,
    
    // Optional - Webhook (alternative to polling)
    EnableWebhook:     false,
    WebhookURL:        "https://example.com/webhook",
    WebhookSecret:     "secret_token",
    
    // Optional - Rate Limiting
    RateLimitRequests: 30,
    RateLimitBurst:    30,
    
    // Optional - Behavior
    DisableNotification: false,
}
```

### Custom Callback Handlers

```go
// Register custom handler for specific action
provider.HandleCallback("approve_*", func(q *telebot.CallbackQuery) error {
    action, notifID, err := telebot.ParseCallbackData(q.Data)
    if err != nil {
        return err
    }
    
    // Process approval
    fmt.Printf("User %d approved notification %s\n", q.From.ID, notifID)
    
    // Update database, send confirmation, etc.
    return nil
})

// Register handler for rejection
provider.HandleCallback("reject_*", func(q *telebot.CallbackQuery) error {
    _, notifID, _ := telebot.ParseCallbackData(q.Data)
    fmt.Printf("User rejected notification %s\n", notifID)
    return nil
})
```

### Default Callback Handlers

The provider includes three default handlers:

1. **Acknowledge** (`ack_*`): User acknowledges the notification
2. **Dismiss** (`dismiss_*`): User dismisses the notification
3. **Details** (`details_*`): User requests more details

## Message Format

### High Priority
```
🚨 URGENT 🚨

Subject (bold)

Body text

Details:
• key: value
• key2: value2

[✅ Acknowledge] [📋 Details]
[❌ Dismiss]
```

### Low Priority
```
Subject (bold)

Body text

📝 Low Priority

[✅ Acknowledge] [📋 Details]
```

## Polling vs Webhook Mode

### Polling Mode (Default)
```go
config := &telebot.Config{
    BotToken:    "token",
    PollTimeout: 10 * time.Second,  // Long polling timeout
}
```

**Pros:**
- Simple setup, no server required
- Works behind firewalls
- Easy local development

**Cons:**
- Higher latency
- More API calls
- Not ideal for high traffic

### Webhook Mode
```go
config := &telebot.Config{
    BotToken:      "token",
    EnableWebhook: true,
    WebhookURL:    "https://yourdomain.com/webhook",
    WebhookSecret: "secret123",
}
```

**Pros:**
- Real-time updates
- Lower latency
- Fewer API calls
- Better for production

**Cons:**
- Requires HTTPS domain
- Server configuration needed
- Port 443, 80, 88, or 8443

## Callback Pattern Matching

The provider supports wildcard patterns:

```go
// Match any ack callback
provider.HandleCallback("ack_*", handler)

// Match specific notification type
provider.HandleCallback("urgent_*", handler)

// Exact match
provider.HandleCallback("help", handler)
```

## Rate Limiting

Same token bucket algorithm as Bot API provider:
- **Default**: 30 requests/second
- **Burst**: Configurable burst capacity
- **Per-chat**: Handled by Telegram API

## Error Handling

### Callback Errors
```go
provider.HandleCallback("action_*", func(q *telebot.CallbackQuery) error {
    if err := processAction(q); err != nil {
        // Error logged and tracked in metrics
        return fmt.Errorf("action failed: %w", err)
    }
    return nil
})
```

### Send Errors
- Same retry logic as Bot API provider
- Exponential backoff
- Context cancellation support

## Metrics

Enhanced metrics with callback tracking:

```go
metrics := provider.GetMetrics()
fmt.Printf("Messages - Total: %d, Sent: %d, Failed: %d\n",
    metrics.TotalMessages,
    metrics.SentMessages,
    metrics.FailedMessages,
)
fmt.Printf("Callbacks Handled: %d\n", metrics.CallbacksHandled)
fmt.Printf("Average Latency: %v\n", metrics.AverageLatency)
fmt.Printf("Rate Limit Hits: %d\n", metrics.RateLimitHits)
```

## Health Checks

```go
err := provider.HealthCheck(context.Background())
if err != nil {
    log.Printf("Provider unhealthy: %v", err)
}
```

Verifies:
- Bot token validity
- API connectivity
- Bot permissions

## Graceful Shutdown

```go
// Start provider
ctx, cancel := context.WithCancel(context.Background())
go provider.Start(ctx)

// On shutdown signal
cancel()                     // Cancel context
provider.Stop()              // Stop gracefully
```

## Advanced Features

### Custom Reply Markup
```go
markup := &telebot.ReplyMarkup{
    InlineKeyboard: [][]telebot.InlineButton{
        {
            {Text: "Option 1", CallbackData: "opt1_123"},
            {Text: "Option 2", CallbackData: "opt2_123"},
        },
        {
            {Text: "Cancel", CallbackData: "cancel_123"},
        },
    },
}
```

### Metadata in Notifications
```go
notification := &domain.Notification{
    // ... other fields ...
    Metadata: map[string]string{
        "server":    "prod-01",
        "region":    "us-east",
        "severity":  "critical",
        "ticket_id": "INC-12345",
    },
}
```

Metadata appears in formatted message:
```
Details:
• server: prod-01
• region: us-east
• severity: critical
• ticket_id: INC-12345
```

## Testing

```bash
# Run all tests
go test ./internal/adapters/providers/telegram/telebot/... -v

# With coverage
go test ./internal/adapters/providers/telegram/telebot/... -cover

# Specific test
go test ./internal/adapters/providers/telegram/telebot/... -run TestCallback
```

### Test Coverage
- ✅ Configuration validation
- ✅ Message building with priorities
- ✅ Callback data parsing
- ✅ Pattern matching
- ✅ Reply markup creation
- ✅ Webhook configuration

## Production Considerations

### Security
- ✅ Webhook secret validation
- ✅ HTML escaping
- ✅ Callback pattern validation
- ✅ Bot token protection

### Performance
- ✅ Atomic metrics
- ✅ Rate limiting
- ✅ Connection pooling
- ✅ Goroutine-safe handlers

### Reliability
- ✅ Graceful shutdown
- ✅ Context cancellation
- ✅ Health monitoring
- ✅ Error recovery

### Scalability
- ✅ Webhook mode for high traffic
- ✅ Concurrent callback handling
- ✅ Buffered updates channel
- ✅ Configurable buffer sizes

## Use Cases

### 1. Alert System with Acknowledgment
```go
// Send alert
notification := &domain.Notification{
    Subject:  "Database Down",
    Body:     "Production database is unreachable",
    Priority: domain.PriorityHigh,
}
provider.Send(ctx, notification)

// User clicks "Acknowledge" button
// Default handler logs: "Acknowledged notification: notif-123 by user: 456789"
```

### 2. Approval Workflow
```go
// Custom approval handler
provider.HandleCallback("approve_*", func(q *telebot.CallbackQuery) error {
    _, reqID, _ := telebot.ParseCallbackData(q.Data)
    return approveRequest(reqID, q.From.ID)
})

// Send approval request
notification := &domain.Notification{
    Subject: "Deployment Approval Required",
    Body:    "Review and approve v2.0.0 deployment",
    // Custom buttons added via metadata
}
```

### 3. Interactive Monitoring
```go
// Status check handler
provider.HandleCallback("status_*", func(q *telebot.CallbackQuery) error {
    status := getSystemStatus()
    // Send status update back to user
    return sendStatusUpdate(q.From.ID, status)
})
```

## Migration from Bot API Provider

If you're using the Bot API provider and want to migrate:

1. **Same Interface**: Both implement `outbound.Provider`
2. **Add Callbacks**: Register handlers for interactive features
3. **Start Provider**: Call `Start()` to listen for callbacks
4. **Update Config**: Add webhook/polling configuration
5. **Graceful Shutdown**: Call `Stop()` on shutdown

```go
// Before (Bot API)
provider, _ := botapi.NewTelegramBotAPIProvider(config)
provider.Send(ctx, notification)

// After (Telebot)
provider, _ := telebot.NewTelebotProvider(config)
go provider.Start(ctx)
defer provider.Stop()
provider.Send(ctx, notification)
```

## Limitations

- **Message Size**: 4096 characters per message
- **Rate Limits**: 30 msg/sec global, 20 msg/min per chat
- **Webhook**: Requires HTTPS and specific ports
- **Callbacks**: 64 bytes max callback_data size
- **Buttons**: 8 buttons per row, 100 rows max

## Future Enhancements

- [ ] Media attachments (photos, documents)
- [ ] Reply keyboards (not just inline)
- [ ] Edit message support
- [ ] Delete message support
- [ ] Forward message support
- [ ] Message templates
- [ ] Conversation state management
- [ ] Multi-step workflows
- [ ] Analytics dashboard

## References

- [Telegram Bot API](https://core.telegram.org/bots/api)
- [Webhooks Guide](https://core.telegram.org/bots/webhooks)
- [Inline Keyboards](https://core.telegram.org/bots/api#inlinekeyboardmarkup)
- [Callback Queries](https://core.telegram.org/bots/api#callbackquery)

## License

Part of hashigo notification service - see main project license.
