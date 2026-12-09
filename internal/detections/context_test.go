package detections_test

import (
	"testing"

	"github.com/KunjJoshi/toolguard/internal/detect"
	"github.com/KunjJoshi/toolguard/internal/detections"
)

type contextCase struct {
	name       string
	text       string
	index      int
	wantBefore string
	wantAfter  string
}

// contextCases run against the real card detector, so offsets and masks
// are whatever FindCards reports.
var contextCases = []contextCase{
	{
		name:       "card in a sentence",
		text:       "Please charge my card 4111 1111 1111 1111 for the order.",
		wantBefore: "e my card ",
		wantAfter:  " for the o",
	},
	{
		name:       "card at the start",
		text:       "4111111111111111 is mine",
		wantBefore: "",
		wantAfter:  " is mine",
	},
	{
		name:       "card at the end",
		text:       "Jane Doe, card on file: 5555-5555-5555-4444",
		wantBefore: " on file: ",
		wantAfter:  "",
	},
	{
		name:       "neighbouring card appears masked, not raw",
		text:       "4111111111111111,5555555555554444",
		index:      0,
		wantBefore: "",
		wantAfter:  ",5555*****",
	},
	{
		name:       "context before second card is the first card masked",
		text:       "4111111111111111,5555555555554444",
		index:      1,
		wantBefore: "*****1111,",
		wantAfter:  "",
	},
	{
		name:       "width counts characters, not bytes",
		text:       "café ✓ número: 4111111111111111 ✓ gracias",
		wantBefore: "✓ número: ",
		wantAfter:  " ✓ gracias",
	},
}

func (tc contextCase) run(t *testing.T) {
	matches := detect.FindCards(tc.text)
	before, after := detections.Context(tc.text, matches, tc.index, detections.DefaultContextWidth)
	if before != tc.wantBefore || after != tc.wantAfter {
		t.Errorf("Context(%q, %d) = (%q, %q), want (%q, %q)", tc.text, tc.index, before, after, tc.wantBefore, tc.wantAfter)
	}
}

func TestContext(t *testing.T) {
	for _, tc := range contextCases {
		t.Run(tc.name, tc.run)
	}
}

func TestContextIndexOutOfRange(t *testing.T) {
	matches := detect.FindCards("4111111111111111")
	for _, i := range []int{-1, 1, 5} {
		before, after := detections.Context("4111111111111111", matches, i, 10)
		if before != "" || after != "" {
			t.Errorf("index %d: got (%q, %q), want empty", i, before, after)
		}
	}
}
