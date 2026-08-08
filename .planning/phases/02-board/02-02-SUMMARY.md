---
phase: 02-board
plan: 02
subsystem: frontend-board
tags: [vue3, pinia, vuedraggable, element-plus, board, kanban, optimistic-update, rbac]
requires: [02-01]
provides: [BoardView, board-store, board-api-client, 4-board-dialogs, BatchDetailView-tabs]
affects: [web/dist]
tech-stack:
  added:
    - vuedraggable@4.1.0 (exact pin, D-21)
    - sortablejs@1.15.7 (exact pin, vuedraggable peer)
  patterns:
    - 双层 vuedraggable（外层 group=columns 横拖 + 内层 group=cards 纵跨拖）
    - Pinia setup store + 模块作用域 snapshot/opCounter 守卫（D-10/D-11/D-12）
    - vuedraggable :list 直接 mutate store 数组 + @start 拍 pre-drag snapshot + @end 修正字段并 PATCH（零延迟乐观更新）
    - SortableJS :filter + :prevent-on-filter + @mousedown.stop.prevent 双重阻塞防御（PITFALLS #5）
    - 业务错误信封 D-16 由 axios 拦截器统一弹 toast（store 不重复弹）
key-files:
  created:
    - web/src/api/board.ts
    - web/src/stores/board.ts
    - web/src/composables/useBlockReasons.ts
    - web/src/views/BoardView.vue
    - web/src/views/BoardColumnEditDialog.vue
    - web/src/views/BoardColumnDeleteDialog.vue
    - web/src/views/BoardTaskEditDialog.vue
    - web/src/views/BoardTaskBlockDialog.vue
  modified:
    - web/package.json
    - web/src/views/BatchDetailView.vue
decisions:
  - D-10/D-11/D-12（snapshot/零延迟/失败回滚）落 stores/board.ts beginMove+moveTask + beginReorder+commitReorder
  - D-13（后端幂等）前端不重复校验，store.moveTask 同位同序直返
  - D-15（阻塞视觉）02-02 用 grayscale(0.6) opacity(0.85) + cursor:not-allowed，02-03 替换为 ANSI tokens
  - D-16（业务错误信封）axios 拦截器统一处理，store catch 不重复弹 ElMessage
  - D-21（vuedraggable@next 4.1.0 + sortablejs 1.15.7 exact pin）落 package.json
metrics:
  duration: 12 min
  tasks: 3
  files: 9
  completed: 2026-08-08
---

# Phase 2 Plan 02: 看板前端核心（Pinia store + 双层 vuedraggable + 4 dialog）Summary

在 02-01 后端就绪的基础上，把 Pinia store + 双层 vuedraggable + 乐观更新失败回滚 + 阻塞卡视觉 + 4 dialog 全部接通；admin/tester/viewer 三角色可在浏览器实际拖动看板，演示完整 RBAC + 阻塞语义。BatchDetailView 加 3 tab（概览/看板/检验），看板 tab 切换时按需 mount BoardView。

## 11 字段对接表（前端 store 路径 / 后端 API / 涉及的 D-XX 决策）

| # | 业务能力 | 前端 store / view 路径 | 后端 API（02-01） | 涉及 D-XX |
|---|---------|----------------------|------------------|-----------|
| 1 | 拉取完整看板 | `board.fetchBoard(batchId)` → `columns` ref | `GET /batches/:id/board` → `{columns:[ColumnWithTasks]}` | D-19 BOARD-01 |
| 2 | 新建列 | `board.createColumn(batchId, payload)` | `POST /batches/:id/columns` | D-19 BOARD-02 |
| 3 | 修改列 | `board.updateColumn(colId, payload)` | `PATCH /columns/:id` | D-19 BOARD-02 |
| 4 | 列头横拖重排 | `board.beginReorder()` (@start) + `board.commitReorder()` (@change) → PATCH `{items:[{column_id,sort_order}]}` | `PATCH /batches/:id/columns/reorder` | D-19 / D-23 BOARD-03 |
| 5 | 删列（含空列快速路径） | `board.deleteColumnWithMigrate(colId, migrateTo)` — migrateTo=0 走空列分支 | `DELETE /columns/:id` body `{migrate_to_column_id}` — 0=快速路径，>0=事务迁移 | D-09 / D-19 BOARD-10 + RESEARCH Open Q #4 |
| 6 | 创建工单 | `board.createTask(colId, payload)` | `POST /columns/:id/tasks` | D-20 BOARD-12 |
| 7 | 修改工单 | `board.updateTask(taskId, payload)` | `PATCH /tasks/:id` | D-20 BOARD-12 |
| 8 | 移动工单（拖拽） | `board.beginMove()` (@start) + `board.moveTask(taskId, targetColId, newSort)` (@end) → PATCH | `PATCH /tasks/:id/move` body `{column_id,sort_order}` | D-13 / D-16 / D-18 / D-20 BOARD-04/05/08/11 |
| 9 | 标记阻塞 | `board.blockTask(taskId, reason, note?)` | `POST /tasks/:id/block` body `{reason,note}` | D-04~D-06 BOARD-06 |
| 10 | 解除阻塞 | `board.unblockTask(taskId)` | `DELETE /tasks/:id/block` | D-20 BOARD-06 |
| 11 | 删除工单 | `board.deleteTask(taskId)` | `DELETE /tasks/:id` | D-20 BOARD-12 |

