// Package main demonstrates batch notification sending with Hashigo.
// Creates 20 email notifications, sends them as a batch, then polls
// until all are delivered and prints a summary.
//
// Run:
//
// docker run -p 1025:1025 -p 8025:8025 mailhog/mailhog
// go run ./examples/batch
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/smtp"
	memqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/memory"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
)

func main() {
	ctx := context.Background()

	smtpProvider, err := smtp.NewProvider(&smtp.Config{
		Host:             "localhost",
		Port:             1025,
		Username:         "test",
		Password:         "test",
		From:             "batch@example.com",
		SkipTLSHandshake: true,
	})
	if err != nil {
		log.Fatalf("smtp provider: %v", err)
	}

	h, err := hashigo.New(
		hashigo.WithQueue(memqueue.NewMemoryQueue()),
		hashigo.WithProvider(domain.ChannelEmail, smtpProvider),
		hashigo.WithWorkerCounts(20, 10, 5), // more workers for batch throughput
	)
	if err != nil {
		log.Fatalf("hashigo.New: %v", err)
	}

	// Build a batch of 20 notifications.
	notifications := make([]*domain.Notification, 20)
	for i := range notifications {
		notifications[i] = &domain.Notification{
			Channel: domain.ChannelEmail,
			Recipient: domain.Recipient{
				Email: fmt.Sprintf("user%d@example.com", i+1),
			},
			Subject: fmt.Sprintf("Batch notification #%d", i+1),
			Body:    fmt.Sprintf("This is batch message number %d.", i+1),
			// Unique idempotency key per message prevents duplicates on retry.
			IdempotencyKey: fmt.Sprintf("batch-example-%d-%d", time.Now().Unix(), i),
		}
	}

	// Send the entire batch in one call.
	batchID, err := h.SendBatch(ctx, notifications)
	if err != nil {
		log.Fatalf("send batch: %v", err)
	}
	fmt.Printf("Batch submitted: %s (%d notifications)\n", batchID, len(notifications))

	// Poll batch status until all are terminal (Sent or Failed).
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(500 * time.Millisecond)
		bs, err := h.GetBatchStatus(ctx, batchID)
		if err != nil {
			log.Fatalf("get batch status: %v", err)
		}

		fmt.Printf("  pending=%d  sent=%d  failed=%d\n",
			bs.PendingCount, bs.SentCount, bs.FailedCount)

		if bs.PendingCount == 0 {
			fmt.Printf("\nBatch complete — sent: %d, failed: %d\n", bs.SentCount, bs.FailedCount)
			break
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = h.Close(shutdownCtx)
}
