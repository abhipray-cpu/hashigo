package signed

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

// SignedWebhookClient handles HTTP requests to signed webhook endpoints
type SignedWebhookClient struct {
	config     *Config
	httpClient *http.Client
	maxRetries int

	// Metrics
	totalRequests      atomic.Int64
	successfulRequests atomic.Int64
	failedRequests     atomic.Int64
	totalResponseTime  atomic.Int64
}

// ClientOption is a functional option for configuring the webhook client
type ClientOption func(*SignedWebhookClient)

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(client *http.Client) ClientOption {
	return func(wc *SignedWebhookClient) {
		wc.httpClient = client
	}
}

// NewSignedWebhookClient creates a new signed webhook client with the given configuration
func NewSignedWebhookClient(config *Config, opts ...ClientOption) *SignedWebhookClient {
	config.SetDefaults()

	client := &SignedWebhookClient{
		config:     config,
		maxRetries: config.MaxRetries,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}

	for _, opt := range opts {
		opt(client)
	}

	return client
}

// SendWebhook sends a webhook payload to the configured endpoint with HMAC signature
func (wc *SignedWebhookClient) SendWebhook(ctx context.Context, payload *WebhookPayload) (*WebhookResponse, error) {
	if err := payload.Validate(); err != nil {
		return nil, fmt.Errorf("invalid payload: %w", err)
	}

	// Set timestamp if not already set
	if payload.Timestamp.IsZero() {
		payload.Timestamp = time.Now()
	}

	jsonData, err := payload.ToJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize payload: %w", err)
	}

	return wc.doRequestWithRetry(ctx, jsonData)
}

// doRequestWithRetry performs the HTTP request with retry logic
func (wc *SignedWebhookClient) doRequestWithRetry(ctx context.Context, jsonData []byte) (*WebhookResponse, error) {
	var lastResp *WebhookResponse
	var lastErr error

	startTime := time.Now()

	for attempt := 0; attempt <= wc.maxRetries; attempt++ {
		if attempt > 0 {
			// Calculate backoff delay
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}

			select {
			case <-ctx.Done():
				return lastResp, ctx.Err()
			case <-time.After(backoff):
			}
		}

		resp, err := wc.doRequest(ctx, jsonData)
		lastResp = resp
		lastErr = err

		// Update metrics
		wc.totalRequests.Add(1)
		responseTime := time.Since(startTime).Milliseconds()
		wc.totalResponseTime.Add(responseTime)

		if err != nil {
			// Check if error is retryable
			if !wc.isRetryable(resp, err) {
				wc.failedRequests.Add(1)
				return resp, err
			}
			continue
		}

		// Success
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			wc.successfulRequests.Add(1)
			return resp, nil
		}

		// Handle rate limiting with Retry-After header
		if resp.StatusCode == http.StatusTooManyRequests {
			if retryAfter := wc.getRetryAfter(resp); retryAfter > 0 {
				select {
				case <-ctx.Done():
					return resp, ctx.Err()
				case <-time.After(retryAfter):
				}
				continue
			}
		}

		// Check if status code is retryable
		if !wc.isRetryable(resp, nil) {
			wc.failedRequests.Add(1)
			return resp, fmt.Errorf("webhook request failed with status %d", resp.StatusCode)
		}
	}

	wc.failedRequests.Add(1)
	if lastErr != nil {
		return lastResp, fmt.Errorf("webhook request failed after %d retries: %w", wc.maxRetries, lastErr)
	}

	return lastResp, fmt.Errorf("webhook request failed after %d retries with status %d", wc.maxRetries, lastResp.StatusCode)
}

