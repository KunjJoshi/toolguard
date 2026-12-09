package detections

import "github.com/KunjJoshi/toolguard/internal/detect"

const DefaultContextWidth = 10

type span struct {
	start int
	end   int
}

func Context(text string, matches []detect.Match, index, width int) (before, after string) {
	if index < 0 || index >= len(matches) {
		return "", ""
	}

	redacted, spans := detect.Redact(text, matches)
	s := spans[index]
	if s.Start < 0 {
		return "", ""
	}

	return lastRunes(redacted[:s.Start], width), firstRunes(redacted[s.End:], width)

}

func lastRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		r = r[len(r)-n:]
	}
	return string(r)
}

func firstRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}
