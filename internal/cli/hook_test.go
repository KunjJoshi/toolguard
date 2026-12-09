package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KunjJoshi/toolguard/internal/detections"
)

func readTestdata(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(testdataPath(name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// useTempHome points ToolGuard's home folder at a fresh temp folder, so
// tests never write to the real ~/.toolguard.
func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv(detections.HomeEnv, home)
	return home
}

func readRecords(t *testing.T, home, session string) []detections.Record {
	t.Helper()
	records, err := detections.NewStore(filepath.Join(home, "detections")).Read(session)
	if err != nil {
		t.Fatal(err)
	}
	return records
}

type preToolUseResponse struct {
	HookSpecificOutput struct {
		PermissionDecision       string `json:"permissionDecision"`
		PermissionDecisionReason string `json:"permissionDecisionReason"`
	} `json:"hookSpecificOutput"`
}

func TestHookDeniesCardInRequest(t *testing.T) {
	useTempHome(t)
	out, err := runCLI(t, readTestdata(t, "pre_card.json"), "hook")
	if err != nil {
		t.Fatalf("hook: %v", err)
	}

	var got preToolUseResponse
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	h := got.HookSpecificOutput
	if h.PermissionDecision != "deny" {
		t.Errorf("permissionDecision = %q, want deny", h.PermissionDecision)
	}
	if !strings.Contains(h.PermissionDecisionReason, "4111********1111 in args.body") {
		t.Errorf("reason = %q", h.PermissionDecisionReason)
	}
	if strings.Contains(out, "4111 1111 1111 1111") {
		t.Errorf("output leaks the raw card number: %s", out)
	}
}

func TestHookRecordsDetection(t *testing.T) {
	home := useTempHome(t)
	out, err := runCLI(t, readTestdata(t, "pre_card.json"), "hook")
	if err != nil {
		t.Fatalf("hook: %v", err)
	}

	records := readRecords(t, home, "test-session-001")
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}
	r := records[0]
	checks := map[string][2]string{
		"session":        {r.SessionID, "test-session-001"},
		"hook":           {r.Hook, "PreToolUse"},
		"server":         {r.Server, "mail"},
		"tool":           {r.Tool, "send_email"},
		"location":       {r.Location, "args.body"},
		"rule":           {r.RuleID, "TG-PII-001"},
		"detector":       {r.Detector, "credit_card"},
		"subtype":        {r.Subtype, "visa"},
		"masked":         {r.Masked, "4111********1111"},
		"context before": {r.ContextBefore, "e my card "},
		"context after":  {r.ContextAfter, " for the o"},
		"action":         {r.Action, "deny"},
	}
	for name, pair := range checks {
		if pair[0] != pair[1] {
			t.Errorf("%s = %q, want %q", name, pair[0], pair[1])
		}
	}
	if r.ID == "" || r.Time.IsZero() {
		t.Errorf("record missing id or time: %+v", r)
	}

	var got preToolUseResponse
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	reason := got.HookSpecificOutput.PermissionDecisionReason
	if !strings.Contains(reason, "detection "+r.ID) || !strings.Contains(reason, "test-session-001.jsonl") {
		t.Errorf("reason does not name the detection and its file: %q", reason)
	}
}

func TestHookRecordsOneRecordPerDetection(t *testing.T) {
	home := useTempHome(t)
	payload := `{"session_id":"multi-1","hook_event_name":"PreToolUse","tool_name":"mcp__mail__send_email",` +
		`"tool_input":{"body":"4111111111111111 and 5555-5555-5555-4444","note":"6011111111111117"}}`
	if _, err := runCLI(t, payload, "hook"); err != nil {
		t.Fatal(err)
	}

	records := readRecords(t, home, "multi-1")
	if len(records) != 3 {
		t.Fatalf("got %d records, want 3", len(records))
	}
	if records[0].ID == records[1].ID || records[1].ID == records[2].ID {
		t.Error("records share an id")
	}
}

func TestHookRecordsAppendAcrossCalls(t *testing.T) {
	home := useTempHome(t)
	for i := 0; i < 2; i++ {
		if _, err := runCLI(t, readTestdata(t, "pre_card.json"), "hook"); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(readRecords(t, home, "test-session-001")); got != 2 {
		t.Errorf("got %d records after two calls, want 2", got)
	}
}

func TestHookStillBlocksWhenRecordingFails(t *testing.T) {
	home := t.TempDir()
	blocker := filepath.Join(home, "not-a-folder")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(detections.HomeEnv, blocker)

	out, err := runCLI(t, readTestdata(t, "pre_card.json"), "hook")
	if err != nil {
		t.Fatalf("hook: %v", err)
	}
	var got preToolUseResponse
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	h := got.HookSpecificOutput
	if h.PermissionDecision != "deny" {
		t.Errorf("permissionDecision = %q, want deny", h.PermissionDecision)
	}
	if !strings.Contains(h.PermissionDecisionReason, "could not be recorded") {
		t.Errorf("reason does not mention the failed recording: %q", h.PermissionDecisionReason)
	}
}

func TestHookAllowsCleanRequestSilently(t *testing.T) {
	home := useTempHome(t)
	for _, name := range []string{"pre_clean.json", "pre_near_miss.json"} {
		out, err := runCLI(t, readTestdata(t, name), "hook")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if out != "" {
			t.Errorf("%s: expected no output (allow), got %q", name, out)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "detections")); err == nil {
		t.Error("a clean call created detection records")
	}
}

func TestHookFlagsCardInResult(t *testing.T) {
	home := useTempHome(t)
	out, err := runCLI(t, readTestdata(t, "post_card.json"), "hook")
	if err != nil {
		t.Fatalf("hook: %v", err)
	}

	var got struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if got.Decision != "block" {
		t.Errorf("decision = %q, want block", got.Decision)
	}
	if !strings.Contains(got.Reason, "5555********4444 in result.content[0].text") {
		t.Errorf("reason = %q", got.Reason)
	}
	if strings.Contains(out, "5555-5555-5555-4444") {
		t.Errorf("output leaks the raw card number: %s", out)
	}

	records := readRecords(t, home, "test-session-001")
	if len(records) != 1 || records[0].Action != "warn" || records[0].ContextBefore != " on file: " {
		t.Errorf("unexpected records: %+v", records)
	}
}

func TestHookFailsClosedOnBadPayload(t *testing.T) {
	useTempHome(t)
	inputs := []string{``, `not json`, `{"tool_name":"Bash"}`, `{"hook_event_name":"PreToolUse"}`}
	for _, in := range inputs {
		_, err := runCLI(t, in, "hook")
		var e *exitError
		if !errors.As(err, &e) || e.code != exitBlock {
			t.Errorf("input %q: error = %v, want exit code %d", in, err, exitBlock)
		}
	}
}

func TestExitCodeFor(t *testing.T) {
	if got := exitCodeFor(errors.New("plain")); got != 1 {
		t.Errorf("plain error exit code = %d, want 1", got)
	}
	if got := exitCodeFor(&exitError{code: 2, err: errors.New("x")}); got != 2 {
		t.Errorf("exitError exit code = %d, want 2", got)
	}
}
