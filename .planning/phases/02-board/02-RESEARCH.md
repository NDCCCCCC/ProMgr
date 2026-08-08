# Phase 2: Board - Research

**Researched:** 2026-08-08
**Domain:** 试制批次看板（双层拖拽 + 乐观更新失败回滚 + `is_blocked` 正交维度 + WIP 软警告 + 删列事务化迁移）
**Confidence:** HIGH（架构不变量与 D-01~D-24 已锁；vuedraggable@next 4.1.0 / Element Plus 2.10.x / Pinia 2.3.x 栈稳定；Vue 3 拖拽坑已由 PITFALLS.md #7 锁定）

---

<user_constraints>
## User Constraints (from 02-CONTEXT.md)

### Locked Decisions

**入口位置**
- D-01：Board 作为 BatchDetailView 内 tab（不另起路由），三 tab 顺序为 概览 / 看板 / 检验
- D-02：Tab 顺序固定：概览（默认落地）→ 看板（拖拽演示主舞台）→ 检验（占位）
- D-03：tab 头部带计数 badge（工单数 / 异常数），复用 Phase 1 batch detail 聚合

**Block 原因管理**
- D-04：Block 原因 Go 端硬编码枚举（不复用 `dict_defect_categories` / 不另起 `dict_block_reasons` 表），与 `TaskPriority` 同模式（DB 字段 `varchar(64)` 存枚举字符串）
- D-05：6 项 const：`equipment_borrowed` / `calibration` / `awaiting_sample` / `material` / `supplier` / `customer`
- D-06：第 7 项「其他」走 `block_note`（已存在字段）free text，选中「其他」时 textarea 显示，提交强制非空

**删列卡片迁移**
- D-07：弹确认 modal（不自动迁移、不 inline 转移），含原列名 + 待迁移工单数 + 目标列下拉 + 危险提示
- D-08：modal 目标列下拉默认选中 `sort_order` 最小的可接受列（`is_terminal=false` 且非当前列），实时从 batch 全量列里过滤
- D-09：后端 service 事务内两步：a) 待删列全部工单 `UPDATE` 到目标列 `column_id`（按目标列末尾追加 `sort_order = max + 10`）；b) `DELETE` 列；事务保证两步都成或都败

**乐观更新与失败回滚**
- D-10：Pinia store 拖拽 drop 触发时深拷贝 `boardSnapshot`，失败回滚用
- D-11：Drop 时**零延迟本地落位** + 同时 Promise 链上发起 PATCH；失败时 `ElMessage.error` + `boardSnapshot` 复位 + `<TransitionGroup>` 弹回动画
- D-12：拖拽过程中**不**做实时 PATCH，仅本地 store 变；只有 drop 才落定（BOARD-05「零等待」）
- D-13：后端 service 校验幂等：相同 `(column_id, sort_order)` 的 PATCH 直接返 200 + 不写库

**WIP 软警告**
- D-14：WIP 仅 UI 软警告（列头计数 > WIP 上限时变橙色 + 告警图标），**不**做后端硬拒绝；`ErrWipExceeded` 哨兵保留扩展位

**阻塞卡视觉与不可拖**
- D-15：阻塞卡视觉：a) 卡片底色变灰（`filter: grayscale(0.6)` 或 el-card 自定义类）；b) 左上角 `<el-tooltip>` 锁图标 + 阻塞原因；c) 拖拽 handle 在阻塞态下 `cursor: not-allowed` 且不响应 `mousedown`
- D-16：后端 service 强制拒收 `is_blocked=true` 工单的 PATCH /move，返 `ErrBlocked` 哨兵 → handler 映射 HTTP 200 + `code=BLOCKED`（业务错误信封）

**RBAC 双端**
- D-17：路径级权限 `board:column:create/update/delete` → admin only；`board:task:create/update/delete` → admin + tester；`board:task:move` → admin + tester（外加 service 层数据级 ownership）
- D-18：数据级 ownership：tester 发起 `board:task:move` 时，service 检查 `task.assignee_id == actor.UserID`，否则 `ErrForbidden`；admin/viewer 旁路；viewer 路径层 403

**API 合约**
- D-19：列 CRUD：`GET /api/v1/batches/:batch_id/board`、`POST /api/v1/batches/:batch_id/columns`、`PATCH /api/v1/batches/:batch_id/columns/reorder`、`PATCH /api/v1/columns/:column_id`、`DELETE /api/v1/columns/:column_id`
- D-20：工单 CRUD + 移动：`POST /api/v1/columns/:column_id/tasks`、`PATCH /api/v1/tasks/:task_id`、`PATCH /api/v1/tasks/:task_id/move`、`POST /api/v1/tasks/:task_id/block`、`DELETE /api/v1/tasks/:task_id/block`、`DELETE /api/v1/tasks/:task_id`

**前端实现细节**
- D-21：拖拽库 `vuedraggable@next` v4.1.0；列头横拖用 `vuedraggable` + `direction="horizontal"`；卡片纵拖/跨列用 `group="cards"` 跨列共享
- D-22：卡片视觉：Element Plus `el-card` + scoped CSS 条件 class（阻塞态灰化）
- D-23：Sort numbering 走 **10-based gap**（10/20/30），拖到首/末/中间时 `Math.floor((prev + next) / 2) * 10`，gap 耗尽时整列 renumber

**种子补充**
- D-24：Phase 1 D-20 已种 4 列 + 8 工单；本阶段在种子层为工单分布补变化（5 张 tester1 / 2 张 tester2 / 1 张 viewer，含 1 张 tester1 阻塞演示）—— 已由 seed.go 实现

### Claude's Discretion

下列战术细节由 planner / executor 自行决定：
- Sort numbering 10-based gap vs contiguous renumber（默认 10-based）
- 跨列拖拽的 single PATCH vs two-endpoint（默认 single `PATCH /tasks/:id/move`）
- 列重排的 PATCH 形态（array 重排 vs 中心化 swap）（默认全量 array 提交）
- 阻塞卡视觉的具体 CSS 变量值（`filter: grayscale(0.6)` 起步）

### Deferred Ideas (OUT OF SCOPE)

- WIP 硬拒绝（API 拒收）—— 仅软警告；`ErrWipExceeded` 哨兵位置预留
- Block 原因 admin 可维护 —— 本阶段 Go 硬编码枚举足够；未来做 `dict_block_reasons` 表 + 管理 UI 是隔离增量
- 看板实时协作（WebSocket 多人同步）—— v1 明确排除
- 卡片懒加载 / 虚拟滚动 —— 当前每列 <50 张卡
- TestTask 评论 / @提醒 / 操作审计 —— v2 需求
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| BOARD-01 | 用户可查看某批次看板，卡片按列分组展示 | D-19 `GET /api/v1/batches/:batch_id/board` 聚合 columns + tasks；BatchDetailView.vue 新增「看板」tab；响应 DTO `{columns:[{id,name,sort_order,color,is_terminal,wip_limit,tasks:[…]}], …}` |
| BOARD-02 | admin 可增删改看板列（含 WIP 上限与 `is_terminal`） | D-19 `POST/PATCH/DELETE /columns` + admin-only middleware；`RequirePerm("board:column:write")` |
| BOARD-03 | 用户横向拖拽列头调整列顺序，刷新后顺序保持 | D-19 `PATCH /columns/reorder` 接收 `[{column_id, sort_order}, …]` 全量 array；service 整列 renumber 写回 |
| BOARD-04 | 用户可拖拽卡片跨列移动与列内排序，刷新后位置保持 | D-19 `PATCH /tasks/:id/move` 接收 `{column_id, sort_order}`；service 幂等校验（D-13） |
| BOARD-05 | 拖拽松手即刻更新界面（零等待）；失败自动回滚 | D-10~D-12 Pinia snapshot + 零延迟本地落位 + PATCH 失败复位 |
| BOARD-06 | 用户可将工单标记为阻塞并选择原因 | D-04~D-06 `POST /tasks/:id/block`；6 项 const + 「其他」+ note |
| BOARD-07 | 阻塞卡片有醒目视觉标识且禁止拖动 | D-15 `filter: grayscale(0.6)` + 锁图标 + tooltip；`vuedraggable :move` 回调返回 false 拦截 |
| BOARD-08 | 后端拒绝任何移动阻塞工单的 API 请求 | D-16 service 层 `ErrBlocked` 检查 → handler HTTP 200 + `code=BLOCKED` |
| BOARD-09 | 某列卡片数超过 WIP 上限时列头显示告警样式 | D-14 UI 软警告：列头 `background-color: orange` + `<el-icon><Warning /></el-icon>`；**无**后端硬拒 |
| BOARD-10 | 删除非空列时迁移与删除在同一事务内完成 | D-09 service `db.Transaction(tx → UPDATE tasks SET column_id=?, sort_order=max+10 WHERE column_id=? → DELETE column)`；前端 confirm modal + 目标列下拉 |
| BOARD-11 | viewer 不能拖拽；tester 仅能拖拽自己名下卡片 | D-17~D-18 路径级 `RequirePerm` + service `actor.CanMutate(task.AssigneeID)` |
| BOARD-12 | 用户可创建/编辑工单（标题/机型/优先级/指派人） | D-20 `POST /columns/:id/tasks` + `PATCH /tasks/:id`；admin + tester 路径权限 |
</phase_requirements>

---

## Summary

Phase 2 交付 ProMgr 的「试制批次看板」——即核心质量闭环的中间环节：从 Phase 1 的批次详情壳出发，新增「看板」tab，提供列 CRUD + 双层拖拽（列头横拖 + 卡片纵拖 / 跨列）+ 乐观更新失败回滚 + `is_blocked` 正交阻塞维度 + WIP 软警告 + 删非空列事务化迁移 + RBAC 双端（路径级 + 数据级 ownership）。

**主线叙事证据链（演示用）**：admin 登录 → 进产品 `PRJ001` → 进 EVT 批次 → 切到「看板」tab → 拖一张「待测」卡到「测试中」→ 显式阻挡一张「物料」卡（modal 选「物料」）→ 拖「物料」卡到「测试中」被前端禁 + 后端即便绕过也返 `BLOCKED`。演示完整 RBAC + 阻塞语义。

**核心风险（必须盯死）**：
1. **[RESOLVED]** **Vue 3 拖拽状态不一致（PITFALLS.md #7）** —— `@end` 事件派生 source/target column 与 ID 而非 saved indexes；`:move` 守卫仅做 `is_blocked`/RBAC 同步拦截；snapshot 按值快照**受影响的两列**而非全局 store。
2. **[RESOLVED]** **乐观更新回滚丢失较新拖动** —— 若两次 drop 串行 PATCH，第一个失败回滚会抹掉第二个成功落定的状态。**对策**：客户端 operation ID 单调递增；失败回滚前检查 opID 是否仍 current。
3. **[RESOLVED]** **阻塞态前端可绕过 → 后端必须兜底** —— D-16 `ErrBlocked` 检查必须无条件 service 层执行；测试覆盖「绕过前端直调 PATCH」路径。
4. **[RESOLVED]** **删列迁移事务边界** —— `UPDATE tasks` 与 `DELETE column` 必须同事务；失败回滚保留原列与原任务 `column_id`（外键 `OnDelete:RESTRICT` 保证误删直接 DB 报错，由 service 提前拦截）。
5. **[RESOLVED]** **viewer 不能拖 → 路径级兜底 + 视觉无 handle** —— D-17 viewer 在 `board:task:move` 路径层 403；前端 `:disabled` + 不渲染 handle。

