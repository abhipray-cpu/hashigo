package domain

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
)

// Notification represents a notification to be sent through a specific channel.
type Notification struct {
	// ID is a unique identifier for the notification (ULID format)
	ID string `json:"id"`

	// Recipient is the primary destination for the notification
	Recipient Recipient `json:"recipient"`

	// Subject is the notification subject/title (optional for some channels like SMS)
	Subject string `json:"subject,omitempty"`

	// Body is the plain text content of the notification
	Body string `json:"body"`

	// BodyHTML is the HTML version of the body (primarily for Email channel)
	BodyHTML string `json:"body_html,omitempty"`

	// TemplateID is the identifier for a message template (optional)
	TemplateID string `json:"template_id,omitempty"`

	// TemplateData contains variables to be used with the template
	TemplateData map[string]interface{} `json:"template_data,omitempty"`

	// Attachments for the notification (primarily for Email channel)
	Attachments []Attachment `json:"attachments,omitempty"`

	// CC recipients (Email channel only)
	CC []Recipient `json:"cc,omitempty"`

	// BCC recipients (Email channel only)
	BCC []Recipient `json:"bcc,omitempty"`

	// Channel is the delivery method (Email, SMS, Push, etc.)
	Channel Channel `json:"channel"`

	// Priority determines processing order (High, Medium, Low)
	Priority Priority `json:"priority"`

	// Status tracks the current state (Pending, Sent, Failed, Retrying, Dead)
	Status Status `json:"status"`

	// Provider is the name of the provider adapter used (e.g., "smtp", "twilio")
	Provider string `json:"provider,omitempty"`

	// Metadata contains additional key-value pairs for custom data
	Metadata map[string]string `json:"metadata,omitempty"`

	// IdempotencyKey for preventing duplicate sends
	IdempotencyKey string `json:"idempotency_key,omitempty"`

	// ExpiresAt is when the notification expires (won't be sent if expired)
	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	// NotBefore is the earliest time the notification may be processed.
	// When set by the retry path, workers re-enqueue without sleeping.
	NotBefore time.Time `json:"not_before,omitempty"`

	// DLQRetryCount tracks how many times this notification has been retried from the DLQ.
	// Persisted on the notification so retry counts survive process restarts.
	DLQRetryCount int `json:"dlq_retry_count"`

	// DLQLastRetryAt is when the last DLQ retry was attempted.
	DLQLastRetryAt *time.Time `json:"dlq_last_retry_at,omitempty"`

	// DLQReason is why the notification was moved to the DLQ.
	DLQReason string `json:"dlq_reason,omitempty"`

	// CallbackURL for delivery status callbacks
	CallbackURL string `json:"callback_url,omitempty"`

	// CallbackHeaders for custom headers in callback requests
	CallbackHeaders map[string]string `json:"callback_headers,omitempty"`

	// RateLimitKey for grouping notifications in rate limiting (e.g., "user-123", "campaign-456")
	RateLimitKey string `json:"rate_limit_key,omitempty"`

	// BatchID links this notification to a batch if sent in bulk
	BatchID string `json:"batch_id,omitempty"`

	// RetryCount tracks the number of retry attempts
	RetryCount int `json:"retry_count"`

	// MaxRetries is the maximum number of retry attempts allowed
	MaxRetries int `json:"max_retries"`

	// CreatedAt is the timestamp when the notification was created
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp of the last update
	UpdatedAt time.Time `json:"updated_at"`

	// SentAt is the timestamp when the notification was successfully sent
	SentAt *time.Time `json:"sent_at,omitempty"`

	// FailedAt is the timestamp of the last failure
	FailedAt *time.Time `json:"failed_at,omitempty"`

	// Error contains the last error message if the notification failed
	Error string `json:"error,omitempty"`
}

