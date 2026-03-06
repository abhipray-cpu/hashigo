package telebot

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// TelebotClientInterface defines the interface for Telebot framework operations
type TelebotClientInterface interface {
	SendMessage(ctx context.Context, msg *TelebotMessage) error
	HandleCallback(pattern string, handler CallbackHandler)
	Start(ctx context.Context) error
	Stop() error
	GetMe() (*BotInfo, error)
	GetMetrics() TelebotMetrics
}

// TelebotClient wraps the Telegram bot functionality
type TelebotClient struct {
	config           *Config
	token            string
	baseURL          string
	rateLimiter      *SimpleRateLimiter
	callbackHandlers map[string]CallbackHandler
	handlersMu       sync.RWMutex
	isRunning        atomic.Bool
	stopChan         chan struct{}

	// Metrics (atomic operations for thread safety)
	totalMessages    atomic.Int64
	sentMessages     atomic.Int64
	failedMessages   atomic.Int64
	rateLimitHits    atomic.Int64
	callbacksHandled atomic.Int64
	latencySum       atomic.Int64
	latencyCount     atomic.Int64
	lastMessageTime  atomic.Value // stores time.Time
}

// NewTelebotClient creates a new Telebot client
func NewTelebotClient(config *Config) *TelebotClient {
	client := &TelebotClient{
		config:           config,
		token:            config.BotToken,
		baseURL:          config.BaseURL,
		rateLimiter:      NewSimpleRateLimiter(config.RateLimitRequests, config.RateLimitBurst),
		callbackHandlers: make(map[string]CallbackHandler),
		stopChan:         make(chan struct{}),
	}

	client.lastMessageTime.Store(time.Now())
	return client
}

// SendMessage sends a message to a Telegram chat
func (c *TelebotClient) SendMessage(ctx context.Context, msg *TelebotMessage) error {
	if msg == nil {
		c.failedMessages.Add(1)
		return fmt.Errorf("message is nil")
	}

	c.totalMessages.Add(1)
	startTime := time.Now()

	// Wait for rate limiter
	if !c.rateLimiter.Allow() {
		c.rateLimitHits.Add(1)
		// Wait a bit and retry
		select {
		case <-ctx.Done():
			c.failedMessages.Add(1)
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
			if !c.rateLimiter.Allow() {
				c.failedMessages.Add(1)
				return fmt.Errorf("rate limit exceeded")
			}
		}
	}

	// In a real implementation, this would call the Telegram API
	// For now, we'll simulate the send operation
	err := c.simulateSend(ctx, msg)

	// Track latency
	latency := time.Since(startTime)
	c.latencySum.Add(int64(latency))
	c.latencyCount.Add(1)
	c.lastMessageTime.Store(time.Now())

	if err != nil {
		c.failedMessages.Add(1)
		return fmt.Errorf("failed to send message: %w", err)
	}

	c.sentMessages.Add(1)
	return nil
}

// simulateSend simulates sending a message (placeholder for actual API call)
func (c *TelebotClient) simulateSend(ctx context.Context, msg *TelebotMessage) error {
	// This is where you would integrate with actual telebot library
	// For example: bot.Send(recipient, msg.Text, &telebot.SendOptions{...})

	// Validate message has a destination
	if msg.ChatID == "" {
		return fmt.Errorf("chat ID is required")
	}

	// Simulate network delay
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(10 * time.Millisecond):
		return nil
	}
}

// HandleCallback registers a callback handler for a specific pattern
func (c *TelebotClient) HandleCallback(pattern string, handler CallbackHandler) {
	c.handlersMu.Lock()
	defer c.handlersMu.Unlock()
	c.callbackHandlers[pattern] = handler
}

// processCallback processes an incoming callback query
// This is called internally when callback queries are received
//
//nolint:unused // This will be used when integrating with Telebot framework
func (c *TelebotClient) processCallback(query *CallbackQuery) error {
	c.handlersMu.RLock()
	handler, exists := c.callbackHandlers[query.Data]
	c.handlersMu.RUnlock()

	if !exists {
		// Try pattern matching
		c.handlersMu.RLock()
		for pattern, h := range c.callbackHandlers {
			if matchPattern(pattern, query.Data) {
				handler = h
				break
			}
		}
		c.handlersMu.RUnlock()

		if handler == nil {
			return fmt.Errorf("no handler found for callback: %s", query.Data)
		}
	}

	c.callbacksHandled.Add(1)
	return handler(query)
}

