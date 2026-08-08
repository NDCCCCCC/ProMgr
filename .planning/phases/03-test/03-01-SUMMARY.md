---
phase: 03-test
plan: 01
type: execute
subsystem: inspection-dictionary
tags: [INSP-01, dict, testparam, RBAC, schema-delta]
dependency_graph:
  requires: [01-foundation]
  provides: [INSP-01.testparam-dict, INSP-01.dict-test-categories, INSP-01.locked-at, RBAC.testparam-testrecord]
  affects: [internal/service/testrecord (next plans), web/src (next plans)]
tech_stack:
  added: []
  patterns: [append-only RBAC, append-only routes, independent dictionary table, locked-row pattern (forward-declared)]
key_files:
  created:
    - internal/service/testparam/crud.go
    - internal/service/testparam/list.go
    - internal/service/testparam/errors.go
    - internal/service/testparam/crud_test.go
    - internal/service/dict/test_category.go
    - internal/service/dict/errors.go
    - internal/service/dict/test_category_test.go
    - internal/handler/testparam.go
    - internal/handler/dict.go
  modified:
    - internal/model/dict.go
    - internal/model/test.go
    - internal/model/rbac.go
    - internal/service/errors.go
    - internal/db/migrate.go
    - internal/db/seed.go
    - internal/db/migrate_test.go
    - internal/db/seed_test.go
    - internal/handler/api.go
    - internal/handler/router.go
    - internal/handler/router_test.go
    - internal/handler/handler_rbac_matrix_test.go
    - cmd/server/main.go
decisions:
  - "Independent dict_test_categories table (D-02) — does not reuse dict_defect_categories; separate vocabulary for inspection vs NCR defect reporting"
  - "ListMerged semantics: product_id IS NULL OR product_id = ?, with product-scoped rows ordered first and de-duplicated by code (D-01)"
  - "TestParam code unique index relaxed to plain index — uniqueness enforced at service layer for explicit ErrTestParamCodeConflict sentinel and test determinism"
  - "LockedAt *time.Time column added to test_records (D-12 forward-declared); Plan 02 will use the column for record.lock intercept"
  - "Phase 3 RBAC: 6 perms (testparam:read for all roles, testparam:write for admin only, testrecord:{read,create,update,submit} split across roles) — matches D-21"
  - "Append-only routes: /test-params (5 endpoints) and /dict/test-categories (4 endpoints) added at end of v1 group, no overlap with Phase 1/2/4 paths"
  - "SeedTestParamsInto + SeedDictTestCategoriesInto — 10 global + 7 product-level parameters, 6 top-level + 14 child categories (D-23/D-24)"
metrics:
  duration: "~25 min"
  completed_date: "2026-08-08"
---

# Phase 3 Plan 1: Inspection Dictionary Slice — Summary

INSP-01 is now reachable over the authenticated API: admins maintain inspection
parameters and categories, viewers see them, the merged query precedence is
locked by tests, and Phase 3/4 row invariants (`locked_at`) are forward-declared
on `test_records` without breaking existing schema.

## Tasks & Commits

| Task | Name                                                          | Commit  | Files |
| ---- | ------------------------------------------------------------- | ------- | | --- |
| 1    | Add failing dictionary API and service contract tests         | a143a5e | internal/service/testparam/crud_test.go, internal/service/dict/test_category_test.go |
| 2    | Implement dictionary models, services, schema, perms, seeds   | b4b5163 | internal/model/{dict,test,rbac}.go, internal/service/{errors,testparam,dict}, internal/db/{migrate,seed}.go + tests |
| 3    | Expose dictionary REST endpoints and wire DI                  | f07a009 | internal/handler/{testparam,dict,api,router}.go, internal/handler/{router,handler_rbac_matrix}_test.go, cmd/server/main.go |

## Verification

