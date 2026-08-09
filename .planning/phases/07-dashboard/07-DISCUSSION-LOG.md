# Phase 7: Dashboard - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-08-09
**Phase:** 7-Dashboard
**Areas discussed:** 仪表盘布局与全局筛选, 图表下钻与联动, 问题库检索 + ANLY-06 取舍, 工程化收口（make build + README + 门禁）

---

## 仪表盘布局与全局筛选

| Option | Description | Selected |
|--------|-------------|----------|
| 一屏全显 + 全局筛选 (推荐) | 单一 /analytics + 顶部 filter bar（产品/批次/时间范围）→ 驱动 4 图网格 + 问题库检索栏 | ✓ |
| 一屏全显，无筛选 | 全量聚合、不可筛选；service 层最简 | |
| 分路由多页 | /analytics/pareto, /analytics/trend... 每页一图 | |
| Let Claude decide | 以推荐方案为准 | |

**User's choice:** 一屏全显 + 全局筛选 (推荐)

**Notes:** 用户接受推荐的单页 + 全局筛选形态。Service 层每个聚合查询接收 `AnalyticsFilter` 结构（ProductID / BatchID / Since）。

---

## 图表下钻与联动

| Option | Description | Selected |
|--------|-------------|----------|
| 下钻 + 仅根因 (推荐) | 帕累托柱 click → /ncrs?defect=&from=analytics；5M1E 仅 is_root=true | ✓ |
| 下钻 + 全部原因 | 同上下钻；5M1E 统计全部 cause 记录 | |
| 静态 + 仅根因 | 全部图表只读不可点；5M1E 仅根因 | |
| Let Claude decide | 推荐选项 1 | |

**User's choice:** 下钻 + 仅根因 (推荐)

**Notes:** 复用 Phase 5 D-27 的 NCR 列表 defect 筛选支持；URL 加 `from=analytics` 标识来源便于回跳。5M1E 仅根因反映「根因集中在哪里」而非「调查投入」。

---

## 问题库检索 + ANLY-06 取舍

| Option | Description | Selected |
|--------|-------------|----------|
| LIKE + 砍 ANLY-06 (推荐) | LIKE %kw% over DefectCode+RootCausesJSON+PCASummary；ANLY-06 按削减顺序 #2 砍掉 | ✓ |
| LIKE + 留 ANLY-06 简版 | 检索同上；ANLY-06 做简版（同一 defect_code 最近 N 条 closed NCR） | |
| FTS5 + 留 ANLY-06 | FTS5 虚表 + 同步 trigger；ANLY-06 同上简版 | |
| Let Claude decide | 推荐选项 1 | |

**User's choice:** LIKE + 砍 ANLY-06 (推荐)

**Notes:** v1 规模几十~几百条 problem_library LIKE 够用；零 schema 迁移零依赖。ANLY-06 砍掉节省 ~0.5–1 天；NCR 新建表单保留手动检索入口替代。

---

## 工程化收口（make build + README + 门禁）

### 4a. 构建管线

| Option | Description | Selected |
|--------|-------------|----------|
| make build = 一键 release (推荐) | build = web-build → embed → CGO_ENABLED=0 交叉编译 → bin/server-linux-amd64；新增 make build-dev 保留本地 | ✓ |
| 保留 build + 新增 make release | build 维持现状；新增 release 靶做一键 pipeline | |
| 只文档化三步 | 不动 Makefile；README 写明三步调用 | |
| Let Claude decide | 推荐选项 1 | |

**User's choice:** make build = 一键 release (推荐)

### 4b. README 与门禁

| Option | Description | Selected |
|--------|-------------|----------|
| 完整 README + 强化门禁 (推荐) | README 含架构 mermaid + 已锁决策叙事 + 启动/部署/演示 + Phase 6 状态明示；新增 make verify = test + layering + net/http 检查 + cross-build | ✓ |
| 精简 README + 最小门禁 | README 仅快速启动 + 架构一段 + API 列表；门禁仅 verify-foundation | |
| README 不动 + 仅补单测 | README 维持现状；仅补 analytics service 单测 | |
| Let Claude decide | 推荐选项 1 | |

**User's choice:** 完整 README + 强化门禁 (推荐)

**Notes:** 一致接受推荐；ENG-03 改写 `build` 靶（新增 `build-dev` 保留 dev 路径）+ ENG-04 完整 README（含 Phase 6 状态明示）+ ENG-01 强化 net/http 检查 + ENG-02 给 analytics service 写边界单测（≥6 cases）。

---

## Claude's Discretion

未触发「Let Claude decide」选项（用户 4 个区域均选择推荐项）。战术细节（图表网格顺序、ECharts tree-shake、筛选栏 UI、加载态、双轴配置、空集状态、检索结果列表 UI、5M1E 可视化形式、错误码具体分配）由 planner / executor 自行决定，详见 CONTEXT.md §Claude's Discretion。

---

## Deferred Ideas

- **ANLY-06 相似案例推荐**：按范围削减顺序 #2 砍掉；NCR 新建表单保留手动检索入口。v2 可加（需 ≥100 条 problem_library 数据 + 关键词匹配或向量检索）。
- **Phase 6 模块（RPT / SCHED / DATA）状态**：本次讨论中明确 Phase 7 在 Phase 6 尚未实现下独立推进；ENG-04 README 需对未交付的 Phase 6 模块有明确表态（README §Phase 6 状态模板见 CONTEXT.md §Specific Ideas）。
- **真 FTS5 中文分词**：Phase 5 D-30 已预留 Phase 7 加全文索引但本期 LIKE 足够；v2 视问题库数据量决定。
- **完整 SPC 控制图**（Xbar-R / Cpk / Ppk）：v2；ANLY-02 NG 率趋势是 v1 简化版。
- **真 MySQL 部署验证**：GORM 抽象保留切换能力，本期不部署验证。

---

*Phase: 7-Dashboard*
*Discussion completed: 2026-08-09*