// internal/core/admission/pipeline_test.go
package admission

import (
	"fmt"
	"strings"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestPipeline_Process_FullFlow(t *testing.T) {
	pipeline := NewPipeline()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "  test@example.com  ", // Has whitespace
		},
		Subject: "  Test Subject  ", // Has whitespace
		Body:    "  Test Body  ",    // Has whitespace
		// Missing: ID, Priority, Status, Timestamps, MaxRetries
	}

	err := pipeline.Process(notif)
	if err != nil {
		t.Fatalf("Process() unexpected error = %v", err)
	}

	// Verify sanitization happened (whitespace trimmed)
	if notif.Recipient.Email != "test@example.com" {
		t.Errorf("Email not sanitized: got %q", notif.Recipient.Email)
	}
	if notif.Subject != "Test Subject" {
		t.Errorf("Subject not sanitized: got %q", notif.Subject)
	}
	if notif.Body != "Test Body" {
		t.Errorf("Body not sanitized: got %q", notif.Body)
	}

	// Verify enrichment happened (defaults added)
	if notif.ID == "" {
		t.Error("ID not enriched")
	}
	if notif.Priority != domain.PriorityMedium {
		t.Errorf("Priority not enriched: got %v", notif.Priority)
	}
	if notif.Status != domain.StatusPending {
		t.Errorf("Status not enriched: got %v", notif.Status)
	}
	if notif.CreatedAt.IsZero() {
		t.Error("CreatedAt not enriched")
	}
	if notif.MaxRetries != 5 {
		t.Errorf("MaxRetries not enriched: got %d", notif.MaxRetries)
	}

	// Verify validation passed (no error means valid)
	// Email format is valid, subject and body present
}

func TestPipeline_Process_ValidationFailure(t *testing.T) {
	pipeline := NewPipeline()

	// Missing required email field
	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Phone: "+1234567890", // Wrong field for email channel
		},
		Subject: "Test",
		Body:    "Test",
	}

	err := pipeline.Process(notif)
	if err == nil {
		t.Fatal("Process() expected validation error, got nil")
	}

	if !strings.Contains(err.Error(), "email address required") {
		t.Errorf("Process() error = %v, want error containing 'email address required'", err)
	}
}

func TestPipeline_Process_InvalidEmail(t *testing.T) {
	pipeline := NewPipeline()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "invalid-email", // Invalid format
		},
		Subject: "Test",
		Body:    "Test",
	}

	err := pipeline.Process(notif)
	if err == nil {
		t.Fatal("Process() expected validation error, got nil")
	}

	if !strings.Contains(err.Error(), "invalid email format") {
		t.Errorf("Process() error = %v, want error containing 'invalid email format'", err)
	}
}

func TestPipeline_Process_NilNotification(t *testing.T) {
	pipeline := NewPipeline()

	err := pipeline.Process(nil)
	if err == nil {
		t.Fatal("Process() expected error for nil notification, got nil")
	}
}

