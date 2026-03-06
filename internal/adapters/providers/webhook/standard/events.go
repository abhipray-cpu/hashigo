package standard

import (
	"errors"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// NewWebhookPayload creates a webhook payload from a domain notification
func NewWebhookPayload(notification *domain.Notification) (*WebhookPayload, error) {
	if notification == nil {
		return nil, errors.New("notification cannot be nil")
	}

	payload := &WebhookPayload{
		Title:     notification.Subject,
		Message:   notification.Body,
		Priority:  getPriorityString(notification.Priority),
		Timestamp: notification.CreatedAt,
		Data:      make(map[string]interface{}),
	}

	// Add metadata
	if notification.Metadata != nil {
		for key, value := range notification.Metadata {
			payload.Data[key] = value
		}
	}

	// Add notification info
	payload.Data["notification_id"] = notification.ID
	payload.Data["channel"] = notification.Channel.String()
	payload.Data["recipient"] = notification.Recipient.GetIdentifier()

	// Add recipient name if available
	if notification.Recipient.Name != "" {
		payload.Data["recipient_name"] = notification.Recipient.Name
	}

	return payload, nil
}

// NewHealthCheckPayload creates a minimal health check payload
func NewHealthCheckPayload() *WebhookPayload {
	return &WebhookPayload{
		Message:   "Health check",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"health_check": true,
		},
	}
}
