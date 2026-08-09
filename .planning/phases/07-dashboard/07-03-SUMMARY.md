---
phase: 07-dashboard
plan: 03
subsystem: analytics 前端切片（types + api + Pinia store + 6 组件 + AnalyticsView + router/layout/NcrListView append）
tags: [analytics, frontend, vue3, pinia, echarts, pareto, trend, 5m1e, stage, library-search, drill-down, append-only, zero-new-deps]
requires:
  - Phase 7 07-02 6 个 GET endpoint（/analytics/{pareto,trend,five-m-one-e,stage} + /library/search）
  - Phase 7 07-01 analytics service DTO 契约（ParetoPoint/TrendPoint/CauseBucket/StageBucket/LibraryEntry）
  - Phase 2 02-03 _tokens.css ANSI Z535 视觉变量
  - Phase 4 04-03 _echarts-theme.ts tree-shake 入口 + MaterialRelationshipGraph ECharts 生命周期模板
  - Phase 5 05-02 NcrListView 多维筛选 + el-table 模式 + LayoutView nav append 模式
provides:
  - "web/src/types/analytics.ts：5 DTO + AnalyticsFilter + TimeRangePreset + CauseCategory + ANALYTICS_CODES（10075/10076 对齐后端）"
  - "web/src/api/analytics.ts：5 typed wrapper（getPareto/getTrend/getFiveMOneE/getStage/searchLibrary）+ filterToParams helper"
  - "web/src/stores/analytics.ts：useAnalyticsStore setup store + filter ref + 4 图独立 loading + watch(filter,deep)→fetchAll + Promise.allSettled fault isolation"
  - "web/src/components/analytics/AnalyticsFilterBar.vue：D-01 全维筛选（listProducts+listBatches 真实数据 + 5 档时间 + batch-on-product 级联）"
  - "web/src/components/analytics/ParetoChart.vue：bar+line 双轴 + 80% markLine + cum_fill_eighty copper 高亮 + click 下钻 from=analytics（D-04）"
  - "web/src/components/analytics/{TrendChart,FiveMOneEChart,StageChart}.vue：3 ECharts 图（line/pie/bar）统一 register+dispose 生命周期"
  - "web/src/components/analytics/LibrarySearch.vue：el-input + el-table + el-tag severity + el-empty（ANLY-05）"
  - "web/src/views/AnalyticsView.vue：页面入口 —— 2×2 CSS grid + 响应式 1280px 断点 + 6 子组件装配"
  - "web/src/router/index.ts append：/analytics route（meta.perm='analytics:read'）"
  - "web/src/views/LayoutView.vue append：「质量分析」nav 项（icon DataAnalysis，全员可见）"
  - "web/src/views/NcrListView.vue append：D-04 帕累托下钻来源横幅（el-alert + 返回仪表盘按钮）"
  - "web/src/styles/_echarts-theme.ts append：BarChart/LineChart/PieChart 进 use 数组（保留 GraphChart）"
affects:
  - "internal/service/analytics/service.go（Rule 1 修正：5 struct 补 json tag，对齐前端 snake_case 契约）"
tech-stack:
  added: []
  patterns:
    - "ECharts tree-shake：echarts/core + 显式 use([BarChart,LineChart,PieChart,...])，禁 import * from 'echarts'"
    - "ECharts 生命周期：onMounted(register+init+setOption) → watch(props,deep)→setOption → onBeforeUnmount(dispose+null)"
    - "Pinia setup store + watch(filter,deep)→fetchAll：D-01 全维筛选变更触发 4 图全部重发"
    - "Promise.allSettled fault isolation：一图失败不阻塞其它图渲染"
    - "filterToParams helper：剥离 null 字段，避免 axios 把 product_id=null 序列化为字符串 'null'"
    - "batch-on-product 级联：watch product_id → reloadBatches(prodId) + 清空 batch_id 防悬空"
    - "D-27 append-only：router/layout/NcrListView/_echarts-theme 全末尾追加，零既有字段重排"
    - "D-04 下钻闭环：ParetoChart click → router.push('/ncrs?defect=&from=analytics') → NcrListView el-alert 横幅 → 返回仪表盘"
key-files:
  created:
    - web/src/types/analytics.ts
    - web/src/api/analytics.ts
    - web/src/stores/analytics.ts
    - web/src/views/AnalyticsView.vue
    - web/src/components/analytics/AnalyticsFilterBar.vue
    - web/src/components/analytics/ParetoChart.vue
    - web/src/components/analytics/TrendChart.vue
    - web/src/components/analytics/FiveMOneEChart.vue
    - web/src/components/analytics/StageChart.vue
    - web/src/components/analytics/LibrarySearch.vue
  modified:
    - internal/service/analytics/service.go
    - web/src/router/index.ts
    - web/src/views/LayoutView.vue
    - web/src/views/NcrListView.vue
    - web/src/styles/_echarts-theme.ts
