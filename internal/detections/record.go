package detections

import "time"

const (
	ActionDeny = "deny"
	ActionAsk  = "ask"
	ActionWarn = "warn"
)

type Record struct {
	ID        string    `json:"id"`
	Time      time.Time `json:"time"`
	SessionID string    `json:"session_id"`
	Hook      string    `json:"hook"`
	Server    string    `json:"server,omitempty"`
	Tool      string    `json:"tool"`

	Location string `json:"location"`
	RuleID   string `json:"rule_id"`
	Detector string `json:"detector"`
	Subtype  string `json:"subtype"`

	Masked        string `json:"masked"`
	Start         int    `json:"start"`
	End           int    `json:"end"`
	ContextBefore string `json:"context_before"`
	ContextAfter  string `json:"context_after"`

	Action string `json:"action"`
}