func TestPipeline_Process_AllChannels(t *testing.T) {
	pipeline := NewPipeline()

	channels := []struct {
		channel   domain.Channel
		recipient domain.Recipient
		subject   string
		body      string
	}{
		{
			channel: domain.ChannelEmail,
			recipient: domain.Recipient{
				Email: "test@example.com",
			},
			subject: "Test",
			body:    "Test body",
		},
		{
			channel: domain.ChannelSMS,
			recipient: domain.Recipient{
				Phone: "+1234567890",
			},
			body: "SMS body",
		},
		{
			channel: domain.ChannelPush,
			recipient: domain.Recipient{
				DeviceToken: strings.Repeat("a", 140),
			},
			subject: "Push title",
			body:    "Push body",
		},
		{
			channel: domain.ChannelVoice,
			recipient: domain.Recipient{
				Phone: "+1234567890",
			},
			body: "Voice message",
		},
		{
			channel: domain.ChannelInApp,
			recipient: domain.Recipient{
				UserID: "user123",
			},
			body: "InApp message",
		},
		{
			channel: domain.ChannelWhatsApp,
			recipient: domain.Recipient{
				Phone: "+1234567890",
			},
			body: "WhatsApp message",
		},
		{
			channel: domain.ChannelTelegram,
			recipient: domain.Recipient{
				TelegramChatID: "123456789",
			},
			body: "Telegram message",
		},
		{
			channel: domain.ChannelSlack,
			recipient: domain.Recipient{
				SlackUserID: "U123456",
			},
			body: "Slack message",
		},
		{
			channel: domain.ChannelTeams,
			recipient: domain.Recipient{
				TeamsUserID: "teams@example.com",
			},
			body: "Teams message",
		},
		{
			channel: domain.ChannelDiscord,
			recipient: domain.Recipient{
				DiscordUserID: "123456789",
			},
			body: "Discord message",
		},
		{
			channel: domain.ChannelWebhook,
			recipient: domain.Recipient{
				WebhookURL: "https://example.com/webhook",
			},
			body: "Webhook payload",
		},
	}

	for _, tc := range channels {
		t.Run(tc.channel.String(), func(t *testing.T) {
			notif := &domain.Notification{
				Channel:   tc.channel,
				Recipient: tc.recipient,
				Subject:   tc.subject,
				Body:      tc.body,
			}

			err := pipeline.Process(notif)
			if err != nil {
				t.Errorf("Process() error for channel %s = %v", tc.channel.String(), err)
			}

			// Verify pipeline stages executed
			if notif.ID == "" {
				t.Errorf("ID not set for channel %s", tc.channel.String())
			}
			if notif.Priority == 0 {
				t.Errorf("Priority not set for channel %s", tc.channel.String())
			}
			if notif.Status == 0 {
				t.Errorf("Status not set for channel %s", tc.channel.String())
			}
		})
	}
}

func TestPipeline_Process_HTMLSanitization(t *testing.T) {
	pipeline := NewPipeline()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject:  "Test",
		Body:     "Plain text",
		BodyHTML: "<p>Safe</p><script>alert('xss')</script>",
	}

	err := pipeline.Process(notif)
	if err != nil {
		t.Fatalf("Process() unexpected error = %v", err)
	}

	// Verify dangerous HTML was removed
	if strings.Contains(notif.BodyHTML, "<script>") {
		t.Errorf("BodyHTML still contains script tag: %q", notif.BodyHTML)
	}
	if strings.Contains(notif.BodyHTML, "alert") {
		t.Errorf("BodyHTML still contains script content: %q", notif.BodyHTML)
	}
}

func TestPipeline_Process_ExecutionOrder(t *testing.T) {
	// Test that stages execute in correct order: sanitize -> enrich -> validate
	pipeline := NewPipeline()

	notif := &domain.Notification{
		Channel: domain.ChannelSMS,
		Recipient: domain.Recipient{
			Phone: "  +1234567890  ", // Has whitespace (will be sanitized)
		},
		Body: "  <p>SMS</p>  ", // Has HTML and whitespace (will be sanitized)
	}

	err := pipeline.Process(notif)
	if err != nil {
		t.Fatalf("Process() unexpected error = %v", err)
	}

	// After sanitize: phone trimmed, HTML removed from body
	if strings.Contains(notif.Body, "<p>") || strings.Contains(notif.Body, "</p>") {
		t.Errorf("Body still contains HTML: %q", notif.Body)
	}

	// After enrich: ID generated, defaults set
	if notif.ID == "" {
		t.Error("ID not generated after enrichment")
	}

	// After validate: no error means validation passed with sanitized data
	if notif.Recipient.Phone != "+1234567890" {
		t.Errorf("Phone not properly sanitized: got %q", notif.Recipient.Phone)
	}
}

func TestPipeline_WithCustomComponents(t *testing.T) {
	// Test extensibility: custom components
	customEnricher := NewEnricherWithDefaults(domain.PriorityHigh, 10)
	pipeline := NewPipelineWithComponents(
		NewSanitizer(),
		customEnricher,
		NewValidator(),
	)

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	err := pipeline.Process(notif)
	if err != nil {
		t.Fatalf("Process() unexpected error = %v", err)
	}

	// Verify custom enricher defaults were applied
	if notif.Priority != domain.PriorityHigh {
		t.Errorf("Priority = %v, want High (custom default)", notif.Priority)
	}
	if notif.MaxRetries != 10 {
		t.Errorf("MaxRetries = %d, want 10 (custom default)", notif.MaxRetries)
	}
}

