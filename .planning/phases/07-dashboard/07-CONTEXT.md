# Phase 7: Dashboard - Context

**Gathered:** 2026-08-09
**Status:** Ready for planning
**Mode**: Vertical MVP（与 Phase 1/2/4/5 同模式）

---

## Phase Boundary

Phase 7 交付两件并行业务能力 + 工程化收口：

1. **质量分析仪表盘 (ANLY-01~05, 5 项)**：单页 `/analytics` 顶部全局筛选（产品/批次/时间范围）→ 驱动 2×2 图网格（帕累托主图 + NG 趋势 + 5M1E 分布 + 工单阶段分布）+ 问题库关键词检索栏。**ANLY-06 相似案例推荐按范围削减顺序 #2 砍掉**（详见 D-06）。
2. **工程化收口 (ENG-01~04, 4 项)**：`make build` 改为一键 release（web-build → embed → 交叉编译 linux/amd64）；完整 README（架构 mermaid + Phase 1~5 已锁决策叙事 + Phase 6 状态说明）；新增 `make verify`（test + layering + net/http import 检查 + cross-build）；给 analytics service 写边界单测。

**Phase 6 状态**：报告（RPT-*）/ 调度（SCHED-*）/ 数据导入（DATA-*）尚未实现。**Phase 7 ENG-04 必须在 README 中明示**（详见 D-11 §Phase 6 状态一节）。

依赖：Phase 5 NCR 数据 + Phase 5 问题库 sink（已完成）+ Phase 1 架构不变量（已完成）。**Phase 6 不是 Phase 7 的依赖**——本阶段可独立执行；但 README 需对未交付的 Phase 6 模块有明确表态。

---

## Implementation Decisions

### 仪表盘信息架构 (ANLY-01~04)

- **D-01:** **单页 `/analytics` + 顶部全局筛选 + 2×2 图网格**：顶部一行筛选条（产品下拉 / 批次下拉 / 时间范围下拉，缺省「全部」），下方 2×2 图网格（帕累托主图 / NG 趋势 / 5M1E 分布 / 工单阶段分布）+ 底部问题库检索栏（ANLY-05 落此）。全局筛选的三个维度（product / batch / time-range）作为 query param 驱动所有图表的 service 调用——筛选变更走 Pinia store setter → 触发所有 query 重发（前端响应式）。
- **D-02:** **时间范围下拉预设**：「近 7 天 / 近 30 天 / 近 90 天 / 近 1 年 / 全部」五档，**不**做自定义日期选择器（v1 简化）。Service 层接收 `time_range` 字符串映射到 `since *time.Time`。
- **D-03:** **Service 层聚合查询接 filter 参数**：新增 `internal/service/analytics/` 子包（仿 Phase 4 material 子包模式）；每个聚合查询（Pareto / Trend / 5M1E / Stage / Library search）接收 `AnalyticsFilter` 结构（`ProductID *uint / BatchID *uint / Since *time.Time`）。**不引入 Grafana-style 多维 cube 表**——v1 五种聚合各自一句 SQL + GORM GROUP BY 足够。

### 图表行为与下钻 (ANLY-01/03/04)

- **D-04:** **帕累托柱 click 下钻 NCR 列表**：点击帕累托某根柱（按 defect_code）→ 路由跳 `/ncrs?defect={code}&from=analytics`。复用 Phase 5 D-27 既有 `GET /ncrs?defect=&...`（已有 defect 筛选支持）；URL 加 `from=analytics` 标识来源，NCR 列表页顶部显示「来源：质量仪表盘 / 筛选：不良分类=xxx」可点回仪表盘。
- **D-05:** **5M1E 分布仅统计 `is_root=true`**：`NcrCause.Category` 6 枚举（man / machine / material / method / measurement / environment）按 `is_root=true` 过滤后 GROUP BY 计数。语义：反映「根因集中在哪里」而非「调查投入」。Service 层 `FiveMOneEDistribution(ctx, filter)` 一句 SQL 解决。

### 问题库检索 (ANLY-05)

