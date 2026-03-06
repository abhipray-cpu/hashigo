// internal/core/service/notification_service_test.go
package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/core/admission"
	"github.com/abhipray-cpu/hashigo/internal/core/router"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
)

// Mock implementations for testing

type MockQueue struct {
	queues map[domain.Priority][]*domain.Notification
	mu     sync.Mutex
}

func NewMockQueue() *MockQueue {
	return &MockQueue{
		queues: make(map[domain.Priority][]*domain.Notification),
	}
}

func (m *MockQueue) Enqueue(ctx context.Context, priority domain.Priority, n *domain.Notification) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.queues[priority] == nil {
		m.queues[priority] = make([]*domain.Notification, 0)
	}
	m.queues[priority] = append(m.queues[priority], n)
	return nil
}

func (m *MockQueue) Dequeue(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	queue := m.queues[priority]
	if len(queue) == 0 {
		return nil, errors.New("queue empty")
	}
	n := queue[0]
	m.queues[priority] = queue[1:]
	return n, nil
}

func (m *MockQueue) DequeueBlocking(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	return m.Dequeue(ctx, priority)
}

func (m *MockQueue) Peek(ctx context.Context, priority domain.Priority) (*domain.Notification, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	queue := m.queues[priority]
	if len(queue) == 0 {
		return nil, errors.New("queue empty")
	}
	return queue[0], nil
}

func (m *MockQueue) Len(ctx context.Context, priority domain.Priority) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.queues[priority]), nil
}

func (m *MockQueue) Clear(ctx context.Context, priority domain.Priority) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.queues[priority] = nil
	return nil
}

func (m *MockQueue) Close() error {
	return nil
}

func (m *MockQueue) EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, n *domain.Notification) error {
	return m.Enqueue(ctx, priority, n)
}

func (m *MockQueue) DequeueScoped(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error) {
	return m.Dequeue(ctx, priority)
}

func (m *MockQueue) DequeueScopedBlocking(ctx context.Context, scope string, priority domain.Priority) (*domain.Notification, error) {
	return m.DequeueBlocking(ctx, priority)
}

type MockProvider struct {
	name     string
	channels []domain.Channel
	sendErr  error
}

func (m *MockProvider) Name() string {
	return m.name
}

func (m *MockProvider) Send(ctx context.Context, notification *domain.Notification) error {
	return m.sendErr
}

func (m *MockProvider) Support(channel domain.Channel) bool {
	for _, ch := range m.channels {
		if ch == channel {
			return true
		}
	}
	return false
}

func (m *MockProvider) HealthCheck(ctx context.Context) error {
	return nil
}

func setupTestService() (*NotificationService, *router.Registry, *MockQueue) {
	registry := router.NewRegistry()
	healthChecker := router.NewHealthChecker()
	routerInstance := router.NewRouter(registry, healthChecker)
	pipeline := admission.NewPipeline()
	queue := NewMockQueue()

	service := NewNotificationService(
		WithPipeline(pipeline),
		WithRouter(routerInstance),
		WithQueue(queue),
	)

	return service, registry, queue
}

func TestNotificationService_Send_Success(t *testing.T) {
	service, registry, queue := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "  test@example.com  ", // Has whitespace for sanitization
		},
		Subject: "  Test Subject  ",
		Body:    "  Test Body  ",
	}

	id, err := service.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send() unexpected error = %v", err)
	}

	if id == "" {
		t.Error("Send() returned empty ID")
	}

	// Verify admission pipeline ran (ID generated, fields trimmed)
	if notification.ID == "" {
		t.Error("Notification ID not set by admission pipeline")
	}
	if notification.Recipient.Email != "test@example.com" {
		t.Errorf("Email not sanitized: got %q", notification.Recipient.Email)
	}

	// Verify notification was enqueued
	len, _ := queue.Len(context.Background(), notification.Priority)
	if len != 1 {
		t.Errorf("Queue length = %d, want 1", len)
	}
}

func TestNotificationService_Send_NoProvider(t *testing.T) {
	service, _, queue := setupTestService()

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	id, err := service.Send(context.Background(), notification)
	if err == nil {
		t.Fatal("Send() expected error when no provider registered, got nil")
	}

	if id != "" {
		t.Error("Send() should return empty ID when provider not found")
	}

	// Verify notification was NOT enqueued
	len, _ := queue.Len(context.Background(), domain.PriorityMedium)
	if len != 0 {
		t.Error("Queue should be empty when provider not found")
	}
}

