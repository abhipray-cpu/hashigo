// internal/core/admission/enricher_test.go
package admission

import (
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestEnricher_Enrich_GeneratesID(t *testing.T) {
	enricher := NewEnricher()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.ID == "" {
		t.Error("Enrich() did not generate ID")
	}

	// ULID should be 26 characters
	if len(notif.ID) != 26 {
		t.Errorf("Enrich() ID length = %d, want 26", len(notif.ID))
	}
}

func TestEnricher_Enrich_PreservesExistingID(t *testing.T) {
	enricher := NewEnricher()

	existingID := "01HN6J5K7M8N9P0Q1R2S3T4U5V"
	notif := &domain.Notification{
		ID:      existingID,
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.ID != existingID {
		t.Errorf("Enrich() changed existing ID from %s to %s", existingID, notif.ID)
	}
}

func TestEnricher_Enrich_SetsDefaultPriority(t *testing.T) {
	enricher := NewEnricher()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.Priority != domain.PriorityMedium {
		t.Errorf("Enrich() Priority = %v, want %v", notif.Priority, domain.PriorityMedium)
	}
}

func TestEnricher_Enrich_PreservesExistingPriority(t *testing.T) {
	enricher := NewEnricher()

	notif := &domain.Notification{
		Channel:  domain.ChannelEmail,
		Priority: domain.PriorityHigh,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.Priority != domain.PriorityHigh {
		t.Errorf("Enrich() changed Priority from High to %v", notif.Priority)
	}
}

func TestEnricher_Enrich_SetsDefaultStatus(t *testing.T) {
	enricher := NewEnricher()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.Status != domain.StatusPending {
		t.Errorf("Enrich() Status = %v, want %v", notif.Status, domain.StatusPending)
	}
}

func TestEnricher_Enrich_PreservesExistingStatus(t *testing.T) {
	enricher := NewEnricher()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Status:  domain.StatusRetrying,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.Status != domain.StatusRetrying {
		t.Errorf("Enrich() changed Status from Retrying to %v", notif.Status)
	}
}

func TestEnricher_Enrich_SetsTimestamps(t *testing.T) {
	enricher := NewEnricher()

	before := time.Now()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	after := time.Now()

	if notif.CreatedAt.IsZero() {
		t.Error("Enrich() did not set CreatedAt")
	}

	if notif.UpdatedAt.IsZero() {
		t.Error("Enrich() did not set UpdatedAt")
	}

	// Check CreatedAt is within reasonable range
	if notif.CreatedAt.Before(before) || notif.CreatedAt.After(after) {
		t.Errorf("Enrich() CreatedAt = %v, should be between %v and %v", notif.CreatedAt, before, after)
	}

	// Check UpdatedAt is within reasonable range
	if notif.UpdatedAt.Before(before) || notif.UpdatedAt.After(after) {
		t.Errorf("Enrich() UpdatedAt = %v, should be between %v and %v", notif.UpdatedAt, before, after)
	}
}

func TestEnricher_Enrich_PreservesExistingTimestamps(t *testing.T) {
	enricher := NewEnricher()

	existingCreatedAt := time.Now().Add(-1 * time.Hour)
	existingUpdatedAt := time.Now().Add(-30 * time.Minute)

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject:   "Test",
		Body:      "Test body",
		CreatedAt: existingCreatedAt,
		UpdatedAt: existingUpdatedAt,
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if !notif.CreatedAt.Equal(existingCreatedAt) {
		t.Errorf("Enrich() changed CreatedAt from %v to %v", existingCreatedAt, notif.CreatedAt)
	}

	if !notif.UpdatedAt.Equal(existingUpdatedAt) {
		t.Errorf("Enrich() changed UpdatedAt from %v to %v", existingUpdatedAt, notif.UpdatedAt)
	}
}

func TestEnricher_Enrich_SetsDefaultMaxRetries(t *testing.T) {
	enricher := NewEnricher()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.MaxRetries != 5 {
		t.Errorf("Enrich() MaxRetries = %d, want 5", notif.MaxRetries)
	}
}

func TestEnricher_Enrich_PreservesExistingMaxRetries(t *testing.T) {
	enricher := NewEnricher()

	notif := &domain.Notification{
		Channel:    domain.ChannelEmail,
		MaxRetries: 10,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.MaxRetries != 10 {
		t.Errorf("Enrich() changed MaxRetries from 10 to %d", notif.MaxRetries)
	}
}

func TestEnricher_Enrich_InitializesRetryCount(t *testing.T) {
	enricher := NewEnricher()

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.RetryCount != 0 {
		t.Errorf("Enrich() RetryCount = %d, want 0", notif.RetryCount)
	}
}

func TestEnricher_Enrich_AllChannels(t *testing.T) {
	enricher := NewEnricher()

	channels := []domain.Channel{
		domain.ChannelEmail,
		domain.ChannelSMS,
		domain.ChannelPush,
		domain.ChannelVoice,
		domain.ChannelInApp,
		domain.ChannelWhatsApp,
		domain.ChannelTelegram,
		domain.ChannelSlack,
		domain.ChannelTeams,
		domain.ChannelDiscord,
		domain.ChannelWebhook,
	}

	for _, channel := range channels {
		t.Run(channel.String(), func(t *testing.T) {
			notif := &domain.Notification{
				Channel: channel,
				Recipient: domain.Recipient{
					Email:          "test@example.com",
					Phone:          "+1234567890",
					DeviceToken:    "abc123",
					UserID:         "user123",
					WebhookURL:     "https://example.com/webhook",
					SlackUserID:    "U123",
					SlackChannel:   "#general",
					TeamsUserID:    "teams@example.com",
					TeamsChannel:   "19:abc@thread",
					DiscordUserID:  "123456789",
					DiscordChannel: "987654321",
					TelegramChatID: "telegram123",
				},
				Body: "Test",
			}

			// Add subject for email
			if channel == domain.ChannelEmail {
				notif.Subject = "Test"
			}

			err := enricher.Enrich(notif)
			if err != nil {
				t.Errorf("Enrich() error for channel %s = %v", channel.String(), err)
				return
			}

			// Verify all default values are set
			if notif.ID == "" {
				t.Errorf("Enrich() did not set ID for channel %s", channel.String())
			}
			if notif.Priority == 0 {
				t.Errorf("Enrich() did not set Priority for channel %s", channel.String())
			}
			if notif.Status == 0 {
				t.Errorf("Enrich() did not set Status for channel %s", channel.String())
			}
			if notif.CreatedAt.IsZero() {
				t.Errorf("Enrich() did not set CreatedAt for channel %s", channel.String())
			}
			if notif.UpdatedAt.IsZero() {
				t.Errorf("Enrich() did not set UpdatedAt for channel %s", channel.String())
			}
			if notif.MaxRetries == 0 {
				t.Errorf("Enrich() did not set MaxRetries for channel %s", channel.String())
			}
		})
	}
}

func TestEnricher_Enrich_NilNotification(t *testing.T) {
	enricher := NewEnricher()

	err := enricher.Enrich(nil)
	if err == nil {
		t.Error("Enrich() expected error for nil notification, got nil")
	}
}

func TestEnricher_Enrich_GeneratesUniqueIDs(t *testing.T) {
	enricher := NewEnricher()

	ids := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		notif := &domain.Notification{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test@example.com",
			},
			Subject: "Test",
			Body:    "Test body",
		}

		err := enricher.Enrich(notif)
		if err != nil {
			t.Fatalf("Enrich() unexpected error = %v", err)
		}

		if ids[notif.ID] {
			t.Errorf("Enrich() generated duplicate ID: %s", notif.ID)
		}
		ids[notif.ID] = true
	}

	if len(ids) != 1000 {
		t.Errorf("Enrich() generated %d unique IDs, want 1000", len(ids))
	}
}

func TestEnricher_Enrich_WithCustomDefaults(t *testing.T) {
	// Test that enricher can be configured with custom defaults
	enricher := NewEnricherWithDefaults(domain.PriorityLow, 3)

	notif := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test body",
	}

	err := enricher.Enrich(notif)
	if err != nil {
		t.Fatalf("Enrich() unexpected error = %v", err)
	}

	if notif.Priority != domain.PriorityLow {
		t.Errorf("Enrich() Priority = %v, want %v", notif.Priority, domain.PriorityLow)
	}

	if notif.MaxRetries != 3 {
		t.Errorf("Enrich() MaxRetries = %d, want 3", notif.MaxRetries)
	}
}