- **D-06:** **LIKE `%kw%` over `DefectCode + RootCausesJSON + PCASummary`**：v1 规模（数十~数百条 problem_library 记录）LIKE 完全够用；零 schema 迁移、零依赖。产品/批次筛选走顶部下拉精确匹配（与全局筛选共享 ProductID / BatchID），不走 LIKE。
- **D-07:** **ANLY-06 相似案例推荐按削减顺序 #2 砍掉**：NCR 新建表单保留「手动进入问题库检索」入口作为替代；不强推。理由：v1 NCR 闭库数据量不足以支撑 NLP-style 推荐；保留时间给 README 叙事与 ENG 收口。

### 工程化收口 (ENG-01~04)

- **D-08:** **新增 `internal/service/analytics/` 子包**（沿用 Phase 4 material 子包模式）：纯 Go 文件 `pareto.go` / `trend.go` / `five_m_one_e.go` / `stage.go` / `library.go` / `errors.go`。**禁止 import gin/net/http**（既有 layering 不变量 + 新增 net/http 检查），CI grep gate 已涵盖。
- **D-09:** **`make build` 改写为一键 release pipeline**：
  ```
  make build:  web-build（npm ci + npm run build）→ 嵌入 web/dist → CGO_ENABLED=0 GOOS=linux GOARCH=amd64 交叉编译 → 输出 bin/server-linux-amd64
  ```
  - **新增 `make build-dev`**：保留当前快速本地构建（占位 web-dist → 嵌入 → `go build` 本地平台），供 `make run` 使用。
  - **`make run`**：依赖改为 `build-dev`（本地 dev 不需要 release 体积与前端真构建）。
  - **既有 `make cross-build-linux`**：保留为单独靶，但内部改为依赖 `web-build`（避免 `make build` + `make cross-build-linux` 重复 npm ci）。
  - **`make web-build`**：拆出为独立公共靶，被 `build` / `cross-build-linux` 复用。
- **D-10:** **新增 `make verify` 收口验证** = `test` + `layering` + **`net/http` import 检查**（新增脚本 `scripts/check_no_net_http.sh`，命中 `internal/service/` 下任何文件 import `net/http` 返 1） + `cross-build-linux`。**net/http 检查范围**：`internal/service/` 全树（含新 analytics 子包）。
- **D-11:** **完整 README**（`README.md` 现有 Phase 1 启动文档基础上大幅扩写）：
  - **§架构图**：mermaid 图（client → Gin → handler → service → GORM/SQLite 单进程单二进制）+ DSN pragma 注释。
  - **§已锁决策叙事**（讲深度的锚点，每条 1 段）：glebarez/sqlite 选型理由（pure Go + 交叉编译）；`is_blocked` 正交维度（不引入状态机爆炸）；`is_terminal` 而非列名做统计；整列重排（O(n) vs 链表/中位数）；乐观更新 + 快照回滚（UX 与失败处理）；鱼骨图手写 SVG（拓扑固定 + 坐标可算）；双端 RBAC（深度防御）；`_tokens.css` ANSI Z535 + IBM Plex 视觉语言（完整 HMI 美学）；service 禁 import gin/net/http（CI 强制解耦）。
  - **§一键启动**：`make build` → `./bin/server-linux-amd64` → 浏览器 `http://localhost:8080`。
  - **§部署**：单二进制 + SQLite WAL + `uploads/` 目录（附件落盘）；内网产线单机部署，无 Docker/K8s 依赖。
  - **§演示三走**：admin 登录 → 建产品 PRJ001 / 开 EVT 批次 / 派工单 / 上报 NG → 一键开 NCR → D1-D8 推进 → 鱼骨图 5M1E → D8 结案沉淀 → 进 `/analytics` 看帕累托（点柱下钻 NCR）+ 5M1E 分布 + 问题库检索。
  - **§Phase 6 状态明示**：「报告（RPT）/ 调度（SCHED）/ 数据导入与 Mock 集成（DATA）已规划，本期未交付，README 不描述这些模块的接口与配置」。
- **D-12:** **ENG-02 analytics service 边界单测**（≥6 cases）：
  - 帕累托空集返 `[]` 不报错；单类累计 100%。
  - 帕累托多类 + 80% 补足：3 类 NCR 数 5/3/2，cumulative % 50/80/100，第 3 类纳入「80% 补足」标记。
  - 5M1E 仅 `is_root=true`：`is_root=false` 的原因被排除（不计入分布）。
  - NG 趋势空批次：按日期 GROUP BY 返 0 计数（不漏天）。
  - 问题库 LIKE 命中 `RootCausesJSON` 内容（验证文本字段都被搜）。
  - 产品/批次筛选：传 `BatchID=3` 后返回的 NCR 都属于该批次（SQL JOIN 正确）。

