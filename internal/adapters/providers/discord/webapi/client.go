package webapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DiscordAPIClient is the HTTP client for Discord Web API
type DiscordAPIClient struct {
	httpClient *http.Client
	config     *Config
}

// NewDiscordAPIClient creates a new Discord API client
func NewDiscordAPIClient(config *Config) (*DiscordAPIClient, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &DiscordAPIClient{
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		config: config,
	}, nil
}

// DiscordErrorResponse represents an error response from Discord API
type DiscordErrorResponse struct {
	Message    string `json:"message"`
	Code       int    `json:"code"`
	StatusCode int    // HTTP status code
}

// Error implements error interface
func (e *DiscordErrorResponse) Error() string {
	return fmt.Sprintf("discord api error (code: %d): %s", e.Code, e.Message)
}

// DiscordMessageResponse represents the response from Discord API
type DiscordMessageResponse struct {
	ID        string `json:"id"`
	ChannelID string `json:"channel_id"`
}

// SendMessage sends a message to Discord API with retries
func (c *DiscordAPIClient) SendMessage(ctx context.Context, channelID string, message *DiscordAPIMessage) (*DiscordMessageResponse, error) {
	if err := message.Validate(); err != nil {
		return nil, fmt.Errorf("invalid message: %w", err)
	}

	payload, err := message.ToJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}

	// Construct the API URL
	url := fmt.Sprintf("%s/channels/%s/messages", c.config.APIBase, channelID)

	var lastErr error
	var resp *DiscordMessageResponse

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt) * c.config.RetryBackoff
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		resp, lastErr = c.sendRequest(ctx, url, payload)
		if lastErr == nil {
			return resp, nil
		}

		// Check if error is retryable
		isRetryable := c.isRetryableError(lastErr)
		if !isRetryable {
			return resp, lastErr
		}
		// If retryable, continue loop to retry
	}

	return resp, fmt.Errorf("failed after %d attempts: %w", c.config.MaxRetries+1, lastErr)
}

// SendDirectMessage sends a direct message to a user
func (c *DiscordAPIClient) SendDirectMessage(ctx context.Context, userID string, message *DiscordAPIMessage) (*DiscordMessageResponse, error) {
	// First, create or get DM channel
	dmChannel, err := c.createDMChannel(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create DM channel: %w", err)
	}

	// Then send the message to that channel
	return c.SendMessage(ctx, dmChannel.ID, message)
}

// DMChannel represents a DM channel response
type DMChannel struct {
	ID string `json:"id"`
}

// createDMChannel creates or retrieves a DM channel with a user
func (c *DiscordAPIClient) createDMChannel(ctx context.Context, userID string) (*DMChannel, error) {
	url := fmt.Sprintf("%s/users/@me/channels", c.config.APIBase)

	payload, err := json.Marshal(map[string]string{
		"recipient_id": userID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal DM request: %w", err)
	}

	var lastErr error
	var dmChannel *DMChannel

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(attempt) * c.config.RetryBackoff
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		c.setHeaders(req)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
			dmChannel = &DMChannel{}
			if err := json.Unmarshal(body, dmChannel); err != nil {
				return nil, fmt.Errorf("failed to parse DM channel response: %w", err)
			}
			return dmChannel, nil
		}

		lastErr = c.parseError(resp.StatusCode, body)
		if !c.isRetryableError(lastErr) {
			return nil, lastErr
		}
	}

	return nil, fmt.Errorf("failed to create DM channel after %d attempts: %w", c.config.MaxRetries+1, lastErr)
}

// sendRequest performs a single HTTP request
func (c *DiscordAPIClient) sendRequest(ctx context.Context, url string, payload []byte) (*DiscordMessageResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
		var msgResp DiscordMessageResponse
		if err := json.Unmarshal(body, &msgResp); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}
		return &msgResp, nil
	}

	return nil, c.parseError(resp.StatusCode, body)
}

// setHeaders sets required headers for Discord API requests
func (c *DiscordAPIClient) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", c.config.BotToken)
	req.Header.Set("User-Agent", "Hashigo/1.0")
}

// parseError parses error response from Discord API
func (c *DiscordAPIClient) parseError(statusCode int, body []byte) error {
	discordErr := &DiscordErrorResponse{}
	if err := json.Unmarshal(body, discordErr); err != nil {
		return fmt.Errorf("discord api error (status %d): %s", statusCode, string(body))
	}
	// Set StatusCode AFTER unmarshal so it doesn't get overwritten
	discordErr.StatusCode = statusCode
	return discordErr
}

// isRetryableError determines if an error should be retried
func (c *DiscordAPIClient) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Network errors are retryable
	if _, ok := err.(interface{ Temporary() bool }); ok {
		return true
	}

	// Discord API errors
	if discordErr, ok := err.(*DiscordErrorResponse); ok {
		// Rate limit errors (429) are retryable
		if discordErr.StatusCode == http.StatusTooManyRequests {
			return true
		}
		// Server errors (5xx) are retryable
		if discordErr.StatusCode >= 500 {
			return true
		}
		// Client errors (4xx) except 429 are not retryable
		return false
	}

	return false
}

// ValidateAuth validates the bot token by making a test request
func (c *DiscordAPIClient) ValidateAuth(ctx context.Context) error {
	url := fmt.Sprintf("%s/users/@me", c.config.APIBase)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create validation request: %w", err)
	}

	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to validate auth: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusOK {
		return nil
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("invalid bot token: unauthorized")
	}

	return c.parseError(resp.StatusCode, body)
}
