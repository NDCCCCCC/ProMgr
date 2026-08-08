---
phase: 04-materials
fix_scope: critical_warning
iteration: 1
findings_in_scope: 3
fixed: 3
skipped: 0
status: all_fixed
fixed_at: 2026-08-08T20:30:00Z
review_path: .planning/phases/04-materials/04-REVIEW.md
commits:
  - sha: b0e844f
    finding: WR-01
    title: DSL contains LIKE escape wildcards
  - sha: 1bd31ee
    finding: WR-03
    title: normalise ListAlts downstream to empty slice (JSON [])
  - sha: ee30c58
    finding: WR-02
    title: surface MaterialFormView rollback failure (no silent delete catch)
---

# Phase 04: Code Review Fix Report

**Fixed at:** 2026-08-08T20:30:00Z
**Source review:** `.planning/phases/04-materials/04-REVIEW.md`
**Iteration:** 1
**Scope:** critical_warning (3 WR findings; 5 IN findings out of scope per `4 --fix` without `--all`)

**Summary:**
- Findings in scope: 3
- Fixed: 3
- Skipped: 0
- **Status: all_fixed**

## Fixed Issues

### WR-01: DSL `contains` operator uses string concatenation (LIKE wildcard injection via `_` and `%`)

**Commit:** `b0e844f` — `fix(04): WR-01 DSL contains LIKE escape wildcards`
**Files modified:**
- `internal/service/material/dsl/escape.go` (new) — `dsl.EscapeLike(s string) string` helper
- `internal/service/material/dsl/escape_test.go` (new) — 11 unit cases (empty, plain, %, _, \, all-three, etc.)
- `internal/service/material/service.go` — `clauseSQL` "contains" arm now wraps with `dsl.EscapeLike`
- `internal/service/material/contains_test.go` (new) — service-layer E2E regression

**Applied fix:** Added a single exported helper `dsl.EscapeLike` in the dsl package (so it's reusable + testable, NOT inline in service.go). It replaces `\` first (so the escape char itself doesn't get re-escaped), then `%`, then `_`. `clauseSQL`'s "contains" arm now wraps the user value with `dsl.EscapeLike(toStr(v))` before being bound as a `LIKE` parameter. SQLite's default ESCAPE character is `\` so no SQL fragment change is needed; MySQL can opt in via explicit `ESCAPE '\\'` if/when the project switches dialect (out of scope for now).

**Caveat:** The dialect-specific `ESCAPE '\\'` clause is NOT added to the SQL fragment; SQLite's default `ESCAPE = '\'` is the only current path. If a MySQL migration is added later, this is a follow-up. This is consistent with the review's own assessment (T-DSL mitigation noted only the SQLite case is in scope).

