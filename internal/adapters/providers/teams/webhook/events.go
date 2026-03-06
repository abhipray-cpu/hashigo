package webhook

import (
	"encoding/json"
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// NewWebhookMessageCard creates a MessageCard format message from a notification
func NewWebhookMessageCard(notification *domain.Notification, themeColor string) (*WebhookMessage, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification cannot be nil")
	}

	message := &WebhookMessage{
		Type:       "MessageCard",
		Context:    "http://schema.org/extensions",
		ThemeColor: themeColor,
		Summary:    notification.Subject,
		Title:      notification.Subject,
		Text:       notification.Body,
	}

	// Add metadata as facts
	if len(notification.Metadata) > 0 {
		section := MessageCardSection{
			Facts: []MessageCardFact{},
		}

		for key, value := range notification.Metadata {
			// Skip internal routing keys
			if key == "url" {
				continue
			}
			section.Facts = append(section.Facts, MessageCardFact{
				Name:  key,
				Value: value,
			})
		}

		if len(section.Facts) > 0 {
			message.Sections = []MessageCardSection{section}
		}
	}

	// Add action button if URL is provided
	if url, ok := notification.Metadata["url"]; ok && url != "" {
		message.Actions = []MessageCardAction{
			{
				Type: "OpenUri",
				Name: "View Details",
				Targets: []MessageCardActionTarget{
					{
						OS:  "default",
						URI: url,
					},
				},
			},
		}
	}

	return message, nil
}

// NewWebhookAdaptiveCard creates an Adaptive Card format message from a notification
func NewWebhookAdaptiveCard(notification *domain.Notification) (*WebhookMessage, error) {
	if notification == nil {
		return nil, fmt.Errorf("notification cannot be nil")
	}

	cardBody := []interface{}{}

	// Add title
	if notification.Subject != "" {
		cardBody = append(cardBody, map[string]interface{}{
			"type":   "TextBlock",
			"text":   notification.Subject,
			"size":   "Large",
			"weight": "Bolder",
			"wrap":   true,
		})
	}

	// Add body text
	if notification.Body != "" {
		cardBody = append(cardBody, map[string]interface{}{
			"type": "TextBlock",
			"text": notification.Body,
			"wrap": true,
		})
	}

	// Add metadata as facts
	if len(notification.Metadata) > 0 {
		facts := []map[string]string{}
		for key, value := range notification.Metadata {
			// Skip internal routing keys
			if key == "url" {
				continue
			}
			facts = append(facts, map[string]string{
				"title": key,
				"value": value,
			})
		}

		if len(facts) > 0 {
			cardBody = append(cardBody, map[string]interface{}{
				"type":  "FactSet",
				"facts": facts,
			})
		}
	}

	card := map[string]interface{}{
		"type":    "AdaptiveCard",
		"version": "1.4",
		"body":    cardBody,
	}

	// Add action button if URL is provided
	if url, ok := notification.Metadata["url"]; ok && url != "" {
		card["actions"] = []interface{}{
			map[string]interface{}{
				"type":  "Action.OpenUrl",
				"title": "View Details",
				"url":   url,
			},
		}
	}

	message := &WebhookMessage{
		Type: "message",
		Attachments: []WebhookAttachment{
			{
				ContentType: "application/vnd.microsoft.card.adaptive",
				Content:     card,
			},
		},
	}

	return message, nil
}

// ToJSON serializes the webhook message to JSON
func (m *WebhookMessage) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// FromJSON deserializes a webhook message from JSON
func (m *WebhookMessage) FromJSON(data []byte) error {
	return json.Unmarshal(data, m)
}
