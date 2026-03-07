// Package main demonstrates the Dead Letter Queue flow in Hashigo.
// It registers a deliberately failing provider so notifications are routed
// to the DLQ after retries are exhausted, then lists the DLQ contents.
//
// Run:
//
// go run ./examples/dlq-archival
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	memorydlq "github.com/abhipray-cpu/hashigo/internal/adapters/dlq/memory"
	memqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/memory"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
)

// alwaysFailProvider is a test provider that always returns an error,
// causing notifications to exhaust retries and land in the DLQ.
type alwaysFailProvider struct{}

func (p *alwaysFailProvider) Name() string { return "always-fail" }
func (p *alwaysFailProvider) Support(channel domain.Channel) bool {
	return channel == domain.ChannelEmail
}
func (p *alwaysFailProvider) Send(_ context.Context, _ *domain.Notification) error {
	return errors.New("simulated provider failure")
}
func (p *alwaysFailProvider) HealthCheck(_ context.Context) error {
	return errors.New("provider unavailable")
}

func main() {
	ctx := context.Background()

	dlq := memorydlq.NewMemoryDLQ()

	h, err := hashigo.New(
		hashigo.WithQueue(memqueue.NewMemoryQueue()),
		hashigo.WithProvider(domain.ChannelEmail, &alwaysFailProvider{}),
		hashigo.WithDLQ(dlq),
		// DLQ retry worker: poll every 5s, max 2 retries, 2s between retries.
		hashigo.WithDLQRetryConfig(&hashigo.DLQRetryConfig{
			Enabled:      true,
			PollInterval: "5s",
			MaxRetries:   2,
			RetryDelay:   "2s",
		}),
	)
	if err != nil {
		log.Fatalf("hashigo.New: %v", err)
	}

	// Send 3 notifications that will all fail and land in the DLQ.
	for i := 1; i <= 3; i++ {
		id, sendErr := h.Send(ctx, &domain.Notification{
			Channel:        domain.ChannelEmail,
			Recipient:      domain.Recipient{Email: fmt.Sprintf("user%d@example.com", i)},
			Subject:        "Destined for DLQ",
			Body:           "This notification will exhaust retries and land in the DLQ.",
			IdempotencyKey: fmt.Sprintf("dlq-demo-%d-%d", time.Now().UnixNano(), i),
		})
		if sendErr != nil {
			log.Fatalf("send %d: %v", i, sendErr)
		}
		fmt.Printf("Queued notification %d: %s\n", i, id)
	}

	// Wait for retries to exhaust and notifications to reach DLQ.
	fmt.Println("\nWaiting 15s for retries to exhaust...")
	time.Sleep(15 * time.Second)

	// List DLQ contents (fetch up to 10, starting at offset 0).
	entries, err := dlq.List(ctx, 10, 0)
	if err != nil {
		log.Fatalf("dlq.List: %v", err)
	}
	fmt.Printf("\nDLQ contains %d entr(ies):\n", len(entries))
	for _, n := range entries {
		fmt.Printf("  id=%-36s  reason=%q  dlq_retries=%d\n",
			n.ID, n.DLQReason, n.DLQRetryCount)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Close(shutdownCtx); err != nil {
		log.Printf("close: %v", err)
	}
	fmt.Println("Done.")
}
