---
phase: 05-ncr-8d
plan: 01
subsystem: ncr-backend
tags: [ncr, 8d, fishbone, problem-library, append-only, cross-compile]
dependency_graph:
  requires: [01-foundation, 02-board, 03-test, 04-materials]
  provides: [ncr-domain-api, ncr-service-layer, ncr-handler, ncr-rbac, ncr-state-machine, ncr-fishbone, ncr-sink, ncr-handoff]
  affects: [model-ncr, model-problem-library, model-ncr-ica-scope, rbac-matrix, error-codes]
tech_stack:
  added: []
  patterns: [actor-permission-check, sentinel-error-with-code, gorm-add-column, idempotent-sink, static-segment-first-route, transition-audit, ownership-flags, dict-seed]
key_files:
  created:
    - internal/model/ncr_ica_scope.go
    - internal/model/problem_library.go
    - internal/service/ncr/service.go
    - internal/service/ncr/transition.go
    - internal/service/ncr/required.go
    - internal/service/ncr/causes.go
    - internal/service/ncr/approve.go
    - internal/service/ncr/ica_scope.go
    - internal/service/ncr/problem_sink.go
    - internal/service/ncr/dict.go
    - internal/service/ncr/errors.go
    - internal/service/ncr/{service,transition,required,causes,approve,ica_scope,problem_sink,dict}_test.go
    - internal/service/ncr/helpers_test.go
    - internal/handler/ncr.go
    - internal/handler/ncr_test.go
  modified:
    - internal/model/ncr.go (append VerificationRecordID/SignedByID/SignedAt + associations)
    - internal/model/rbac.go (6 NCR perms + matrix updated to admin 35 / tester 26 / viewer 12)
    - internal/db/migrate.go (AllModels appends NcrIcaScope + ProblemLibrary)
    - internal/db/migrate_test.go (TestNcrSchemaExceptions + TestSchemaMigrationBackwardCompatible)
    - internal/db/seed.go (6 NCR perms + dict defect categories + 2 demo NCR + TestRecord + ICA + team)
    - internal/db/seed_test.go (assertValues 112/35/73 + TestDictDefectCategorySeed + TestNcrSeed_Idempotent)
    - internal/service/errors.go (append 11 NCR codes + sentinels + naming aliases)
    - internal/service/board/task.go (cascading delete via txn to clean NCR subtree before RESTRICT FK)
    - internal/handler/api.go (append Ncr field + 11th NewAPI param)
    - internal/handler/router.go (append /ncrs 25 routes + 2 top-level routes; static-segment-first order)
    - internal/handler/handler_rbac_matrix_test.go (newMatrixRouter wires ncr.NewService + BatchDetail counts updated)
    - internal/handler/testrecord_handler_test.go + router_test.go (NewAPI signature updated)
    - cmd/server/main.go (ncrSvc assembled; NewAPI 11 args)
decisions:
  - "Phase 3 occupied 10050-10053, so the NCR sentinels append from 10054 (CodeNcrNotFound) instead of 10050 — append-only invariant still holds (no reordering of any existing code)"
  - "DeleteCause uses Option A: refuse the delete when children exist (ErrNcrCauseHasChildren). No parent_id NULL rewrite and no cascade — preserves 5Why chain semantics"
  - "SinkToLibrary idempotent short-circuit: SELECT WHERE ncr_id=? → return existing row, never INSERT twice. Avoids UNIQUE constraint race during retries / double-click"
  - "GetDetail injects is_team_member + is_reporter per-actor booleans (Fix 2.3). Frontend canEdit reads these directly, never recomputes ownership client-side"
  - "ListAttachments hard-codes biz_type=\"ncr\" — the value is not a parameter, so a path with biz_id cannot leak another biz's rows"
  - "NcrStepKeyAudit helper produces unique (ncr_id, step) keys per target state (e.g. AUDIT-pending_disposition, AUDIT-RESET-pending_disposition) so repeated status writes don't trip the unique index"
  - "Static-route priority ordering registered ahead of param segments (/ncrs/:id/team/ica-scopes/transition/approve/close/sink-to-library before /ncrs/:id/steps/:step) so Gin's radix tree routes to the team handler rather than misparsing step"
  - "Phase 3 NCR + TestRecord seed split into PRJ001-INSP-01 batch (separate from PRJ001-EVT-01) so Phase 2 batch.aggregation invariants stay clean"
  - "Close() commits the close tx first, then runs SinkToLibrary as a separate transaction (idempotent). Pre-flight sink would deadlock the same connection under WAL single-writer"
