package twilio

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

// HTTPClient is the interface for making HTTP requests
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client manages HTTP communication with Twilio API
type Client struct {
	config      *Config
	httpClient  HTTPClient
	rateLimiter *rate.Limiter
	authHeader  string
}

// NewClient creates a new Twilio API client
func NewClient(config *Config) (*Client, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	// Create rate limiter
	limiter := rate.NewLimiter(
		rate.Limit(config.RateLimitRequests),
		config.RateLimitBurst,
	)

	// Create basic auth header
	auth := base64.StdEncoding.EncodeToString(
		[]byte(config.AccountSID + ":" + config.AuthToken),
	)

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		rateLimiter: limiter,
		authHeader:  "Basic " + auth,
	}, nil
}

// NewClientWithHTTPClient creates a client with a custom HTTP client
func NewClientWithHTTPClient(config *Config, httpClient HTTPClient) (*Client, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.SetDefaults()

	limiter := rate.NewLimiter(
		rate.Limit(config.RateLimitRequests),
		config.RateLimitBurst,
	)

	auth := base64.StdEncoding.EncodeToString(
		[]byte(config.AccountSID + ":" + config.AuthToken),
	)

	return &Client{
		config:      config,
		httpClient:  httpClient,
		rateLimiter: limiter,
		authHeader:  "Basic " + auth,
	}, nil
}

// MakeCall initiates a voice call via Twilio API
func (c *Client) MakeCall(ctx context.Context, req *CallRequest) (*CallResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("call request cannot be nil")
	}

	// Validate request
	if req.To == "" {
		return nil, fmt.Errorf("'To' phone number is required")
	}
	if req.From == "" {
		return nil, fmt.Errorf("'From' phone number is required")
	}
	if req.Twiml == "" {
		return nil, fmt.Errorf("'Twiml' content is required")
	}

	// Apply rate limiting
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limit wait failed: %w", err)
	}

	// Build API URL
	apiURL := fmt.Sprintf("%s/Accounts/%s/Calls.json",
		c.config.BaseURL,
		c.config.AccountSID,
	)

	// Prepare form data
	formData := url.Values{}
	formData.Set("To", req.To)
	formData.Set("From", req.From)
	formData.Set("Twiml", req.Twiml)

	if req.StatusCallback != "" {
		formData.Set("StatusCallback", req.StatusCallback)
	}
	if req.StatusCallbackMethod != "" {
		formData.Set("StatusCallbackMethod", req.StatusCallbackMethod)
	}

	// Make request with retries
	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt) * time.Second
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		resp, err := c.makeRequest(ctx, "POST", apiURL, formData)
		if err != nil {
			lastErr = err
			continue
		}

		// Check if we should retry based on status code
		if c.shouldRetry(resp) {
			lastErr = fmt.Errorf("request failed with status %d", resp.StatusCode)
			continue
		}

		// Parse response
		return c.parseCallResponse(resp)
	}

	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// makeRequest performs the actual HTTP request
func (c *Client) makeRequest(ctx context.Context, method, url string, formData url.Values) (*http.Response, error) {
	body := strings.NewReader(formData.Encode())

	httpReq, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Authorization", c.authHeader)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpReq.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// shouldRetry determines if a request should be retried based on status code
func (c *Client) shouldRetry(resp *http.Response) bool {
	// Retry on rate limit and server errors
	return resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode >= http.StatusInternalServerError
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
		return nil, &errResp
	}

	// Parse success response
	var callResp CallResponse
	if err := json.Unmarshal(bodyBytes, &callResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &callResp, nil
}

// GetCallStatus retrieves the current status of a call
func (c *Client) GetCallStatus(ctx context.Context, callSid string) (*CallResponse, error) {
	if callSid == "" {
		return nil, fmt.Errorf("call SID cannot be empty")
	}

	// Apply rate limiting
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limit wait failed: %w", err)
	}

	// Build API URL
	apiURL := fmt.Sprintf("%s/Accounts/%s/Calls/%s.json",
		c.config.BaseURL,
		c.config.AccountSID,
		callSid,
	)

	// Make request
	resp, err := c.makeRequest(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	return c.parseCallResponse(resp)
}

// CancelCall cancels an in-progress call
func (c *Client) CancelCall(ctx context.Context, callSid string) (*CallResponse, error) {
	if callSid == "" {
		return nil, fmt.Errorf("call SID cannot be empty")
	}

	// Apply rate limiting
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limit wait failed: %w", err)
	}

	// Build API URL
	apiURL := fmt.Sprintf("%s/Accounts/%s/Calls/%s.json",
		c.config.BaseURL,
		c.config.AccountSID,
		callSid,
	)

	// Prepare form data to cancel the call
	formData := url.Values{}
	formData.Set("Status", "canceled")

	// Make request
	resp, err := c.makeRequest(ctx, "POST", apiURL, formData)
	if err != nil {
		return nil, err
	}

	return c.parseCallResponse(resp)
}
