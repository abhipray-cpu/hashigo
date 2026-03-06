package admission

import (
	"testing"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// ---------------------------------------------------------------------------
// InMemoryIdempotencyStore
// ---------------------------------------------------------------------------

func TestIdempotencyStore_SetAndExists(t *testing.T) {
	store := NewInMemoryIdempotencyStore(time.Hour)
	store.Set("key-1")
	if !store.Exists("key-1") {
		t.Error("expected key-1 to exist after Set")
	}
}

func TestIdempotencyStore_MissingKey(t *testing.T) {
	store := NewInMemoryIdempotencyStore(time.Hour)
	if store.Exists("missing") {
		t.Error("expected missing key to not exist")
	}
}

func TestIdempotencyStore_TTLExpiry(t *testing.T) {
	store := NewInMemoryIdempotencyStore(50 * time.Millisecond)
	store.Set("expire-me")
	// Before TTL expires.
	if !store.Exists("expire-me") {
		t.Error("expected key to exist before TTL")
	}
	time.Sleep(100 * time.Millisecond)
	// After TTL expires — lazy eviction on Exists call.
	if store.Exists("expire-me") {
		t.Error("expected key to be evicted after TTL elapsed")
	}
}

func TestIdempotencyStore_ZeroTTLNeverExpires(t *testing.T) {
	store := NewInMemoryIdempotencyStore(0) // 0 = never expire
	store.Set("forever")
	time.Sleep(10 * time.Millisecond)
	if !store.Exists("forever") {
		t.Error("expected key with zero TTL to never expire")
	}
}

// ---------------------------------------------------------------------------
// IdempotencyStage
// ---------------------------------------------------------------------------

func TestIdempotencyStage_EmptyKey_PassesThrough(t *testing.T) {
	stage := NewIdempotencyStage(NewInMemoryIdempotencyStore(time.Hour))
	n := &domain.Notification{IdempotencyKey: ""}
	if err := stage.Execute(n); err != nil {
		t.Errorf("expected no error for empty key, got: %v", err)
	}
}

func TestIdempotencyStage_FirstSend_Accepted(t *testing.T) {
	stage := NewIdempotencyStage(NewInMemoryIdempotencyStore(time.Hour))
	n := &domain.Notification{IdempotencyKey: "order-42"}
	if err := stage.Execute(n); err != nil {
		t.Errorf("expected first send to succeed, got: %v", err)
	}
}

func TestIdempotencyStage_DuplicateSend_Rejected(t *testing.T) {
	stage := NewIdempotencyStage(NewInMemoryIdempotencyStore(time.Hour))
	n := &domain.Notification{IdempotencyKey: "order-42"}

	if err := stage.Execute(n); err != nil {
		t.Fatalf("first Execute() unexpected error: %v", err)
	}
	if err := stage.Execute(n); err == nil {
		t.Error("expected duplicate to be rejected")
	}
}

func TestIdempotencyStage_AfterTTLExpiry_Accepted(t *testing.T) {
	stage := NewIdempotencyStage(NewInMemoryIdempotencyStore(50 * time.Millisecond))
	n := &domain.Notification{IdempotencyKey: "transient-key"}

	if err := stage.Execute(n); err != nil {
		t.Fatalf("first Execute() unexpected error: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // wait for TTL to elapse
	if err := stage.Execute(n); err != nil {
		t.Errorf("expected re-send after TTL to be accepted, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Integration: IdempotencyStage is the first stage in NewPipeline()
// ---------------------------------------------------------------------------

func TestPipeline_IdempotencyStage_IsFirst(t *testing.T) {
	p := NewPipeline()
	stages := p.GetStages()
	if len(stages) == 0 {
		t.Fatal("expected at least one stage in default pipeline")
	}
	if _, ok := stages[0].(*IdempotencyStage); !ok {
		t.Errorf("expected first stage to be *IdempotencyStage, got %T", stages[0])
	}
}

func TestPipeline_DuplicateIdempotencyKey_ReturnError(t *testing.T) {
	p := NewPipeline()

	n := &domain.Notification{
		IdempotencyKey: "invoice-99",
		Channel:        domain.ChannelEmail,
		Recipient:      domain.Recipient{Email: "user@example.com"},
		Subject:        "Invoice",
		Body:           "Your invoice.",
	}

	// First pass should succeed.
	if err := p.Process(n); err != nil {
		t.Fatalf("first Process() unexpected error: %v", err)
	}
	// Second pass with same key should be rejected.
	if err := p.Process(n); err == nil {
		t.Error("expected second Process() with same IdempotencyKey to return an error")
	}
}
