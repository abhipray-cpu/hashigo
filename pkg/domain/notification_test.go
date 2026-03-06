package domain_test

import (
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestNewNotification(t *testing.T) {
	validRecipient, _ := domain.NewRecipient("user@example.com", "", "Test User")

	tests := []struct {
		name      string
		recipient *domain.Recipient
		subject   string
		body      string
		channel   domain.Channel
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "Valid email notification",
			recipient: validRecipient,
			subject:   "Test Subject",
			body:      "Test Body",
			channel:   domain.ChannelEmail,
			wantErr:   false,
		},
		{
			name:      "Valid with empty subject",
			recipient: validRecipient,
			subject:   "",
			body:      "Test Body",
			channel:   domain.ChannelSMS,
			wantErr:   false,
		},
		{
			name:      "Invalid - nil recipient",
			recipient: nil,
			subject:   "Test",
			body:      "Test Body",
			channel:   domain.ChannelEmail,
			wantErr:   true,
			errMsg:    "recipient is required",
		},
		{
			name:      "Invalid - empty body",
			recipient: validRecipient,
			subject:   "Test",
			body:      "",
			channel:   domain.ChannelEmail,
			wantErr:   true,
			errMsg:    "body is required",
		},
		{
			name:      "Invalid - invalid channel",
			recipient: validRecipient,
			subject:   "Test",
			body:      "Test Body",
			channel:   domain.Channel(99),
			wantErr:   true,
			errMsg:    "invalid channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n, err := domain.NewNotification(tt.recipient, tt.subject, tt.body, tt.channel)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewNotification() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("NewNotification() error = %v, want to contain %v", err.Error(), tt.errMsg)
				}
				return
			}

			// Verify defaults
			if n.ID == "" {
				t.Error("NewNotification() ID should not be empty")
			}
			if n.Status != domain.StatusPending {
				t.Errorf("NewNotification() Status = %v, want %v", n.Status, domain.StatusPending)
			}
			if n.Priority != domain.PriorityMedium {
				t.Errorf("NewNotification() Priority = %v, want %v", n.Priority, domain.PriorityMedium)
			}
			if n.MaxRetries != 3 {
				t.Errorf("NewNotification() MaxRetries = %v, want 3", n.MaxRetries)
			}
			if n.RetryCount != 0 {
				t.Errorf("NewNotification() RetryCount = %v, want 0", n.RetryCount)
			}
			if n.Metadata == nil {
				t.Error("NewNotification() Metadata should not be nil")
			}
			if n.Attachments == nil {
				t.Error("NewNotification() Attachments should not be nil")
			}
			if n.CC == nil {
				t.Error("NewNotification() CC should not be nil")
			}
			if n.BCC == nil {
				t.Error("NewNotification() BCC should not be nil")
			}
			if n.CreatedAt.IsZero() {
				t.Error("NewNotification() CreatedAt should not be zero")
			}
			if n.UpdatedAt.IsZero() {
				t.Error("NewNotification() UpdatedAt should not be zero")
			}
		})
	}
}

func TestNewNotificationWithTemplate(t *testing.T) {
	validRecipient, _ := domain.NewRecipient("user@example.com", "", "Test User")

	tests := []struct {
		name         string
		recipient    *domain.Recipient
		templateID   string
		templateData map[string]interface{}
		channel      domain.Channel
		wantErr      bool
		errMsg       string
	}{
		{
			name:       "Valid template notification",
			recipient:  validRecipient,
			templateID: "welcome-email",
			templateData: map[string]interface{}{
				"name": "John",
			},
			channel: domain.ChannelEmail,
			wantErr: false,
		},
		{
			name:         "Valid with nil template data",
			recipient:    validRecipient,
			templateID:   "simple-template",
			templateData: nil,
			channel:      domain.ChannelEmail,
			wantErr:      false,
		},
		{
			name:       "Invalid - empty template ID",
			recipient:  validRecipient,
			templateID: "",
			channel:    domain.ChannelEmail,
			wantErr:    true,
			errMsg:     "template ID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n, err := domain.NewNotificationWithTemplate(tt.recipient, tt.templateID, tt.templateData, tt.channel)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewNotificationWithTemplate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("NewNotificationWithTemplate() error = %v, want to contain %v", err.Error(), tt.errMsg)
				}
				return
			}

			if n.TemplateID != tt.templateID {
				t.Errorf("Notification.TemplateID = %v, want %v", n.TemplateID, tt.templateID)
			}
			if n.TemplateData == nil {
				t.Error("Notification.TemplateData should not be nil")
			}
		})
	}
}