**字段对齐**：`api/board.ts` 的 `Task` 接口严格对齐 `model.TestTask` 的 GORM JSON 标签 —— `product_model` / `description` / `block_reason` / `block_note` 为 `string`（后端空串而非 null），`assignee_id` 为 `number | null`（对应 `*uint`），`priority` 为 `'low'|'normal'|'high'|'urgent'`（对应 `model.TaskPriority`）。`Column` 对齐 `board.ColumnWithTasks`。

## 验证结果

| 项目 | 命令 | 结果 |
|------|------|------|
| 依赖落地 | `node -e "...require(.../version)"` | vuedraggable 4.1.0 / sortablejs 1.15.7 exact ✓ |
| TypeScript 严格 | `cd web && npx vue-tsc --noEmit` | 0 errors（3 task 各过一次）✓ |
| 生产构建 | `cd web && npm run build` | PASS（11.17s；BatchDetailView chunk 207KB 含 BoardView+vuedraggable+sortablejs+4 dialogs）✓ |

## Tasks 执行

| Task | 名称 | Commit | 关键文件 |
|------|------|--------|---------|
| 1 | npm 依赖 + api/board.ts + Pinia store + composable | `ecf1411` | web/package.json, web/src/api/board.ts, web/src/stores/board.ts, web/src/composables/useBlockReasons.ts |
| 2 | BoardView 双层 vuedraggable + 4 dialog + 阻塞/WIP 视觉 | `dfcc301` | web/src/views/BoardView.vue + 4 BoardXxxDialog.vue, web/src/stores/board.ts (refactor) |
| 3 | BatchDetailView 3 tabs + 计数 badge + 按需 mount + 构建 | （本 commit） | web/src/views/BatchDetailView.vue |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] reorderColumns 请求体包装为 {items}**
- **Found during:** Task 1（对照后端 handler 实现）
- **Issue:** RESEARCH § Example 5 的 `reorderColumns` 示例把 payload 当裸数组 `http.patch(..., payload)` 发送，但后端 `reorderColumnsRequest` 期望 `{items: [{column_id, sort_order}]}`（见 internal/handler/board.go:168-170）。裸数组会触发 `binding:"required"` 失败 → code=10003。
- **Fix:** `api/board.ts` 的 `reorderColumns(batchId, payload)` 内部包成 `{items: payload}` 发送；调用方（store）仍传数组。
- **Files modified:** web/src/api/board.ts
- **Commit:** ecf1411

**2. [Rule 1 - Bug] Task 接口字段类型对齐后端真实序列化**
- **Found during:** Task 1（对照 model.TestTask + GetBoard 聚合返）
- **Issue:** PLAN 的 Task 接口把 `product_model?` / `description?` / `block_reason?` / `block_note?` 标为可选、`assignee_id?: number`。但 GetBoard 直接序列化 `model.TestTask`（非 taskDTO），这些字段是 `string`（空串而非 undefined/null），`assignee_id` 是 `*uint`（JSON `number | null`）。若按可选写，模板里 `t.block_note ? ... : ''` 在严格模式下会触发 string|undefined 类型不匹配。
- **Fix:** Task 接口改为 `product_model: string` / `description: string` / `block_reason: string` / `block_note: string` / `assignee_id: number | null`，与后端 wire format 一致；vue-tsc 0 errors 通过。
- **Files modified:** web/src/api/board.ts
- **Commit:** ecf1411

**3. [Rule 1 - Bug] moveTask/reorderColumns 改为 begin/commit 模式**
- **Found during:** Task 2（设计双层 vuedraggable 接线时）
- **Issue:** PLAN 的 Pattern 3 `moveTask` 在函数内做「snapshot → 本地移动数组 → PATCH」。但 vuedraggable 的 `:list="col.tasks"` / `v-model="colList"` 绑定会在拖拽过程中**直接 mutate** store 数组（这是零延迟乐观更新的来源）。若 moveTask 再做一次「从旧列移除→加到目标列」，会造成数组双移（task 在目标列出现两次）。同理 reorderColumns 的列重排也是 vuedraggable 先 mutate。
- **Fix:** store 改为 begin/commit 模式：
  - `beginMove()` / `beginReorder()` 在 draggable 的 `@start` 事件拍下 pre-drag snapshot（深拷 columns）
  - `moveTask(taskId, targetColId, newSort)` / `commitReorder()` 在 `@end`/`@change` 时调用，此时 vuedraggable 已移好数组，函数只负责：(a) 修正 `task.column_id`/`sort_order` 字段；(b) 按 sort_order 重排目标列；(c) opCounter++ + myOp 守卫；(d) async PATCH；(e) 失败时若 myOp===opCounter 用 pre-drag snapshot 复位
  - 同时修正 `onTaskDrop` 用 `evt.to.dataset.columnId` 派生目标列（而非闭包里的 `col.id`），解决跨列拖拽时 `@end` 在源列 draggable 触发导致 targetColId 错误的 PITFALLS #7 类问题
