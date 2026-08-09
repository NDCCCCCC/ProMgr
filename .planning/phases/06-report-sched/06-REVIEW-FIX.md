---
phase: 06-report-sched
fixed_at: 2026-08-09T09:11:58Z
review_path: .planning/phases/06-report-sched/06-REVIEW.md
iteration: 1
findings_in_scope: 11
fixed: 8
skipped: 3
status: partial
---

# Phase 6: Code Review Fix Report

**Fixed at:** 2026-08-09T09:11:58Z
**Source review:** .planning/phases/06-report-sched/06-REVIEW.md
**Iteration:** 1

**Summary:**
- Findings in scope: 11 (2 Critical + 9 Warning; fix_scope = critical_warning)
- Fixed: 8
- Skipped: 3 (2 already-fixed Criticals detected per instructions + 1 deferred structural Warning)

**Automated verification (run after all fixes):**
- `CGO_ENABLED=0 go build ./...` — PASS (clean)
- `scripts/check_layering.sh` (service layer must not import gin/net/http) — PASS
- `go vet ./internal/service/{schedule,sync,report}/... ./internal/handler/...` — PASS
- `go test` on all 5 changed packages (schedule, schedule/jobs, sync, report, handler) — PASS (all existing tests green)

## Fixed Issues

### WR-01: Lost-update race in `Service.UpdateJob` (and sibling `Save` paths)

**Files modified:** `internal/service/schedule/instance.go`, `internal/service/sync/config.go`, `internal/service/report/template.go`
**Commit:** `29d6816`
**Status:** fixed: requires human verification
**Applied fix:** Replaced full-row `s.DB.Save(&x)` with targeted `s.DB.Model(...).Where("id = ?", id).Updates(map[string]any{...})` in three call sites:
- `schedule.Service.UpdateJob` — no longer overwrites dispatcher-owned `next_run_at` / `last_run_at` / `fail_count`.
- `sync.Service.UpdateConfig` — no longer overwrites `RunConfig`'s concurrent `last_sync_at` write.
- `report.Service.UpdateTemplate` content-unchanged branch — no longer overwrites `enabled` / `version` / `parent_id` / `template_hash` / `content` (a concurrent content-revolve flips `enabled=false`; full-row Save would flip it back).
Empty PATCH (`len(updates)==0`) now skips the write entirely instead of rewriting all columns. In-memory struct fields still assigned for accurate DTO return.

### WR-02: `UpdateTemplate` version chain is not transactional

**Files modified:** `internal/service/report/template.go`
**Commit:** `9ffe3d6`
**Status:** fixed: requires human verification
**Applied fix:** Wrapped the two writes of the content-changed branch (disable old + create new version) in `s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { ... })`. If the `Create` fails (DB error / unique-index conflict / concurrent revolve race), the `Update("enabled", false)` rollback prevents orphaning the version chain (zero enabled rows → `ErrTemplateNotFound` on every subsequent generation for that code).

### WR-04: `auto_report_completed_batch` regenerates duplicate reports daily

**Files modified:** `internal/service/schedule/jobs/auto_report.go`
**Commit:** `66b3958`
**Status:** fixed: requires human verification
**Applied fix:** Added an idempotency guard before `GenerateForBatch`: `Count` `model.ReportInstance` rows where `batch_id = batches[i].ID`; if `> 0`, skip (continue) — the batch already has its one-shot report. Count failures are logged and treated like a generate failure (`lastErr = err; continue`) so the job result surfaces the problem rather than silently double-generating.

### WR-05: `authFromQueryOrHeader` authenticates but does not enforce `PermImportMaterial`

