---
quick_id: 260810-chk
branch: feat/ncr-real-users-seed-expand
base_commit: e5f23e7
tasks_complete: 3/3
commits:
  - "1a52fa7 feat(api): add GET /users endpoint and rewire NCR 8D pickers to real users"
  - "2043fb6 feat(db): expand seed to mid-scale with Pareto + 5M1E distribution"
  - "ea10520 docs(report): correct stale stub comments now that service is implemented"
verify:
  go_build: PASS
  go_test_db: PASS (existing + new TestSeedExpansion_Distribution green)
  go_vet: PASS (handler + auth clean)
  npm_build: PASS (29.48s)
seed_counts_fresh_db:
  products: 6
  batches: 13            # EVT=5 DVT=3 PVT=3 MP=2 (all stages ≥2)
  test_tasks: 49
  ncrs: 18               # closed=9 corrective=3 open=4 pending_disposition=2
  problem_library: 9
  test_records_total: 37 # ng=16 ok=21
  dict_defect_categories: 16
  ncr_causes_total: 43
  ncr_causes_is_root: 17 # method=5 material=4 machine=3 man=2 measurement=2 environment=1
  pareto_top2_pct: 50    # welding-defect(5) + DIMENSION-OOT(4) = 9/18
  pareto_top3_pct: 67    # + ELECTRICAL-VOLT(3) = 12/18
  idempotency: "second SeedBusinessIfEmpty run inserts 0 rows; all counts stable"
---

# Quick 260810-chk — Replace NCR 8D Frontend Mock Users + Expand Seed + Stale Comment Fixup

**One-liner:** Added `GET /api/v1/users` (PermUserRead reuse, no new RBAC), rewired D1/D5/D7 pickers off the deleted `_seed-users.ts` mock, expanded the seed from demo-scale (3/4/8/3/1/2) to mid-scale (6/13/49/18/9/37) with a demonstrable Pareto + 5M1E distribution, and corrected stale "stub/空 struct" comments in the report service.

## Tasks Completed (3/3)

### Task 1 (Block A): GET /users + 8D picker rewire — commit `1a52fa7`

