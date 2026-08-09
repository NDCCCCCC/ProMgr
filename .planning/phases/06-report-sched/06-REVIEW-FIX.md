---
phase: 06-report-sched
fixed_at: 2026-08-09T17:55:00Z
review_path: .planning/phases/06-report-sched/06-REVIEW.md
iteration: 2
fix_scope: all
findings_in_scope: 17
fixed: 16
skipped: 1
status: partial
---

# Phase 6: Code Review Fix Report

**Fixed at:** 2026-08-09T17:55:00Z
**Source review:** .planning/phases/06-report-sched/06-REVIEW.md
**Iteration:** 2 (fix_scope=all; covers all 17 findings — 2 CR + 9 WR + 6 IN)
**Prior iteration:** iteration 1 (`06-REVIEW-FIX.md` snapshot at commit `ad4bb7c`; fix_scope=critical_warning)

**Summary:**
- Findings in scope: 17 (2 Critical + 9 Warning + 6 Info)
- Fixed (cumulative across all iterations): 16
- Skipped / deferred: 1 (WR-03 — structural SSE redesign, deferred to post-MVP)
- Fixed in THIS iteration (IN-01..IN-06): 6
- Already fixed in prior iteration (detected via idempotency check, NOT re-applied): 10 (CR-01, CR-02, WR-01, WR-02, WR-04, WR-05, WR-06, WR-07, WR-08, WR-09)