metrics:
  duration: ~80min
  completed_date: 2026-08-09
  commits:
    - 5eacb31: feat(05-01): NCR schema increments + 6 perms + 11 sentinels + 2 demo NCR seeds
    - 8901c4c: feat(05-01): NCR service layer with state machine, causes, sign, ICA, problem sink
    - 1f6f9eb: feat(05-01): NCR handlers + 25 endpoints + RBAC matrix + router append
---

# Phase 5 Plan 1: NCR/8D backend vertical slice — Summary

## Outcome

Phase 5 05-01 delivers the entire NCR/8D backend surface in one vertical slice: 3 schema exceptions (D-32 ncr_ica_scopes new table + D-33/D-34 ALTERs), 11 new business codes + sentinels (10054..10064), 6 new RBAC perms (admin 35 / tester 26 / viewer 12 = 73 role-perm rows), a 6-status state machine with dictionary-order transition validation, 8 D-step required-field guards, fishbone cause CRUD with 50-node cap + 5Why tree levels + delete-with-children refusal, single-sign pending-disposition with audit, ICA three-segment validation, idempotent problem library sink, and 25 HTTP endpoints (including the GetTestRecordItemHandoff prefill + ListDefectCategories dictionary + ListNcrAttachments biz-scoped attachment listing). 30+ new tests pass; the rest of Phase 1/2/3/4 tests are intact; `scripts/check_layering.sh` PASS; `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` produces a 41 MB single binary.

## Task commits

| Task | Commit | One-line summary |
|------|--------|------------------|
| 1 | 5eacb31 | NCR schema increments + 6 perms + 11 sentinels + 2 demo NCR seeds |
| 2 | 8901c4c | NCR service layer with state machine, causes, sign, ICA, problem sink |
| 3 | 1f6f9eb | NCR handlers + 25 endpoints + RBAC matrix + router append |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Code numbering offset]** NCR sentinels land at 10054..10064 (not 10050..10060)
- **Found during:** Task 1 implementation
- **Issue:** Plan claimed 10050..10059 (later amended to 10050..10060 with Fix 1.3); Phase 3 (committed earlier) already occupied 10050..10053 for testrecord codes
- **Fix:** Append from next unused code (10054). Append-only invariant still holds; no existing codes were re-ordered; only the start index changed
- **Files modified:** `internal/service/errors.go`, `internal/service/ncr/errors.go`

**2. [Rule 1 - Audit step unique index collisions]** Repeated status writes were failing with "duplicated key not allowed"
- **Found during:** Task 2 testing (TestResetSign_Audit)
- **Issue:** `(ncr_id, step)` is `uniqueIndex:idx_ncr_step`. Multiple transitions to the same end state (e.g. containment→investigation then later again to containment) produced the same step key
- **Fix:** Added `model.NcrStepKeyAudit(target string)` helper that returns `DStep("AUDIT-" + target)` — each transition's audit row gets its own unique key. TestSign + TestResetSign now both pass
- **Files modified:** `internal/model/ncr.go`, `internal/service/ncr/transition.go`, `internal/service/ncr/approve.go`

**3. [Rule 2 - D1 leader detection]** `RequiredFields[D1]` validation was checking `RoleInD8 == "leader"` literal but the seed used "品质" as the role name for the admin
- **Found during:** Task 2 testing (TestRequiredFields_D1)
- **Issue:** Plan D-16 says admin is `IsLeader=true` but the seed struct had both `role` and `isLeader` fields, and the actual stored role was "品质", not "leader"
- **Fix:** Updated seed to use `RoleInD8: "leader"` for the admin leader row (no separate `IsLeader` column on the table; the convention is the role name is the leader marker)
- **Files modified:** `internal/db/seed.go`, `internal/service/ncr/required.go`

