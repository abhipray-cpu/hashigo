// internal/core/router/test_helpers.go
package router

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// MockProvider is a simple mock implementation for testing
type MockProvider struct {
	name        string
	channels    []domain.Channel
	sendErr     error
	healthErr   error
	sendCalls   int32
	healthCalls int32
	mu          sync.RWMutex
}

func (m *MockProvider) Name() string {
	return m.name
}

func (m *MockProvider) Support(channel domain.Channel) bool {
	for _, ch := range m.channels {
		if ch == channel {
			return true
		}
	}
	return false
}

func (m *MockProvider) Send(ctx context.Context, notification *domain.Notification) error {
	atomic.AddInt32(&m.sendCalls, 1)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sendErr
}

func (m *MockProvider) HealthCheck(ctx context.Context) error {
	atomic.AddInt32(&m.healthCalls, 1)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.healthErr
}

func (m *MockProvider) SetSendError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sendErr = err
}

func (m *MockProvider) SetHealthError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.healthErr = err
}