### 种子数据补丁（与 D-12 单测配套）

- **D-13:** **追加 1 张 closed NCR 种子让问题库非空**：Phase 5 D-40 现有 NCR#1（open）/ NCR#2（corrective），均未结案 → 问题库 `problem_library` 表当前为空，仪表盘 demo 无法展示 ANLY-05 命中。本阶段在 `internal/db/seed.go` 追加 NCR#3（`status=closed`，D1~D8 全填，D8 自动触发 sink）+ 至少 3 条 `ncr_causes`（跨 man/machine/material，含 `is_root=true`），确保启动即有 1 条 problem_library 记录可演示。

### Claude's Discretion

下列战术细节由 planner / executor 自行决定（已与用户确认不在决策范围）：

- 2×2 图网格的具体顺序与响应式断点（< 1280px 改为 1 列）
- ECharts tree-shake 策略：复用 Phase 4 material force-graph 引入的 echarts，按需 import（Pareto bar+line / Trend line / 5M1E pie-bar / Stage bar）
- 顶部筛选栏的 UI 形态（Element Plus el-select + el-date-picker vs 自定义 chip）
- 仪表盘加载态：骨架屏 vs spinner
- 帕累托 `bar + line` 双轴具体配置（yAxisIndex 双轴 / ECharts `seriesLayoutBy`）
- 帕累托空集状态：「暂无 NCR 数据」空态 vs 自动展示 defect 字典全集（后者需后端返 dict，更重）
- ANLY-05 检索结果列表 UI（el-table vs el-card 列表）
- 5M1E 分布可视化（饼图 vs 横条柱）
- 仪表盘空态/边界态文案
- analytics service 错误码具体分配（在 `CodeNcrAlreadySigned=10059` 之后 append）

---

## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project context

- `.planning/PROJECT.md`（经 `.planning/CLAUDE.md` 已注入） — 项目定位 / 核心价值（Quality Loop 端到端）/ 16 人日预算 / 已锁决策
- `.planning/REQUIREMENTS.md` §报表与问题库 (ANLY-01~06) / §工程化 (ENG-01~04) — 9 项验收口径
- `.planning/STATE.md` — Phase 1 架构不变量 6 项 + 已锁决策（`is_terminal` / `is_blocked` / 鱼骨 SVG / 双端 RBAC / service 禁 import gin）
- `.planning/ROADMAP.md` §Phase 7 — 成功标准 5 条 + 依赖边（Phase 5 NCR + Phase 1 架构不变量）
- `.planning/phases/01-foundation/01-CONTEXT.md` — Phase 1 已锁决策全集（D-01~D-23）
- `.planning/phases/02-board/02-CONTEXT.md` — Phase 2 决策 + 乐观更新 + 拖拽模式 + UI-SPEC 视觉语言
- `.planning/phases/04-materials/04-CONTEXT.md` — Phase 4 决策（DSL 引擎 / 物料子包 / ECharts / 附件生命周期 / 错误码 append-only）
- `.planning/phases/05-ncr-8d/05-CONTEXT.md` — Phase 5 决策（NCR 状态机 / 8D 必填字段 / 鱼骨 SVG / 问题库 sink / 10 错误码 append）

### Research

- `.planning/research/SUMMARY.md` §实施模式 — 阶段切分 / Phase 7 沿用 Phase 1 不变量
- `.planning/research/ARCHITECTURE.md` — 单二进制 / 三层分层 / Service 禁 import gin
- `.planning/research/STACK.md` — Vue 3.5 + Element Plus 2.10 + Pinia 2.3 + echarts 5.6 版本矩阵
- `.planning/research/PITFALLS.md` §Vue 3 drag pitfalls — 仪表盘无拖拽但需警惕 ECharts 重渲 + 全局筛选响应式触发风暴

### Authoritative design doc

