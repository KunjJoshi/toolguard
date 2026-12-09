package detect_test

import (
	"strings"
	"testing"

	"github.com/KunjJoshi/toolguard/internal/detect"
)

func TestRedactReplacesEveryMatch(t *testing.T) {
	text := "Cards: 4111 1111 1111 1111 and 5555-5555-5555-4444."
	got, spans := detect.Redact(text, detect.FindCards(text))

	want := "Cards: 4111********1111 and 5555********4444."
	if got != want {
		t.Errorf("Redact = %q, want %q", got, want)
	}
	if len(spans) != 2 || got[spans[0].Start:spans[0].End] != "4111********1111" ||
		got[spans[1].Start:spans[1].End] != "5555********4444" {
		t.Errorf("spans = %+v do not point at the masks in %q", spans, got)
	}
}

// TestRedactIsDetectorAgnostic uses a hand-built match from a detector
// that does not exist yet, to show Redact only depends on offsets and
// Masked.
func TestRedactIsDetectorAgnostic(t *testing.T) {
	text := "token=sk_live_abcdef123456 end"
	m := detect.Match{Detector: "api_key", Start: 6, End: 26, Masked: "[REDACTED]"}
	got, _ := detect.Redact(text, []detect.Match{m})
	if got != "token=[REDACTED] end" {
		t.Errorf("Redact = %q", got)
	}
}

func TestRedactNoMatches(t *testing.T) {
	got, spans := detect.Redact("nothing here", nil)
	if got != "nothing here" || len(spans) != 0 {
		t.Errorf("Redact = (%q, %v)", got, spans)
	}
}

func TestRedactSkipsInvalidMatch(t *testing.T) {
	text := "0123456789"
	matches := []detect.Match{
		{Start: 2, End: 4, Masked: "**"},
		{Start: 3, End: 5, Masked: "##"},  // overlaps the first
		{Start: 8, End: 20, Masked: "@@"}, // past the end
	}
	got, spans := detect.Redact(text, matches)
	if got != "01**456789" {
		t.Errorf("Redact = %q, want 01**456789", got)
	}
	if spans[1].Start != -1 || spans[2].Start != -1 {
		t.Errorf("invalid matches got spans %+v", spans)
	}
}

func FuzzRedact(f *testing.F) {
	f.Add("Charge card 4111111111111111 today")
	f.Add("4111111111111111,5555555555554444")
	f.Fuzz(checkRedactProperties)
}

// checkRedactProperties asserts that no raw card digits the detector
// found survive redaction, and that every span points at its mask.
func checkRedactProperties(t *testing.T, s string) {
	matches := detect.FindCards(s)
	got, spans := detect.Redact(s, matches)
	for i, m := range matches {
		raw := s[m.Start:m.End]
		if raw != m.Masked && strings.Contains(got, raw) && !strings.Contains(s[:m.Start]+s[m.End:], raw) {
			t.Errorf("raw value %q survived redaction: %q", raw, got)
		}
		if spans[i].Start >= 0 && got[spans[i].Start:spans[i].End] != m.Masked {
			t.Errorf("span %d = %+v does not point at %q in %q", i, spans[i], m.Masked, got)
		}
	}
}
