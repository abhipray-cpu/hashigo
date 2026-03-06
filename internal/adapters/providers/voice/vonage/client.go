package vonage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

// HTTPClient defines the interface for making HTTP requests
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client handles HTTP communication with Vonage API
type Client struct {
	config      *Config
	httpClient  HTTPClient
	rateLimiter *rate.Limiter
	authHeader  string
}

// NewClient creates a new Vonage API client with configuration validation
func NewClient(config *Config) (*Client, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	authHeader, err := config.GetAuthHeader()
	if err != nil {
		return nil, fmt.Errorf("failed to get auth header: %w", err)
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	rateLimiter := rate.NewLimiter(
		rate.Limit(config.RateLimitRequests),
		config.RateLimitBurst,
	)

	return &Client{
		config:      config,
		httpClient:  httpClient,
		rateLimiter: rateLimiter,
		authHeader:  authHeader,
	}, nil
}

// NewClientWithHTTPClient creates a new client with a custom HTTP client (for testing)
func NewClientWithHTTPClient(config *Config, httpClient HTTPClient) (*Client, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	if httpClient == nil {
		return nil, fmt.Errorf("httpClient cannot be nil")
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	authHeader, err := config.GetAuthHeader()
	if err != nil {
		return nil, fmt.Errorf("failed to get auth header: %w", err)
	}

	rateLimiter := rate.NewLimiter(
		rate.Limit(config.RateLimitRequests),
		config.RateLimitBurst,
	)

	return &Client{
		config:      config,
		httpClient:  httpClient,
		rateLimiter: rateLimiter,
		authHeader:  authHeader,
	}, nil
}

// MakeCall initiates a voice call with retry logic
func (c *Client) MakeCall(ctx context.Context, request *CallRequest) (*CallResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("call request cannot be nil")
	}

	if request.To == "" {
		return nil, fmt.Errorf("call recipient 'To' cannot be empty")
	}

	if request.From == "" {
		return nil, fmt.Errorf("call origin 'From' cannot be empty")
	}

	if len(request.NCCO.Actions) == 0 {
		return nil, fmt.Errorf("NCCO actions cannot be empty")
	}

	// Retry logic with exponential backoff
	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		// Wait for rate limiter
		if err := c.rateLimiter.Wait(ctx); err != nil {
			return nil, fmt.Errorf("rate limiter error: %w", err)
		}

		resp, err := c.makeRequest(ctx, "POST", "/v1/calls", request)
		if err != nil {
			lastErr = err
			continue
		}

		callResp, err := c.parseCallResponse(resp)
		if err != nil {
			lastErr = err
			// Check if we should retry
			if resp.StatusCode >= 500 || resp.StatusCode == 429 {
				if attempt < c.config.MaxRetries {
					// Exponential backoff: 1s, 2s, 4s, etc.
					backoff := time.Duration(1<<uint(attempt)) * time.Second
					select {
					case <-time.After(backoff):
						continue
					case <-ctx.Done():
						return nil, fmt.Errorf("context cancelled: %w", ctx.Err())
					}
				}
			}
			return nil, lastErr
		}

		return callResp, nil
	}

	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// makeRequest constructs and sends an HTTP request
func (c *Client) makeRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	url := c.config.BaseURL + path

	var bodyBytes []byte
	var err error

	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("User-Agent", "hashigo-vonage/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// parseCallResponse parses the API response into a CallResponse
func (c *Client) parseCallResponse(resp *http.Response) (*CallResponse, error) {
	defer func() {
		_ = resp.Body.Close()
	}()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for error response
	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if err := json.Unmarshal(bodyBytes, &errResp); err != nil {
			return nil, fmt.Errorf("API request failed with status %d: %s",
				resp.StatusCode, string(bodyBytes))
		}
		errResp.Code = resp.StatusCode
		return nil, &errResp
	}

	var callResp CallResponse
	if err := json.Unmarshal(bodyBytes, &callResp); err != nil {
		return nil, fmt.Errorf("failed to parse call response: %w", err)
	}

	return &callResp, nil
}

// GetCallStatus retrieves the status of a call by UUID
func (c *Client) GetCallStatus(ctx context.Context, uuid string) (*CallResponse, error) {
	if uuid == "" {
		return nil, fmt.Errorf("call UUID cannot be empty")
	}

	path := fmt.Sprintf("/v1/calls/%s", uuid)
	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	return c.parseCallResponse(resp)
}

// CancelCall cancels an in-progress call
func (c *Client) CancelCall(ctx context.Context, uuid string) error {
	if uuid == "" {
		return fmt.Errorf("call UUID cannot be empty")
	}

	path := fmt.Sprintf("/v1/calls/%s", uuid)
	resp, err := c.makeRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		var errResp ErrorResponse
		if err := json.Unmarshal(bodyBytes, &errResp); err != nil {
			return fmt.Errorf("failed to cancel call, status %d", resp.StatusCode)
		}
		errResp.Code = resp.StatusCode
		return &errResp
	}

	return nil
}
