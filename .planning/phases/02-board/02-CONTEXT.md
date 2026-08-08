# Phase 2: Board - Context

**Gathered:** 2026-08-08
**Status:** Ready for planning

## Phase Boundary

Phase 2 交付试制批次看板（BOARD-01 ~ BOARD-12）：列 CRUD + 列头横拖调序 + 卡片纵拖/跨列拖动 + 乐观更新失败回滚 + 阻塞维度（`is_blocked`）独立于列状态 + WIP 软警告 + 删非空列事务化迁移。Phase 1 已建 schema / RBAC / API 信封 / embed / SPA fallback，本阶段专注业务实现 + 前端拖拽体验。

## Implementation Decisions

### 入口位置（信息架构）
- **D-01:** Board 作为 **BatchDetailView 内 tab**（不另起路由），三个 tab 自左向右为 **概览 / 看板 / 检验**。原因：Phase 1 已建 BatchDetailView，扩 tab 不用新增菜单与路由；演示时一处容器走完「产品 → 批次 → 看板 → 检验」全流程。
- **D-02:** Tab 顺序：概览（默认落地，含工单 / 异常 / 检验的计数入口）→ 看板（拖拽演示主舞台）→ 检验（占位，下个阶段填）。
- **D-03:** tab 头部带计数 badge（工单数 / 异常数），从 Phase 1 batch detail 聚合接口复用。

### Block 原因管理形态
- **D-04:** Block 原因 **Go 端硬编码枚举**（不复用 `dict_defect_categories`，不另起 `dict_block_reasons` 表）。与 `TaskPriority` 同模式：DB 字段 `varchar(64)` 存枚举字符串，service 层 const 判权。Phase 5 NCR 模块如需类似枚举另起 dict。
- **D-05:** 6 项 const：
  - `equipment_borrowed`（设备借出）
  - `calibration`（校准）
  - `awaiting_sample`（等待样品）
  - `material`（物料）
  - `supplier`（供应商）
  - `customer`（客户）
- **D-06:** 第 7 项 **「其他」** 走 `block_note`（已存在字段）free text，UI 上选中"其他"时显示 textarea，提交时强制非空。

### 删列卡片迁移
- **D-07:** 弹 **确认 modal**（不自动迁移、不 inline 转移）—— modal 内容包含：原列名 + 待迁移工单数 + 目标列下拉 + 危险提示。失败回滚简单：整段在单事务内完成，service 报错即整体回滚。
- **D-08:** modal 目标列下拉 **默认选中 `sort_order` 最小的可接受列**，可接受定义：`is_terminal=false` 且非当前列。下拉项必须实时从 batch 全量列里过滤（用户在删除前可能改了 `is_terminal`）。
- **D-09:** 后端实现：service 事务内两步：a) 将待删列全部工单 `UPDATE` 到目标列 `column_id`，按目标列末尾追加（`sort_order = max + 10`）；b) `DELETE` 列。事务保证两步都成或都败。

### 乐观更新与失败回滚
- **D-10:** Pinia store 内 store 在拖拽 **drop 触发** 时深拷贝一份 `boardSnapshot`。`boardSnapshot` 用于失败回滚；成功后立即 GC（快照生命周期 = 一次 PATCH 请求）。
- **D-11:** Drop 时 **零延迟本地落位**（直接修改 reactive store），**同时** `asyncio`/Promise 链上发起 PATCH。PATCH 失败（HTTP 4xx/5xx 或网络异常）时：a) `ElMessage.error('更新失败，已恢复')`；b) 用 `boardSnapshot` 整个 store 复位；c) 卡片弹回用 Vue `<TransitionGroup>` 的 enter/leave 动画给视觉反馈（约 200-300ms）。
- **D-12:** 拖动过程中**不**做实时 PATCH（不累积版本），仅本地 store 变；只有 drop 才落定。BOARD-05 「零等待」要求即满足。
- **D-13:** 后端在 service 层校验幂等：相同 `(column_id, sort_order)` 的 PATCH 直接返 200 + 不写库（避免 dropped → re-dropped 重复请求造成抖）。

