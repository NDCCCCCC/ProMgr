---
phase: 02-board
plan: 01
subsystem: api
tags: [go, gin, gorm, sqlite, rbac, board, kanban, drag-drop]

# Dependency graph
requires:
  - phase: 01-foundation
    provides: BoardColumn + TestTask model, RBAC middleware + actor.CanMutate, service 三层骨架, seed 框架, Gin 路由顺序不变量
provides:
  - "BoardService.GetBoard 聚合 columns + tasks_by_column (D-19 GET /api/v1/batches/:id/board)"
  - "ColumnService: Create / Update / Reorder (全量 array) / DeleteWithMigrate (含空列快速路径 Open Question #4)"
  - "TaskService: Create / Update / MoveTask (D-13 幂等 + D-16 阻塞 + D-18 ownership) / BlockTask (含 other+note 非空) / Unblock / Delete"
  - "BlockReason 7 const + IsValidBlockReason + 中文 labels (D-04~D-06)"
  - "6 新 perm 码 + RolePermissionMatrix 扩 (admin/tester/viewer 三态)"
  - "CodeBlocked=10014 + CodeInvalidBlockReason=10015 + 哨兵 ErrBlocked / ErrInvalidBlockReason"
  - "11 新 endpoint + writeBoardError (D-16 业务错误信封翻译)"
  - "31 service 单测 + 5 handler 集成测试全 PASS"
affects: [02-board (02-02 前端依赖此 API 合约), 03-inspection (同三层 + sentinel 模式参考), 04-materials, 05-ncr]

# Tech tracking
tech-stack:
  added: []  # 无新依赖；纯 Go stdlib + Phase 1 已锁栈
  patterns:
    - "业务错误信封 D-16：sentinel ErrBlocked → handler HTTPError(200, Fail) + envelope.code=10014 (与权限/NotFound 的真 4xx 解耦)"
    - "service 包内 re-export sentinel：var ErrBlocked = service.ErrBlocked 让 handler 用 errors.Is 判别时 import 路径更短"
    - "DeleteWithMigrate 快速路径 guard：taskCount==0 OR migrateToColumnID==0 跳过 dst lookup 避免 ErrRecordNotFound 触发 404"
    - "renumberColumn contiguous renumber：避免长期 10-based gap 耗尽，整列重排为 10/20/30..."
    - "Gin 路由 param-name 一致性约束：同前缀子组必须用同一 param name (batches 用 :id 不能混用 :batch_id)"

key-files:
  created:
    - internal/service/board/board.go
    - internal/service/board/column.go
    - internal/service/board/task.go
    - internal/service/board/block_reasons.go
    - internal/service/board/errors.go
    - internal/service/board/board_test.go
    - internal/service/board/column_test.go
    - internal/service/board/task_test.go
    - internal/handler/board.go
    - internal/handler/board_test.go
  modified:
    - internal/service/errors.go
    - internal/service/iface.go
    - internal/model/rbac.go
    - internal/db/seed.go
    - internal/db/seed_test.go
    - internal/handler/api.go
    - internal/handler/router.go
    - internal/handler/router_test.go
    - internal/handler/handler_rbac_matrix_test.go
    - cmd/server/main.go

key-decisions:
  - "D-16 业务错误信封：ErrBlocked 走 HTTP 200 + code=10014，与权限(403)/NotFound(404) 解耦 —— 前端 axios 拦截器只读 code 字段"
  - "DeleteWithMigrate 快速路径：空列 OR migrate_to_column_id=0 → 跳过 dst lookup 直接 DELETE (02-RESEARCH.md Open Question #4 已 RESOLVED)"
  - "renumberColumn 用 contiguous renumber (10/20/30...) 而非 10-based gap + 中位数插值 —— 简单可测，期望基数 <50 张/列下 O(n) 写穿足够"
  - "MoveTask 校验顺序：path-perm → task 存在 → 幂等(D-13) → 阻塞(D-16) → ownership(D-18) → target column 存在 → 同 batch → renumber"
  - "Phase 2 新增 6 perm 用合并语义：column:create+update 合并到 board:column:write；task:create+update 合并到 board:task:write —— 减少 perm 矩阵复杂度"
  - "Gin 路由 param name 一致性：既有 batches/:id/detail 决定新 routes 必须用 batches/:id/board 而非 batches/:batch_id/board (gin tree.go 限制)"