func TestNotificationService_SendSync_Success(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	err := service.SendSync(context.Background(), notification)
	if err != nil {
		t.Fatalf("SendSync() unexpected error = %v", err)
	}

	if notification.Status != domain.StatusSent {
		t.Errorf("Status = %v, want %v", notification.Status, domain.StatusSent)
	}
}

func TestNotificationService_SendSync_ProviderError(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
		sendErr:  errors.New("provider error"),
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	err := service.SendSync(context.Background(), notification)
	if err == nil {
		t.Fatal("SendSync() expected error, got nil")
	}
}

func TestNotificationService_SendBatch_Success(t *testing.T) {
	service, registry, queue := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notifications := []*domain.Notification{
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test1@example.com",
			},
			Subject: "Test",
			Body:    "Body",
		},
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test2@example.com",
			},
			Subject: "Test",
			Body:    "Body",
		},
	}

	batchID, err := service.SendBatch(context.Background(), notifications)
	if err != nil {
		t.Fatalf("SendBatch() unexpected error = %v", err)
	}

	if batchID == "" {
		t.Error("SendBatch() returned empty batchID")
	}

	// Verify all notifications were sent
	len, _ := queue.Len(context.Background(), domain.PriorityMedium)
	if len != 2 {
		t.Errorf("Queue length = %d, want 2", len)
	}

	// Verify batch status exists
	batchStatus, err := service.GetBatchStatus(context.Background(), batchID)
	if err != nil {
		t.Fatalf("GetBatchStatus() error = %v", err)
	}

	if batchStatus.TotalCount != 2 {
		t.Errorf("TotalCount = %d, want 2", batchStatus.TotalCount)
	}

	if batchStatus.SentCount != 2 {
		t.Errorf("SentCount = %d, want 2", batchStatus.SentCount)
	}

	if batchStatus.FailedCount != 0 {
		t.Errorf("FailedCount = %d, want 0", batchStatus.FailedCount)
	}
}

func TestNotificationService_GetStatus_Success(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	id, _ := service.Send(context.Background(), notification)

	status, err := service.GetStatus(context.Background(), id)
	if err != nil {
		t.Fatalf("GetStatus() unexpected error = %v", err)
	}

	if status.ID != id {
		t.Errorf("Status ID = %s, want %s", status.ID, id)
	}

	if status.Status != domain.StatusPending {
		t.Errorf("Status = %v, want %v", status.Status, domain.StatusPending)
	}
}

func TestNotificationService_GetStatus_NotFound(t *testing.T) {
	service, _, _ := setupTestService()

	_, err := service.GetStatus(context.Background(), "non-existent-id")
	if err == nil {
		t.Fatal("GetStatus() expected error for non-existent ID, got nil")
	}

	if !errors.Is(err, ErrNotificationNotFound) {
		t.Errorf("Expected ErrNotificationNotFound, got %v", err)
	}
}

func TestNotificationService_Stats(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	_, _ = service.Send(context.Background(), notification)

	stats, err := service.Stats(context.Background())
	if err != nil {
		t.Fatalf("Stats() unexpected error = %v", err)
	}

	if stats.TotalSent != 1 {
		t.Errorf("TotalSent = %d, want 1", stats.TotalSent)
	}
}

func TestNotificationService_Health(t *testing.T) {
	service, _, _ := setupTestService()

	health, err := service.Health(context.Background())
	if err != nil {
		t.Fatalf("Health() unexpected error = %v", err)
	}

	if health.Status != "healthy" {
		t.Errorf("Health status = %s, want healthy", health.Status)
	}

	if !health.Queue.Healthy {
		t.Error("Queue should be healthy")
	}
}

func TestNotificationService_ConcurrentSend(t *testing.T) {
	service, registry, queue := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	numGoroutines := 100
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			notification := &domain.Notification{
				Channel: domain.ChannelEmail,
				Recipient: domain.Recipient{
					Email: "test@example.com",
				},
				Subject: "Test",
				Body:    "Test",
			}
			_, _ = service.Send(context.Background(), notification)
		}()
	}

	wg.Wait()

	len, _ := queue.Len(context.Background(), domain.PriorityMedium)
	if len != numGoroutines {
		t.Errorf("Queue length = %d, want %d", len, numGoroutines)
	}
}

