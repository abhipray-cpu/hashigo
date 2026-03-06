package botapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// TelegramClientInterface defines the interface for Telegram Bot API operations
type TelegramClientInterface interface {
	SendMessage(ctx context.Context, msg *TelegramMessage) (*TelegramResponse, error)
	HealthCheck(ctx context.Context) error
	GetMetrics() TelegramMetrics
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

// Wait blocks until a token is available
func (rl *SimpleRateLimiter) Wait(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		rl.mu.Lock()
		now := time.Now()
		elapsed := now.Sub(rl.lastRefill).Seconds()
		rl.tokens = min(rl.capacity, rl.tokens+elapsed*rl.refillRate)
		rl.lastRefill = now

		if rl.tokens >= 1 {
			rl.tokens--
			rl.mu.Unlock()
			return nil
		}
		rl.mu.Unlock()

		// Wait a bit before trying again
		time.Sleep(10 * time.Millisecond)
	}
}

// TelegramClient implements the Telegram Bot API client
type TelegramClient struct {
	config      *Config
	httpClient  *http.Client
	rateLimiter *SimpleRateLimiter

	// Metrics (atomic operations for thread safety)
	totalMessages   atomic.Int64
	sentMessages    atomic.Int64
	failedMessages  atomic.Int64
	averageLatency  atomic.Int64 // in nanoseconds
	rateLimitHits   atomic.Int64
	lastMessageTime atomic.Value // time.Time
}

// NewTelegramClient creates a new Telegram API client
func NewTelegramClient(config *Config) *TelegramClient {
	// Create HTTP client with timeout
	httpClient := &http.Client{
		Timeout: config.Timeout,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     90 * time.Second,
			DisableCompression:  false,
			DisableKeepAlives:   false,
		},
	}

	// Create rate limiter (requests per second)
	rateLimiter := NewSimpleRateLimiter(config.RateLimitRequests, config.RateLimitBurst)

	client := &TelegramClient{
		config:      config,
		httpClient:  httpClient,
		rateLimiter: rateLimiter,
	}

	client.lastMessageTime.Store(time.Time{})

	return client
}

// SendMessage sends a message via Telegram Bot API
func (c *TelegramClient) SendMessage(ctx context.Context, msg *TelegramMessage) (*TelegramResponse, error) {
	c.totalMessages.Add(1)

	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		// Apply rate limiting
		if err := c.rateLimiter.Wait(ctx); err != nil {
			c.failedMessages.Add(1)
			return nil, fmt.Errorf("rate limit wait failed: %w", err)
		}

		// Attempt to send with exponential backoff
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			jitter := time.Duration(rand.Intn(100)) * time.Millisecond
			backoff += jitter

			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}

			select {
			case <-ctx.Done():
				c.failedMessages.Add(1)
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		// Build API URL
		url := fmt.Sprintf("%s/bot%s/sendMessage", c.config.BaseURL, c.config.BotToken)

		// Marshal message to JSON
		jsonData, err := json.Marshal(msg)
		if err != nil {
			lastErr = fmt.Errorf("failed to marshal message: %w", err)
			continue
		}

		// Create HTTP request
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = fmt.Errorf("failed to create request: %w", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		// Send request with timing
		start := time.Now()
		resp, err := c.httpClient.Do(req)
		latency := time.Since(start)

		// Update average latency (simple moving average)
		currentAvg := c.averageLatency.Load()
		if currentAvg == 0 {
			c.averageLatency.Store(latency.Nanoseconds())
		} else {
			// Simple exponential moving average
			newAvg := (currentAvg + latency.Nanoseconds()) / 2
			c.averageLatency.Store(newAvg)
		}

		if err != nil {
			lastErr = fmt.Errorf("failed to send request: %w", err)
			continue
		}

		// Read response body
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close() // Explicitly ignore error after reading body
		if err != nil {
			lastErr = fmt.Errorf("failed to read response: %w", err)
			continue
		}

		// Parse response
		var telegramResp TelegramResponse
		if err := json.Unmarshal(body, &telegramResp); err != nil {
			lastErr = fmt.Errorf("failed to parse response: %w", err)
			continue
		}

		// Handle rate limiting
		if resp.StatusCode == 429 {
			c.rateLimitHits.Add(1)
			retryAfter := 1 * time.Second
			if retryAfterHeader := resp.Header.Get("Retry-After"); retryAfterHeader != "" {
				if seconds, err := time.ParseDuration(retryAfterHeader + "s"); err == nil {
					retryAfter = seconds
				}
			}
			time.Sleep(retryAfter)
			lastErr = fmt.Errorf("rate limited, retry after: %v", retryAfter)
			continue
		}

		// Check for API errors
		if !telegramResp.OK {
			// Don't retry client errors (400-499) except 429
			if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 429 {
				c.failedMessages.Add(1)
				return &telegramResp, fmt.Errorf("telegram API error (%d): %s", telegramResp.ErrorCode, telegramResp.Description)
			}

			// Retry server errors
			lastErr = fmt.Errorf("telegram API error: %s", telegramResp.Description)
			continue
		}

		// Success
		c.sentMessages.Add(1)
		c.lastMessageTime.Store(time.Now())
		return &telegramResp, nil
	}

	// Max retries exceeded
	c.failedMessages.Add(1)
	return nil, fmt.Errorf("max retries (%d) exceeded: %w", c.config.MaxRetries, lastErr)
}

// HealthCheck verifies the Telegram API is accessible
func (c *TelegramClient) HealthCheck(ctx context.Context) error {
	// Use getMe endpoint for health check (lightweight)
	url := fmt.Sprintf("%s/bot%s/getMe", c.config.BaseURL, c.config.BotToken)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("health check request failed: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Explicitly ignore error in defer
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("health check failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response to ensure it's valid JSON
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read health check response: %w", err)
	}

	var healthResp TelegramResponse
	if err := json.Unmarshal(body, &healthResp); err != nil {
		return fmt.Errorf("failed to parse health check response: %w", err)
	}

	if !healthResp.OK {
		return fmt.Errorf("telegram API health check failed: %s", healthResp.Description)
	}

	return nil
}

// GetMetrics returns current client metrics
func (c *TelegramClient) GetMetrics() TelegramMetrics {
	lastMsg := c.lastMessageTime.Load()
	var lastMsgTime time.Time
	if lastMsg != nil {
		if t, ok := lastMsg.(time.Time); ok {
			lastMsgTime = t
		}
	}

	return TelegramMetrics{
		TotalMessages:   c.totalMessages.Load(),
		SentMessages:    c.sentMessages.Load(),
		FailedMessages:  c.failedMessages.Load(),
		AverageLatency:  time.Duration(c.averageLatency.Load()),
		RateLimitHits:   c.rateLimitHits.Load(),
		LastMessageTime: lastMsgTime,
	}
}

// min returns the minimum of two float64 values
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
