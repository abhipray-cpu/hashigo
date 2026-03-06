package webapi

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

const (
	// DefaultBaseURL is the default Teams Bot API endpoint
	DefaultBaseURL = "https://smba.trafficmanager.net"

	// Cloud-specific URLs
	GCCBaseURL     = "https://smba.infra.gcc.teams.microsoft.com"
	GCCHighBaseURL = "https://smba.infra.gov.teams.microsoft.us"
	DoDBaseURL     = "https://smba.infra.dod.teams.microsoft.us"

	// API endpoints
	conversationsEndpoint = "/v3/conversations"
	activitiesEndpoint    = "/activities"
)

// TeamsAPIClient handles communication with the Microsoft Teams Bot API
type TeamsAPIClient struct {
	botToken   string
	httpClient *http.Client
	baseURL    string
	maxRetries int

	// Metrics
	totalRequests      atomic.Int64
	successfulRequests atomic.Int64
	failedRequests     atomic.Int64
}

// NewTeamsAPIClient creates a new Teams API client
func NewTeamsAPIClient(botToken string, options ...ClientOption) *TeamsAPIClient {
	client := &TeamsAPIClient{
		botToken:   botToken,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    DefaultBaseURL,
		maxRetries: 3,
	}

	for _, opt := range options {
		opt(client)
	}

	return client
}

// ClientOption is a functional option for configuring the client
type ClientOption func(*TeamsAPIClient)

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *TeamsAPIClient) {
		c.httpClient = httpClient
	}
}

// WithBaseURL sets a custom base URL (for testing or different clouds)
func WithBaseURL(baseURL string) ClientOption {
	return func(c *TeamsAPIClient) {
		c.baseURL = baseURL
	}
}

// WithMaxRetries sets the maximum number of retry attempts
func WithMaxRetries(maxRetries int) ClientOption {
	return func(c *TeamsAPIClient) {
		c.maxRetries = maxRetries
	}
}

// SendMessage sends a message to a conversation
func (c *TeamsAPIClient) SendMessage(ctx context.Context, message *Message) (*MessageResponse, error) {
	c.totalRequests.Add(1)

	url := c.baseURL + conversationsEndpoint + activitiesEndpoint

	resp, err := c.doRequestWithRetry(ctx, http.MethodPost, url, message)
	if err != nil {
		c.failedRequests.Add(1)
		return nil, err
	}

	c.successfulRequests.Add(1)
	return resp, nil
}

// SendDirectMessage sends a direct message to a user
func (c *TeamsAPIClient) SendDirectMessage(ctx context.Context, userAADID string, message *Message) (*MessageResponse, error) {
	c.totalRequests.Add(1)

	// First, create or get the conversation
	conversationParams := map[string]interface{}{
		"bot": map[string]string{
			"id": c.botToken,
		},
		"members": []map[string]string{
			{
				"id": userAADID,
			},
		},
		"channelData": map[string]interface{}{
			"tenant": map[string]string{
				"id": "default",
			},
		},
	}

	createConvURL := c.baseURL + conversationsEndpoint

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, createConvURL, nil)
	if err != nil {
		c.failedRequests.Add(1)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	body, err := json.Marshal(conversationParams)
	if err != nil {
		c.failedRequests.Add(1)
		return nil, fmt.Errorf("failed to marshal conversation params: %w", err)
	}

	req.Body = io.NopCloser(bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.botToken)

	httpResp, err := c.httpClient.Do(req)
	if err != nil {
		c.failedRequests.Add(1)
		return nil, fmt.Errorf("failed to create conversation: %w", err)
	}
	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode != http.StatusCreated {
		c.failedRequests.Add(1)
		bodyBytes, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("failed to create conversation: status %d: %s", httpResp.StatusCode, string(bodyBytes))
	}

	var convResp struct {
		ID         string `json:"id"`
		ServiceURL string `json:"serviceUrl"`
	}

	if err := json.NewDecoder(httpResp.Body).Decode(&convResp); err != nil {
		c.failedRequests.Add(1)
		return nil, fmt.Errorf("failed to decode conversation response: %w", err)
	}

	// Now send the message to the conversation
	messageURL := c.baseURL + conversationsEndpoint + "/" + convResp.ID + activitiesEndpoint

	resp, err := c.doRequestWithRetry(ctx, http.MethodPost, messageURL, message)
	if err != nil {
		c.failedRequests.Add(1)
		return nil, err
	}

	c.successfulRequests.Add(1)
	return resp, nil
}

