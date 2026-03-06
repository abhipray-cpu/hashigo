package nexmo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Client is a race-safe HTTP client wrapper for Nexmo API.
type Client struct {
	apiKey    string
	apiSecret string
	baseURL   string

	httpClient *http.Client

	semaphore chan struct{}
	mu        sync.RWMutex
	lastCall  time.Time
	minDelay  time.Duration
}

// NewClient creates a new Nexmo API client.
func NewClient(config *Config) *Client {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "https://rest.nexmo.com"
	}
	return &Client{
		apiKey:    config.APIKey,
		apiSecret: config.APISecret,
		baseURL:   baseURL,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		semaphore: make(chan struct{}, config.MaxConcurrent),
		minDelay:  time.Second / time.Duration(config.RequestsPerSecond),
	}
}

// SendMessage sends an SMS message via Nexmo API (race-safe).
func (c *Client) SendMessage(ctx context.Context, req *MessageRequest) (*MessageResponse, error) {
	select {
	case c.semaphore <- struct{}{}:
		defer func() { <-c.semaphore }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	c.mu.Lock()
	elapsed := time.Since(c.lastCall)
	if elapsed < c.minDelay {
		time.Sleep(c.minDelay - elapsed)
	}
	c.lastCall = time.Now()
	c.mu.Unlock()

	req.APIKey = c.apiKey
	req.APISecret = c.apiSecret

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	endpoint := c.baseURL + "/sms/json"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(string(reqBody)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var msgResp MessageResponse
	if err := json.Unmarshal(body, &msgResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(msgResp.Messages) > 0 && !msgResp.Messages[0].IsSuccess() {
		errResp := &ErrorResponse{
			Status:    msgResp.Messages[0].Status,
			ErrorText: msgResp.Messages[0].ErrorText,
		}
		return nil, errResp
	}

	return &msgResp, nil
}

// GetMessageStatus retrieves the status of a sent message (race-safe).
func (c *Client) GetMessageStatus(ctx context.Context, messageID string) error {
	return fmt.Errorf("nexmo: status lookup not supported, use webhooks for delivery receipts")
}
