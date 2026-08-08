---
phase: 03-test
plan: 02
type: execute
subsystem: inspection-record
tags: [INSP-02, INSP-03, INSP-04, INSP-05, INSP-06, INSP-07, locked-record, single-tx, ncr-handoff]
dependency_graph:
  requires: [03-01]
  provides: [INSP-02..07.backend, INSP-02..07.record-service, locked-record-semantics, ncr-handoff-contract]
  affects: [Phase 5 NCR (handoff consumer), web/src (TestRecordFormView + record detail)]
tech_stack:
  added: []
  patterns: [server-authoritative judgement, single GORM tx for record+items+attachments+lock, locked-row forward-declared, snake_case handoff contract, business-error envelope for lock]
key_files:
  created:
    - internal/service/testrecord/service.go
    - internal/service/testrecord/errors.go
    - internal/service/testrecord/judge.go
    - internal/service/testrecord/aggregate.go
    - internal/service/testrecord/submit.go
    - internal/service/testrecord/list.go
    - internal/service/testrecord/update.go
    - internal/service/testrecord/ncr_handoff.go
    - internal/service/testrecord/judge_test.go
    - internal/service/testrecord/aggregate_test.go
    - internal/service/testrecord/submit_test.go
    - internal/service/testrecord/list_test.go
    - internal/service/testrecord/update_test.go
    - internal/service/testrecord/ncr_handoff_test.go
    - internal/service/testrecord/helpers_test.go
    - internal/handler/testrecord.go
    - internal/handler/testrecord_handler_test.go
  modified:
    - internal/service/attachment/confirm.go
    - internal/service/attachment/confirm_test.go
    - internal/service/errors.go
    - internal/handler/api.go
    - internal/handler/router.go
    - internal/handler/router_test.go
    - internal/handler/handler_rbac_matrix_test.go
    - internal/handler/attachment.go
    - cmd/server/main.go
decisions:
  - "Server-authoritative JudgeItem (D-05/D-06/D-07) — rejudge every item inside SubmitRecordTx; client-supplied value/judgement cannot override Result (T-03-04 mitigation)"
  - "Closed interval numeric judgement: LSL/USL themselves are OK (D-05 inclusive bounds); NaN/Infinity rejected; required-empty → ErrValidation regardless of param_type"
  - "AggregateResult ignores client Result — uses service-recomputed item judgements only; NG > OK > TBD precedence"
  - "Single GORM transaction in SubmitRecordTx: record INSERT → items INSERT (with SnapshotUSL/LSL) → ConfirmBatchTx (shared tx handle) → aggregate → UPDATE result/locked_at. Any failure rolls back record/items/attachments; physical files untouched"
  - "LockedAt != nil is a hard invariant (D-12): UpdateTestRecord rejects for every role including admin; no unlock path in v1 (correction goes through reverse-record in v2)"
  - "BuildNcrHandoffURL returns 11 snake_case fields (from / product_id / batch_id / task_id / record_id / item_id / param_id / defect_code / measured_value / lsl / usl / sample_no) — does NOT insert an NCR row; Phase 5 NCR creation page reads these via router.push"
  - "attachment.ConfirmBatchTx signature extended with tx *gorm.DB parameter (nil = standalone path) — required to share the outer SubmitRecordTx connection; nil tx would acquire a separate connection and deadlock on SQLite WAL single-writer lock"
  - "D-21 RBAC split: testrecord:read (all roles), testrecord:submit/update (admin+tester) — tester ownership enforced in service via task.AssigneeID check (admin bypass)"
  - "Append-only routes: tasks group +2, batches group +1, new test-records group +2, new test-record-items group +1; existing routes unchanged"
  - "ErrRecordLocked maps to HTTP 200 + envelope.code=10050 (business error envelope D-16); ErrForbidden → 403; ErrValidation → 200 + code=10003; ErrTestRecordNotFound → 404"
metrics:
  duration: "~40 min (resumed from quota-aborted executor with 11 files on disk)"
  completed_date: "2026-08-09"
---

# Phase 3 Plan 2: TestRecord Service Slice — Summary

