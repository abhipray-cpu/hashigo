package admission

import (
	"fmt"
	"sync"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// IdempotencyStore is the backing store for the idempotency check.
type IdempotencyStore interface {
	// Exists returns true if key has been seen and its TTL has not elapsed.
	Exists(key string) bool
	// Set records key as processed. Implementations should honour a TTL.
	Set(key string)
}

// InMemoryIdempotencyStore is a TTL-aware in-memory implementation of
// IdempotencyStore. Stale entries are lazily evicted on access.
// When the store reaches maxSize entries, expired keys are swept on Set;
// if no expired keys exist, the oldest entry is removed to make room.
type InMemoryIdempotencyStore struct {
	seen    map[string]time.Time
	mu      sync.Mutex
	ttl     time.Duration
	maxSize int
}

const defaultIdempotencyMaxSize = 500_000

// NewInMemoryIdempotencyStore creates an InMemoryIdempotencyStore with the
// given TTL. A TTL of 0 means entries never expire.
func NewInMemoryIdempotencyStore(ttl time.Duration) *InMemoryIdempotencyStore {
	return &InMemoryIdempotencyStore{
		seen:    make(map[string]time.Time),
		ttl:     ttl,
		maxSize: defaultIdempotencyMaxSize,
	}
}

// Exists returns true if key is present and not yet expired.
func (s *InMemoryIdempotencyStore) Exists(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	ts, ok := s.seen[key]
	if !ok {
		return false
	}
	if s.ttl > 0 && time.Since(ts) > s.ttl {
		delete(s.seen, key) // lazy eviction
		return false
	}
	return true
}

// Set records key as processed at the current time.
// If the store is at capacity, expired entries are swept first; if still at
// capacity, the single oldest entry is evicted to make room.
func (s *InMemoryIdempotencyStore) Set(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.maxSize > 0 && len(s.seen) >= s.maxSize {
		// Sweep expired entries.
		if s.ttl > 0 {
			now := time.Now()
			for k, ts := range s.seen {
				if now.Sub(ts) > s.ttl {
					delete(s.seen, k)
				}
			}
		}
		// If still at capacity, evict the oldest single entry.
		if len(s.seen) >= s.maxSize {
			var oldestKey string
			var oldestTime time.Time
			for k, ts := range s.seen {
				if oldestKey == "" || ts.Before(oldestTime) {
					oldestKey = k
					oldestTime = ts
				}
			}
			if oldestKey != "" {
				delete(s.seen, oldestKey)
			}
		}
	}
	s.seen[key] = time.Now()
}

// IdempotencyStage is a PipelineStage that rejects duplicate notifications.
// A notification is considered a duplicate when its IdempotencyKey has already
// been processed within the store's TTL window.
// Notifications with an empty IdempotencyKey are always passed through.
type IdempotencyStage struct {
	store IdempotencyStore
}

// NewIdempotencyStage creates an IdempotencyStage backed by the given store.
func NewIdempotencyStage(store IdempotencyStore) *IdempotencyStage {
	return &IdempotencyStage{store: store}
}

// Execute checks whether the notification is a duplicate.
// Returns an error (and does NOT call Set) if the key has been seen before so
// that a retry later with a fresh key can succeed. On a genuinely new key the
// key is marked as processed in the store.
func (s *IdempotencyStage) Execute(n *domain.Notification) error {
	if n.IdempotencyKey == "" {
		return nil // no idempotency enforcement requested
	}
	if s.store.Exists(n.IdempotencyKey) {
		return fmt.Errorf("duplicate notification: idempotency key %q already processed", n.IdempotencyKey)
	}
	s.store.Set(n.IdempotencyKey)
	return nil
}