**Automated verification (run after this iteration's 6 fixes):**
- `CGO_ENABLED=0 go build ./...` — PASS (clean)
- `scripts/check_layering.sh` (service layer must not import gin/net/http) — PASS
- `go vet ./internal/middleware/... ./internal/model/... ./internal/service/{sync,schedule,import}/...` — PASS
- `go test ./internal/service/{sync,schedule,import}/... ./internal/middleware/...` — PASS (all touched packages green)
- `-race` detector NOT run (incompatible with project's `CGO_ENABLED=0` constraint; concurrency paths covered by IN-05 hub test using `recover()` + ok-bool channel-state checks)

## Per-Finding Status Table (all 17)

| ID | Severity | Title | Status | Commit | Iter |
|---|---|---|---|---|---|
| CR-01 | Critical | Stored XSS in `text/template` | already fixed (prior iter) | `640f890` | pre-1 |
| CR-02 | Critical | SSE route wrapped in JWT middleware | already fixed (prior iter) | `640f890` | pre-1 |
| WR-01 | Warning | Lost-update race in `Save` paths | already fixed (prior iter) | `29d6816` | 1 |
| WR-02 | Warning | Non-atomic version chain in `UpdateTemplate` | already fixed (prior iter) | `9ffe3d6` | 1 |
| WR-03 | Warning | SSE can't deliver progress (sync POST) | **deferred (structural)** | — | — |
| WR-04 | Warning | Daily duplicate report regeneration | already fixed (prior iter) | `66b3958` | 1 |
| WR-05 | Warning | SSE missing PermImportMaterial | already fixed (prior iter) | `fe8c810` | 1 |
| WR-06 | Warning | `RenderHTML` panic recovery silently returns ("", nil) | already fixed (prior iter) | `acec216` | 1 |
| WR-07 | Warning | SSE headers before subscriber cap check | already fixed (prior iter) | `49d27f5` | 1 |
| WR-08 | Warning | `CreateConfig` missing enum validation | already fixed (prior iter) | `bf75b32` | 1 |
| WR-09 | Warning | `RetryLog` ignores `cfg.Enabled` | already fixed (prior iter) | `7f42e99` | 1 |
| IN-01 | Info | Dead var `tokenTTLDuration` | **fixed (this iter)** | `0174e00` | 2 |
| IN-02 | Info | Polymorphic `SyncLog.Message` | **fixed (this iter)** | `b5749d1` | 2 |
| IN-03 | Info | MockRun hardcoded stale timestamp | **fixed (this iter)** | `a832d07` | 2 |
| IN-04 | Info | Hardcoded table names in JOIN | **fixed (this iter)** | `7bef76c` | 2 |
| IN-05 | Info | Hub never-close invariant undocumented | **fixed (this iter)** | `7b2a141` | 2 |
| IN-06 | Info | Buffered-channel-as-mutex | **fixed (this iter)** | `2c0cb5e` | 2 |

## Fixed This Iteration (IN-01..IN-06)

### IN-01: Dead package-level var `tokenTTLDuration`

**Files modified:** `internal/middleware/jwt.go`
**Commit:** `0174e00`
**Status:** fixed
**Applied fix:** Verified (via repo-wide grep) that `tokenTTLDuration` is referenced nowhere outside its own declaration — no `_test.go` consumes it. Deleted both the var and its `// 仅用于测试` comment, then removed the now-orphaned `"time"` import (the var was the sole `time.` user in jwt.go). The dead "JWT TTL is 24h" misdirection is gone; readers no longer reach wrong conclusions about token lifetime.
**Verification:** `CGO_ENABLED=0 go build ./...` PASS · `go vet ./internal/middleware/...` PASS.

### IN-02: `SyncLog.Message` polymorphic JSON shape

**Files modified:** `internal/model/sync.go`, `internal/service/sync/logparse.go` (NEW)
**Commit:** `b5749d1`
**Status:** fixed
**Applied fix:**
1. Added a prominent doc block to `SyncLog.Message` in `internal/model/sync.go` documenting the two shapes (`RunConfig` → raw JSON; `RetryLog` → `"[retry of #X] " + JSON`) with cross-references to the producing call sites in retry.go. Calls out that `json.Unmarshal(log.Message, ...)` breaks on retry rows and that callers should use `sync.ParseLogMessage`.
2. Added a small focused parser `ParseLogMessage(msg) (kind, retryOfID, payload)` in a new file `internal/service/sync/logparse.go`:
   - Returns `kind="run", retryOfID=0, payload=msg` for the raw-JSON shape.
   - Returns `kind="retry", retryOfID=X, payload=JSON-tail` for the prefixed shape.
   - Implemented via a single anchored regex `^\[retry of #(\d+)\] ` so arbitrary user text starting with `[` cannot be mistaken for a retry tag.
   - Constants `LogKindRun` / `LogKindRetry` exported for caller use.
   - Helper deliberately does NOT validate payload is valid JSON (keeps it focused on prefix detection; schema validation stays caller-side).

**Verification:** `CGO_ENABLED=0 go build ./...` PASS · `go vet ./internal/service/sync/...` and `./internal/model/...` PASS.
**Scope discipline:** Kept helper minimal (one exported function + 2 constants + one regex); did not refactor existing call sites (retry.go / handler sync.go) to consume it — that is follow-up scope the reviewer did not request.

### IN-03: MockRun hardcoded stale timestamp `"2026-08-09T00:00:00Z"`

**Files modified:** `internal/service/sync/mock.go`
**Commit:** `a832d07`
**Status:** fixed
**Applied fix:** Pinned `payload.Timestamp` to the Unix epoch `"1970-01-01T00:00:00Z"` (rather than dropping the field). Chose pin over drop after grep verification that the field is contractually depended-upon downstream:
- `internal/service/sync/sync_test.go:148` — `TestMockRun_OptionARealShapedPayload` asserts `payload["timestamp"]` exists.
- `web/src/api/sync.ts:170` — `MockPayload.timestamp: string` (non-optional) typed on the frontend.

The UI (`SyncLogListView.vue` / `SyncConfigListView.vue`) only renders `parseMockPayload(...).summary`, not the timestamp itself, so the UX never displayed the stale value — but the test/type contracts still required the field to exist. Pinning to epoch preserves strict determinism (test still passes), keeps the JSON shape intact, and gives an obviously-synthetic value that cannot age into "stale" the way a "write-date" timestamp does. Updated the inline comment to explain the IN-03 rationale.
**Verification:** `CGO_ENABLED=0 go build ./...` PASS · `go test ./internal/service/sync/...` PASS (determinism + shape tests both green).

### IN-04: `overdue_task_reminder` hardcoded `board_columns` / `test_tasks`

**Files modified:** `internal/service/schedule/jobs/overdue_task_reminder.go`
**Commit:** `7bef76c`
**Status:** fixed
**Applied fix:** Replaced both literal table names with `model.BoardColumn{}.TableName()` and `model.TestTask{}.TableName()` (both models have explicit `TableName()` methods verified in `internal/model/board.go`). The JOIN clause and WHERE clause now derive table names dynamically:
- JOIN — pure identifier substitution via `fmt.Sprintf("JOIN %s ON %s.id = %s.column_id", ...)`.
- WHERE — `fmt.Sprintf("%s.is_terminal = ? AND %s.updated_at < ?", ...)` for identifier substitution; the value bindings (`false`, `cutoff`) STILL go through GORM `?` placeholders to preserve SQL-injection safety for values.

If either model's `TableName()` is later overridden (or naming strategy changes), the JOIN/WHERE auto-follow; no more "JOIN to non-existent table" runtime scan failures. Adaptation note: REVIEW.md suggested `model.BoardColumn{}.TableName() / model.TestTask{}.TableName()` directly — confirmed both type names exist before applying.
**Verification:** `CGO_ENABLED=0 go build ./...` PASS · `go vet ./internal/service/schedule/...` PASS · `go test ./internal/service/schedule/...` PASS (in-memory SQLite confirms generated SQL is valid and returns expected rows).

### IN-05: `Hub.publishLocked` relies on undocumented never-close invariant

**Files modified:** `internal/service/import/hub_test.go` (NEW)
**Commit:** `7b2a141`
**Status:** fixed
**Applied fix:** Per REVIEW.md preference ("If the test is cleaner than a code change, add the test"), added a focused concurrent test file rather than a code-level refactor. Two tests:
1. `TestHub_ConcurrentPublishUnsubscribe` — 4 publisher goroutines + 8 subscriber goroutines churning Subscribe/Unsubscribe + drain against the same jobID for 200ms. Catches:
   - send-on-closed-channel panic (reproduces if anyone adds `ch close` in Unsubscribe),
   - receiving from a closed channel (the `ok==false` branch surfaces the same regression deterministically),
   - sanity assertions that the test actually drove the code paths (`publishCount >= 100`, `subCount >= 10`).
2. `TestHub_UnsubscribeDoesNotCloseChannel` — deterministic single-thread test: Subscribe → Unsubscribe → non-blocking send (under `recover()`). A future `close(ch)` regression fails this immediately with a clear localized diagnostic.

The never-close invariant is now enforced by a regression test, not just by comments. Future contributors adding `close()` will see the test fail before their change lands.

**Scope discipline:** Did not modify production `hub.go` — REVIEW.md explicitly notes "The design is sound for the current code"; the only gap was the missing test. The test-only change closes that gap without behavioral risk.
**Verification:** `CGO_ENABLED=0 go build ./...` PASS · `go vet ./internal/service/import/...` PASS · `CGO_ENABLED=0 go test ./internal/service/import/... -run TestHub` PASS.
**Race detector limitation:** `-race` requires cgo and is incompatible with the project's `CGO_ENABLED=0` constraint. The tests compensate by using `recover()` for panic detection and the channel-receive `ok` flag for closed-state detection — both work without -race and would catch the specific regression (close-in-Unsubscribe) that motivated this finding.

### IN-06: `AutoReportHandler` buffered-channel-as-mutex

**Files modified:** `internal/service/schedule/jobs/auto_report.go`
**Commit:** `2c0cb5e`
**Status:** fixed
**Applied fix:** Replaced `mu chan struct{}` (buf=1 hand-rolled mutex) with `sync.RWMutex`, aligning the code with its own existing comment ("用 RWMutex 保护 gen 字段") which had been contradicted by the actual implementation:
- Field: `mu sync.RWMutex` (was: `mu chan struct{}`).
- `NewAutoReportHandler` no longer allocates the channel (`zero value` of `sync.RWMutex` is valid).
- `SetReportGenerator(g)`: `h.mu.Lock(); defer h.mu.Unlock(); h.gen = g`.
- `currentGen()`: `h.mu.RLock(); defer h.mu.RUnlock(); return h.gen` (allows concurrent reads from tick + manual trigger).

Locking semantics preserved exactly (write-exclusive / read-shared). Added `"sync"` to the import block. Updated the comment to reference IN-06 and explain the deviation history.
**Adaptation note:** REVIEW.md mentioned "or `sync.atomic.Pointer[ReportGenerator]` per the comment's own suggestion" as an alternative; chose `sync.RWMutex` because (a) it matches the existing comment's documented intent, (b) `atomic.Pointer[T]` requires `*ReportGenerator` (pointer-to-interface) which adds an extra indirection and awkwardness, and (c) MVP code reads more naturally with RWMutex.
**Verification:** `CGO_ENABLED=0 go build ./...` PASS · `go vet ./internal/service/schedule/jobs/...` PASS · `go test ./internal/service/schedule/...` PASS.

## Already Fixed — Prior Iteration (idempotency check, NOT re-applied)

These 10 findings were detected as already-fixed in the current code state. Per the iteration 2 idempotency directive, each was marked **"skipped: already fixed (prior iteration)"** and verified by reading the current source — NO code change was applied (re-applying would risk regression or a no-op churn commit).

### CR-01: Stored XSS — `text/template` does NOT auto-escape HTML
**Reason:** skipped: already fixed (prior iteration) — commit `640f890`
**Verification:** `internal/service/report/render.go` imports `"html/template"`; `RenderHTML` and `validateTemplateSyntax` both use `template.New(...).Parse(...)`. The `text/template` import and the wrong auto-escape comments described in REVIEW.md are gone.

### CR-02: SSE stream route wrapped in `middleware.JWT`
**Reason:** skipped: already fixed (prior iteration) — commit `640f890`
**Verification:** `internal/handler/router.go` registers `v1.GET("/import/materials/:job_id/stream", api.HandleImportStream)` directly on `v1` (no JWT middleware), separate from the JWT-wrapped group for the other 3 import routes. EventSource requests now reach `HandleImportStream` / `authFromQueryOrHeader`.

### WR-01: Lost-update race in `Service.UpdateJob` (and sibling `Save` paths)
**Reason:** skipped: already fixed (prior iteration) — commit `29d6816`
**Verification:** `schedule/instance.go` `UpdateJob`, `sync/config.go` `UpdateConfig`, `report/template.go` `UpdateTemplate` all use targeted `Model(...).Where("id = ?", id).Updates(map[string]any{...})`. No full-row `Save` calls remain on these dispatcher-overlapping paths.

### WR-02: `UpdateTemplate` version chain is not transactional
**Reason:** skipped: already fixed (prior iteration) — commit `9ffe3d6`
**Verification:** `report/template.go` content-changed branch wraps both writes in `s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { ... })`.

### WR-04: `auto_report_completed_batch` regenerates duplicate reports daily
**Reason:** skipped: already fixed (prior iteration) — commit `66b3958`
**Verification:** `schedule/jobs/auto_report.go` idempotency guard: `Count` of `model.ReportInstance` rows where `batch_id = ?` before calling `GenerateForBatch`; `existing > 0` skips. (Note: this is the same file IN-06 modified in this iteration; the idempotency block was preserved untouched when applying IN-06.)

### WR-05: `authFromQueryOrHeader` does not enforce `PermImportMaterial`
**Reason:** skipped: already fixed (prior iteration) — commit `fe8c810`
**Verification:** `internal/handler/import.go` `authFromQueryOrHeader` calls `actorVal.HasPerm(model.PermImportMaterial)` after `middleware.PutGin`; failure returns 403 + `service.CodeForbidden`.

### WR-06: `RenderHTML` panic recovery silently returns `("", nil)`
**Reason:** skipped: already fixed (prior iteration) — commit `acec216`
**Verification:** `report/render.go` `RenderHTML` uses named returns `(html string, err error)`; deferred `recover()` propagates panic as `fmt.Errorf("render html: panic: %v: %w", r, ErrRenderFailed)`.

### WR-07: SSE headers written before subscriber cap check
**Reason:** skipped: already fixed (prior iteration) — commit `49d27f5`
**Verification:** `internal/handler/import.go` `HandleImportStream` calls `Subscribe` first (with nil → 503 check + `defer Unsubscribe`) BEFORE the SSE header writes.

### WR-08: `CreateConfig` does not validate Direction / System enums
**Reason:** skipped: already fixed (prior iteration) — commit `bf75b32`
**Verification:** `sync/config.go` `CreateConfig` has two `switch` validators after the required-fields check (Direction ∈ {"" / inbound / outbound}; System ∈ {erp, mes, plm}).

### WR-09: `RetryLog` does not honor `cfg.Enabled`
**Reason:** skipped: already fixed (prior iteration) — commit `7f42e99`
**Verification:** `sync/retry.go` `RetryLog` adds `if !cfg.Enabled { return 0, service.ErrSyncConfigDisabled }` after loading the original log's `SyncConfig`.

## Deferred (skipped)

### WR-03: SSE stream structurally incapable of delivering real-time progress (synchronous POST)

**File:** `internal/handler/import.go:86-119`
**Reason:** skipped: structural SSE redesign deferred (post-MVP)
**Original issue:** `HandleImportMaterials` is synchronous — `StreamMaterials` blocks until the import finishes, then the response with `jobID` is sent. The frontend can only open the SSE stream once it knows `jobID`, by which time every `publishProgress` event was emitted into the Hub with zero subscribers (Hub.Publish drops on empty subscriber set). The SSE infrastructure therefore delivers only the initial `"subscribed"` event + heartbeats.
**Why deferred:** Per iteration 2 instructions, "deferred structural redesign, SKIP again (post-MVP; documented in 06-HUMAN-UAT.md item 4). Do NOT attempt a partial fix." The proper fix (goroutine + context/timeout/cancellation + terminal-event retention in the Hub) is a structural redesign that exceeds MVP scope and risks a half-working partial fix. Documented as a known MVP caveat in `.planning/phases/06-report-sched/06-HUMAN-UAT.md` item 4.
**Recommended follow-up (post-MVP):** Dispatch `StreamMaterials` to a goroutine; allocate the `jobID` up front (the `allocJobID` path already exists), return it immediately so the frontend can subscribe while the import runs; and/or have the Hub retain the most-recent terminal event per `jobID` for a short window so a subscriber connecting right after POST completes still observes `completed`/`failed`.

---

_Fixed: 2026-08-09T17:55:00Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 2 (fix_scope=all)_