// doRequest performs a single HTTP request with HMAC signature
func (wc *SignedWebhookClient) doRequest(ctx context.Context, jsonData []byte) (*WebhookResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, wc.config.WebhookURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Generate timestamp
	timestamp := time.Now().Format(time.RFC3339)

	// Compute HMAC signature
	signature := wc.ComputeSignature(jsonData, timestamp)

	// Set signature and timestamp headers
	req.Header.Set(wc.config.SignatureHeader, signature)
	req.Header.Set(wc.config.TimestampHeader, timestamp)

	// Set custom headers
	for key, value := range wc.config.Headers {
		req.Header.Set(key, value)
	}

	resp, err := wc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &WebhookResponse{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
		}, fmt.Errorf("failed to read response body: %w", err)
	}

	return &WebhookResponse{
		StatusCode: resp.StatusCode,
		Body:       body,
		Headers:    resp.Header,
	}, nil
}

// ComputeSignature generates an HMAC signature for the payload
func (wc *SignedWebhookClient) ComputeSignature(payload []byte, timestamp string) string {
	// Create signed data: timestamp.payload
	signedData := timestamp + "." + string(payload)

	var h hash.Hash
	switch wc.config.SignatureAlgo {
	case "sha512":
		h = hmac.New(sha512.New, []byte(wc.config.Secret))
	default: // sha256
		h = hmac.New(sha256.New, []byte(wc.config.Secret))
	}

	h.Write([]byte(signedData))
	signature := hex.EncodeToString(h.Sum(nil))

	return wc.config.SignatureAlgo + "=" + signature
}

// VerifySignature verifies an HMAC signature
func (wc *SignedWebhookClient) VerifySignature(payload []byte, signature, timestamp string) bool {
	expectedSignature := wc.ComputeSignature(payload, timestamp)
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

// isRetryable checks if a request should be retried
func (wc *SignedWebhookClient) isRetryable(resp *WebhookResponse, err error) bool {
	// Network errors are retryable
	if err != nil {
		return true
	}

	if resp == nil {
		return false
	}

	// Retry on rate limiting
	if resp.StatusCode == http.StatusTooManyRequests {
		return true
	}

	// Retry on server errors (5xx)
	if resp.StatusCode >= 500 && resp.StatusCode < 600 {
		return true
	}

	// Don't retry on client errors (4xx except 429)
	return false
}

// getRetryAfter extracts the Retry-After duration from response headers
func (wc *SignedWebhookClient) getRetryAfter(resp *WebhookResponse) time.Duration {
	if resp == nil || resp.Headers == nil {
		return 0
	}

	values, ok := resp.Headers["Retry-After"]
	if !ok || len(values) == 0 {
		return 0
	}

	retryAfter := values[0]
	if retryAfter == "" {
		return 0
	}

	// Try parsing as seconds
	if seconds, err := strconv.Atoi(retryAfter); err == nil {
		return time.Duration(seconds) * time.Second
	}

	// Try parsing as HTTP date
	if t, err := http.ParseTime(retryAfter); err == nil {
		duration := time.Until(t)
		if duration > 0 {
			return duration
		}
	}

	return 0
}

// HealthCheck sends a minimal test payload to verify webhook connectivity
func (wc *SignedWebhookClient) HealthCheck(ctx context.Context) error {
	payload := &WebhookPayload{
		Message:   "Health check",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"health_check": true,
		},
	}

	resp, err := wc.SendWebhook(ctx, payload)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	return errors.New("health check failed: webhook returned non-2xx status")
}

// GetMetrics returns the current metrics for the webhook client
func (wc *SignedWebhookClient) GetMetrics() WebhookMetrics {
	totalReqs := wc.totalRequests.Load()
	totalTime := wc.totalResponseTime.Load()

	avgResponseTime := float64(0)
	if totalReqs > 0 {
		avgResponseTime = float64(totalTime) / float64(totalReqs)
	}

	return WebhookMetrics{
		TotalRequests:       totalReqs,
		SuccessfulRequests:  wc.successfulRequests.Load(),
		FailedRequests:      wc.failedRequests.Load(),
		AverageResponseTime: avgResponseTime,
		LastRequestTime:     time.Now(),
	}
}