- `docs/plans/2026-08-08-mfg-test-platform-design.md` §报表与工程化 — ANLY / ENG 数据流与构建管线
- `internal/model/ncr.go` — `Ncr` / `NcrCause` / `NcrStatus` / `CauseCategory` 6 枚举（5M1E）/ `NcrSeverity`
- `internal/model/problem_library.go` — `ProblemLibrary` (DefectCode / Severity / RootCausesJSON / PCASummary)
- `internal/model/test.go` — `TestRecord` / `TestRecordItem`（ANLY-02 NG 趋势数据源）
- `internal/model/board.go` — `TestTask` / `BoardColumn` 含 `is_terminal`（ANLY-04 工单阶段统计依据）

### Existing implementation (Phase 1+2+4+5 已交付)

- `internal/handler/router.go` — 现有路由注册模板（API → Swagger → `/uploads` → `/assets` → NoRoute 五步顺序）；本阶段 append `/api/v1/analytics/*` 与 `/api/v1/library/search`
- `internal/handler/api.go` + `api_error.go` — 信封体 `OK(c, data)` / `Fail(c, code, msg)` 复用
- `internal/service/errors.go` — 业务错误码追加点（Phase 5 已加到 `CodeNcrAlreadySigned=10059`；本阶段在 10059 之后 append analytics 业务码）
- `internal/service/{ncr,material,attachment,columnscheme}/` — 三层分层 + Actor ctx 注入 + `ErrForbidden` 哨兵模式可复用；新 `analytics` 子包沿用
- `internal/middleware/{actor_gin,jwt,rbac}.go` — `RequirePerm(c, "x:y")` 中间件 + Actor ctx 注入
- `internal/db/migrate.go` — GORM AutoMigrate 列表；本阶段无 schema 增量（仪表盘聚合 + 问题库检索走既有表）
- `internal/db/seed.go` — Phase 5 D-40 已种 2 张 NCR（NCR#1 `open` / NCR#2 `corrective`）；**NCR#2 处于 `corrective` 而非 `closed`，未触发 D8 沉淀，问题库目前为空** —— D-13 追加 NCR#3 closed seed 解决
- `Makefile` — 现有靶 `build`（占位 web-dist）/ `web-build` / `cross-build-linux` / `run` / `test` / `layering` / `smoke-cgo` / `verify-foundation`；**D-09 改写 `build` 靶为一键 release pipeline**
- `scripts/check_layering.sh` — 既有 service 禁 import gin 检查；D-10 新增 `scripts/check_no_net_http.sh` 禁 import net/http
- `README.md` — 现有 Phase 1 启动文档；D-11 大幅扩写完整内容
- `web/src/views/BatchDetailView.vue` / `NcrDetailView.vue` / `NcrListView.vue` — 已有页面模式可参考（顶部 header + 主区域；仪表盘同样一屏多区域）
- `web/src/views/MaterialListView.vue` — 已用 ECharts force-graph（`web/src/components/MaterialGraph.vue` 复用基础），仪表盘 Pareto/Trend/Pie 同样走 ECharts
- `web/src/router/` + `web/src/directives/v-perm.ts` — `v-perm` 已注册；仪表盘路由 `meta.perm = "analytics:read"`
- `web/src/api/{client,interceptors}.ts` — axios 拦截器已配置 Bearer / 401 / 非 0 code 弹 toast
- `web/src/stores/{auth,board,material,columnscheme,ncr}.ts` — Pinia store setup 语法模式可复用；新增 `analyticsStore` 持 `filter` + `paretoData` + `trendData` + `fiveMOneEData` + `stageData` + `libraryResults`
- `web/src/assets/tokens.css` — Phase 2 02-03 视觉收敛（18 ANSI Z535 安全色 + copper accent + KPI 5 段）；仪表盘沿用既有变量
- `web/package.json` — 已含 echarts 5.6；无新增依赖

---

## Existing Code Insights

### Reusable Assets

