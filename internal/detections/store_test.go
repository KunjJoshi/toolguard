package detections_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/KunjJoshi/toolguard/internal/detections"
)

func sampleRecord(id, masked string) detections.Record {
	return detections.Record{
		ID:            id,
		Time:          time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
		SessionID:     "abc-123",
		Hook:          "PreToolUse",
		Server:        "mail",
		Tool:          "send_email",
		Location:      "args.body",
		RuleID:        "TG-PII-001",
		Detector:      "credit_card",
		Subtype:       "visa",
		Masked:        masked,
		Start:         22,
		End:           41,
		ContextBefore: "e my card ",
		ContextAfter:  " for the o",
		Action:        detections.ActionDeny,
	}
}

func TestAppendAndRead(t *testing.T) {
	store := detections.NewStore(filepath.Join(t.TempDir(), "detections"))
	first := sampleRecord("id-1", "4111********1111")
	second := sampleRecord("id-2", "5555********4444")

	if _, err := store.AppendRecord("abc-123", []detections.Record{first}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AppendRecord("abc-123", []detections.Record{second}); err != nil {
		t.Fatal(err)
	}

	got, err := store.Read("abc-123")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != first || got[1] != second {
		t.Errorf("Read = %+v, want both records in order", got)
	}
}

func TestFilePermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "detections")
	store := detections.NewStore(dir)
	path, err := store.AppendRecord("abc-123", []detections.Record{sampleRecord("id-1", "4111********1111")})
	if err != nil {
		t.Fatal(err)
	}
	checkPerm(t, dir, 0o700)
	checkPerm(t, path, 0o600)
}

func checkPerm(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("%s permissions = %o, want %o", path, got, want)
	}
}

func TestInvalidSessionIDRejected(t *testing.T) {
	root := t.TempDir()
	store := detections.NewStore(filepath.Join(root, "detections"))
	for _, id := range []string{"../escape", "a/b", "a b", "x.jsonl", "..", string(make([]byte, 200))} {
		_, err := store.AppendRecord(id, []detections.Record{sampleRecord("id-1", "4111********1111")})
		if !errors.Is(err, detections.ErrInvalidSessionID) {
			t.Errorf("session %q: error = %v, want %v", id, err, detections.ErrInvalidSessionID)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "escape.jsonl")); err == nil {
		t.Error("a crafted session id wrote outside the detections folder")
	}
}

func TestEmptySessionIDUsesFallback(t *testing.T) {
	store := detections.NewStore(filepath.Join(t.TempDir(), "detections"))
	path, err := store.AppendRecord("", []detections.Record{sampleRecord("id-1", "4111********1111")})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "unknown-session.jsonl" {
		t.Errorf("path = %s, want unknown-session.jsonl", path)
	}
}

func TestReadMissingSession(t *testing.T) {
	store := detections.NewStore(filepath.Join(t.TempDir(), "detections"))
	if _, err := store.Read("nothing-here"); !errors.Is(err, detections.ErrNoDetections) {
		t.Errorf("error = %v, want %v", err, detections.ErrNoDetections)
	}
}

func TestLatestSession(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "detections")
	store := detections.NewStore(dir)
	for _, id := range []string{"older", "newer"} {
		if _, err := store.AppendRecord(id, []detections.Record{sampleRecord("id-"+id, "4111********1111")}); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "older.jsonl"), past, past); err != nil {
		t.Fatal(err)
	}

	got, err := store.LatestSession()
	if err != nil {
		t.Fatal(err)
	}
	if got != "newer" {
		t.Errorf("LatestSession = %q, want newer", got)
	}
}

func TestLatestSessionEmpty(t *testing.T) {
	store := detections.NewStore(filepath.Join(t.TempDir(), "detections"))
	if _, err := store.LatestSession(); !errors.Is(err, detections.ErrNoDetections) {
		t.Errorf("error = %v, want %v", err, detections.ErrNoDetections)
	}
}

func TestDefaultDirHonorsEnv(t *testing.T) {
	home := t.TempDir()
	t.Setenv(detections.HomeEnv, home)
	dir, err := detections.DefaultDirectory()
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(home, "detections") {
		t.Errorf("DefaultDir = %s, want %s", dir, filepath.Join(home, "detections"))
	}
}