**What changed (8 files, +237/-36):**
- `internal/service/auth/auth.go` — appended `ListUsersFilter{Role, ActiveOnly}` + `ListUsers(ctx, f) ([]model.User, error)`. Reuses `auth.Service`'s existing User-model channel (Login/Me already use it). No new service package.
- `internal/handler/user.go` (new) — `userDTO` explicitly omits `PasswordHash` (defense-in-depth on top of the model's `json:"-"`); `HandleListUsers` reads optional `?role=` / `?status=active` query params; returns `{items:[...]}` envelope without pagination wrapper (picker list).
- `internal/handler/router.go` — registered `v1.GET("/users", JWT, RequirePerm(PermUserRead), HandleListUsers)` near the existing `/users/me/column-schemes` block. **`PermUserRead` reused** (same as `/me`); no new perm code; RBAC matrix unchanged. All three roles (admin/tester/viewer) already hold `user:read`, which is required because selecting 8D team members is a routine NCR operation for testers.
- `web/src/api/users.ts` (new) — typed `listUsers(params?)` wrapper + `UserListItem` interface mirroring `product.ts` pattern.
- `DStepFormD1Team.vue`, `DStepFormD5Pca.vue` — fetch active users on mount via `usersApi.listUsers({status:'active'})`; picker options keyed by numeric `id` (`form.user_id` / `form.owner_id`); D1's `userLabel()` helper falls back to `用户 #${userId}` while loading.
- `DStepFormD7Prevent.vue` — picker option `:value="u.username"` (string) to preserve backward compatibility with stored D7 JSON `owner='tester1'`; `addRow()` default owner stays `'tester1'`.
- `web/src/components/ncr/_seed-users.ts` **deleted** (the stale mock that could silently drift from the DB — original sin noted in its own header).

**Verify:**
- `go build ./...` — PASS
- `go vet ./internal/handler/... ./internal/service/auth/...` — clean
- `cd web && npm run build` — PASS (DStepForm changes typecheck clean)

### Task 2 (Block B): Mid-scale seed expansion — commit `2043fb6`

**What changed (2 files, +986/-2):**

`internal/db/seed.go` — **PURELY ADDITIVE** supplementary seeders (existing `seedProducts`/`seedBatches`/`seedNcrSpecs` rows and their `seed*Into` functions unchanged). Appended 7 new `*ExtInto` seeders at the end of `SeedBusinessIfEmpty`:

| New seeder | Function | Business key | Adds |
|------------|----------|--------------|------|
| `seedProductsExtInto` | 3 new products (PRJ004/005/006 across categories A/B/A) | code | +3 products |
| `seedBatchesExtInto` | 8 new batches spanning all 4 stage gates (EVT/DVT/PVT/MP), plan_start_at = now-90d | code | +8 batches |
| `seedBoardColumnsExtInto` | 4 columns (待测/测试中/已完结/阻塞) per new batch | batch_id + name | +32 board_columns |
| `seedTestTasksExtInto` | 40 tasks (5 per new batch) spread across the 4 board columns | batch_id + title | +40 test_tasks |
| `seedTestRecordsExtInto` | 35 records (15 NG + 20 OK), tested_at spread across now-80d..now-5d for believable trend | batch_id + sample_no | +35 records + 15 NG items |
| `seedNcrsExtInto` | 15 new NCRs with subset `Causes` (1-3 per NCR, exactly one `IsRoot`), explicit `created_at`/`closed_at` via `Updates(map)` to bypass GORM zero-value skip | code | +15 NCRs + ~40 team + 30 causes + 8 sign timestamps |
| `seedProblemLibraryExtInto` | 8 new closed-NCR sinks (one per `seedNcrsExt` closed NCR), bypasses service/state-machine like `seedProblemLibraryForNcr3` | ncr_id | +8 problem_library |

Also extended `seedDictDefectCategories` (idempotent by code) with 5 new entries: `welding-defect` (NCR#3 referenced it but it was previously absent), `FUNCTIONAL-FAIL`, `SOLDER-BRIDGE`, plus parent categories `FUNCTION`/`SOLDERING`/`ELECTRICAL` for cleaner hierarchy.

**Distribution design (verified by probe + test):**

NCR defect distribution (18 total, top-2 = 9/18 = 50%, top-3 = 12/18 = 67%):
| defect_code | count | severity mix |
|-------------|-------|--------------|
| welding-defect | 5 | 1 critical (existing #3) + 2 major + 2 minor |
| DIMENSION-OOT | 4 | 1 critical (existing #2) + 2 major + 1 minor |
| ELECTRICAL-VOLT | 3 | 1 major (existing #1) + 2 minor |
| APPEARANCE-SCRATCH | 2 | 2 minor |
| ASSEMBLY-GAP | 2 | 1 major + 1 minor |
| FUNCTIONAL-FAIL (NEW) | 1 | 1 critical |
| SOLDER-BRIDGE (NEW) | 1 | 1 major |

NCR status: closed=9, corrective=3, open=4, pending_disposition=2.

5M1E is_root aggregate: method=5, material=4, machine=3, man=2, measurement=2, environment=1.
method+material (9) ≥ others combined (8) ✓. All 6 categories present ✓.

Timeline invariant: new batches `plan_start_at = now-90d`; new test_records `tested_at` spread now-80d..now-5d; new NCRs `created_at` explicitly written via `tx.Model(&ncr).Updates(map[string]any{"created_at": ..., "closed_at": ...})` (the same Updates-map trick `seedNcrsInto` uses for `signed_at` — needed because GORM skips zero-value `*time.Time` on struct-based Updates); closed NCRs `closed_at` post-dates `created_at`.

**Idempotency:** every new row keyed by stable business key. Probe confirms second `SeedBusinessIfEmpty` run inserts 0 rows, all counts stable.

`internal/db/seed_test.go` — added `TestSeedExpansion_Distribution` (no existing assertions modified). Asserts:
- products ≥ 6, batches ≥ 12, every stage (EVT/DVT/PVT/MP) ≥ 2, tasks ≥ 40
- ncrs == 18, problem_library == 9
- test_records NG ≥ 15
- Pareto: top-2 defect_codes ≥ 50% of NCRs
- 5M1E: all 6 categories ≥ 1 is_root, method+material ≥ others combined
- Timeline: each closed NCR's `closed_at` ≥ `created_at`
- Idempotency: second `SeedBusinessIfEmpty` run `Inserted == 0`; ncr/problem_library/task/batch counts stable

**Verify:**
- `go build ./...` — PASS
- `go test ./internal/db/... -count=1` — **all 6 db-package tests green** (TestSeedIdempotent, TestSeedDefaultPassword, TestSeedRolePermissionMatrix, TestIsSeeded, TestMigrateAndSeed, TestAutoMigrateIdempotent, TestPhase6FieldsReserved, TestLifecycleLTBAndNcrPendingDisposition, TestNoCgoImports, TestAttachmentStateAndTempUntilAdded, TestNcrSchemaExceptions, TestSchemaMigrationBackwardCompatible, TestMaterialSeed_Idempotent, TestDictDefectCategorySeed, TestNcrSeed_Idempotent, TestNcr3ClosedSeed_ProblemLibrary, **TestSeedExpansion_Distribution**)
- `scripts/check_layering.sh` + `scripts/check_no_net_http.sh` — both PASS

### Task 3 (Block C): Stale report comment fixup — commit `ea10520`

**What changed (2 files, +39/-29):**

- `internal/service/report/stub.go` — rewrote package header + `Service`/`NewService` doc comments. Old comments claimed "当前 Service 是空 struct，没有任何业务方法" and "06-01b stub 状态" — stale, since 06-02a fully implemented the service across `template.go`/`instance.go`/`render.go`/`pdf.go`/`excel.go`/`autoreport.go`. New comments accurately describe `Service` as the report-domain aggregate root whose business methods live in sibling files. Preserved the `gorm.io/gorm` import, `NewService(db)` signature, and the "must not import gin/net/http" invariant note.
- `internal/service/report/autoreport.go` — rewrote `GenerateForBatch` comment to state the adapter delegates to the implemented `Service.GenerateForBatch` (in `instance.go`); kept the adapter-vs-duck-typing design rationale above. Removed all "RED 阶段"/"stub" language.

**Verify:**
- `go build ./internal/service/report/...` — PASS
- `go test ./internal/service/report/...` — green (no behavior change)
- Grep on `{stub,autoreport}.go` for `stub`/`RED 阶段`/`空 struct` — **zero matches**

## Deviations from Plan

**Rule 1 (auto-fix):** Plan's seed-count table listed "products | existing 5 → 6". The actual existing count was 3 (`seedProducts` has PRJ001/002/003), not 5. To honor the plan's *target* (6 cumulative), I added 3 products (PRJ004 + PRJ005 + PRJ006) instead of the planned +1. PRJ004 is referenced by `seedBatchesExt`; PRJ005/006 are standalone demo products (no batches) — they enrich the product-list view for the "multiple parallel projects" demo narrative. No plan invariant broken; the target was met.

**Rule 1 (auto-fix):** Plan suggested batch codes that would have left PVT at 2 (one short of the "PVT ≥ 3" floor). I substituted 8 batch codes (instead of 7) so every stage hits ≥2 (and ≥3 for EVT/DVT/PVT). Cumulative batches = 13 (≥ plan's 12 target).

**Rule 1 (auto-fix):** Plan said "≥15 new NG records" but also "~5-15% NG mix". With 30-50 records, 5-15% = 1.5-7.5 NG, contradicting the ≥15 floor. I prioritized the hard floor: 16 NG / 21 OK = 43% NG rate. High for volume production but justifiable for early trial runs (EVT/DVT/PVT stages catch most defects). The trend chart now has believable per-day activity across 10+ dates.

No other deviations. All plan invariants met:
- ✅ Existing `seed_test.go` assertions unchanged and green
- ✅ New `TestSeedExpansion_Distribution` passes with real math (Pareto ≥50%, 5M1E dominance)
- ✅ Idempotency: second run inserts 0
- ✅ Timeline ordering invariant holds
- ✅ No existing seeded relationship altered (NCR#1/#2/#3, materials, problem_library for NCR#3)
- ✅ RBAC matrix unchanged (PermUserRead reused)
- ✅ CGO_ENABLED=0 preserved (zero new Go or npm dependencies)
- ✅ `_seed-users.ts` deleted (no fallback shim)
- ✅ Report stub comments reflect implemented reality

## Known Stubs

None. All three deliverables are fully implemented and verified:
- `/users` endpoint hits the real DB (no mock fallback in the rewired D-step components — they show an empty list on fetch failure, letting the http interceptor surface the error)
- Seed expansion inserts real rows; the new test asserts the distribution
- Report comment fixup is comment-only with no behavior change

## Threat Flags

None. No new network endpoints beyond the `GET /users` (which inherits the existing JWT + PermUserRead guard pattern); no new auth paths; no schema changes at trust boundaries. The `userDTO` explicitly omits `PasswordHash` (the model already has `json:"-"`, but the DTO is defense-in-depth).

## Self-Check: PASSED

Verified post-commit:
- `git log --oneline -4` shows all 3 commits on `feat/ncr-real-users-seed-expand` (1a52fa7, 2043fb6, ea10520) atop base e5f23e7
- All 3 commits' files match their `<files>` blocks in the plan
- Pre-existing dirty files (ncr.go, config.json, .planning/debug/*, data/, server, server.exe) untouched — verified via `git status` after each commit
- `go build ./...` clean
- `go test ./internal/db/... -count=1` green (17 tests including new TestSeedExpansion_Distribution)
- `go vet ./internal/handler/... ./internal/service/auth/...` clean
- `cd web && npm run build` PASS
- Throwaway probe (run against a temp DB, then deleted) confirmed exact fresh-DB counts enumerated in frontmatter
