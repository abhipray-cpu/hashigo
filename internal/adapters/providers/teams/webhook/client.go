package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

// TeamsWebhookClient handles sending messages to Microsoft Teams via Incoming Webhooks
type TeamsWebhookClient struct {
	webhookURL string
	httpClient *http.Client
	maxRetries int

	// Metrics
	totalRequests      atomic.Int64
	successfulRequests atomic.Int64
	failedRequests     atomic.Int64
}

// NewTeamsWebhookClient creates a new Teams Webhook client
func NewTeamsWebhookClient(webhookURL string, options ...ClientOption) *TeamsWebhookClient {
	client := &TeamsWebhookClient{
		webhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		maxRetries: 3,
	}

	for _, opt := range options {
		opt(client)
	}

	return client
}

// ClientOption is a functional option for configuring the client
type ClientOption func(*TeamsWebhookClient)

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *TeamsWebhookClient) {
		c.httpClient = httpClient
	}
}

// WithTimeout sets a custom timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *TeamsWebhookClient) {
		c.httpClient.Timeout = timeout
	}
}

// WithMaxRetries sets the maximum number of retry attempts
func WithMaxRetries(maxRetries int) ClientOption {
	return func(c *TeamsWebhookClient) {
		c.maxRetries = maxRetries
	}
}

// SendMessage sends a message to the Teams webhook
func (c *TeamsWebhookClient) SendMessage(ctx context.Context, message *WebhookMessage) error {
	c.totalRequests.Add(1)

	err := c.doRequestWithRetry(ctx, message)
	if err != nil {
		c.failedRequests.Add(1)
		return err
	}

	c.successfulRequests.Add(1)
	return nil
}

// HealthCheck verifies the webhook is accessible by sending a minimal test message
func (c *TeamsWebhookClient) HealthCheck(ctx context.Context) error {
	testMessage := &WebhookMessage{
		Type: "MessageCard",
		Text: "Health check",
	}

	return c.SendMessage(ctx, testMessage)
}

// GetMetrics returns client metrics
func (c *TeamsWebhookClient) GetMetrics() *ClientMetrics {
	return &ClientMetrics{
		TotalRequests:      c.totalRequests.Load(),
		SuccessfulRequests: c.successfulRequests.Load(),
		FailedRequests:     c.failedRequests.Load(),
	}
}

// doRequestWithRetry performs an HTTP request with retry logic
func (c *TeamsWebhookClient) doRequestWithRetry(ctx context.Context, message *WebhookMessage) error {
	var lastErr error

	for attempt := 0; attempt < c.maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt) * time.Second
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		// Marshal message to JSON
		payload, err := json.Marshal(message)
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		// Create request
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.webhookURL, bytes.NewReader(payload))
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")

		// Execute request
		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			continue
		}

		bodyBytes, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		// Success - Teams webhook returns "1" for success
		if resp.StatusCode == http.StatusOK {
			return nil
		}

		// Parse error
		lastErr = fmt.Errorf("webhook request failed (status %d): %s", resp.StatusCode, string(bodyBytes))

		// Check if retryable
		if !c.isRetryableError(resp.StatusCode) {
			return lastErr
		}

		// Handle rate limiting with Retry-After header
		if resp.StatusCode == http.StatusTooManyRequests {
			if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
				if seconds, err := strconv.Atoi(retryAfter); err == nil {
					select {
					case <-time.After(time.Duration(seconds) * time.Second):
					case <-ctx.Done():
						return ctx.Err()
					}
				}
			}
		}

		// If retryable, continue loop to retry
	}

	return fmt.Errorf("max retries exceeded: %w", lastErr)
}

// isRetryableError determines if an error should trigger a retry
func (c *TeamsWebhookClient) isRetryableError(statusCode int) bool {
	// Retry on rate limits and server errors, but not client errors (4xx except 429)
	return statusCode == http.StatusTooManyRequests ||
		(statusCode >= 500 && statusCode < 600)
}
