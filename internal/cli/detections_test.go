package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/KunjJoshi/toolguard/internal/detections"
)

func TestDetectionsShowsLatestSession(t *testing.T) {
	useTempHome(t)
	if _, err := runCLI(t, readTestdata(t, "pre_card.json"), "hook"); err != nil {
		t.Fatal(err)
	}

	out, err := runCLI(t, "", "detections")
	if err != nil {
		t.Fatalf("detections: %v\n%s", err, out)
	}
	for _, want := range []string{
		"Session:    test-session-001",
		"Detections: 1",
		"deny  TG-PII-001  mail/send_email  args.body  credit_card/visa 4111********1111",
		`context "e my card 4111********1111 for the o"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n--- output ---\n%s", want, out)
		}
	}
	if strings.Contains(out, "4111 1111 1111 1111") {
		t.Errorf("output leaks the raw card number:\n%s", out)
	}
}

func TestDetectionsForNamedSession(t *testing.T) {
	useTempHome(t)
	if _, err := runCLI(t, readTestdata(t, "post_card.json"), "hook"); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "", "detections", "--session", "test-session-001")
	if err != nil {
		t.Fatalf("detections: %v\n%s", err, out)
	}
	if !strings.Contains(out, "warn  TG-PII-001  crm/get_customer") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestDetectionsWhenNoneRecorded(t *testing.T) {
	useTempHome(t)
	_, err := runCLI(t, "", "detections")
	if !errors.Is(err, detections.ErrNoDetections) {
		t.Errorf("error = %v, want %v", err, detections.ErrNoDetections)
	}
}

func TestDetectionsRejectsBadSessionID(t *testing.T) {
	useTempHome(t)
	_, err := runCLI(t, "", "detections", "--session", "../etc")
	if !errors.Is(err, detections.ErrInvalidSessionID) {
		t.Errorf("error = %v, want %v", err, detections.ErrInvalidSessionID)
	}
}