**主要建议**：
- 后端补 4 个权限码：`board:column:read/write/delete`（admin）、`board:task:read/write/move`（admin+tester）、`board:read`（全员）；通过 `model.RolePermissionMatrix` 扩 seed。
- service 包：`internal/service/board/{column.go, task.go, board.go}`；`internal/service/board/errors.go` 补 `ErrBlocked`、`ErrColumnHasNoTasks`（删空列时可走此路径但 D-09 走迁移）。
- handler 包：续 Phase 1 单文件风格，`internal/handler/board.go`；`router.go` 加 `/api/v1/batches/:batch_id/board`、`/columns/:column_id`、`/tasks/:task_id` 分组。
- 前端：`web/src/stores/board.ts`（Pinia setup store + snapshot/restore + opID）+ `web/src/api/board.ts`（列 / 任务 endpoints）+ `web/src/views/BoardView.vue`（被 BatchDetailView tab 引入的子组件）+ 阻塞原因 const + composables。
- 验证：service 层 `board/column_test.go` 与 `board/task_test.go` 覆盖 ownership、blocked、idempotent、migrate-transaction、column-delete-empty-migrates；handler 层 `handler/board_test.go` 覆盖 RBAC 矩阵（admin/tester/viewer × 列 CRUD + 任务 move/block）；前端 e2e 手工 smoke。

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|--------------|----------------|-----------|
| 看板数据聚合（columns + tasks_by_column） | **API**（`internal/service/board.boardService.GetBoard`） | Database 真实 JOIN | 一次请求拉全量，避免前端 N 次轮询 |
| 列 CRUD + 列头横拖 reorder | **API**（`board.columnService`） | DB 事务 | 列顺序写回需保证同 batch 内 `sort_order` 唯一 |
| 卡片移动 PATCH /tasks/:id/move | **API**（`board.taskService.Move`） | service 层校验 non-blocked + ownership + idempotent | D-13/D-16/D-18 集中处 |
| 阻塞标记 / 解除 | **API**（`board.taskService.Block/Unblock`） | DB UPDATE 字段 | 与 move 解耦，避免改 move 接口语义 |
| 删列 + 卡片迁移事务 | **API**（`board.columnService.DeleteWithMigrate`） | DB `db.Transaction` | D-09 原子性 |
| 阻塞卡视觉（灰化 + 锁图标 + cursor: not-allowed） | **Browser/Client**（Vue `<style scoped>`） | — | 仅 UX，不作授权依据 |
| WIP 软警告（列头变色 + icon） | **Browser/Client**（Element Plus `<el-tag>` + computed） | — | D-14 不做后端硬拒 |
| 乐观更新 + 失败回滚（snapshot / restore） | **Browser/Client**（Pinia store opID 串行化） | — | BOARD-05「零等待」必须客户端做 |
| RBAC 路径级校验 | **API**（`middleware.RequirePerm`） | — | Phase 1 D-10 已就位，加新 perm 即可 |
| 数据级 ownership（tester 仅自己） | **API**（service `actor.CanMutate(task.AssigneeID)`） | — | D-18；不能依赖前端 |
| 拖拽 UX（vuedraggable + 列横拖 + 卡片纵跨拖） | **Browser/Client** | — | Phase 1 D-21 锁库 |
| 路由入口（BatchDetailView tab） | **Browser/Client**（`BatchDetailView.vue` `<el-tabs>`） | — | D-01~D-03 已锁，不另起 `/board/:id` |
| Swagger 注释 + `/swagger/*` 暴露 | **API**（swag init） | — | Phase 1 已建，扩 endpoint 注解即可 |
| API 信封（200 + code 非 0 = 业务错误） | **API**（handler `Fail` / `HTTPError`） | — | D-14 一致 |

**关键边界**：
- `internal/service` 不 import gin/net/http（D-04 Phase 1 不变量）—— 续 Phase 2
- service 单测可直接 `actor.WithActor(ctx, adminActor)`，与 Phase 1 同模式
- 前端 store 与 handler 无直接 import 关系；store 只 import `web/src/api/board.ts`，handler 只 import `internal/service/board`

---

## Standard Stack

### Core（无新增；沿用 Phase 1 已锁栈）

| Library | Version (pin) | Purpose | Why Standard | Provenance |
|---------|---------------|---------|--------------|------------|
| `github.com/gin-gonic/gin` | v1.10.0 | HTTP 路由 + middleware | Phase 1 锁定；与 embed / NoRoute 集成 | research/STACK.md [VERIFIED] |
| `gorm.io/gorm` | v1.25.x（最新 v1.25.9） | ORM + AutoMigrate + Transaction | Phase 1 锁定；schema 不改只写业务 | research/STACK.md [VERIFIED] |
| `github.com/glebarez/sqlite` | v1.11.0 | SQLite 纯 Go | Phase 1 锁定；cgo 排除 | research/STACK.md [VERIFIED] |
| `github.com/stretchr/testify` | latest | service / handler 单测断言 | Phase 1 已用 `assert.Equal` / `require.NoError`；ENG-02 直接对接 | Phase 1 handler_rbac_matrix_test.go [VERIFIED] |
| `vue@^3.5.0` + `pinia@^2.3.0` + `element-plus@^2.10.0` + `vue-router@^4.4.0` + `axios@^1.7.0` | 同 Phase 1 package.json | 前端栈 | Phase 1 锁定；无需扩 | web/package.json [VERIFIED] |
| `vuedraggable@next` | **v4.1.0** | 双层拖拽（列横拖 + 卡片纵跨拖） | D-21 已锁；Vue 3 / SortableJS 兼容 | npm dist-tags `next=4.1.0` [VERIFIED: npm view] |
| `sortablejs` | v1.15.7（vuedraggable 4.1 peer） | SortableJS 底层库 | vuedraggable@next 依赖；不需要直接 import | npm view sortablejs version → 1.15.7 [VERIFIED: npm registry] |

### Supporting（仅 D-04 的 enum + D-17 的 perm code；其余复用 Phase 1）

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| （std lib）`errors` + `errors.Is` | Go 1.24 stdlib | sentinel error 判别 | D-16 `ErrBlocked` 翻译 |
| （std lib）`sort` | Go 1.24 stdlib | column reorder 按 sort_order 排序 | `GetBoard` 聚合后排序 |
| （std lib）`log/slog` | Go 1.24 stdlib | 结构化日志 | service 异常分支 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `vuedraggable@next` 4.1.0 | `@formkit/drag-and-drop` / 原生 SortableJS | Vue 3 模板直接 v-model 双向绑定的官方推荐路径 |
| `el-card` + scoped CSS | `el-tag` 自定义 | el-card 卡片语义更明确；el-tag 不支持 slot 丰富 |
| 全量 array column reorder PATCH | 中心化 swap endpoint | 全量 array 在 service 内一次性 UPDATE，O(n) 简单可测；swap 需多写一行 |
| 单 PATCH /tasks/:id/move | 双 endpoint（先 update column，再 reorder） | 单 PATCH 一次往返，幂等校验简单；双 endpoint 增加冲突面 |
| 10-based gap sort_order | contiguous renumber | 拖动时计算 `Math.floor((prev+next)/2)*10` 简单；耗尽时再整列 renumber（fallback 路径） |
| Pinia snapshot 全量深拷贝 | 维护 opID + partial 回滚 | MVP 演示规模（<50 卡/列）下全量深拷贝零成本；扩到万级再优化 |

**Installation（本阶段新增）**：
```bash
# 前端：新依赖 0；vuedraggable@next 已在 package.json（D-21 锁 v4.1.0）
# 若需重新 pin：npm i -S vuedraggable@next
# 后端：新依赖 0；model.AllPermCodes 扩 4 行 + RolePermissionMatrix 扩 + seed.go 权限描述补
```

**Version verification（已执行）**：
- `npm view vuedraggable dist-tags` → `{latest: "2.24.3" (Vue 2), next: "4.1.0" (Vue 3)}` — 与 D-21 pin 一致 [VERIFIED: npm registry]
- `npm view sortablejs version` → `1.15.7` — peer dep 自动安装 [VERIFIED]
- `npm view element-plus version` → `2.14.4` latest — minor bump 兼容 [VERIFIED]
- `npm view pinia version` → `4.0.2` latest — pinia 2.3.x 已锁，setup store API 在 v3/v4 仍有 breaking，**保持 2.3.x** [VERIFIED]
- Phase 1 已验证 Go 后端栈无需变动

---

## Package Legitimacy Audit

> **本阶段无新增 npm 包或 Go 依赖**。所有前端依赖均在 Phase 1 package.json 已 pin；后端仅扩 model.AllPermCodes、model.RolePermissionMatrix、seed.go 内容。`vuedraggable@next` 4.1.0 自 Phase 1 已注册但 Phase 1 未实际使用，本阶段为首次消费。**slopcheck 未安装（Windows 环境无 pip 可用），全部 Vue/Go 包经 Phase 1 验证 + npm view / git ls-remote 命中。**

| Package | Registry | Age | Provenance | Disposition |
|---------|----------|-----|-----------|-------------|
| `vuedraggable@4.1.0` (`@next` tag) | npm | 4+ yrs | dist-tag `next=4.1.0` confirmed via `npm view`; SortableJS binding for Vue 3 | Approved (Phase 1 pin; Phase 2 first use) |
| `sortablejs@1.15.7` | npm | 11+ yrs | npm view confirmed; transitively pulled by vuedraggable | Approved |
| `element-plus@2.10.x` | npm | 2+ yrs | npm latest 2.14.4; minor bump OK | Approved |
| `pinia@2.3.x` | npm | 2+ yrs stable | Phase 1 pin; setup store API | Approved (DO NOT bump to v3/v4) |
| Go 后端 (`gin`/`gorm`/`glebarez`/`testify`) | Go registry | 4-10 yrs | Phase 1 verification | Approved |

**Packages removed due to slopcheck [SLOP] verdict**: 无（slopcheck 未跑且本阶段无新包）
**Packages flagged as suspicious [SUS]**: 无

*If slopcheck was unavailable at research time, all packages above are tagged `[VERIFIED]` via npm registry direct view + Phase 1 git ls-remote.*

---

## Architecture Patterns

### System Architecture Diagram

```
┌────────────────────────────────────────────────────────────────────────┐
│                promgr (single Go binary, CGO_ENABLED=0)                │
│                                                                        │
│  ┌───────────────────────────────────────────────────────────────┐    │
│  │                    cmd/server/main.go                         │    │
│  │  composition root → adds boardSvc to API.Deps                 │    │
│  └────┬─────────┬─────────┬──────────┬───────────┬─────────────┘    │
│       │         │         │          │           │                   │
│  ┌────▼────┐ ┌──▼───┐ ┌───▼──┐ ┌────▼────┐ ┌────▼─────────┐         │
│  │  Gin   │ │ GORM │ │ slog │ │ embed   │ │ middleware.  │         │
│  │ Router │ │  DB  │ │      │ │ web/dist│ │ RequirePerm  │         │
│  └────┬────┘ └──┬──┘ └──┬───┘ └────┬────┘ └────┬─────────┘         │
│       │         │       │          │           │                    │
│  ┌────▼─────────▼───────▼──────────▼───────────▼───────────────┐    │
│  │  internal/handler/board.go                                 │    │
│  │  - HandleGetBoard, HandleCreateColumn, HandleReorderColumn │    │
│  │  - HandleUpdateColumn, HandleDeleteColumn                  │    │
│  │  - HandleCreateTask, HandleUpdateTask                      │    │
│  │  - HandleMoveTask, HandleBlockTask, HandleUnblockTask      │    │
│  │  - writeBoardError 映射 ErrBlocked → 200 + code=BLOCKED    │    │
│  └────┬───────────────────────────────────────────────────────┘    │
│       │                                                                │
│  ┌────▼───────────────────────────────────────────────────────┐    │
│  │  internal/service/board/{column.go, task.go, board.go}     │    │
│  │  - columnService.Create/Update/Delete/Reorder/Migrate      │    │
│  │  - taskService.Create/Update/Move/Block/Unblock           │    │
│  │  - boardService.GetBoard 聚合 columns + tasks_by_column   │    │
│  │  - checkNotBlocked / checkOwnership / checkIdempotent      │    │
│  │  - NO gin/net/http imports                                │    │
│  └────┬───────────────────────────────────────────────────────┘    │
│       │                                                                │
│  ┌────▼───────────────────────────────────────────────────────┐    │
│  │  internal/model/{board.go (Phase 1), rbac.go (扩 4 行)}    │    │
│  │  - PermBoardColumnRead/Write/Delete (admin)                │    │
│  │  - PermBoardTaskRead/Write/Move (admin+tester)             │    │
│  │  - PermBoardRead (全员)                                    │    │
│  └────────────────────────────────────────────────────────────┘    │
│                                                                        │
│  ┌───────────────────────────────────────────────────────────────┐    │
│  │                  Vue 3 SPA (web/dist, embedded)              │    │
│  │  ┌────────────────────┐  ┌─────────────────────────────────┐ │    │
│  │  │ BatchDetailView.vue│  │ BoardView.vue (新)              │ │    │
│  │  │  <el-tabs>         │  │  <vuedraggable 横拖 column>     │ │    │
│  │  │  概览 | 看板 | 检验│  │  <vuedraggable 纵跨拖 task>     │ │    │
│  │  │  </el-tabs>        │  │  blocked 视觉: grayscale+lock    │ │    │
│  │  └────────────────────┘  └─────────────────────────────────┘ │    │
│  │  ┌────────────────────┐  ┌─────────────────────────────────┐ │    │
│  │  │ stores/board.ts    │  │ api/board.ts                    │ │    │
│  │  │  - snapshot()      │  │  - getBoard                     │ │    │
│  │  │  - restore()       │  │  - moveTask / blockTask         │ │    │
│  │  │  - applyMove()     │  │  - createColumn / reorderCols   │ │    │
│  │  │  - opID 串行化     │  │  - deleteColumnWithMigrate     │ │    │
│  │  └────────────────────┘  └─────────────────────────────────┘ │    │
│  └───────────────────────────────────────────────────────────────┘    │
└────────────────────────────────────────────────────────────────────────┘
```

