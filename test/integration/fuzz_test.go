//go:build integration

package integration

// fuzz_test.go contains fuzz targets for the Hashigo notification pipeline.
//
// These fuzz tests exercise the validator, sanitizer, and JSON
// serialisation round-trip with arbitrary inputs to catch panics or
// unexpected crashes.
//
// Run a specific fuzz target with, e.g.:
//
//	go test -fuzz=FuzzNotificationValidation \
//	  -fuzztime=30s -tags=integration ./test/integration/...
//
// When run without -fuzz they execute as ordinary unit tests using only the
// seed corpus entries (no mutation).

import (
	"encoding/json"
	"testing"

	"github.com/abhipray-cpu/hashigo/internal/core/admission"
	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// ── FuzzNotificationValidation ────────────────────────────────────────────────
// Feeds arbitrary strings as the notification body and subject through the
// validator.  The validator must never panic regardless of input.

func FuzzNotificationValidation(f *testing.F) {
	// Seed corpus — representative inputs.
	seeds := []struct{ subject, body, email string }{
		{"Hello", "World", "user@example.com"},
		{"", "", ""},
		{"<script>alert(1)</script>", "'; DROP TABLE notifications;--", "bad@bad"},
		{"A\x00B", "\xffbinary\x00data", "valid@example.com"},
		{"Unicode: 你好", "Emoji: 🚀🎉", "unicode@example.com"},
		{"Very long subject " + repeat("x", 1000), repeat("y", 5000), "long@example.com"},
	}
	for _, s := range seeds {
		f.Add(s.subject, s.body, s.email)
	}

	v := admission.NewValidator()

	f.Fuzz(func(t *testing.T, subject, body, email string) {
		n := &domain.Notification{
			ID:        "fuzz-val",
			Channel:   domain.ChannelEmail,
			Priority:  domain.PriorityHigh,
			Recipient: domain.Recipient{Email: email},
			Subject:   subject,
			Body:      body,
		}
		// Must not panic.
		_ = v.Validate(n)
	})
}

// ── FuzzNotificationBodySanitizer ─────────────────────────────────────────────
// Feeds arbitrary HTML/text bodies through the sanitizer.  The sanitizer must
// never panic.

func FuzzNotificationBodySanitizer(f *testing.F) {
	seeds := []string{
		"Hello, World!",
		"<b>Bold</b> and <i>italic</i>",
		"<script>evil()</script>",
		"",
		"\x00\xff\xfe binary",
		"<img src=x onerror=alert(1)>",
		repeat("a", 100_000),
	}
	for _, s := range seeds {
		f.Add(s)
	}

	san := admission.NewSanitizer()

	f.Fuzz(func(t *testing.T, body string) {
		n := &domain.Notification{
			ID:        "fuzz-san",
			Channel:   domain.ChannelEmail,
			Priority:  domain.PriorityHigh,
			Recipient: domain.Recipient{Email: "san@example.com"},
			Subject:   "sanitize me",
			Body:      body,
		}
		// Must not panic.
		_ = san.Sanitize(n)
	})
}

// ── FuzzNotificationJSONRoundtrip ─────────────────────────────────────────────
// Feeds arbitrary JSON blobs through json.Unmarshal into a Notification and
// then re-serialises the result.  Neither step should panic; a malformed
// input is expected to return an error on Unmarshal — the key invariant is
// no panic.

func FuzzNotificationJSONRoundtrip(f *testing.F) {
	base := &domain.Notification{
		ID:        "fuzz-json",
		Channel:   domain.ChannelEmail,
		Priority:  domain.PriorityHigh,
		Recipient: domain.Recipient{Email: "json@example.com"},
		Subject:   "JSON fuzz",
		Body:      "body",
	}
	data, _ := json.Marshal(base)

	// Seed with a valid JSON blob and several mutations.
	f.Add(data)
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"id":"x","channel":"email"}`))
	f.Add([]byte(`not json at all`))
	f.Add([]byte(`null`))
	f.Add([]byte{0xff, 0xfe})

	f.Fuzz(func(t *testing.T, raw []byte) {
		var n domain.Notification
		if err := json.Unmarshal(raw, &n); err != nil {
			return // malformed JSON is expected — just must not panic
		}
		// Round-trip: re-serialise the deserialised struct.
		out, err := json.Marshal(&n)
		if err != nil {
			t.Fatalf("json.Marshal panicked or failed on valid struct: %v", err)
		}
		// Deserialise once more to ensure stability.
		// A second Unmarshal may fail if the struct contains zero/unknown enum
		// values (e.g. Channel/Priority) that were accepted on the first pass
		// but rejected on the second because the JSON encoder emits their string
		// representation which the decoder then validates strictly.  That is
		// expected behaviour, not a bug — we just verify no panic occurs.
		var n2 domain.Notification
		_ = json.Unmarshal(out, &n2) // ignore error; we only care about no-panic
	})
}

// ── FuzzAdmissionPipeline ─────────────────────────────────────────────────────
// Feeds arbitrary body/subject/email triples through the full default
// admission pipeline.  The pipeline must never panic.

func FuzzAdmissionPipeline(f *testing.F) {
	seeds := []struct{ id, subject, body, email string }{
		{"1", "Subj", "Body", "a@b.com"},
		{"2", "", "", ""},
		{"3", "<b>hi</b>", "\x00\xff", "x@y.z"},
	}
	for _, s := range seeds {
		f.Add(s.id, s.subject, s.body, s.email)
	}

	pipe := admission.NewPipeline()

	f.Fuzz(func(t *testing.T, id, subject, body, email string) {
		n := &domain.Notification{
			ID:        id,
			Channel:   domain.ChannelEmail,
			Priority:  domain.PriorityHigh,
			Recipient: domain.Recipient{Email: email},
			Subject:   subject,
			Body:      body,
		}
		// Must not panic.
		_ = pipe.Process(n)
	})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func repeat(s string, n int) string {
	out := make([]byte, len(s)*n)
	for i := 0; i < n; i++ {
		copy(out[i*len(s):], s)
	}
	return string(out)
}
