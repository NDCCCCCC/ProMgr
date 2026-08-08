package dsl

import "strings"

// EscapeLike escapes the three SQL LIKE wildcards — `\`, `%`, `_` — in a user
// string so the caller can safely wrap it with its own wildcard delimiters
// (e.g. `%…%` for `contains`) and bind it as a parameter.
//
// The escape character is `\`, which is the default for SQLite (no explicit
// `ESCAPE` clause needed) and also recognized by MySQL when the SQL uses
// `ESCAPE '\\'`. We escape `\` FIRST so subsequent `%` / `_` insertions are
// not themselves escaped twice.
//
// The function is package-level (lowercase API is fine here) but exported as
// `EscapeLike` so the `material` service package can call it from its
// `clauseSQL` translate step without re-implementing the rule.
func EscapeLike(s string) string {
	if s == "" {
		return s
	}
	// 1) escape the escape char itself (so future escape inserts are inert)
	s = strings.ReplaceAll(s, `\`, `\\`)
	// 2) escape the multi-char wildcard
	s = strings.ReplaceAll(s, `%`, `\%`)
	// 3) escape the single-char wildcard
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