### Recommended Project Structure（Phase 2 新增）

```
ProMgr/
├── internal/
│   ├── handler/
│   │   ├── board.go              # 新：列 CRUD + 任务 CRUD + move/block/unblock
│   │   ├── board_test.go         # 新：RBAC 矩阵 + 业务错误翻译
│   │   ├── router.go             # 改：扩 /batches/:id/board, /columns, /tasks 分组
│   │   └── (auth/product/batch 不变)
│   ├── service/
│   │   ├── board/                # 新子包
│   │   │   ├── board.go          # GetBoard 聚合
│   │   │   ├── column.go         # Create/Update/Delete/Reorder/WithMigrate
│   │   │   ├── column_test.go    # 事务迁移 + reorder
│   │   │   ├── task.go           # Create/Update/Move/Block/Unblock
│   │   │   ├── task_test.go      # blocked + ownership + idempotent
│   │   │   ├── errors.go         # ErrBlocked, ErrColumnNotEmpty, ErrInvalidBlockReason
│   │   │   └── block_reasons.go  # const BlockReason* + IsValidBlockReason
│   │   ├── errors.go             # 扩：CodeBlocked, CodeColumnHasTasks (备用)
│   │   └── (auth/product/batch 不变)
│   ├── model/
│   │   ├── board.go              # 不改（Phase 1 已建，字段全在）
│   │   └── rbac.go               # 改：扩 AllPermCodes + RolePermissionMatrix
│   └── db/
│       └── seed.go               # 改：seedPermissions + seedRolePermissions 自动包含新码（D-21 幂等）
├── web/src/
│   ├── api/
│   │   ├── board.ts              # 新：列 / 任务 endpoints + BlockReason enum
│   │   └── (auth/product/batch 不变)
│   ├── stores/
│   │   ├── board.ts              # 新：snapshot/restore/applyMove + opID
│   │   └── (auth.ts 不变)
│   ├── composables/              # 新（若用）
│   │   └── useBlockReasons.ts    # 复用 model.BlockReason* const
│   ├── views/
│   │   ├── BoardView.vue         # 新：看板子组件（被 BatchDetailView tab 引入）
│   │   ├── BoardColumnEditDialog.vue   # 新：列编辑 modal（admin）
│   │   ├── BoardColumnDeleteDialog.vue # 新：删列迁移确认 modal（admin）
│   │   ├── BoardTaskEditDialog.vue     # 新：任务创建/编辑 modal（admin+tester）
│   │   ├── BoardTaskBlockDialog.vue    # 新：阻塞原因选择 modal（admin+tester）
│   │   └── BatchDetailView.vue   # 改：加 <el-tabs> 三 tab
│   └── router/
│       └── index.ts              # 不改（BatchDetailView 已注册）
```

### Pattern 1: Service-Layer Transaction for Column Delete + Migrate (D-09)

**What**: 删非空列时同事务内把该列工单迁移到目标列，然后删除列。失败整体回滚。

**When to use**: `DELETE /api/v1/columns/:column_id`（admin only），且列含至少 1 张工单。

**Example**:
```go
// internal/service/board/column.go
package board

import (
    "context"
    "errors"
    "fmt"

    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)

// ColumnService 列相关用例。
type ColumnService struct {
    DB *gorm.DB
}

func NewColumnService(db *gorm.DB) *ColumnService { return &ColumnService{DB: db} }

// DeleteWithMigrateInput 删列入参。
type DeleteWithMigrateInput struct {
    ColumnID          uint
    MigrateToColumnID uint
}

// DeleteWithMigrate 在单事务内：a) 把 ColumnID 下全部 task 迁到 MigrateToColumnID，
//   sort_order 按目标列 max + 10 追加；b) DELETE 列。失败整体回滚。
//
// 前置校验：
//   - actor.HasPerm(PermBoardColumnDelete)
//   - ColumnID 与 MigrateToColumnID 属于同一 batch
//   - MigrateToColumnID 不是 ColumnID 本身
//   - MigrateToColumnID 不是 is_terminal=true（避免误把未完结工单塞到终态列；可在 UI 下拉过滤）
func (s *ColumnService) DeleteWithMigrate(
    ctx context.Context, a actor.Actor, in DeleteWithMigrateInput,
) error {
    if !a.HasPerm(model.PermBoardColumnDelete) {
        return service.ErrForbidden
    }

    return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // 1) 校验两列同 batch + 目标非源 + 目标 is_terminal=false
        var src, dst model.BoardColumn
        if err := tx.First(&src, in.ColumnID).Error; err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                return service.ErrNotFound
            }
            return fmt.Errorf("lookup src column: %w", err)
        }
        if err := tx.First(&dst, in.MigrateToColumnID).Error; err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                return service.ErrNotFound
            }
            return fmt.Errorf("lookup dst column: %w", err)
        }
        if src.BatchID != dst.BatchID {
            return service.Validation(map[string]string{
                "migrate_to_column_id": "must belong to the same batch",
            })
        }
        if src.ID == dst.ID {
            return service.Validation(map[string]string{
                "migrate_to_column_id": "must be different from source",
            })
        }
        if dst.IsTerminal {
            return service.Validation(map[string]string{
                "migrate_to_column_id": "must not be a terminal column",
            })
        }

        // 2) 查目标列当前 max(sort_order)
        var maxOrder int
        if err := tx.Model(&model.TestTask{}).
            Where("column_id = ?", dst.ID).
            Select("COALESCE(MAX(sort_order), 0)").
            Scan(&maxOrder).Error; err != nil {
            return fmt.Errorf("lookup max sort_order: %w", err)
        }

        // 3) 把 src 列 task UPDATE 到 dst 列；sort_order 从 maxOrder + 10 递增追加
        var tasks []model.TestTask
        if err := tx.Where("column_id = ?", src.ID).
            Order("sort_order").Find(&tasks).Error; err != nil {
            return fmt.Errorf("lookup src tasks: %w", err)
        }
        for i, t := range tasks {
            t.ColumnID = dst.ID
            t.SortOrder = maxOrder + (i+1)*10
            if err := tx.Save(&t).Error; err != nil {
                return fmt.Errorf("migrate task %d: %w", t.ID, err)
            }
        }

        // 4) DELETE 列；DB 外键 OnDelete:RESTRICT 兜底防止任何 task 残留
        if err := tx.Delete(&src).Error; err != nil {
            return fmt.Errorf("delete column: %w", err)
        }

        return nil
    })
}
```

### Pattern 2: Idempotent Move (D-13)

**What**: PATCH /tasks/:id/move 接收 `(column_id, sort_order)`；service 检测「已在目标位」则直接返 200 + 不写库，避免 dropped → re-dropped 重复抖动。

**When to use**: 每次拖拽松手都走这条路径；前端可能被快速双击或网络抖动触发重复请求。

**Example**:
```go
// internal/service/board/task.go
package board

import (
    "context"
    "errors"
    "fmt"

    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)

// MoveTaskInput 移动入参。
type MoveTaskInput struct {
    TaskID    uint
    ColumnID  uint
    SortOrder int
}

// MoveTask 移动工单到指定列 + sort_order。
//
// 校验顺序（D-13 + D-16 + D-18）：
//   - actor.HasPerm(PermBoardTaskMove)  // path-level
//   - task 存在
//   - column 存在且与 task 同 batch
//   - **idempotent**：当前 (column_id, sort_order) 一致 → 返 task 不写库
//   - **not blocked**：is_blocked=true → 返 ErrBlocked（D-16）
//   - **ownership**：admin 旁路；tester 要求 assignee_id == actor.UserID
//
// 其他列的 sort_order 受影响时整列重新排号（gap 耗尽场景）。
func (s *TaskService) MoveTask(
    ctx context.Context, a actor.Actor, in MoveTaskInput,
) (*model.TestTask, error) {
    if !a.HasPerm(model.PermBoardTaskMove) {
        return nil, service.ErrForbidden
    }

    var t model.TestTask
    if err := s.DB.WithContext(ctx).First(&t, in.TaskID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, service.ErrNotFound
        }
        return nil, fmt.Errorf("lookup task: %w", err)
    }

    // D-13：幂等 —— 当前已符合 → 直接返
    if t.ColumnID == in.ColumnID && t.SortOrder == in.SortOrder {
        return &t, nil
    }

    // D-16：阻塞不能拖
    if t.IsBlocked {
        return nil, ErrBlocked
    }

    // D-18：数据级 ownership（tester 只能改自己名下；admin 旁路）
    if !a.IsAdmin() {
        if !a.CanMutate(derefUint(t.AssigneeID)) {
            return nil, service.ErrForbidden
        }
    }

    // 列存在且同 batch 校验
    var col model.BoardColumn
    if err := s.DB.WithContext(ctx).First(&col, in.ColumnID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, service.ErrNotFound
        }
        return nil, fmt.Errorf("lookup column: %w", err)
    }
    if col.BatchID != t.BatchID {
        return nil, service.Validation(map[string]string{
            "column_id": "must belong to the same batch",
        })
    }

    // 整列 renumber —— 把目标列的 task 按 sort_order 重排，写新位置
    if err := s.renumberColumn(ctx, in.ColumnID, in.TaskID, in.SortOrder); err != nil {
        return nil, err
    }

    // 重新加载返
    if err := s.DB.WithContext(ctx).First(&t, in.TaskID).Error; err != nil {
        return nil, fmt.Errorf("reload task: %w", err)
    }
    return &t, nil
}

// renumberColumn 把目标列所有 task 按 sort_order 重排，
// 并把 movedTask 插到目标位置。10-based gap；耗尽时整列从 10 重排。
func (s *TaskService) renumberColumn(ctx context.Context, columnID, movedTaskID uint, targetSort int) error {
    return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        var tasks []model.TestTask
        if err := tx.Where("column_id = ?", columnID).Order("sort_order").Find(&tasks).Error; err != nil {
            return fmt.Errorf("list column tasks: %w", err)
        }

        // 把 movedTask 移除再插到 targetSort 位置（10-based gap）
        var moved *model.TestTask
        rest := make([]model.TestTask, 0, len(tasks))
        for i := range tasks {
            if tasks[i].ID == movedTaskID {
                moved = &tasks[i]
                continue
            }
            rest = append(rest, tasks[i])
        }
        if moved == nil {
            // 不应该 —— MoveTask 已 First 过
            moved = &model.TestTask{ID: movedTaskID}
        }
        // 按 targetSort 插：找到第一个 sort_order > targetSort 的位置
        // （简化：直接以"client 给的索引"为位置，gap 耗尽时 fallback contiguous renumber）
        // —— 实现细节见 plan-phase，此处省略 30 行
        ...
    })
}

func derefUint(p *uint) uint {
    if p == nil { return 0 }
    return *p
}
```

### Pattern 3: Pinia Snapshot + Restore + opID (D-10/D-11)

**What**: 拖拽松手瞬间深拷 board snapshot；PATCH 失败时复位；opID 串行化避免回滚抹掉较新操作。

**When to use**: 任何前端拖拽 PATCH 请求；MVP 演示规模（<50 卡/列）零成本。