decisions:
  - "ANALYTICS_CODES 用 10075/10076 而非 plan 10070/10071（Rule 1）—— 07-01-SUMMARY 已记录 06-01a 占 10070-10074，analytics 码顺延；plan Task 1 action 是 stale 引用"
  - "5 个 analytics service struct 补 json:\"...\" tag（Rule 1 contract bug）—— 缺省 Go 反射会序列化为 PascalCase（Code/CumPct/CumFillEighty），与前端 snake_case 契约 + 全应用约定（materialDTO/ncrDTO）不符；最小手术式修正"
  - "AnalyticsFilterBar product 切换时一律清空 batch_id（简化级联）—— 用户需要重新选批次，避免悬空 batch_id 与新 product 不匹配"
  - "5M1E 饼图 6 色 PALETTE 取 ANSI 变量（red/amber/blue/green/copper/grey）—— 与 Phase 2 02-03 视觉语言一致，零硬编码色串"
  - "AnalyticsView 用 2×2 CSS grid + 1280px 断点单列堆叠 —— 窄屏不挤压，宽屏充分利用横向空间"
metrics:
  duration: ~6 min
  completed: 2026-08-09
---

# Phase 7 Plan 03: 仪表盘前端切片（types + api + Pinia store + 6 组件 + AnalyticsView）Summary

交付 `/analytics` 单页前端全集（D-01）：顶部全局筛选（产品/批次/时间范围，三档均可 UI 选择 — 产品/批次下拉来自 `/products` + `/batches` 真实数据，含 batch-on-product 级联）+ 2×2 ECharts 图网格（帕累托主图含 80% 参考线与点击下钻、NG 趋势线、5M1E 饼图、工单阶段柱图）+ 底部问题库 LIKE 检索栏 + NCR 列表 `from=analytics` 来源横幅（D-04）。零新 npm 依赖（复用 Phase 4 echarts 5.6 tree-shake 套路），vue-tsc 0 错，`npm run build` 通过。

---

## Tasks

### Pre-step — analytics service struct 补 json tags（f0c8b47，Rule 1 contract bug 修正）

- **问题**：`internal/service/analytics/service.go` 的 5 个 DTO struct（ParetoPoint/TrendPoint/CauseBucket/StageBucket/LibraryEntry）定义字段时无 `json:"..."` tag。Go 的 `encoding/json` 缺省行为是用 Go field name 原样输出（PascalCase：`Code` / `CumPct` / `CumFillEighty` / `NgCount` 等），而 plan 07-03 的 `<interfaces>` 节、`types/analytics.ts` 草案、以及全应用既有 DTO 约定（`materialDTO` / `ncrDTO` 均 snake_case json tag）都假定 snake_case 走线契约。
- **修正**：5 struct 补 `json:"..."` tag（25 行 insert + 21 行 delete 替换原字段块），强制 snake_case 走线。
- **既有 17 个 analytics service 测试全 PASS**（service 层断言不依赖 JSON tag，仅断言 struct 字段值）。

### Task 1 — types + api wrappers + Pinia store（75fe356）

- **types/analytics.ts**：`ParetoPoint` / `TrendPoint` / `CauseCategory`（6 枚举 union）/ `CauseBucket` / `StageBucket` / `LibraryEntry` / `TimeRangePreset`（5 档 union）/ `AnalyticsFilter` 8 个类型；`ANALYTICS_CODES` 常量（mirror `ncr.ts:NCR_CODES` pattern），用 **10075/10076**（Rule 1：plan 10070/10071 是 stale 引用，Phase 6 scheduler 已占 10070-10074）。
- **api/analytics.ts**：5 个 typed wrapper（`getPareto` / `getTrend` / `getFiveMOneE` / `getStage` / `searchLibrary`），每个返 `Promise<ApiEnvelope<T>>`；`filterToParams(filter)` helper 剥离 null 字段（避免 axios 发 `product_id=null` 字符串）。
- **stores/analytics.ts**：`defineStore('analytics', () => {...})` setup syntax；`filter` ref（默认 `{null,null,'30d'}`，D-02 近 30 天）+ 4 图数据 ref + `libraryResults` ref + 5 个独立 loading flag（D-01：一图失败/慢不阻塞其它）；`fetchPareto/fetchTrend/fetchFiveMOneE/fetchStage/searchLibrary` actions 各自 try/catch reset+rethrow（axios 拦截器已 toast，不重复）；`fetchAll()` 用 `Promise.allSettled`（fault isolation）；`watch(filter, () => fetchAll(), { deep: true })`（D-01：filter 变更触发全部 4 图重发）。

