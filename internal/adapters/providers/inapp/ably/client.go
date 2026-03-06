package ably

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is an Ably REST API client.
type Client struct {
	config     *Config
	httpClient *http.Client
	baseURL    string
	authHeader string
}

// NewClient creates a new Ably REST API client.
func NewClient(config *Config) (*Client, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid ably config: %w", err)
	}

	protocol := "http"
	if config.Secure {
		protocol = "https"
	}

	var baseURL string
	if config.BaseURL != "" {
		baseURL = config.BaseURL
	} else {
		baseURL = fmt.Sprintf("%s://rest.ably.io", protocol)
		if config.Environment != "" && config.Environment != "production" {
			baseURL = fmt.Sprintf("%s://%s-rest.ably.io", protocol, config.Environment)
		}
	}

	// Create Basic Auth header
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte(config.APIKey))

	return &Client{
		config:     config,
		httpClient: &http.Client{Timeout: config.Timeout},
		baseURL:    baseURL,
		authHeader: authHeader,
	}, nil
}

// PublishMessage publishes a message to a channel.
func (c *Client) PublishMessage(ctx context.Context, channel string, message *Message) error {
	return c.PublishMessages(ctx, channel, []*Message{message})
}

// PublishMessages publishes multiple messages to a channel.
func (c *Client) PublishMessages(ctx context.Context, channel string, messages []*Message) error {
	if len(messages) == 0 {
		return fmt.Errorf("no messages to publish")
	}

	if channel == "" {
		return fmt.Errorf("channel name is required")
	}

	// Prepare request body
	bodyBytes, err := json.Marshal(messages)
	if err != nil {
		return fmt.Errorf("failed to marshal messages: %w", err)
	}

	// Build URL
	path := fmt.Sprintf("/channels/%s/messages", sanitizeChannelName(channel))
	url := c.baseURL + path

	// Execute request with retries
	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.config.RetryDelay):
			}
		}

		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", c.authHeader)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			continue
		}

		defer func() {
			_ = resp.Body.Close()
		}()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}

		bodyBytes, _ := io.ReadAll(resp.Body)
		lastErr = fmt.Errorf("ably API error: status=%d, body=%s", resp.StatusCode, string(bodyBytes))

		// Don't retry on client errors (4xx)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return lastErr
		}
	}

	return lastErr
}

// GetChannelStatus gets the status of a channel.
func (c *Client) GetChannelStatus(ctx context.Context, channel string) error {
	if channel == "" {
		return fmt.Errorf("channel name is required")
	}

	path := fmt.Sprintf("/channels/%s", sanitizeChannelName(channel))
	url := c.baseURL + path

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", c.authHeader)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("ably API error: status=%d, body=%s", resp.StatusCode, string(bodyBytes))
}

// Close closes the client and releases resources.
func (c *Client) Close() error {
	c.httpClient.CloseIdleConnections()
	return nil
}

// sanitizeChannelName sanitizes channel name for URL path.
func sanitizeChannelName(channel string) string {
	// Replace spaces and special characters
	channel = strings.ReplaceAll(channel, " ", "-")
	channel = strings.ToLower(channel)
	return channel
}
