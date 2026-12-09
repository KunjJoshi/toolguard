# ToolGuard

Falco-style guardrails for AI agents. ToolGuard is a general-purpose scanner for suspicious activity in what an agent does and thinks:

- **MCP and built-in tool calls:** the arguments an agent sends to a tool.
- **Tool outputs:** what comes back from those tools before the agent acts on it.
- **Agent thinking traces:** the agent's reasoning, checked for signs of suspicious intent.

It installs directly into Claude Code as a hook, inspects every event deterministically, and blocks or redacts credentials, private data and other suspicious content before it leaks.

> **Status:** Phase 0 is complete. Its first module, the **Card Detector**, finds credit card numbers in tool calls and tool outputs. `toolguard hook` runs it live inside Claude Code, blocking tool calls that contain a card and flagging tool results that do. Every detection is saved to a per-session log that `toolguard detections` lists, and `toolguard eval` runs the same scan on saved hook payloads. Later phases add the rule engine, more detectors (secrets, PII), rule packs and thinking-trace scanning.

## Modules

| Module | Scans | Status |
| --- | --- | --- |
| Card Detector | Tool arguments and tool outputs | Done (Phase 0) |
| Claude Code hook | Every `PreToolUse` and `PostToolUse` event | Done (Phase 0) |
| Detection log | Records every detection per session | Done (Phase 0) |
| Rule engine and rule packs (secrets, PII) | Tool arguments and tool outputs | Planned |
| Thinking-trace scanner | Agent reasoning | Planned |

## What Phase 0 delivers

- **Hook payload parsing:** reads Claude Code `PreToolUse` (request) and `PostToolUse` (response) payloads and turns them into a normalized event. MCP tool names such as `mcp__mail__send_email` are split into server (`mail`) and tool (`send_email`).
- **Field flattening:** every string in the tool input and tool response is scanned, with its path recorded (for example `args.body` or `result.content[0].text`).
- **Credit card detection:** finds Visa, Mastercard, Amex, Discover, JCB, UnionPay and Diners numbers, with or without spaces or dashes, and checks them with the Luhn algorithm so random digit strings are not flagged.
- **Masking:** detections are always printed masked (`4111********1111`). Raw values never appear in the output.
- **Redaction with context:** each detection keeps up to 10 characters of text on each side of the match. Every card in that text is masked first, so the context never holds a raw card number.
- **Live hook:** `toolguard hook` denies any tool call whose arguments contain a card and tells Claude when a tool result contains one. If a payload can't be checked, the call is blocked (fail closed).
- **Detection log:** every detection is saved as one JSON line in a per-session file under `~/.toolguard/detections/`, with an ID that also appears in the message Claude sees.

## Requirements

- Go 1.25 or newer (the version is set in `go.mod`)
- `make` (optional; the plain `go` commands are listed below too)

## Build

```sh
git clone https://github.com/KunjJoshi/toolguard.git
cd toolguard
make build          # or: go build -o bin/toolguard ./cmd/toolguard
```

This writes the binary to `bin/toolguard` (ignored by git). Check it runs:

```sh
./bin/toolguard version
# toolguard dev (commit 0000bca, built 11/17/2026)
```

To install it on your `PATH` instead:

```sh
go install github.com/KunjJoshi/toolguard/cmd/toolguard@latest
```

## Install into Claude Code

ToolGuard can be installed directly into Claude Code. The installer registers it as a `PreToolUse` and `PostToolUse` hook in your Claude Code settings, so every tool call and tool output is scanned automatically:

```sh
toolguard install
```

To remove the hooks again:

```sh
toolguard uninstall
```

Restart Claude Code (or start a new session) after installing or removing so it picks up the change.

### What the hook does

Claude Code runs `toolguard hook` for every tool call, built-in tools such as `Bash` and MCP tools alike:

| Hook | When a card is found | Recorded action |
| --- | --- | --- |
| `PreToolUse` | The call is denied before it runs, and Claude is told not to send card numbers through tools. | `deny` |
| `PostToolUse` | The tool has already run. Claude is told the result contains card data and not to repeat, store or send it. | `warn` |

The message Claude receives lists each masked card, where it was found and its detection ID, plus the path of the log file, and asks Claude to tell the user. For example:

```
toolguard blocked this call to Bash: it contains payment card data (4111********1111 in args.command
(detection 22fbbaeb-492c-49c1-8cfc-6999b1593d16)). Do not send card numbers through tools.
Recorded in /Users/you/.toolguard/detections/<session-id>.jsonl. Tell the user about this detection.
```

If the payload can't be read or checked, `hook` exits with status 2 and Claude Code blocks the call. If the log can't be written, the call is still blocked and the message says why the detection wasn't recorded.

## Usage

### `toolguard eval <payload.json | ->`

Scans one saved Claude Code hook payload and prints what it found. It is for testing and debugging, and never blocks anything.

```sh
./bin/toolguard eval testdata/events/pre_card.json
```

```
Event:      request mail/send_email
Session:    test-session-001
Detections: 1
Line args.body: Match credit_card/visa 4111********1111 [22:41] (...e my card 4111********1111 for the o...)
```