- **`Ncr.DefectCode` 索引（`idx_ncr_defect`）**：帕累托聚合 `GROUP BY defect_code` 直接命中索引，无全表扫。
- **`NcrCause.Category` 索引（`idx_ncr_cause_category`）+ `IsRoot` 字段**：5M1E 分布加 `WHERE is_root=true` 即可。
- **`Ncr.Status` + `ClosedAt`**：ANLY-04 工单阶段分布可按 NCR 状态 + 批次完成度分桶。
- **`ProblemLibrary` 表 + `ProblemLibrarySink` 函数（Phase 5 D-30）**：D8 关闭 NCR 自动写入；现有 `defect_code` 索引支持精确匹配，文本字段无 FTS 索引但 LIKE 足够 v1 规模。
- **`is_terminal` 字段（Phase 2 决策）**：ANLY-04 工单阶段统计以 `is_terminal` 为依据，列改名后报表不崩（命中 ROADMAP §Phase 7 Success Criteria #2）。
- **`CauseCategory` 6 枚举**：5M1E 分布 service 层直接遍历 `AllCauseCategories` 渲染。
- **`NcrSeverity` 3 枚举**：ANLY-05 检索结果可按 severity 标识；问题库表已有 `severity` 列。
- **`TestRecord` / `TestRecordItem` 模型**：ANLY-02 NG 趋势按批次/日期 GROUP BY，依赖 Phase 3 service 既有 `Result` 字段（NG 标记）。
- **`Makefile` 三靶**：既有 `build` / `web-build` / `cross-build-linux` 各自可独立运行；D-09 改写 `build` 把它们串成 pipeline。
- **`scripts/check_layering.sh`**：已有 grep gate 模式可复用，D-10 新增 `check_no_net_http.sh` 同结构（grep `internal/service/` 下 `net/http` 关键字）。
- **`web/src/components/MaterialGraph.vue` 的 ECharts 集成**：已用 `echarts/core` tree-shake import + `useECharts` composable；仪表盘复用同一 import 模式。
- **`web/src/stores/material.ts`**：search store 模式可复用——`analyticsStore` 持 `filter` + `results`，watch filter 触发 query 重发。
- **`web/src/assets/tokens.css`**：仪表盘图表颜色（ANSI 安全色）从既有变量取，避免引入新色板。
- **`web/src/api/{client,interceptors}.ts`**：axios 拦截器统一处理非 0 code + 401；analyticsStore catch 不需重复 toast。

### Established Patterns

- **三层分层**：handler (参数校验 + 信封) / service (业务 + Actor 判权) / model (GORM)。Service 必须不 import gin/net/http（CI grep gate 双门禁）；新 `analytics` 子包沿用。
- **Actor 注入 ctx**：service 方法统一收 `ctx context.Context`；权限 / ownership 校 `actor.FromCtx(ctx)`。
- **业务错误哨兵**：新 analytics 业务错误定义在 `internal/service/analytics/errors.go`，code 在 Phase 5 `CodeNcrAlreadySigned=10059` 后 append。
- **路由注册顺序**：API → Swagger → `/uploads` → `/assets` → NoRoute（架构不变量 #5），analytics 新路由 append 在 v1 组内。
- **Envelope 形态**：列表返分页元 `{items, total, page, page_size}`；单值返 `{...}`；聚合返 `{points: [...], meta: {...}}`（帕累托含累计 % 与 80% 补足标记）。
- **乐观更新 + 快照回滚**（Phase 2 模式）：仪表盘全局筛选变更无需乐观更新（纯查询，无写竞争）。
- **种子幂等 helper**（Phase 1 D-21）：D-13 NCR#3 closed seed 沿用相同模式。
- **错误码 append-only**（Phase 4 D-27 + Phase 5 D-31）：analytics 业务码继续在 `CodeNcrAlreadySigned=10059` 后追加。

### Integration Points

- **后端路由**：`internal/handler/router.go` v1 组 append `/api/v1/analytics/*`（Pareto / Trend / FiveM1E / Stage 子路由）+ `/api/v1/library/search`。
- **后端 service**：新增 `internal/service/analytics/{pareto,trend,five_m_one_e,stage,library,errors}.go`。
- **前端路由**：`web/src/router/index.ts` 加 `/analytics` 路由 + `meta.perm = "analytics:read"`。
- **前端 nav**：`web/src/views/LayoutView.vue` 加「质量分析」入口。
- **前端 store**：`web/src/stores/analytics.ts` 新增（filter + 4 图表 data + library results）。
- **前端类型**：`web/src/types/analytics.ts` 新增 DTO 类型。
- **前端组件**：仪表盘 `AnalyticsView.vue` + ECharts 4 图 + 顶部 `AnalyticsFilterBar.vue` + 底部 `LibrarySearch.vue`。
- **NCR 列表联动**：帕累托下钻 `?defect=&from=analytics` → `NcrListView.vue` 顶部显示「来源：质量仪表盘」可点回（沿用 Phase 5 NCR 列表多维筛选 + 加 from 来源横幅）。
- **Makefile 集成**：D-09 改写 `build` 靶 + 新增 `build-dev`；`scripts/check_no_net_http.sh` D-10 新增；`scripts/check_layering.sh` 既有。
- **README 扩写**：D-11 在现有 `README.md` 中部插入 §架构图 / §已锁决策叙事 / §一键启动 / §部署 / §演示三走 / §Phase 6 状态。

