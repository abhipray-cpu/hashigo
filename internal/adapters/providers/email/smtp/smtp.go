package smtp

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// Provider implements the SMTP email provider.
type Provider struct {
	config *Config
}

// NewProvider creates a new SMTP provider.
// Returns an error if config is nil or invalid.
func NewProvider(config *Config) (*Provider, error) {
	if config == nil {
		return nil, fmt.Errorf("smtp: config is nil")
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("smtp: invalid config: %w", err)
	}

	return &Provider{
		config: config,
	}, nil
}

// New creates a new SMTP provider.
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
	return "smtp"
}

// Support checks if the provider supports the given channel.
func (p *Provider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelEmail
}

// Send sends an email notification via SMTP.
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

	// Validate recipient email
	if _, err := mail.ParseAddress(notification.Recipient.Email); err != nil {
		return fmt.Errorf("invalid recipient email: %w", err)
	}

	// Must have subject or body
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

	// Check context before proceeding
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context error: %w", err)
	}

	// Build email message
	message, err := p.buildMessage(notification)
	if err != nil {
		return fmt.Errorf("failed to build message: %w", err)
	}

	// Send email
	if err := p.sendMail(ctx, notification, message); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// HealthCheck checks if the SMTP server is reachable.
func (p *Provider) HealthCheck(ctx context.Context) error {
	// Create a dialer with timeout
	dialer := &net.Dialer{
		Timeout: p.config.Timeout,
	}

	// Try to connect to SMTP server
	conn, err := dialer.DialContext(ctx, "tcp", p.config.GetServerAddress())
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	// Try to establish SMTP connection
	client, err := smtp.NewClient(conn, p.config.Host)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer func() {
		_ = client.Close()
	}()

	// Send HELLO
	if err := client.Hello("localhost"); err != nil {
		return fmt.Errorf("SMTP HELLO failed: %w", err)
	}

	// Try STARTTLS if enabled
	if p.config.UseTLS {
		tlsConfig := &tls.Config{
			ServerName: p.config.Host,
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("SMTP STARTTLS failed: %w", err)
		}
	}

	return nil
}

// validateAttachments validates the notification attachments.
func (p *Provider) validateAttachments(attachments []domain.Attachment) error {
	if len(attachments) == 0 {
		return nil
	}

	// Check max attachment size if configured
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

// buildMessage constructs the email message with proper MIME encoding.
func (p *Provider) buildMessage(notification *domain.Notification) ([]byte, error) {
	var buf strings.Builder

	// Headers
	buf.WriteString(fmt.Sprintf("From: %s\r\n", p.config.GetFromAddress()))
	buf.WriteString(fmt.Sprintf("To: %s\r\n", p.formatRecipient(&notification.Recipient)))

	// CC
	if len(notification.CC) > 0 {
		ccList := p.formatRecipients(notification.CC)
		buf.WriteString(fmt.Sprintf("Cc: %s\r\n", ccList))
	}

	// Subject
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", notification.Subject))

	// Custom headers from metadata
	for key, value := range notification.Metadata {
		buf.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	// MIME headers
	buf.WriteString("MIME-Version: 1.0\r\n")

	// Determine content structure
	hasAttachments := len(notification.Attachments) > 0
	hasHTML := notification.BodyHTML != ""
	hasText := notification.Body != ""

	// Generate boundary
	boundary := fmt.Sprintf("boundary_%d", time.Now().UnixNano())

	if hasAttachments || (hasHTML && hasText) {
		buf.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=%s\r\n", boundary))
		buf.WriteString("\r\n")

		// Body part
		if hasHTML && hasText {
			// Multipart alternative for text + HTML
			buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			altBoundary := fmt.Sprintf("alt_%d", time.Now().UnixNano())
			buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=%s\r\n", altBoundary))
			buf.WriteString("\r\n")

			// Plain text
			buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
			buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(notification.Body)
			buf.WriteString("\r\n")

			// HTML
			buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
			buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(notification.BodyHTML)
			buf.WriteString("\r\n")

			buf.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))
		} else if hasHTML {
			buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(notification.BodyHTML)
			buf.WriteString("\r\n")
		} else {
			buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(notification.Body)
			buf.WriteString("\r\n")
		}

		// Attachments
		if err := p.writeAttachments(&buf, notification.Attachments, boundary); err != nil {
			return nil, err
		}

		buf.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	} else if hasHTML {
		buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		buf.WriteString("\r\n")
		buf.WriteString(notification.BodyHTML)
		buf.WriteString("\r\n")
	} else {
		buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		buf.WriteString("\r\n")
		buf.WriteString(notification.Body)
		buf.WriteString("\r\n")
	}

	return []byte(buf.String()), nil
}

// writeAttachments writes attachments to the message.
func (p *Provider) writeAttachments(buf *strings.Builder, attachments []domain.Attachment, boundary string) error {
	for _, att := range attachments {
		fmt.Fprintf(buf, "--%s\r\n", boundary)

		// Content-Type
		fmt.Fprintf(buf, "Content-Type: %s\r\n", att.ContentType)

		// Content-Disposition
		disposition := att.Disposition
		if disposition == "" {
			disposition = "attachment"
		}
		fmt.Fprintf(buf, "Content-Disposition: %s; filename=%q\r\n", disposition, att.Filename)

		// Content-ID for inline images
		if att.ContentID != "" {
			fmt.Fprintf(buf, "Content-ID: <%s>\r\n", att.ContentID)
		}

		// Content-Transfer-Encoding
		buf.WriteString("Content-Transfer-Encoding: base64\r\n")
		buf.WriteString("\r\n")

		// Encode data
		if len(att.Data) > 0 {
			encoded := p.base64Encode(att.Data)
			buf.WriteString(encoded)
		}
		buf.WriteString("\r\n")
	}

	return nil
}