patterns-established:
  - "service 包内 re-export pattern：子包 var ErrXxx = service.ErrXxx 让 handler import 更短"
  - "DeleteWithMigrate 双路径模式：空快速路径 + 完整事务迁移，是 UI-SPEC § 7 空列 200 语义的保底"
  - "整列 renumber 单事务模式：所有 UPDATE 在一个 tx 内，避免中间态破坏外键约束 (Pitfall 6 规避)"

requirements-completed:
  - BOARD-01
  - BOARD-02
  - BOARD-03
  - BOARD-04
  - BOARD-06
  - BOARD-08
  - BOARD-10
  - BOARD-11
  - BOARD-12

# Metrics
duration: 18min
completed: 2026-08-08
---

# Phase 2 Plan 01: Board Service + Handler Backend Slice Summary

**11 看板 endpoint + 6 新 perm + 双端 RBAC + 业务错误信封 (ErrBlocked → 200+code=10014) + 删列事务迁移 + 空列快速路径，全部 31 service 单测 + 5 handler 集成测试 PASS**

## Performance

- **Duration:** 18 min
- **Started:** 2026-08-08T06:41:14Z
- **Completed:** 2026-08-08T06:59:29Z
- **Tasks:** 3
- **Files modified:** 20 (10 created + 10 modified)

## Accomplishments