---

## Specific Ideas

### 演示叙事开场（仪表盘）

admin 登录 → 顶部 nav 进「质量分析」→ 默认看到「全部 / 全部 / 近 30 天」筛选下的 4 图表：帕累托柱图（按 defect_code 降序，红色柱 + 灰色折线 + 80% 横向 markLine）→ 点最高柱（假设「焊点虚焊」类）→ 跳 `/ncrs?defect=焊点虚焊&from=analytics` → 顶部横幅「来源：质量仪表盘 / 筛选：不良分类=焊点虚焊 [← 返回仪表盘]」→ 看 NCR 列表 → 点回「← 返回仪表盘」→ 切到「5M1E 分布」（饼图：机 45% / 法 30% / 料 15% ...）→ 滚到底部「问题库检索」输入「虚焊」→ 命中 PCA 摘要含「焊点虚焊」的已结案 NCR 列表（来自 D-13 seed NCR#3）。

### 演示叙事开场（构建与 README）

新人按 README §一键启动：`git clone → make build` → 5~10 分钟后 `bin/server-linux-amd64` 就绪 → `./bin/server-linux-amd64` → 浏览器 `http://localhost:8080` 看到登录页 → 用 admin/admin 登录 → 进 dashboard 看帕累托。README §已锁决策叙事是演示时的「提问触发点」——评审者问「为什么 service 不引 gin？」直接指 §11 决策叙事。

### 设计说明关键代码定位

- 帕累托聚合 SQL + 80% 补足 → `internal/service/analytics/pareto.go:ParetoByDefect()`
- 全局筛选响应式触发 → `web/src/stores/analytics.ts` watch `filter` 重发
- 帕累托下钻 NCR → `web/src/views/AnalyticsView.vue` ECharts `click` 事件 router.push
- LIKE 全文检索 → `internal/service/analytics/library.go:SearchLibrary()`
- 一键 release Makefile → `Makefile` `build:` 靶的依赖链
- net/http import 检查 → `scripts/check_no_net_http.sh`
- 完整 README 决策叙事 → `README.md` §已锁决策

### 范围明确说明（README §Phase 6 状态文字模板）

> **Phase 6 状态**：本仓库当前为 Phase 1+2+4+5+7 已交付。Phase 6（报告模板 RPT / 调度 SCHED / 数据导入 DATA / Mock ERP-MES）已规划但本期未交付，本 README 不描述这些模块的接口与配置。Phase 7 仪表盘分析数据来源于 Phase 5 NCR 与问题库。

---

## Deferred Ideas

- **ANLY-06 相似案例推荐**：按范围削减顺序 #2 砍掉；NCR 新建表单保留「手动进入问题库检索」入口。v2 可加（需 ≥100 条 problem_library 数据 + 关键词匹配或向量检索）。
- **完整 SPC 控制图**（Xbar-R / Cpk / Ppk）：v2；ANLY-02 NG 率趋势是 v1 简化版。
- **报告图表规范复用**：Phase 6 RPT-* 报告嵌入图表（`ReportInstance.Charts` JSON 字段已留）将与仪表盘图表定义复用同一 spec——Phase 6 时再细化。
- **三方顺序签核 / NCR 评论流 / NCR 超时自动升级 / 鱼骨图模板预设**：v2（NCR 模块增强）。
- **物料价格历史与成本趋势 / 物料审批流程 / 物料 PDF OCR**：v2（物料模块增强）。
- **Excel 批量导入 + SSE + Mock ERP/MES**：Phase 6 已规划，本期不做。
- **真 FTS5 中文分词**：Phase 5 D-30 已预留 Phase 7 加全文索引但本期 LIKE 足够；v2 视问题库数据量决定。
- **真 MySQL 部署验证**：GORM 抽象保留切换能力（改 Dialector 一行），但不实际部署验证（出在范围外）。

---

*Phase: 7-Dashboard*
*Context gathered: 2026-08-09*