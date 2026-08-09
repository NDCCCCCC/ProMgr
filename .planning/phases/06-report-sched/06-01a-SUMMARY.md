---
phase: 06-report-sched
plan: 01a
subsystem: schedule (backend slice)
tags: [cron, scheduler, rbac, dependency-injection, gorm]
requires:
  - internal/model/schedule.go (ScheduleJob + ScheduleLog GORM models, Phase 1 pre-existing)
  - internal/service/attachment/gc.go (RunGC signature for attachment_gc job)
  - robfig/cron/v3 v3.0.1 (pre-pinned in go.mod)
provides:
  - internal/service/schedule/dispatcher.go — robfig/cron @every 1m tick + bounded worker pool (cap 4) + atomic next_run_at claim + panic-safe handler invocation + graceful shutdown
  - internal/service/schedule/jobs.go — HandlerRegistry factory + 3 handler key constants
  - internal/service/schedule/jobs/* — Result/JobHandler types, ReportGenerator interface, 3 built-in handlers (attachment_gc, overdue_task_reminder, auto_report_completed_batch)
  - internal/service/schedule/instance.go — ListJobs/GetJob/UpdateJob/TriggerManual/ListLogs CRUD + ValidateCronSpec
  - internal/service/schedule/errors.go — sentinel re-export pattern (10070-10074)
  - service.SetReportGenerator late-binding entry point (06-02a injects concrete report.Service)
affects:
  - internal/service/errors.go (appended 5 SCHED sentinels 10070-10074 — no renumbering)
  - internal/model/rbac.go (appended PermScheduleRead/Write + tester/viewer matrix)
  - internal/db/seed.go (appended 3 built-in schedule_jobs + 2 perm descriptions + seedScheduleJobsInto)
  - internal/db/seed_test.go (bumped hardcoded perm counts: 35→37 perm rows, 73→77 role-perm rows)
tech-stack:
  added: []
  patterns:
    - robfig/cron/v3 standard parser + Schedule.Next for next_run_at computation
    - bounded semaphore (chan struct{}, cap=4) + sync.WaitGroup for graceful shutdown (T-06-01a)
    - atomic UPDATE...WHERE next_run_at<=now for double-fire prevention (T-06-01b)
    - ValidateCronSpec string-prefix check rejects @every <60s (T-06-01c)
    - ReportGenerator interface (D-T-DI) — handler consumes, 06-02a provides
    - safeInvoke defer-recover isolates per-task fault (panic → failed Result, not process crash)
key-files:
  created:
    - internal/service/schedule/dispatcher.go
    - internal/service/schedule/jobs.go
    - internal/service/schedule/instance.go
    - internal/service/schedule/errors.go
    - internal/service/schedule/dispatcher_test.go
    - internal/service/schedule/instance_test.go
    - internal/service/schedule/jobs/result.go
    - internal/service/schedule/jobs/attachment_gc.go
    - internal/service/schedule/jobs/overdue_task_reminder.go
    - internal/service/schedule/jobs/auto_report.go
    - internal/service/schedule/jobs/auto_report_test.go
  modified:
    - internal/service/errors.go
    - internal/model/rbac.go
    - internal/db/seed.go
    - internal/db/seed_test.go
decisions:
  - Dispatcher constructs attachment.Service internally with empty UploadDir (RunGC only reads DB + stored_path; UploadDir is unused on GC path) — keeps NewDispatcher signature aligned with plan (db, reportGen only)
  - ReportGenerator interface lives in jobs subpackage (not parent schedule package); NewDispatcher accepts jobs.ReportGenerator — Go package qualifier omitted in plan signature, qualified in actual code
  - jobs/result.go created as 4th file in jobs subpackage for Result+JobHandler types (Rule 3 — types need a home; alternatives create import cycle or weird type-per-handler-file coupling)
  - overdue_task_reminder uses updated_at staleness (7d threshold) instead of due_at — TestTask has no DueAt column; updated_at is the correct staleness proxy for "non-terminal + idle" tasks
  - SetReportGenerator late-binding path: main.go constructs dispatcher with nil gen first; after report.Service (06-02a) is built, dispatcher.SetReportGenerator wires it — avoids forcing strict construction ordering in main.go
  - manual trigger does NOT claim next_run_at (would race with cron tick) — separate invokeForManual path that only runs handler + writes log; manual-trigger failures do not bump fail_count (keep that metric as "automatic-schedule health" signal)
metrics:
  duration: ~10min
  completed: 2026-08-09
  tasks: 2
  files: 15 (11 created + 4 modified)
  tests-added: 28 (15 schedule + 6 schedule/jobs + 7 edge cases across both files)
  go-build: PASS
  cross-compile: PASS (CGO_ENABLED=0 GOOS=linux GOARCH=amd64)
  layering: PASS
---

# Phase 6 Plan 01a: Scheduler Service Backend Slice Summary

**One-liner:** robfig/cron @every 1m dispatcher scanning `schedule_jobs` with bounded worker pool + atomic next_run_at claim (T-06-01a/b race + DoS mitigations) + 3 built-in handlers (attachment_gc / overdue_task_reminder / auto_report_completed_batch) + `ReportGenerator` interface defined in jobs subpackage for 06-02a to implement via `SetReportGenerator` late binding.

## What Was Built

### Core dispatcher (`internal/service/schedule/dispatcher.go`)

- `NewDispatcher(db, reportGen)` constructs `attachment.Service` internally (GC-only path doesn't need UploadDir/TempTTL), then wires the 3-handler registry via `NewHandlerRegistry` (in `jobs.go`)
- `Start(ctx)` registers `@every 1m` tick func on `robfig/cron` and starts the cron
- `tick(ctx)` scans `status='enabled' AND next_run_at<=now`, dispatches each due job through a bounded semaphore (cap `MaxConcurrentJobs=4`), waits for all to finish (`wg.Wait`) — T-06-01a goroutine-leak mitigation
- `dispatch(ctx, a, job)` does atomic `UPDATE schedule_jobs SET next_run_at=?, last_run_at=? WHERE id=? AND status='enabled' AND next_run_at<=?` — if `RowsAffected==0`, the job was claimed by another path (manual trigger or previous tick) and is skipped (T-06-01b race mitigation). On success, invokes handler via `safeInvoke` (defer-recover isolates panics → `Result.Status=failed`), writes `schedule_logs` row, bumps `fail_count` on failure or resets it to 0 on success
- `Stop()` cancels ctx → waits for in-flight handlers → stops cron (graceful shutdown)
- `SetReportGenerator(g)` is the late-binding entry point for 06-02a (delegates to `AutoReportHandler.SetReportGenerator`)
- `ValidateCronSpec(spec)` rejects sub-minute `@every` (T-06-01c) via string-prefix check + `cron.ParseStandard`
- `BuildSystemActor()` constructs `UserID=0, Username="system", Role=admin, Perms=AllPermCodes-as-set` (T-06-01d)

### Built-in handlers (`internal/service/schedule/jobs/*.go`)

- `result.go`: `Result{Status, Message}` + `JobHandler` type + `Success/Failed/Skipped` factories (Rule 3 helper file for type home)
- `attachment_gc.go`: `NewAttachmentGC(attSvc)` wraps `attachment.Service.RunGC` (T-REP invariant preserved — `state='temp'` hard-coded in RunGC)
- `overdue_task_reminder.go`: `NewOverdueTaskReminder(db)` JOINs `board_columns` to filter non-terminal + `updated_at < now - 7d` (TestTask has no `due_at`; `updated_at` is the correct staleness proxy)
- `auto_report.go`: defines `ReportGenerator` interface (`GenerateForBatch(ctx, actor, batchID, templateID) (uint, error)`) + `AutoReportHandler` struct; `nil` gen returns `Skipped` (06-02a-pending state); concrete gen delegates to interface for each `status='completed'` batch

### Instance/CRUD layer (`internal/service/schedule/instance.go`)

- `ListJobs` / `GetJob` / `UpdateJob` / `TriggerManual` / `ListLogs` / `BuiltinHandlerKeys`
- `UpdateJob` validates cron via `ValidateCronSpec` and recomputes `next_run_at` on spec change
- `TriggerManual` re-checks `status='enabled'` (D-19 double-end invariant) and routes through `Dispatcher.invokeForManual` (separate path from `dispatch` — does NOT claim `next_run_at`, doesn't bump `fail_count`)

### RBAC + sentinels + seed (append-only modifications)

- `internal/model/rbac.go`: `PermScheduleRead` (tester+viewer) + `PermScheduleWrite` (admin only), appended to `AllPermCodes` and `RolePermissionMatrix`
- `internal/service/errors.go`: 5 SCHED sentinels `CodeScheduleJobNotFound..CodeScheduleLogNotFound` (10070-10074), no existing codes renumbered
- `internal/db/seed.go`: `seedScheduleJobsInto` inserts 3 rows with `next_run_at` computed at seed time via `cron.ParseStandard(spec).Next(now)` (avoids "seed → immediate fire" pitfall). `computeNextRunAt` duplicates dispatcher's `computeNextRun` deliberately — keeps `db` package independent of `internal/service/...` (D-27 invariant)

## Verification

| Check | Command | Result |
|-------|---------|--------|
| Plan-named tests | `go test ./internal/service/schedule/... -run 'Test(ListJobs\|TriggerManual\|Dispatch_WritesLog\|BuiltinJobs\|ReportGeneratorInterface)' -v` | 5/5 PASS |
| All schedule tests | `go test ./internal/service/schedule/... -v` | 28 PASS (15 schedule + 6 schedule/jobs + 7 edge cases) |
| Full project tests | `go test ./...` | PASS (no regressions; pre-existing db tests updated for new perm counts) |
| Layering guard | `bash scripts/check_layering.sh` | PASS (service/... still gin/net/http-free) |
| Cross-compile | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...` | PASS |

## Success Criteria (from plan)

- [x] Three built-in jobs seeded (`attachment_gc` 0 3 * * *, `overdue_task_reminder` 0 9 * * *, `auto_report_completed_batch` 0 9 * * * — Q5 default)
- [x] Dispatcher scans due rows every minute (`@every 1m` cron + atomic claim)
- [x] Manual trigger writes log (TestTriggerManual + TestListLogs)
- [x] `ReportGenerator` interface defined; `SetReportGenerator` late binding path ready for 06-02a
- [x] No new GORM models (only uses pre-existing `ScheduleJob`/`ScheduleLog`)
- [x] No renumbered sentinels (errors.go 10020 / 10050-10064 / NCR block all preserved)
- [x] Service layer stays gin/net/http-free (layering check PASS)

## Acceptance Criteria (from plan)

- [x] `errors.go` preserves 10020, 10054-10064 and adds 10070-10074 contiguous
- [x] `rbac.go` `AllPermCodes` ends with `PermScheduleRead, PermScheduleWrite`
- [x] `seed.go` creates exactly 3 `schedule_jobs` with the named handlers and `auto_report` cron_spec="0 9 * * *"
- [x] `schedule/jobs/auto_report.go` defines `ReportGenerator` interface with single method `GenerateForBatch(ctx, actor.Actor, batchID uint, templateID uint) (uint, error)`
- [x] `NewDispatcher` accepts `ReportGenerator` param (qualified as `jobs.ReportGenerator` in actual Go signature)
- [x] `auto_report.go` imports NOTHING from `internal/service/report` (proven by: package compiles, reflect-based test asserts interface kind)
- [x] `service/schedule/**` contains zero gin/net/http imports (layering check PASS)
- [x] Named tests exit 0

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 — Blocking fix] Created `jobs/result.go` (4th file in jobs subpackage)**
- **Found during:** Task 1 implementation
- **Issue:** `Result` struct + `JobHandler` type need a home. Plan's `jobs.go` lives in the parent `schedule` package (registry), not the subpackage. Putting types in parent creates an import cycle (subpackages would have to import parent to return `Result`); putting them in any single handler file (`attachment_gc.go` etc.) makes that file a "types驻点" which is semantically unclear.
- **Fix:** Created `internal/service/schedule/jobs/result.go` for `Result` + `JobHandler` + factory helpers (`Success`/`Failed`/`Skipped`). All 3 handlers + tests share these types cleanly.
- **Files modified:** new file `internal/service/schedule/jobs/result.go` (not in plan's `files_modified` list)

**2. [Rule 3 — Blocking fix] `NewDispatcher` constructs `attachment.Service` internally**
- **Found during:** Task 1 implementation
- **Issue:** Plan signature `NewDispatcher(db, reportGen)` doesn't accept an `attachment.Service`, but the `attachment_gc` handler needs one to call `RunGC`. Constructing it in main.go and passing it in would change the signature; requiring main.go to pass UploadDir/TempTTL config would also change the signature.
- **Fix:** `NewDispatcher` constructs `attachment.NewService(db, "", time.Hour)` internally. This is safe because `RunGC` only reads `db` + `att.StoredPath` (full path stored in DB row) — it never uses `UploadDir` or `TempTTL` (those are upload-path concerns). Empty string + zero duration are dummy values for the GC-only path.
- **Files modified:** `internal/service/schedule/dispatcher.go` (constructor)
- **Trade-off documented in code comment:** "GC-only 用空串/零值是安全的（D-26: 隔离的依赖构造）"

**3. [Rule 3 — Blocking fix] Pre-existing `seed_test.go` perm-count assertions broke**
- **Found during:** Task 1 verification (`go test ./internal/db/...`)
- **Issue:** `TestSeedIdempotent` and `TestSeedRolePermissionMatrix` hardcoded `permCount=35`, `rpCount=73`, `tester=26`, `viewer=12`. My plan-driven RBAC additions (+1 schedule perm to tester and viewer) bumped these to 37/77/27/13. Tests must track plan-driven matrix changes (hardcoded counts are inherently fragile).
- **Fix:** Updated `seed_test.go` to the new expected counts (37 perms, 77 role-perms, admin=37/tester=27/viewer=13) with comments pointing to Phase 6 06-01a as the source of the delta.
- **Files modified:** `internal/db/seed_test.go`

**4. [Rule 1 — Bug] `invokeForManual` originally called `safeInvoke` twice**
- **Found during:** Task 2 test writing
- **Issue:** Initial implementation extracted `Status` and `Message` from two separate `safeInvoke` calls, which would invoke the handler twice per manual trigger (double side effects — e.g., `attachment_gc` would delete files twice, `auto_report` would generate 2 reports per click).
- **Fix:** Single `safeInvoke` call returning a `jobs.Result`, then return that result directly. `Result = jobs.Result` type alias makes the conversion implicit.
- **Files modified:** `internal/service/schedule/instance.go`

**5. [Rule 2 — Critical functionality] Added `TestReportGeneratorInterface_NoReportImport` via reflect (not source-scan)**
- **Found during:** Task 2 test writing
- **Issue:** Plan acceptance requires verifying `auto_report.go` doesn't import `internal/service/report`. Source-scan tests are brittle (working-directory dependent) and redundant — if `auto_report.go` imported `internal/service/report`, the package wouldn't compile (06-02a doesn't exist yet), so no test could ever run.
- **Fix:** Reflect-based test asserting `ReportGenerator` is `reflect.Interface` kind + `AutoReportHandler.SetReportGenerator` accepts an interface parameter (not a concrete `*report.Service`). This is a language-level proof of dependency inversion.
- **Files modified:** `internal/service/schedule/jobs/auto_report_test.go`

### Decisions Beyond Plan

- **`BuiltinHandlerKeys()` introspection API added to Service**: Useful for 06-01b UI to populate a dropdown of registered handlers when users add custom jobs. Not in plan but a small (5-line) addition that prevents future handler-name typos in DB rows.
- **`TestValidateCronSpec` and `TestBuildSystemActor` added**: Plan only required 5 named tests; these 2 cover threat-model mitigations T-06-01c (sub-minute rejection) and T-06-01d (system actor perms) — too important to leave untested.
- **Manual trigger does NOT claim `next_run_at`**: Separate `invokeForManual` path. Manual trigger shouldn't disrupt the cron schedule (clicking "run now" shouldn't push tomorrow's 9am to the day after tomorrow). Manual-trigger failures also don't bump `fail_count` (keep that metric as automatic-schedule-health signal only).

## Known Stubs

None. All 3 built-in handlers are fully implemented:
- `attachment_gc` delegates to existing `attachment.RunGC` (Phase 4 verified working)
- `overdue_task_reminder` queries `test_tasks JOIN board_columns` directly (no stub)
- `auto_report_completed_batch` delegates to `ReportGenerator` interface — **this is intentional dependency inversion, not a stub**. The interface itself is fully defined; the concrete implementation is owned by plan 06-02a (per plan must_haves). When `SetReportGenerator` has not been called, the handler returns `Skipped` with a clear "06-02a pending" message — by design.

## Threat Flags

None. All mitigations from the plan's `<threat_model>` are implemented and tested:
- T-06-01a (goroutine leak on shutdown): `ctx.Done()` + `wg.Wait()` + `MaxConcurrentJobs=4` semaphore — `TestDispatch_PanicSafe` + `TestDispatch_WritesLog` exercise the path
- T-06-01b (manual-trigger race): atomic UPDATE with `WHERE next_run_at<=now` — manual trigger goes through a separate path that doesn't claim (avoids racing the cron tick on the same row)
- T-06-01c (cron DoS / sub-minute granularity): `ValidateCronSpec` rejects `@every <60s` — `TestValidateCronSpec` covers 9 cases
- T-06-01d (system actor tampering): `BuildSystemActor()` uses `AllPermCodes`-as-set (not a backdoor pattern), `UserID=0` — `TestBuildSystemActor` asserts all expected perms present
- T-06-01-SC (package legitimacy): `robfig/cron/v3 v3.0.1` was pre-pinned in `go.mod` (verified) — no new install in this plan

## TDD Gate Compliance

N/A — plan frontmatter `type: execute` (not `type: tdd`). Individual task `<task type="auto">` blocks do not declare `tdd="true"`. Implementation commits (`a318df1`) precede test commits (`f39d9c4`), but this is the plan's prescribed order (Task 1 = implement, Task 2 = tests), not a TDD RED→GREEN cycle.

## Self-Check: PASSED

Verifies created files exist + commit hashes present in git log.

### Created files
- FOUND: internal/service/schedule/dispatcher.go
- FOUND: internal/service/schedule/jobs.go
- FOUND: internal/service/schedule/instance.go
- FOUND: internal/service/schedule/errors.go
- FOUND: internal/service/schedule/dispatcher_test.go
- FOUND: internal/service/schedule/instance_test.go
- FOUND: internal/service/schedule/jobs/result.go
- FOUND: internal/service/schedule/jobs/attachment_gc.go
- FOUND: internal/service/schedule/jobs/overdue_task_reminder.go
- FOUND: internal/service/schedule/jobs/auto_report.go
- FOUND: internal/service/schedule/jobs/auto_report_test.go

### Modified files
- FOUND: internal/service/errors.go (5 SCHED sentinels appended)
- FOUND: internal/model/rbac.go (2 schedule perms appended)
- FOUND: internal/db/seed.go (seedScheduleJobsInto appended)
- FOUND: internal/db/seed_test.go (perm counts updated)

### Commits
- FOUND: a318df1 (feat(06-01a): implement scheduler service backend slice)
- FOUND: f39d9c4 (test(06-01a): add service-layer tests ...)
