# Research Summary — ProMgr

> 综合 STACK.md / FEATURES.md / ARCHITECTURE.md / PITFALLS.md
> 消费者：gsd-roadmapper（Vertical MVP，7 阶段，每阶段交付 DB+API+UI 端到端切片）

## Executive Summary

技术栈已锁定并验证为**纯 Go**：`CGO_ENABLED=0` 交叉编译可行，前提是 `glebarez/sqlite`（→ `modernc.org/sqlite`）无 cgo，整条依赖链已审计通过。风险集中在三处：

1. **Phase 1 架构不变量** —— 现在便宜，后期retrofit 极痛；
2. **事务原子性** —— 主表/子表/附件同事务写入；
3. **领域术语** —— 设计文档有 4 处偏差，有经验的制造业评审者会当场发现。

核心闭环（产品→批次→看板→检验→NG→NCR/8D→报告→帕累托）不可协商，其余均可按序削减。

## 锁定的技术栈（已验证版本）

**后端**：Go 1.24 · gin v1.10 · gorm v1.25.12 · glebarez/sqlite · golang-jwt/v5 v5.2.1 · robfig/cron/v3 v3.0.1 · **excelize/v2** v2.8.1 · swag v1.16.4

**前端**：Vue 3.5 · Element Plus 2.10 · Pinia 2.3 · ECharts 5.6 · vuedraggable@next 4.1 · vue-pdf-embed 1.2 · xlsx 0.18.5

**明确排除**：`mattn/go-sqlite3`（cgo）· `gorm.io/driver/sqlite`（包 mattn → cgo）· `vuedraggable` v3 / `vue-draggable-next`（Vue 2 时代）· 默认 `el-table` 处理 ≥1k 行（无虚拟化）· excelize v1（已废弃，图像功能需 cgo）

## Phase 1 必须锁定的架构不变量

这些现在做便宜，后期改极痛。**Phase 1 不落实即为技术债**：

1. **路由顺序**：API → Swagger → /uploads → /assets → NoRoute。NoRoute 必须守卫 `/api/*` 路径，否则 JSON 404 会返回 HTML
2. **embed**：`//go:embed all:web/dist` + `fs.Sub` 定根
3. **SQLite DSN**：`?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL&_txlock=immediate` + `SetMaxOpenConns(8)`
4. **Sentinel errors** 分层定义
5. **`internal/service` 禁止 import gin/net/http** —— 接收 `context.Context`；建议 CI grep 检查
6. **手写 DI** 于 `cmd/server/main.go`，不引入 DI 框架
7. **SSE Hub** 与 **scheduler** 在 Phase 1 起壳（空任务表）
8. **JWT 策略**：MVP 单一 24h access token，refresh token 延后 v2
9. **附件模型**：扁平 `biz_type+biz_id` + 复合索引，**不用** GORM `polymorphic:` 标签（多表场景不支持），FK 由 service 层保证
10. **枚举预留**：lifecycle 加 **LTB**；NCR 状态机预留 **Pending Disposition**

## 建议阶段切分（7 阶段）

| # | 阶段 | 天 | 内容 |
|---|---|---|---|
| 1 | Foundation | D1–D2 | 20+ 表全量 schema · embed+Gin+SPA fallback · GORM+SQLite(WAL) · JWT+RBAC 双端 · Product/Batch CRUD · Swagger。**锁定全部不变量** |
| 2 | Board | D3–D4 | BoardColumn+TestTask · 双层拖拽 · 乐观更新+回滚 · `is_blocked` · WIP · 删列迁移 |
| 3 | Test | D5 | TestParam · 动态 `:prop="items.${index}.x"` 表单 · 自动 OK/NG · 主+子+附件单事务 |
| 4 | Materials | D6–D9 | Attachment(temp→confirmed+GC) · Material CRUD(LTB 种子) · `ElTableV2` 虚拟滚动 · DSL 筛选 · ECharts 图谱 |
| 5 | NCR/8D | D10–D11 | NCR 状态机(含 Pending Disposition) · 鱼骨图 SVG + 5M1E + 5Why |
| 6 | Report/Sched | D12–D14 | html/template + PDF/Excel · cron DB-scan 调度 · SSE 批量导入 · Mock ERP/MES |
| 7 | Dashboard | D15–D16 | 帕累托(双轴+80% markLine) · NG 趋势 · 5M1E 分布 · 问题库 · service 单测 · 交叉编译 · README |

