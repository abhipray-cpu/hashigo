package telebot

import (
	"context"
	"testing"
	"time"
)

func TestTelebotClient_HandleCallback(t *testing.T) {
	cfg := testConfig()
	client := NewTelebotClient(cfg)

	called := false
	client.HandleCallback("btn_*", func(q *CallbackQuery) error {
		called = true
		return nil
	})

	if len(client.callbackHandlers) != 1 {
		t.Errorf("expected 1 handler, got %d", len(client.callbackHandlers))
	}
	_ = called
}

func TestTelebotClient_HandleCallback_MultiplePatterns(t *testing.T) {
	cfg := testConfig()
	client := NewTelebotClient(cfg)

	client.HandleCallback("ack_*", func(q *CallbackQuery) error { return nil })
	client.HandleCallback("dismiss_*", func(q *CallbackQuery) error { return nil })

	if len(client.callbackHandlers) != 2 {
		t.Errorf("expected 2 handlers, got %d", len(client.callbackHandlers))
	}
}

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		pattern string
		data    string
		want    bool
	}{
		{"ack_*", "ack_123", true},
		{"ack_*", "dismiss_123", false},
		{"exact", "exact", true},
		{"exact", "other", false},
		{"", "anything", false},
		{"ack_*", "ac", false},
	}
	for _, tt := range tests {
		got := matchPattern(tt.pattern, tt.data)
		if got != tt.want {
			t.Errorf("matchPattern(%q, %q) = %v, want %v", tt.pattern, tt.data, got, tt.want)
		}
	}
}

func TestTelebotClient_ProcessCallback_ExactMatch(t *testing.T) {
	cfg := testConfig()
	client := NewTelebotClient(cfg)

	var called bool
	client.HandleCallback("btn_click", func(q *CallbackQuery) error {
		called = true
		return nil
	})

	query := &CallbackQuery{ID: "q1", Data: "btn_click"}
	err := client.processCallback(query)
	if err != nil {
		t.Errorf("processCallback() unexpected error: %v", err)
	}
	if !called {
		t.Error("handler was not called")
	}
}

func TestTelebotClient_ProcessCallback_PatternMatch(t *testing.T) {
	cfg := testConfig()
	client := NewTelebotClient(cfg)

	var called bool
	client.HandleCallback("ack_*", func(q *CallbackQuery) error {
		called = true
		return nil
	})

	query := &CallbackQuery{ID: "q2", Data: "ack_42"}
	err := client.processCallback(query)
	if err != nil {
		t.Errorf("processCallback() pattern match unexpected error: %v", err)
	}
	if !called {
		t.Error("handler was not called via pattern match")
	}
}

func TestTelebotClient_ProcessCallback_NoHandler(t *testing.T) {
	cfg := testConfig()
	client := NewTelebotClient(cfg)

	query := &CallbackQuery{ID: "q3", Data: "unknown_action"}
	err := client.processCallback(query)
	if err == nil {
		t.Error("expected error for unregistered callback, got nil")
	}
}

func TestTelebotClient_StartPolling(t *testing.T) {
	cfg := testConfig()
	cfg.EnableWebhook = false
	client := NewTelebotClient(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	err := client.Start(ctx)
	if err != nil {
		t.Fatalf("Start() unexpected error: %v", err)
	}

	if !client.isRunning.Load() {
		t.Error("expected isRunning=true after Start()")
	}
}

func TestTelebotClient_StartPolling_AlreadyRunning(t *testing.T) {
	cfg := testConfig()
	cfg.EnableWebhook = false
	client := NewTelebotClient(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_ = client.Start(ctx)
	err := client.Start(ctx)
	if err == nil {
		t.Error("expected error for already-running client")
	}
}

func TestTelebotClient_StartWebhook(t *testing.T) {
	cfg := testConfig()
	cfg.EnableWebhook = true
	cfg.WebhookURL = "https://example.com/webhook"
	client := NewTelebotClient(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	err := client.Start(ctx)
	if err != nil {
		t.Fatalf("startWebhook() unexpected error: %v", err)
	}
}

func TestTelebotClient_StartWebhook_NoURL(t *testing.T) {
	cfg := testConfig()
	cfg.EnableWebhook = true
	cfg.WebhookURL = ""
	client := NewTelebotClient(cfg)

	err := client.Start(context.Background())
	if err == nil {
		t.Error("expected error for missing webhook URL")
	}
}

func TestTelebotClient_StartWebhook_CancelledContext(t *testing.T) {
	cfg := testConfig()
	cfg.EnableWebhook = true
	cfg.WebhookURL = "https://example.com/webhook"
	client := NewTelebotClient(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := client.Start(ctx)
	if err == nil {
		t.Error("expected error for already-cancelled context")
	}
}

func TestTelebotClient_Stop(t *testing.T) {
	cfg := testConfig()
	cfg.EnableWebhook = false
	client := NewTelebotClient(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_ = client.Start(ctx)
	time.Sleep(20 * time.Millisecond)

	err := client.Stop()
	if err != nil {
		t.Errorf("Stop() unexpected error: %v", err)
	}
}

func TestTelebotClient_Stop_NotRunning(t *testing.T) {
	cfg := testConfig()
	client := NewTelebotClient(cfg)

	err := client.Stop()
	if err == nil {
		t.Error("expected error for stopping non-running client")
	}
}

func TestProvider_Start_Stop(t *testing.T) {
	cfg := testConfig()
	cfg.EnableWebhook = false
	provider, err := NewProvider(cfg)
	if err != nil {
		t.Fatalf("NewProvider() error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	if err := provider.Start(ctx); err != nil {
		t.Fatalf("provider.Start() error: %v", err)
	}

	time.Sleep(20 * time.Millisecond)

	if err := provider.Stop(); err != nil {
		t.Errorf("provider.Stop() error: %v", err)
	}
}

func TestProvider_HandleCallback(t *testing.T) {
	cfg := testConfig()
	provider, err := NewProvider(cfg)
	if err != nil {
		t.Fatalf("NewProvider() error: %v", err)
	}

	provider.HandleCallback("test_*", func(q *CallbackQuery) error { return nil })
}
