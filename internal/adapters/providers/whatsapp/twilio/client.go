package twilio

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// TwilioWhatsAppClient handles communication with Twilio WhatsApp API
type TwilioWhatsAppClient struct {
	config     *Config
	httpClient *http.Client

	// Metrics
	totalMessages     atomic.Int64
	sentMessages      atomic.Int64
	deliveredMessages atomic.Int64
	failedMessages    atomic.Int64
}

// NewTwilioWhatsAppClient creates a new Twilio WhatsApp client
func NewTwilioWhatsAppClient(config *Config) *TwilioWhatsAppClient {
	return &TwilioWhatsAppClient{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// SendMessage sends a WhatsApp message via Twilio
func (c *TwilioWhatsAppClient) SendMessage(ctx context.Context, msg *WhatsAppMessage) (*WhatsAppResponse, error) {
	// Validate message
	if err := msg.Validate(); err != nil {
		c.failedMessages.Add(1)
		return nil, fmt.Errorf("invalid message: %w", err)
	}

	c.totalMessages.Add(1)

	// Build API URL
	apiURL := fmt.Sprintf("%s/Accounts/%s/Messages.json", c.config.BaseURL, c.config.AccountSID)

	// Build form data
	formData := url.Values{}
	formData.Set("From", msg.From)
	formData.Set("To", msg.To)

	if msg.Body != "" {
		formData.Set("Body", msg.Body)
	}

	if msg.ContentSid != "" {
		formData.Set("ContentSid", msg.ContentSid)
	}

	if len(msg.ContentVariables) > 0 {
		// Convert map to JSON string
		varsJSON, err := json.Marshal(msg.ContentVariables)
		if err != nil {
			c.failedMessages.Add(1)
			return nil, fmt.Errorf("failed to marshal content variables: %w", err)
		}
		formData.Set("ContentVariables", string(varsJSON))
	}

	if len(msg.MediaURL) > 0 {
		for _, mediaURL := range msg.MediaURL {
			formData.Add("MediaUrl", mediaURL)
		}
	}

	if msg.StatusCallback != "" {
		formData.Set("StatusCallback", msg.StatusCallback)
	}

	if msg.MessagingServiceSid != "" {
		formData.Set("MessagingServiceSid", msg.MessagingServiceSid)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, strings.NewReader(formData.Encode()))
	if err != nil {
		c.failedMessages.Add(1)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Set Basic Auth
	auth := base64.StdEncoding.EncodeToString([]byte(c.config.AccountSID + ":" + c.config.AuthToken))
	req.Header.Set("Authorization", "Basic "+auth)

	// Send request with retry logic
	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		c.failedMessages.Add(1)
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.failedMessages.Add(1)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle error responses
	if resp.StatusCode >= 400 {
		var twilioErr TwilioError
		if err := json.Unmarshal(body, &twilioErr); err != nil {
			c.failedMessages.Add(1)
			return nil, fmt.Errorf("failed to parse error response (status %d): %s", resp.StatusCode, string(body))
		}
		c.failedMessages.Add(1)
		return nil, &twilioErr
	}

	// Parse success response
	var whatsappResp WhatsAppResponse
	if err := json.Unmarshal(body, &whatsappResp); err != nil {
		c.failedMessages.Add(1)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	c.sentMessages.Add(1)
	return &whatsappResp, nil
}

// SendTemplate sends a template message via Twilio
func (c *TwilioWhatsAppClient) SendTemplate(ctx context.Context, to string, templateSid string, vars map[string]string) (*WhatsAppResponse, error) {
	msg := &WhatsAppMessage{
		From:             c.config.From,
		To:               to,
		ContentSid:       templateSid,
		ContentVariables: vars,
	}

	if c.config.StatusCallbackURL != "" {
		msg.StatusCallback = c.config.StatusCallbackURL
	}

	if c.config.MessagingServiceSid != "" {
		msg.MessagingServiceSid = c.config.MessagingServiceSid
	}

	return c.SendMessage(ctx, msg)
}

// HealthCheck verifies the Twilio account is accessible
func (c *TwilioWhatsAppClient) HealthCheck(ctx context.Context) error {
	// Build API URL to get account info
	apiURL := fmt.Sprintf("%s/Accounts/%s.json", c.config.BaseURL, c.config.AccountSID)

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set Basic Auth
	auth := base64.StdEncoding.EncodeToString([]byte(c.config.AccountSID + ":" + c.config.AuthToken))
	req.Header.Set("Authorization", "Basic "+auth)

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("health check failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetMetrics returns current metrics
func (c *TwilioWhatsAppClient) GetMetrics() WhatsAppMetrics {
	return WhatsAppMetrics{
		TotalMessages:     c.totalMessages.Load(),
		SentMessages:      c.sentMessages.Load(),
		DeliveredMessages: c.deliveredMessages.Load(),
		FailedMessages:    c.failedMessages.Load(),
	}
}

// doRequestWithRetry performs HTTP request with retry logic
func (c *TwilioWhatsAppClient) doRequestWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Calculate backoff duration
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}

			// Wait with context cancellation support
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		// Clone request for retry
		// Note: For POST requests with form data, we're using strings.NewReader
		// which allows the body to be re-read on retries
		reqClone := req.Clone(ctx)

		// Send request
		resp, err := c.httpClient.Do(reqClone)
		if err != nil {
			lastErr = err
			continue // Retry on network errors
		}

		// Check status code
		statusCode := resp.StatusCode

		// Success (2xx)
		if statusCode >= 200 && statusCode < 300 {
			return resp, nil
		}

		// Read body for error handling
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		// Don't retry client errors (4xx) except 429 (rate limiting)
		if statusCode >= 400 && statusCode < 500 && statusCode != 429 {
			// Recreate response with body
			resp.Body = io.NopCloser(strings.NewReader(string(body)))
			return resp, nil
		}

		// Handle rate limiting (429)
		if statusCode == 429 {
			retryAfter := getRetryAfter(resp)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(retryAfter):
			}
			continue
		}

		// Retry server errors (5xx)
		lastErr = fmt.Errorf("server error: %d - %s", statusCode, string(body))
	}

	if lastErr != nil {
		return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
	}

	return nil, fmt.Errorf("max retries exceeded")
}

// getRetryAfter extracts retry-after duration from response
func getRetryAfter(resp *http.Response) time.Duration {
	retryAfterHeader := resp.Header.Get("Retry-After")
	if retryAfterHeader == "" {
		return time.Second // Default to 1 second
	}

	// Try to parse as seconds
	if seconds, err := strconv.Atoi(retryAfterHeader); err == nil {
		return time.Duration(seconds) * time.Second
	}

	// Try to parse as HTTP date
	if retryTime, err := http.ParseTime(retryAfterHeader); err == nil {
		duration := time.Until(retryTime)
		if duration > 0 {
			return duration
		}
	}

	return time.Second // Default to 1 second
}
