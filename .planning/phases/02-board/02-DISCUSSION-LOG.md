# Phase 2: Board - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-08-08
**Phase:** 2-Board
**Areas discussed:** Board 入口位置, Block 原因管理形态, 删列卡片迁移 UX, 乐观更新/回滚策略

---

## Board 入口位置

| Option | Description | Selected |
|--------|-------------|----------|
| 独立路由 `/board/:batchId` | 自成一页；BatchDetailView 保持轻量（清单 + 计数入口），点 '查看看板' 跳转。URL 深链接友好 | |
| **BatchDetailView 内 tab** | 复用现有 BatchDetailView，三 tab：概览 / 看板 / 检验；无需新路由、菜单与面包屑更紧凑 | ✓ |
| 同页内两栏（概览左 / 看板右） | 展开式布局，单页沉浸但响应式压力大 | |

**User's choice:** BatchDetailView 内 tab（推荐）
**Notes:** 三 tab 顺序约定为 概览 / 看板 / 检验。

---

## Block 原因管理形态

| Option | Description | Selected |
|--------|-------------|----------|
| **Go 端硬编码枚举** | service 内部 const 数组，DB 字段 varchar 自由文本；Phase 2 最小实现，与 TaskPriority 模式一致 | ✓ |
| 复用 `dict_defect_categories` 表 | block_reason 作为 DictDefectCategory 的 subtype 之一，复用后台字典加载；但缺陷分类与阻塞原因语义不同，混用字典会牵强 | |
| 新增 `dict_block_reasons` 表 + admin UI | 完全可配置；增加一张表 + 管理 UI；实现成本高，且 MVP 阶段 admin 实际不会改 | |

**User's choice:** Go 端硬编码枚举（推荐）
**Notes:** 6 项 const + 第 7 项「其他」走 `block_note` free text。`equipment_borrowed` / `calibration` / `awaiting_sample` / `material` / `supplier` / `customer` + `other (with note)`。

---

## 删列卡片迁移 UX

| Option | Description | Selected |
|--------|-------------|----------|
| **确认 modal + 目标列下拉** | 明确意图：'将 N 张卡片迁移至 [列名] 并删除 [原列]'。失败回滚简单（事务），演示时一眼看清效果 | ✓ |
| 自动迁移到相邻列 | 点删除即生效，卡片去 sort_order 最小的下一列。零交互但用户失去精确控制 | |
| inline transfer（行内拖到目标列再点删） | 用户先把所有卡片拖走，列变空后再删。表达自然但要走两步 | |

**User's choice:** 确认 modal + 目标列下拉（推荐）
**Notes:** 默认目标列是 sort_order 最小且 is_terminal=false 的列，用户可手动改。

---

## 卡片拖拽乐观更新/回滚策略

| Option | Description | Selected |
|--------|-------------|----------|
| **Pinia store 深拷贝快照 + 失败回滚** | 拖拽松手瞬间深拷一份 store，PATCH 失败时整个 store 复位。最简单、回滚视觉无缝 | ✓ |
| id 级精准回滚（前后位置对比） | 只记录被移动卡片的 (oldColumnId, oldSortOrder)；失败时把这一张卡片移回原位 | |
| 乐观不做、等待服务端返回 | 松手 → loading → 成功后刷新列表。最简单但违反 BOARD-05 '零等待'要求，不能采用 | |

**User's choice:** 全量快照 + 失败回滚（推荐）
**Notes:** Drop 时本地落位（零延迟）+ 同时发起 PATCH；失败时 ElMessage.error + store 复位 + 卡片弹回原位动画。

---

## Claude's Discretion

- 排序策略：sort numbering 10-based gap vs contiguous renumber（默认 10-based，落入两端/中间自动 gap；耗尽时整列 renumber）
- 跨列移动 API：single PATCH `/tasks/:id/move` vs split column-update + reorder（默认 single）
- 列重排 PATCH 形态：array 重排（`[{column_id, sort_order}, ...]`） vs 中心化 swap
- 阻塞卡视觉具体 CSS：`filter: grayscale(0.6)` 起步；锁图标 `<el-icon><Lock /></el-icon>` + tooltip

## Deferred Ideas

- **WIP 硬拒绝（API 拒收）**：本阶段只做软警告（视觉告警），不实施硬拒绝。`ErrWipExceeded` 哨兵位置预留，未来扩展。
- **Block 原因 admin 可维护**：本阶段 Go 硬编码枚举足够；如需配置化做 `dict_block_reasons` 表 + 管理 UI，是隔离增量。
- **看板实时协作（WebSocket 多人同步）**：v1 明确排除，超预算、非 技术关键词。
- **卡片懒加载 / 虚拟滚动**：当前每列 <50 张卡，拖拽性能 OK；万级再做。
- **TestTask 评论 / @提醒 / 操作审计**：v2 需求。