### Task 2 — 6 个组件（FilterBar + 4 ECharts + LibrarySearch）（c567f64）

- **AnalyticsFilterBar.vue**（D-01 全维筛选，非占位）：`listProducts({page_size:200})` + `listBatches({page_size:200})` 并行拉取填两个下拉；首项「全部产品」/「全部批次」value=null；`el-radio-group` 5 档时间（7d/30d/90d/1y/all，D-02 硬编码）；**batch-on-product 级联**：`watch(localFilter.product_id)` → 非空时 `loadBatches(prodId)` 收敛批次，清空回 null 时 `loadBatches(null)` 重填全集，且一律清空 `batch_id` 防悬空；`@change` → `commit()` emit `update:filter`。
- **ParetoChart.vue**：bar+line 双轴，`itemStyle.color` 按 `cum_fill_eighty` 切 copper-500（关键少数高亮）vs ansi-red-700（普通不良）；markLine `yAxis:80` 80% 参考线 copper dashed；`chart.on('click', onClick)` → `router.push({path:'/ncrs', query:{defect:code, from:'analytics'}})`（D-04 下钻闭环）。
- **TrendChart.vue**：单线 ansi-amber-600 + areaStyle 0.1 opacity；tooltip formatter 显示 `ng/total + ng_rate%`；xAxis 日期 yAxis ng_rate 0..100。
- **FiveMOneEChart.vue**：饼图 radius `['40%','70%']`；6 色 PALETTE（red/amber/blue/green/copper/grey ANSI 变量）+ 中文标签（人/机/料/法/测/环）；即便某类 count=0 仍渲染（后端 always-return-6，D-05）。
- **StageChart.vue**：bar 2 桶（进行中/已完结），ansi-blue-700，柱顶 label 显示工单数。
- **LibrarySearch.vue**：`el-input` clearable + `@keyup.enter` + 检索按钮；`el-table` 列（ncr_code/defect_code/severity el-tag/pca_summary show-overflow-tooltip/created_at slice 0,16）+ `el-empty` 兜底。
- **4 ECharts 统一生命周期**：`onMounted(registerParchmentTheme + echarts.init('parchment',{renderer:'canvas',height}) + setOption)` → `watch(props, deep) → setOption` → `onBeforeUnmount(chart?.dispose(); chart=null)`（PITFALLS §6 防内存泄漏）。
- 全部 scoped CSS 用 `_tokens.css` 既有变量（`--hairline` / `--border-radius` / `--copper-500` / `--ansi-*-700`），零硬编码色串。

### Task 3 — AnalyticsView 页面 + 4 append-only 修改（0b7fd1a）

- **AnalyticsView.vue**：`useAnalyticsStore` + `onMounted(() => store.fetchAll())`；2×2 CSS grid（`grid-template-columns: repeat(2, 1fr)`）+ `@media (max-width: 1280px)` 单列响应式；6 子组件装配（FilterBar `v-model:filter` / 4 图 `:points` `:items` / LibrarySearch `:results` `:loading` `@search`）。
- **router/index.ts**（D-27 append-only）：`sync/logs` 后追加 `/analytics` route（`meta: { title: '质量分析', perm: 'analytics:read' }`，懒加载 `() => import('@/views/AnalyticsView.vue')`）。
- **LayoutView.vue**（D-27 append-only）：`sync/configs` 后追加「质量分析」nav 项（`icon: 'DataAnalysis'`，`perm: 'analytics:read'` 全员授予 → 三角色都见）。
- **NcrListView.vue**（D-04 来源横幅）：toolbar 后注入 `<el-alert v-if="$route.query.from === 'analytics'" type="info" :closable="false" show-icon class="from-banner">`，标题显示「来源：质量仪表盘 / 筛选：不良分类 = **{defect}**」+ `<el-button text type="primary" @click="router.push('/analytics')">[← 返回仪表盘]</el-button>`；scoped CSS append `.from-banner { margin: 0 0 12px 0; }`。既有 `useRouter` + `const router = useRouter()` 复用（约 9/14 行）。
- **_echarts-theme.ts**（D-27 append-only）：`import { GraphChart }` 改为 `import { BarChart, GraphChart, LineChart, PieChart }`；`echarts.use([...])` 数组前置 prepend `BarChart, LineChart, PieChart,`（保留 GraphChart 与既有 components）。