- **BoardService.GetBoard** 聚合 columns + tasks_by_column，一次 SQL 查 columns + 一次查 tasks 按 column_id group，避免 N+1 (BOARD-01)
- **ColumnService**：Create / Update / Reorder (全量 array) / **DeleteWithMigrate** (含 D-09 事务迁移 + **空列快速路径** Open Question #4 RESOLVED)
- **TaskService.MoveTask** 完整实现 D-13 幂等 + D-16 阻塞拒收 + D-18 ownership (admin 旁路 / tester 仅自己) + 跨 batch 校验 + 整列 renumber
- **BlockTask** 走 IsValidBlockReason 白名单 + reason=other 强制 note 非空 (D-06)
- **6 新 perm 码** (PermBoard{Read,ColumnWrite,ColumnDelete,TaskWrite,TaskMove,TaskDelete}) append 末尾 + RolePermissionMatrix 三态扩 (admin 14 / tester 10 / viewer 5)
- **CodeBlocked=10014 + CodeInvalidBlockReason=10015** 哨兵 + writeBoardError 翻译 (业务错误 200+code≠0 / 权限+NotFound 真 4xx)
- **11 新 endpoint** 注册 + 11 swag 注释 + main.go BoardAggregate 装配
- **scripts/check_layering.sh PASS**：service/board 不引 gin/net/http
- **CGO_ENABLED=0 GOOS=linux GOARCH=amd64 cross-compile PASS**

## Task Commits

Each task was committed atomically:

1. **Task 1: Board service 层 + 错误码 + 权限码扩** — `6c580e3` (feat)
2. **Task 2: Board service 层单元测试** — `998258b` (test) — 31 PASS
3. **Task 3: Board handler 层 + RBAC 矩阵单测 + cmd/server 注入** — `a22680e` (feat)

**Plan metadata:** (this commit, docs)

## Files Created/Modified

### Created (10)
- `internal/service/board/board.go` — BoardService.GetBoard 聚合 + ColumnWithTasks DTO
- `internal/service/board/column.go` — ColumnService (Create/Update/Reorder/DeleteWithMigrate 含空列快速路径 guard)
- `internal/service/board/task.go` — TaskService (Create/Update/MoveTask/BlockTask/UnblockTask/Delete + renumberColumn)
- `internal/service/board/block_reasons.go` — BlockReason 7 const + AllBlockReasons + IsValidBlockReason + 中文 BlockReasonLabels
- `internal/service/board/errors.go` — re-export ErrBlocked / ErrInvalidBlockReason
- `internal/service/board/board_test.go` — 5 测试 (SeededBatch + Empty + NoPerm + BatchNotFound + ViewerCanRead)
- `internal/service/board/column_test.go` — 11 测试 (CreateColumn + NotAdmin + Update + ReorderColumns + ReorderColumns_NotAdmin + DeleteColumnMigrate_Empty + DeleteColumnEmptyNoMigrate + DeleteColumnNonEmptyZeroMigrate + NonEmpty + Rollback + Validation + NotAdmin)
- `internal/service/board/task_test.go` — 13 测试 (CreateTask + NotAdmin + MoveTask + Idempotent + BlockedRejected + Ownership + AdminBypass + CrossBatchRejected + BlockTask + OtherRequiresNote + InvalidReason + UnblockTask + DeleteTask + DeleteTask_NotAdmin)
- `internal/handler/board.go` — 11 endpoint handler + columnDTO + taskDTO + writeBoardError
- `internal/handler/board_test.go` — 5 集成测试 (RBAC 矩阵 + D-16 BLOCKED 信封 + D-18 ownership 403 + D-09 删非空列迁移 + 空列快速路径)

### Modified (10)
- `internal/service/errors.go` — +CodeBlocked=10014 +CodeInvalidBlockReason=10015 +ErrBlocked +ErrInvalidBlockReason
- `internal/service/iface.go` — Deps 增 Board any 字段
- `internal/model/rbac.go` — +6 perm const + AllPermCodes append 末尾 + RolePermissionMatrix 扩
- `internal/db/seed.go` — permDescriptions +6 中文行
- `internal/db/seed_test.go` — Phase 1 hardcoded perm counts 同步 (8→14 / 18→29)
- `internal/handler/api.go` — BoardAggregate struct + API.Board 字段 + NewAPI 4 参数
- `internal/handler/router.go` — +11 路由 (batches 子组 +3 / columns 组 +3 / tasks 组 +5)
- `internal/handler/router_test.go` — NewAPI 3 参 → 4 参 (传 nil board)
- `internal/handler/handler_rbac_matrix_test.go` — newMatrixRouter 装配 BoardAggregate
- `cmd/server/main.go` — 装配 boardSvc 三个 service + NewAPI 4 参数

## Decisions Made

1. **D-16 业务错误信封具体落点**：ErrBlocked 走 HTTPError 之外的新通道（用 `Fail(c, CodeBlocked, msg)` 写 200 + envelope），handler 的 writeBoardError 用 errors.Is 判别。这与 Phase 1 ErrProductInactive (走 Fail) 同模式，但 D-16 的语义更明确——「业务上不可移动」而非「资源状态不允许」。
2. **空列快速路径触发条件**：`taskCount == 0 OR migrateToColumnID == 0`。两者合并到一个 guard，简化调用方决策（前端列空时可不传 migrate_to_column_id）。
3. **renumberColumn 选 contiguous renumber**（每次拖动整列重排 10/20/30...）而非 10-based gap + 中位数插值。在期望基数 <50 张/列下，整列 UPDATE 是 O(n) 简单可测；中位数方案需要处理浮点精度与 gap 耗尽的退化路径，复杂度高。
4. **gin 路由 param-name 一致性约束**：既有 `batches/:id/detail` 决定新 routes 必须用 `batches/:id/board` 而非 `batches/:batch_id/board`，否则 gin tree.go 在注册时 panic。@Router swag 注释仍写 `{batch_id}` 保持 OpenAPI 语义清晰。

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Phase 1 seed_test.go 硬编码 perm 计数与 Phase 2 扩展冲突**
- **Found during:** Task 3 验证（go test ./... 全跑）
- **Issue:** Phase 1 `TestSeedIdempotent` 期望 30 行（4+8+18），`TestSeedRolePermissionMatrix` 期望 admin=8/tester=6/viewer=4。Task 1 把 perm 从 8 扩到 14，role-perm 从 18 扩到 29，Phase 1 测试直接挂掉。
- **Fix:** 同步两个测试期望值：30→47, 8→14, 18→29, admin 8→14, tester 6→10, viewer 4→5。语义与 plan 明确写的「perm 数从 8 涨到 14」一致。
- **Files modified:** `internal/db/seed_test.go`
- **Verification:** `go test ./internal/db/... -count=1` PASS
- **Committed in:** `a22680e` (Task 3 commit)

**2. [Rule 3 - Blocker] Gin 路由 param-name 冲突：batches 子组不能混用 :id 与 :batch_id**
- **Found during:** Task 3 集成测试首次运行
- **Issue:** 按 plan 文字 `GET /api/v1/batches/:batch_id/board` 注册时 gin 在 `tree.go:247` panic 「':batch_id' conflicts with existing wildcard ':id'」——因为 Phase 1 已注册 `batches/:id/detail`。
- **Fix:** 把 3 个 batches 子路由的 `:batch_id` 改为 `:id`，对应 handler 内 `c.Param("batch_id")` 改为 `c.Param("id")`。@Router swag 注释仍写 `{batch_id}` 保持 OpenAPI 语义。
- **Files modified:** `internal/handler/router.go`, `internal/handler/board.go` (HandleGetBoard / HandleCreateColumn / HandleReorderColumns)
- **Verification:** `go test ./internal/handler/... -count=1` PASS（5 个 board 集成测试全过）
- **Committed in:** `a22680e` (Task 3 commit)

---

**Total deviations:** 2 auto-fixed (1 Rule 1 bug, 1 Rule 3 blocker)
**Impact on plan:** 两处都是 plan 文字与既有 Phase 1 约束的局部冲突，影响范围限定在 4 个文件、10 行内。无架构变更、无新增依赖、无 scope creep。

## Issues Encountered

None — except the two auto-fixed items above, plan executed exactly as written. All Phase 2 D-04 / D-09 / D-13 / D-16 / D-18 invariants have explicit test coverage in either service-layer or handler-layer tests.

## User Setup Required

None — no external service configuration required. Phase 2 backend slice uses only Phase 1 已锁栈（Go stdlib + gin + gorm + glebarez/sqlite），无新依赖。

## Next Phase Readiness

**Ready for 02-02** (frontend Board core):
- 所有 11 endpoint 合约锁定在 `02-CONTEXT.md` D-19/D-20，前端可直接对照本 plan 的 DTO 实现 axios 封装
- 业务错误信封约定（ErrBlocked → 200 + code=10014）已落点，前端 axios 拦截器可据此弹 toast
- BLOCKED 信封字段（code/message）已在 `TestMoveBlockedTaskReturns200_CODE_BLOCKED` 集成测试中验证
- seed 数据（4 列 + 8 tasks，含 1 blocked）已就位，前端启动即可演示

**Ready for 02-03** (UI-SPEC visual):
- 后端返回的 BoardColumn.IsTerminal / WipLimit 字段直接供前端 WIP 软警告计算（D-14）
- Task.IsBlocked / BlockReason / BlockNote 字段直接供前端阻塞卡视觉（D-15）

**未在 02-01 完成的事项**（按 plan 设计，留给后续 wave）：
- BOARD-05（前端乐观更新 + 失败回滚）→ 02-02 Pinia store
- BOARD-07（阻塞卡视觉）→ 02-02/02-03
- BOARD-09（WIP 软警告）→ 02-02/02-03

**Blockers / concerns:** None. 所有 plan-level 验证（service 单测 / handler 集成 / layering / cross-compile / Phase 1 不退化）PASS。

## Self-Check: PASSED

**Files created (10/10 FOUND):**
- internal/service/board/{board,column,task,block_reasons,errors}.go ✓
- internal/service/board/{board,column,task}_test.go ✓
- internal/handler/{board,board_test}.go ✓

**Commits (3/3 FOUND):**
- 6c580e3 (feat: service layer) ✓
- 998258b (test: 31 service unit tests) ✓
- a22680e (feat: handler + RBAC matrix + main wiring) ✓

**Plan-level verification re-run:**
- `go test ./internal/service/board/... ./internal/handler/... -count=1` → PASS (ok board 3.176s, ok handler 0.649s)
- `bash scripts/check_layering.sh` → PASS (service/model/db 全干净)
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...` → exit 0 (cross-compile OK)
- Phase 1 全部测试不退化（`go test ./... -count=1` 全 ok，包括 internal/db 的修正后 seed 测试）