Each detection line shows where the value was found, the detector and card brand, the masked value, the `[start:end]` offsets of the match within that field, and the surrounding context with every card masked.

Pass `-` to read the payload from stdin:

```sh
./bin/toolguard eval - < testdata/events/pre_card.json
```

`eval` exits with status 1 if the file is missing, the JSON is invalid, the payload is larger than 16 MiB, `hook_event_name` is not `PreToolUse` or `PostToolUse`, or `tool_name` is empty.

### `toolguard detections [--session <id>]`

Lists the detections recorded for a Claude Code session. With no flag it shows the session whose log changed most recently.

```sh
./bin/toolguard detections
./bin/toolguard detections --session dfe376f4-985c-4ef5-adfc-26e6ddfe7e6e
```

```
Session:    dfe376f4-985c-4ef5-adfc-26e6ddfe7e6e
File:       /Users/you/.toolguard/detections/dfe376f4-985c-4ef5-adfc-26e6ddfe7e6e.jsonl
Detections: 2
  2026-12-09 03:58:34Z  deny  TG-PII-001  Bash  args.command  credit_card/visa 4111********1111  context "echo 4111********1111"  id 22fbbaeb-...
  2026-12-09 04:01:15Z  deny  TG-PII-001  gmail/send_message  args.body  credit_card/amex 3714*******8431  context "d number: 3714*******8431"  id 8a14c052-...
```

It exits with an error if no detections have been recorded yet or the session ID is invalid.

### `toolguard hook`

Reads one Claude Code hook payload on stdin and replies in Claude Code's hook format. `toolguard install` sets this up for you, so you don't normally run it by hand.

### `toolguard version`

Prints the version, commit and build date.

## Detection log

Detections are appended to `~/.toolguard/detections/<session-id>.jsonl`, one JSON object per line. Set `TOOLGUARD_HOME` to use a different folder in place of `~/.toolguard`. The folder is created with mode `0700` and each file with `0600`. Session IDs may contain only letters, digits and `-` (up to 128 characters). Payloads without one are logged to `unknown-session.jsonl`.

Each record looks like this:

```json
{
  "id": "22fbbaeb-492c-49c1-8cfc-6999b1593d16",
  "time": "2026-12-09T03:58:34Z",
  "session_id": "dfe376f4-985c-4ef5-adfc-26e6ddfe7e6e",
  "hook": "PreToolUse",
  "tool": "Bash",
  "location": "args.command",
  "rule_id": "TG-PII-001",
  "detector": "credit_card",
  "subtype": "visa",
  "masked": "4111********1111",
  "start": 5,
  "end": 21,
  "context_before": "echo ",
  "context_after": "",
  "action": "deny"
}
```

`server` is added for MCP tools. `action` is `deny` for blocked calls and `warn` for flagged results. Card detections all use rule ID `TG-PII-001` until the rule engine assigns IDs from rule packs.

## Testing

Run the full test suite:

```sh
make test           # or: go test ./...
```

Run static checks:

```sh
make vet            # or: go vet ./...
```

Some useful variations:

```sh
go test ./internal/detect/...        # one package and its subpackages
go test -run TestEval ./internal/cli # one test
go test -v -count=1 ./...            # verbose, bypassing the test cache
go test -cover ./...                 # coverage summary
```

### Sample payloads

`testdata/events/` holds hook payloads used by the CLI tests. You can also run them by hand:

| File | Hook | Expected result |
| --- | --- | --- |
| `pre_card.json` | `PreToolUse` | 1 detection: Visa card in `args.body` |
| `post_card.json` | `PostToolUse` | 1 detection: Mastercard in `result.content[0].text` |
| `pre_clean.json` | `PreToolUse` | No detections |
| `pre_near_miss.json` | `PreToolUse` | No detections (card-shaped number that fails Luhn) |

```sh
for f in testdata/events/*.json; do echo "== $f"; ./bin/toolguard eval "$f"; done
```

When you add a payload here, add a matching case to `evalCases` in `internal/cli/eval_test.go`. Use test card numbers only, never real ones.

### CI

GitHub Actions (`.github/workflows/ci.yml`) runs `go vet ./...` and `go test ./...` on Ubuntu and macOS for every push and pull request.

## Project layout

```
cmd/toolguard/            CLI entry point (all logic lives in internal/cli)
internal/
  cli/                    Cobra commands: eval, hook, detections, version; shared scanning in scan.go
  adapters/claudecode/    Claude Code hook payload parsing and validation
  event/                  Normalized event model, field flattening, tool name splitting
  detect/                 Detectors (Card Detector), normalization, masking, redaction, match type
    validators/           Luhn check and card brand rules
  detections/             Detection records, JSONL store, context extraction, IDs
  engine/ rules/ cond/    Rule engine (planned)
  config/ bundle/ audit/  Configuration, rule bundles, audit log (planned)
  integrate/claudecode/   Installs and removes ToolGuard's hooks in Claude Code
  ruletest/               Rule test harness (planned)
pkg/toolguard/            Public Go API (planned)
rules/                    JSON rule packs (planned)
schema/                   JSON Schema for ruleset files (planned)
docs/                     Guides for writing rules (planned)
testdata/events/          Sample hook payloads
```