---

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Contract Bug] analytics service struct 缺 json tags，JSON 走线 PascalCase 而非 snake_case**
- **Found during:** Pre-step（执行 Task 1 前验契约）
- **Issue:** `internal/service/analytics/service.go` 的 5 个 DTO struct（`ParetoPoint{Code,Count,CumPct,CumFillEighty}` / `TrendPoint{Date,NgCount,TotalCount,NgRate}` / `CauseBucket{Category,Count}` / `StageBucket{Terminal,Label,Count}` / `LibraryEntry{ID,NcrID,NcrCode,DefectCode,Severity,RootCausesJSON,PCASummary,CreatedAt}`）字段定义无 `json:"..."` tag。Go 的 `encoding/json` 缺省行为是按 Go field name 原样输出（首字母大写 PascalCase），实际走线会是 `{"Code":"...","CumPct":...,"CumFillEighty":...}`。但 plan 07-03 的 `<interfaces>` 节明确写 `{code,count,cum_pct,cum_fill_eighty}`（snake_case），`types/analytics.ts` 草案与全应用既有 DTO 约定（`materialDTO` / `ncrDTO` 全用 snake_case json tag）也都是 snake_case。若不修正，前端 `paretoData[0].code` 会拿到 `undefined`（实际字段是 `.Code`），所有 4 图渲染 + ParetoChart 下钻全部失败。
- **Fix:** 5 struct 补 `json:"..."` tag（service.go 1 处块替换，25 insert + 21 delete），强制 snake_case 走线，对齐 plan intent + 全应用约定。
- **Files modified:** `internal/service/analytics/service.go`
- **Commit:** f0c8b47
- **Verification:** 既有 17 个 analytics service 测试全 PASS（service 层断言不依赖 JSON tag，仅断言 struct 字段值）；后续前端 vue-tsc + npm run build 全绿。

**2. [Rule 1 - Stale Reference] ANALYTICS_CODES 用 10075/10076 而非 plan 10070/10071**
- **Found during:** Task 1（写 `types/analytics.ts` 时核对后端 errors.go）
- **Issue:** Plan Task 1 action §160 与 acceptance criteria §173 写「`ANALYTICS_CODES = { Empty: 10070, SearchFailed: 10071 }`」，但 07-01-SUMMARY §Deviations #1 已记录：Phase 6 06-01a scheduler 占用 10070-10074（5 个 SCHED sentinels），analytics 码顺延到 **10075/10076**。plan 写于 06-01a 之前，引用了过时的「下一空闲码」假设。
- **Fix:** `ANALYTICS_CODES` 常量用 `Empty: 10075, SearchFailed: 10076`，并在 JSDoc 注释里说明 stale 引用原因 + 指向 07-01-SUMMARY。
- **Files modified:** `web/src/types/analytics.ts`
- **Commit:** 75fe356

**3. [Rule 1 - False Positive] AnalyticsFilterBar 注释「非占位」触发 acceptance grep**
- **Found during:** Task 2 acceptance 验证
- **Issue:** Plan Task 2 acceptance criteria §230 写「`grep -c "TODO\|占位" AnalyticsFilterBar.vue` returns 0」。原注释「三档筛选...全部可 UI 选择，非占位」表达的是「不是占位」的相反语义，但 grep 是字面子串匹配，「占位」二字命中（计数 1）。这是 D-01 全维交付的反向断言被字面 grep 误判。
- **Fix:** 注释改为「三档筛选...全部可 UI 选择，下拉接 /products + /batches 真实数据」（保留语义，去除「占位」字面）。
- **Files modified:** `web/src/components/analytics/AnalyticsFilterBar.vue`
- **Commit:** c567f64

### Plan Adhered

其余全部按 plan 执行：5 typed wrapper / filterToParams helper / Pinia setup store + watch(filter,deep) + Promise.allSettled / 4 ECharts 统一 register+init+setOption+watch+dispose 生命周期 / 6 色 ANSI PALETTE / 2×2 CSS grid + 1280px 断点 / D-04 下钻 from=analytics + el-alert 横幅 / D-27 router+layout+NcrListView+_echarts-theme 全 append-only / 零新 npm 依赖（package.json 0 变更）/ 所有色值走 _tokens.css 变量。

---

## TDD / Quality Gates