- `go test ./... -count=1` — all packages PASS (db 7.8s, handler 2.4s, service/* green; total ~25s)
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/server` — 40 MB Linux binary green
- Layering grep `internal/service` contains no gin/net/http imports
- Path-level permission gates exercised by `handler_rbac_matrix_test.go` (admin/tester/viewer matrix)
- NewAPI signature extended for `testparam.Service + dict.Service` with all callers updated

## Acceptance Check

- **INSP-01**: admin can list/create/update/delete `test-params`; viewer reads them; product + global rows de-duplicate by code with product override winning
- **Independent category tree**: `/dict/test-categories` returns `dict_test_categories` rows as two-level tree (parent → children) without colliding with `dict_defect_categories`
- **Schema delta**: `TestRecord.LockedAt *time.Time` column added; AutoMigrate picks up `dict_test_categories`; existing 29 tables unchanged
- **RBAC matrix**: 6 Phase 3 perms seeded; viewer has read-only access, tester can create/update/submit records, admin has full matrix
- **Idempotent seeds**: `seedTestParamsInto` + `seedDictTestCategoriesInto` check by code before insert; re-running SeedBusinessIfEmpty adds zero rows
- **No new dependencies**: zero `go.mod` or `package.json` changes; pure-Go sqlite remains intact

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Test isolation] Test CRUD needs a DB without business seeds**
- **Found during:** Task 2 verification
- **Issue:** TestListMerged_GlobalProductAndScope inserted rows on top of the seeded parameter corpus, breaking the `len(merged)==2` assertion (seeded 10 globals + 7 product-scoped = 17 rows visible)
- **Fix:** `newTestParamDB` / `newDictTestDB` now skip `SeedBusinessIfEmpty` and lazily create the admin/viewer user when needed. The tests assert behavior on test data only.
- **Files modified:** internal/service/testparam/crud_test.go, internal/service/dict/test_category_test.go
- **Commit:** b4b5163

**2. [Rule 1 - RBAC seed counts] Phase 3 perm expansion broke prior seed assertions**
- **Found during:** Task 2 verification
- **Issue:** Phase 4 tests expected 23 perms and `admin(23)+tester(17)+viewer(9)=49` role-permission rows; Phase 3 adds 6 perms so numbers become 29 perms and 62 rows.
- **Fix:** Updated `TestSeedIdempotent` and `TestSeedRolePermissionMatrix` to assert Phase 3 totals. AutoMigrate expectation list also extended with `dict_test_categories`.
- **Files modified:** internal/db/seed_test.go, internal/db/migrate_test.go
- **Commit:** b4b5163

**3. [Rule 1 - Tree node shape] Children type mismatch in dict tree builder**
- **Found during:** Task 2 first build attempt
- **Issue:** `Node.Children` was declared `[]Node` but the service initially built `[]model.DictTestCategory`, breaking the recursive tree assembly.
- **Fix:** Rewrote `ListTree` to recursively convert children into `Node` slices so the tree shape is uniform.
- **Files modified:** internal/service/dict/test_category.go
- **Commit:** b4b5163

### None — package legitimacy

No `go install` / `npm install` was performed. Phase 3 uses only dependencies already audited in Phase 4 04-01 (T-04-SC checkpoint).

## Notes for Plan 03-02

- `TestRecord.LockedAt` column is now in the schema; Plan 02 should populate it inside `SubmitRecordTx` and reject `Update` calls when non-nil (`ErrRecordLocked`).
- `attachment.ConfirmBatchTx` already accepts `actor.Actor` + biz type + ID; Plan 02 service can wire it via DI in `cmd/server/main.go` (extend `testrecord.NewService` with `AttachmentSvc`).
- `testparam.Service.ListMerged` returns product-scoped rows first even when the product has zero rows; Plan 02 should use this same query for `TestRecordFormView` to populate the row picker.
- The `dict_defect_categories` table remains untouched; Plan 02/05 NCR work will use it independently from `dict_test_categories`.