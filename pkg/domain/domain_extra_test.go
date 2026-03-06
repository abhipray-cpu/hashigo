package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// ---- Attachment tests ----

func TestNewInlineAttachment(t *testing.T) {
	data := []byte{1, 2, 3}
	a, err := domain.NewInlineAttachment("img.png", "image/png", "cid-001", data)
	if err != nil {
		t.Fatalf("NewInlineAttachment() error: %v", err)
	}
	if !a.IsEmbedded() {
		t.Error("IsEmbedded() = false, want true")
	}
	if a.IsURL() {
		t.Error("IsURL() = true, want false")
	}
}

func TestNewInlineAttachment_MissingContentType(t *testing.T) {
	_, err := domain.NewInlineAttachment("img.png", "", "cid-001", []byte{1})
	if err == nil {
		t.Error("expected error for empty content type")
	}
}

func TestAttachment_SizeKB(t *testing.T) {
	a, _ := domain.NewAttachment("file.bin", "application/octet-stream", make([]byte, 1024))
	if got := a.SizeKB(); got != 1.0 {
		t.Errorf("SizeKB() = %v, want 1.0", got)
	}
}

func TestAttachment_SizeMB(t *testing.T) {
	a, _ := domain.NewAttachment("file.bin", "application/octet-stream", make([]byte, 1024*1024))
	if got := a.SizeMB(); got != 1.0 {
		t.Errorf("SizeMB() = %v, want 1.0", got)
	}
}

func TestAttachment_IsEmbedded_False(t *testing.T) {
	a, _ := domain.NewAttachment("doc.pdf", "application/pdf", []byte{1})
	if a.IsEmbedded() {
		t.Error("IsEmbedded() = true for non-inline attachment, want false")
	}
}

// ---- Notification method tests ----

func validRecipient() *domain.Recipient {
	r, _ := domain.NewRecipient("test@example.com", "", "Test User")
	return r
}

func TestNotification_Clone(t *testing.T) {
	n, _ := domain.NewNotification(validRecipient(), "Subject", "Body", domain.ChannelEmail)
	_ = n.SetPriority(domain.PriorityHigh)
	n.SetMetadata("key", "value")

	c := n.Clone()
	if c == n {
		t.Error("Clone() returned same pointer")
	}
	if c.ID != n.ID {
		t.Errorf("Clone() ID mismatch: got %q want %q", c.ID, n.ID)
	}
	// Mutating clone must not affect original
	c.SetMetadata("key", "changed")
	if v, _ := n.GetMetadata("key"); v != "value" {
		t.Error("Clone() mutated original metadata")
	}
}

func TestNotification_Clone_Nil(t *testing.T) {
	var n *domain.Notification
	if c := n.Clone(); c != nil {
		t.Errorf("Clone() of nil = %v, want nil", c)
	}
}

func TestNotification_SetPriority(t *testing.T) {
	n, _ := domain.NewNotification(validRecipient(), "S", "B", domain.ChannelEmail)
	if err := n.SetPriority(domain.PriorityHigh); err != nil {
		t.Fatalf("SetPriority(High) error: %v", err)
	}
	if n.Priority != domain.PriorityHigh {
		t.Errorf("Priority = %v, want High", n.Priority)
	}
}

func TestNotification_SetPriority_Invalid(t *testing.T) {
	n, _ := domain.NewNotification(validRecipient(), "S", "B", domain.ChannelEmail)
	if err := n.SetPriority(domain.Priority(99)); err == nil {
		t.Error("expected error for invalid priority")
	}
}

func TestNotification_SetCallbackHeader(t *testing.T) {
	n, _ := domain.NewNotification(validRecipient(), "S", "B", domain.ChannelEmail)
	n.SetCallbackHeader("X-Custom", "value123")
	if n.CallbackHeaders["X-Custom"] != "value123" {
		t.Errorf("CallbackHeaders[X-Custom] = %q, want value123", n.CallbackHeaders["X-Custom"])
	}
}

func TestNotification_SetExpiresAt(t *testing.T) {
	n, _ := domain.NewNotification(validRecipient(), "S", "B", domain.ChannelEmail)
	exp := time.Now().Add(time.Hour)
	n.SetExpiresAt(exp)
	if n.ExpiresAt == nil {
		t.Fatal("ExpiresAt is nil after SetExpiresAt")
	}
	if !n.ExpiresAt.Equal(exp) {
		t.Errorf("ExpiresAt = %v, want %v", n.ExpiresAt, exp)
	}
}

func TestNotification_SetExpiresDuration(t *testing.T) {
	n, _ := domain.NewNotification(validRecipient(), "S", "B", domain.ChannelEmail)
	n.SetExpiresDuration(2 * time.Hour)
	if n.ExpiresAt == nil {
		t.Fatal("ExpiresAt is nil after SetExpiresDuration")
	}
	if time.Until(*n.ExpiresAt) < time.Hour {
		t.Errorf("ExpiresAt too soon: %v", n.ExpiresAt)
	}
}

func TestNewNotificationWithTemplate_Success(t *testing.T) {
	r := validRecipient()
	n, err := domain.NewNotificationWithTemplate(r, "welcome_tmpl", map[string]interface{}{"name": "Alice"}, domain.ChannelEmail)
	if err != nil {
		t.Fatalf("NewNotificationWithTemplate() error: %v", err)
	}
	if n.TemplateID != "welcome_tmpl" {
		t.Errorf("TemplateID = %q, want welcome_tmpl", n.TemplateID)
	}
	if !n.IsTemplated() {
		t.Error("IsTemplated() = false, want true")
	}
}

func TestNewNotificationWithTemplate_NilRecipient(t *testing.T) {
	_, err := domain.NewNotificationWithTemplate(nil, "tmpl", nil, domain.ChannelEmail)
	if err == nil {
		t.Error("expected error for nil recipient")
	}
}

func TestNewNotificationWithTemplate_EmptyTemplateID(t *testing.T) {
	_, err := domain.NewNotificationWithTemplate(validRecipient(), "", nil, domain.ChannelEmail)
	if err == nil {
		t.Error("expected error for empty template ID")
	}
}

func TestNewNotificationWithTemplate_NilData(t *testing.T) {
	n, err := domain.NewNotificationWithTemplate(validRecipient(), "t1", nil, domain.ChannelEmail)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.TemplateData == nil {
		t.Error("TemplateData should default to empty map, not nil")
	}
}

// ---- Error helper tests ----

func TestGetRetryAfter_WithRetryableError(t *testing.T) {
	inner := errors.New("rate limited")
	re := domain.NewRetryableError(inner, 30)
	secs, ok := domain.GetRetryAfter(re)
	if !ok {
		t.Error("GetRetryAfter() ok = false, want true")
	}
	if secs != 30 {
		t.Errorf("GetRetryAfter() = %d, want 30", secs)
	}
}

func TestGetRetryAfter_NonRetryableError(t *testing.T) {
	_, ok := domain.GetRetryAfter(errors.New("plain error"))
	if ok {
		t.Error("GetRetryAfter() ok = true for non-retryable error, want false")
	}
}
