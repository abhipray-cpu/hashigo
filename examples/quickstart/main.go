// Package main demonstrates the minimal Hashigo setup:
// create an SMTP provider, build a Hashigo instance, and send one email.
//
// Run with a local MailHog instance:
//
// docker run -p 1025:1025 -p 8025:8025 mailhog/mailhog
// go run ./examples/quickstart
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

	// 1. Create an SMTP provider pointing at a local MailHog instance.
	smtpProvider, err := smtp.NewProvider(&smtp.Config{
		Host:             "localhost",
		Port:             1025,
		Username:         "test",
		Password:         "test",
		From:             "no-reply@example.com",
		SkipTLSHandshake: true, // MailHog does not use TLS
	})
	if err != nil {
		log.Fatalf("smtp provider: %v", err)
	}

	// 2. Build the Hashigo instance with an in-memory queue.
	h, err := hashigo.New(
		hashigo.WithQueue(memqueue.NewMemoryQueue()),
		hashigo.WithProvider(domain.ChannelEmail, smtpProvider),
	)
	if err != nil {
		log.Fatalf("hashigo.New: %v", err)
	}

	// 3. Send a notification asynchronously (returns immediately).
	id, err := h.Send(ctx, &domain.Notification{
		Channel: domain.ChannelEmail,
		Recipient: domain.Recipient{
			Email: "alice@example.com",
			Name:  "Alice",
		},
		Subject: "Hello from Hashigo",
		Body:    "This is your first notification sent via Hashigo!",
	})
	if err != nil {
		log.Fatalf("send: %v", err)
	}
	fmt.Println("Queued notification ID:", id)

	// 4. Give the worker a moment to deliver, then check status.
	time.Sleep(500 * time.Millisecond)

	status, err := h.GetStatus(ctx, id)
	if err != nil {
		log.Fatalf("get status: %v", err)
	}
	fmt.Printf("Status: %s\n", status.Status)

	// 5. Graceful shutdown — waits for in-flight notifications to drain.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Close(shutdownCtx); err != nil {
		log.Fatalf("close: %v", err)
	}
	fmt.Println("Shutdown complete.")
}
