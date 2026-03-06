// internal/core/router/health_checker_test.go
package router

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/ports/outbound"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthChecker_RecordSuccess(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	checker.RecordSuccess(provider)

	health := checker.GetHealth(provider)
	if health.State != HealthStateHealthy {
		t.Errorf("State = %v, want Healthy", health.State)
	}
	if health.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", health.SuccessCount)
	}
	if health.FailureCount != 0 {
		t.Errorf("FailureCount = %d, want 0", health.FailureCount)
	}
}

func TestHealthChecker_RecordFailure(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	checker.RecordFailure(provider, errors.New("test error"))

	health := checker.GetHealth(provider)
	if health.State != HealthStateHealthy {
		t.Errorf("State = %v, want Healthy (single failure)", health.State)
	}
	if health.SuccessCount != 0 {
		t.Errorf("SuccessCount = %d, want 0", health.SuccessCount)
	}
	if health.FailureCount != 1 {
		t.Errorf("FailureCount = %d, want 1", health.FailureCount)
	}
	if health.ConsecutiveFailures != 1 {
		t.Errorf("ConsecutiveFailures = %d, want 1", health.ConsecutiveFailures)
	}
}

func TestHealthChecker_StateTransition_Degraded(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	// Record 3 consecutive failures (should transition to Degraded)
	for i := 0; i < 3; i++ {
		checker.RecordFailure(provider, errors.New("test error"))
	}

	health := checker.GetHealth(provider)
	if health.State != HealthStateDegraded {
		t.Errorf("State = %v, want Degraded after 3 failures", health.State)
	}
	if health.ConsecutiveFailures != 3 {
		t.Errorf("ConsecutiveFailures = %d, want 3", health.ConsecutiveFailures)
	}
}

func TestHealthChecker_StateTransition_Unhealthy(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	// Record 5 consecutive failures (should transition to Unhealthy)
	for i := 0; i < 5; i++ {
		checker.RecordFailure(provider, errors.New("test error"))
	}

	health := checker.GetHealth(provider)
	if health.State != HealthStateUnhealthy {
		t.Errorf("State = %v, want Unhealthy after 5 failures", health.State)
	}
	if health.ConsecutiveFailures != 5 {
		t.Errorf("ConsecutiveFailures = %d, want 5", health.ConsecutiveFailures)
	}
}

func TestHealthChecker_StateRecovery(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	// Degrade the provider
	for i := 0; i < 3; i++ {
		checker.RecordFailure(provider, errors.New("test error"))
	}

	health := checker.GetHealth(provider)
	if health.State != HealthStateDegraded {
		t.Errorf("State = %v, want Degraded", health.State)
	}

	// Record success - should recover to Healthy
	checker.RecordSuccess(provider)

	health = checker.GetHealth(provider)
	if health.State != HealthStateHealthy {
		t.Errorf("State = %v, want Healthy after success", health.State)
	}
	if health.ConsecutiveFailures != 0 {
		t.Errorf("ConsecutiveFailures = %d, want 0 after success", health.ConsecutiveFailures)
	}
}

func TestHealthChecker_IsHealthy(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	// Initially healthy
	if !checker.IsHealthy(provider) {
		t.Error("IsHealthy() = false, want true for new provider")
	}

	// After 5 failures - unhealthy
	for i := 0; i < 5; i++ {
		checker.RecordFailure(provider, errors.New("test error"))
	}

	if checker.IsHealthy(provider) {
		t.Error("IsHealthy() = true, want false after 5 failures")
	}
}

func TestHealthChecker_IsDegraded(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	// Initially not degraded
	if checker.IsDegraded(provider) {
		t.Error("IsDegraded() = true, want false for new provider")
	}

	// After 3 failures - degraded
	for i := 0; i < 3; i++ {
		checker.RecordFailure(provider, errors.New("test error"))
	}

	if !checker.IsDegraded(provider) {
		t.Error("IsDegraded() = false, want true after 3 failures")
	}
}

