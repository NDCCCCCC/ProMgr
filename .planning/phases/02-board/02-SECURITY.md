---
phase: 02-board
status: secured
threats_total: 14
threats_open: 0
mode: retroactive-STRIDE
audited: 2026-08-08
---

# SECURITY.md — Phase 2 (Board) Retroactive STRIDE Audit

**Scope:** Phase 2 Board subsystem only (11 endpoints, 6 RBAC perms, double-ended authz).
**Mode:** Retroactive-STRIDE (no formal `<threat_model>` block in phase plans). Register derived from implementation.
**Audited (committed, stable):** `internal/handler/board.go`, `internal/service/board/{board,column,task,block_reasons,errors}.go`, `internal/middleware/{rbac,actor_gin,jwt}.go`, `internal/model/{board,rbac}.go`, `internal/service/{actor,auth}/*`, `internal/service/errors.go`, `internal/handler/router.go`, `web/src/{api,stores}/board.ts`, `web/src/api/http.ts`.
**Out of scope (concurrent 04-01 workflow, uncommitted):** `cmd/server/main.go`, `go.mod`, `internal/handler/{api,router,attachment}.go`, attachment service, materials code.
**ASVS level:** default (none configured). **block_on:** default.

---

## Summary

**Threats:** 14 total | **Closed:** 14 | **Open:** 0 | `threats_open: 0` (T-2 mitigated 2026-08-08)

The Board subsystem is structurally sound: double-ended RBAC is real (middleware + service-layer re-check, not frontend-only), JWT verification is strong (HS256 pinned, exp/nbf validated, cache-miss → 401), the delete-column-with-migrate path is transactional with cross-batch/self/terminal guards and an FK-RESTRICT backstop, SQL is parameterized throughout, and no `v-html` exists in the SPA (Vue auto-escaping holds).

**T-2 (Tampering + Elevation of Privilege) — MITIGATED 2026-08-08:** data-level ownership (`actor.CanMutate`) was originally enforced **only** in `MoveTask`; `Update` / `Block` / `Unblock` / `Delete` performed no ownership check, so any tester could edit (incl. reassign), block, unblock, or delete any task in any batch. **Fix:** a single `enforceTaskOwnership(a, &t)` helper now gates all five task-mutation paths (`task.go` Update/Move/Block/Unblock/Delete), backed by 4 new cross-owner rejection tests (`TestUpdateTaskOwnership` / `TestBlockTaskOwnership` / `TestUnblockTaskOwnership` / `TestDeleteTaskOwnership`). Full board suite + `go build ./...` pass. See §T-2 Resolution.

---

## STRIDE Threat Register