func TestNotification_Validate(t *testing.T) {
	validRecipient, _ := domain.NewRecipient("user@example.com", "", "Test")
	invalidRecipient := &domain.Recipient{}

	tests := []struct {
		name         string
		notification *domain.Notification
		wantErr      bool
	}{
		{
			name: "Valid notification",
			notification: &domain.Notification{
				ID:        "test-id-123",
				Recipient: *validRecipient,
				Body:      "Test body",
				Channel:   domain.ChannelEmail,
				Priority:  domain.PriorityHigh,
				Status:    domain.StatusPending,
			},
			wantErr: false,
		},
		{
			name: "Valid with template",
			notification: &domain.Notification{
				ID:         "test-id-123",
				Recipient:  *validRecipient,
				TemplateID: "welcome",
				Channel:    domain.ChannelEmail,
				Priority:   domain.PriorityHigh,
				Status:     domain.StatusPending,
			},
			wantErr: false,
		},
		{
			name: "Invalid - empty ID",
			notification: &domain.Notification{
				Recipient: *validRecipient,
				Body:      "Test",
				Channel:   domain.ChannelEmail,
				Priority:  domain.PriorityHigh,
			},
			wantErr: true,
		},
		{
			name: "Invalid - no body or template",
			notification: &domain.Notification{
				ID:        "test-id",
				Recipient: *validRecipient,
				Channel:   domain.ChannelEmail,
				Priority:  domain.PriorityHigh,
			},
			wantErr: true,
		},
		{
			name: "Invalid - invalid recipient",
			notification: &domain.Notification{
				ID:        "test-id",
				Recipient: *invalidRecipient,
				Body:      "Test",
				Channel:   domain.ChannelEmail,
				Priority:  domain.PriorityHigh,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.notification.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Notification.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNotification_AddAttachment(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	att, _ := domain.NewAttachment("test.pdf", "application/pdf", []byte("content"))

	err := n.AddAttachment(*att)
	if err != nil {
		t.Errorf("AddAttachment() error = %v", err)
	}

	if !n.HasAttachments() {
		t.Error("HasAttachments() should return true")
	}

	if len(n.Attachments) != 1 {
		t.Errorf("len(Attachments) = %v, want 1", len(n.Attachments))
	}
}

func TestNotification_AddCC(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	cc := domain.Recipient{Email: "cc@example.com"}
	err := n.AddCC(cc)
	if err != nil {
		t.Errorf("AddCC() error = %v", err)
	}

	if !n.HasCC() {
		t.Error("HasCC() should return true")
	}

	if len(n.CC) != 1 {
		t.Errorf("len(CC) = %v, want 1", len(n.CC))
	}
}

func TestNotification_AddBCC(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	bcc := domain.Recipient{Email: "bcc@example.com"}
	err := n.AddBCC(bcc)
	if err != nil {
		t.Errorf("AddBCC() error = %v", err)
	}

	if !n.HasBCC() {
		t.Error("HasBCC() should return true")
	}

	if len(n.BCC) != 1 {
		t.Errorf("len(BCC) = %v, want 1", len(n.BCC))
	}
}

func TestNotification_IsTemplated(t *testing.T) {
	n1, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	n2, _ := domain.NewNotificationWithTemplate(
		&domain.Recipient{Email: "user@example.com"},
		"welcome",
		nil,
		domain.ChannelEmail,
	)

	if n1.IsTemplated() {
		t.Error("n1.IsTemplated() should return false")
	}

	if !n2.IsTemplated() {
		t.Error("n2.IsTemplated() should return true")
	}
}

func TestNotification_IsExpired(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	// Not expired initially
	if n.IsExpired() {
		t.Error("IsExpired() should return false when no expiration set")
	}

	// Set expiration in the past
	pastTime := time.Now().Add(-1 * time.Hour)
	n.SetExpiration(pastTime)

	if !n.IsExpired() {
		t.Error("IsExpired() should return true when expiration is in the past")
	}

	// Set expiration in the future
	futureTime := time.Now().Add(1 * time.Hour)
	n.SetExpiration(futureTime)

	if n.IsExpired() {
		t.Error("IsExpired() should return false when expiration is in the future")
	}
}

func TestNotification_HasCallback(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	if n.HasCallback() {
		t.Error("HasCallback() should return false when no callback URL set")
	}

	n.CallbackURL = "https://example.com/callback"

	if !n.HasCallback() {
		t.Error("HasCallback() should return true when callback URL is set")
	}
}

func TestNotification_MarkSent(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	n.MarkSent()

	if n.Status != domain.StatusSent {
		t.Errorf("MarkSent() Status = %v, want %v", n.Status, domain.StatusSent)
	}
	if n.SentAt == nil {
		t.Error("MarkSent() SentAt should not be nil")
	}
	if n.Error != "" {
		t.Errorf("MarkSent() Error = %v, want empty", n.Error)
	}
}

func TestNotification_MarkFailed(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	testErr := "connection timeout"
	n.MarkFailed(testErr)

	if n.Status != domain.StatusFailed {
		t.Errorf("MarkFailed() Status = %v, want %v", n.Status, domain.StatusFailed)
	}
	if n.FailedAt == nil {
		t.Error("MarkFailed() FailedAt should not be nil")
	}
	if n.Error != testErr {
		t.Errorf("MarkFailed() Error = %v, want %v", n.Error, testErr)
	}
}

func TestNotification_MarkRetrying(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)
	n.Status = domain.StatusFailed

	n.MarkRetrying()

	if n.Status != domain.StatusRetrying {
		t.Errorf("MarkRetrying() Status = %v, want %v", n.Status, domain.StatusRetrying)
	}
	if n.RetryCount != 1 {
		t.Errorf("MarkRetrying() RetryCount = %v, want 1", n.RetryCount)
	}
}

func TestNotification_MarkDead(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	reason := "max retries exceeded"
	n.MarkDead(reason)

	if n.Status != domain.StatusDead {
		t.Errorf("MarkDead() Status = %v, want %v", n.Status, domain.StatusDead)
	}
	if n.Error != reason {
		t.Errorf("MarkDead() Error = %v, want %v", n.Error, reason)
	}
}

func TestNotification_CanRetry(t *testing.T) {
	tests := []struct {
		name       string
		status     domain.Status
		retryCount int
		maxRetries int
		expired    bool
		want       bool
	}{
		{
			name:       "Can retry - failed with retries left",
			status:     domain.StatusFailed,
			retryCount: 1,
			maxRetries: 3,
			expired:    false,
			want:       true,
		},
		{
			name:       "Cannot retry - max retries reached",
			status:     domain.StatusFailed,
			retryCount: 3,
			maxRetries: 3,
			expired:    false,
			want:       false,
		},
		{
			name:       "Cannot retry - already sent",
			status:     domain.StatusSent,
			retryCount: 0,
			maxRetries: 3,
			expired:    false,
			want:       false,
		},
		{
			name:       "Cannot retry - expired",
			status:     domain.StatusFailed,
			retryCount: 0,
			maxRetries: 3,
			expired:    true,
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := &domain.Notification{
				Status:     tt.status,
				RetryCount: tt.retryCount,
				MaxRetries: tt.maxRetries,
			}
			if tt.expired {
				pastTime := time.Now().Add(-1 * time.Hour)
				n.ExpiresAt = &pastTime
			}
			if got := n.CanRetry(); got != tt.want {
				t.Errorf("Notification.CanRetry() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNotification_IsTerminal(t *testing.T) {
	tests := []struct {
		name   string
		status domain.Status
		want   bool
	}{
		{"Sent is terminal", domain.StatusSent, true},
		{"Dead is terminal", domain.StatusDead, true},
		{"Pending is not terminal", domain.StatusPending, false},
		{"Failed is not terminal", domain.StatusFailed, false},
		{"Retrying is not terminal", domain.StatusRetrying, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := &domain.Notification{Status: tt.status}
			if got := n.IsTerminal(); got != tt.want {
				t.Errorf("Notification.IsTerminal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNotification_Age(t *testing.T) {
	n := &domain.Notification{
		CreatedAt: time.Now().Add(-5 * time.Minute),
	}

	age := n.Age()

	if age < 4*time.Minute || age > 6*time.Minute {
		t.Errorf("Notification.Age() = %v, want approximately 5 minutes", age)
	}
}

func TestNotification_SetMetadata(t *testing.T) {
	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "user@example.com"},
		"Subject",
		"Body",
		domain.ChannelEmail,
	)

	n.SetMetadata("key1", "value1")

	val, ok := n.GetMetadata("key1")
	if !ok {
		t.Error("GetMetadata() should return true for existing key")
	}
	if val != "value1" {
		t.Errorf("GetMetadata() = %v, want value1", val)
	}
}

func TestNotification_SetTemplateData(t *testing.T) {
	n, _ := domain.NewNotificationWithTemplate(
		&domain.Recipient{Email: "user@example.com"},
		"welcome",
		nil,
		domain.ChannelEmail,
	)

	n.SetTemplateData("name", "John")

	val, ok := n.GetTemplateData("name")
	if !ok {
		t.Error("GetTemplateData() should return true for existing key")
	}
	if val != "John" {
		t.Errorf("GetTemplateData() = %v, want John", val)
	}
}
