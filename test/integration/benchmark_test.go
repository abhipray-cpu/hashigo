//go:build integration

package integration

// benchmark_test.go contains Go benchmark functions that measure throughput
// at the integration layer: enqueue rate, worker delivery rate, and
// end-to-end Send→delivered latency under real Redis.
//
// Run with:
//
//	go test -bench=. -benchmem -tags=integration -run='^$' \
//	  -timeout=300s ./test/integration/...

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

	redisdlq "github.com/abhipray-cpu/hashigo/internal/adapters/dlq/redis"
	redisqueue "github.com/abhipray-cpu/hashigo/internal/adapters/queue/redis"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
	"github.com/abhipray-cpu/hashigo/pkg/hashigo"
	"github.com/abhipray-cpu/hashigo/test/testutil"
	"github.com/redis/go-redis/v9"
)

// benchHashigo creates an isolated Hashigo instance for a benchmark.
// It returns the instance, a cleanup function, and the underlying DLQ.
func benchHashigo(b *testing.B, prefix string, provider *stubProvider) (*hashigo.Hashigo, func()) {
	b.Helper()
	// Probe Redis — skip the benchmark if the container is not running.
	if conn, err := net.DialTimeout("tcp", testutil.DefaultRedisAddr, 2*time.Second); err != nil {
		b.Skipf("Redis not available at %s: %v", testutil.DefaultRedisAddr, err)
	} else {
		_ = conn.Close()
	}
	redisURL := fmt.Sprintf("redis://%s/0", testutil.DefaultRedisAddr)
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		b.Fatalf("parse redis URL: %v", err)
	}
	client := redis.NewClient(opts)
	q := redisqueue.NewRedisQueue(client, prefix+":q")
	dlqInst := redisdlq.NewRedisDLQWithQueue(client, prefix+":dlq", q)
	h, err := hashigo.New(
		hashigo.WithQueue(q),
		hashigo.WithProvider(domain.ChannelEmail, provider),
		hashigo.WithDLQ(dlqInst),
	)
	if err != nil {
		b.Fatalf("hashigo.New: %v", err)
	}
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = h.Close(ctx)
		_ = client.Close()
	}
	return h, cleanup
}

// benchNotif returns a notification suitable for benchmarking.
func benchNotif(id string) *domain.Notification {
	return &domain.Notification{
		ID:        id,
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Recipient: domain.Recipient{Email: "bench@example.com"},
		Subject:   "Bench",
		Body:      "benchmark body",
	}
}

// ── BenchmarkSend_Enqueue ─────────────────────────────────────────────────────
// Measures end-to-end Send() throughput (admission → Redis enqueue).
// Provider is instant-success so the benchmark measures the enqueue path.

func BenchmarkSend_Enqueue(b *testing.B) {
	stamp := fmt.Sprintf("bench-enq-%d", time.Now().UnixNano())
	provider := &stubProvider{name: "bench-enq", channel: domain.ChannelEmail}
	h, cleanup := benchHashigo(b, stamp, provider)
	defer cleanup()

	ctx := context.Background()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		id := fmt.Sprintf("%s-%d", stamp, i)
		if _, err := h.Send(ctx, benchNotif(id)); err != nil {
			b.Fatalf("Send: %v", err)
		}
	}
}

// ── BenchmarkWorkerThroughput ─────────────────────────────────────────────────
// Pre-enqueues b.N notifications then waits until all are consumed.
// Reports ns/op as the average end-to-end worker processing time.

func BenchmarkWorkerThroughput(b *testing.B) {
	stamp := fmt.Sprintf("bench-wtp-%d", time.Now().UnixNano())
	provider := &stubProvider{name: "bench-wtp", channel: domain.ChannelEmail}
	h, cleanup := benchHashigo(b, stamp, provider)
	defer cleanup()

	ctx := context.Background()

	// Enqueue all notifications before timing.
	b.ResetTimer()
	start := time.Now()

	for i := 0; i < b.N; i++ {
		id := fmt.Sprintf("%s-%d", stamp, i)
		if _, err := h.Send(ctx, benchNotif(id)); err != nil {
			b.Fatalf("Send: %v", err)
		}
	}

	// Wait until all are delivered.
	deadline := time.Now().Add(120 * time.Second)
	for time.Now().Before(deadline) {
		if atomic.LoadInt64(&provider.sendCount) >= int64(b.N) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	elapsed := time.Since(start)
	b.StopTimer()

	if atomic.LoadInt64(&provider.sendCount) < int64(b.N) {
		b.Fatalf("only %d/%d notifications delivered in %v",
			atomic.LoadInt64(&provider.sendCount), b.N, elapsed)
	}

	b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "ns/op-e2e")
}

// ── BenchmarkRawQueueEnqueue ──────────────────────────────────────────────────
// Measures raw RedisQueue.EnqueueScoped throughput (bypasses Hashigo admission).

func BenchmarkRawQueueEnqueue(b *testing.B) {
	stamp := fmt.Sprintf("bench-rawq-%d", time.Now().UnixNano())
	if conn, err := net.DialTimeout("tcp", testutil.DefaultRedisAddr, 2*time.Second); err != nil {
		b.Skipf("Redis not available: %v", err)
	} else {
		_ = conn.Close()
	}
	redisURL := fmt.Sprintf("redis://%s/0", testutil.DefaultRedisAddr)
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		b.Fatalf("parse redis URL: %v", err)
	}
	client := redis.NewClient(opts)
	defer func() { _ = client.Close() }()

	qInterface := redisqueue.NewRedisQueue(client, stamp)
	rq, ok := qInterface.(interface {
		EnqueueScoped(ctx context.Context, scope string, priority domain.Priority, n *domain.Notification) error
	})
	if !ok {
		b.Fatal("queue does not implement EnqueueScoped")
	}
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n := benchNotif(fmt.Sprintf("rq-%d-%d", time.Now().UnixNano(), i))
		if err := rq.EnqueueScoped(ctx, "bench-provider", domain.PriorityHigh, n); err != nil {
			b.Fatalf("EnqueueScoped: %v", err)
		}
	}
}

// ── BenchmarkSend_HighBurst ───────────────────────────────────────────────────
// Sends notifications in parallel (GOMAXPROCS goroutines) to measure
// concurrent admission throughput.

func BenchmarkSend_HighBurst(b *testing.B) {
	stamp := fmt.Sprintf("bench-burst-%d", time.Now().UnixNano())
	provider := &stubProvider{name: "bench-burst", channel: domain.ChannelEmail}
	h, cleanup := benchHashigo(b, stamp, provider)
	defer cleanup()

	ctx := context.Background()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			id := fmt.Sprintf("%s-%d-%d", stamp, time.Now().UnixNano(), i)
			if _, err := h.Send(ctx, benchNotif(id)); err != nil {
				b.Errorf("Send: %v", err)
			}
			i++
		}
	})
}