**Test coverage:**
- 11 unit cases on `EscapeLike` (covering empty, plain, `%`, `_`, `\`, all-three combined, leading/trailing, Chinese substring).
- 5 service-layer E2E cases asserting `ListWithDSL` returns `< totalAll` for `contains "%"`, `contains "_"`, `contains "\"`, and a positive control `contains "R-MP"` that matches the R-MP-* resistor codes but NOT the full set.
- Pattern-not-overbroad guard: 4 wildcard-input cases all assert `total < totalAll` (the key regression: before fix, `LIKE '%%%'` matched all 30 seed materials).

**Verification:** `go test ./internal/service/material/...` — PASS (dsl + service). Full `go test ./...` — PASS.

---

### WR-02: MaterialFormView edit-mode submit silently swallows confirm failure with no DB-side rollback path

**Commit:** `ee30c58` — `fix(04): WR-02 surface MaterialFormView rollback failure (no silent delete catch)`
**Files modified:**
- `web/src/views/MaterialFormView.rollback.ts` (new) — `classifyRollback` pure function
- `web/src/views/MaterialFormView.rollback.test.ts` (new) — 7 node:test cases
- `web/src/views/MaterialFormView.vue` — refactored submit chain to capture confirm/delete errors and route through `classifyRollback`
- `web/tsconfig.json` — added `allowImportingTsExtensions: true` (required for `.ts` imports in the new test file; `noEmit: true` was already set)
- `web/package.json` — added `test:wr02` script: `node --experimental-strip-types --test src/views/MaterialFormView.rollback.test.ts`

**Applied fix:** Replaced the silent `deleteMaterial(id).catch(() => {})` with explicit error capture: the `try/catch` around `deleteMaterial` stores the error in `deleteError`, and a new `classifyRollback` pure function decides the outcome from `{isCreate, materialId, confirmError, deleteError}`:

| confirmError | deleteError | outcome | message | shouldNavigate | isError |
|---|---|---|---|---|---|
| null | (n/a) | `no-error` | "已创建/已更新物料" | true | false |
| err | (edit mode) | `no-rollback` | "物料已保存，但部分附件确认失败..." | true | false (warning) |
| err | null (create) | `rolled-back` | "附件关联失败，已撤销物料创建" | true | true |
| err | err (create) | `rollback-failed` | "附件关联失败且撤销主单也失败：<err>。物料 ID N 仍存在，请联系管理员手动删除。" | **false** | true |

The critical row is the last: when `deleteMaterial` itself fails, the UI shows a real error message containing the actual `deleteError.message` and the `materialId` for manual cleanup, and `shouldNavigate = false` so the user is NOT taken to a stale or non-existent detail page (the WR-02 lie).

**Test coverage:** 7 node:test cases via built-in `node --experimental-strip-types --test` (Node 22, no new dependencies):
- no-error in create + edit modes
- rolled-back (confirm fail + delete success)
- **WR-02 critical**: rollback-failed (confirm fail + delete fail) — asserts `shouldNavigate === false` (the regression the original code missed)
- no-rollback (edit mode preserves prior warning behavior)
- error-shape robustness (string / object-with-message / empty object → "未知错误" fallback)
- materialId propagation into the message

**Verification:**
- `npm run test:wr02` — 7/7 PASS
- `npx vue-tsc --noEmit` — EXIT=0 (no type regressions in MaterialFormView.vue or the new files)

**Caveat:** Uses Node 22's experimental `--experimental-strip-types` flag (TS 5.6 strict mode is enforced via `tsconfig.json`; the `.ts` extension in the import is what allows native Node execution). If the project's Node version is downgraded, the test will fail to run — but `vue-tsc --noEmit` will still catch type regressions on every CI run. This is the minimal-dependency way to add a real unit test for the decision function (no vitest/jest added).

---

### WR-03: `ListAlts` returns nil (not empty slice) when downstream query has no rows

**Commit:** `1bd31ee` — `fix(04): WR-03 normalise ListAlts downstream to empty slice (JSON [])`
**Files modified:**
- `internal/service/material/alt.go` — `ListAlts` normalises `downstream == nil` to `[]model.MaterialAlt{}` (mirroring the upstream-side fix 5 lines below); also defensively normalises `upstream` for symmetry
- `internal/service/material/alt_empty_test.go` (new) — zero-row + composite-envelope JSON-encoding assertion

**Applied fix:** Two lines added after the `Find(&downstream)` and `listUpstreamAltsUnchecked` calls:

```go
if downstream == nil {
    downstream = []model.MaterialAlt{}
}
```

and a symmetric `if upstream == nil` check for consistency. JSON encoding of nil slice yields `null`; the empty slice yields `[]` — the API contract is now `[]` for the zero-row case on both downstream and upstream.

**Test coverage:** `TestListAlts_EmptyDownstreamIsNotNil` — creates a "lonely" material with no alts either direction, calls `ListAlts`, then asserts:
1. `downstream` and `upstream` are non-nil with `len == 0`
2. `json.Marshal(downstream) == "[]"` and same for upstream
3. Composite `listResp` JSON envelope contains `"downstream":[]` and `"upstream":[]` (the actual API contract shape)

**Verification:** `go test ./internal/service/material/...` — PASS (5 new assertions, all existing tests still pass).

---

## Skipped Issues

None — all 3 in-scope findings were applied cleanly with passing tests.

---

## Final Regression

- `go test ./...` — **PASS** (all packages, 19+)
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/...` — **PASS** (no cgo, no mattn/go-sqlite3)
- `cd web && npx vue-tsc --noEmit` — **PASS** (0 errors; allowImportingTsExtensions added for the new test file)
- `cd web && npm run test:wr02` — **PASS** (7/7)

No regressions in adjacent code paths (Phase 2 board service, attachment service, handler/middleware layers all unchanged).

## Concurrency / D-27 Boundary

- Worktree used: `/tmp/sv-04-reviewfix-r4XSkF` on branch `gsd-reviewfix/04-48611`.
- No Phase 2 WIP (board/task.go) was touched.
- web/dist was NOT rebuilt.
- 3 atomic commits, each pathspec-scoped to its own finding (no `--all`, no `git add -A`).
- TDD red→green: each fix is backed by a test that was authored alongside the fix and would have caught the bug (verified by re-reading the test cases — they all assert the specific broken behavior the bug would exhibit).

---

_Fixed: 2026-08-08T20:30:00Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
