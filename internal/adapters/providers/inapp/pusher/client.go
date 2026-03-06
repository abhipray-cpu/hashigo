package pusher

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Client is a Pusher HTTP API client.
type Client struct {
	config     *Config
	httpClient *http.Client
	baseURL    string
}

// NewClient creates a new Pusher client.
func NewClient(config *Config) (*Client, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid pusher config: %w", err)
	}

	protocol := "http"
	if config.Secure {
		protocol = "https"
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = fmt.Sprintf("%s://api-%s.pusher.com/apps/%s", protocol, config.Cluster, config.AppID)
	}

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		baseURL: baseURL,
	}, nil
}

// TriggerEvent triggers an event on a channel.
func (c *Client) TriggerEvent(ctx context.Context, event *Event) error {
	return c.TriggerEvents(ctx, []*Event{event})
}

// TriggerEvents triggers multiple events in a batch.
func (c *Client) TriggerEvents(ctx context.Context, events []*Event) error {
	if len(events) == 0 {
		return fmt.Errorf("no events to trigger")
	}

	// Build request body
	batchPayload := map[string]interface{}{
		"batch": events,
	}

	bodyBytes, err := json.Marshal(batchPayload)
	if err != nil {
		return fmt.Errorf("failed to marshal events: %w", err)
	}

	// Build request
	path := "/events"
	method := "POST"
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	bodyMD5 := md5sum(bodyBytes)

	// Create signature
	signature := c.createSignature(method, path, timestamp, bodyMD5, nil)

	url := fmt.Sprintf("%s%s?auth_key=%s&auth_timestamp=%s&auth_version=1.0&body_md5=%s&auth_signature=%s",
		c.baseURL, path, c.config.Key, timestamp, bodyMD5, signature)

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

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
		lastErr = fmt.Errorf("pusher API error: status=%d, body=%s", resp.StatusCode, string(bodyBytes))

		// Don't retry on client errors (4xx)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return lastErr
		}
	}

	return lastErr
}

// createSignature creates the auth signature for Pusher API requests.
func (c *Client) createSignature(method, path, timestamp, bodyMD5 string, queryParams map[string]string) string {
	// Build query string
	params := make(map[string]string)
	params["auth_key"] = c.config.Key
	params["auth_timestamp"] = timestamp
	params["auth_version"] = "1.0"
	params["body_md5"] = bodyMD5

	for k, v := range queryParams {
		params[k] = v
	}

	// Sort keys
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build query string
	var queryParts []string
	for _, k := range keys {
		queryParts = append(queryParts, fmt.Sprintf("%s=%s", k, params[k]))
	}
	queryString := strings.Join(queryParts, "&")

	// Build string to sign
	stringToSign := fmt.Sprintf("%s\n%s\n%s", method, path, queryString)

	// Create HMAC-SHA256 signature
	h := hmac.New(sha256.New, []byte(c.config.Secret))
	h.Write([]byte(stringToSign))
	return hex.EncodeToString(h.Sum(nil))
}

// md5sum calculates the MD5 checksum of data.
func md5sum(data []byte) string {
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

// Close closes the client and releases resources.
func (c *Client) Close() error {
	c.httpClient.CloseIdleConnections()
	return nil
}
