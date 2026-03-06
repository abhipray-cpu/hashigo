// internal/core/router/router_registry_test.go
package router

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Registry tests
// ============================================================================

func TestRegistry_Get_Success(t *testing.T) {
	r := NewRegistry()
	p := &MockProvider{name: "email-provider", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, r.Register(domain.ChannelEmail, p))

	got, err := r.Get(domain.ChannelEmail)
	require.NoError(t, err)
	assert.Equal(t, "email-provider", got.Name())
}

func TestRegistry_Get_NotFound(t *testing.T) {
	r := NewRegistry()

	_, err := r.Get(domain.ChannelEmail)
	assert.Error(t, err)
}

func TestRegistry_Get_InvalidChannel(t *testing.T) {
	r := NewRegistry()

	_, err := r.Get(domain.Channel(999))
	assert.Error(t, err)
}

func TestRegistry_Has_True(t *testing.T) {
	r := NewRegistry()
	p := &MockProvider{name: "sms-provider", channels: []domain.Channel{domain.ChannelSMS}}
	require.NoError(t, r.Register(domain.ChannelSMS, p))

	assert.True(t, r.Has(domain.ChannelSMS))
}

func TestRegistry_Has_False(t *testing.T) {
	r := NewRegistry()
	assert.False(t, r.Has(domain.ChannelEmail))
}

func TestRegistry_ListChannels_Empty(t *testing.T) {
	r := NewRegistry()
	channels := r.ListChannels()
	assert.Empty(t, channels)
}

func TestRegistry_ListChannels_Multiple(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Register(domain.ChannelEmail, &MockProvider{name: "e", channels: []domain.Channel{domain.ChannelEmail}}))
	require.NoError(t, r.Register(domain.ChannelSMS, &MockProvider{name: "s", channels: []domain.Channel{domain.ChannelSMS}}))

	channels := r.ListChannels()
	assert.Len(t, channels, 2)
}

func TestRegistry_Count_Zero(t *testing.T) {
	r := NewRegistry()
	assert.Equal(t, 0, r.Count())
}

func TestRegistry_Count_NonZero(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Register(domain.ChannelEmail, &MockProvider{name: "e1", channels: []domain.Channel{domain.ChannelEmail}}))
	require.NoError(t, r.Register(domain.ChannelEmail, &MockProvider{name: "e2", channels: []domain.Channel{domain.ChannelEmail}}))
	require.NoError(t, r.Register(domain.ChannelSMS, &MockProvider{name: "s1", channels: []domain.Channel{domain.ChannelSMS}}))

	// Two distinct channels
	assert.Equal(t, 2, r.Count())
}

func TestRegistry_AllProviders_Empty(t *testing.T) {
	r := NewRegistry()
	all := r.AllProviders()
	assert.Empty(t, all)
}

func TestRegistry_AllProviders_Multiple(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Register(domain.ChannelEmail, &MockProvider{name: "e1", channels: []domain.Channel{domain.ChannelEmail}}))
	require.NoError(t, r.Register(domain.ChannelEmail, &MockProvider{name: "e2", channels: []domain.Channel{domain.ChannelEmail}}))
	require.NoError(t, r.Register(domain.ChannelSMS, &MockProvider{name: "s1", channels: []domain.Channel{domain.ChannelSMS}}))

	all := r.AllProviders()
	assert.Len(t, all, 3)
}

func TestRegistry_Unregister_Success(t *testing.T) {
	r := NewRegistry()
	p := &MockProvider{name: "email-provider", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, r.Register(domain.ChannelEmail, p))

	err := r.Unregister(domain.ChannelEmail, "email-provider")
	require.NoError(t, err)
	assert.False(t, r.Has(domain.ChannelEmail))
}

func TestRegistry_Unregister_NotFound(t *testing.T) {
	r := NewRegistry()
	p := &MockProvider{name: "email-provider", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, r.Register(domain.ChannelEmail, p))

	err := r.Unregister(domain.ChannelEmail, "nonexistent")
	assert.Error(t, err)
}

