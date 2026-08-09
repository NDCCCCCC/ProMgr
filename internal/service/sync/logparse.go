// Package sync — logparse.go provides a parser for the polymorphic SyncLog.Message column.
//
// Background (see also model.SyncLog.Message field doc):
// SyncLog.Message persists two distinct shapes side-by-side in the same free-text column
// (a deliberate trade-off honoring the 06-03b plan invariant "no new GORM column for retry"):
//
//   - kind "run":   Message = MockRun.PayloadJSON                    (raw JSON)
//   - kind "retry": Message = "[retry of #X] " + MockRun.PayloadJSON (prefixed JSON)
//
// where X is the original SyncLog.ID being retried. The prefix tags retry rows so the linkage
// is recoverable without a foreign-key column, but the prefix is not valid JSON, so a naive
// json.Unmarshal(log.Message, ...) breaks on retry rows.
//
// ParseLogMessage is the single entry point that handles both shapes; callers SHOULD use it
// instead of hand-rolling prefix-stripping logic.
package sync

import (
	"regexp"
	"strconv"
	"strings"
)

// retryPrefixRe matches the "[retry of #X] " prefix emitted by RetryLog (X = decimal uint).
// anchored at start of string; the trailing space is required (matches the Sprintf format
// "[retry of #%d] " verbatim — see retry.go).
var retryPrefixRe = regexp.MustCompile(`^\[retry of #(\d+)\] `)

// Log message kinds returned by ParseLogMessage.
const (
	// LogKindRun is the kind for a Message produced by Service.RunConfig (raw JSON, no prefix).
	LogKindRun = "run"
	// LogKindRetry is the kind for a Message produced by Service.RetryLog (prefixed JSON).
	LogKindRetry = "retry"
)

// ParseLogMessage parses a SyncLog.Message value into (kind, retryOfID, payload).
//
// Returns:
//   - kind == LogKindRun  when msg has no retry prefix; retryOfID == 0, payload == msg.
//   - kind == LogKindRetry when msg starts with "[retry of #X] "; retryOfID == X (the
//     original SyncLog.ID being retried), payload == the JSON tail after the prefix.
//
// The returned payload is the JSON portion in both cases; callers feed it to json.Unmarshal
// to deserialize the mockPayload shape (see mock.go). ParseLogMessage itself does NOT validate
// that payload is valid JSON — that is the caller's responsibility (cheaper to keep this
// function focused on prefix-shape detection only, and lets callers apply their own schema).
//
// The prefix regex is anchored at start-of-string and requires the literal "[retry of #<digits>] "
// form; arbitrary user-supplied prefixes that happen to start with "[" are NOT mistaken for
// retry rows because the inner "#<digits>" shape is constrained.
func ParseLogMessage(msg string) (kind string, retryOfID int, payload string) {
	if loc := retryPrefixRe.FindStringSubmatchIndex(msg); loc != nil {
		// loc[2:4] is the start/end index of the digits capture group.
		idStr := msg[loc[2]:loc[3]]
		id, err := strconv.Atoi(idStr)
		if err != nil {
			// Regex guarantees ASCII digits only; Atoi failure is theoretically unreachable.
			// Defensive: treat as a run-shape row if the impossible happens.
			return LogKindRun, 0, msg
		}
		// loc[0] is the start of the whole match (=0, anchored); loc[1] is the end (after the
		// trailing space); slicing msg[loc[1]:] gives the JSON tail.
		return LogKindRetry, id, strings.TrimSpace(msg[loc[1]:])
	}
	return LogKindRun, 0, msg
}