| Gate | Result |
|------|--------|
| `npx vue-tsc --noEmit` (web/) | PASS（0 errors，含 10 新前端文件 + 4 append 修改） |
| `npm run build` (web/) | PASS（AnalyticsView chunk 11.50 KB；既有 chunk size warnings 非本 plan scope） |
| `go test ./internal/service/analytics/... -count=1` | PASS（17 既有测试不受 json tags 影响） |
| `git diff HEAD -- web/package.json` | 空（零新 npm 依赖，CLAUDE.md 硬约束 honored） |
| `git status web/dist` | 未 staged（per objective：web/dist rebuild deferred to milestone） |

---

## Threat Model Mitigation Verification

| Threat ID | Mitigation in code | Status |
|-----------|-------------------|--------|
| T-07-15 (EoP: /analytics route 前端守卫) | `router/index.ts` `meta.perm='analytics:read'` + `LayoutView.vue` menus `auth.hasPerm(m.perm)` 过滤；后端 RequirePerm 二次校验（07-02 落地，双端 RBAC） | ✓ |
| T-07-16 (Tampering: ParetoChart click defect param) | `ParetoChart.vue` onClick 取 `props.points[dataIndex].code`（后端聚合 GROUP BY 结果，非用户自由输入）；进入 `/ncrs` 后 NcrListView 用 `query.defect` 调既有 `/api/v1/ncrs?defect=` 走后端 LIKE 参数化 | ✓ |
| T-07-17 (Info Disclosure: LibrarySearch PCA/root causes) | accept —— ProblemLibrary 设计即面向全员检索（library:read 全员授予，07-02 落地），内容是已结案 NCR 的对策摘要，非敏感数据 | ✓ |
| T-07-18 (DoS: 4 图同时 init + filter 变更 4 路重发) | `Promise.allSettled`（一图失败不阻塞）+ 各图独立 loading flag；filter deep watch 但用户切档频率低（5 档预设）；后端 Limit 50 + GROUP BY 走 idx_ncr_defect 索引（07-01 落地） | ✓ |
| T-07-19 (Tampering: _echarts-theme 新增 chart 类型注册) | accept —— BarChart/LineChart/PieChart 是 echarts 官方导出（`echarts/charts`），tree-shake；无第三方包（package.json 0 变更） | ✓ |

---

## Known Stubs

无。10 新前端文件全部实装真实 API 调用 + ECharts 渲染逻辑，无 placeholder/TODO/mock 数据。`AnalyticsFilterBar` 产品/批次下拉接真实 `/products` + `/batches` endpoint（D-01 全维交付）；4 ECharts 图接真实 `/analytics/*` endpoint；`LibrarySearch` 接真实 `/library/search` endpoint；ParetoChart 下钻闭环（click → router.push → NcrListView 横幅 → 返回）端到端可演示。

---

## Threat Flags

无新威胁面。前端只读消费 07-02 已暴露的 5 个 GET endpoint（无新增网络路径）；ParetoChart click 用后端聚合的 defect code 作 query param（非用户自由输入，进入 /ncrs 后再次过 RBAC）；零新 npm 依赖（package.json 0 变更，无供应链面）。

---

## Self-Check: PASSED

**Created files exist:**
- FOUND: web/src/types/analytics.ts
- FOUND: web/src/api/analytics.ts
- FOUND: web/src/stores/analytics.ts
- FOUND: web/src/views/AnalyticsView.vue
- FOUND: web/src/components/analytics/AnalyticsFilterBar.vue
- FOUND: web/src/components/analytics/ParetoChart.vue
- FOUND: web/src/components/analytics/TrendChart.vue
- FOUND: web/src/components/analytics/FiveMOneEChart.vue
- FOUND: web/src/components/analytics/StageChart.vue
- FOUND: web/src/components/analytics/LibrarySearch.vue

**Modified files exist:**
- FOUND: internal/service/analytics/service.go（5 struct 补 json tags，Rule 1 contract bug fix）
- FOUND: web/src/router/index.ts（/analytics route append）
- FOUND: web/src/views/LayoutView.vue（「质量分析」nav 项 append）
- FOUND: web/src/views/NcrListView.vue（D-04 帕累托下钻来源横幅 + .from-banner CSS）
- FOUND: web/src/styles/_echarts-theme.ts（BarChart/LineChart/PieChart 进 use 数组）

**Commits exist:**
- FOUND: f0c8b47（fix — Pre-step json tags contract bug fix）
- FOUND: 75fe356（feat — Task 1 types + api + store）
- FOUND: c567f64（feat — Task 2 6 components）
- FOUND: 0b7fd1a（feat — Task 3 AnalyticsView + 4 append-only mods）

**Quality gates:** vue-tsc 0 err / npm run build PASS / 既有 17 analytics 测试 PASS / package.json 0 变更（零新依赖）/ web/dist 未 staged（deferred to milestone）。