// Additional comprehensive tests

func TestNotificationService_Send_NilNotification(t *testing.T) {
	service, _, _ := setupTestService()

	id, err := service.Send(context.Background(), nil)
	if err == nil {
		t.Fatal("Send() expected error for nil notification, got nil")
	}

	if id != "" {
		t.Error("Send() should return empty ID for nil notification")
	}
}

func TestNotificationService_Send_ContextCancelled(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	id, err := service.Send(ctx, notification)
	if err == nil {
		t.Fatal("Send() expected error for cancelled context, got nil")
	}

	if id != "" {
		t.Error("Send() should return empty ID for cancelled context")
	}
}

func TestNotificationService_Send_ContextTimeout(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	time.Sleep(10 * time.Millisecond) // Ensure timeout

	id, err := service.Send(ctx, notification)
	if err == nil {
		t.Fatal("Send() expected timeout error, got nil")
	}

	if id != "" {
		t.Error("Send() should return empty ID on timeout")
	}
}

func TestNotificationService_SendBatch_NilSlice(t *testing.T) {
	service, _, _ := setupTestService()

	_, err := service.SendBatch(context.Background(), nil)
	if err == nil {
		t.Fatal("SendBatch() expected error for nil slice, got nil")
	}
}

func TestNotificationService_SendBatch_EmptySlice(t *testing.T) {
	service, _, _ := setupTestService()

	_, err := service.SendBatch(context.Background(), []*domain.Notification{})
	if err == nil {
		t.Fatal("SendBatch() expected error for empty slice, got nil")
	}
}

func TestNotificationService_SendBatch_AllFail(t *testing.T) {
	service, _, queue := setupTestService()

	// No provider registered, all should fail
	notifications := []*domain.Notification{
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test1@example.com",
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

	batchID, err := service.SendBatch(context.Background(), notifications)
	if err != nil {
		t.Fatalf("SendBatch() unexpected error = %v", err)
	}

	if batchID == "" {
		t.Error("SendBatch() should return batchID even when all fail")
	}

	// Check batch status
	batchStatus, _ := service.GetBatchStatus(context.Background(), batchID)
	if batchStatus.FailedCount != 2 {
		t.Errorf("FailedCount = %d, want 2", batchStatus.FailedCount)
	}

	len, _ := queue.Len(context.Background(), domain.PriorityMedium)
	if len != 0 {
		t.Error("Queue should be empty when all fail")
	}
}

func TestNotificationService_SendBatch_LargeBatch(t *testing.T) {
	service, registry, queue := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	// Create 1000 notifications
	notifications := make([]*domain.Notification, 1000)
	for i := 0; i < 1000; i++ {
		notifications[i] = &domain.Notification{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test@example.com",
			},
			Subject: "Test",
			Body:    "Body",
		}
	}

	batchID, err := service.SendBatch(context.Background(), notifications)
	if err != nil {
		t.Fatalf("SendBatch() unexpected error = %v", err)
	}

	if batchID == "" {
		t.Error("SendBatch() returned empty batchID")
	}

	len, _ := queue.Len(context.Background(), domain.PriorityMedium)
	if len != 1000 {
		t.Errorf("Queue length = %d, want 1000", len)
	}
}

func TestNotificationService_SendBatch_ContextCancelled(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notifications := []*domain.Notification{
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test@example.com",
			},
			Subject: "Test",
			Body:    "Body",
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := service.SendBatch(ctx, notifications)
	if err == nil {
		t.Fatal("SendBatch() expected error for cancelled context, got nil")
	}
}