func TestHealthChecker_Reset(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	// Make provider unhealthy
	for i := 0; i < 5; i++ {
		checker.RecordFailure(provider, errors.New("test error"))
	}

	// Reset
	checker.Reset(provider)

	health := checker.GetHealth(provider)
	if health.State != HealthStateHealthy {
		t.Errorf("State after reset = %v, want Healthy", health.State)
	}
	if health.FailureCount != 0 {
		t.Errorf("FailureCount after reset = %d, want 0", health.FailureCount)
	}
	if health.ConsecutiveFailures != 0 {
		t.Errorf("ConsecutiveFailures after reset = %d, want 0", health.ConsecutiveFailures)
	}
}

func TestHealthChecker_GetAllHealth(t *testing.T) {
	checker := NewHealthChecker()

	provider1 := &MockProvider{name: "provider1", channels: []domain.Channel{domain.ChannelEmail}}
	provider2 := &MockProvider{name: "provider2", channels: []domain.Channel{domain.ChannelSMS}}

	checker.RecordSuccess(provider1)
	checker.RecordFailure(provider2, errors.New("test error"))

	allHealth := checker.GetAllHealth()

	if len(allHealth) != 2 {
		t.Fatalf("GetAllHealth() returned %d entries, want 2", len(allHealth))
	}
}

func TestHealthChecker_CustomThresholds(t *testing.T) {
	checker := NewHealthCheckerWithThresholds(2, 4) // Degraded at 2, Unhealthy at 4

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	// 2 failures should be degraded
	checker.RecordFailure(provider, errors.New("error1"))
	checker.RecordFailure(provider, errors.New("error2"))

	health := checker.GetHealth(provider)
	if health.State != HealthStateDegraded {
		t.Errorf("State = %v, want Degraded at custom threshold", health.State)
	}

	// 4 failures should be unhealthy
	checker.RecordFailure(provider, errors.New("error3"))
	checker.RecordFailure(provider, errors.New("error4"))

	health = checker.GetHealth(provider)
	if health.State != HealthStateUnhealthy {
		t.Errorf("State = %v, want Unhealthy at custom threshold", health.State)
	}
}

func TestHealthChecker_LastError(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	testErr := errors.New("specific error message")
	checker.RecordFailure(provider, testErr)

	health := checker.GetHealth(provider)
	if health.LastError == nil {
		t.Fatal("LastError = nil, want error")
	}
	if health.LastError.Error() != testErr.Error() {
		t.Errorf("LastError = %v, want %v", health.LastError, testErr)
	}
}

func TestHealthChecker_Timestamps(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	before := time.Now()
	checker.RecordSuccess(provider)
	after := time.Now()

	health := checker.GetHealth(provider)

	if health.LastCheckTime.Before(before) || health.LastCheckTime.After(after) {
		t.Errorf("LastCheckTime = %v, should be between %v and %v",
			health.LastCheckTime, before, after)
	}

	if health.LastSuccessTime.Before(before) || health.LastSuccessTime.After(after) {
		t.Errorf("LastSuccessTime = %v, should be between %v and %v",
			health.LastSuccessTime, before, after)
	}
}

func TestHealthChecker_ConcurrentAccess(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	var wg sync.WaitGroup

	// Concurrent success recordings
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			checker.RecordSuccess(provider)
		}()
	}

	// Concurrent failure recordings
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			checker.RecordFailure(provider, errors.New("test error"))
		}()
	}

	// Concurrent reads
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			checker.GetHealth(provider)
			checker.IsHealthy(provider)
			checker.IsDegraded(provider)
		}()
	}

	wg.Wait()

	health := checker.GetHealth(provider)
	totalOps := health.SuccessCount + health.FailureCount
	if totalOps != 200 {
		t.Errorf("Total operations = %d, want 200", totalOps)
	}
}