// NewNotification creates a new notification with default values.
// Returns an error if validation fails.
func NewNotification(recipient *Recipient, subject, body string, channel Channel) (*Notification, error) {
	if recipient == nil {
		return nil, fmt.Errorf("recipient is required")
	}

	if err := recipient.Validate(); err != nil {
		return nil, fmt.Errorf("invalid recipient: %w", err)
	}

	if body == "" {
		return nil, fmt.Errorf("notification body is required")
	}

	if !channel.IsValid() {
		return nil, fmt.Errorf("invalid channel: %v", channel)
	}

	now := time.Now()

	return &Notification{
		ID:              ulid.Make().String(),
		Recipient:       *recipient,
		Subject:         subject,
		Body:            body,
		Channel:         channel,
		Priority:        PriorityMedium, // Default priority
		Status:          StatusPending,  // Initial status
		Metadata:        make(map[string]string),
		TemplateData:    make(map[string]interface{}),
		CallbackHeaders: make(map[string]string),
		Attachments:     []Attachment{},
		CC:              []Recipient{},
		BCC:             []Recipient{},
		MaxRetries:      3, // Default max retries
		RetryCount:      0, // Start with zero retries
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

// NewNotificationWithTemplate creates a notification using a template.
func NewNotificationWithTemplate(recipient *Recipient, templateID string, templateData map[string]interface{}, channel Channel) (*Notification, error) {
	if recipient == nil {
		return nil, fmt.Errorf("recipient is required")
	}

	if err := recipient.Validate(); err != nil {
		return nil, fmt.Errorf("invalid recipient: %w", err)
	}

	if templateID == "" {
		return nil, fmt.Errorf("template ID is required")
	}

	if !channel.IsValid() {
		return nil, fmt.Errorf("invalid channel: %v", channel)
	}

	now := time.Now()

	if templateData == nil {
		templateData = make(map[string]interface{})
	}

	return &Notification{
		ID:              ulid.Make().String(),
		Recipient:       *recipient,
		TemplateID:      templateID,
		TemplateData:    templateData,
		Channel:         channel,
		Priority:        PriorityMedium,
		Status:          StatusPending,
		Metadata:        make(map[string]string),
		CallbackHeaders: make(map[string]string),
		Attachments:     []Attachment{},
		CC:              []Recipient{},
		BCC:             []Recipient{},
		MaxRetries:      3,
		RetryCount:      0,
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

// Clone returns a deep copy of the notification.
// All map and slice fields are copied to avoid shared references across goroutines.
func (n *Notification) Clone() *Notification {
	if n == nil {
		return nil
	}

	c := *n // shallow copy of all scalar fields

	// Deep-copy map fields
	if n.TemplateData != nil {
		c.TemplateData = make(map[string]interface{}, len(n.TemplateData))
		for k, v := range n.TemplateData {
			c.TemplateData[k] = v
		}
	}
	if n.Metadata != nil {
		c.Metadata = make(map[string]string, len(n.Metadata))
		for k, v := range n.Metadata {
			c.Metadata[k] = v
		}
	}
	if n.CallbackHeaders != nil {
		c.CallbackHeaders = make(map[string]string, len(n.CallbackHeaders))
		for k, v := range n.CallbackHeaders {
			c.CallbackHeaders[k] = v
		}
	}

	// Deep-copy slice fields
	if n.Attachments != nil {
		c.Attachments = make([]Attachment, len(n.Attachments))
		for i, a := range n.Attachments {
			c.Attachments[i] = a
			if a.Data != nil {
				c.Attachments[i].Data = make([]byte, len(a.Data))
				copy(c.Attachments[i].Data, a.Data)
			}
		}
	}
	if n.CC != nil {
		c.CC = make([]Recipient, len(n.CC))
		copy(c.CC, n.CC)
	}
	if n.BCC != nil {
		c.BCC = make([]Recipient, len(n.BCC))
		copy(c.BCC, n.BCC)
	}

	// Deep-copy pointer fields
	if n.ExpiresAt != nil {
		t := *n.ExpiresAt
		c.ExpiresAt = &t
	}
	if n.SentAt != nil {
		t := *n.SentAt
		c.SentAt = &t
	}
	if n.FailedAt != nil {
		t := *n.FailedAt
		c.FailedAt = &t
	}
	if n.DLQLastRetryAt != nil {
		t := *n.DLQLastRetryAt
		c.DLQLastRetryAt = &t
	}

	return &c
}

// Validate checks if the notification is valid.
func (n *Notification) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("notification ID is required")
	}

	if err := n.Recipient.Validate(); err != nil {
		return fmt.Errorf("invalid recipient: %w", err)
	}

	// Either body or template must be provided
	if n.Body == "" && n.TemplateID == "" {
		return fmt.Errorf("either body or template_id is required")
	}

	if !n.Priority.IsValid() {
		return fmt.Errorf("invalid priority: %v", n.Priority)
	}

	if !n.Status.IsValid() {
		return fmt.Errorf("invalid status: %v", n.Status)
	}

	if !n.Channel.IsValid() {
		return fmt.Errorf("invalid channel: %v", n.Channel)
	}

	// Validate CC recipients
	for i, cc := range n.CC {
		if err := cc.Validate(); err != nil {
			return fmt.Errorf("invalid CC recipient at index %d: %w", i, err)
		}
	}

	// Validate BCC recipients
	for i, bcc := range n.BCC {
		if err := bcc.Validate(); err != nil {
			return fmt.Errorf("invalid BCC recipient at index %d: %w", i, err)
		}
	}

	// Validate attachments
	for i, att := range n.Attachments {
		if err := att.Validate(); err != nil {
			return fmt.Errorf("invalid attachment at index %d: %w", i, err)
		}
	}

	return nil
}

// AddAttachment adds a file attachment to the notification.
func (n *Notification) AddAttachment(attachment Attachment) error {
	if err := attachment.Validate(); err != nil {
		return fmt.Errorf("invalid attachment: %w", err)
	}

	n.Attachments = append(n.Attachments, attachment)
	n.UpdatedAt = time.Now()
	return nil
}

// AddCC adds a CC recipient (Email channel only).
func (n *Notification) AddCC(recipient Recipient) error {
	if err := recipient.Validate(); err != nil {
		return fmt.Errorf("invalid CC recipient: %w", err)
	}

	n.CC = append(n.CC, recipient)
	n.UpdatedAt = time.Now()
	return nil
}

// AddBCC adds a BCC recipient (Email channel only).
func (n *Notification) AddBCC(recipient Recipient) error {
	if err := recipient.Validate(); err != nil {
		return fmt.Errorf("invalid BCC recipient: %w", err)
	}

	n.BCC = append(n.BCC, recipient)
	n.UpdatedAt = time.Now()
	return nil
}

// HasAttachments returns true if the notification has attachments.
func (n *Notification) HasAttachments() bool {
	return len(n.Attachments) > 0
}

// HasCC returns true if the notification has CC recipients.
func (n *Notification) HasCC() bool {
	return len(n.CC) > 0
}

// HasBCC returns true if the notification has BCC recipients.
func (n *Notification) HasBCC() bool {
	return len(n.BCC) > 0
}

// IsTemplated returns true if the notification uses a template.
func (n *Notification) IsTemplated() bool {
	return n.TemplateID != ""
}

// IsExpired returns true if the notification has expired.
func (n *Notification) IsExpired() bool {
	if n.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*n.ExpiresAt)
}

// HasCallback returns true if a callback URL is configured.
func (n *Notification) HasCallback() bool {
	return n.CallbackURL != ""
}

// MarkSent marks the notification as successfully sent.
func (n *Notification) MarkSent() {
	now := time.Now()
	n.Status = StatusSent
	n.SentAt = &now
	n.UpdatedAt = now
	n.Error = "" // Clear any previous errors
}

// MarkFailed marks the notification as failed with an error message.
func (n *Notification) MarkFailed(err string) {
	now := time.Now()
	n.Status = StatusFailed
	n.FailedAt = &now
	n.UpdatedAt = now
	n.Error = err
}

// MarkRetrying marks the notification for retry and increments the retry count.
func (n *Notification) MarkRetrying() {
	n.Status = StatusRetrying
	n.RetryCount++
	n.UpdatedAt = time.Now()
}

// MarkDead marks the notification as dead (no more retries).
func (n *Notification) MarkDead(reason string) {
	n.Status = StatusDead
	n.Error = reason
	n.UpdatedAt = time.Now()
}

// CanRetry returns true if the notification can be retried.
func (n *Notification) CanRetry() bool {
	// Cannot retry if already in terminal state
	if n.Status.IsTerminal() {
		return false
	}

	// Cannot retry if expired
	if n.IsExpired() {
		return false
	}

	// Can retry if we haven't exceeded max retries
	return n.RetryCount < n.MaxRetries
}

// IsTerminal returns true if the notification is in a terminal state.
func (n *Notification) IsTerminal() bool {
	return n.Status.IsTerminal()
}

// Age returns the duration since the notification was created.
func (n *Notification) Age() time.Duration {
	return time.Since(n.CreatedAt)
}

// SetPriority sets the notification priority.
func (n *Notification) SetPriority(priority Priority) error {
	if !priority.IsValid() {
		return fmt.Errorf("invalid priority: %v", priority)
	}
	n.Priority = priority
	n.UpdatedAt = time.Now()
	return nil
}

// SetExpiration sets when the notification expires.
func (n *Notification) SetExpiration(expiresAt time.Time) {
	n.ExpiresAt = &expiresAt
	n.UpdatedAt = time.Now()
}

// SetMetadata sets a metadata key-value pair.
func (n *Notification) SetMetadata(key, value string) {
	if n.Metadata == nil {
		n.Metadata = make(map[string]string)
	}
	n.Metadata[key] = value
	n.UpdatedAt = time.Now()
}

// GetMetadata retrieves a metadata value by key.
func (n *Notification) GetMetadata(key string) (string, bool) {
	if n.Metadata == nil {
		return "", false
	}
	val, ok := n.Metadata[key]
	return val, ok
}

// SetTemplateData sets a template variable.
func (n *Notification) SetTemplateData(key string, value interface{}) {
	if n.TemplateData == nil {
		n.TemplateData = make(map[string]interface{})
	}
	n.TemplateData[key] = value
	n.UpdatedAt = time.Now()
}

// GetTemplateData retrieves a template variable by key.
func (n *Notification) GetTemplateData(key string) (interface{}, bool) {
	if n.TemplateData == nil {
		return nil, false
	}
	val, ok := n.TemplateData[key]
	return val, ok
}

// SetCallbackHeader sets a custom header for callback requests.
func (n *Notification) SetCallbackHeader(key, value string) {
	if n.CallbackHeaders == nil {
		n.CallbackHeaders = make(map[string]string)
	}
	n.CallbackHeaders[key] = value
	n.UpdatedAt = time.Now()
}

// SetExpiresAt sets the expiration time for the notification.
func (n *Notification) SetExpiresAt(expiresAt time.Time) {
	n.ExpiresAt = &expiresAt
	n.UpdatedAt = time.Now()
}

// SetExpiresDuration sets the expiration time based on a duration from now.
func (n *Notification) SetExpiresDuration(duration time.Duration) {
	expiresAt := time.Now().Add(duration)
	n.ExpiresAt = &expiresAt
	n.UpdatedAt = time.Now()
}