// matchPattern performs simple wildcard pattern matching
// Used by processCallback for pattern-based callback routing
//
//nolint:unused // This will be used when integrating callback pattern matching
func matchPattern(pattern, data string) bool {
	// Simple implementation: check if data starts with pattern prefix
	// Real implementation would use more sophisticated pattern matching
	if len(pattern) == 0 {
		return false
	}

	// Support wildcard suffix (e.g., "ack_*")
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(data) >= len(prefix) && data[:len(prefix)] == prefix
	}

	return pattern == data
}

// Start begins polling for updates (if not using webhooks)
func (c *TelebotClient) Start(ctx context.Context) error {
	if c.config.EnableWebhook {
		return c.startWebhook(ctx)
	}
	return c.startPolling(ctx)
}

// startPolling starts long polling for updates
func (c *TelebotClient) startPolling(ctx context.Context) error {
	if c.isRunning.Load() {
		return fmt.Errorf("client already running")
	}

	c.isRunning.Store(true)

	go func() {
		defer c.isRunning.Store(false)

		// Polling loop
		for {
			select {
			case <-ctx.Done():
				return
			case <-c.stopChan:
				return
			case <-time.After(c.config.PollTimeout):
				// Poll for updates
				// In real implementation: bot.GetUpdates()
			}
		}
	}()

	return nil
}

// startWebhook starts webhook listener
func (c *TelebotClient) startWebhook(ctx context.Context) error {
	if c.config.WebhookURL == "" {
		return fmt.Errorf("webhook URL not configured")
	}

	// Check context before starting
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context cancelled before webhook start: %w", err)
	}

	c.isRunning.Store(true)

	// Monitor context for shutdown
	go func() {
		<-ctx.Done()
		c.isRunning.Store(false)
	}()

	// In real implementation, set up HTTP server for webhook
	// For now, just mark as running

	return nil
}

// Stop stops the client
func (c *TelebotClient) Stop() error {
	if !c.isRunning.Load() {
		return fmt.Errorf("client not running")
	}

	close(c.stopChan)
	c.isRunning.Store(false)
	return nil
}

// GetMe retrieves bot information
func (c *TelebotClient) GetMe() (*BotInfo, error) {
	// In real implementation, call Telegram API getMe
	return &BotInfo{
		ID:                      0,
		FirstName:               "Bot",
		Username:                "test_bot",
		CanJoinGroups:           true,
		CanReadAllGroupMessages: false,
		SupportsInlineQueries:   false,
	}, nil
}

// GetMetrics returns current client metrics
func (c *TelebotClient) GetMetrics() TelebotMetrics {
	var avgLatency time.Duration
	if count := c.latencyCount.Load(); count > 0 {
		avgLatency = time.Duration(c.latencySum.Load() / count)
	}

	lastTime, _ := c.lastMessageTime.Load().(time.Time)

	return TelebotMetrics{
		TotalMessages:    c.totalMessages.Load(),
		SentMessages:     c.sentMessages.Load(),
		FailedMessages:   c.failedMessages.Load(),
		AverageLatency:   avgLatency,
		RateLimitHits:    c.rateLimitHits.Load(),
		LastMessageTime:  lastTime,
		CallbacksHandled: c.callbacksHandled.Load(),
	}
}

// SimpleRateLimiter implements a basic token bucket rate limiter
type SimpleRateLimiter struct {
	tokens     float64
	capacity   float64
	refillRate float64 // tokens per second
	lastRefill time.Time
	mu         sync.Mutex
}

// NewSimpleRateLimiter creates a new rate limiter
func NewSimpleRateLimiter(requestsPerSecond, burst int) *SimpleRateLimiter {
	return &SimpleRateLimiter{
		tokens:     float64(burst),
		capacity:   float64(burst),
		refillRate: float64(requestsPerSecond),
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed under the rate limit
func (rl *SimpleRateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastRefill).Seconds()

	// Refill tokens
	rl.tokens += elapsed * rl.refillRate
	if rl.tokens > rl.capacity {
		rl.tokens = rl.capacity
	}
	rl.lastRefill = now

	// Check if we have tokens
	if rl.tokens >= 1.0 {
		rl.tokens -= 1.0
		return true
	}

	return false
}