func TestNotificationService_Send_AllChannels(t *testing.T) {
	service, registry, queue := setupTestService()

	channels := []struct {
		channel   domain.Channel
		recipient domain.Recipient
		subject   string
		body      string
	}{
		{
			channel:   domain.ChannelEmail,
			recipient: domain.Recipient{Email: "test@example.com"},
			subject:   "Email Test",
			body:      "Email Body",
		},
		{
			channel:   domain.ChannelSMS,
			recipient: domain.Recipient{Phone: "+1234567890"},
			body:      "SMS Body",
		},
		{
			channel:   domain.ChannelPush,
			recipient: domain.Recipient{DeviceToken: strings.Repeat("a", 140)},
			subject:   "Push Title",
			body:      "Push Body",
		},
		{
			channel:   domain.ChannelVoice,
			recipient: domain.Recipient{Phone: "+1234567890"},
			body:      "Voice Message",
		},
		{
			channel:   domain.ChannelInApp,
			recipient: domain.Recipient{UserID: "user123"},
			body:      "InApp Message",
		},
		{
			channel:   domain.ChannelWhatsApp,
			recipient: domain.Recipient{Phone: "+1234567890"},
			body:      "WhatsApp Message",
		},
		{
			channel:   domain.ChannelTelegram,
			recipient: domain.Recipient{TelegramChatID: "123456"},
			body:      "Telegram Message",
		},
		{
			channel:   domain.ChannelSlack,
			recipient: domain.Recipient{SlackUserID: "U123"},
			body:      "Slack Message",
		},
		{
			channel:   domain.ChannelTeams,
			recipient: domain.Recipient{TeamsUserID: "teams@example.com"},
			body:      "Teams Message",
		},
		{
			channel:   domain.ChannelDiscord,
			recipient: domain.Recipient{DiscordUserID: "123456"},
			body:      "Discord Message",
		},
		{
			channel:   domain.ChannelWebhook,
			recipient: domain.Recipient{WebhookURL: "https://example.com/webhook"},
			body:      "Webhook Payload",
		},
	}

	// Register providers for all channels
	for _, ch := range channels {
		provider := &MockProvider{
			name:     "provider-" + ch.channel.String(),
			channels: []domain.Channel{ch.channel},
		}
		_ = registry.Register(ch.channel, provider)
	}

	// Test each channel
	for _, ch := range channels {
		t.Run(ch.channel.String(), func(t *testing.T) {
			notification := &domain.Notification{
				Channel:   ch.channel,
				Recipient: ch.recipient,
				Subject:   ch.subject,
				Body:      ch.body,
			}

			id, err := service.Send(context.Background(), notification)
			if err != nil {
				t.Errorf("Send() error for %s = %v", ch.channel.String(), err)
				return
			}

			if id == "" {
				t.Errorf("Send() returned empty ID for %s", ch.channel.String())
			}

			if notification.ID == "" {
				t.Errorf("Notification ID not set for %s", ch.channel.String())
			}
		})
	}

	// Verify all were enqueued
	totalLen := 0
	for _, priority := range []domain.Priority{domain.PriorityHigh, domain.PriorityMedium, domain.PriorityLow} {
		len, _ := queue.Len(context.Background(), priority)
		totalLen += len
	}
	if totalLen != len(channels) {
		t.Errorf("Queue total length = %d, want %d", totalLen, len(channels))
	}
}

func TestNotificationService_Cancel(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	id, err := service.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	err = service.Cancel(context.Background(), id)
	if err != nil {
		t.Errorf("Cancel() unexpected error = %v", err)
	}
}

func TestNotificationService_Cancel_NotFound(t *testing.T) {
	service, _, _ := setupTestService()

	err := service.Cancel(context.Background(), "non-existent-id")
	if err == nil {
		t.Fatal("Cancel() expected error for non-existent ID, got nil")
	}
}

func TestNotificationService_Retry(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
		Status:  domain.StatusFailed,
	}

	id, err := service.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	err = service.Retry(context.Background(), id)
	if err != nil {
		t.Errorf("Retry() unexpected error = %v", err)
	}
}

func TestNotificationService_Retry_NotFound(t *testing.T) {
	service, _, _ := setupTestService()

	err := service.Retry(context.Background(), "non-existent-id")
	if err == nil {
		t.Fatal("Retry() expected error for non-existent ID, got nil")
	}
}

