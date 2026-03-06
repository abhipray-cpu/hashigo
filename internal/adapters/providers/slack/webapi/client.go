package webapi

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

const (
	postMessageEndpoint = "/chat.postMessage"
	testEndpoint        = "/auth.test"
)

// Client handles communication with Slack Web API.
type Client struct {
	config     *Config
	httpClient *http.Client
	botToken   string
}

// NewClient creates a new Slack API client.
func NewClient(config *Config) (*Client, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &Client{
		config:   config,
		botToken: config.BotToken,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}, nil
}

// SendMessage sends a message to Slack using the Web API.
func (c *Client) SendMessage(ctx context.Context, message *SlackAPIMessage) (*APIResponse, error) {
	if err := message.Validate(); err != nil {
		return nil, fmt.Errorf("invalid message: %w", err)
	}

	payload, err := message.ToJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize message: %w", err)
	}

	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := c.config.RetryBackoff * time.Duration(1<<uint(attempt-1))
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		resp, err := c.doRequest(ctx, postMessageEndpoint, payload)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		// Don't retry on client errors (4xx)
		if isClientError(err) {
			return resp, lastErr
		}

		// Handle rate limiting
		if isRateLimited(err) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(c.config.RateLimitWait):
			}
		}
	}

	return nil, fmt.Errorf("failed after %d retries: %w", c.config.MaxRetries, lastErr)
}

// TestAuth tests the Slack bot token.
func (c *Client) TestAuth(ctx context.Context) (*APIResponse, error) {
	resp, err := c.doRequest(ctx, testEndpoint, []byte{})
	if err != nil {
		return nil, fmt.Errorf("auth test failed: %w", err)
	}

	if !resp.OK {
		return nil, fmt.Errorf("auth test failed: %s", resp.Error)
	}

	return resp, nil
}

// doRequest performs the actual HTTP request.
func (c *Client) doRequest(ctx context.Context, endpoint string, payload []byte) (*APIResponse, error) {
	url := c.config.APIBase + endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.botToken))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, domain.NewProviderError("slack-webapi", "http_request", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	// Read response body
	body, _ := io.ReadAll(resp.Body)

	// Parse JSON response
	var apiResp APIResponse
	if err := parseJSON(body, &apiResp); err != nil {
		// Always return a non-nil APIResponse, even if empty, to avoid nil dereference in tests/callers
		return &apiResp, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return &apiResp, &HTTPError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			SlackError: apiResp.Error,
		}
	}

	// Check Slack API error
	if !apiResp.OK && apiResp.Error != "" {
		apiResp.OK = false // ensure explicitly set
		return &apiResp, &SlackAPIError{
			ErrorCode: apiResp.Error,
		}
	}

	return &apiResp, nil
}

// Close closes the client and releases resources.
func (c *Client) Close() error {
	if c.httpClient != nil {
		c.httpClient.CloseIdleConnections()
	}
	return nil
}

// HTTPError represents an HTTP error response.
type HTTPError struct {
	StatusCode int
	Status     string
	SlackError string
}

// Error returns the error message.
func (e *HTTPError) Error() string {
	return fmt.Sprintf("slack api error: %s (status: %d, slack error: %s)", e.Status, e.StatusCode, e.SlackError)
}

// IsClientError returns true if the error is a 4xx client error.
func (e *HTTPError) IsClientError() bool {
	return e.StatusCode >= 400 && e.StatusCode < 500
}

// SlackAPIError represents a Slack API error.
type SlackAPIError struct {
	ErrorCode string
}

// Error returns the error message.
func (e *SlackAPIError) Error() string {
	return fmt.Sprintf("slack api error: %s", e.ErrorCode)
}

// isClientError checks if an error is a client error (4xx) or Slack API error that shouldn't be retried.
func isClientError(err error) bool {
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr.IsClientError()
	}
	// Slack API errors (like channel_not_found, invalid_auth, etc.) should not be retried
	if _, ok := err.(*SlackAPIError); ok {
		return true
	}
	return false
}

// isRateLimited checks if an error is a rate limit error.
func isRateLimited(err error) bool {
	if slackErr, ok := err.(*SlackAPIError); ok {
		return slackErr.ErrorCode == "rate_limited"
	}
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr.StatusCode == http.StatusTooManyRequests
	}
	return false
}

// parseJSON parses JSON response.
func parseJSON(data []byte, v interface{}) error {
	if len(data) == 0 {
		return fmt.Errorf("empty response")
	}

	return json.Unmarshal(data, v)
}