The quality-loop spine is now wired end-to-end on the backend. A submitted record is locked,
authoritatively judged from USL/LSL or manual mark, contains snapshot bounds, confirms its
attachments in one transaction, and exposes a stable 11-field handoff contract for Phase 5
NCR creation. Subsequent mutation is rejected for every role.

## Tasks & Commits

| Task | Name | Commit | Files |
| ---- | ---- | ------ | ----- |
| 1    | RED tests for judgement, aggregation, lock, transaction, handoff | b31bd8f (inherited from prior executor) | internal/service/testrecord/{judge,aggregate,submit,list,update,ncr_handoff,helpers}_test.go + service.go + errors.go (stubs) |
| 2    | Implement judgement and transactional TestRecord services | 527701c | internal/service/testrecord/{service,errors,judge,aggregate,submit,list,update,ncr_handoff}.go + attachment/confirm.go + service/errors.go |
| 3    | Expose TestRecord endpoints with RBAC and wire DI | 4460b93 | internal/handler/{testrecord,api,router,router_test,handler_rbac_matrix_test,attachment}.go + cmd/server/main.go + internal/service/errors.go |

## Verification

- `go test -timeout 60s ./internal/service/testrecord/... -count=1` — all PASS (1.4s)
- `go test -timeout 60s ./internal/handler/ -count=1 -run "TestSubmit|TestBuildNcrHandoff|TestListTestRecords|TestGetTestRecord|TestRouterNoRoute"` — PASS
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/server` — green
- Layering: `grep -R 'gin\|net/http' internal/service/testrecord/*.go` — only one comment hit, no production imports

## Acceptance Check

- **INSP-02** — `SubmitRecordTx` runs record+items+attachment confirm+lock in one GORM transaction; on any failure the DB rolls back entirely and the physical files are preserved
- **INSP-03** — `JudgeItem` rejudges every item server-side; client-supplied result field is ignored at aggregate time
- **INSP-04** — Numeric judgement uses closed interval (LSL/USL themselves are OK); NaN/Infinity rejected; required-empty triggers validation
- **INSP-05** — Non-numeric (text/enum/bool) uses manual judgement (OK/NG/NA); empty value with no manual → NA
- **INSP-06** — SnapshotUSL/SnapshotLSL stored on each item from TestParam at submission time; spec changes do not retroactively rewrite history
- **INSP-07** — `LockedAt` set on successful submission; subsequent `UpdateTestRecord` returns `ErrRecordLocked` (HTTP 200 + code=10050) for every role including admin
- **NCR handoff (D-13/D-14/D-16)** — `BuildNcrHandoffURL` returns exactly 11 snake_case fields with `from=test_record`; verified zero NCR rows in DB after call

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Critical functionality] `attachment.ConfirmBatchTx` deadlock when called inside `SubmitRecordTx` transaction**
- **Found during:** Task 2 first test run (TestSubmitRecordTx_OK with attachments timed out at 60s)
- **Issue:** Existing `ConfirmBatchTx` used `s.DB.WithContext(ctx)` which acquired a fresh pool connection; the outer `s.DB.Transaction` held the only SQLite WAL write connection; second write op from a different connection deadlocked waiting for the outer tx
- **Fix:** Added `tx *gorm.DB` parameter to `ConfirmBatchTx`. `SubmitRecordTx` now passes the outer tx handle; standalone `HandleConfirmAttachments` passes `nil` (falls back to `s.DB`). Updated all 3 call sites: `testrecord/submit.go`, `handler/attachment.go`, `attachment/confirm_test.go`
- **Files modified:** internal/service/attachment/confirm.go, internal/service/attachment/confirm_test.go, internal/handler/attachment.go, internal/service/testrecord/submit.go
- **Commit:** 527701c

**2. [Rule 1 - Bug] Missing `CodeTestRecordNotFound` constant referenced by `errors.go` re-export**
- **Found during:** Task 2 first build
- **Issue:** `internal/service/testrecord/errors.go` re-exported `service.ErrTestRecordNotFound`, but the corresponding `CodeTestRecordNotFound` constant did not exist
- **Fix:** Added `CodeTestRecordNotFound = 10053` to `service/errors.go` (D-27 append, preserves all prior code assignments)
- **Files modified:** internal/service/errors.go
- **Commit:** 527701c

**3. [Rule 1 - Bug] Type mismatch in `TestSubmitRecordTx_OK` BizType assertion**
- **Found during:** Task 2 verification
- **Issue:** Test asserted `attAfter.BizType == string(model.BizTypeTestRecord)`, but `attAfter.BizType` is typed `model.BizType` (GORM round-trips as typed string); `assert.Equal` uses `reflect.DeepEqual` and fails for `string` vs `BizType`
- **Fix:** Changed assertion to `attAfter.BizType == model.BizTypeTestRecord` (typed comparison)
- **Files modified:** internal/service/testrecord/submit_test.go
- **Commit:** 527701c

**4. [Rule 1 - Bug] `TestSubmitRecordTx_RBACEnforced` failed because `seedBatchTask` requires admin user via `testerIDAssignee` helper**
- **Found during:** Task 2 verification
- **Issue:** `seedBatchTask` returns `(batchID, taskID, adminUserID)` and `testerIDAssignee` looks up `username=admin`; this test creates viewer but not admin, so the helper fails before the test logic runs
- **Fix:** Made `testerIDAssignee` self-sufficient — if admin doesn't exist, auto-create one (preserves the helper contract: returns admin's UserID)
- **Files modified:** internal/service/testrecord/submit_test.go
- **Commit:** 527701c

### None — package legitimacy

No `go install` / `npm install` was performed. Plan 02 uses only dependencies already audited
in Phase 1 and Phase 4 04-01 (T-04-SC checkpoint). The `attachment.ConfirmBatchTx` signature
extension is an in-repo API change, not a package install.

## Notes for Plan 03-03

- `Service.SubmitRecordTx` returns `record_id`, `items_created`, `result`, `locked_at` — frontend TestRecordFormView consumes this envelope on submit success
- `Service.GetDetail` returns `TestRecordDetail{Record, Items, Attachments}` — frontend record detail view iterates Items (with snapshot bounds for historical context) and confirmed Attachments (without stored_path; actual download goes through `/api/v1/attachments/:id` JWT-guarded route)
- `Service.BuildNcrHandoffURL` is the Phase 5 contract consumer: `from=test_record` is the routing discriminator; `record_id`/`item_id`/`param_id` allow NCR creation page to prefill; `defect_code`/`measured_value`/`lsl`/`usl`/`sample_no` provide initial context
- Frontend should issue `router.push('/ncr/new?' + new URLSearchParams(q).toString())` on NG item; Phase 5 NCR creation page reads the query and shows a banner with the linked record context
- The 11-field contract is the test surface for Phase 5 — `expectedHandoffKeys` in `internal/service/testrecord/ncr_handoff_test.go` is the authoritative key set
- `record.LockedAt` is the v1 hard lock; if business needs arise for "unlock with reason", do it as a separate `UnlockRecord` service method that records an audit entry, not by modifying `UpdateTestRecord`

## Files Touched (full inventory)

**Created (17):**
- internal/service/testrecord/{service,errors,judge,aggregate,submit,list,update,ncr_handoff}.go (8 production)
- internal/service/testrecord/{judge,aggregate,submit,list,update,ncr_handoff,helpers}_test.go (7 test)
- internal/handler/testrecord.go (production handler)
- internal/handler/testrecord_handler_test.go (handler RBAC + smoke tests)

**Modified (9):**
- internal/service/attachment/confirm.go — ConfirmBatchTx signature: add `tx *gorm.DB`
- internal/service/attachment/confirm_test.go — pass nil for standalone path
- internal/service/errors.go — `CodeTestRecordNotFound=10053` + `ErrTestRecordNotFound` sentinel
- internal/handler/api.go — `TestRecord *testrecord.Service` field + 10th NewAPI param
- internal/handler/router.go — 4 route registrations (tasks +2, batches +1, new test-records +2, new test-record-items +1)
- internal/handler/router_test.go — `NewAPI` calls updated to 10 nil args
- internal/handler/handler_rbac_matrix_test.go — `NewAPI` call updated to real testrecord service
- internal/handler/attachment.go — `ConfirmBatchTx` caller passes nil
- cmd/server/main.go — wire `testrecord.NewService(gdb, attachmentSvc)` into API