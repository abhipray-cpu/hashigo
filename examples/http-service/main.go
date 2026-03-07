// Package main demonstrates embedding Hashigo inside an HTTP service.
//
// It exposes three endpoints:
//
// POST /notify       – queue a notification (JSON body maps to domain.Notification)
// GET  /status/{id}  – poll the status of a queued notification
// GET  /health       – report service + provider health
//
// Run:
//
// SMTP_HOST=localhost SMTP_PORT=1025 go run ./examples/http-service
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/abhipray-cpu/hashigo/internal/adapters/providers/email/smtp"
	memqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/memory"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
)

// server holds shared state for the HTTP handlers.
type server struct {
	h *hashigo.Hashigo
}

// notifyHandler accepts a JSON domain.Notification and queues it.
func (s *server) notifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var n domain.Notification
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		http.Error(w, fmt.Sprintf("invalid JSON: %v", err), http.StatusBadRequest)
		return
	}
	id, err := s.h.Send(r.Context(), &n)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

// statusHandler returns the current status of a notification.
// URL pattern: GET /status/{id}
func (s *server) statusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/status/")
	if id == "" {
		http.Error(w, "notification id required", http.StatusBadRequest)
		return
	}
	status, err := s.h.GetStatus(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// healthHandler returns the health of the service and all providers.
func (s *server) healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	h, err := s.h.Health(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	code := http.StatusOK
	if h.Status != "healthy" {
		code = http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(h)
}

func main() {
	// ── Provider: SMTP ───────────────────────────────────────────────────────────
	smtpPort, _ := strconv.Atoi(getenv("SMTP_PORT", "1025"))
	emailProvider, err := smtp.NewProvider(&smtp.Config{
		Host:     getenv("SMTP_HOST", "localhost"),
		Port:     smtpPort,
		Username: os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASS"),
		From:     getenv("SMTP_FROM", "notifications@example.com"),
		FromName: "Hashigo HTTP Service",
		UseTLS:   false,
	})
	if err != nil {
		log.Fatalf("smtp.NewProvider: %v", err)
	}

	// ── Hashigo ──────────────────────────────────────────────────────────────────
	h, err := hashigo.New(
		hashigo.WithQueue(memqueue.NewMemoryQueue()),
		hashigo.WithProvider(domain.ChannelEmail, emailProvider),
	)
	if err != nil {
		log.Fatalf("hashigo.New: %v", err)
	}

	srv := &server{h: h}

	// ── HTTP mux ─────────────────────────────────────────────────────────────────
	mux := http.NewServeMux()
	mux.HandleFunc("/notify", srv.notifyHandler)
	mux.HandleFunc("/status/", srv.statusHandler)
	mux.HandleFunc("/health", srv.healthHandler)

	addr := getenv("ADDR", ":8080")
	httpServer := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ── Graceful shutdown ────────────────────────────────────────────────────────
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Listening on %s", addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = httpServer.Shutdown(shutdownCtx)
	if err := h.Close(shutdownCtx); err != nil {
		log.Printf("hashigo close: %v", err)
	}
	log.Println("Bye.")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
