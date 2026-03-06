package sendgrid

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

const sendGridAPIURL = "https://api.sendgrid.com/v3/mail/send"

// Provider implements the SendGrid email provider.
type Provider struct {
	config *Config
	client *http.Client
}

// NewProvider creates a new SendGrid provider.
// Returns an error if config is nil or invalid.
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("sendgrid: config is nil")
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("sendgrid: invalid config: %w", err)
	}

	return &Provider{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
		},
	}, nil
}

// New creates a new SendGrid provider.
// Deprecated: Use NewProvider instead. Panics if config is nil or invalid.
func New(config *Config) *Provider {
	p, err := NewProvider(config)
	if err != nil {
		panic(err.Error())
	}
	return p
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return "sendgrid"
}

// Support checks if the provider supports the given channel.
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelEmail
}

// Send sends an email notification via SendGrid API.
func (p *Provider) Send(ctx context.Context, notification *domain.Notification) error {
	// Validation
	if notification == nil {
		return errors.New("notification is nil")
	}

	if !p.Support(notification.Channel) {
		return fmt.Errorf("unsupported channel: %s", notification.Channel)
	}

	if notification.Recipient.Email == "" {
		return errors.New("recipient email is required")
	}

	if _, err := mail.ParseAddress(notification.Recipient.Email); err != nil {
		return fmt.Errorf("invalid recipient email: %w", err)
	}

	if notification.Subject == "" && notification.Body == "" && notification.BodyHTML == "" {
		return errors.New("subject or body is required")
	}

	// Validate CC emails
	for i, cc := range notification.CC {
		if cc.Email == "" {
			continue
		}
		if _, err := mail.ParseAddress(cc.Email); err != nil {
			return fmt.Errorf("invalid CC email at index %d: %w", i, err)
		}
	}

	// Validate BCC emails
	for i, bcc := range notification.BCC {
		if bcc.Email == "" {
			continue
		}
		if _, err := mail.ParseAddress(bcc.Email); err != nil {
			return fmt.Errorf("invalid BCC email at index %d: %w", i, err)
		}
	}

	// Validate attachments
	if err := p.validateAttachments(notification.Attachments); err != nil {
		return err
	}

	// Check context
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context error: %w", err)
	}

	// Build SendGrid payload
	payload, err := p.buildPayload(notification)
	if err != nil {
		return fmt.Errorf("failed to build payload: %w", err)
	}

	// Send request
	if err := p.sendRequest(ctx, payload); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// HealthCheck checks if SendGrid API is reachable.
func (p *Provider) HealthCheck(ctx context.Context) error {
	baseURL := "https://api.sendgrid.com/v3"
	if p.config.BaseURL != "" {
		baseURL = strings.TrimSuffix(p.config.BaseURL, "/mail/send")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", baseURL+"/scopes", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach SendGrid API: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("SendGrid API returned status %d", resp.StatusCode)
	}

	return nil
}

// validateAttachments validates the notification attachments.
func (p *Provider) validateAttachments(attachments []domain.Attachment) error {
	if len(attachments) == 0 {
		return nil
	}

	if p.config.MaxAttachmentSize > 0 {
		var totalSize int64
		for _, att := range attachments {
			totalSize += att.Size
		}

		if totalSize > p.config.MaxAttachmentSize {
			return fmt.Errorf("total attachment size (%d bytes) exceeds limit (%d bytes)",
				totalSize, p.config.MaxAttachmentSize)
		}
	}

	return nil
}

// sendGridPayload represents the SendGrid API v3 payload structure.
type sendGridPayload struct {
	Personalizations []personalization `json:"personalizations"`
	From             email             `json:"from"`
	Subject          string            `json:"subject,omitempty"`
	Content          []content         `json:"content,omitempty"`
	Attachments      []attachment      `json:"attachments,omitempty"`
	Headers          map[string]string `json:"headers,omitempty"`
}

type personalization struct {
	To  []email `json:"to"`
	CC  []email `json:"cc,omitempty"`
	BCC []email `json:"bcc,omitempty"`
}

type email struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type content struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type attachment struct {
	Content     string `json:"content"`
	Type        string `json:"type"`
	Filename    string `json:"filename"`
	Disposition string `json:"disposition,omitempty"`
	ContentID   string `json:"content_id,omitempty"`
}

// buildPayload constructs the SendGrid API payload.
func (p *Provider) buildPayload(notification *domain.Notification) (*sendGridPayload, error) {
	payload := &sendGridPayload{
		From: email{
			Email: p.config.From,
			Name:  p.config.FromName,
		},
		Subject: notification.Subject,
		Headers: notification.Metadata,
	}

	// Personalizations (To, CC, BCC)
	pers := personalization{
		To: []email{
			{
				Email: notification.Recipient.Email,
				Name:  notification.Recipient.Name,
			},
		},
	}

	for _, cc := range notification.CC {
		if cc.Email != "" {
			pers.CC = append(pers.CC, email{
				Email: cc.Email,
				Name:  cc.Name,
			})
		}
	}

	for _, bcc := range notification.BCC {
		if bcc.Email != "" {
			pers.BCC = append(pers.BCC, email{
				Email: bcc.Email,
				Name:  bcc.Name,
			})
		}
	}

	payload.Personalizations = []personalization{pers}

	// Content (text and/or HTML)
	if notification.Body != "" {
		payload.Content = append(payload.Content, content{
			Type:  "text/plain",
			Value: notification.Body,
		})
	}

	if notification.BodyHTML != "" {
		payload.Content = append(payload.Content, content{
			Type:  "text/html",
			Value: notification.BodyHTML,
		})
	}

	// Attachments
	for _, att := range notification.Attachments {
		encoded := base64.StdEncoding.EncodeToString(att.Data)
		sgAtt := attachment{
			Content:     encoded,
			Type:        att.ContentType,
			Filename:    att.Filename,
			Disposition: att.Disposition,
		}

		if att.ContentID != "" {
			sgAtt.ContentID = att.ContentID
		}

		payload.Attachments = append(payload.Attachments, sgAtt)
	}

	return payload, nil
}

// sendRequest sends the request to SendGrid API.
func (p *Provider) sendRequest(ctx context.Context, payload *sendGridPayload) error {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	apiURL := sendGridAPIURL
	if p.config.BaseURL != "" {
		apiURL = p.config.BaseURL
	}
	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("SendGrid API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}
