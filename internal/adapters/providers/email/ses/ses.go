package ses

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

const (
	sesServiceName = "ses"
	sesAPIVersion  = "2010-12-01"
)

// Provider implements the AWS SES email provider.
type Provider struct {
	config *Config
	client *http.Client
}

// NewProvider creates a new SES provider.
// Returns an error if config is nil or invalid.
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("ses: config is nil")
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("ses: invalid config: %w", err)
	}

	return &Provider{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
		},
	}, nil
}

// New creates a new SES provider.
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
	return "ses"
}

// Support checks if the provider supports the given channel.
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelEmail
}

// Send sends an email notification via AWS SES API.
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

	// Build raw email message
	rawMessage, err := p.buildRawMessage(notification)
	if err != nil {
		return fmt.Errorf("failed to build raw message: %w", err)
	}

	// Send via SES API
	if err := p.sendRawEmail(ctx, rawMessage); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// HealthCheck checks if SES API is reachable.
func (p *Provider) HealthCheck(ctx context.Context) error {
	// Use GetSendQuota API to check SES connectivity
	endpoint := p.config.BaseURL
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://email.%s.amazonaws.com/", p.config.AWSRegion)
	}

	params := url.Values{}
	params.Set("Action", "GetSendQuota")
	params.Set("Version", sesAPIVersion)

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(params.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Sign the request
	if err := p.signRequest(req, nil); err != nil {
		return fmt.Errorf("failed to sign request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach SES API: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("SES API returned status %d: %s", resp.StatusCode, string(body))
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

// buildRawMessage constructs a raw MIME email message.
func (p *Provider) buildRawMessage(notification *domain.Notification) (string, error) {
	var buf strings.Builder

	// Headers
	buf.WriteString(fmt.Sprintf("From: %s", p.formatEmailAddress(p.config.From, p.config.FromName)))
	buf.WriteString("\r\n")

	buf.WriteString(fmt.Sprintf("To: %s", p.formatEmailAddress(notification.Recipient.Email, notification.Recipient.Name)))
	buf.WriteString("\r\n")

	// CC
	if len(notification.CC) > 0 {
		var ccAddrs []string
		for _, cc := range notification.CC {
			if cc.Email != "" {
				ccAddrs = append(ccAddrs, p.formatEmailAddress(cc.Email, cc.Name))
			}
		}
		if len(ccAddrs) > 0 {
			buf.WriteString(fmt.Sprintf("Cc: %s", strings.Join(ccAddrs, ", ")))
			buf.WriteString("\r\n")
		}
	}

	// BCC
	if len(notification.BCC) > 0 {
		var bccAddrs []string
		for _, bcc := range notification.BCC {
			if bcc.Email != "" {
				bccAddrs = append(bccAddrs, p.formatEmailAddress(bcc.Email, bcc.Name))
			}
		}
		if len(bccAddrs) > 0 {
			buf.WriteString(fmt.Sprintf("Bcc: %s", strings.Join(bccAddrs, ", ")))
			buf.WriteString("\r\n")
		}
	}

	buf.WriteString(fmt.Sprintf("Subject: %s", notification.Subject))
	buf.WriteString("\r\n")

	// Custom headers from metadata
	for key, value := range notification.Metadata {
		buf.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	// MIME headers
	boundary := "----=_Part_0_" + fmt.Sprintf("%d", time.Now().UnixNano())
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"\r\n", boundary))
	buf.WriteString("\r\n")

	// Text and HTML parts
	if notification.Body != "" || notification.BodyHTML != "" {
		buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))

		if notification.Body != "" && notification.BodyHTML != "" {
			// Both text and HTML - use multipart/alternative
			altBoundary := "----=_Part_1_" + fmt.Sprintf("%d", time.Now().UnixNano())
			buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n", altBoundary))
			buf.WriteString("\r\n")

			// Text part
			buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
			buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
			buf.WriteString("Content-Transfer-Encoding: 7bit\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(notification.Body)
			buf.WriteString("\r\n")

			// HTML part
			buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
			buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
			buf.WriteString("Content-Transfer-Encoding: 7bit\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(notification.BodyHTML)
			buf.WriteString("\r\n")

			buf.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))
		} else if notification.Body != "" {
			// Text only
			buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
			buf.WriteString("Content-Transfer-Encoding: 7bit\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(notification.Body)
			buf.WriteString("\r\n")
		} else {
			// HTML only
			buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
			buf.WriteString("Content-Transfer-Encoding: 7bit\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(notification.BodyHTML)
			buf.WriteString("\r\n")
		}
	}

	// Attachments
	for _, att := range notification.Attachments {
		buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		buf.WriteString(fmt.Sprintf("Content-Type: %s\r\n", att.ContentType))

		disposition := att.Disposition
		if disposition == "" {
			disposition = "attachment"
		}
		buf.WriteString(fmt.Sprintf("Content-Disposition: %s; filename=%q\r\n", disposition, att.Filename))

		if att.ContentID != "" {
			buf.WriteString(fmt.Sprintf("Content-ID: <%s>\r\n", att.ContentID))
		}

		buf.WriteString("Content-Transfer-Encoding: base64\r\n")
		buf.WriteString("\r\n")

		encoded := base64.StdEncoding.EncodeToString(att.Data)
		// Split base64 into 76-character lines as per RFC 2045
		for i := 0; i < len(encoded); i += 76 {
			end := i + 76
			if end > len(encoded) {
				end = len(encoded)
			}
			buf.WriteString(encoded[i:end])
			buf.WriteString("\r\n")
		}
	}

	buf.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	return buf.String(), nil
}

// formatEmailAddress formats an email address with optional name.
func (p *Provider) formatEmailAddress(email, name string) string {
	if name == "" {
		return email
	}
	return fmt.Sprintf("%q <%s>", name, email)
}

// sendRawEmail sends the raw email via SES API.
func (p *Provider) sendRawEmail(ctx context.Context, rawMessage string) error {
	endpoint := p.config.BaseURL
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://email.%s.amazonaws.com/", p.config.AWSRegion)
	}

	// Encode raw message as base64
	encodedMessage := base64.StdEncoding.EncodeToString([]byte(rawMessage))

	params := url.Values{}
	params.Set("Action", "SendRawEmail")
	params.Set("Version", sesAPIVersion)
	params.Set("RawMessage.Data", encodedMessage)

	if p.config.ConfigurationSetName != "" {
		params.Set("ConfigurationSetName", p.config.ConfigurationSetName)
	}

	body := params.Encode()

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Sign the request
	if err := p.signRequest(req, []byte(body)); err != nil {
		return fmt.Errorf("failed to sign request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("SES API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// signRequest signs an AWS request using AWS Signature Version 4.
func (p *Provider) signRequest(req *http.Request, payload []byte) error {
	if p.config.UseIAMRole {
		// When using IAM role, credentials are typically provided by the environment
		// In a real implementation, you would fetch credentials from the instance metadata service
		// For now, we'll skip signing if using IAM role (this would need proper implementation)
		return nil
	}

	now := time.Now().UTC()
	datestamp := now.Format("20060102")
	amzDate := now.Format("20060102T150405Z")

	// Create canonical request
	canonicalURI := "/"
	canonicalQueryString := ""

	// Sort headers
	var headerKeys []string
	headers := make(map[string]string)
	for k, v := range req.Header {
		lowerKey := strings.ToLower(k)
		headers[lowerKey] = strings.TrimSpace(v[0])
		headerKeys = append(headerKeys, lowerKey)
	}

	// Add required headers
	headers["host"] = req.URL.Host
	headers["x-amz-date"] = amzDate
	if p.config.SessionToken != "" {
		headers["x-amz-security-token"] = p.config.SessionToken
	}

	headerKeys = append(headerKeys, "host", "x-amz-date")
	if p.config.SessionToken != "" {
		headerKeys = append(headerKeys, "x-amz-security-token")
	}

	sort.Strings(headerKeys)

	var canonicalHeaders strings.Builder
	for _, key := range headerKeys {
		canonicalHeaders.WriteString(fmt.Sprintf("%s:%s\n", key, headers[key]))
	}

	signedHeaders := strings.Join(headerKeys, ";")

	// Payload hash
	payloadHash := sha256Hash(payload)

	canonicalRequest := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		req.Method,
		canonicalURI,
		canonicalQueryString,
		canonicalHeaders.String(),
		signedHeaders,
		payloadHash,
	)

	// Create string to sign
	algorithm := "AWS4-HMAC-SHA256"
	credentialScope := fmt.Sprintf("%s/%s/%s/aws4_request", datestamp, p.config.AWSRegion, sesServiceName)
	stringToSign := fmt.Sprintf("%s\n%s\n%s\n%s",
		algorithm,
		amzDate,
		credentialScope,
		sha256Hash([]byte(canonicalRequest)),
	)

	// Calculate signature
	signingKey := getSignatureKey(p.config.SecretAccessKey, datestamp, p.config.AWSRegion, sesServiceName)
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	// Add authorization header
	authorizationHeader := fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		algorithm,
		p.config.AccessKeyID,
		credentialScope,
		signedHeaders,
		signature,
	)

	req.Header.Set("Authorization", authorizationHeader)
	req.Header.Set("X-Amz-Date", amzDate)
	if p.config.SessionToken != "" {
		req.Header.Set("X-Amz-Security-Token", p.config.SessionToken)
	}

	return nil
}

// sha256Hash returns the SHA256 hash of the input data as a hex string.
func sha256Hash(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// hmacSHA256 returns the HMAC-SHA256 of the data using the provided key.
func hmacSHA256(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

// getSignatureKey derives the signing key for AWS Signature Version 4.
func getSignatureKey(secretKey, datestamp, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secretKey), []byte(datestamp))
	kRegion := hmacSHA256(kDate, []byte(region))
	kService := hmacSHA256(kRegion, []byte(service))
	kSigning := hmacSHA256(kService, []byte("aws4_request"))
	return kSigning
}