func TestPipeline_ProcessBatch(t *testing.T) {
	pipeline := NewPipeline()

	notifications := []*domain.Notification{
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test1@example.com",
			},
			Subject: "Test 1",
			Body:    "Body 1",
		},
		{
			Channel: domain.ChannelSMS,
			Recipient: domain.Recipient{
				Phone: "+1234567890",
			},
			Body: "SMS 1",
		},
		{
			Channel: domain.ChannelPush,
			Recipient: domain.Recipient{
				DeviceToken: strings.Repeat("a", 140),
			},
			Subject: "Push 1",
			Body:    "Push body 1",
		},
	}

	errors := pipeline.ProcessBatch(notifications)

	// All should succeed (check if any errors are non-nil)
	hasErrors := false
	for i, err := range errors {
		if err != nil {
			hasErrors = true
			t.Errorf("ProcessBatch() error at index %d: %v", i, err)
		}
	}

	if hasErrors {
		t.Fatal("ProcessBatch() had errors, see above")
	}

	// Verify all were processed
	for i, notif := range notifications {
		if notif.ID == "" {
			t.Errorf("Notification %d: ID not set", i)
		}
		if notif.Priority == 0 {
			t.Errorf("Notification %d: Priority not set", i)
		}
	}
}

func TestPipeline_ProcessBatch_PartialFailure(t *testing.T) {
	pipeline := NewPipeline()

	notifications := []*domain.Notification{
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "valid@example.com",
			},
			Subject: "Test",
			Body:    "Body",
		},
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "invalid-email", // Invalid
			},
			Subject: "Test",
			Body:    "Body",
		},
		{
			Channel: domain.ChannelSMS,
			Recipient: domain.Recipient{
				Phone: "+1234567890",
			},
			Body: "SMS",
		},
	}

	errors := pipeline.ProcessBatch(notifications)

	if len(errors) != 3 {
		t.Fatalf("ProcessBatch() returned %d errors, want 3", len(errors))
	}

	// First should succeed
	if errors[0] != nil {
		t.Errorf("Notification 0 should succeed, got error: %v", errors[0])
	}

	// Second should fail
	if errors[1] == nil {
		t.Error("Notification 1 should fail validation, got nil")
	}

	// Third should succeed
	if errors[2] != nil {
		t.Errorf("Notification 2 should succeed, got error: %v", errors[2])
	}

	// First and third should be enriched
	if notifications[0].ID == "" {
		t.Error("Notification 0: ID not set")
	}
	if notifications[2].ID == "" {
		t.Error("Notification 2: ID not set")
	}

	// Second should not be enriched (failed validation)
	// But it will be enriched because enrichment happens before validation
	// This is expected behavior
}

// MockStage for testing stage ordering
type mockStage struct {
	name     string
	executed *[]string
}

func (m *mockStage) Execute(n *domain.Notification) error {
	*m.executed = append(*m.executed, m.name)
	return nil
}

func TestPipeline_StageOrdering(t *testing.T) {
	executed := []string{}

	pipeline := &Pipeline{
		stages: []PipelineStage{
			&mockStage{name: "stage1", executed: &executed},
			&mockStage{name: "stage2", executed: &executed},
			&mockStage{name: "stage3", executed: &executed},
		},
	}

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	err := pipeline.Process(notif)
	if err != nil {
		t.Fatalf("Process() unexpected error = %v", err)
	}

	if len(executed) != 3 {
		t.Fatalf("Expected 3 stages executed, got %d", len(executed))
	}

	if executed[0] != "stage1" || executed[1] != "stage2" || executed[2] != "stage3" {
		t.Errorf("Stages executed in wrong order: %v", executed)
	}
}

// ErrorStage for testing error handling
type errorStage struct {
	err error
}

func (e *errorStage) Execute(n *domain.Notification) error {
	return e.err
}

func TestPipeline_StageErrorHandling(t *testing.T) {
	expectedErr := fmt.Errorf("stage error")

	pipeline := &Pipeline{
		stages: []PipelineStage{
			&errorStage{err: expectedErr},
		},
	}

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	err := pipeline.Process(notif)
	if err == nil {
		t.Fatal("Process() expected error, got nil")
	}

	if err != expectedErr {
		t.Errorf("Process() error = %v, want %v", err, expectedErr)
	}
}