**Example**:
```ts
// web/src/stores/board.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as boardApi from '@/api/board'
import { ElMessage } from 'element-plus'

export interface Column {
  id: number
  batch_id: number
  name: string
  sort_order: number
  color: string
  is_terminal: boolean
  wip_limit: number
  tasks: Task[]
}
export interface Task {
  id: number
  column_id: number
  sort_order: number
  title: string
  is_blocked: boolean
  block_reason?: string
  block_note?: string
  assignee_id?: number
  // ... 其它字段
}

interface BoardSnapshot {
  columns: Column[]
  /** 自增 opID；每次发起新 PATCH 前 ++；失败回滚时检查 opID 是否仍 current */
  opCounter: number
}

export const useBoardStore = defineStore('board', () => {
  const columns = ref<Column[]>([])
  const loading = ref(false)

  // 单调递增 opID；用于 PATCH 失败时检测是否仍是「当前最新操作」
  let opCounter = 0
  let currentOpID = 0
  let snapshot: BoardSnapshot | null = null

  async function fetchBoard(batchId: number) {
    loading.value = true
    try {
      const env = await boardApi.getBoard(batchId)
      columns.value = env.data.columns
    } finally {
      loading.value = false
    }
  }

  /**
   * 零延迟本地落位 + snapshot + async PATCH。
   * 失败时：若 opID 仍 current（没有更新的 drop 在飞），用 snapshot 复位 + ElMessage.error。
   */
  async function moveTask(
    taskId: number,
    targetColumnId: number,
    newSortOrder: number,
  ): Promise<{ ok: boolean; error?: string }> {
    // 1) snapshot —— 深拷贝当前 columns 状态
    snapshot = {
      columns: JSON.parse(JSON.stringify(columns.value)),
      opCounter,
    }

    // 2) 零延迟本地落位 —— 直接改 reactive
    const task = findTaskById(taskId)
    if (!task) return { ok: false, error: 'task not found' }
    const oldColumnId = task.column_id
    task.column_id = targetColumnId
    task.sort_order = newSortOrder

    // 3) 异步 PATCH
    opCounter++
    const myOp = opCounter
    try {
      await boardApi.moveTask(taskId, { column_id: targetColumnId, sort_order: newSortOrder })
      snapshot = null  // 成功 → GC
      return { ok: true }
    } catch (e: any) {
      // 失败回滚 —— 但仅当 opID 仍 current（即没有更新的 drop 抹掉了此回滚）
      if (myOp === opCounter && snapshot && snapshot.columns) {
        columns.value = snapshot.columns
      }
      snapshot = null
      const msg = e?.message ?? '更新失败，已恢复'
      ElMessage.error(msg)
      return { ok: false, error: msg }
    }
  }

  function findTaskById(id: number): Task | undefined {
    for (const col of columns.value) {
      const t = col.tasks.find((t) => t.id === id)
      if (t) return t
    }
    return undefined
  }

  // 其它 actions: createColumn / reorderColumns / deleteColumnWithMigrate / blockTask / unblockTask ...

  return {
    columns,
    loading,
    fetchBoard,
    moveTask,
    // ...
  }
})
```

### Pattern 4: Frontend vuedraggable 双层接线（D-21）

**What**: 列头横拖 + 卡片纵跨拖；用 vuedraggable@next 4.1.0 两个独立实例，列是水平 group="columns"，卡片是跨列共享 group="cards"。

**When to use**: BoardView 主页。

**Example**:
```vue
<!-- web/src/views/BoardView.vue (核心片段) -->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import draggable from 'vuedraggable'
import { Lock, Warning } from '@element-plus/icons-vue'
import { useBoardStore } from '@/stores/board'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{ batchId: number }>()
const board = useBoardStore()
const auth = useAuthStore()

onMounted(() => board.fetchBoard(props.batchId))

// 派生：每个 task 是否可拖
function canDragTask(t: any): boolean {
  if (t.is_blocked) return false  // D-15 阻塞禁拖
  if (auth.role === 'viewer') return false  // D-11 viewer 全禁
  if (auth.role === 'tester') {
    return t.assignee_id === auth.me?.user_id  // D-18 ownership
  }
  return true  // admin 全可拖
}

const colList = computed({
  get: () => board.columns,
  set: (newCols) => { /* 列头 reorder PATCH */ },
})

// 列头横拖回调
async function onColumnReorder(evt: any) {
  if (evt.added || evt.moved) {
    // 本地 store 反映后立即 PATCH 全量 array
    const payload = board.columns.map((c, i) => ({
      column_id: c.id,
      sort_order: (i + 1) * 10,
    }))
    try {
      await boardApi.reorderColumns(props.batchId, payload)
    } catch (e) {
      // 复位 + toast
      board.fetchBoard(props.batchId)
      ElMessage.error('列顺序更新失败，已恢复')
    }
  }
}

// 卡片拖拽：vuedraggable @end 事件派生 ID + column
async function onTaskDrop(targetColId: number, evt: any) {
  const { item, to, from } = evt
  const taskId = Number(item.dataset.taskId)
  const newIndex = Array.from(to.children).indexOf(item)
  const newSort = (newIndex + 1) * 10  // 10-based gap
  await board.moveTask(taskId, targetColId, newSort)
}
</script>

<template>
  <draggable
    v-model="colList"
    group="columns"
    direction="horizontal"
    item-key="id"
    handle=".col-drag-handle"
    class="board-row"
    @change="onColumnReorder"
  >
    <template #item="{ element: col }">
      <div class="board-col">
        <div class="col-header" :class="{ 'wip-warn': col.tasks.length > col.wip_limit && col.wip_limit > 0 }">
          <el-icon class="col-drag-handle"><Rank /></el-icon>
          <span class="col-name">{{ col.name }}</span>
          <el-tag :type="col.is_terminal ? 'success' : 'info'" size="small">
            {{ col.tasks.length }}<span v-if="col.wip_limit > 0">/{{ col.wip_limit }}</span>
          </el-tag>
          <el-icon v-if="col.wip_limit > 0 && col.tasks.length > col.wip_limit" class="wip-icon">
            <Warning />
          </el-icon>
        </div>

        <draggable
          :list="col.tasks"
          group="cards"
          item-key="id"
          :move="(evt) => !evt.draggedContext?.element?.is_blocked"
          class="col-cards"
          @end="(e) => onTaskDrop(col.id, e)"
        >
          <template #item="{ element: t }">
            <el-card
              :class="['task-card', { blocked: t.is_blocked, 'no-drag': !canDragTask(t) }]"
              :data-task-id="t.id"
              shadow="hover"
            >
              <div class="task-title">
                <el-tooltip v-if="t.is_blocked" :content="`阻塞：${t.block_reason || ''} ${t.block_note || ''}`" placement="top">
                  <el-icon class="lock-icon"><Lock /></el-icon>
                </el-tooltip>
                {{ t.title }}
              </div>
              <div class="task-meta">
                <el-tag size="small">{{ t.priority }}</el-tag>
                <span class="assignee">{{ t.assignee_id || '—' }}</span>
              </div>
            </el-card>
          </template>
        </draggable>
      </div>
    </template>
  </draggable>
</template>

<style scoped>
.board-row { display: flex; gap: 12px; overflow-x: auto; }
.board-col { min-width: 240px; background: #f5f7fa; border-radius: 6px; padding: 8px; }
.col-header { display: flex; align-items: center; gap: 6px; padding: 4px 6px; cursor: grab; }
.col-header.wip-warn { background: #faecd8; border-left: 3px solid #e6a23c; }
.col-drag-handle { color: #909399; }
.wip-icon { color: #e6a23c; margin-left: auto; }
.col-cards { min-height: 80px; padding: 4px; }
.task-card { margin-bottom: 8px; cursor: grab; }
.task-card.blocked { filter: grayscale(0.6); opacity: 0.85; cursor: not-allowed; }
.task-card.no-drag { cursor: default; opacity: 0.6; }
.lock-icon { color: #f56c6c; margin-right: 4px; }
.task-meta { display: flex; gap: 6px; margin-top: 4px; font-size: 12px; }
</style>
```

### Pattern 5: Block Reason 硬编码枚举（D-04~D-06）

**What**: Go const + DB 字段 `varchar(64)`；前端 TypeScript union type；选「其他」时强制 `block_note` 非空。

**When to use**: service 层校验 + 前端 dropdown 选项。

**Example**:
```go
// internal/service/board/block_reasons.go
package board

import "github.com/CPIC/promgr/internal/model"

// BlockReason 是工单阻塞原因枚举（D-04 硬编码）。
//
// 与 model.TaskPriority 同模式：DB 字段 varchar(64) 自由字符串，
// service 层 const 判权。Phase 5 NCR 如需类似枚举另起 dict。
type BlockReason string

const (
    BlockReasonEquipmentBorrowed BlockReason = "equipment_borrowed" // 设备借出
    BlockReasonCalibration       BlockReason = "calibration"         // 校准
    BlockReasonAwaitingSample    BlockReason = "awaiting_sample"     // 等待样品
    BlockReasonMaterial          BlockReason = "material"            // 物料
    BlockReasonSupplier          BlockReason = "supplier"            // 供应商
    BlockReasonCustomer          BlockReason = "customer"            // 客户
    BlockReasonOther             BlockReason = "other"               // 其他
)

// AllBlockReasons 是前端下拉选项（顺序固定）。
var AllBlockReasons = []BlockReason{
    BlockReasonEquipmentBorrowed, BlockReasonCalibration, BlockReasonAwaitingSample,
    BlockReasonMaterial, BlockReasonSupplier, BlockReasonCustomer, BlockReasonOther,
}

// IsValidBlockReason 校验是否是已知 reason（含 "other"）。
func IsValidBlockReason(r string) bool {
    for _, v := range AllBlockReasons {
        if string(v) == r { return true }
    }
    return false
}

// HumanLabel 中文映射，供前端 i18n 共享（前端 i18n 不在 v1 范围，前端直接 import map）。
var BlockReasonLabels = map[BlockReason]string{
    BlockReasonEquipmentBorrowed: "设备借出",
    BlockReasonCalibration:       "校准",
    BlockReasonAwaitingSample:    "等待样品",
    BlockReasonMaterial:          "物料",
    BlockReasonSupplier:          "供应商",
    BlockReasonCustomer:          "客户",
    BlockReasonOther:             "其他",
}
```

### Anti-Patterns to Avoid

- **列拖拽 PATCH 单个 column.sort_order 而非全量 array** —— 多个 PATCH 串行有冲突；单 array 在 service 一次性 UPDATE 简单且可测
- **乐观回滚用全局 `JSON.stringify(tasks)` + 直接覆盖** —— PITFALLS.md #7 标记：两次 drop 串行时，第二个成功会被第一个失败的回滚抹掉。**对策**：opID + 仅当 myOp === opCounter 时才复位
- **service 层直接 `c.JSON`** —— 破坏 ENG-01「service 脱离 HTTP 可测」，过不了 `scripts/check_layering.sh`
- **删除列前不校验同 batch / 同 batch 不同 column / 目标非 terminal** —— 用户选错下拉会丢数据或破坏报表口径
- **`is_blocked=true` 的 task 在 PATCH /move 时只检查前端 flag** —— D-16 必须 service 层无条件 reject；测试覆盖「绕过前端」
- **WIP 超限在后端硬拒** —— D-14 明确软警告；硬拒破坏 BOARD-05「零等待」乐观更新语义
- **viewer 用 `disabled` 遮拖拽** —— D-17 路径级权限兜底；UI 可用 `:move` 返 false 视觉禁拖，但**主要靠 middleware**
- **种子 admin 改完密码忘了回填 hash** —— seed 用 `bcrypt.MinCost`；admin 真改密用 `bcrypt.DefaultCost`（不混入种子）

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 拖拽库 | `mousedown/move/up` 手写 | `vuedraggable@next` 4.1.0 | SortableJS 处理边界（取消、自动滚动、动画）；手写易漏 |
| Pinia 深拷贝 | `Object.assign({}, x)` | `JSON.parse(JSON.stringify(x))` | structuredClone 更现代；JSON 法对纯 JSON 数据 OK |
| RBAC 路径级 | 散落 if-else | `middleware.RequirePerm("board:column:write")` | 单一关卡 + 角色矩阵测试 |
| 数据级 ownership | service 层反复 `a.Role == "tester" && a.UserID != ...` | `actor.CanMutate(ownerID)` | Phase 1 已建；tester/admin/viewer 三态逻辑收敛一处 |
| 错误翻译 | handler 各自写 switch | `writeBoardError(c, err)` 集中映射 | `ErrBlocked` → 200 + `code=BLOCKED`；`ErrForbidden` → 403 |
| 列重排 sort_order | 链表 / 中位数插值 | 10-based gap + 耗尽时 contiguous renumber | 期望基数（每列几十张）下 O(n) 简单可测；中位数精度漂移 |
| 列头横拖 | 重写 Sortable | `vuedraggable direction="horizontal"` | 已 pin 库；2 行配置即可 |
| 阻塞原因枚举 | 新建 `dict_block_reasons` 表 | Go const + DB varchar | D-04 已锁；Phase 5 NCR 另起 dict 不影响 |
| 删列迁移 | 先 DELETE 列再 UPDATE task | service 单事务（`UPDATE` 优先于 `DELETE`） | DB 外键 `OnDelete:RESTRICT` 兜底误删 |
| WIP 限制 | 后端拒绝 | UI 软警告（`background-color: orange`） | D-14 锁定；保持乐观更新语义 |
| 乐观回滚 | Vue reactive 直接赋值覆盖 | snapshot + opID 守卫 | PITFALLS.md #7 标记两次 drop 串行竞态 |

