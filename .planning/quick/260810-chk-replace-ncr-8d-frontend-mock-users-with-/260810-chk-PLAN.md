---
quick_id: 260810-chk
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/service/auth/auth.go
  - internal/handler/user.go
  - internal/handler/router.go
  - web/src/api/users.ts
  - web/src/components/ncr/DStepFormD1Team.vue
  - web/src/components/ncr/DStepFormD5Pca.vue
  - web/src/components/ncr/DStepFormD7Prevent.vue
  - internal/db/seed.go
  - internal/db/seed_test.go
  - internal/service/report/stub.go
  - internal/service/report/autoreport.go
autonomous: true
requirements: [BLOCK-A, BLOCK-B, BLOCK-C]
---

<objective>
Replace the NCR 8D frontend's only remaining mock (hardcoded `_seed-users.ts`) with a real `GET /api/v1/users` endpoint, expand the main-loop seed data from demo-scale (5/5/9/4/3/1) to a realistic mid-scale trial-production dataset with a demonstrable Pareto + 5M1E distribution, and correct stale "stub" comments in the report service that no longer reflect reality.

Purpose: This is a demo-project demo piece. The quality loop spine (product→batch→task→record→NG→NCR→8D→report→problem_library→Pareto) must look populated and tell a believable 80/20 story, and the 8D team/owner pickers must draw from real users rather than a mock that can silently drift from the DB (the original sin noted in `_seed-users.ts`).

Output: One new backend endpoint + handler + auth method, one new frontend api module, three re-wired D-step components, an expanded idempotent seed, corrected report comments.
</objective>

<context>
@.planning/STATE.md
@./CLAUDE.md

# Reference patterns (read once, do not re-explore)
@internal/handler/product.go          # DTO + handler + writeError envelope pattern
@internal/handler/router.go           # v1.Group + middleware.JWT + middleware.RequirePerm
@internal/handler/api.go              # API struct — User field ALREADY exists as Auth
@internal/service/auth/auth.go        # owns User model reads (Login/Me); extend here
@internal/model/user.go               # User{Username,DisplayName,Role,Status}; PasswordHash json:"-"
@internal/model/rbac.go               # PermUserRead = "user:read" (used by /me)
@internal/db/seed.go                  # idempotency = lookup-by-code→skip; SeedBusinessIfEmpty order
@internal/db/seed_test.go             # EXACT assertions that must keep passing (see below)
@internal/model/ncr.go                # 6-status enum, 3 severities, 5M1E CauseCategory
@web/src/api/product.ts               # axios wrapper pattern to mirror
@web/src/api/http.ts                  # ApiEnvelope<T> shape + interceptor
@web/src/components/ncr/_seed-users.ts # the mock to delete
</context>

<tasks>

