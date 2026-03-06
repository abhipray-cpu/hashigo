package twilio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Client is a race-safe HTTP client wrapper for Twilio API.
type Client struct {
	accountSID string
	authToken  string
	baseURL    string

	httpClient *http.Client

	// Rate limiting (race-safe)
	semaphore chan struct{}
	mu        sync.RWMutex
	lastCall  time.Time
	minDelay  time.Duration
}

// NewClient creates a new Twilio API client.
func NewClient(config *Config) *Client {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s", config.AccountSID)
	}
	return &Client{
		accountSID: config.AccountSID,
		authToken:  config.AuthToken,
		baseURL:    baseURL,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		semaphore: make(chan struct{}, config.MaxConcurrent),
		minDelay:  time.Second / time.Duration(config.RequestsPerSecond),
	}
}

// SendMessage sends an SMS message via Twilio API (race-safe).
func (c *Client) SendMessage(ctx context.Context, req *MessageRequest) (*MessageResponse, error) {
	// Acquire semaphore (concurrency limiting)
	select {
	case c.semaphore <- struct{}{}:
		defer func() { <-c.semaphore }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Enforce minimum delay between requests (race-safe rate limiting)
	c.mu.Lock()
	elapsed := time.Since(c.lastCall)
	if elapsed < c.minDelay {
		time.Sleep(c.minDelay - elapsed)
	}
	c.lastCall = time.Now()
	c.mu.Unlock()

	// Build form data
	data := url.Values{}
	data.Set("To", req.To)
	data.Set("Body", req.Body)

	if req.From != "" {
		data.Set("From", req.From)
	}
	if req.MessagingServiceSid != "" {
		data.Set("MessagingServiceSid", req.MessagingServiceSid)
	}
	if req.StatusCallback != "" {
		data.Set("StatusCallback", req.StatusCallback)
	}
	if req.ValidityPeriod > 0 {
		data.Set("ValidityPeriod", fmt.Sprintf("%d", req.ValidityPeriod))
	}
	if len(req.MediaUrl) > 0 {
		for _, mediaURL := range req.MediaUrl {
			data.Add("MediaUrl", mediaURL)
		}
	}

	// Create HTTP request
	endpoint := c.baseURL + "/Messages.json"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.SetBasicAuth(c.accountSID, c.authToken)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle error responses
	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
		}
		errResp.Status = resp.StatusCode
		return nil, &errResp
	}

	// Parse success response
	var msgResp MessageResponse
	if err := json.Unmarshal(body, &msgResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &msgResp, nil
}

// GetMessageStatus retrieves the status of a sent message (race-safe).
func (c *Client) GetMessageStatus(ctx context.Context, messageSID string) (*MessageResponse, error) {
	// Acquire semaphore
	select {
	case c.semaphore <- struct{}{}:
		defer func() { <-c.semaphore }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Enforce rate limiting
	c.mu.Lock()
	elapsed := time.Since(c.lastCall)
	if elapsed < c.minDelay {
		time.Sleep(c.minDelay - elapsed)
	}
	c.lastCall = time.Now()
	c.mu.Unlock()

	endpoint := fmt.Sprintf("%s/Messages/%s.json", c.baseURL, messageSID)
	httpReq, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.SetBasicAuth(c.accountSID, c.authToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
		}
		errResp.Status = resp.StatusCode
		return nil, &errResp
	}

	var msgResp MessageResponse
	if err := json.Unmarshal(body, &msgResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &msgResp, nil
}