**Files modified:** `internal/handler/import.go`
**Commit:** `fe8c810`
**Status:** fixed: requires human verification
**Applied fix:** Added `model` to the import block, then after `middleware.PutGin(c, actorVal)` added:
```go
if !actorVal.HasPerm(model.PermImportMaterial) {
    c.AbortWithStatusJSON(http.StatusForbidden, Envelope{Code: service.CodeForbidden, Message: "无权限"})
    return false
}
```
Closes the viewer→SSE authorization gap (closes 06-SECURITY.md caveat #5). Uses the existing service-layer sentinel code rather than inventing a new HTTP status.

### WR-06: `RenderHTML` panic recovery silently returns `("", nil)`

**Files modified:** `internal/service/report/render.go`
**Commit:** `acec216`
**Status:** fixed: requires human verification
**Applied fix:** Switched `RenderHTML` to named returns `(html string, err error)` and changed the deferred recover to propagate the panic as an error:
```go
defer func() {
    if r := recover(); r != nil {
        html = ""
        err = fmt.Errorf("render html: panic: %v: %w", r, ErrRenderFailed)
    }
}()
```
Local parse/execute error vars renamed (`perr`, `eerr`) to avoid shadowing the named `err`. Now a panic during `tmpl.Execute` surfaces as `ErrRenderFailed` instead of a blank 200-OK report.

### WR-07: `HandleImportStream` writes SSE headers before checking subscriber cap

**Files modified:** `internal/handler/import.go`
**Commit:** `49d27f5`
**Status:** fixed
**Applied fix:** Reordered `HandleImportStream` so `h.ImportHub.Subscribe(jobID)` (and the nil → 503 check, and `defer Unsubscribe`) runs BEFORE the SSE header writes (`Content-Type`, `Cache-Control`, `Connection`, `X-Accel-Buffering`, `c.Status(200)`). Happy-path behavior is unchanged; only the failure ordering is hardened against a future middleware that might `Flush` between the two points.

### WR-08: `Service.CreateConfig` does not validate `Direction` / `System` enum values

**Files modified:** `internal/service/sync/config.go`
**Commit:** `bf75b32`
**Status:** fixed: requires human verification
**Applied fix:** Added two `switch` enum validators after the required-fields check, before the `code` uniqueness lookup:
- `Direction` must be `""` / `inbound` / `outbound` (empty defaulted to `inbound` below); else `service.Validation({"direction": "must be inbound or outbound"})`.
- `System` must be `erp` / `mes` / `plm`; else `service.Validation({"system": "must be one of: erp, mes, plm"})`.

**Adaptation note:** REVIEW.md suggested `{erp, mes}` for `System`, but `model.SyncConfig.System`'s field comment documents `erp / mes / plm`. Used the model-documented superset `{erp, mes, plm}` so the validator rejects garbage (the finding's actual intent — `System="fake-system"`) without rejecting the legitimate documented `plm` value. Mock behavior is unaffected (it keys off `cfg.ID`, not `cfg.System`).

### WR-09: `RetryLog` does not honor `cfg.Enabled` (inconsistent with `RunConfig`)

**Files modified:** `internal/service/sync/retry.go`
**Commit:** `7f42e99`
**Status:** fixed: requires human verification
**Applied fix:** After loading the prior log's `SyncConfig` and before `MockRun`, added `if !cfg.Enabled { return 0, service.ErrSyncConfigDisabled }` — same sentinel `RunConfig` uses. An admin who disables a config now gets the same refusal on the retry path, closing the inconsistency.

## Skipped Issues

### CR-01: Stored XSS — `text/template` does NOT auto-escape HTML

**File:** `internal/service/report/render.go`
**Reason:** skipped: already fixed in 640f890 (html/template)
**Verification:** Read current `render.go` — line 24 imports `"html/template"`; `RenderHTML` (line 102) and `validateTemplateSyntax` (line 128) both use `template.New(...).Parse(...)`. The `text/template` import and the wrong auto-escape comments described in REVIEW.md are gone. No change applied (would risk regression).

### CR-02: SSE stream route is wrapped in `middleware.JWT`

**File:** `internal/handler/router.go`
**Reason:** skipped: already fixed in 640f890 (route outside JWT group)
**Verification:** Read current `router.go` — line 406 registers `v1.GET("/import/materials/:job_id/stream", api.HandleImportStream)` directly on `v1` (no middleware), and line 407 only then opens the `imports := v1.Group("/import/materials", middleware.JWT(authSvc))` JWT-wrapped group for the other 3 routes. EventSource requests now reach `HandleImportStream` / its `authFromQueryOrHeader`. No change applied.

### WR-03: SSE stream is structurally incapable of delivering real-time progress (synchronous POST)

**File:** `internal/handler/import.go:86-119`
**Reason:** skipped: structural SSE redesign — deferred (documented in REVIEW-FIX.md)
**Original issue:** `HandleImportMaterials` is synchronous — `StreamMaterials` blocks until the import finishes, then the response with `jobID` is sent. The frontend can only open the SSE stream once it knows `jobID`, by which time every `publishProgress` event was emitted into the Hub with zero subscribers (Hub.Publish drops on empty subscriber set). The terminal `completed`/`failed` events were likewise published before subscription. The SSE infrastructure therefore delivers only the initial `"subscribed"` event + heartbeats.
**Why deferred:** Per fix-scope instructions, the realistic minimal fix is option (b) drop SSE (unacceptable — breaks the demo narrative), and the proper option (a) (goroutine + context/timeout/cancellation management + terminal-event retention in the Hub) is a structural redesign that exceeds MVP scope and risks a half-working partial fix. Per instructions, "prefer skipping over a broken partial fix." The sync→SSE timing is already recorded as a known MVP caveat in `.planning/phases/06-report-sched/06-HUMAN-UAT.md` item 4.
**Recommended follow-up (post-MVP):** Dispatch `StreamMaterials` to a goroutine; allocate the `jobID` up front (the `allocJobID` path already exists), return it immediately so the frontend can subscribe while the import runs; and/or have the Hub retain the most-recent terminal event per `jobID` for a short window so a subscriber connecting right after POST completes still observes `completed`/`failed`.

---

_Fixed: 2026-08-09T09:11:58Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