| ID | Category | Threat | Disposition | Status | Evidence (file:line) |
|----|----------|--------|-------------|--------|----------------------|
| S-1 | Spoofing | Forged / weakly-verified JWT accepted | mitigate | CLOSED | HS256 algo pinned in keyfunc; exp/nbf/iat via RegisteredClaims; `auth/auth.go:182-184, 167-171` |
| S-2 | Spoofing | Anonymous reach of board endpoints (no token) | mitigate | CLOSED | All 11 routes under `middleware.JWT(authSvc)` group; missing/invalid Bearer → 401: `router.go:62,87,101`, `middleware/jwt.go:72-84` |
| S-3 | Spoofing | Actor spoofed into service (untrusted context) | mitigate | CLOSED | Actor injected only by `PutGin` after JWT decode; cache-miss → 401 (no fallback): `middleware/jwt.go:86-99`, `middleware/actor_gin.go:23-28` |
| T-1 | Tampering | SQL injection via column/task/block fields | mitigate | CLOSED | All queries parameterized `Where("col = ?", v)`; no string-concat SQL. Representative: `board/column.go:81,154`, `board/task.go:99,246,291` |
| **T-2** | **Tampering + EoP** | **Tester mutates another's task (ownership bypass)** | **mitigate** | **CLOSED** | **Fixed 2026-08-08:** `enforceTaskOwnership(a,&t)` helper gates all 5 task-mutation paths — `task.go` Update/Move/Block/Unblock/Delete. Verified by 4 cross-owner tests. See §T-2 Resolution |
| T-3 | Tampering | Delete-column-with-migrate leaves orphan/partial state | mitigate | CLOSED | Single `Transaction`; cross-batch / self / terminal guards; FK `OnDelete:RESTRICT` backstop: `column.go:194-285`, `model/board.go:53` |
| T-4 | Tampering | Cross-batch task move (IDOR) | mitigate | CLOSED | `col.BatchID != t.BatchID` → ErrValidation: `task.go:213-217` |
| T-5 | Tampering | Reorder columns crosses batch boundary | mitigate | CLOSED | Each entry checked `id=? AND batch_id=?`: `column.go:154` |
| T-6 | Tampering | Stored XSS via board fields rendered in SPA | mitigate | CLOSED | `grep v-html web/src` → no matches; Vue auto-escapes default interpolation |
| R-1 | Repudiation | Board mutations not attributable to an actor | accept (candidate) | INFO | No per-mutation audit log; only `RequestID` middleware. See §Accepted-Risk Candidates |
| I-1 | Info Disclosure | Error-code distinction (404/403/10014) leaks task existence/blocked-state on Move | mitigate | CLOSED | Distinction is moot: `GetBoard` (board:read, all roles incl. viewer) already returns every task + blocked reason/note for the batch, so existence/blocked-state is not secret. `board/board.go:58-114`, `handler/board.go:510-528` |
| I-2 | Info Disclosure | Verbose error messages leak internals | mitigate | CLOSED | `writeBoardError` maps to generic messages; default branch → "internal error": `handler/board.go:525-527` |
| D-1 | Denial of Service | Unbounded request body / unbounded `text` fields (description, block_note) | accept (candidate) | INFO | No `MaxBytesReader` / `MaxMultipartMemory` found in `cmd/` (Gin default unlimited). See §Accepted-Risk Candidates |
| E-1 | Elevation of Privilege | Viewer executes write endpoints (POST/PATCH/DELETE) | mitigate | CLOSED | `RequirePerm` on all 11 routes + service `HasPerm` re-check; viewer lacks board:column:write/delete + board:task:write/move/delete: `router.go:75-117`, `rbac.go:121-133` |
| E-2 | Elevation of Privilege | Tester performs admin-only column ops (create/update/reorder/delete-column) | mitigate | CLOSED | `board:column:write` / `board:column:delete` withheld from tester: `rbac.go:100-120`, enforced `column.go:37,101,143,190` |
| E-3 | Elevation of Privilege | Tester escalates by reassign-then-move | mitigate | CLOSED (folded into T-2) | Update now ownership-gated (T-2 fix); a non-owner cannot reassign `assignee_id` to then pass Move ownership |
| E-4 | Elevation of Privilege | Blocked task moved despite block | mitigate | CLOSED | `t.IsBlocked → ErrBlocked` before any write: `task.go:192-194`; handler → 200+code=10014 `board.go:514-516` |

Note (informational, not a threat): `WipLimit` is stored and writable but **never enforced** server-side; `ErrWipLimitExceeded`/`CodeWipLimitExceeded` are dead code. UAT #6 confirms this is by design ("soft warning on over-limit" — frontend UX only). Documented here so the dead sentinel is not mistaken for a control.

---

## Open Threats

> ✅ **T-2 RESOLVED 2026-08-08** — see §T-2 Resolution below. The analysis under this
> heading is the **original audit finding**, preserved verbatim for traceability; the
> threat is now CLOSED (mitigated in code).

### T-2 (Tampering + Elevation of Privilege) — data-level ownership enforced only on Move _(originally OPEN; now MITIGATED)_