### WIP 软警告（已锁 — 强调）
- **D-14:** WIP 行为仅 UI 软警告：列头计数 > WIP 上限时，列头背景变橙色 + 显示告警图标；**不**做后端硬拒绝（不破坏 BOARD-05 零等待 + 乐观更新语义）。后端记录 `wip_limit` 仅供前端读取 + Phase 7 报表聚合。

### 阻塞卡视觉与不可拖
- **D-15:** 阻塞卡视觉处理：a) 卡片底色变灰色（`filter: grayscale(0.6)` 或 Element Plus `el-card` 自定义类）；b) 卡片左上角显示 `<el-tooltip>` 锁图标 + 阻塞原因文字；c) 拖拽 handle 在阻塞态下 `cursor: not-allowed` 且不响应 `mousedown` 的拖拽逻辑。
- **D-16:** 后端 **service 层强制拒收** `is_blocked=true` 的工单移动 PATCH（不依赖前端拦截），返 `ErrBlocked` 哨兵错误 → handler 映射 HTTP 200 + code=`BLOCKED`（业务错误信封约定）+ message 包含工单 ID 与原因。

### RBAC 双端在 Phase 2 的具体落点
- **D-17:** 路径级权限中间件：
  - `board:column:create/update/delete` → admin only
  - `board:task:create/update/delete` → admin + tester
  - `board:task:move`（PATCH column_id/sort_order）→ admin + tester（**外加** service 层数据级 ownership）
  - `board:read` → 全员（含 viewer）
- **D-18:** 数据级 ownership：`tester` 角色发起 `board:task:move` 时，service 层检查 `task.assignee_id == actor.UserID`，否则返 `ErrForbidden`。`admin` / `viewer` 旁路。`viewer` 在路径层就被禁——路径层返回 403。

### API 合约（与 Phase 1 信封约定保持一致）
- **D-19:** 列 CRUD：
  - `GET /api/v1/batches/:batch_id/board` → 返回完整看板（columns + tasks_by_column）
  - `POST /api/v1/batches/:batch_id/columns` → admin 新建列
  - `PATCH /api/v1/batches/:batch_id/columns/reorder` → 列头横拖（payload: `[{column_id, sort_order}, ...]`）
  - `PATCH /api/v1/columns/:column_id` → admin 改 name/color/is_terminal/wip_limit
  - `DELETE /api/v1/columns/:column_id` → admin 删列（payload 含 `migrate_to_column_id`）
- **D-20:** 工单 CRUD + 移动：
  - `POST /api/v1/columns/:column_id/tasks` → 创建工单（BOARD-12）
  - `PATCH /api/v1/tasks/:task_id` → 改 title/product_model/description/priority/assignee
  - `PATCH /api/v1/tasks/:task_id/move` → 移动（payload: `{column_id, sort_order}`）；service 层校验非阻塞 + ownership。
  - `POST /api/v1/tasks/:task_id/block` → 设 `is_blocked=true` + reason + note
  - `DELETE /api/v1/tasks/:task_id/block` → 解除阻塞
  - `DELETE /api/v1/tasks/:task_id` → 软业务删（保留记录）

### frontend 实现细节（planner 选择，但已锁方向）
- **D-21:** 拖拽库：**`vuedraggable@next` (v4.1.0)** —— 已 pin 在 `package.json`，与 Vue 3 / SortableJS 兼容。列头横拖用 `vuedraggable` + `direction="horizontal"`；卡片纵拖/跨列用 `group="cards"` 跨列共享。
- **D-22:** 卡片视觉：Element Plus `el-card` + 自定义类，阻塞态走 `<style scoped>` 的 CSS 条件 class。
- **D-23:** Sort numbering 走 **10-based gap**（如 10/20/30）—— 拖到首/末/中间时 `Math.floor((prev + next) / 2) * 10`，gap 耗尽时触发整列 renumber（10/20/30 重排）。这是实现细节，planner 可选 contiguous renumber；本决策默认 10-based。