func TestNotificationService_GetBatchStatus(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notifications := []*domain.Notification{
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test1@example.com",
			},
			Subject: "Test",
			Body:    "Body",
		},
		{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: "test2@example.com",
			},
			Subject: "Test",
			Body:    "Body",
		},
	}

	batchID, err := service.SendBatch(context.Background(), notifications)
	if err != nil {
		t.Fatalf("SendBatch() error = %v", err)
	}

	if batchID == "" {
		t.Fatal("SendBatch() returned empty BatchID")
	}

	status, err := service.GetBatchStatus(context.Background(), batchID)
	if err != nil {
		t.Fatalf("GetBatchStatus() unexpected error = %v", err)
	}

	if status.BatchID != batchID {
		t.Errorf("BatchStatus ID = %s, want %s", status.BatchID, batchID)
	}

	if status.TotalCount != 2 {
		t.Errorf("TotalCount = %d, want 2", status.TotalCount)
	}
}

func TestNotificationService_GetBatchStatus_NotFound(t *testing.T) {
	service, _, _ := setupTestService()

	_, err := service.GetBatchStatus(context.Background(), "non-existent-batch")
	if err == nil {
		t.Fatal("GetBatchStatus() expected error for non-existent batch, got nil")
	}
}

func TestNotificationService_Stats_WithFailures(t *testing.T) {
	service, _, _ := setupTestService()

	// Send without provider (will fail)
	notification := &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "test@example.com",
		},
		Subject: "Test",
		Body:    "Test",
	}

	_, _ = service.Send(context.Background(), notification)

	stats, _ := service.Stats(context.Background())

	if stats.TotalFailed < 1 {
		t.Errorf("TotalFailed = %d, want >= 1", stats.TotalFailed)
	}
}

func TestNotificationService_Health_WithUnhealthyProviders(t *testing.T) {
	service, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	// Make provider unhealthy
	healthChecker := service.router.GetHealthChecker()
	for i := 0; i < 5; i++ {
		healthChecker.RecordFailure(provider, errors.New("error"))
	}

	health, _ := service.Health(context.Background())

	// Health might be degraded, but should still return a status
	if health.Status == "" {
		t.Error("Health() should return a status")
	}
}

// --- HASH-007E: Cancel flag and DLQ-backed Retry tests ---

func setupTestRegistryAndRouter() (*router.Registry, *router.Router) {
	registry := router.NewRegistry()
	healthChecker := router.NewHealthChecker()
	routerInstance := router.NewRouter(registry, healthChecker)
	return registry, routerInstance
}

func setupTestServiceWithQueueAndDLQ(q *MockQueue, dlq outbound.DLQ, reg *router.Registry) *NotificationService {
	healthChecker := router.NewHealthChecker()
	routerInstance := router.NewRouter(reg, healthChecker)
	pipeline := admission.NewPipeline()
	return NewNotificationService(
		WithPipeline(pipeline),
		WithRouter(routerInstance),
		WithQueue(q),
		WithDLQ(dlq),
	)
}

func TestNotificationService_Cancel_SetsIsCancelled(t *testing.T) {
	svc, registry, _ := setupTestService()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}
	_ = registry.Register(domain.ChannelEmail, provider)

	notification := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Test",
		Body:      "Test",
	}

	id, err := svc.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	if svc.IsCancelled(id) {
		t.Fatal("IsCancelled() should be false before Cancel()")
	}

	if err := svc.Cancel(context.Background(), id); err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}

	if !svc.IsCancelled(id) {
		t.Error("IsCancelled() should be true after Cancel()")
	}
}

// mockDLQ is a simple in-memory DLQ for service tests.
type mockDLQStore struct {
	mu    sync.Mutex
	items map[string]*domain.Notification
}

func newMockDLQStore() *mockDLQStore {
	return &mockDLQStore{items: make(map[string]*domain.Notification)}
}

func (d *mockDLQStore) Add(ctx context.Context, n *domain.Notification, reason string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.items[n.ID] = n
	return nil
}

func (d *mockDLQStore) Get(ctx context.Context, id string) (*domain.Notification, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.items[id], nil
}

func (d *mockDLQStore) Remove(ctx context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.items, id)
	return nil
}

