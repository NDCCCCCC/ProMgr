# Phase 5 (NCR/8D) — Code Review

**Reviewed:** 2026-08-09
**Depth:** standard (per-file + cross-file)
**Scope:** 21 backend + 26 frontend source files changed in Phase 5
**Reviewer:** gsd-code-reviewer agent → **independently re-verified by orchestrator** (all Critical confirmed against source)
**Build:** `go build ./...` PASS; `vue-tsc --noEmit` 0 err; findings below are logic/data defects, not compile errors

---

## Verdict: **NOT READY — rework required before merge/demo**

7 Critical (all confirmed real) + 9 Warning + 4 Info. The Critical set breaks the demo narrative spine and/or the project's stated invariants (MySQL portability, double-ended RBAC, D-step lockstep). Root cause for most: the executor **shifted backend NCR error codes from the planned 10050–10060 to 10054–10064** (Phase 3 had occupied 10050–10053, deviation #1) but the **frontend kept the original planned codes** → every user-facing error catch in NCR is off-by-N.

### Independent verification status

| Finding | Claim | Verified against source | Verdict |
|---------|-------|------------------------|---------|
| CR-01 | `NcrStep.Step varchar(4)` overflown by `AUDIT-corrective` | model declares varchar(4); executor invented `NcrStepKeyAudit` (deviation #2) | ✅ REAL (latent on SQLite; breaks MySQL) |
| CR-02 | `HandleUpdateStep` writes before validation, no rollback, arbitrary step key | handler/ncr.go:614-639 confirmed: FirstOrCreate sets CompletedAt at L622, persists at L624, validates at L631 | ✅ REAL (lockstep corruption) |
| CR-03 | Manual entry B can't work | HandleCreateNcr requires record_id+item_id; CreateFromRecord always looks them up | ✅ REAL (contradicts UI; aligns w/ D-03) |
| CR-04 | Frontend error codes all wrong (5 components) | errors.go: CodeNcrAlreadySigned=10063 / NoRootCause=10058 / NoVerificationRecord=10061 / InvalidStatus=10055; frontend uses 10059/10054/10057/10051 | ✅ REAL |
| CR-05 | D5 `due_at` required by UI but never sent | DStepFormD5Pca onSubmit payload omits due_at | ✅ REAL (dead UI) |
| CR-06 | `canCloseNow` always disabled on normal path | `!signed_at === false` precedence bug at NcrStatusMachine.vue:75 | ✅ REAL (close button dead) |
| CR-07 | `GenerateCode` promises retry, has none | service.go:96-107 — Count+1 only, doc claims retry | ✅ REAL (low risk on SQLite) |

---

## Critical (BLOCKER)

### CR-01 — `NcrStep.Step varchar(4)` overflowed by audit keys (MySQL portability break)
**File:** `internal/model/ncr.go:110` + `internal/service/ncr/{transition,approve}.go`
**Fix:** widen to `varchar(48)` (accommodates `AUDIT-RESET-pending_disposition` + headroom). Cheap. Also a strong demo talking point ("SQLite silently ignores declared varchar length; MySQL would reject — caught at review").

### CR-02 — `HandleUpdateStep` bypasses service + persists before validation + no rollback + arbitrary step key
**File:** `internal/handler/ncr.go:591-643`
**Impact:** A D-step whose `RequiredFields` validation fails is nonetheless persisted with `CompletedAt` set → next read shows it "complete" → lockstep invariant broken. Also accepts `PUT /ncrs/:id/steps/D9` (no whitelist).
**Fix:** move write into a `Service.SaveStep(...)` method; whitelist `{D1..D8}`; wrap in tx; set `CompletedAt` only after validation passes; rollback on validation failure.

### CR-03 — Manual entry B is non-functional
**File:** `web/src/views/NcrNewView.vue` + `internal/handler/ncr.go:292-306`
**Fix (recommended):** remove entry B — D-03 mandates NCR always derives from a record (5 auto-carried fields non-editable). Keep entry A (NG handoff) as the only path. Aligns UI with locked decision.

### CR-04 — Frontend NCR error-code mapping all wrong (5 components, 8 codes)
**Files:** `ApproveDialog.vue:59`, `DStepFormD1Team.vue:76`, `DStepFormD6Verify.vue:108`, `DStepFormD8Close.vue:57,59`
**Fix:** centralize canonical codes in `web/src/api/ncr.ts` (`NCR_CODES` const sourced from `errors.go`) and reference everywhere. Tighten regex fallbacks to match actual Chinese messages.

### CR-05 — D5 `due_at` collected + required but silently dropped
**File:** `web/src/components/ncr/DStepFormD5Pca.vue:79,88-92`
**Fix:** persist `due_at` — add to `UpdateStepPayload` + backend step struct + set in `SaveStep`. D-11 requires "D5 = Content + owner + 计划完成日".

### CR-06 — `canCloseNow` always disabled on the normal (signed→corrective) path
**File:** `web/src/components/ncr/NcrStatusMachine.vue:73-78`
**Fix:** replace mangled ternary with `computed(() => !!props.ncr && props.ncr.status === 'corrective')`.

### CR-07 — `GenerateCode` doc promises conflict-retry that isn't implemented
**File:** `internal/service/ncr/service.go:92-107`
**Fix:** either implement one retry on UNIQUE violation in the create path, or fix the doc to match. Low practical risk on SQLite (single writer); real for MySQL/cron.

---

## Warning

| ID | File | Issue | Fix |
|----|------|-------|-----|
| WR-01 | `service/ncr/{causes,ica_scope,service}.go` | 9 write methods check only perm, NOT D-26 ownership → any tester can mutate any NCR (cross-NCR write hole). Only `Update` enforces ownership. | add `assertCanMutate(ctx,a,ncrID,ncr)` helper; call in all 9. **Undermines "安全意识" Key Decision.** |
| WR-02 | `problem_sink.go:78-86` | Sink precondition (`icaCount>0`) weaker than D3 (all 3 segments); SELECT-before-INSERT outside tx → concurrent Sink UNIQUE race | align precondition; catch INSERT conflict + re-query |
| WR-03 | `service.go:430-438` | `Close` commits, then calls `SinkToLibrary` outside tx → Close succeeds but Sink failure leaves "closed, unsunk" state with no signal | move Sink into Close tx, or return sink error to handler |
| WR-04 | `handler/ncr.go` team DTO + `api/ncr.ts:103-110` | `user_display_name` / `is_leader` never serialized → D1 table shows `用户 #id`, leader badge never renders | add to DTO (derive `IsLeader` from `role_in_d8=="leader"`) or drop TS fields + use `role_in_d8` in template |
| WR-05 | `NcrDetailView.vue:326` | audit CSS class matches `step==='AUDIT'` but actual values are `AUDIT-corrective` etc. → styling never applies | `startsWith('AUDIT')` |
| WR-06 | `FishboneDiagram.vue:241-301` | mid/sub-branch endpoints depend only on `level`, not cause id → multiple level-2 causes under one bone render identically stacked/invisible | add per-cause index offset |
| WR-07 | `router.go:262-264` | `GET /ncrs/:id/team` guarded by `ncr:team:write` → viewers (read-only role) get 403 on a read | change to `PermNcrRead` |
| WR-08 | `NcrCauseDialog.vue:68-110` | chained add-cause calls, no tx → partial failure orphans a big-bone with half its children, UI resets to blank | add `POST /ncrs/:id/causes/batch` (single tx), or reload causes on error |
| WR-09 | `required.go:144-148` | dead `init()` self-equality no-op | delete |

---

## Info

| ID | File | Issue |
|----|------|-------|
| IN-01 | `stores/ncr.ts:71-75,135-139` | duplicate snapshot helpers (`beginCauseMutation` == `beginCauseSnapshot`); dedup |
| IN-02 | `DStepFormD1Team/D5Pca/D7Prevent.vue` | `SEED_USERS` hardcoded 3×; extract to `_seed-users.ts` |
| IN-03 | `model/rbac.go:155-162` | indentation drift; `gofmt -l` would flag |
| IN-04 | 8× `DStepForm*.vue` | repeated load/submit/scaffold; extract `useDStepLoader`/`useDStepSubmit` composable + `<DStepShell>` |

---

## Passed / well-done (worth keeping as talking points)

- Route static-segment priority (Pitfall #7) correct — literals before `:step`/`:cid`.
- Attachment `biz_type` hardcoded literal `"ncr"` (no param override) — cross-biz read vector closed.
- D6 verification-record same-batch FK check with nil-batch guard — prevents cross-batch injection.
- `Sign`不可撤销 sentinel checks `SignedByID != nil` first — no double-sign.
- `DeleteCause` orphan guard (`ErrNcrCauseHasChildren`) — rejects non-leaf delete.
- Fishbone 50-node cap aborts with `ErrNcrFishboneTooLarge`.
- State-machine transition table mathematically sound; no illegal jumps.
- NCR-subtree cascade on task delete — safe FK order in one tx.
- Service layer stays free of gin/net/http (`check_layering.sh` will pass).
- Append-only discipline held (rbac/errors/migrate all append, no reshuffle).
- Pure-function extraction (`fishbone-layout.ts`, `ncr-handoff.ts`, `_dstep-helpers.ts`) — no Vue deps, `node --test` loadable.

---

## Recommended fix order (if proceeding to fix)

1. **CR-02** (lockstep integrity — most damaging) + **WR-01** (ownership — security) — backend service discipline
2. **CR-04** (centralize error codes) + **CR-06** (close button) + **CR-05** (D5 due_at) — unblock demo UX
3. **CR-01** (varchar) + **WR-07** (GET team perm) — cheap, one-line each, MySQL/read-correctness
4. **CR-03** (drop entry B) — UI/contract alignment with D-03
5. **CR-07 / WR-02 / WR-03 / WR-08** — consistency/transaction hardening
6. WR-04/05/06 + Info — polish

*Findings independently re-verified 2026-08-09; 7/7 Critical confirmed real against source.*

---

## Fix Outcome (2026-08-09)

**ALL findings addressed:** 7 Critical + 9 Warning + 3 Info fixed (19/19 in scope); only IN-04 (8-file DStepForm refactor) deferred as optional cleanup. Applied as 13 atomic commits, rebased onto a concurrent phase-03 cleanup, fast-forward merged to master (`b2ce30d`). Full per-finding log + independent gate re-verification in **[05-REVIEW-FIX.md](./05-REVIEW-FIX.md)**.

Gates re-run by orchestrator on merged tree (green): `go test ./internal/...` ✓ · `npm run build` (vue-tsc+vite) ✓ · `test:fishbone` 10/10 ✓ · `test:dsteps` 15/15 ✓ · `check_layering.sh` ✓ · CGO cross-compile 44.7 MB ✓. 5 highest-impact fixes spot-checked in source.
