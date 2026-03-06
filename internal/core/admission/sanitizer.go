package admission

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

var (
	// Regex to remove HTML tags
	htmlTagRegex = regexp.MustCompile(`<[^>]*>`)

	// Regex to detect dangerous HTML tags and attributes
	scriptTagRegex  = regexp.MustCompile(`(?i)<script[^>]*>.*?</script>`)
	styleTagRegex   = regexp.MustCompile(`(?i)<style[^>]*>.*?</style>`)
	iframeTagRegex  = regexp.MustCompile(`(?i)<iframe[^>]*>.*?</iframe>`)
	objectTagRegex  = regexp.MustCompile(`(?i)<object[^>]*>.*?</object>`)
	embedTagRegex   = regexp.MustCompile(`(?i)<embed[^>]*>.*?</embed>`)
	onEventRegex    = regexp.MustCompile(`(?i)\s+on\w+\s*=\s*["'][^"']*["']`)
	javascriptRegex = regexp.MustCompile(`(?i)javascript:`)
)

// Sanitizer sanitizes notification data before admission.
type Sanitizer struct{}

// NewSanitizer creates a new Sanitizer instance.
func NewSanitizer() *Sanitizer {
	return &Sanitizer{}
}

// Sanitizer cleans and sanitizes the notification data.
// It trims whitespace, removed dangerous HTML tags/attributes, and ensures data integrity.
func (s *Sanitizer) Sanitize(n *domain.Notification) error {
	if n == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	// Sanitize recipient fields
	s.sanitizeRecipient(&n.Recipient)

	// Sanitize CC and BCC for email
	if n.Channel == domain.ChannelEmail {
		for i := range n.CC {
			s.sanitizeRecipient(&n.CC[i])
		}
		for i := range n.BCC {
			s.sanitizeRecipient(&n.BCC[i])
		}
	}

	// Trim subject and body first
	n.Subject = strings.TrimSpace(n.Subject)
	n.Body = strings.TrimSpace(n.Body)

	// Channel-specific sanitization
	switch n.Channel {
	case domain.ChannelEmail:
		s.sanitizeEmail(n)
	case domain.ChannelSMS, domain.ChannelVoice, domain.ChannelWhatsApp:
		// Remove HTML from plain text channels
		n.Body = strings.TrimSpace(s.stripHTML(n.Body))
	case domain.ChannelPush:
		// Remove HTML from push notifications
		n.Body = strings.TrimSpace(s.stripHTML(n.Body))
		n.Subject = strings.TrimSpace(s.stripHTML(n.Subject))
	case domain.ChannelInApp:
		// InApp can support some HTML, but sanitize dangerous content
		// For now, keep body as-is but could add HTML sanitization if needed
	case domain.ChannelTelegram:
		// Telegram supports some markdown, keep as-is
	case domain.ChannelSlack, domain.ChannelTeams, domain.ChannelDiscord:
		// These platforms have their own formatting, keep as-is
	case domain.ChannelWebhook:
		// Webhook payload, keep as-is
	}

	// Sanitize metadata
	if n.Metadata != nil {
		for key, value := range n.Metadata {
			n.Metadata[key] = strings.TrimSpace(value)
		}
	}

	// Sanitize callback URL
	n.CallbackURL = strings.TrimSpace(n.CallbackURL)

	// Sanitize other fields
	n.Provider = strings.TrimSpace(n.Provider)
	n.IdempotencyKey = strings.TrimSpace(n.IdempotencyKey)
	n.RateLimitKey = strings.TrimSpace(n.RateLimitKey)
	n.BatchID = strings.TrimSpace(n.BatchID)
	n.TemplateID = strings.TrimSpace(n.TemplateID)

	return nil
}

// sanitizeRecipient sanitizes recipient fields.
func (s *Sanitizer) sanitizeRecipient(r *domain.Recipient) {
	r.Email = strings.TrimSpace(r.Email)
	r.Phone = strings.TrimSpace(r.Phone)
	r.DeviceToken = strings.TrimSpace(r.DeviceToken)
	r.UserID = strings.TrimSpace(r.UserID)
	r.WebhookURL = strings.TrimSpace(r.WebhookURL)
	r.SlackUserID = strings.TrimSpace(r.SlackUserID)
	r.SlackChannel = strings.TrimSpace(r.SlackChannel)
	r.TeamsUserID = strings.TrimSpace(r.TeamsUserID)
	r.TeamsChannel = strings.TrimSpace(r.TeamsChannel)
	r.DiscordUserID = strings.TrimSpace(r.DiscordUserID)
	r.DiscordChannel = strings.TrimSpace(r.DiscordChannel)
	r.TelegramChatID = strings.TrimSpace(r.TelegramChatID)
	r.Name = strings.TrimSpace(r.Name)
}

// sanitizeEmail performs email-specific sanitization.
func (s *Sanitizer) sanitizeEmail(n *domain.Notification) {
	// Sanitize BodyHTML if present
	if n.BodyHTML != "" {
		n.BodyHTML = s.sanitizeHTML(n.BodyHTML)
	}
}

// sanitizeHTML removes dangerous HTML content while preserving safe HTML.
func (s *Sanitizer) sanitizeHTML(html string) string {
	// Remove script tags and content
	html = scriptTagRegex.ReplaceAllString(html, "")

	// Remove style tags and content
	html = styleTagRegex.ReplaceAllString(html, "")

	// Remove iframe tags
	html = iframeTagRegex.ReplaceAllString(html, "")

	// Remove object tags
	html = objectTagRegex.ReplaceAllString(html, "")

	// Remove embed tags
	html = embedTagRegex.ReplaceAllString(html, "")

	// Remove event handlers (onclick, onload, etc.)
	html = onEventRegex.ReplaceAllString(html, "")

	// Remove javascript: protocol
	html = javascriptRegex.ReplaceAllString(html, "")

	return html
}

// stripHTML removes all HTML tags from a string.
func (s *Sanitizer) stripHTML(text string) string {
	// Remove all HTML tags
	text = htmlTagRegex.ReplaceAllString(text, "")

	// Decode common HTML entities
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	text = strings.ReplaceAll(text, "&#39;", "'")

	return text
}