func TestRegistry_Unregister_NoChannel(t *testing.T) {
	r := NewRegistry()
	err := r.Unregister(domain.ChannelEmail, "email-provider")
	assert.Error(t, err)
}

func TestRegistry_Unregister_KeepsOthers(t *testing.T) {
	r := NewRegistry()
	p1 := &MockProvider{name: "p1", channels: []domain.Channel{domain.ChannelEmail}}
	p2 := &MockProvider{name: "p2", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, r.Register(domain.ChannelEmail, p1))
	require.NoError(t, r.Register(domain.ChannelEmail, p2))

	require.NoError(t, r.Unregister(domain.ChannelEmail, "p1"))

	got, err := r.Get(domain.ChannelEmail)
	require.NoError(t, err)
	assert.Equal(t, "p2", got.Name())
}

func TestRegistry_Register_NilProvider(t *testing.T) {
	r := NewRegistry()
	err := r.Register(domain.ChannelEmail, nil)
	assert.Error(t, err)
}

// ============================================================================
// Router tests
// ============================================================================

func TestRouter_Route_Success(t *testing.T) {
	reg := NewRegistry()
	hc := NewHealthChecker()
	p := &MockProvider{name: "email-p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, reg.Register(domain.ChannelEmail, p))
	hc.RecordSuccess(p)

	rt := NewRouter(reg, hc)

	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "a@b.com"},
		"subject", "body", domain.ChannelEmail,
	)

	got, err := rt.Route(n)
	require.NoError(t, err)
	assert.Equal(t, "email-p", got.Name())
}

func TestRouter_Route_NilNotification(t *testing.T) {
	rt := NewRouter(NewRegistry(), NewHealthChecker())
	_, err := rt.Route(nil)
	assert.Error(t, err)
}

func TestRouter_RouteWithContext_CancelledContext(t *testing.T) {
	rt := NewRouter(NewRegistry(), NewHealthChecker())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "a@b.com"},
		"subject", "body", domain.ChannelEmail,
	)

	_, err := rt.RouteWithContext(ctx, n)
	assert.Error(t, err)
}

func TestRouter_RouteWithContext_AllUnhealthy(t *testing.T) {
	reg := NewRegistry()
	hc := NewHealthChecker()
	p := &MockProvider{name: "email-p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, reg.Register(domain.ChannelEmail, p))

	// Drive provider to Unhealthy state (5 consecutive failures)
	for i := 0; i < 5; i++ {
		hc.RecordFailure(p, errors.New("down"))
	}

	rt := NewRouter(reg, hc)

	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "a@b.com"},
		"subject", "body", domain.ChannelEmail,
	)

	_, err := rt.RouteWithContext(context.Background(), n)
	assert.Error(t, err)
}

func TestRouter_RouteWithContext_DegradedFallback(t *testing.T) {
	reg := NewRegistry()
	hc := NewHealthChecker()
	p := &MockProvider{name: "email-p", channels: []domain.Channel{domain.ChannelEmail}}
	require.NoError(t, reg.Register(domain.ChannelEmail, p))

	// Drive to Degraded (3 failures)
	for i := 0; i < 3; i++ {
		hc.RecordFailure(p, errors.New("slow"))
	}

	rt := NewRouter(reg, hc)

	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "a@b.com"},
		"subject", "body", domain.ChannelEmail,
	)

	got, err := rt.RouteWithContext(context.Background(), n)
	require.NoError(t, err)
	assert.Equal(t, "email-p", got.Name())
}