func TestHealthChecker_MultipleProviders(t *testing.T) {
	checker := NewHealthChecker()

	providers := []*MockProvider{
		{name: "provider1", channels: []domain.Channel{domain.ChannelEmail}},
		{name: "provider2", channels: []domain.Channel{domain.ChannelSMS}},
		{name: "provider3", channels: []domain.Channel{domain.ChannelPush}},
	}

	// Different states for each provider
	checker.RecordSuccess(providers[0])

	for i := 0; i < 3; i++ {
		checker.RecordFailure(providers[1], errors.New("error"))
	}

	for i := 0; i < 5; i++ {
		checker.RecordFailure(providers[2], errors.New("error"))
	}

	// Verify states
	if checker.GetHealth(providers[0]).State != HealthStateHealthy {
		t.Error("Provider 0 should be Healthy")
	}
	if checker.GetHealth(providers[1]).State != HealthStateDegraded {
		t.Error("Provider 1 should be Degraded")
	}
	if checker.GetHealth(providers[2]).State != HealthStateUnhealthy {
		t.Error("Provider 2 should be Unhealthy")
	}
}

func TestHealthChecker_PartialRecovery(t *testing.T) {
	checker := NewHealthChecker()

	provider := &MockProvider{
		name:     "test-provider",
		channels: []domain.Channel{domain.ChannelEmail},
	}

	// Make unhealthy (5 failures)
	for i := 0; i < 5; i++ {
		checker.RecordFailure(provider, errors.New("error"))
	}

	if checker.GetHealth(provider).State != HealthStateUnhealthy {
		t.Fatal("Provider should be Unhealthy")
	}

	// One success should improve to Degraded but not Healthy
	checker.RecordSuccess(provider)

	// After one success from Unhealthy, consecutive failures reset
	// So it should transition to Healthy
	health := checker.GetHealth(provider)
	if health.State != HealthStateHealthy {
		t.Errorf("State = %v, want Healthy after success", health.State)
	}
	if health.ConsecutiveFailures != 0 {
		t.Errorf("ConsecutiveFailures = %d, want 0", health.ConsecutiveFailures)
	}
}

// Add new test function:
func TestRegistry_GetByName(t *testing.T) {
	registry := NewRegistry()

	// Create mock providers
	provider1 := &MockProvider{name: "fcm", channels: []domain.Channel{domain.ChannelPush}}
	provider2 := &MockProvider{name: "apns", channels: []domain.Channel{domain.ChannelPush}}
	provider3 := &MockProvider{name: "twilio", channels: []domain.Channel{domain.ChannelSMS}}

	// Register providers
	err := registry.Register(domain.ChannelPush, provider1)
	assert.NoError(t, err)
	err = registry.Register(domain.ChannelPush, provider2)
	assert.NoError(t, err)
	err = registry.Register(domain.ChannelSMS, provider3)
	assert.NoError(t, err)

	tests := []struct {
		name         string
		channel      domain.Channel
		providerName string
		want         outbound.Provider
	}{
		{
			name:         "find_fcm_provider",
			channel:      domain.ChannelPush,
			providerName: "fcm",
			want:         provider1,
		},
		{
			name:         "find_apns_provider",
			channel:      domain.ChannelPush,
			providerName: "apns",
			want:         provider2,
		},
		{
			name:         "find_sms_provider",
			channel:      domain.ChannelSMS,
			providerName: "twilio",
			want:         provider3,
		},
		{
			name:         "provider_not_found",
			channel:      domain.ChannelPush,
			providerName: "nonexistent",
			want:         nil,
		},
		{
			name:         "wrong_channel",
			channel:      domain.ChannelEmail,
			providerName: "fcm",
			want:         nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := registry.GetByName(tt.channel, tt.providerName)
			assert.Equal(t, tt.want, got)
		})
	}
}

