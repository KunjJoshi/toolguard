package cli

import (
	"fmt"
	"io"

	"github.com/KunjJoshi/toolguard/internal/detections"
	"github.com/spf13/cobra"
)

const sessionFlag = "session"

func newDetectionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "detections",
		Short: "List recorded detections for a session",
		Long: "detections prints the records ToolGuard saved for a Claude Code " +
			"session: the most recent session by default, or the one given with --session.",
		Args: cobra.NoArgs,
		RunE: runDetections,
	}
	cmd.Flags().String(sessionFlag, "", "session id to show (default: most recent session)")
	return cmd
}

func runDetections(cmd *cobra.Command, args []string) error {
	dir, err := detections.DefaultDirectory()
	if err != nil {
		return err
	}

	store := detections.NewStore(dir)

	session, err := cmd.Flags().GetString(sessionFlag)
	if err != nil {
		return err
	}

	if session == "" {
		if session, err = store.LatestSession(); err != nil {
			return err
		}
	}

	records, err := store.Read(session)
	if err != nil {
		return err
	}

	path, err := store.PathFor(session)
	if err != nil {
		return err
	}
	return printDetections(cmd.OutOrStdout(), session, path, records)
}

func printDetections(w io.Writer, session, path string, records []detections.Record) error {
	lines := []string{
		fmt.Sprintf("Session:    %s", session),
		fmt.Sprintf("File:       %s", path),
		fmt.Sprintf("Detections: %d", len(records)),
	}
	for _, r := range records {
		lines = append(lines, formatRecord(r))
	}
	return writeLines(w, lines)
}

func formatRecord(r detections.Record) string {
	return fmt.Sprintf("  %s  %s  %s  %s  %s  %s/%s %s  context %q  id %s",
		r.Time.Format("2006-01-02 15:04:05Z"), r.Action, r.RuleID, recordTool(r),
		r.Location, r.Detector, r.Subtype, r.Masked,
		r.ContextBefore+r.Masked+r.ContextAfter, r.ID)
}

func recordTool(r detections.Record) string {
	if r.Server == "" {
		return r.Tool
	}
	return r.Server + "/" + r.Tool
}
