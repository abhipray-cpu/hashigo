package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Client handles communication with Discord webhooks.
type Client struct {
	config     *Config
	httpClient *http.Client
	webhookURL string
}

// WebhookResponse represents a Discord webhook response.
type WebhookResponse struct {
	ID        string `json:"id,omitempty"`
	Type      int    `json:"type,omitempty"`
	Content   string `json:"content,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	Code      int    `json:"code,omitempty"`
	Message   string `json:"message,omitempty"`
}

// NewClient creates a new Discord webhook client.
func NewClient(config *Config) (*Client, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &Client{
		config:     config,
		webhookURL: config.WebhookURL,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}, nil
}

// SendMessage sends a message via Discord webhook.
func (c *Client) SendMessage(ctx context.Context, message *DiscordMessage) (*WebhookResponse, error) {
	if err := message.Validate(); err != nil {
		return nil, fmt.Errorf("invalid message: %w", err)
	}

	payload, err := message.ToJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize message: %w", err)
	}

	var lastErr error
	var lastResp *WebhookResponse

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := c.config.RetryBackoff * time.Duration(1<<uint(attempt-1))
			select {
			case <-ctx.Done():
				return lastResp, ctx.Err()
			case <-time.After(backoff):
			}
		}

		resp, err := c.doRequest(ctx, payload)
		if err == nil {
			return resp, nil
		}

		lastErr = err
		lastResp = resp

		// Don't retry on client errors (4xx except 429)
		if isClientError(err) && !isRateLimited(err) {
			return lastResp, lastErr
		}

		// Handle rate limiting
		if isRateLimited(err) {
			select {
			case <-ctx.Done():
				return lastResp, ctx.Err()
			case <-time.After(c.config.RateLimitWait):
			}
		}
	}

	return lastResp, fmt.Errorf("failed after %d retries: %w", c.config.MaxRetries, lastErr)
}

// doRequest performs the actual HTTP request.
func (c *Client) doRequest(ctx context.Context, payload []byte) (*WebhookResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.webhookURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Hashigo/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, domain.NewProviderError("discord-webhook", "http_request", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	// Read response body
	body, _ := io.ReadAll(resp.Body)

	// Parse JSON response
	var webhookResp WebhookResponse
	if len(body) > 0 {
		if err := json.Unmarshal(body, &webhookResp); err != nil {
			// If we can't parse the response but got a good status code, it's okay
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return &WebhookResponse{}, nil
			}
			return &webhookResp, fmt.Errorf("failed to parse response: %w", err)
		}
	}

	// Check HTTP status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &webhookResp, &HTTPError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Message:    webhookResp.Message,
			Code:       webhookResp.Code,
		}
	}

	return &webhookResp, nil
}

// Close closes the client and releases resources.
func (c *Client) Close() error {
	if c.httpClient != nil {
		c.httpClient.CloseIdleConnections()
	}
	return nil
}

// HTTPError represents an HTTP error response from Discord.
type HTTPError struct {
	StatusCode int
	Status     string
	Message    string
	Code       int
}

// Error returns the error message.
func (e *HTTPError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("discord webhook error: %s (status: %d, code: %d)", e.Message, e.StatusCode, e.Code)
	}
	return fmt.Sprintf("discord webhook error: %s (status: %d)", e.Status, e.StatusCode)
}

// IsClientError returns true if the error is a 4xx client error.
func (e *HTTPError) IsClientError() bool {
	return e.StatusCode >= 400 && e.StatusCode < 500
}

// isClientError checks if an error is a client error (4xx).
func isClientError(err error) bool {
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr.IsClientError()
	}
	return false
}

// isRateLimited checks if an error is a rate limit error (429).
func isRateLimited(err error) bool {
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr.StatusCode == http.StatusTooManyRequests
	}
	return false
}