// SendChannelMessage sends a message to a specific channel
func (c *TeamsAPIClient) SendChannelMessage(ctx context.Context, channelID string, message *Message) (*MessageResponse, error) {
	c.totalRequests.Add(1)

	url := c.baseURL + conversationsEndpoint + "/" + channelID + activitiesEndpoint

	resp, err := c.doRequestWithRetry(ctx, http.MethodPost, url, message)
	if err != nil {
		c.failedRequests.Add(1)
		return nil, err
	}

	c.successfulRequests.Add(1)
	return resp, nil
}

// UpdateMessage updates an existing message
func (c *TeamsAPIClient) UpdateMessage(ctx context.Context, conversationID, activityID string, message *Message) error {
	c.totalRequests.Add(1)

	url := c.baseURL + conversationsEndpoint + "/" + conversationID + activitiesEndpoint + "/" + activityID

	_, err := c.doRequestWithRetry(ctx, http.MethodPut, url, message)
	if err != nil {
		c.failedRequests.Add(1)
		return err
	}

	c.successfulRequests.Add(1)
	return nil
}

// DeleteMessage deletes a message
func (c *TeamsAPIClient) DeleteMessage(ctx context.Context, conversationID, activityID string) error {
	c.totalRequests.Add(1)

	url := c.baseURL + conversationsEndpoint + "/" + conversationID + activitiesEndpoint + "/" + activityID

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		c.failedRequests.Add(1)
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.botToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.failedRequests.Add(1)
		return fmt.Errorf("failed to delete message: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		c.failedRequests.Add(1)
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete message: status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	c.successfulRequests.Add(1)
	return nil
}

// HealthCheck verifies the API is accessible
func (c *TeamsAPIClient) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("service unavailable: status %d", resp.StatusCode)
	}

	return nil
}

// GetMetrics returns client metrics
func (c *TeamsAPIClient) GetMetrics() *ClientMetrics {
	return &ClientMetrics{
		TotalRequests:      c.totalRequests.Load(),
		SuccessfulRequests: c.successfulRequests.Load(),
		FailedRequests:     c.failedRequests.Load(),
	}
}

// doRequestWithRetry performs an HTTP request with retry logic
func (c *TeamsAPIClient) doRequestWithRetry(ctx context.Context, method, url string, payload interface{}) (*MessageResponse, error) {
	var lastErr error

	for attempt := 0; attempt < c.maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt) * time.Second
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, url, nil)
		if err != nil {
			lastErr = fmt.Errorf("failed to create request: %w", err)
			continue
		}

		if payload != nil {
			body, err := json.Marshal(payload)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal payload: %w", err)
			}
			req.Body = io.NopCloser(bytes.NewReader(body))
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.botToken)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			continue
		}

		bodyBytes, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		// Success
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var msgResp MessageResponse
			if len(bodyBytes) > 0 {
				if err := json.Unmarshal(bodyBytes, &msgResp); err != nil {
					return nil, fmt.Errorf("failed to decode response: %w", err)
				}
			}
			return &msgResp, nil
		}

		// Parse error
		lastErr = c.parseError(resp.StatusCode, bodyBytes)

		// Check if retryable
		if !c.isRetryableError(lastErr) {
			return nil, lastErr
		}

		// Handle rate limiting with Retry-After header
		if resp.StatusCode == http.StatusTooManyRequests {
			if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
				if seconds, err := strconv.Atoi(retryAfter); err == nil {
					select {
					case <-time.After(time.Duration(seconds) * time.Second):
					case <-ctx.Done():
						return nil, ctx.Err()
					}
				}
			}
		}

		// If retryable, continue loop to retry
	}

	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// parseError parses API error responses
func (c *TeamsAPIClient) parseError(statusCode int, body []byte) error {
	teamsErr := &TeamsErrorResponse{}
	if err := json.Unmarshal(body, teamsErr); err != nil {
		return fmt.Errorf("teams api error (status %d): %s", statusCode, string(body))
	}

	// Set StatusCode AFTER unmarshal so it doesn't get overwritten
	teamsErr.StatusCode = statusCode
	return teamsErr
}

// isRetryableError determines if an error should trigger a retry
func (c *TeamsAPIClient) isRetryableError(err error) bool {
	if teamsErr, ok := err.(*TeamsErrorResponse); ok {
		// Retry on rate limits and server errors
		return teamsErr.StatusCode == http.StatusTooManyRequests ||
			(teamsErr.StatusCode >= 500 && teamsErr.StatusCode < 600)
	}
	return false
}