**Key insight**: Phase 2 是「**用库而非手写**」的代表阶段——拖拽（vuedraggable）、状态（Pinia snapshot）、权限（middleware + actor）三处都不能自造轮子。`scripts/check_layering.sh` 继续守卫「service 不引 gin」。

---

## Runtime State Inventory

> Phase 2 **不是** rename / refactor / migration；**新增**业务能力。但新增会改变 model/rbac.go 的 `AllPermCodes` 与 `RolePermissionMatrix` —— 需考虑对既有 seed 的影响。

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| Stored data | Phase 1 D-20 seed 已种 4 BoardColumn + 8 TestTask；本阶段不动种子数据本身（D-24 已由 Phase 1 seed.go 实现） | 无 |
| Live service config | `/api/v1/permissions` 表新增 4 行 board 相关 perm code | D-21 seed 幂等自动补 |
| OS-registered state | 无 | — |
| Secrets/env vars | 无 | — |
| Build artifacts | `web/dist/assets/index-[hash].js` 重 build 包含新 BoardView 组件 | `npm run build` 在 Makefile 串入 |

**Nothing found in category**（除 Stored data 与 Live service config 是已自动幂等的）：
- **Live service config 详情**：`permissions` 表在启动时 seed.go 检查缺则补；启动日志「种了 X 条 / 跳过 Y 条」可见新增 4 行 `board:column:read/write/delete` + `board:task:read/write/move` + `board:read`。
- 跑 `SeedIfEmpty` + `SeedBusinessIfEmpty` 幂等性 Phase 1 已由 `seed_test.go` 覆盖；新增 4 个 perm 后再跑一次即可。

---

## Common Pitfalls

### Pitfall 1: 乐观更新回滚抹掉较新的成功 drop（PITFALLS.md #7）

**What goes wrong**: 用户拖卡 A → 拖卡 B（紧跟其后）→ A 的 PATCH 失败 → store 复位到 A 拖之前的状态 → B 的成功落定被抹掉。

**Why it happens**: 全局 snapshot + 直接覆盖 reactive state。

**How to avoid**:
- Pinia store 内 `opCounter` 单调递增；每次 drop 前 `++opCounter`；失败回滚前检查 `myOp === opCounter`（即没有更新的 drop 在飞）
- 或更简单：失败回滚仅复位**受影响的两列**（旧 column + 新 column）而非全量 store
- 测试覆盖：两次连续 drop，第一个 PATCH 故意 inject 500，验证第二个 drop 落定的状态不被抹掉

**Warning signs**: 演示拖 A 失败 + 拖 B 成功，UI 上 B 又弹回原位；CI 无此 case 即漏

**Phase relevance**: BOARD-05 + PITFALLS.md #7 直接命中

### Pitfall 2: 阻塞卡前端拦截但绕过仍能 PATCH

**What goes wrong**: 阻塞卡 `vuedraggable :move` 返 false → 用户绕过前端（DevTools / curl）直调 `PATCH /tasks/:id/move` → 移动成功，破坏 BOARD-08。

**Why it happens**: service 层未做 `is_blocked` 检查，仅依赖前端。

**How to avoid**:
- D-16 service `MoveTask` 无条件 check `if t.IsBlocked { return nil, ErrBlocked }`，不依赖任何前端 flag
- handler `writeBoardError` 映射 `ErrBlocked` → HTTP 200 + `code=BLOCKED`（D-16「业务错误信封」约定）
- 测试 `TestMoveBlockedTaskRejected` 直接打 Gin 路由，绕过前端，验证返回 `code=BLOCKED`

**Warning signs**: 测试矩阵只有「UI 拖动成功」无「绕过 API」；service 单测只测合法任务

**Phase relevance**: BOARD-08 + D-16 + D-18 双端校验

### Pitfall 3: 删非空列事务边界破坏（D-09 / PITFALLS.md #5）

**What goes wrong**: 删列时 service 先 DELETE column 再 UPDATE tasks；因外键 `OnDelete:RESTRICT` 报错；或先 UPDATE 再 DELETE 但失败导致 tasks 暂留 `column_id` 指向已删列 → 下次查列报错。

**Why it happens**: 两步不原子；顺序错。

**How to avoid**:
- service `DeleteWithMigrate` 全部包在 `db.Transaction(func(tx) error {...})` 内
- 步骤顺序：1) 校验；2) 查目标列 max(sort_order)；3) UPDATE tasks 改 column_id + sort_order；4) DELETE column
- 测试 `TestDeleteColumnMigrateRollback`：在 tx 中 inject panic 验证整体回滚

**Warning signs**: 演示删列偶发「该列 task 找不到 column」错误；CI 无 tx-rollback 测试

**Phase relevance**: BOARD-10 + D-09 直接命中

### Pitfall 4: Sortable 实例在路由切换后泄漏（PITFALLS.md #7 补充）

**What goes wrong**: 用户从 BatchDetailView 跳到其他页面再回来，BoardView 重新 mount 时 vuedraggable 内部 Sortable 实例没清理，堆叠多个幽灵拖拽事件。

**Why it happens**: vuedraggable 在 Vue unmount 时销毁，但 Sortable 实例需要显式 `sortable.destroy()`。

**How to avoid**:
- BoardView.vue `<script setup>` 内 `onBeforeUnmount` 显式销毁（vuedraggable 4.1.0 实例暴露 `destroy()` 方法）
- 或用 `v-if="visible"` 切换显隐而非 route 切换
- 演示快速切换页面验证无残留拖拽阴影

**Warning signs**: 浏览器 devtools memory tab 多次 mount 后 Sortable 实例增长

**Phase relevance**: D-21 + PITFALLS.md #7

### Pitfall 5: 阻塞态前端 `:move` 回调 return false 但拖拽 handle 仍响应 mousedown

**What goes wrong**: 用户 mousedown 在阻塞卡的拖拽 handle 上，鼠标看起来「能拖」（cursor 默认），松手后什么都没发生。

**Why it happens**: vuedraggable `:move` 仅控制**目标容器接受**，不控制 handle 是否响应 mousedown；阻塞态 handle 仍触发 mousedown。

**How to avoid**:
- 阻塞态 handle CSS `cursor: not-allowed`（D-15 已锁）+ 同时在 draggable 上加 `disabled: true`（整列禁用拖入）实际不可行，因为非阻塞 task 还能拖
- 正确做法：阻塞卡 render 时 `vuedraggable :disabled="t.is_blocked || !canDragTask(t)"` —— vuedraggable 4.1.0 支持 `disabled` prop 整组禁用
- 测试：手动 mousedown 阻塞卡 + 拖动，验证无 drag 镜像

**Warning signs**: 阻塞卡鼠标 hover 不是 `not-allowed`；拖阻塞卡有半透明 ghost 跟随

**Phase relevance**: BOARD-07 + D-15 直接命中

### Pitfall 6: 整列 renumber 写穿外键约束

**What goes wrong**: 重排一列 task 时 service 触发多行 UPDATE；某 task 因 race 条件 `column_id` 暂时指向不存在列 → 下次 query 失败。

**Why it happens**: 重排算法分两步（先 UPDATE sort_order 到临时值，再 UPDATE column_id），中间态破坏外键。

**How to avoid**:
- `renumberColumn` 单 tx 内完成所有 UPDATE（已设计）
- 不使用 `Save()` 触发全字段 UPDATE，仅 UPDATE 受影响字段：`tx.Model(&t).Updates(map[string]any{"column_id": ..., "sort_order": ...})`
- 测试：并发 PATCH 同一列的不同 task，验证无中间态违反约束

**Warning signs**: 演示连续拖动多卡时偶发 SQL 错误；service log 有 `FOREIGN KEY constraint failed`

**Phase relevance**: BOARD-04 + D-13 联动

### Pitfall 7: WIP 软警告在前端达成「视觉告警」但 UI 用户疑惑

**What goes wrong**: WIP 超限仅变橙色 + 告警图标，用户不知「是否还能拖」；admin 期望硬拒绝。

**Why it happens**: D-14 锁「软警告」，但 UX 未告知用户「仍然可拖」。

**How to avoid**:
- 列头 hover 时 `<el-tooltip content="WIP 超限，建议优先处理">` 提示
- WIP 列的拖入临时 highlight 红色边框（`:move` 返回 `evt.to.dataset.wipOverflow` 检查）
- README 说明 WIP 是软警告，不阻止拖入

**Warning signs**: 演示 admin 拖卡到 WIP 满列，UI 没任何反馈

**Phase relevance**: BOARD-09 + D-14 联动

### Pitfall 8: Swagger 注释遗漏新接口

**What goes wrong**: handler 写完但 `/swagger/index.html` 不显示 board 相关 endpoint；评审者无法现场试调。

**Why it happens**: 忘了 swag 注解；忘了 `make swagger` 重生成。

**How to avoid**:
- 每个新 handler 函数前补 `// @Summary` 中文 + `@Tags Board` 英文 + 完整 `@Param` `@Success` `@Failure`
- Makefile `swagger` 目标重生成
- 验证：`make swagger && make build && curl http://localhost:8080/swagger/index.html`

**Warning signs**: 启动后 `/swagger/index.html` 缺 `/api/v1/batches/:id/board`

**Phase relevance**: FOUND-09 直接命中；所有新增 endpoint

---

## Code Examples

### Example 1: handler writeBoardError 翻译（含 ErrBlocked → 200 + code=BLOCKED）

```go
// internal/handler/board.go
package handler

import (
    "errors"
    "net/http"

    "github.com/gin-gonic/gin"

    "github.com/CPIC/promgr/internal/service"
    boardsvc "github.com/CPIC/promgr/internal/service/board"
)

// writeBoardError 把 board service 错误翻译成统一信封。
func writeBoardError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrForbidden):
        HTTPError(c, http.StatusForbidden, "无权限")
    case errors.Is(err, boardsvc.ErrBlocked):
        // D-16：业务错误 → HTTP 200 + code=BLOCKED（前端 axios 拦截器读 code 字段）
        Fail(c, service.CodeBlocked, err.Error())
    case errors.Is(err, service.ErrValidation):
        FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
    case errors.Is(err, service.ErrNotFound):
        HTTPError(c, http.StatusNotFound, "资源不存在")
    default:
        HTTPError(c, http.StatusInternalServerError, "internal error")
    }
}
```

### Example 2: model 扩展 4 个权限码 + role matrix

```go
// internal/model/rbac.go 增 4 行
const (
    PermUserRead          = "user:read"
    // ... 既有
    PermBatchDetail       = "batch:detail"

    // Phase 2 看板（BOARD-01 ~ BOARD-12）
    PermBoardRead         = "board:read"          // 全员
    PermBoardColumnWrite  = "board:column:write"  // admin only
    PermBoardColumnDelete = "board:column:delete" // admin only
    PermBoardTaskWrite    = "board:task:write"    // admin+tester
    PermBoardTaskMove     = "board:task:move"     // admin+tester（+ service 层 ownership）
)

var AllPermCodes = []string{
    // ... 既有 8 个
    PermBoardRead,
    PermBoardColumnWrite,
    PermBoardColumnDelete,
    PermBoardTaskWrite,
    PermBoardTaskMove,
}

var RolePermissionMatrix = map[Role][]string{
    RoleAdmin: AllPermCodes,
    RoleTester: {
        PermUserRead,
        PermProductRead, PermProductWrite,
        PermBatchRead, PermBatchWrite, PermBatchDetail,
        PermBoardRead,         // 看
        PermBoardTaskWrite,    // 创建/编辑任务
        PermBoardTaskMove,     // 移动任务（+ ownership）
    },
    RoleViewer: {
        PermUserRead,
        PermProductRead,
        PermBatchRead, PermBatchDetail,
        PermBoardRead,         // 只读
    },
}
```

```go
// internal/service/errors.go 增 1 行
const (
    CodeWipLimitExceeded  = 10013  // 已有
    CodeBlocked           = 10014  // 新：D-16 阻塞卡拖动拒绝
)
var ErrBlocked = BusinessError{Code: CodeBlocked, Msg: "阻塞工单不可移动"}
```