### 种子补充（与 Phase 1 D-20 对齐）
- **D-24:** Phase 1 D-20 已种 4 列 + 8 工单。本阶段在种子层为工单分布补一些变化（如 2-3 张分配给 tester1 / tester2，方便演示 ownership 拦截）。

## Claude's Discretion

下列战术细节由 planner / executor 自行决定（已与用户确认不在决策范围）：
- Sort numbering 10-based gap vs contiguous renumber（默认 10-based）
- 跨列拖拽的 single PATCH vs two-endpoint（默认 single PATCH 到 `/tasks/:id/move`）
- 列重排的 PATCH 形态（array 重排 vs 中心化 swap）（默认全量 array 提交）
- 阻塞卡视觉的具体 CSS 变量值（`filter: grayscale(0.6)` 起步）

## Canonical References

Downstream agents MUST read these before planning or implementing.

### Project context
- `.planning/PROJECT.md` — 项目定位 / 核心价值 / 16 人日预算 / 已锁决策
- `.planning/REQUIREMENTS.md` — BOARD-01 ~ BOARD-12 完整验收口径（v1 requirement traceability 中标 Phase 2）
- `.planning/STATE.md` — Phase 1 架构不变量（路由顺序 / SQLite DSN pragma / Service 禁 import gin / 扁平附件 / 枚举预留）
- `.planning/ROADMAP.md` — Phase 2 成功标准（5 条）+ 与 Phase 3 的依赖边
- `.planning/phases/01-foundation/01-CONTEXT.md` — Phase 1 已锁决策全集（23 条 D-01~D-23），本阶段不重提

### Research
- `.planning/research/SUMMARY.md` §实施模式 — Phase 切分 / Phase 2 必须沿用 Phase 1 锁定的 10 项不变量
- `.planning/research/ARCHITECTURE.md` — 单二进制 / 分层意图 / DSN pragma 来源
- `.planning/research/STACK.md` — Vue 3.5 + Element Plus 2.10 + vuedraggable@next 4.1.0 版本矩阵
- `.planning/research/PITFALLS.md` §Vue 3 drag pitfalls — GORM AutoMigrate 改枚举 / 拖拽 ref 重渲 / SortableJS 资源清理
- `.planning/research/FEATURES.md` — WIP / EVT/DVT/PVT / 8D / 5M1E 行业术语口径

### Authoritative design doc
- `docs/plans/2026-08-08-mfg-test-platform-design.md` — Phase 2 模块设计 / BoardColumn + TestTask 数据模型 / 关键字段语义
- `internal/model/board.go` — 已建 `BoardColumn` + `TestTask` model（**Phase 1 已交付**，本阶段不重写）

### Existing implementation
- `internal/handler/router.go` + `internal/handler/{auth,batch,product}.go` — Phase 1 已建 handler / middleware 骨架；按相同风格继续
- `internal/service/{auth,product,batch}/` + `internal/service/errors.go` — service 三层分层 + `ErrForbidden` 哨兵
- `internal/middleware/` — RBAC + Actor ctx 注入（`RequirePerm`）
- `web/src/views/BatchDetailView.vue` — 已建批次详情页壳，本阶段加 tab
- `web/src/router/` + `web/src/directives/` — `v-perm` + 路由守卫已配置
- `web/src/api/` — axios 实例 + 拦截器（Bearer / 401 / 非 0 code 弹 toast）

## Existing Code Insights

### Reusable Assets
- **`internal/model/board.go`**：`BoardColumn` + `TestTask` model 字段已就位（`is_blocked`/`is_terminal`/`wip_limit`/`sort_order`/`block_reason`/`block_note`），Phase 1 写好的字段直接用，不改表。
- **种子（D-20）**：已种 4 列（待测 / 测试中 / 已完结 / 阻塞）+ 8 工单，演示打开就有料。
- **`v-perm` 指令**：前端禁拖拽 handle 只需 `:disabled="!canMove"` + `<el-tooltip>` 提示不可拖。
- **BatchDetailView**：现有聚合 `taskCount / ncrCount / recordCount`，新 tab 头复用这套数。