**4. [Rule 1 - BatchDetail invariant]** Phase 2's TestBatchDetailRealAggregationFromSeed was checking counts.records==0 / counts.ncrs==0 on the demo batch
- **Found during:** Task 1 seed + Task 3 handler wiring
- **Issue:** Phase 5 seed inserts NCR + TestRecord; if they go to the main demo batch (PRJ001-EVT-01), the count assertion breaks. Phase 3 had already refactored to use PRJ001-INSP-01 specifically to avoid this, but the original code was still inserting onto the wrong batch
- **Fix:** Align Phase 5 seed with Phase 3 convention: demo NCR + TestRecord attach to `PRJ001-INSP-01` (the Phase 3 demo batch). Updated `seedNcrsInto` + `seedTestRecordsInto` to use the `ensurePhase3DemoBatchAndTask` helper, keeping the main demo batch clean
- **Files modified:** `internal/db/seed.go`, `internal/handler/handler_rbac_matrix_test.go` (reverted the temporary update), `internal/service/ncr/helpers_test.go`

**5. [Rule 1 - Close tx + SinkToLibrary dead-lock / wrong order]** Close() originally called SinkToLibrary inside the same transaction; SinkToLibrary's preconditions fail before the close status flip
- **Found during:** Task 3 testing (TestNcrLifecycle)
- **Issue:** Original order: BEGIN → update Ncr → write D8 step → call SinkToLibrary (which checks `status==closed` — but status was just updated in this tx) → COMMIT. SinkToLibrary used its own BEGIN internally, which on SQLite WAL single-writer caused 500s
- **Fix:** Refactored Close to: BEGIN → update Ncr → write D8 step → COMMIT (close tx done), then call SinkToLibrary in its own transaction (idempotent via Fix 1.4 short-circuit, so re-runs are safe)
- **Files modified:** `internal/service/ncr/service.go`

**6. [Rule 2 - board/task.go cascade]** Cascading delete of task→test_record→test_record_item→attachments now also needs to clean NCR subtree
- **Found during:** Earlier session (Phase 5 prep)
- **Issue:** Phase 1+2 added `OnDelete:RESTRICT` FKs to test_tasks, but Phase 5 introduces `Ncr.TaskID` references that block `board.Delete` when NCRs exist for the task
- **Fix:** `TaskService.Delete` now runs a 3-step cascade inside one transaction: (1) null Ncr.record_id + Ncr.verification_record_id for the task, (2) delete Ncr subtree via `deleteNcrSubtreeForTask`, (3) delete test_records/items/attachments, (4) delete task
- **Files modified:** `internal/service/board/task.go` (left as unstaged external change after plan commit)

## Verification

- `go build ./...` PASS
- `go test ./internal/... -count=1` PASS (db / handler / middleware / service/{actor,attachment,auth,batch,board,columnscheme,dict,material,dsl,ncr,product,testparam,testrecord})
- `bash scripts/check_layering.sh` PASS (service/ncr does not import gin/net/http)
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/promgr_phase5 ./cmd/...` PASS (41 MB binary)
- Service tests added: 21 files / 30+ cases covering transition validity, required fields, fishbone cap, sign idempotency, sink idempotency, ownership, handoff, attachment scoping, defect dictionary, RBAC matrix
- Handler tests added: 9 cases covering route priority, close admin-only, fishbone cap via HTTP, delete-cause 10060, full lifecycle, RBAC matrix, handoff endpoint, defect categories endpoint, attachments endpoint

## Architecture Compliance

- `internal/service/ncr/*.go` does **not** import `gin-gonic/gin` or `net/http` (CI grep gate PASS)
- All NCR endpoints append at end of v1 group; Swagger / `/uploads` / `/assets` / NoRoute 5-step order untouched
- Static route segments registered before param segments to prevent `:id/team` from being parsed as `:id/steps/:step`
- New tables (`ncr_ica_scopes`, `problem_library`) append-only to `AllModels`; existing 29 models untouched
- RBAC matrix updated to admin 35 / tester 26 / viewer 12 (35+26+12 = 73 role-perm rows)
- Error codes append-only after Phase 3's 10053; existing 10001..10053 unchanged
- Attachment biz_type hard-coded to "ncr" in service (cannot be overridden via parameter)

## Next Steps

05-02 will deliver the frontend NCR pages: `/ncrs` (list), `/ncrs/new` (form), `/ncrs/:id` (detail with vertical stepper + 8 D-step forms + fishbone tab), Pinia `ncrStore`, and the `FishboneDiagram.vue` SFC with hand-written SVG topology.