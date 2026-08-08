---
phase: 02-board
slug: validation
created: 2026-08-08
source: research/02-RESEARCH.md § Validation Architecture
nyquist_enabled: true
---

# Phase 2 — Validation Strategy

> Derived from `.planning/phases/02-board/02-RESEARCH.md` § Validation Architecture (lines 1559–1625). Drives Dimension 8 (verification-before-completion).

## Test Framework

| Property | Value |
|----------|-------|
| Backend framework | Go `testing` stdlib + `github.com/stretchr/testify` (Phase 1 in use) |
| Backend config | None; tests co-located with service/handler |
| Backend quick run | `go test ./internal/service/board/... ./internal/handler/... -short -count=1` |
| Backend full run | `go test ./... -count=1` |
| Frontend framework | None (no Vitest in Phase 2; manual UI smoke only) |
| E2E smoke | `make build && make cross-build` + browser smoke across admin / tester / viewer roles |

## Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | Wave 0? |
|--------|----------|-----------|-------------------|---------|
| BOARD-01 | GetBoard aggregates columns + tasks | unit + integration | `go test ./internal/service/board/... -run TestGetBoard -v` | ❌ |
| BOARD-02 | admin CRUD column; tester/viewer path-level 403 | integration | `go test ./internal/handler/... -run TestRBACMatrixOnBoard -v` | ❌ |
| BOARD-03 | Column header horizontal reorder persists | unit + integration | `go test ./internal/service/board/... -run TestReorderColumns -v` | ❌ |
| BOARD-04 | Card cross-column move + intra-column reorder persists | unit + integration | `go test ./internal/service/board/... -run TestMoveTask -v` | ❌ |
| BOARD-05 | Failure rollback idempotent + opID guard | unit (FE manual) | `go test ./internal/service/board/... -run TestMoveTaskIdempotent -v` | ❌ |
| BOARD-06 | Block marker with 6 reasons + "other" forces non-empty note | unit | `go test ./internal/service/board/... -run TestBlockTask -v` | ❌ |
| BOARD-07 | Blocked card visual (frontend manual) | manual smoke | Browser | — |
| BOARD-08 | Backend rejects PATCH /move for `is_blocked=true` | integration | `go test ./internal/service/board/... -run TestMoveBlockedTaskRejected -v` | ❌ |
| BOARD-09 | WIP soft warning (frontend manual) | manual smoke | Browser | — |
| BOARD-10 | Delete non-empty column transactional migration | integration (panic injection) | `go test ./internal/service/board/... -run TestDeleteColumnMigrateRollback -v` | ❌ |
| BOARD-11 | Tester ownership: cross-user PATCH /move → 403 | integration | `go test ./internal/service/board/... -run TestMoveTaskOwnership -v` | ❌ |
| BOARD-12 | admin + tester createTask / updateTask | integration | `go test ./internal/handler/... -run TestRBACMatrixOnTasks -v` | ❌ |
| ENG-01 | service layer does NOT import gin/net/http | smoke | `bash scripts/check_layering.sh` | ✓ (Phase 1) |
| ENG-02 | Core business rules (blocked/ownership/idempotent) have unit tests | covered above | above | ❌ |

## Sampling Rate

- **Per task commit**: `go test ./internal/service/board/... ./internal/handler/... -short -count=1`
- **Per wave merge**: `go test ./... -count=1`
- **Phase gate**: above + `make swagger && make build && make cross-build` + 3-role browser manual smoke (admin/tester/viewer each perform: drag card, block card, attempt forbidden action)

## Wave 0 Gaps (must exist before any plan task is `done`)

- [ ] `internal/service/board/board.go` — `GetBoard` aggregation
- [ ] `internal/service/board/column.go` — `CreateColumn` / `UpdateColumn` / `DeleteWithMigrate` / `ReorderColumns`
- [ ] `internal/service/board/task.go` — `CreateTask` / `UpdateTask` / `MoveTask` / `BlockTask` / `UnblockTask`
- [ ] `internal/service/board/errors.go` — `ErrBlocked` sentinel
- [ ] `internal/service/board/block_reasons.go` — const + `IsValidBlockReason`
- [ ] `internal/service/board/column_test.go` — TestCreateColumn / TestUpdateColumn / TestDeleteColumnMigrate / TestDeleteColumnMigrateRollback (panic injection) / TestReorderColumns
- [ ] `internal/service/board/task_test.go` — TestCreateTask / TestMoveTask / TestMoveTaskIdempotent / TestMoveBlockedTaskRejected / TestMoveTaskOwnership / TestBlockTask
- [ ] `internal/service/board/board_test.go` — TestGetBoard (empty batch + seeded batch)
- [ ] `internal/handler/board.go` — 8 endpoints
- [ ] `internal/handler/board_test.go` — TestRBACMatrixOnBoard (admin/tester/viewer × 8 endpoints) + TestMoveBlockedTaskReturns200_CODE_BLOCKED (business error envelope)
- [ ] `internal/handler/router.go` — extend `/batches/:id/board` + `/columns` + `/tasks` groups (no route-order regression)
- [ ] `internal/model/rbac.go` — add 4 perm codes + matrix entries
- [ ] `internal/service/errors.go` — add `CodeBlocked = 10014` + `ErrBlocked`
- [ ] `web/src/api/board.ts` — 11 endpoint wrappers + BlockReason labels
- [ ] `web/src/stores/board.ts` — snapshot/restore + opID + 7 actions
- [ ] `web/src/views/BoardView.vue` — two-layer vuedraggable + block/WIP visual + delete-column modal + create/edit/block dialogs
- [ ] `web/src/views/BoardColumnEditDialog.vue` — admin column edit
- [ ] `web/src/views/BoardColumnDeleteDialog.vue` — admin delete-with-migrate confirmation
- [ ] `web/src/views/BoardTaskEditDialog.vue` — admin+tester task create/edit
- [ ] `web/src/views/BoardTaskBlockDialog.vue` — admin+tester block-reason selection
- [ ] `web/src/views/BatchDetailView.vue` — add `<el-tabs>` with 3 tabs (overview / board / inspection)

## Validation Notes for Executor

- All service-layer tests must use **dependency-free** context (no gin context) — Dimension 8 evidence of `ENG-01` invariant.
- `TestDeleteColumnMigrateRollback` must inject a panic between UPDATE and DELETE inside the transaction to prove atomic rollback. Use `defer recover()` + assert no rows migrated in DB after.
- `TestMoveTaskIdempotent` must call PATCH /move twice with identical payload and assert the second call returns 200 without writing (no UpdatedAt delta on the row).
- `TestMoveBlockedTaskRejected` must PATCH /move on an `is_blocked=true` task and assert the error envelope `code=BLOCKED` (not `code=FORBIDDEN`).
- `TestMoveTaskOwnership` must: tester A logs in, attempts to PATCH /move on tester B's task → assert HTTP 403 + sentinel `ErrForbidden`.
- Frontend smoke (manual): in browser, as tester1, attempt to drag a card where `assignee_id == tester2.user_id` → drag handle MUST NOT appear (or be `cursor: not-allowed`). Network tab must show no PATCH /move fired.

---

*Phase 2 Validation Strategy — derived from research, gates Dimension 8*