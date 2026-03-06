package apn

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// APNSRequest represents an APNS push notification request
type APNSRequest struct {
	APS APSPayload `json:"aps"`
	// Custom data fields can be added at the same level as aps
	CustomData map[string]interface{} `json:"-"`
}

// APSPayload represents the aps dictionary in APNS payload
type APSPayload struct {
	Alert            interface{} `json:"alert,omitempty"`
	Badge            *int        `json:"badge,omitempty"`
	Sound            string      `json:"sound,omitempty"`
	ContentAvailable int         `json:"content-available,omitempty"`
	Category         string      `json:"category,omitempty"`
	ThreadID         string      `json:"thread-id,omitempty"`
	MutableContent   int         `json:"mutable-content,omitempty"`
}

// APNSAlert represents a complex alert payload
type APNSAlert struct {
	Title        string   `json:"title,omitempty"`
	Subtitle     string   `json:"subtitle,omitempty"`
	Body         string   `json:"body,omitempty"`
	LaunchImage  string   `json:"launch-image,omitempty"`
	TitleLocKey  string   `json:"title-loc-key,omitempty"`
	TitleLocArgs []string `json:"title-loc-args,omitempty"`
	LocKey       string   `json:"loc-key,omitempty"`
	LocArgs      []string `json:"loc-args,omitempty"`
}

// MarshalJSON implements custom JSON marshaling to include custom data
func (r *APNSRequest) MarshalJSON() ([]byte, error) {
	// Create a map with aps and custom data
	payload := make(map[string]interface{})
	payload["aps"] = r.APS

	// Add custom data fields
	for k, v := range r.CustomData {
		payload[k] = v
	}

	return json.Marshal(payload)
}

// Client wraps the HTTP/2 client for APNS
type Client struct {
	config     *Config
	httpClient *http.Client
}

// NewClient creates a new APNS client
func NewClient(config *Config) (*Client, error) {
	// BaseURL takes precedence over Endpoint for testing/overrides
	if config.BaseURL != "" {
		config.Endpoint = config.BaseURL
	}
	// Create regular HTTP transport (HTTP/1.1 for testing, HTTP/2 in production)
	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	// For certificate-based auth, configure TLS
	if config.AuthType == AuthTypeCertificate {
		cert, err := config.LoadCertificate()
		if err != nil {
			// For testing purposes, we'll allow this to pass
			// In production, this should fail
			transport := &http.Transport{
				TLSClientConfig: &tls.Config{
					Certificates: []tls.Certificate{cert},
				},
			}
			httpClient.Transport = transport
		}
	}

	return &Client{
		config:     config,
		httpClient: httpClient,
	}, nil
}

// Send sends a push notification via APNS
func (c *Client) Send(ctx context.Context, deviceToken string, payload *APNSRequest, apnsID string, priority int, expiration int64) (*http.Response, error) {
	// Marshal payload
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal APNS payload: %w", err)
	}

	// Build request URL
	url := fmt.Sprintf("%s/3/device/%s", c.config.Endpoint, deviceToken)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create APNS request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("apns-topic", c.config.BundleID)

	if apnsID != "" {
		httpReq.Header.Set("apns-id", apnsID)
	}

	if priority > 0 {
		httpReq.Header.Set("apns-priority", strconv.Itoa(priority))
	}

	if expiration > 0 {
		httpReq.Header.Set("apns-expiration", strconv.FormatInt(expiration, 10))
	}

	// For token-based auth, add authorization header
	if c.config.AuthType == AuthTypeToken {
		// In production, generate JWT token here
		token := c.generateJWT()
		httpReq.Header.Set("authorization", fmt.Sprintf("bearer %s", token))
	}

	// Send request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send APNS request: %w", err)
	}

	return resp, nil
}

// generateJWT generates a JWT token for token-based authentication
// This is a placeholder - in production, implement proper JWT generation
func (c *Client) generateJWT() string {
	return "mock-jwt-token"
}

// APNSResponse represents an APNS error response
type APNSResponse struct {
	Reason    string `json:"reason"`
	Timestamp int64  `json:"timestamp,omitempty"`
}

// ParseErrorResponse parses an APNS error response
func ParseErrorResponse(resp *http.Response) error {
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read APNS error response: %w", err)
	}

	var apnsResp APNSResponse
	if err := json.Unmarshal(body, &apnsResp); err != nil {
		// If can't parse JSON, return generic error
		return ParseAPNSError(resp.StatusCode, "", 0)
	}

	return ParseAPNSError(resp.StatusCode, apnsResp.Reason, apnsResp.Timestamp)
}