// base64Encode encodes data in base64 with line wrapping.
func (p *Provider) base64Encode(data []byte) string {
	const lineLength = 76
	encoded := make([]byte, 0, len(data)*2)

	// Base64 alphabet
	const base64Table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

	// Manual base64 encoding
	for i := 0; i < len(data); i += 3 {
		var b0, b1, b2 byte
		var n int

		b0 = data[i]
		n = 1

		if i+1 < len(data) {
			b1 = data[i+1]
			n = 2
		}

		if i+2 < len(data) {
			b2 = data[i+2]
			n = 3
		}

		// Encode 3 bytes into 4 characters
		encoded = append(encoded, base64Table[(b0>>2)&0x3F])
		encoded = append(encoded, base64Table[((b0<<4)|(b1>>4))&0x3F])

		if n > 1 {
			encoded = append(encoded, base64Table[((b1<<2)|(b2>>6))&0x3F])
		} else {
			encoded = append(encoded, '=')
		}

		if n > 2 {
			encoded = append(encoded, base64Table[b2&0x3F])
		} else {
			encoded = append(encoded, '=')
		}
	}

	// Add line breaks
	var result strings.Builder
	for i := 0; i < len(encoded); i += lineLength {
		end := i + lineLength
		if end > len(encoded) {
			end = len(encoded)
		}
		result.Write(encoded[i:end])
		result.WriteString("\r\n")
	}

	return result.String()
}

// formatRecipient formats a recipient for email headers.
func (p *Provider) formatRecipient(recipient *domain.Recipient) string {
	if recipient.Name != "" {
		return fmt.Sprintf("%s <%s>", recipient.Name, recipient.Email)
	}
	return recipient.Email
}

// formatRecipients formats multiple recipients for email headers.
func (p *Provider) formatRecipients(recipients []domain.Recipient) string {
	var formatted []string
	for _, r := range recipients {
		if r.Email != "" {
			formatted = append(formatted, p.formatRecipient(&r))
		}
	}
	return strings.Join(formatted, ", ")
}

// sendMail sends the email via SMTP.
func (p *Provider) sendMail(ctx context.Context, notification *domain.Notification, message []byte) error {
	// Create auth
	auth := smtp.PlainAuth("", p.config.Username, p.config.Password, p.config.Host)

	// Collect all recipients (To, CC, BCC)
	recipients := []string{notification.Recipient.Email}
	for _, cc := range notification.CC {
		if cc.Email != "" {
			recipients = append(recipients, cc.Email)
		}
	}
	for _, bcc := range notification.BCC {
		if bcc.Email != "" {
			recipients = append(recipients, bcc.Email)
		}
	}

	// Check context before dialling
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context error before send: %w", err)
	}

	// Send based on connection type
	if p.config.UseSSL {
		return p.sendWithSSL(ctx, auth, recipients, message)
	}

	return p.sendWithTLS(ctx, auth, recipients, message)
}

// sendWithTLS sends email using STARTTLS.
func (p *Provider) sendWithTLS(ctx context.Context, auth smtp.Auth, recipients []string, message []byte) error {
	// Use a context-aware dialer so that cancellation/timeouts propagate
	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", p.config.GetServerAddress())
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	client, err := smtp.NewClient(conn, p.config.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer func() {
		_ = client.Close()
	}()

	// Start TLS
	if !p.config.SkipTLSHandshake {
		tlsConfig := &tls.Config{ServerName: p.config.Host}
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("STARTTLS failed: %w", err)
		}
	}

	// Authenticate
	if auth != nil && !p.config.SkipTLSHandshake {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	return p.sendViaClient(client, recipients, message)
}

// sendWithSSL sends email using SSL/TLS connection.
func (p *Provider) sendWithSSL(ctx context.Context, auth smtp.Auth, recipients []string, message []byte) error {
	// Create a context-aware dialer for SSL
	tlsConfig := &tls.Config{
		ServerName: p.config.Host,
	}

	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{},
		Config:    tlsConfig,
	}

	conn, err := dialer.DialContext(ctx, "tcp", p.config.GetServerAddress())
	if err != nil {
		return fmt.Errorf("failed to connect with SSL: %w", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	// Create SMTP client
	client, err := smtp.NewClient(conn, p.config.Host)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer func() {
		_ = client.Close()
	}()

	// Authenticate
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	return p.sendViaClient(client, recipients, message)
}

// sendViaClient sends the message body through an already-authenticated SMTP client.
func (p *Provider) sendViaClient(client *smtp.Client, recipients []string, message []byte) error {
	// Set sender
	if err := client.Mail(p.config.From); err != nil {
		return fmt.Errorf("SMTP MAIL failed: %w", err)
	}

	// Set recipients
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("SMTP RCPT failed for %s: %w", recipient, err)
		}
	}

	// Send message
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA failed: %w", err)
	}

	if _, err := w.Write(message); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to close message: %w", err)
	}

	return client.Quit()
}