**严格串行**：3→5（NCR 依赖 TestRecord）· 5→7（帕累托拉取 NCR）· 5→6（自动出报告任务依赖 NCR）

**可并行**：1↔4 物料（仅 schema 依赖）· 1↔6 调度骨架 · 4 附件↔6 cron GC（经 `GCOlderThan()` 契约）

**建议 `--research-phase`**：2（拖拽/回滚）· 3（动态表单）· 4（DSL tokenizer + 虚拟滚动）· 7（帕累托双轴）
**可跳过研究**：1 · 5 · 6（模式成熟，文档充分）

## 领域术语修正（已并入 REQUIREMENTS.md）

| 偏差 | 修正 |
|---|---|
| lifecycle 缺 **LTB**（Last Time Buy） | 扩为 量产/NRND/**LTB**/EOL；种子数据须覆盖以便演示筛选 |
| NCR 状态机缺 **Pending Disposition** | 补处置会签卡点 —— 这正是 NCR 区别于软件 Bug 之处（返工/挑选/让步接收/报废需签核） |
| **D8** 经典定义为"团队祝贺" | 保留结案+沉淀实现，README 说明为有意选择 |
| D5/D6 被合并 | **保持分立**（永久对策 PCA 与效果验证是两件事） |

## 明确分歧（未取平均，已裁决）

| 议题 | 分歧 | 裁决 |
|---|---|---|
| 调度器实现 | STACK 建议 `cron.WithSeconds()`；ARCHITECTURE 主张 DB-scan（`@every 1m` 查 `schedule_jobs`） | **用 ARCHITECTURE 方案** —— 重启可存活，无需动态重注册 |
| 附件模型 | 一致 | 扁平 `biz_type+biz_id` + 复合索引，**不用** GORM polymorphic 标签 |
| lifecycle 枚举 | FEATURES 主张加 LTB，其余沉默 | **加 LTB** |
| JWT refresh token | STACK 标为可选 | **延后 v2**，MVP 单 24h token |

## 范围削减顺序（闭环在每次削减后仍存活）

1. Mock ERP/MES → 仅静态日志
2. Excel 流式导入 + SSE → 手工 CRUD
3. 调度 UI / 自动报告 → 仅保留可调用的 service 函数
4. 物料 DSL + 力导向图 + 列方案 → 基础 CRUD
5. 附件预览（图片以外）→ 仅多传 + GC
6. NCR 精修 → 固定 5M1E + D1–D8 流程
7. 附加报表 → 仅帕累托 + 一张 NG 汇总

**绝不削减**：主闭环端到端 · RBAC 双端校验 · 事务边界 · 交叉编译冒烟 · 附件孤儿生命周期

## 置信度与待验证缺口

**整体 HIGH**。STACK: HIGH（cgo 断言经 Context7 传递依赖审计）· ARCHITECTURE: HIGH（DSN pragma / Gin / GORM 事务均经 Context7 验证）· FEATURES: 术语定义 HIGH，竞品归因 LOW-MEDIUM · PITFALLS: 栈相关 HIGH，库版本边缘行为 MEDIUM

**roadmapper / plan-phase 需在规划期验证**：

1. `vue-pdf-embed` worker/CSP API 面 —— **LOW 置信**，建议 Phase 4/6 spike
2. SheetJS 0.18.5 vs 0.20.x 定版决策
3. cron `next_run_at` 首次执行处理
4. 力导向图 CPU 上限（种子数据建议 ≤50 物料、≤5 供应商）
5. GORM `AutoMigrate` 在上述枚举修正后的 rename 行为

## Phase 1 冒烟测试（先于任何功能开发）

`CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` 必须在 D1 跑通并纳入 Makefile —— 尽早捕获 cgo 回归。SPA fallback 模式建议留半天 spike。
