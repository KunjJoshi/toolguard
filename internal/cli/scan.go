package cli

import (
	"github.com/KunjJoshi/toolguard/internal/detect"
	"github.com/KunjJoshi/toolguard/internal/detections"
	"github.com/KunjJoshi/toolguard/internal/event"
)

// detection is one match plus where it was found and its surrounding
// context. The raw field text never leaves scanField.
type detection struct {
	location      string
	match         detect.Match
	contextBefore string
	contextAfter  string
}

// scanEvent runs the card detector over every argument and result field.
// In P1.2 this is replaced by the rule engine.
func scanEvent(ev event.Event) []detection {
	found := scanFields("args", ev.ArgFields)
	return append(found, scanFields("result", ev.ResultFields)...)
}

// scanFields scans a list of fields, one at a time.
func scanFields(prefix string, fields []event.Field) []detection {
	found := make([]detection, 0)
	for _, f := range fields {
		found = append(found, scanField(prefix, f)...)
	}
	return found
}

// scanField scans one field and records each match with its context.
func scanField(prefix string, f event.Field) []detection {
	matches := detect.FindCards(f.Value)
	found := make([]detection, 0, len(matches))
	for i, m := range matches {
		before, after := detections.Context(f.Value, matches, i, detections.DefaultContextWidth)
		found = append(found, detection{
			location:      fieldLocation(prefix, f.Path),
			match:         m,
			contextBefore: before,
			contextAfter:  after,
		})
	}
	return found
}

// fieldLocation builds a location like "args.body" or "result.content[0].text".
func fieldLocation(prefix, path string) string {
	if path == "" {
		return prefix
	}
	return prefix + "." + path
}
