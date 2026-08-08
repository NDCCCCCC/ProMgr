# Phase 4: Materials - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-08-08
**Phase:** 4-Materials
**Areas discussed:** DSL expression filter design, Attachment orphan cleanup driver, Material detail information architecture, Column scheme persistence location
**Parallel execution note:** Phase 4 planning executed concurrently with another session's Phase 2 (Board) execution. Discussion scoped to Phase 4 domain only.

---

## DSL Expression Filter Design (MAT-04 / MAT-05)

| Option | Description | Selected |
|--------|-------------|----------|
| 自研简易 AST | ~500 行无依赖；中文标签 + schema 列名双映射；含行号错误提示 | ✓ |
| 引入 expr-lang/expr | 功能强但 +300KB 黑盒依赖，错误提示难包装 | |
| 降级为多条件组合 | 牺牲 MAT-04 「表达式筛选」原文语义（范围削减） | |

**User's choice:** 自研简易 AST
**Notes:** 用户首选无依赖且与现有锁（Phase 1 不引第三方无关表达式库）一致。生命周期限定枚举集 + 人话错误提示作为额外可讲点。

## Attachment Orphan Cleanup Driver (ATT-03)

| Option | Description | Selected |
|--------|-------------|----------|
| 本次 stub 手动 API + cron 预留 | Phase 4 暴露 `POST /api/v1/attachments/gc`（admin）；Phase 6 cron 调同一 service 函数 | ✓ |
| 本次直接接入 cron 框架 | 越界（属于 Phase 6 main scope） | |
| 只记表不写清理函数 | 最低度交付，演示缺清理能力 | |

**User's choice:** 本次 stub 手动 API + cron 预留
**Notes:** Phase 6 只需写一个 cron job wrapper 调 `attachment.RunGC(ctx)` 即可，不破坏 Phase 6 接力点。

## Material Detail Information Architecture (MAT-06/07/08)

| Option | Description | Selected |
|--------|-------------|----------|
| 详情页 Tab 切换 | 4 tab：基本信息 / 供应商 / 替代料 / 关系图谱；交互集中 | ✓ |
| 独立路由分离 | 图谱独立 `/materials/:id/graph` 路由 | |
| 同页纵向全展开 | 万级列表下多层栈表体验差 | |

**User's choice:** 详情页 Tab 切换
**Notes:** 与 BatchDetailView 三 tab 模式一致 (Phase 2 D-01 已锁)，交互一致降低评审者认知成本。

## Column Scheme Persistence (MAT-03)

| Option | Description | Selected |
|--------|-------------|----------|
| 后端 user-scoped | 新建 `user_column_schemes` 表，跨设备/跨浏览器复用 | ✓ |
| localStorage | 零成本；换浏览器丢设置 | |

**User's choice:** 后端 user-scoped
**Notes:** 用户提到跨设备需求；与"保存并命名复用"的需求语义最贴。注意：D-01 已锁不改表——本决策是 D-01 的例外（新表 user_column_schemes 是 ALTER 之外，但属于增量建表；语义上不算"改表"而是"加表"，需在 Phase 1 后追加"D-24 新表豁免"批注留给后续阶段审计）。本决策用新建表而非 users 表 JSON 字段，规避 users 表胖 + 并发写锁两个问题。

---

## Claude's Discretion

用户在 4 个 area 全部采纳推荐项，无 "you decide" 项目；其余决策 (DSL parser 实现技术 / ECharts 力导向图配置 / 列方案 scope 枚举值 / 附件上传并发设置) 走 Claude's Discretion（详见 CONTEXT.md 章节）。

## Deferred Ideas

Items that emerged during discussion but belong to other phases or v2:

- **物料 - 业务物料清单**（哪些批次用了哪些物料）—— 跨 Phase 3 业务关联，本阶段不引 UI 编辑器
- **物料价格历史与成本趋势** —— v2 需求
- **物料审批流程**（申请新增 / 修改）—— v2 需求
- **替代关系反向传导** —— UI 显示上游，不实施自动传导
- **附件病毒扫描 / 哈希去重** —— v2，本阶段仅存 `checksum`
- **物料 PDF 规格书 OCR 解析** —— v2
- **完整 DSL 函数库**（LEN/UPPER/DATE） —— v2
- **GC 调度驱动** —— Phase 6 cron，本阶段只 stub service 函数

## Parallel Execution Notes

| 维度 | 说明 |
|------|------|
| Owner | 本会话（Phase 4 planning + execute） |
| Phase 2 Owner | 另一会话继续执行 |
| 文件 ownership 划分 | 见 CONTEXT.md §Parallel Execution Boundary |
| 共享文件 | router.go / main.go 各自 append；web/dist/ 不 rebuild；DB 文件用 `promgr_phase4.db` 隔离 |
| 合并到主线时点 | Phase 2 收尾 + Phase 4 plan/execute 收尾后单点合并（5 步：schema 合并 + DB rename + dist rebuild + swag + seed merge） |
| 风险 | 低-中，按 ownership 严格执行即可避免冲突 |
