# Phase 5 (NCR/8D) — Code Review Fix Outcome

**Fixed:** 2026-08-09
**Scope:** all 7 Critical + 9 Warning + 3 Info (IN-01/02/03); IN-04 deferred
**Applier:** gsd-code-fixer agent (13 atomic commits) → **independently re-verified by orchestrator**
**Final HEAD:** `b2ce30d`

---

## Summary

| Severity | In scope | Fixed | Skipped |
|----------|----------|-------|---------|
| Critical | 7 | 7 | 0 |
| Warning | 9 | 9 | 0 |
| Info | 3 (IN-01/02/03) | 3 | 1 (IN-04) |
| **Total** | **19** | **19** | **1** |

## Per-finding fix log (commit → master)

| ID | Commit | Fix |
|----|--------|-----|
| CR-01 | `406cad0` | `NcrStep.Step` varchar(4)→varchar(48) + comment (SQLite ignores length, MySQL strict) |
| CR-02 / WR-01 / WR-03 | `d091fe1` | `Service.SaveStep` (whitelist {D1..D8} + D-26 ownership + tx validate-before-complete/rollback); `assertCanMutate` on 9 writes; `Close` sinks inside same tx |
| WR-02 | `4815c6b` | `SinkToLibrary` precondition = `validateD3` (stock/wip/shipped); UNIQUE-conflict re-query (race-safe idempotency) |
| CR-07 | `7e5fd89` | `CreateFromRecord` regenerates + retries once on UNIQUE conflict |
| WR-04 | `be712e1` | teamMemberDTO serializes `user_display_name` (Preload User) + `is_leader` (from role_in_d8) |
| WR-07 / WR-09 / IN-03 | `b12b65a` | GET team → `PermNcrRead`; dead `init()` removed; `gofmt rbac.go` |
| CR-04 | `437742a` | `NCR_CODES` const in api/ncr.ts (single source from errors.go); 5 components corrected |
| CR-05 | `33acf7c` | `NcrStep.DueAt`; SaveStep/handler/DTO persist due_at; D5 form sends/reloads it |
| WR-08 | `c734910` | NcrCauseDialog reloads causes from server on partial failure + explicit warning |
| CR-06 | `1085914` | `canCloseNow` → `status === 'corrective'` (fixes `!x===false` precedence) |
| CR-03 | `209f78b` | dropped dead entry B; 5 auto-carried fields always disabled (D-03); warning when no handoff |
| WR-05 / WR-06 | `224a38d` | audit class via `startsWith('AUDIT')`; fishbone `causeEnd(cat,c,idx)` per-cause index offset |
| IN-01 / IN-02 | `b2ce30d` | removed dup `beginCauseSnapshot`; extracted `_seed-users.ts` |

**Skipped — IN-04** (extract `useDStepLoader`/`useDStepSubmit` + `<DStepShell>` across 8 DStepForm*.vue): large 8-file refactor, explicitly out of fix-task scope; recommend a dedicated cleanup pass. No correctness impact.

## Independent verification by orchestrator (2026-08-09)

Re-ran all global gates against the merged tree (not trusting the agent's self-report):

| Gate | Result |
|------|--------|
| `git log` 13 fix commits on master, HEAD `b2ce30d` | ✅ |
| `git worktree list` clean (no leftover temp worktrees) | ✅ |
| `go build ./...` | ✅ clean |
| `go test ./internal/... -count=1` | ✅ all ok (incl ncr, handler, db) |
| `npm run build` (= `vue-tsc --noEmit && vite build`) | ✅ PASS (only pre-existing chunk-size warning) |
| `npm run test:fishbone` | ✅ 10/10 |
| `npm run test:dsteps` | ✅ 15/15 |
| `bash scripts/check_layering.sh` | ✅ PASS (service gin/net-http-free) |
| `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` | ✅ 44,715,471 bytes |

### Spot-check (5 highest-impact fixes confirmed in source)
- CR-01: `internal/model/ncr.go:121` → `gorm:"type:varchar(48)..."` ✓
- CR-02: `internal/service/ncr/service.go:561` → `func (s *Service) SaveStep(...)` ✓
- CR-04: `web/src/api/ncr.ts:72` → `export const NCR_CODES = {...}` ✓
- CR-06: `NcrStatusMachine.vue:77` → `canCloseNow = computed(() => !!props.ncr && props.ncr.status === 'corrective')` ✓
- WR-01: `assertCanMutate` call sites = causes.go×4 + ica_scope.go×4 + service.go×1 = 9 ✓

## Merge-note

A concurrent phase-03 review-cleanup (`04beebf`/`b3b2e96`) landed on master during the fix run; the 13 NCR fix commits were rebased onto it (no file overlap with phase-03 files), re-verified green, then fast-forward merged. No worktree/branch residue (`git worktree list` clean).

---

*Phase 5 review findings fully addressed; IN-04 deferred as optional cleanup. All gates green on merged tree.*