- **Files modified:** web/src/stores/board.ts, web/src/views/BoardView.vue
- **Commit:** dfcc301

**4. [Rule 2 - Critical] onTaskDrop 派生目标列 ID 用 DOM（evt.to.dataset）而非闭包**
- **Found during:** Task 2（BoardView onTaskDrop 实现）
- **Issue:** PLAN 的示例 `@end="(e) => onTaskDrop(col.id, e)"` 把闭包里的 `col.id` 当 targetColId。但 SortableJS 的 `end` 事件在**源**列表的 Sortable 实例上触发，闭包 col.id 是源列 ID —— 跨列拖拽时会把工单 PATCH 回源列。
- **Fix:** 内层 draggable 加 `:data-column-id="col.id"`，`onTaskDrop` 用 `evt.to.dataset.columnId`（evt.to 是接收方列表 DOM）派生真实目标列；带 `closest('[data-column-id]')` fallback。
- **Files modified:** web/src/views/BoardView.vue
- **Commit:** dfcc301

## Known Stubs

| Stub | 文件 / 行 | 原因 | 何时解决 |
|------|----------|------|---------|
| KPI sub-row 用简化填充条（单色绿/橙） | web/src/views/BoardView.vue `fillWidth` + `.kpi-fill-bar` | 02-02 不做 UI-SPEC 像素级视觉（ANSI tokens / IBM Plex / 4 档颜色阈值） | 02-03 用 `_tokens.css` + `--ansi-green/amber/red-600` 替换 |
| 阻塞卡视觉用 `grayscale(0.6) opacity(0.85)` 单层 | web/src/views/BoardView.vue `.card--blocked` | 02-02 不做对角线 hatch 纹理 + P2 chip override | 02-03 加 `::before` hatch + `.card--blocked .priority-chip` ANSI red override |
| 检验 tab 用 `el-empty` 占位 | web/src/views/BatchDetailView.vue inspection tab | Phase 3 实现 INSP-* | Phase 3 |
| 批次负责人/创建时间显示 owner_id 数字（非用户名） | web/src/views/BatchDetailView.vue 概览 | 后端 BatchDetailData 暂无 user resolver；Phase 1 既有行为 | 后续阶段补 user 聚合 |

这些 stub 不阻塞 02-02 的核心目标（拖拽看板 + 阻塞 + 删列 + RBAC 三角色演示），02-03 专门处理 UI-SPEC 像素级视觉。

## Threat Flags

无新增安全相关面（02-02 纯前端；所有 RBAC/ownership/blocked 校验由 02-01 后端 service 层强制，前端 v-perm 仅 UX）。前端 `canDragTask`/`canDragColumn` 是 UX gate，非授权依据 —— 后端 `middleware.RequirePerm` + service `actor.CanMutate` + `ErrBlocked` 兜底（02-01 已测）。

## Self-Check: PASSED

- 文件存在性：
  - FOUND: web/src/api/board.ts
  - FOUND: web/src/stores/board.ts
  - FOUND: web/src/composables/useBlockReasons.ts
  - FOUND: web/src/views/BoardView.vue
  - FOUND: web/src/views/BoardColumnEditDialog.vue
  - FOUND: web/src/views/BoardColumnDeleteDialog.vue
  - FOUND: web/src/views/BoardTaskEditDialog.vue
  - FOUND: web/src/views/BoardTaskBlockDialog.vue
  - FOUND: web/src/views/BatchDetailView.vue
- Commit 存在性：
  - FOUND: ecf1411 (Task 1)
  - FOUND: dfcc301 (Task 2)
  - Task 3 commit: 本 commit（见 git log）
- 验证命令：
  - vue-tsc --noEmit: 0 errors（3 次过）
  - npm run build: PASS

## TDD Gate Compliance

不适用 —— 本计划 `type: execute` 且 `tdd` 未设；MVP+TDD RED-commit gate 未激活（TDD_MODE=false）。验证以 `vue-tsc --noEmit`（0 errors）+ `npm run build`（PASS）为准，无单测要求。