**Stated invariant (phase scope #2):** "testers can only mutate their OWN tasks (`assignee_id`); admin can mutate any. Verify the service layer enforces this on **move/block/update/delete** — not just the handler."

**Implemented behavior:** `actor.CanMutate(assigneeID)` is invoked in exactly ONE place — `internal/service/board/task.go:198`, inside `MoveTask` (guarded by `!a.IsAdmin()` at `task.go:197`). The other four task-mutation methods perform **no** ownership check; they gate only on the path-level permission (`board:task:write` for Update/Block/Unblock, `board:task:delete` for Delete), which **all testers** hold (`rbac.go:107-110`).

**Concrete, reproducible impact (direct API call, bypasses frontend v-perm UX gate):**

| Path | Method | Check present | Tester can do (any batch) |
|------|--------|---------------|---------------------------|
| `/tasks/:task_id` | PATCH | HasPerm only (`task.go:122`) | Edit title/description/priority **and reassign** (`assignee_id`) any task |
| `/tasks/:task_id/block` | POST | HasPerm only (`task.go:314`) | Block any task (workflow disruption) |
| `/tasks/:task_id/block` | DELETE | HasPerm only (`task.go:357`) | Unblock any task another user blocked |
| `/tasks/:task_id` | DELETE | HasPerm only (`task.go:388`) | **Delete any task in any batch** (no soft delete; `BaseModel` has no `DeletedAt`) |

**Most severe:** `TaskService.Delete` (`task.go:387-399`). A tester — the lowest write-privileged role — can destroy any task system-wide, including admin-created tasks and tasks in batches they have nothing to do with. There is no batch-membership scoping anywhere in the board service (no such concept exists in the MVP data model). Deletion is physical (hard delete), so the action is irreversible short of a backup.

**Compounding chain (E-3):** because `Update` allows setting `assignee_id` without ownership, a tester can reassign any task to themselves and then legitimately pass the `Move` ownership check — so even the Move ownership control is circumventable via Update-then-Move.

**Divergence characterization:** The implementation's own comments document this as intentional — `task.go:118-120` ("本路径不做数据级 ownership 校验——D-18 仅锁 MoveTask") and `model/rbac.go:95` ("tester 的 ownership 在 service.MoveTask 内单独校验"). D-18 was explicitly scoped to Move only. This is therefore a **divergence between the phase's stated invariant and the implementation's documented design decision**, not an undocumented bug. It requires explicit human sign-off: either (a) extend `CanMutate` to Update/Block/Unblock/Delete (at minimum Delete), or (b) accept the design in the Accepted-Risks log below.

**Severity:** Medium-High (destructive, cross-tenant-capable, irreversible Delete by the lowest write role). For a closed-network demo with trusted users this may be acceptable, but it must be a conscious decision, not an oversight.

**Suggested action:**
1. (Preferred) Add `if !a.IsAdmin() && !a.CanMutate(derefUint(t.AssigneeID)) { return ErrForbidden }` to `TaskService.Delete` at minimum, and consider the same for `Update` (especially the `assignee_id` change path) and `Block`/`Unblock`.
2. OR accept as a documented MVP risk in §Accepted Risks Log below, noting that frontend `v-perm` is not the control (backend is authoritative) and that the accepted risk is "any tester can delete/edit/block/unblock any task in any batch."

---

## Accepted-Risk Candidates (informational — NOT blockers, pending human decision)

These are surfaced for transparency. They do not contradict any stated mitigation and may be logged as accepted without code change.

- **R-1 (Repudiation):** Board mutations carry no actor audit trail (only `X-Request-ID`). Post-hoc "who moved/deleted this task" cannot be answered from the system. Acceptable for an MVP demo; revisit if the platform is used for regulated quality records (8D/NCR audit trails).
- **I-1-broader (Info Disclosure):** `board:read` is granted to all roles and `GetBoard(batchID)` returns the full board (all columns, all tasks, all block reasons/notes) for **any** batch — there is no batch-membership concept. Any viewer can enumerate and read every batch's board. By design for the MVP.
- **D-1 (DoS):** No request-body size limit (`MaxBytesReader`/`MaxMultipartMemory` not set; Gin default unlimited). `description` / `block_note` are unbounded `text`. A tester could POST very large bodies to bloat the DB / memory. Low severity for a trusted-network demo; a global body-limit middleware would close it.
- **E-4 nuance (informational, not OPEN):** The "blocked" flag gates **only** `Move`. `Update` and `Delete` succeed on a blocked task (e.g., a tester can delete a blocked task). The security-relevant enforcement asked for — "move endpoint rejects blocked tasks" — IS in place (`task.go:192-194`); broader "operated-on" semantics are intentionally not enforced.

---

## Accepted Risks Log

| Date | Threat ID | Risk | Accepted By | Rationale |
|------|-----------|------|-------------|-----------|
| _empty_ | _none yet_ | | | |

> T-2 and the candidates above are **not yet** accepted. Populate this table (with sign-off) to move them to accepted, or implement mitigations and re-run the audit.

---

## Unregistered Flags

None. `02-02-SUMMARY.md` and `02-03-SUMMARY.md` `## Threat Flags` sections explicitly state "无新增安全相关面" and correctly defer all authz to the 02-01 backend service layer (verified). `02-01-SUMMARY.md` predates the `## Threat Flags` convention; its inline security claims (D-16 envelope, D-18 ownership scoped to Move, Move check ordering) were verified consistent with the committed code.

---

## Verification Method Notes

- **Backend authoritative, frontend UX-only:** Confirmed. Frontend `v-perm`/`canDragTask`/`canDragColumn` are bypassable; every write endpoint re-checks via `middleware.RequirePerm` AND `service.*.HasPerm`. The frontend `http.ts` 401/403 handling is a UX concern, not an authz boundary.
- **Defence-in-depth on permissions:** All 11 service methods re-call `a.HasPerm(...)` even though middleware already enforces it — so a router-wiring mistake (e.g., forgetting `RequirePerm`) would still be caught at the service layer. Verified for all 11.
- **Tooling:** grep `enforceTaskOwnership` → 5 call sites (`task.go` Update/Move/Block/Unblock/Delete) after T-2 fix (was a single `CanMutate` call site at `task.go:198` pre-fix); grep `v-html` `web/src` → no matches; grep `WipLimitExceeded` → declared in `errors.go`, unused elsewhere (dead sentinel, by-design soft control per UAT #6).

---

## T-2 Resolution (mitigated 2026-08-08)

**Decision:** mitigate in code (human chose "Fix T-2 now" during `/gsd:secure-phase 2`).

**Change:** introduced `enforceTaskOwnership(a actor.Actor, t *model.TestTask) error` in `internal/service/board/task.go` — returns nil if `a.IsAdmin() || a.CanMutate(derefUint(t.AssigneeID))`, else `service.ErrForbidden`. Called from all five task-mutation methods after the task is loaded:

| Method | Call site | Effect |
|--------|-----------|--------|
| `Update` | `task.go:145` | non-owner cannot edit fields (incl. `assignee_id` reassign → closes E-3) |
| `MoveTask` | `task.go:213` | refactored to helper (logic identical to prior inline D-18 check) |
| `BlockTask` | `task.go:347` | non-owner cannot block another's task |
| `UnblockTask` | `task.go:384` | non-owner cannot clear another's block |
| `Delete` | `task.go:419` | restructured to load→ownership→delete; non-owner cannot delete any task |

**Tests added** (`internal/service/board/task_test.go`): `TestUpdateTaskOwnership`, `TestBlockTaskOwnership`, `TestUnblockTaskOwnership`, `TestDeleteTaskOwnership` — each asserts tester1 is rejected (ErrForbidden) on tester2's task and succeeds on own task; admin bypass already covered by existing tests.

**Verification:** `go test ./internal/service/board/` → ok (all pass, no regression); `go build ./...` → exit 0. `go vet ./internal/service/board/` clean.

**Residual accepted-risk candidates** (informational, NOT blockers — unchanged by this fix): R-1 (no audit trail), I-1-broader (no batch-membership scoping on board:read), D-1 (no body-size limit). See §Accepted-Risk Candidates.

---

## Security Audit 2026-08-08

| Metric | Count |
|--------|-------|
| Threats found | 14 |
| Closed | 14 |
| Open | 0 |

- **Mode:** retroactive-STRIDE (no plan-time `<threat_model>` block).
- **Auditor:** gsd-security-auditor (initial pass) → orchestrator applied T-2 mitigation + re-verified via tests/build.
- **Outcome:** `threats_open: 0` — phase advancement unblocked.
