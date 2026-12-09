package detect

import (
	"strings"
)

func applicable(m Match, prev, textLen int) bool {
	return m.Start >= prev && m.Start <= m.End && m.End <= textLen
}

func Redact(text string, matches []Match) (string, []Span) {
	var b strings.Builder
	b.Grow(len(text))
	spans := make([]Span, 0, len(matches))

	prev := 0
	for _, m := range matches {
		if !applicable(m, prev, len(text)) {
			spans = append(spans, Span{Start: -1, End: -1})
			continue
		}
		b.WriteString(text[prev:m.Start])
		start := b.Len()
		b.WriteString(m.Masked)
		spans = append(spans, Span{Start: start, End: b.Len()})
		prev = m.End
	}

	b.WriteString(text[prev:])
	return b.String(), spans
}