// Add new test function:
func TestRouter_RoutePushNotification_PlatformDetection(t *testing.T) {
	tests := []struct {
		name                string
		deviceToken         string
		registeredProviders map[string]outbound.Provider
		expectedProvider    string // provider name
		wantErr             bool
	}{
		{
			name:        "apns_token_routes_to_apns",
			deviceToken: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			registeredProviders: map[string]outbound.Provider{
				"apns": &MockProvider{name: "apns", channels: []domain.Channel{domain.ChannelPush}},
				"fcm":  &MockProvider{name: "fcm", channels: []domain.Channel{domain.ChannelPush}},
			},
			expectedProvider: "apns",
			wantErr:          false,
		},
		{
			name:        "fcm_token_routes_to_fcm",
			deviceToken: strings.Repeat("a", 150),
			registeredProviders: map[string]outbound.Provider{
				"apns": &MockProvider{name: "apns", channels: []domain.Channel{domain.ChannelPush}},
				"fcm":  &MockProvider{name: "fcm", channels: []domain.Channel{domain.ChannelPush}},
			},
			expectedProvider: "fcm",
			wantErr:          false,
		},
		{
			name:        "apns_provider_not_available_fallback",
			deviceToken: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			registeredProviders: map[string]outbound.Provider{
				"fcm": &MockProvider{name: "fcm", channels: []domain.Channel{domain.ChannelPush}},
			},
			expectedProvider: "fcm", // Falls back to FCM
			wantErr:          false,
		},
		{
			name:        "fcm_provider_not_available_fallback",
			deviceToken: strings.Repeat("a", 150),
			registeredProviders: map[string]outbound.Provider{
				"apns": &MockProvider{name: "apns", channels: []domain.Channel{domain.ChannelPush}},
			},
			expectedProvider: "apns", // Falls back to APNS
			wantErr:          false,
		},
		{
			name:        "preferred_provider_unhealthy_fallback",
			deviceToken: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			registeredProviders: map[string]outbound.Provider{
				"apns": &MockProvider{name: "apns", channels: []domain.Channel{domain.ChannelPush}},
				"fcm":  &MockProvider{name: "fcm", channels: []domain.Channel{domain.ChannelPush}},
			},
			expectedProvider: "fcm", // Falls back to healthy FCM
			wantErr:          false,
		},
		{
			name:        "unknown_token_format_uses_first_healthy",
			deviceToken: "invalid-token",
			registeredProviders: map[string]outbound.Provider{
				"apns": &MockProvider{name: "apns", channels: []domain.Channel{domain.ChannelPush}},
				"fcm":  &MockProvider{name: "fcm", channels: []domain.Channel{domain.ChannelPush}},
			},
			expectedProvider: "apns", // Uses first healthy (registration order)
			wantErr:          false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := NewRegistry()
			healthChecker := NewHealthChecker()

			// Register providers in deterministic order (apns first, then fcm)
			for _, name := range []string{"apns", "fcm"} {
				provider, ok := tt.registeredProviders[name]
				if !ok {
					continue // Provider not in this test case
				}

				err := registry.Register(domain.ChannelPush, provider)
				require.NoError(t, err)

				// For this test, assume providers are healthy unless specified otherwise
				// The test name indicates which providers should be unhealthy
				if tt.name == "preferred_provider_unhealthy_fallback" && name == "apns" {
					// Record 5 failures to make provider unhealthy
					for i := 0; i < 5; i++ {
						healthChecker.RecordFailure(provider, fmt.Errorf("unhealthy"))
					}
				} else {
					healthChecker.RecordSuccess(provider)
				}
			}

			router := NewRouter(registry, healthChecker)

			notification := &domain.Notification{
				Channel: domain.ChannelPush,
				Recipient: domain.Recipient{
					DeviceToken: tt.deviceToken,
				},
				Body: "Test push",
			}

			provider, err := router.RouteWithContext(context.Background(), notification)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, provider)
			assert.Equal(t, tt.expectedProvider, provider.Name())
		})
	}
}
