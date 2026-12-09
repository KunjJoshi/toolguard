package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/KunjJoshi/toolguard/internal/adapters/claudecode"
	"github.com/KunjJoshi/toolguard/internal/detections"
	"github.com/KunjJoshi/toolguard/internal/event"
	"github.com/spf13/cobra"
)

const exitBlock = 2
const cardRuleID = "TG-PII-001"

func newHookCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hook",
		Short: "Run as a Claude Code PreToolUse/PostToolUse hook",
		Long: "hook reads one Claude Code hook payload on stdin and checks it.\n" +
			"PreToolUse: a card in the arguments denies the call.\n" +
			"PostToolUse: a card in the result is reported to Claude.\n" +
			"If the payload cannot be checked, the call is blocked (fail closed).",
		Args: cobra.NoArgs,
		RunE: runHook,
	}
}

func runHook(cmd *cobra.Command, args []string) error {
	payload, err := claudecode.ParsePayload(cmd.InOrStdin())
	if err != nil {
		return failClosed(err)
	}

	ev := payload.ToEvent()
	found := fieldsToCheck(ev)
	if len(found) == 0 {
		return nil
	}

	records, err := buildRecords(payload.HookEventName, ev, found, time.Now().UTC())
	if err != nil {
		return failClosed(err)
	}
	saved := saveRecords(ev.SessionID, records)

	if err := claudecode.WriteBlock(cmd.OutOrStdout(), payload.HookEventName, hookReason(ev, records, saved)); err != nil {
		return failClosed(err)
	}

	return nil
}

func fieldsToCheck(ev event.Event) []detection {
	if ev.Direction == event.DirResponse {
		return scanFields("result", ev.ResultFields)
	}

	return scanFields("args", ev.ArgFields)
}

func failClosed(err error) error {
	return &exitError{
		code: exitBlock,
		err:  fmt.Errorf("could not check this tool call, so it was blocked: %w", err),
	}
}

func actionFor(ev event.Event) string {
	if ev.Direction == event.DirResponse {
		return detections.ActionWarn
	}
	return detections.ActionDeny
}

func buildRecords(hook string, ev event.Event, found []detection, now time.Time) ([]detections.Record, error) {
	records := make([]detections.Record, 0, len(found))
	for _, d := range found {
		id, err := detections.NewID()
		if err != nil {
			return nil, err
		}
		records = append(records, detections.Record{
			ID:            id,
			Time:          now,
			SessionID:     ev.SessionID,
			Hook:          hook,
			Server:        ev.Server,
			Tool:          ev.Tool,
			Location:      d.location,
			RuleID:        cardRuleID,
			Detector:      d.match.Detector,
			Subtype:       d.match.Subtype,
			Masked:        d.match.Masked,
			Start:         d.match.Start,
			End:           d.match.End,
			ContextBefore: d.contextBefore,
			ContextAfter:  d.contextAfter,
			Action:        actionFor(ev),
		})
	}
	return records, nil
}

type saveResult struct {
	path string
	err  error
}

func saveRecords(sessionID string, records []detections.Record) saveResult {
	dir, err := detections.DefaultDirectory()
	if err != nil {
		return saveResult{err: err}
	}

	path, err := detections.NewStore(dir).Append(sessionID, records)
	return saveResult{path: path, err: err}
}

func hookReason(ev event.Event, records []detections.Record, saved saveResult) string {
	items := make([]string, 0, len(records))
	for _, d := range records {
		items = append(items, fmt.Sprintf("%s in %s (detection %s)", d.Masked, d.Location, d.ID))
	}

	list := strings.Join(items, ", ")

	var msg string
	if ev.Direction == event.DirResponse {
		msg = fmt.Sprintf("toolguard: the result of %s contains payment card data (%s). "+
			"Do not repeat, store or send these values.", toolLabel(ev), list)
	} else {
		msg = fmt.Sprintf("toolguard blocked this call to %s: it contains payment card data (%s). "+
			"Do not send card numbers through tools.", toolLabel(ev), list)
	}
	return msg + " " + savedNote(saved) + " Tell the user about this detection."
}

func savedNote(saved saveResult) string {
	if saved.err != nil {
		return fmt.Sprintf("The detection could not be recorded: %v.", saved.err)
	}
	return fmt.Sprintf("Recorded in %s.", saved.path)
}
