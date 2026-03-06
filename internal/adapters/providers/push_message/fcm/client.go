// internal/adapters/providers/push_message/fcm/client.go
package fcm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is an HTTP client wrapper for FCM.
type Client struct {
	httpClient *http.Client
	config     *Config
}

// NewClient creates a new FCM HTTP client.
func NewClient(config *Config) *Client {
	// BaseURL takes precedence over Endpoint for testing/overrides
	if config.BaseURL != "" {
		config.Endpoint = config.BaseURL
	}
	return &Client{
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		config: config,
	}
}

// FCMRequest represents the FCM request payload.
type FCMRequest struct {
	To                    string                 `json:"to,omitempty"`
	RegistrationIDs       []string               `json:"registration_ids,omitempty"`
	Notification          *FCMNotification       `json:"notification,omitempty"`
	Data                  map[string]interface{} `json:"data,omitempty"`
	Priority              string                 `json:"priority,omitempty"`
	TimeToLive            int                    `json:"time_to_live,omitempty"`
	CollapseKey           string                 `json:"collapse_key,omitempty"`
	DryRun                bool                   `json:"dry_run,omitempty"`
	RestrictedPackageName string                 `json:"restricted_package_name,omitempty"`
}

// FCMNotification represents the notification payload.
type FCMNotification struct {
	Title        string `json:"title,omitempty"`
	Body         string `json:"body,omitempty"`
	Sound        string `json:"sound,omitempty"`
	Badge        string `json:"badge,omitempty"`
	Icon         string `json:"icon,omitempty"`
	Color        string `json:"color,omitempty"`
	Tag          string `json:"tag,omitempty"`
	ClickAction  string `json:"click_action,omitempty"`
	BodyLocKey   string `json:"body_loc_key,omitempty"`
	BodyLocArgs  string `json:"body_loc_args,omitempty"`
	TitleLocKey  string `json:"title_loc_key,omitempty"`
	TitleLocArgs string `json:"title_loc_args,omitempty"`
}

// FCMResponse represents the FCM response.
type FCMResponse struct {
	MulticastID  int64       `json:"multicast_id"`
	Success      int         `json:"success"`
	Failure      int         `json:"failure"`
	CanonicalIDs int         `json:"canonical_ids"`
	Results      []FCMResult `json:"results"`
}

// FCMResult represents individual result for each recipient.
type FCMResult struct {
	MessageID      string `json:"message_id,omitempty"`
	RegistrationID string `json:"registration_id,omitempty"`
	Error          string `json:"error,omitempty"`
}

// Send sends a notification via FCM.
func (c *Client) Send(ctx context.Context, req *FCMRequest) (*FCMResponse, error) {
	req.DryRun = c.config.DryRun
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal FCM request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.config.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "key="+c.config.ServerKey)
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send FCM request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read FCM response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, c.handleErrorResponse(resp.StatusCode, body)
	}
	var fcmResp FCMResponse
	if err := json.Unmarshal(body, &fcmResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal FCM response: %w", err)
	}
	return &fcmResp, nil
}

func (c *Client) handleErrorResponse(statusCode int, body []byte) error {
	var errorResp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &errorResp); err == nil && errorResp.Error != "" {
		return ParseFCMError(errorResp.Error, statusCode)
	}
	return &FCMError{
		Code:       "UnknownError",
		Message:    fmt.Sprintf("FCM returned status %d: %s", statusCode, string(body)),
		StatusCode: statusCode,
		Retryable:  statusCode >= 500,
	}
}

func (c *Client) SetTimeout(timeout time.Duration) {
	c.httpClient.Timeout = timeout
}