### Established Patterns
- **三层分层**：handler（参数校验 + 信封）/ service（业务）/ model（GORM）。Phase 1 已写 `internal/service/errors.go` 定义哨兵；本阶段补 `ErrBlocked` / `ErrWipExceeded`（后者保留扩展位但本阶段不返）。
- **API 信封**：业务错误（校验失败、阻塞不能拖）→ HTTP 200 + code≠0；权限 / 资源缺失 → 真 HTTP 4xx + 同一信封。Phase 2 沿用，不变。
- **Actor 注入 ctx**：`service.Xxx(ctx, ...)` 拿 `actor.FromCtx(ctx)` 判权。tester ownership 校验走此模式。
- **分页元信息**：`{items, total, page, page_size}`。看板接口是聚合（columns + tasks_by_column），不走分页元信息——特例。

### Integration Points
- **路由**：Phase 2 新增的 batch board endpoint 落到 `internal/handler/router.go` 的 `/api/v1` 分组。**注册顺序**严格沿 Phase 1 D-20 不变：API → Swagger → `/uploads` → `/assets` → NoRoute。
- **embed**：前端 `web/dist/` 已 embed；新建 `BoardView` 子组件 import 即用。
- **Swagger**：所有新 endpoint 必须写中文 `// @Summary` + 英文 `Tags` + 完整 `Param` / `Success` / `Failure` 定义，然后 `swag init` 重新生成。
- **前端**：新依赖 0；`vuedraggable@next` 已在 `package.json`。`Sortable` 实例在 `onUnmounted` 显式销毁避免泄漏（`PITFALLS.md` 已警示）。

## Specific Ideas

- **演示叙事开场**：admin 登录 → 进产品 → 进 EVT 批次 → 切到「看板」tab → 拖一张「待测」卡到「测试中」→ 显式阻挡一张「物料」卡（在下拉选「物料」）→ 拖「物料」卡到「测试中」被前端禁 + 后端即便绕过也返 `BLOCKED`。演示完整 RBAC + 阻塞语义。
- **演示切角色**：登录页「一键登录 tester」按钮（Phase 1 D-19）→ tester 视角只看到自己名下工单可拖，他人工单拖拽 handle 不显示 + 越权 PATCH 返 403。
- **演示删列**：选一列含 3 张卡 → 删 → modal 弹「3 张卡迁移至 [测试中] 并删除 [待测]」 → 确认 → 卡片平滑过渡到目标列 → 列消失。事务性保证失败整体回滚。
- **关键代码定位**（演示可讲）：
  - service 层 ownership 检查 → `internal/service/board/task_move.go:checkOwnership()`
  - 阻塞 PATCH 拒收 → `internal/service/board/task_move.go:checkNotBlocked()`
  - 删列事务 → `internal/service/board/column_delete.go:txMigrateAndDelete()`
  - 前端快照回滚 → `web/src/stores/board.ts:snapshot()` / `restore()`

## Deferred Ideas

- **WIP 硬拒绝（API 拒收）**：本阶段不实施（D-14 已锁为软警告）。如未来要做，扩 `ErrWipExceeded` 哨兵即可。
- **Block 原因 admin 可维护**：本阶段 Go 硬编码枚举足够（D-04 已锁）；如未来需要，做 `dict_block_reasons` 表加管理 UI 即可，是隔离增量。
- **看板实时协作**（多人同时拖）：v1 明确排除（PROJECT.md / Out of Scope 已锁）。
- **卡片懒加载**（千级工单）：当前每列 <50 张，拖拽性能 OK；扩到千级再做虚拟滚动。
- **TestTask 评论 / 通知**：v2 需求。

---
*Phase: 2-Board*
*Context gathered: 2026-08-08*