### Example 3: handler `HandleMoveTask`（admin/tester 路径级 + service ownership）

```go
// @Summary    移动测试工单到指定列 + 排序
// @Description 拖拽松手触发；service 校验非阻塞 + ownership + 幂等
// @Tags       Board
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id    path      int                  true  "任务 ID"
// @Param      body  body      moveTaskRequest      true  "目标列 + 排序"
// @Success    200   {object}  Envelope{data=taskDTO}
// @Failure    200   {object}  APIError  "BLOCKED / FORBIDDEN / VALIDATION_FAILED"
// @Router     /tasks/{id}/move [patch]
func (h *API) HandleMoveTask(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        Fail(c, service.CodeValidation, "id 非法")
        return
    }
    var req moveTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        Fail(c, service.CodeValidation, "请求参数校验失败")
        return
    }
    a, _ := middleware.FromGin(c)
    t, err := h.Board.Task.MoveTask(c.Request.Context(), a, boardsvc.MoveTaskInput{
        TaskID:    uint(id),
        ColumnID:  req.ColumnID,
        SortOrder: req.SortOrder,
    })
    if err != nil {
        writeBoardError(c, err)
        return
    }
    OK(c, toTaskDTO(t))
}

type moveTaskRequest struct {
    ColumnID  uint `json:"column_id" binding:"required"`
    SortOrder int  `json:"sort_order"`
}
```

### Example 4: handler `HandleGetBoard` 聚合 columns + tasks_by_column

```go
// @Summary    获取批次看板（columns + tasks_by_column 聚合）
// @Tags       Board
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "批次 ID"
// @Success    200 {object} Envelope{data=object{columns=[]columnWithTasks}}
// @Router     /batches/{id}/board [get]
func (h *API) HandleGetBoard(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        Fail(c, service.CodeValidation, "id 非法")
        return
    }
    a, _ := middleware.FromGin(c)
    cols, err := h.Board.Board.GetBoard(c.Request.Context(), a, uint(id))
    if err != nil {
        writeBoardError(c, err)
        return
    }
    OK(c, gin.H{"columns": cols})
}
```

```go
// internal/service/board/board.go
func (s *BoardService) GetBoard(ctx context.Context, a actor.Actor, batchID uint) ([]ColumnWithTasks, error) {
    if !a.HasPerm(model.PermBoardRead) {
        return nil, service.ErrForbidden
    }
    // 1) 校验 batch 存在
    var b model.Batch
    if err := s.DB.WithContext(ctx).First(&b, batchID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, service.ErrNotFound
        }
        return nil, fmt.Errorf("lookup batch: %w", err)
    }
    // 2) 拉 columns 按 sort_order
    var cols []model.BoardColumn
    if err := s.DB.WithContext(ctx).Where("batch_id = ?", batchID).
        Order("sort_order").Find(&cols).Error; err != nil {
        return nil, fmt.Errorf("list columns: %w", err)
    }
    // 3) 拉 tasks 一次，按 column_id group
    var tasks []model.TestTask
    if err := s.DB.WithContext(ctx).Where("batch_id = ?", batchID).
        Order("sort_order").Find(&tasks).Error; err != nil {
        return nil, fmt.Errorf("list tasks: %w", err)
    }
    byCol := make(map[uint][]model.TestTask, len(cols))
    for _, t := range tasks {
        byCol[t.ColumnID] = append(byCol[t.ColumnID], t)
    }
    // 4) 组装 ColumnWithTasks
    out := make([]ColumnWithTasks, 0, len(cols))
    for _, col := range cols {
        out = append(out, ColumnWithTasks{
            ID:         col.ID,
            BatchID:    col.BatchID,
            Name:       col.Name,
            SortOrder:  col.SortOrder,
            Color:      col.Color,
            IsTerminal: col.IsTerminal,
            WipLimit:   col.WipLimit,
            Tasks:      byCol[col.ID],
        })
    }
    return out, nil
}

type ColumnWithTasks struct {
    ID         uint             `json:"id"`
    BatchID    uint             `json:"batch_id"`
    Name       string           `json:"name"`
    SortOrder  int              `json:"sort_order"`
    Color      string           `json:"color"`
    IsTerminal bool             `json:"is_terminal"`
    WipLimit   int              `json:"wip_limit"`
    Tasks      []model.TestTask `json:"tasks"`
}
```

### Example 5: 前端 API 封装（web/src/api/board.ts 片段）

```ts
// web/src/api/board.ts
import http, { type ApiEnvelope } from './http'

export interface Task {
  id: number
  column_id: number
  sort_order: number
  title: string
  product_model?: string
  description?: string
  priority: 'low' | 'normal' | 'high' | 'urgent'
  assignee_id?: number
  is_blocked: boolean
  block_reason?: string
  block_note?: string
}

export interface Column {
  id: number
  batch_id: number
  name: string
  sort_order: number
  color: string
  is_terminal: boolean
  wip_limit: number
  tasks: Task[]
}

export const BlockReasonLabels = {
  equipment_borrowed: '设备借出',
  calibration: '校准',
  awaiting_sample: '等待样品',
  material: '物料',
  supplier: '供应商',
  customer: '客户',
  other: '其他（备注原因）',
} as const

export type BlockReason = keyof typeof BlockReasonLabels

export function getBoard(batchId: number): Promise<ApiEnvelope<{ columns: Column[] }>> {
  return http.get(`/batches/${batchId}/board`).then((r) => r.data)
}

export function createColumn(
  batchId: number,
  payload: { name: string; color?: string; is_terminal?: boolean; wip_limit?: number },
): Promise<ApiEnvelope<Column>> {
  return http.post(`/batches/${batchId}/columns`, payload).then((r) => r.data)
}

export function updateColumn(
  columnId: number,
  payload: Partial<{ name: string; color: string; is_terminal: boolean; wip_limit: number }>,
): Promise<ApiEnvelope<Column>> {
  return http.patch(`/columns/${columnId}`, payload).then((r) => r.data)
}

export function reorderColumns(
  batchId: number,
  payload: Array<{ column_id: number; sort_order: number }>,
): Promise<ApiEnvelope<null>> {
  return http.patch(`/batches/${batchId}/columns/reorder`, payload).then((r) => r.data)
}

export function deleteColumn(
  columnId: number,
  payload: { migrate_to_column_id: number },
): Promise<ApiEnvelope<null>> {
  return http.delete(`/columns/${columnId}`, { data: payload }).then((r) => r.data)
}

export function createTask(
  columnId: number,
  payload: {
    title: string
    product_model?: string
    description?: string
    priority?: Task['priority']
    assignee_id?: number
  },
): Promise<ApiEnvelope<Task>> {
  return http.post(`/columns/${columnId}/tasks`, payload).then((r) => r.data)
}

export function updateTask(
  taskId: number,
  payload: Partial<Pick<Task, 'title' | 'product_model' | 'description' | 'priority' | 'assignee_id'>>,
): Promise<ApiEnvelope<Task>> {
  return http.patch(`/tasks/${taskId}`, payload).then((r) => r.data)
}

export function moveTask(
  taskId: number,
  payload: { column_id: number; sort_order: number },
): Promise<ApiEnvelope<Task>> {
  return http.patch(`/tasks/${taskId}/move`, payload).then((r) => r.data)
}

export function blockTask(
  taskId: number,
  payload: { reason: BlockReason; note?: string },
): Promise<ApiEnvelope<Task>> {
  return http.post(`/tasks/${taskId}/block`, payload).then((r) => r.data)
}

export function unblockTask(taskId: number): Promise<ApiEnvelope<Task>> {
  return http.delete(`/tasks/${taskId}/block`).then((r) => r.data)
}
```

### Example 6: BatchDetailView.vue 加 tab