func (d *mockDLQStore) List(ctx context.Context, limit, offset int) ([]*domain.Notification, error) {
	return nil, nil
}
func (d *mockDLQStore) ListByChannel(ctx context.Context, ch domain.Channel, limit, offset int) ([]*domain.Notification, error) {
	return nil, nil
}
func (d *mockDLQStore) ListByTimeRange(ctx context.Context, start, end time.Time, limit, offset int) ([]*domain.Notification, error) {
	return nil, nil
}
func (d *mockDLQStore) Count(ctx context.Context) (int, error) { return len(d.items), nil }
func (d *mockDLQStore) CountByChannel(ctx context.Context, ch domain.Channel) (int, error) {
	return 0, nil
}
func (d *mockDLQStore) Retry(ctx context.Context, id string) error { return nil }
func (d *mockDLQStore) Update(ctx context.Context, n *domain.Notification) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.items[n.ID]; !ok {
		return errors.New("not found")
	}
	cp := *n
	d.items[n.ID] = &cp
	return nil
}
func (d *mockDLQStore) Clear(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.items = make(map[string]*domain.Notification)
	return nil
}
func (d *mockDLQStore) Close() error { return nil }

func TestNotificationService_Retry_ReEnqueuesFromDLQ(t *testing.T) {
	q := NewMockQueue()
	dlq := newMockDLQStore()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	reg, _ := setupTestRegistryAndRouter()
	_ = reg.Register(domain.ChannelEmail, provider)

	svc := setupTestServiceWithQueueAndDLQ(q, dlq, reg)

	notification := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Test",
		Body:      "Test",
	}

	id, err := svc.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	// Simulate the notification ending up in the DLQ.
	n, _ := q.Dequeue(context.Background(), domain.PriorityMedium)
	if n == nil {
		// try high priority
		n, _ = q.Dequeue(context.Background(), domain.PriorityHigh)
	}
	if n == nil {
		n = &domain.Notification{ID: id, Channel: domain.ChannelEmail, Priority: domain.PriorityMedium}
	}
	_ = dlq.Add(context.Background(), n, "test failure")

	// Retry should re-enqueue and remove from DLQ.
	if err := svc.Retry(context.Background(), id); err != nil {
		t.Fatalf("Retry() error = %v", err)
	}

	// Notification should be removed from DLQ.
	inDLQ, _ := dlq.Get(context.Background(), id)
	if inDLQ != nil {
		t.Error("notification should have been removed from DLQ after Retry()")
	}
}

// ---------------------------------------------------------------------------
// HASH-007F: ErrQueueFull DLQ fallback
// ---------------------------------------------------------------------------

// fullMockQueue is a MockQueue variant whose Enqueue always returns ErrQueueFull.
type fullMockQueue struct {
	MockQueue
}

func (f *fullMockQueue) Enqueue(_ context.Context, _ domain.Priority, _ *domain.Notification) error {
	return outbound.ErrQueueFull
}

func (f *fullMockQueue) EnqueueScoped(_ context.Context, _ string, _ domain.Priority, _ *domain.Notification) error {
	return outbound.ErrQueueFull
}

// TestNotificationService_Send_QueueFullDLQFallback verifies that when
// enqueue fails with ErrQueueFull the notification is placed in the DLQ.
func TestNotificationService_Send_QueueFullDLQFallback(t *testing.T) {
	dlq := newMockDLQStore()
	q := &fullMockQueue{MockQueue: *NewMockQueue()}

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	reg, routerInstance := setupTestRegistryAndRouter()
	_ = reg.Register(domain.ChannelEmail, provider)

	pipeline := admission.NewPipeline()
	svc := NewNotificationService(
		WithPipeline(pipeline),
		WithRouter(routerInstance),
		WithQueue(q),
		WithDLQ(dlq),
	)

	notification := &domain.Notification{
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{Email: "test@example.com"},
		Subject:   "Test",
		Body:      "Test",
	}

	id, err := svc.Send(context.Background(), notification)
	_ = id
	// Send must return an error because enqueue failed.
	if err == nil {
		t.Fatal("expected Send to return an error when queue is full")
	}
	if !errors.Is(err, outbound.ErrQueueFull) {
		t.Errorf("expected wrapped ErrQueueFull, got: %v", err)
	}

	// The notification should have been placed in the DLQ.
	count, _ := dlq.Count(context.Background())
	if count == 0 {
		t.Error("expected notification to be in DLQ after ErrQueueFull, but DLQ is empty")
	}
}
