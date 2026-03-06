package meta

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"
)

// WhatsAppClient handles communication with Meta WhatsApp Cloud API
type WhatsAppClient struct {
	config     *Config
	httpClient *http.Client

	// Metrics (atomic operations for thread safety)
	metrics struct {
		TotalMessages     atomic.Int64
		SentMessages      atomic.Int64
		DeliveredMessages atomic.Int64
		FailedMessages    atomic.Int64
		ReadMessages      atomic.Int64
	}
}

// NewWhatsAppClient creates a new Meta WhatsApp Cloud API client
func NewWhatsAppClient(config *Config) *WhatsAppClient {
	return &WhatsAppClient{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// SendMessage sends a WhatsApp message via Meta Cloud API
func (c *WhatsAppClient) SendMessage(ctx context.Context, msg *WhatsAppMessage) (*WhatsAppResponse, error) {
	c.metrics.TotalMessages.Add(1)

	// Validate message
	if err := msg.Validate(); err != nil {
		c.metrics.FailedMessages.Add(1)
		return nil, fmt.Errorf("invalid message: %w", err)
	}

	// Build API URL
	apiURL := fmt.Sprintf("%s/%s/%s/messages", c.config.BaseURL, c.config.APIVersion, c.config.PhoneNumberID)

	// Create request body
	reqBody, err := json.Marshal(msg)
	if err != nil {
		c.metrics.FailedMessages.Add(1)
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Send request with retry logic
	resp, err := c.doRequestWithRetry(ctx, http.MethodPost, apiURL, reqBody)
	if err != nil {
		c.metrics.FailedMessages.Add(1)
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.metrics.FailedMessages.Add(1)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle error responses
	if resp.StatusCode >= 400 {
		var whatsappErr WhatsAppResponse
		if err := json.Unmarshal(body, &whatsappErr); err != nil {
			c.metrics.FailedMessages.Add(1)
			return nil, fmt.Errorf("failed to parse error response (status %d): %s", resp.StatusCode, string(body))
		}
		c.metrics.FailedMessages.Add(1)
		if whatsappErr.Error != nil {
			return nil, whatsappErr.Error
		}
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	// Parse success response
	var whatsappResp WhatsAppResponse
	if err := json.Unmarshal(body, &whatsappResp); err != nil {
		c.metrics.FailedMessages.Add(1)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	c.metrics.SentMessages.Add(1)
	return &whatsappResp, nil
}

// SendTemplate sends a template message
func (c *WhatsAppClient) SendTemplate(ctx context.Context, to, templateName string, params map[string]string) error {
	// Build template message
	template := &TemplateMessage{
		Name: templateName,
		Language: Language{
			Code: "en_US", // Default language, could be made configurable
		},
	}

	// Add parameters if provided
	if len(params) > 0 {
		template.Components = []TemplateComponent{
			{
				Type:       "body",
				Parameters: make([]TemplateParameter, 0, len(params)),
			},
		}

		for _, value := range params {
			template.Components[0].Parameters = append(template.Components[0].Parameters, TemplateParameter{
				Type: "text",
				Text: value,
			})
		}
	}

	msg := &WhatsAppMessage{
		To:       to,
		Type:     MessageTypeTemplate,
		Template: template,
	}

	_, err := c.SendMessage(ctx, msg)
	return err
}

// HealthCheck verifies the WhatsApp Business API is accessible
func (c *WhatsAppClient) HealthCheck(ctx context.Context) error {
	// Use phone number endpoint for health check
	apiURL := fmt.Sprintf("%s/%s/%s", c.config.BaseURL, c.config.APIVersion, c.config.PhoneNumberID)

	resp, err := c.doRequestWithRetry(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("health check failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetMetrics returns current metrics
func (c *WhatsAppClient) GetMetrics() WhatsAppMetrics {
	return WhatsAppMetrics{
		TotalMessages:     c.metrics.TotalMessages.Load(),
		SentMessages:      c.metrics.SentMessages.Load(),
		DeliveredMessages: c.metrics.DeliveredMessages.Load(),
		FailedMessages:    c.metrics.FailedMessages.Load(),
		ReadMessages:      c.metrics.ReadMessages.Load(),
	}
}

// doRequestWithRetry performs HTTP request with retry logic
func (c *WhatsAppClient) doRequestWithRetry(ctx context.Context, method, url string, body []byte) (*http.Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Calculate backoff duration (exponential backoff)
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

		// Create request
		var reqBody io.Reader
		if body != nil {
			reqBody = bytes.NewReader(body)
		}

		req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
		if err != nil {
			lastErr = err
			continue
		}

		// Set headers
		req.Header.Set("Authorization", "Bearer "+c.config.AccessToken)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		// Send request
		resp, err := c.httpClient.Do(req)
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

		// Don't retry client errors (4xx) except specific cases
		if statusCode >= 400 && statusCode < 500 {
			// Recreate response with body for error handling
			resp.Body = io.NopCloser(bytes.NewReader(body))
			return resp, nil
		}

		// Retry server errors (5xx)
		lastErr = fmt.Errorf("server error: %d - %s", statusCode, string(body))
	}

	if lastErr != nil {
		return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
	}

	return nil, fmt.Errorf("max retries exceeded")
}