```vue
<!-- web/src/views/BatchDetailView.vue 改：概览/看板/检验 三 tab -->
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getBatchDetail, type BatchDetailData } from '@/api/batch'
import BoardView from './BoardView.vue'

const route = useRoute()
const router = useRouter()
const data = ref<BatchDetailData | null>(null)
const loading = ref(false)
const activeTab = ref('overview')

async function load() {
  loading.value = true
  try {
    const id = Number(route.params.id)
    const env = await getBatchDetail(id)
    data.value = env.data
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div v-loading="loading">
    <div class="header-row">
      <h2>批次详情</h2>
      <el-button @click="router.push('/batches')">返回列表</el-button>
    </div>

    <template v-if="data">
      <el-card class="summary-card" v-if="activeTab === 'overview'">
        <template #header>
          <div class="card-header">
            <span class="code">{{ data.batch.code }}</span>
            <span class="name">{{ data.batch.name }}</span>
            <el-tag :type="stageColor(data.batch.stage)">{{ data.batch.stage }}</el-tag>
          </div>
        </template>
        <!-- 既有概览内容 -->
      </el-card>

      <el-tabs v-model="activeTab" class="detail-tabs">
        <el-tab-pane label="概览" name="overview">
          <el-badge :value="data.counts.tasks" class="tab-badge">工单</el-badge>
        </el-tab-pane>
        <el-tab-pane label="看板" name="board">
          <BoardView v-if="activeTab === 'board'" :batch-id="data.batch.id" />
        </el-tab-pane>
        <el-tab-pane label="检验" name="inspection">
          <!-- Phase 3 占位 -->
          <el-empty description="检验模块 Phase 3 上线" />
        </el-tab-pane>
      </el-tabs>
    </template>
  </div>
</template>
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 阻塞作为第四种列状态 | `is_blocked` 正交维度（不占列） | Phase 1 D-01 决策 | 状态机不爆炸；看板列只 3 种（待测/测试中/已完结），阻塞任意列均可标记 |
| 链表 / 中位数 sort_order | 整列重排（whole-column reorder） + 10-based gap | Phase 1 D-01 决策 | 期望基数（<50/列）下 O(n) 简单可测；中位数精度漂移 |
| 单 token 24h JWT | 单 token 24h（refresh 延后 v2） | Phase 1 D-18 | 演示够用；评审者切角色无需管理 refresh |
| `mattn/go-sqlite3`（cgo） | `glebarez/sqlite`（pure Go） | Phase 1 决策 | 交叉编译可行 |
| 软删除 `gorm.DeletedAt` | 显式 `status` 字段 + 禁用 `DeletedAt` | Phase 1 D-03 | 报表聚合不被隐式过滤污染 |
| 嵌套 v-model 拖拽（Vue 2） | `vuedraggable` `v-model`（Vue 3 SFC） | Vue 3.0 + vuedraggable 4.1.0 | `<script setup>` 直接 bind |
| `el-table` 处理百级行 | `el-table-v2` 虚拟滚动 | Element Plus 2.4+（2023） | Phase 4 物料万级；Phase 2 看板用 el-card 不需要 |
| 全局 JSON snapshot | snapshot + opID 守卫 | PITFALLS.md #7 | 避免两次 drop 串行竞态抹掉较新成功 |
| Admin 直调任何 API | 双端校验（path middleware + service ownership） | Phase 1 D-13 | 防止前端 v-perm 被绕过 |

**Deprecated/outdated（绝不采用）**:
- `mattn/go-sqlite3` / `gorm.io/driver/sqlite` —— cgo；Phase 1 已排除
- `vuedraggable` v2.x（Vue 2）—— 用 `vuedraggable@next` 4.1.0
- `vue-draggable-next`（Vue 2 时代 fork）—— 同样弃
- GORM `polymorphic:` 标签 —— 多表不支持；Phase 1 已排除
- 全局 store snapshot 直接覆盖 —— PITFALLS.md #7 标 race；用 opID 守卫

---

## Assumptions Log

> Phase 2 沿用 Phase 1 全部架构决策；新增项目仅是 D-04 enum 形态 + D-13 idempotent check。下列 claim 全部 **[ASSUMED]** 须 plan-phase 阶段用户确认（如有）。

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | vuedraggable@next 4.1.0 的 `:disabled` prop + `:move` 回调能完全覆盖阻塞态禁拖 + ownership 视觉拦截 | Pattern 4 | 若 API 行为不同，需改用 computed 跳过 v-for 或第三方库 |
| A2 | 10-based gap + 耗尽时 contiguous renumber 性能足够（每列 <50 张，O(n) 写穿） | Pattern 2 | 若未来扩到千级，需改为链表或批量 UPDATE 优化 |
| A3 | Pinia 2.3.x 的 setup store + `JSON.parse(JSON.stringify())` 深拷对 reactive ref 数组足够 | Pattern 3 | 若需支持 Date/Map/Set 等非 JSON 类型，须改用 `structuredClone` |
| A4 | viewer 不能拖 → 路径级 middleware 拦截 + UI `v-perm` 移除 handle 视觉 | Anti-Patterns | 若 viewer 通过 `admin` 角色切换绕过，前端无兜底；但这超出 Phase 2 范围 |
| A5 | WIP 软警告（仅前端）符合 D-14 锁定 | D-14 + BOARD-09 | 若用户期望后端硬拒，需扩 `ErrWipExceeded` 哨兵路径，本阶段不动 |
| A6 | Phase 1 D-20 的 4 列 + 8 工单种子已包含「阻塞态」「tester1/tester2 ownership」分布（D-24 已实现） | seed.go | 验证 `TestBatchDetailRealAggregationFromSeed` 仍返 counts.tasks=8 |
| A7 | Phase 1 seed.go 幂等性足以处理新增 4 个权限码（无需手动 SQL） | seed.go `seedPermissions` | 跑 `SeedIfEmpty` 自动补；测试覆盖 |

**If this table is empty**: 否 —— A1/A2/A3 是实现细节可选，A4/A5/A6/A7 风险低；规划阶段无强制用户确认事项。

---

## Open Questions (RESOLVED)

> All 7 open questions resolved in Phase 2 plans (02-01, 02-02, 02-03). The recommendations below have been adopted — see per-question RESOLVED markers.


1. **[RESOLVED]** **列重排 PATCH 形态：array 全量 vs 中心化 swap**
   - What we know: D-19 已锁 `PATCH /columns/reorder` 接收 `[{column_id, sort_order}, ...]` 全量 array；D-23 暗示 10-based gap
   - What's unclear: 若 batch 仅 4 列，全量 array 简单；扩到 8+ 列性能如何
   - Recommendation: **全量 array**（O(n) 写穿；简单可测；扩到 8 列仍秒级响应）— 采纳于 02-01 Task 1 column.go ReorderColumns

2. **[RESOLVED]** **跨列拖拽 single PATCH vs 双 endpoint**
   - What we know: D-19 已锁 `PATCH /tasks/:id/move` single endpoint
   - What's unclear: 单 PATCH 包含 column_id + sort_order；是否需要单独的 `reorderColumn` 给 tester 一次性调多张？
   - Recommendation: **single PATCH**（每次拖一张即触发一次；多张连续拖即多次 PATCH；opID 串行化）— 采纳于 02-01 Task 1 task.go MoveTask + 02-02 Task 1 stores/board.ts moveTask

3. **[RESOLVED]** **阻塞原因 D-06「其他」+ block_note 是否真的强制非空**
   - What we know: D-06 锁「提交时强制非空」
   - What's unclear: 强制是前端 `<el-form>` `:rules` 校验 + 后端 `service.Validation` 双重？
   - Recommendation: **双重**（前端 el-form `required` + 后端 `if reason==other && note=="" return Validation`）；service 单测覆盖 — 采纳于 02-01 Task 1 task.go BlockTask（IsValidBlockReason + reason==other 注记校验）+ 02-02 Task 2 BoardTaskBlockDialog form rules

4. **[RESOLVED]** **删空列（D-09 仅删非空列有迁移语义）走何路径**
   - What we know: D-09 强调「删非空列走迁移 + 事务」；D-19 `DELETE /columns/:id` 不区分空/非空
   - What's unclear: 删空列是否同样需要 `migrate_to_column_id`（UI 可在列空时直接走 delete 跳过 modal）
   - Recommendation: **后端接受 migrate_to_column_id=0 表示删空列**（service 跳过 UPDATE 直接 DELETE）；前端列空时 modal 自动隐藏目标列下拉 — 采纳于 02-01 Task 1 column.go DeleteWithMigrate（taskCount==0 || migrateToColumnID==0 guard，跳过 dst lookup 直接 DELETE）+ 02-02 Task 2 BoardColumnDeleteDialog 空列分支（发送 body {migrate_to_column_id:0}）

5. **[RESOLVED]** **createColumn 的 sort_order 默认值**
   - What we know: D-23 锁 sort_order 10-based gap
   - What's unclear: 新建列时 sort_order 默认 = 当前 batch max + 10？还是固定 = 当前列数+1？
   - Recommendation: **service 内查 batch max sort_order + 10**（与 reorder 逻辑一致）— 采纳于 02-01 Task 1 column.go CreateColumn

6. **[RESOLVED]** **createTask 的 sort_order 默认值**
   - What we know: 新建 task 进入指定 column
   - What's unclear: 追加到列末尾 vs 插到列开头
   - Recommendation: **追加到列末尾**（service 查 column max sort_order + 10）— 采纳于 02-01 Task 1 task.go CreateTask

7. **[RESOLVED]** **Phase 1 留下的 task_test.go 缺失**
   - What we know: Phase 1 测试覆盖 product/batch；task service 是 Phase 2 新写
   - What's unclear: task_test.go 与 board_test.go 是否独立文件
   - Recommendation: **拆 3 个测试文件**：`column_test.go`（column CRUD + reorder + migrate-transaction）、`task_test.go`（move + block + idempotent + ownership）、`board_test.go`（GetBoard 聚合 + RBAC 矩阵） — 采纳于 02-01 Task 2 三文件拆分

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go 1.24.x | 后端编译 | ✓（Phase 1 已验证） | go1.24.5 windows/amd64 | — |
| Node.js | 前端构建 | ✓ | v22.17.1 | — |
| npm | 前端依赖安装 | ✓ | 10.9.2 | — |
| vuedraggable@next 4.1.0 | 拖拽 | ✓（Phase 1 已 pin） | 4.1.0 | — |
| sortablejs 1.15.7 | 拖拽底层 | ✓（vuedraggable 4.1 peer 自动装） | 1.15.7 | — |
| Element Plus 2.10.x | UI 组件 | ✓（Phase 1 已 pin） | 2.10.x | — |
| Pinia 2.3.x | 状态管理 | ✓（Phase 1 已 pin） | 2.3.x | **不要升 v3/v4**（setup store API 变） |
| swag CLI | Swagger 重生成 | ✓（Phase 1 已装） | v1.16.4 | `go install github.com/swaggo/swag/cmd/swag@v1.16.4` |
| testify | 单测 | ✓（Phase 1 已用） | latest | — |

**Missing dependencies with no fallback**: 无

**Missing dependencies with fallback**: 无

---

## Validation Architecture

> `workflow.nyquist_validation: true` 在 `.planning/config.json` 已锁，本节必含。

### Test Framework

| Property | Value |
|----------|-------|
| Backend framework | Go `testing` stdlib + `github.com/stretchr/testify`（Phase 1 已用） |
| Backend config | 无；测试文件旁路于 service/handler |
| Backend quick run | `go test ./internal/service/board/... ./internal/handler/... -short -count=1` |
| Backend full run | `go test ./... -count=1` |
| Frontend framework | 暂无（Phase 2 不引入 Vitest；前端 e2e 手工 smoke） |
| Frontend config | 无 |
| Frontend quick run | N/A |
| Frontend full run | N/A |
| E2E smoke | 手动：`make build` + 浏览器 admin/tester/viewer 三角色逐一拖动 + 阻塞 + 删列 |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| BOARD-01 | GetBoard 聚合 columns + tasks | unit + integration | `go test ./internal/service/board/... -run TestGetBoard -v` | ❌ Wave 0 |
| BOARD-02 | admin CRUD column；tester/viewer 路径级 403 | integration | `go test ./internal/handler/... -run TestRBACMatrixOnBoard -v` | ❌ Wave 0 |
| BOARD-03 | 列头横拖 reorder 持久化 | unit + integration | `go test ./internal/service/board/... -run TestReorderColumns -v` | ❌ Wave 0 |
| BOARD-04 | 卡片跨列移动持久化 | unit + integration | `go test ./internal/service/board/... -run TestMoveTask -v` | ❌ Wave 0 |
| BOARD-05 | 失败回滚幂等 + opID 守卫 | unit（前端手工） | `go test ./internal/service/board/... -run TestMoveTaskIdempotent -v`（后端） | ❌ Wave 0 |
| BOARD-06 | 阻塞标记 6 原因 + 「其他」+ note 强制非空 | unit | `go test ./internal/service/board/... -run TestBlockTask -v` | ❌ Wave 0 |
| BOARD-07 | 阻塞卡 visual（前端手工） | manual smoke | 浏览器 | — |
| BOARD-08 | 后端拒收 `is_blocked=true` 的 PATCH /move | integration | `go test ./internal/service/board/... -run TestMoveBlockedTaskRejected -v` | ❌ Wave 0 |
| BOARD-09 | WIP 软警告（前端手工） | manual smoke | 浏览器超限列头变橙 | — |
| BOARD-10 | 删非空列事务迁移（注入 panic 验证回滚） | integration | `go test ./internal/service/board/... -run TestDeleteColumnMigrateRollback -v` | ❌ Wave 0 |
| BOARD-11 | tester ownership：跨用户 PATCH /move 403 | integration | `go test ./internal/service/board/... -run TestMoveTaskOwnership -v` | ❌ Wave 0 |
| BOARD-12 | admin+tester createTask / updateTask | integration | `go test ./internal/handler/... -run TestRBACMatrixOnTasks -v` | ❌ Wave 0 |
| ENG-01 | service 不引 gin/net/http | smoke | `bash scripts/check_layering.sh` | ✓（Phase 1 已建） |
| ENG-02 | 核心业务规则（blocked/ownership/idempotent）有单测 | covered above | above | ❌ Wave 0 |

### Sampling Rate

- **Per task commit**: `go test ./internal/service/board/... ./internal/handler/... -short -count=1`
- **Per wave merge**: `go test ./... -count=1`
- **Phase gate**: 上面 + `make swagger && make build && make cross-build` + 浏览器手工 smoke 三角色

### Wave 0 Gaps

- [ ] `internal/service/board/board.go` —— `GetBoard` 聚合
- [ ] `internal/service/board/column.go` —— `CreateColumn` / `UpdateColumn` / `DeleteWithMigrate` / `ReorderColumns`
- [ ] `internal/service/board/task.go` —— `CreateTask` / `UpdateTask` / `MoveTask` / `BlockTask` / `UnblockTask`
- [ ] `internal/service/board/errors.go` —— `ErrBlocked`
- [ ] `internal/service/board/block_reasons.go` —— const + `IsValidBlockReason`
- [ ] `internal/service/board/column_test.go` —— `TestCreateColumn` / `TestUpdateColumn` / `TestDeleteColumnMigrate` / `TestDeleteColumnMigrateRollback`（panic 注入）/ `TestReorderColumns`
- [ ] `internal/service/board/task_test.go` —— `TestCreateTask` / `TestMoveTask` / `TestMoveTaskIdempotent` / `TestMoveBlockedTaskRejected` / `TestMoveTaskOwnership` / `TestBlockTask`
- [ ] `internal/service/board/board_test.go` —— `TestGetBoard`（覆盖 empty batch / 满 seed batch）
- [ ] `internal/handler/board.go` —— 8 个 endpoint
- [ ] `internal/handler/board_test.go` —— `TestRBACMatrixOnBoard`（admin/tester/viewer × 8 endpoint）+ `TestMoveBlockedTaskReturns200_CODE_BLOCKED`（业务错误信封）
- [ ] `internal/handler/router.go` —— 改：扩 /batches/:id/board + /columns + /tasks 三分组
- [ ] `internal/model/rbac.go` —— 改：扩 4 perm code + matrix
- [ ] `internal/service/errors.go` —— 扩 `CodeBlocked` = 10014 + `ErrBlocked`
- [ ] `web/src/api/board.ts` —— 11 endpoint 封装 + BlockReason labels
- [ ] `web/src/stores/board.ts` —— snapshot/restore + opID + 7 actions
- [ ] `web/src/views/BoardView.vue` —— 双层 vuedraggable + 阻塞/WIP 视觉 + 删列 modal + 创建/编辑/阻塞 modal
- [ ] `web/src/views/BoardColumnEditDialog.vue` —— admin 列编辑
- [ ] `web/src/views/BoardColumnDeleteDialog.vue` —— admin 删列迁移确认
- [ ] `web/src/views/BoardTaskEditDialog.vue` —— admin+tester 任务创建/编辑
- [ ] `web/src/views/BoardTaskBlockDialog.vue` —— admin+tester 阻塞原因选择
- [ ] `web/src/views/BatchDetailView.vue` —— 改：加 `<el-tabs>` 三 tab
- [ ] Makefile —— `web-build` / `swagger` / `build` / `cross-build` / `test` / `smoke` 目标（Phase 1 已有，本阶段无需扩）

---

## Security Domain

> `workflow.security_enforcement` 缺省启用，本节必含。

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V1 Architecture | yes | 单二进制 + embed + 分层（handler/service/model）；service 不依赖 gin（D-04） |
| V2 Authentication | yes（Phase 1） | bcrypt + JWT v5；本阶段无新密码路径 |
| V3 Session Management | yes | JWT 在 header；本阶段不变 |
| V4 Access Control | yes | RBAC path-level（`RequirePerm`）+ data-level ownership（`actor.CanMutate`）；D-17/D-18 双端 |
| V5 Input Validation | yes | handler `ShouldBindJSON` + service `Validation` 字段级 + 枚举白名单（BlockReason） |
| V6 Cryptography | N/A（本阶段无新密码 / 加密路径） | — |
| V7 Error Handling | yes | 信封统一 + 哨兵 `ErrBlocked` → 200 + `code=BLOCKED`（业务错误，D-16 约定） |
| V11 Business Logic | yes | BOARD-08（阻塞拒收）+ BOARD-10（删列事务）+ BOARD-11（ownership）；service 单测覆盖 |
| V13 API and Web Service | yes | 信封 + Swagger + `/api/*` JSON 404（Phase 1 已锁） |

### Known Threat Patterns for {Go + Vue + SQLite + Board}

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| 越权拖动他人工单 | Elevation of Privilege | service `actor.CanMutate(task.AssigneeID)` 兜底（D-18）；测试 `TestMoveTaskOwnership` |
| 阻塞态绕过前端拖动 | Tampering | service 无条件 `if t.IsBlocked { return ErrBlocked }`（D-16）；测试 `TestMoveBlockedTaskRejected` |
| 删列丢工单（迁移失败） | Tampering | service `db.Transaction` 包住 UPDATE + DELETE（D-09）；测试 `TestDeleteColumnMigrateRollback`（panic 注入） |
| 删列指定错误 migrate target | Tampering | service 校验同 batch + 非源 + 非 terminal；前端 modal 目标下拉过滤 |
| WIP 硬拒破坏乐观更新 | Denial of Service | D-14 仅前端软警告；后端无 WIP 检查（保留扩展位） |
| 拖动制造 N 次 PATCH 抖动 | Denial of Service | D-13 service 幂等检查相同 `(column_id, sort_order)` 直接返 200 不写库；前端 opID 串行化避免双击 |
| Block reason 注入 | Tampering | service `IsValidBlockReason(r)` 白名单；前端 dropdown 限定选项 +「其他」note 强制非空 |
| Swagger 注释泄漏内部 schema | Information Disclosure | swag 仅生成 OpenAPI；不暴露密码字段（GORM `json:"-"` 已用于 User.PasswordHash） |

---

## Sources

### Primary (HIGH confidence)

- `docs/plans/2026-08-08-mfg-test-platform-design.md` — 完整数据模型 / 12 模块设计 / 设计说明清单（设计阶段权威）
- `.planning/phases/02-board/02-CONTEXT.md` — D-01~D-24 用户锁决策（规划阶段输入）
- `.planning/phases/02-board/02-DISCUSSION-LOG.md` — 4 个讨论区的替代方案（审计追溯）
- `.planning/phases/01-foundation/01-RESEARCH.md` — Phase 1 研究（架构不变量来源）
- `.planning/PROJECT.md` — 项目定位 / 核心价值 / 16 人日预算 / 已锁决策
- `.planning/REQUIREMENTS.md` — 86 项 v1 需求（BOARD-01~BOARD-12 含）
- `.planning/STATE.md` — 架构不变量（路由顺序 / DSN pragma / Service 禁 import gin / 扁平附件 / 枚举预留）
- `.planning/ROADMAP.md` — 7 阶段切分 + Phase 2 成功标准 5 条
- `.planning/research/SUMMARY.md` — 阶段切分 / Phase 1 必须锁定的 10 项架构不变量 / 冒烟测试
- `.planning/research/STACK.md` — 技术栈选型 + cgo 排除理由 + 版本矩阵
- `.planning/research/PITFALLS.md` — 10 大坑（#7 vuedraggable 状态一致为本阶段核心）
- `internal/model/board.go` — Phase 1 已建 `BoardColumn` + `TestTask`（本阶段不改 schema）
- `internal/handler/router.go` + `internal/handler/{auth,batch,product}.go` — Phase 1 handler / middleware 骨架
- `internal/service/{auth,product,batch}/` + `internal/service/errors.go` — Phase 1 service 三层 + sentinel
- `internal/middleware/rbac.go` + `internal/middleware/jwt.go` + `internal/middleware/actor_gin.go` — RBAC + JWT + Actor 注入
- `web/src/views/BatchDetailView.vue` — Phase 1 批次详情壳（本阶段加 tab）
- `web/src/stores/auth.ts` + `web/src/api/{http,auth,batch}.ts` — Phase 1 状态 + axios 拦截

### Verified at Research Time (direct registry/npm)

- `npm view vuedraggable dist-tags` → `{latest: "2.24.3", next: "4.1.0"}` — 与 D-21 pin 一致 [VERIFIED]
- `npm view sortablejs version` → `1.15.7` [VERIFIED]
- `npm view element-plus version` → `2.14.4`（Phase 1 pin 2.10.x minor bump 兼容）[VERIFIED]
- `npm view pinia version` → `4.0.2`（Phase 1 pin 2.3.x，**保持不升**）[VERIFIED]
- Phase 1 后端栈验证：`glebarez/sqlite v1.11.0` / `gin v1.10.0` / `gorm v1.25.x` / `golang-jwt/v5 v5.3.1` 全部 git ls-remote 命中

### Secondary (MEDIUM confidence)

- Vue 3 + vuedraggable@next 4.1.0 API surface（`:disabled` / `:move` / `@end` / `group`）—— 主要来自训练数据 + 仓库 README，需 plan-phase 阶段实测一次
- Element Plus `<el-tabs>` + `<el-badge>` + `<el-tooltip>` + `<el-icon>` —— 训练数据稳定，minor 兼容
- Pinia 2.3.x setup store `JSON.parse(JSON.stringify())` 深拷贝 —— 简单数据结构足够；复杂类型（Date）需 `structuredClone`

### Tertiary (LOW confidence) — 标 `[ASSUMED]`

- 7 条 Assumptions Log 内的全部项（A1~A7），特别是 A1（A3 配套）

---

## Metadata

**Confidence breakdown:**
- Standard Stack: **HIGH**（Phase 1 已验证；vuedraggable@next 4.1.0 / sortablejs 1.15.7 npm view 命中）
- Architecture: **HIGH**（D-01~D-24 用户锁 + Phase 1 10 项不变量）
- Pitfalls: **HIGH**（PITFALLS.md #7 + D-09/D-13/D-16/D-18 直接命中）
- API Contracts: **HIGH**（D-19/D-20 已锁）
- RBAC 双端: **HIGH**（D-17/D-18 锁路径级 + data-level）
- Pinia snapshot 模式: **MEDIUM**（训练数据 + opID 是经验方案，无 stack Overflow 案例背书；plan-phase 需手工验证两次 drop 串行场景）
- WIP 软警告 UX: **MEDIUM**（D-14 锁软警告，但具体 CSS / tooltip 文案未锁；Claude's discretion）
- 阻塞 CSS 视觉: **MEDIUM**（D-15 锁 `filter: grayscale(0.6)` 起步；具体颜色 + 锁图标来源未锁）

**Research date:** 2026-08-08
**Valid until:** 30 天（栈稳定；D-01~D-24 已锁；PITFALLS.md #7 是 vue3 拖拽核心）

---

## File Map (Planner 必读)

### 后端新建

| 文件 | 角色 | 涉及 Req |
|------|------|---------|
| `internal/service/board/board.go` | GetBoard 聚合 columns + tasks | BOARD-01 |
| `internal/service/board/column.go` | CreateColumn / UpdateColumn / ReorderColumns / DeleteWithMigrate | BOARD-02 / BOARD-03 / BOARD-10 |
| `internal/service/board/task.go` | CreateTask / UpdateTask / MoveTask / BlockTask / UnblockTask | BOARD-04 / BOARD-06 / BOARD-08 / BOARD-11 / BOARD-12 |
| `internal/service/board/block_reasons.go` | const + IsValidBlockReason + 标签 | BOARD-06 |
| `internal/service/board/errors.go` | ErrBlocked sentinel | BOARD-08 |
| `internal/service/board/{board,column,task}_test.go` | 单测：ownership / blocked / idempotent / migrate-transaction / RBAC | ENG-02 + BOARD-02~BOARD-12 |
| `internal/handler/board.go` | 8 endpoint handler + writeBoardError | BOARD-01 ~ BOARD-12 |
| `internal/handler/board_test.go` | handler 集成 RBAC + 业务错误翻译 | BOARD-02 / BOARD-08 / BOARD-11 |

### 后端修改

| 文件 | 改动 | 涉及 Req |
|------|------|---------|
| `internal/model/rbac.go` | 扩 4 行 PermBoardXxx + RolePermissionMatrix | BOARD-11 |
| `internal/service/errors.go` | 增 `CodeBlocked` + `ErrBlocked` | BOARD-08 |
| `internal/service/iface.go` | 增 `Board any` 字段（main.go 注入） | — |
| `internal/handler/api.go` | API 结构体增 `Board *BoardAggregate` 字段 | — |
| `internal/handler/router.go` | 增 `/batches/:id/board`、`/columns`、`/tasks` 三分组 + middleware | BOARD-01 ~ BOARD-12 |
| `cmd/server/main.go` | 装配 boardSvc.NewBoardService / boardSvc.NewColumnService / boardSvc.NewTaskService + 注入 API | — |

### 前端新建

| 文件 | 角色 | 涉及 Req |
|------|------|---------|
| `web/src/api/board.ts` | 11 endpoint + BlockReasonLabels | BOARD-01~BOARD-12 |
| `web/src/stores/board.ts` | snapshot/restore + opID + 7 actions | BOARD-04 / BOARD-05 |
| `web/src/views/BoardView.vue` | 双层 vuedraggable + 阻塞/WIP 视觉 + 4 modal 入口 | BOARD-01 / BOARD-03 / BOARD-04 / BOARD-07 / BOARD-09 / BOARD-12 |
| `web/src/views/BoardColumnEditDialog.vue` | admin 列 CRUD modal | BOARD-02 |
| `web/src/views/BoardColumnDeleteDialog.vue` | admin 删列迁移确认 modal | BOARD-10 |
| `web/src/views/BoardTaskEditDialog.vue` | admin+tester 任务创建/编辑 modal | BOARD-12 |
| `web/src/views/BoardTaskBlockDialog.vue` | admin+tester 阻塞原因选择 modal | BOARD-06 |

### 前端修改

| 文件 | 改动 | 涉及 Req |
|------|------|---------|
| `web/src/views/BatchDetailView.vue` | 加 `<el-tabs>` 三 tab（概览/看板/检验） | D-01 / D-02 |
| `web/src/api/board.ts` | （新建，但同前缀）与 batch.ts 同结构 | — |
| （无 router 改动；BatchDetailView 已存在） | — | — |

### 风险登记（planner 必读）

| 风险 | 触发条件 | 缓解 |
|------|---------|------|
| vuedraggable 4.1.0 API 不符训练数据 | plan-phase spike 一次 `:disabled`/`:move`/`:list` | 用 `v-model` + 备用 props；最坏退回 native SortableJS |
| 阻塞卡前端 `disabled` + 后端拒收双端断一处 | service 测试覆盖「绕过前端」 | handler 测试 `TestMoveBlockedTaskReturns200_CODE_BLOCKED` |
| 乐观回滚抹掉较新成功 drop | Pinia store 单测（手工） | opID 守卫；失败回滚仅复位受影响两列 |
| 删列迁移事务外有约束 | 测试注入 panic | tx 内全部 UPDATE + DELETE |
| Phase 1 seed 不补新 perm | 自动幂等（D-21 已设计） | 跑一次 SeedIfEmpty 即可 |
| Swagger 注释遗漏 | Phase 1 教训 | 每个新 handler 必带 `@Summary` 中文 + `@Tags Board` |

---

*Research prepared by gsd-phase-researcher for Phase 2: Board (ProMgr)*