<task type="auto">
  <name>Task 1 (Block A): Add GET /api/v1/users and rewire 8D pickers to real data</name>
  <files>
    internal/service/auth/auth.go
    internal/handler/user.go
    internal/handler/router.go
    web/src/api/users.ts
    web/src/components/ncr/DStepFormD1Team.vue
    web/src/components/ncr/DStepFormD5Pca.vue
    web/src/components/ncr/DStepFormD7Prevent.vue
    (delete) web/src/components/ncr/_seed-users.ts
  </files>
  <action>
    **Service — extend `internal/service/auth/auth.go`** (do NOT create a new `internal/service/user` package; rationale: `auth.Service` already owns User-model reads via `Me()` and already holds `DB`, and `API.Auth *auth.Service` is already wired in api.go/deps/main.go — so this is a 1-method append vs. a 4-touchpoint new-package wiring, matching the codebase's D-27 append-only invariant). Add:
    - `type ListUsersFilter struct { Role model.Role; ActiveOnly bool }` (both optional; empty = all).
    - `func (s *Service) ListUsers(ctx context.Context, f ListUsersFilter) ([]model.User, error)` — `s.DB.WithContext(ctx).Order("id ASC")`; if `f.Role != ""` add `Where("role = ?", f.Role)`; if `f.ActiveOnly` add `Where("status = ?", model.UserStatusActive)`. Return `[]model.User`. No pagination (user picker needs all active users).

    **Handler — create `internal/handler/user.go`** mirroring product.go's DTO pattern:
    - `type userDTO struct { ID uint; Username, DisplayName, Email string; Role model.Role; Status model.UserStatus }` with json tags `id,username,display_name,email,role,status`. **CRITICAL: no PasswordHash field** (the model already has `json:"-"` but an explicit DTO is defense-in-depth and matches the product.go convention).
    - `func toUserDTO(u *model.User) userDTO`.
    - `func (h *API) HandleListUsers(c *gin.Context)` — read optional `?role=` and `?status=active` query params into `auth.ListUsersFilter`; call `h.Auth.ListUsers(c.Request.Context(), filter)`; map each to `userDTO`; return `Envelope{Code:0, Message:"ok", Data: gin.H{"items": dtos}}` (no total/page wrapper — it's a picker list). On error → `HTTPError(c, http.StatusInternalServerError, "internal error")`. Include `@Summary 列出用户（8D 小组/负责人 picker）` swagger annotations matching product.go's style (`@Tags Users`, `@Security BearerAuth`).

    **Route — edit `internal/handler/router.go`** inside the `v1` group. Add a `/users` group near the existing `/users/me/column-schemes` block (register `v1.GET("/users", middleware.JWT(authSvc), middleware.RequirePerm(model.PermUserRead), api.HandleListUsers)`). **Reuse `model.PermUserRead`** (same as `/me`) — do NOT add a new perm code; RBAC matrix unchanged. All authenticated roles already hold `user:read` (admin/tester/viewer), which is required because selecting 8D team members is a routine NCR operation for testers.

    **Frontend — create `web/src/api/users.ts`** mirroring `product.ts`:
    - `export interface UserListItem { id: number; username: string; display_name: string; email: string; role: 'admin'|'tester'|'viewer'; status: 'active'|'inactive' }`.
    - `export function listUsers(params?: { role?: string; status?: string }): Promise<ApiEnvelope<{ items: UserListItem[] }>>` using `http.get('/users', { params }).then(r => r.data)`.
    - Import `http` + `ApiEnvelope` from `./http`.

    **Rewire the 3 D-step components** to fetch real users on mount with a `loading` ref, replacing the `SEED_USERS` import. Build a local `userOptions` computed from the fetched list, shaped per component's value semantics:
    - **DStepFormD1Team.vue** and **DStepFormD5Pca.vue** use numeric `id` as the option value (D1: `form.user_id`; D5: `form.owner_id`). Option label = `${u.display_name}（${u.username}）`. Fetch in `onMounted` via `usersApi.listUsers({ status: 'active' })`; guard with `if (env.code === 0) userOptions.value = env.data.items`. D1's `userLabel()` helper must also look up the fetched list (fall back to `用户 #${userId}` while loading) — keep the existing `row.user_display_name || …` precedence.
    - **DStepFormD7Prevent.vue** stores owner as a **string** in a serialized JSON array (`row.owner`), with existing default `'tester1'`. To preserve backward compatibility with already-stored D7 JSON, set option `:value="u.username"` (stable, human-readable, matches the existing `'tester1'` default) and `:label="${u.display_name}（${u.username}）"`. Keep `addRow()` default `owner: 'tester1'`.
    - For all three: show a loading spinner on the `el-select` via `v-loading="usersLoading"` or disable-while-loading; on fetch failure fall back to an empty list and let the http interceptor surface the error (do NOT fall back to the deleted mock).

    **Delete `web/src/components/ncr/_seed-users.ts`** entirely (the brief: prefer deletion to avoid stale drift — the original sin was this mock diverging from the DB). Remove the `import { SEED_USERS } from './_seed-users'` line from all three components. Do not leave a fallback shim.

    Respect CLAUDE.md: pure-Go sqlite only (no new go deps), GORM abstraction, `CGO_ENABLED=0` (this task adds no cgo deps). The new handler/service code must not import `gin`/`net/http` in the service layer (architecture invariant #4; `check_layering.sh` guards it).
  </action>
  <verify>
    <automated>
      cd /d/code/ClaudeCode/ProMgr && go build ./...
      cd /d/code/ClaudeCode/ProMgr && go vet ./internal/handler/... ./internal/service/auth/...
      cd /d/code/ClaudeCode/ProMgr/web && npm run build
    </automated>
    Then a runtime smoke test: start the server (`go run ./cmd/server`), login (`curl -s -XPOST localhost:PORT/api/v1/auth/login -d '{"username":"admin","password":"123456"}'`), and `curl -s localhost:PORT/api/v1/users -H "Authorization: Bearer <token>"` — confirm the envelope `data.items` has 4 users with NO `password_hash` field present, and that a `viewer` token can also call it (200, not 403).
  </verify>
  <done>
    - `GET /api/v1/users` returns all (or role/status-filtered) users without `password_hash`.
    - `viewer` and `tester` roles can call it (PermUserRead reuse, no new perm code, RBAC matrix unchanged).
    - `web/src/api/users.ts` exists and `listUsers` is typed against `UserListItem`.
    - All three D-step components fetch real users on mount, render the fetched options, and no longer reference `_seed-users`.
    - `_seed-users.ts` is deleted; `go build ./...` and `cd web && npm run build` both pass.
  </done>
</task>

<task type="auto">
  <name>Task 2 (Block B): Expand main-loop seed to mid-scale with a demonstrable distribution</name>
  <files>
    internal/db/seed.go
    internal/db/seed_test.go
  </files>
  <action>
    **Read `internal/db/seed.go` and `internal/db/seed_test.go` first.** The seed runs on every boot via `SeedIfEmpty`/`SeedBusinessIfEmpty`. Idempotency strategy = "lookup by business key (code/username) → skip if exists, else insert" (NOT "table-empty gate"). The existing `seed*Into` functions already encode this.

    **CRITICAL — do NOT regress existing seed_test.go assertions** (they assert EXACT figures):
    - `TestSeedIdempotent`: 4 users, 45 perms, 94 role-permissions, second-run `Inserted==0`.
    - `TestMaterialSeed_Idempotent`: exactly 30 materials (10/8/6/6 lifecycle split), ≥30 material_suppliers, 5 material_alts.
    - `TestNcrSeed_Idempotent`: NCR#1 team==3, causes==0, ica==0; NCR#2 team==3, causes≥7, level≥2 causes≥1, ica==3; second business-run `Inserted==0`.
    - `TestNcr3ClosedSeed_ProblemLibrary`: NCR#3 status==closed, disposition==rework, defect_code==welding-defect; problem_library for NCR#3 exactly 1; root cause ≥1; idempotent.
    - `TestDictDefectCategorySeed`: ≥6 dict rows, ELECTRICAL-VOLT + DIMENSION-OOT enabled.

    **Approach = PURELY ADDITIVE supplementary seeders** (do not edit existing `seedProducts`/`seedBatches`/`seedNcrSpecs` rows or their relationship logic — add NEW slices + NEW `seed*ExtInto` functions and append their calls at the END of `SeedBusinessIfEmpty`, before the closing `return nil`, preserving existing call order). Each new seeder is idempotent by its own business key. This keeps existing rows/relationships (and their tests) untouched while scaling up.

    **Extend `seedNcrSpec` struct** with two OPTIONAL fields (backward-compatible with the 3 existing specs which leave them zero-valued):
    - `Causes []seedNcrCauseSpec` where `seedNcrCauseSpec{ Category, Content string; IsRoot bool }`. If non-empty, seed exactly these causes (instead of the all-6-categories block gated by `HasCauses`). This is what lets you shape the 5M1E distribution.
    - `Steps []model.DStep` — if non-empty, seed D-step audit rows for exactly these steps (else the existing D1–D4 block for `HasCauses` specs is unchanged).
    Leave `HasTeam`/`HasCauses`/`HasICA`/`SignByUsername`/`Disposition` behavior unchanged when the new fields are zero. Gate the new paths behind `len(spec.Causes) > 0` / `len(spec.Steps) > 0`.

    **Target row counts (cumulative, after seed on a fresh DB):**
    | Table | Existing | Target | Delta |
    |-------|----------|--------|-------|
    | products | 5 | 6 | +1 (PRJ004) |
    | batches | 5 | 12 | +7 (span all 4 stages — see below) |
    | test_tasks | 9 | ≥40 | +31 (spread across batches + all 4 board columns) |
    | test_records | 4 | keep existing + add enough NG records to source the new NCRs (≥15 new NG records, each with 1–3 items; mix OK and NG) |
    | ncrs | 3 | 18 | +15 (see Pareto + status matrix) |
    | problem_library | 1 | 9 | +8 (one per CLOSED new NCR, idempotent by ncr_id; mirror `seedProblemLibraryForNcr3`'s direct-write pattern, bypassing the service/state-machine) |

    **Batches — new 7 must span all four stage gates** (existing has EVT×3 + DVT×1; add to reach: EVT≥4, DVT≥3, PVT≥3, MP≥2). New batch codes e.g. `PRJ001-PVT-01`, `PRJ001-MP-01`, `PRJ002-DVT-01`, `PRJ002-PVT-01`, `PRJ003-DVT-01`, `PRJ003-MP-01`, `PRJ004-EVT-01`. Each new batch must get 4 board columns (clone `seedColumns`) so tasks can live on its board — extend the existing `seedBoardColumnsInto` to also seed columns for the new "primary demo" batches, OR add a `seedBoardColumnsExtInto` that seeds columns for the new batch codes (idempotent by `batch_id`+`name`).

    **NCR Pareto distribution by defect_code (18 NCRs total) — clear 80/20 skew + long tail:**
    | defect_code | count | severity mix |
    |-------------|-------|--------------|
    | welding-defect | 5 | 1 critical(existing #3) + 2 major + 2 minor |
    | DIMENSION-OOT | 4 | 1 critical(existing #2 path) + 2 major + 1 minor |
    | ELECTRICAL-VOLT | 3 | 1 major(existing #1) + 2 minor |
    | APPEARANCE-SCRATCH | 2 | 2 minor |
    | ASSEMBLY-GAP | 2 | 1 major + 1 minor |
    | FUNCTIONAL-FAIL (NEW dict code) | 1 | 1 critical |
    | SOLDER-BRIDGE (NEW dict code) | 1 | 1 major |
    Top-2 = 9/18 = 50%; top-3 = 12/18 = 67% — a believable Pareto for the demo. **Add `FUNCTIONAL-FAIL` and `SOLDER-BRIDGE` (and any other new codes you use) to `seedDictDefectCategories`** idempotently (severity + sort_order); reuse existing dict codes for the rest.

    **NCR status matrix (18 NCRs) — cover the lifecycle spread:**
    - `closed`: 9 (the ones sunk to problem_library; incl. existing #3)
    - `corrective`: 3 (mid-8D; incl. existing #2)
    - `open`: 4 (incl. existing #1)
    - `pending_disposition`: 2
    Each closed NCR must have: `SignByUsername` set (admin), a `closed_at`-style timestamp ordered after its NCR step completion, a `Disposition` (vary across rework/repair/scrap/use_as_is/return for demo richness), and be sunk to problem_library.

    **5M1E root-cause distribution — aggregate across the new NCRs' `Causes`, NOT one-each-of-6 per NCR.** Give each new NCR a SUBSET of causes (1–4 categories) with exactly one `IsRoot`. Target aggregate across all 18 NCRs' causes:
    | category | cause rows (approx) | is_root count |
    |----------|---------------------|---------------|
    | method | 9 | 5 |
    | material | 7 | 4 |
    | machine | 5 | 3 |
    | man | 4 | 2 |
    | measurement | 3 | 2 |
    | environment | 2 | 1 |
    All 6 categories represented; method+material heavy; environment light — a believable 5M1E pie for the analytics chart. The existing NCR#2 (6 categories, machine root) and NCR#3 (machine root) stay as-is; fold their cause counts into the aggregate above.

    **Timeline consistency (hard constraint):** for every new NCR, set timestamps so `batch.plan_start < test_record.tested_at < ncr.created_at < ncr.closed_at` (where closed). Use `time.Now().Add(-Nd * 24h)` offsets consistently (the existing specs use `DueOffsetDays`). NCR `created_at` should post-date its sourcing test_record. Do NOT rely on GORM auto-set `created_at` for ordering semantics on the seeded NCRs — set it explicitly via `tx.Create` then `tx.Model(&ncr).Updates(map[string]any{"created_at": ..., "closed_at": ...})` where needed (the existing seed uses this `Updates`-map trick for `signed_at`, replicate it to avoid GORM zero-value skip).

    **Idempotency self-check:** every new row must be keyed by a stable business key in its `seed*ExtInto` (product/batch/ncr by `code`; task by `title`+`batch_id`; test_record by a deterministic code or by `task_id`+`tested_at`+`tested_by_id`; problem_library by `ncr_id`). Before inserting, do the same `Where(key).First(&existing)` → skip-on-found pattern as the existing seeders. **Run the seed TWICE** in the verify step and assert the second run inserts 0 and row counts are stable.

    **Add new test(s) to `internal/db/seed_test.go`** (do not modify existing assertions): a `TestSeedExpansion_Distribution` that, after `SeedIfEmpty` + `SeedBusinessIfEmpty` on a fresh DB, asserts: products≥6, batches≥12 (and ≥2 per stage among EVT/DVT/PVT/MP), tasks≥40, ncrs==18, problem_library==9; a Pareto check (the top-2 defect_codes account for ≥50% of NCRs); a 5M1E check (all 6 `CauseCategory` present, method+material together ≥ the others combined); and the idempotency re-run (`Inserted==0`, counts stable). Keep assertions as `>=` where the exact delta isn't load-bearing so future edits stay flexible, but lock the demonstrable-distribution invariants with real math.
  </action>
  <verify>
    <automated>
      cd /d/code/ClaudeCode/ProMgr && go build ./...
      cd /d/code/ClaudeCode/ProMgr && go test ./internal/db/... -count=1
    </automated>
    Then a live data check: stop the server, delete `data.db`, start the server (`go run ./cmd/server`), and query counts (e.g. via `glebarez/sqlite`-compatible sqlite3 CLI or a tiny throwaway `go run` script) — confirm products≥6, batches≥12 (EVT/DVT/PVT/MP each ≥2), tasks≥40, ncrs==18, problem_library==9. Restart the server a second time and re-check counts are unchanged (idempotency). Open the analytics dashboard (Pareto + 5M1E + trend) and confirm the charts are visibly populated with a clear 80/20 skew.
  </verify>
  <done>
    - Fresh-DB seed reaches the target table scales above; existing seed_test.go assertions still pass unchanged.
    - New `TestSeedExpansion_Distribution` passes and proves the Pareto (top-2 ≥50%) and 5M1E (all 6 categories, method+material heavy) distributions.
    - Second seed run on the same DB inserts 0 rows; all counts stable (idempotency preserved; no duplicate codes/usernames).
    - Timeline ordering invariant holds (batch.plan_start < record.tested_at < ncr.created < ncr.closed).
    - No existing seeded relationship (NCR#1/#2/#3, materials, problem_library for NCR#3) is altered.
  </done>
</task>

<task type="auto">
  <name>Task 3 (Block C): Correct stale "stub" comments in the report service</name>
  <files>
    internal/service/report/stub.go
    internal/service/report/autoreport.go
  </files>
  <action>
    **`internal/service/report/stub.go`** — the file header (lines ~2–9) and the `Service`/`NewService` doc comments (lines ~14, ~21) claim "当前 Service 是空 struct，没有任何业务方法" and "06-01b stub 状态". This is stale: the service is fully implemented across `template.go`/`instance.go`/`render.go`/`pdf.go`/`excel.go`/`autoreport.go`. Rewrite the package + struct + constructor comments to accurately state that `Service` is the report-domain aggregate root whose business methods (template CRUD, instance lifecycle, HTML render, PDF/Excel export, scheduled generation) live in the sibling files in this package. Keep the `gorm.io/gorm` import and `NewService(db)` signature and the "must not import gin/net/http" invariant note (lines ~9) — those are still true and load-bearing. Do NOT change any code behavior; comments only.

    **`internal/service/report/autoreport.go`** lines ~42–44 — the comment on `ReportServiceAdapter.GenerateForBatch` says "06-02a RED 阶段：本方法已实装（委托到 Service.GenerateForBatch stub）… 当 Service.GenerateForBatch 是 stub 时…" and references a RED/GREEN cycle. This is stale: `Service.GenerateForBatch` is implemented. Rewrite the comment to state that the adapter delegates to the implemented `Service.GenerateForBatch` (and drop the RED/stub language). Keep the design rationale in the lines above (adapter-vs-direct duck-typing, no cross-cutting logic) — that is still accurate. Code behavior unchanged; comment only.
  </action>
  <verify>
    <automated>cd /d/code/ClaudeCode/ProMgr && go build ./internal/service/report/...</automated>
    Confirm by grepping the report package that no occurrence of "stub", "RED 阶段", or "空 struct" remains in stub.go/autoreport.go comments (other files in the package are out of scope).
  </verify>
  <done>
    - stub.go + autoreport.go comments accurately reflect that the report service and its methods are implemented.
    - No code/behavior change; `go build ./internal/service/report/...` passes.
    - No remaining "stub"/"RED 阶段"/"空 struct" stale language in the two edited files.
  </done>
</task>

</tasks>

<verification>
- `go build ./...` passes (whole repo).
- `go test ./internal/db/... -count=1` passes (existing + new seed assertions green).
- `cd web && npm run build` passes (frontend type-check + build clean).
- Runtime: `GET /api/v1/users` returns users without `password_hash`; viewer token accepted (not 403).
- Runtime: on a fresh `data.db`, analytics Pareto/5M1E/trend charts are visibly populated with a believable 80/20 skew; second boot inserts 0 seed rows.
</verification>

<success_criteria>
- The frontend's only real mock (`_seed-users.ts`) is gone; 8D pickers hit `GET /api/v1/users`.
- RBAC matrix unchanged (PermUserRead reused; no new perm code).
- Seed data is mid-scale with a demonstrable Pareto + 5M1E distribution and a consistent timeline.
- Existing seed_test.go assertions still pass; new distribution assertions added and green.
- Report service comments no longer claim stub status.
</success_criteria>

<output>
Create `.planning/quick/260810-chk-replace-ncr-8d-frontend-mock-users-with-/260810-chk-SUMMARY.md` when done.
</output>