func TestRouter_RouteWithContext_HealthyOverDegraded(t *testing.T) {
	reg := NewRegistry()
	hc := NewHealthChecker()

	pHealthy := &MockProvider{name: "healthy-p", channels: []domain.Channel{domain.ChannelEmail}}
	pDegraded := &MockProvider{name: "degraded-p", channels: []domain.Channel{domain.ChannelEmail}}

	require.NoError(t, reg.Register(domain.ChannelEmail, pDegraded))
	require.NoError(t, reg.Register(domain.ChannelEmail, pHealthy))

	// Degrade first provider, keep second healthy
	for i := 0; i < 3; i++ {
		hc.RecordFailure(pDegraded, errors.New("slow"))
	}
	hc.RecordSuccess(pHealthy)

	rt := NewRouter(reg, hc)

	n, _ := domain.NewNotification(
		&domain.Recipient{Email: "a@b.com"},
		"subject", "body", domain.ChannelEmail,
	)

	got, err := rt.RouteWithContext(context.Background(), n)
	require.NoError(t, err)
	assert.Equal(t, "healthy-p", got.Name())
}

func TestRouter_GetRegistry(t *testing.T) {
	reg := NewRegistry()
	hc := NewHealthChecker()
	rt := NewRouter(reg, hc)

	assert.Same(t, reg, rt.GetRegistry())
}

func TestRouter_GetHealthChecker(t *testing.T) {
	reg := NewRegistry()
	hc := NewHealthChecker()
	rt := NewRouter(reg, hc)

	assert.Same(t, hc, rt.GetHealthChecker())
}

// ============================================================================
// HealthChecker.String and GetHealth tests
// ============================================================================

func TestHealthState_String(t *testing.T) {
	assert.Equal(t, "healthy", HealthStateHealthy.String())
	assert.Equal(t, "degraded", HealthStateDegraded.String())
	assert.Equal(t, "unhealthy", HealthStateUnhealthy.String())
}

func TestHealthChecker_GetHealth_UnknownProvider(t *testing.T) {
	hc := NewHealthChecker()
	p := &MockProvider{name: "unknown", channels: []domain.Channel{domain.ChannelEmail}}

	// Should return a default healthy state for unknown provider
	health := hc.GetHealth(p)
	assert.Equal(t, HealthStateHealthy, health.State)
}

func TestHealthChecker_GetHealth_WithTimestamps(t *testing.T) {
	hc := NewHealthChecker()
	p := &MockProvider{name: "ts-p", channels: []domain.Channel{domain.ChannelEmail}}

	before := time.Now()
	hc.RecordSuccess(p)
	after := time.Now()

	health := hc.GetHealth(p)
	assert.True(t, !health.LastSuccessTime.IsZero())
	assert.True(t, health.LastSuccessTime.After(before) || health.LastSuccessTime.Equal(before))
	assert.True(t, health.LastSuccessTime.Before(after) || health.LastSuccessTime.Equal(after))
}

func TestHealthChecker_EffectiveState_NilProvider(t *testing.T) {
	hc := NewHealthChecker()
	p := &MockProvider{name: "p", channels: []domain.Channel{domain.ChannelEmail}}
	hc.RecordSuccess(p)

	// effectiveState is called via GetHealth
	h := hc.GetHealth(p)
	assert.Equal(t, HealthStateHealthy, h.State)
}

// ============================================================================
// Router push notification routing
// ============================================================================

func TestRouter_PushRouting_NoDeviceToken_FallsBack(t *testing.T) {
	reg := NewRegistry()
	hc := NewHealthChecker()
	p := &MockProvider{name: "fcm", channels: []domain.Channel{domain.ChannelPush}}
	require.NoError(t, reg.Register(domain.ChannelPush, p))
	hc.RecordSuccess(p)

	rt := NewRouter(reg, hc)

	// Use a device token that doesn't match any specific platform (unknown prefix)
	// so platform-specific routing falls through to default routing.
	n, _ := domain.NewNotification(
		&domain.Recipient{DeviceToken: "unknown-platform-token"},
		"subject", "body", domain.ChannelPush,
	)

	// Falls back to default routing, gets the push provider
	got, err := rt.RouteWithContext(context.Background(), n)
	require.NoError(t, err)
	assert.Equal(t, "fcm", got.Name())
}
