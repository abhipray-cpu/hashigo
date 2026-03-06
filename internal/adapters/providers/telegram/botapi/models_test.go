package botapi

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTelegramMessage_MarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		msg     TelegramMessage
		wantKey string
		wantVal string
	}{
		{
			name: "basic text message",
			msg: TelegramMessage{
				ChatID: "123456",
				Text:   "Hello World",
			},
			wantKey: "chat_id",
			wantVal: "123456",
		},
		{
			name: "message with HTML parse mode",
			msg: TelegramMessage{
				ChatID:    "@testuser",
				Text:      "<b>Bold</b> text",
				ParseMode: "HTML",
			},
			wantKey: "parse_mode",
			wantVal: "HTML",
		},
		{
			name: "message with inline keyboard",
			msg: TelegramMessage{
				ChatID: "123",
				Text:   "Choose an option",
				ReplyMarkup: &InlineKeyboard{
					InlineKeyboard: [][]InlineKeyboardButton{
						{
							{Text: "Option 1", URL: "https://example.com"},
						},
					},
				},
			},
			wantKey: "reply_markup",
			wantVal: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.msg)
			if err != nil {
				t.Errorf("Marshal() error = %v", err)
				return
			}

			var result map[string]interface{}
			if err := json.Unmarshal(data, &result); err != nil {
				t.Errorf("Unmarshal() error = %v", err)
				return
			}

			if tt.wantVal != "" {
				if got, ok := result[tt.wantKey].(string); !ok || got != tt.wantVal {
					t.Errorf("got %s = %v, want %v", tt.wantKey, got, tt.wantVal)
				}
			} else {
				if _, ok := result[tt.wantKey]; !ok {
					t.Errorf("missing key %s in marshaled JSON", tt.wantKey)
				}
			}
		})
	}
}

func TestTelegramResponse_IsSuccess(t *testing.T) {
	tests := []struct {
		name     string
		response TelegramResponse
		want     bool
	}{
		{
			name: "successful response",
			response: TelegramResponse{
				OK: true,
			},
			want: true,
		},
		{
			name: "failed response",
			response: TelegramResponse{
				OK:          false,
				ErrorCode:   400,
				Description: "Bad Request",
			},
			want: false,
		},
		{
			name: "default response",
			response: TelegramResponse{
				OK: false,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.response.IsSuccess(); got != tt.want {
				t.Errorf("IsSuccess() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInlineKeyboardButton_MarshalJSON(t *testing.T) {
	tests := []struct {
		name   string
		button InlineKeyboardButton
		want   map[string]interface{}
	}{
		{
			name: "button with URL",
			button: InlineKeyboardButton{
				Text: "Visit",
				URL:  "https://example.com",
			},
			want: map[string]interface{}{
				"text": "Visit",
				"url":  "https://example.com",
			},
		},
		{
			name: "button with callback data",
			button: InlineKeyboardButton{
				Text:         "Click Me",
				CallbackData: "action_clicked",
			},
			want: map[string]interface{}{
				"text":          "Click Me",
				"callback_data": "action_clicked",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.button)
			if err != nil {
				t.Errorf("Marshal() error = %v", err)
				return
			}

			var result map[string]interface{}
			if err := json.Unmarshal(data, &result); err != nil {
				t.Errorf("Unmarshal() error = %v", err)
				return
			}

			for key, wantVal := range tt.want {
				if got, ok := result[key]; !ok || got != wantVal {
					t.Errorf("got %s = %v, want %v", key, got, wantVal)
				}
			}
		})
	}
}

func TestTelegramMetrics(t *testing.T) {
	now := time.Now()
	metrics := TelegramMetrics{
		TotalMessages:   100,
		SentMessages:    95,
		FailedMessages:  5,
		AverageLatency:  150 * time.Millisecond,
		RateLimitHits:   2,
		LastMessageTime: now,
	}

	if metrics.TotalMessages != 100 {
		t.Errorf("TotalMessages = %d, want 100", metrics.TotalMessages)
	}

	if metrics.SentMessages != 95 {
		t.Errorf("SentMessages = %d, want 95", metrics.SentMessages)
	}

	if metrics.FailedMessages != 5 {
		t.Errorf("FailedMessages = %d, want 5", metrics.FailedMessages)
	}

	if metrics.AverageLatency != 150*time.Millisecond {
		t.Errorf("AverageLatency = %v, want 150ms", metrics.AverageLatency)
	}

	if metrics.RateLimitHits != 2 {
		t.Errorf("RateLimitHits = %d, want 2", metrics.RateLimitHits)
	}

	if metrics.LastMessageTime != now {
		t.Errorf("LastMessageTime = %v, want %v", metrics.LastMessageTime, now)
	}
}

func TestInlineKeyboard(t *testing.T) {
	markup := &InlineKeyboard{
		InlineKeyboard: [][]InlineKeyboardButton{
			{
				{Text: "Button 1", URL: "https://example.com/1"},
				{Text: "Button 2", URL: "https://example.com/2"},
			},
			{
				{Text: "Button 3", CallbackData: "action_3"},
			},
		},
	}

	data, err := json.Marshal(markup)
	if err != nil {
		t.Errorf("Marshal() error = %v", err)
		return
	}

	var result InlineKeyboard
	if err := json.Unmarshal(data, &result); err != nil {
		t.Errorf("Unmarshal() error = %v", err)
		return
	}

	if len(result.InlineKeyboard) != 2 {
		t.Errorf("InlineKeyboard rows = %d, want 2", len(result.InlineKeyboard))
	}

	if len(result.InlineKeyboard[0]) != 2 {
		t.Errorf("InlineKeyboard[0] buttons = %d, want 2", len(result.InlineKeyboard[0]))
	}

	if result.InlineKeyboard[0][0].Text != "Button 1" {
		t.Errorf("Button text = %s, want Button 1", result.InlineKeyboard[0][0].Text)
	}
}
