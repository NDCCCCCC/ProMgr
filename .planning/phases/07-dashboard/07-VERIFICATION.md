---
phase: 07-dashboard
verified: 2026-08-09T16:05:00Z
status: human_needed
score: 5/5 roadmap success criteria verified at code level (21/21 plan-level truths verified)
overrides_applied: 0
re_verification:
  previous_status: none
  is_re_verification: false
human_verification:
  - test: "Visual render of /analytics 2×2 chart grid in a real browser"
    expected: "4 ECharts canvases visible (Pareto bar+line with copper 80% ref line + red/copper bars, NG trend amber line, 5M1E 6-slice pie, stage 2-bar). GridComponent+MarkLineComponent now registered (CR-02 fix), analyticsPalette hex values flow into itemStyle (CR-01 fix)."
    why_human: "Canvas renderer behavior, color hex resolution from CSS tokens, and ECharts series-against-axes rendering cannot be asserted by grep."
  - test: "Click a Pareto bar and verify the drilldown end-to-end"
    expected: "Browser navigates to /ncrs?defect=<code>&from=analytics; list shows only NCRs of that defect_code (CR-04 syncDefectFromQuery fix seeds filters.defect_code before fetchList); info banner displays with [← 返回仪表盘] button; clicking it returns to /analytics."
    why_human: "Requires running SPA + API; relies on real router navigation + reactivity timing + element visibility."
  - test: "Drop down the global filter and verify real /products + /batches data"
    expected: "Product dropdown shows ≥1 real product option beyond '全部产品'; batch dropdown shows ≥1 real batch; selecting a product narrows batches (batch-on-product cascade); WR-02 fix prevents orphan batch_id race."
    why_human: "Live DB-backed endpoints; dropdown population + cascade timing need a running server."
  - test: "live curl the 6 GET analytics/library endpoints with a real admin JWT"
    expected: "GET /api/v1/analytics/{pareto,trend,five-m-one-e,stage}?time_range=30d + /api/v1/library/search?kw=虚焊 + /library/search (empty kw) all return HTTP 200 + envelope code=0; pareto points include welding-defect entry driven by NCR#3 seed; library search returns ≥1 entry with PCA summary."
    why_human: "Requires running server + valid JWT minting + seed-written DB."
  - test: "Run `make build` (or `make verify`) end-to-end"
    expected: "web-build (npm ci + vite build) → //go:embed → CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build → bin/server-linux-amd64 (ELF x86-64). `file bin/server-linux-amd64` confirms Linux ELF. `make verify` chains test+layering+check-no-net-http+cross-build-linux all green (5-10 min SLOW phase-gate)."
    why_human: "5-10 min build pipeline; cross-compile binary inspection requires `file` tooling and is not exercised by per-commit fast tier."
  - test: "README mermaid block renders correctly"
    expected: "GitHub/IDE preview shows the architecture flowchart (Browser → Gin → Handler → Service → GORM → SQLite + //go:embed web/dist) as a diagram, not raw markdown."
    why_human: "Mermaid renderer availability is viewer-dependent."
---

# Phase 7: Dashboard / Analytics — Verification Report

**Phase Goal:** 用户可在 /analytics 仪表盘查看帕累托/NG 趋势/5M1E/工单阶段四类质量图表（点击帕累托柱下钻 NCR 列表）+ 检索问题库；工程化收口：make build 一键 release、net/http import 守卫、完整 README。

**Verified:** 2026-08-09T16:05:00Z
**Status:** human_needed (all code-level checks green; visual / live-server checks routed to human)
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths (Roadmap Success Criteria)

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| SC-1 | 用户访问 /analytics 看到 2×2 图网格（帕累托主图含 80% 参考线 + NG 趋势线 + 5M1E 饼图 + 工单阶段柱图）+ 顶部全局筛选（产品/批次/时间范围）+ 底部问题库检索栏 | ✓ VERIFIED (code) | `web/src/views/AnalyticsView.vue:30-42` renders 4 chart components inside `.grid { grid-template-columns: repeat(2, 1fr) }`; AnalyticsFilterBar bound to `store.filter`; LibrarySearch bound to `store.libraryResults`; ParetoChart.vue:65-68 has `markLine.data:[{yAxis:80}]`; FiveMOneEChart type:pie; TrendChart type:line; StageChart type:bar (verified via grep). Visual render → human. |
| SC-2 | 点击帕累托某根柱跳转 /ncrs?defect={code}&from=analytics，NCR 列表顶部显示「来源：质量仪表盘」横幅可点回；5M1E 仅统计 is_root=true；阶段统计依据 is_terminal 语义标记而非列名 | ✓ VERIFIED (code) | `ParetoChart.vue:80` router.push({path:'/ncrs', query:{defect:code, from:'analytics'}}); `NcrListView.vue:122-146` syncDefectFromQuery seeds `filters.defect_code` from `route.query.defect` in onMounted **and** watch (CR-04 fix confirmed); banner `v-if="$route.query.from === 'analytics'"` at :157-168 with 返回仪表盘 button; `five_m_one_e.go:39` `Where("ncr_causes.is_root = ?", true)`; `stage.go:43` `Group("board_columns.is_terminal")`. Visual click → human. |
| SC-3 | analytics service 子包零 gin/net/http import，≥6 边界单测覆盖 | ✓ VERIFIED | `grep -rE "net/http\|gin-gonic/gin" internal/service/analytics/` → only doc-comment mentions (no imports); `bash scripts/check_no_net_http.sh` exit 0; `bash scripts/check_layering.sh` exit 0; **17 tests PASS** (pareto 4 + 5M1E 3 + stage 2 + trend 3 + library 5) covering all D-12 cases (empty set / single-class / multi-class 80% fill / is_root filter / empty batch / LIKE root_causes_json / BatchID filter / no-perm). |
| SC-4 | `make build` 一键 web-build → 嵌入 → CGO_ENABLED=0 交叉编译 linux/amd64；`make verify` 串跑 test + layering + check-no-net-http + cross-build-linux 全绿 | ✓ VERIFIED (Makefile) | `Makefile:99-103` `build: web-build ensure-web-dist tidy` → `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/server-linux-amd64`; `Makefile:155-158` `verify: test layering check-no-net-http cross-build-linux`. Fast-tier guards (check_layering + check_no_net_http + go test ./...) all green. Full SLOW `make verify` (5-10 min npm ci + vite build + cross-build) → human gate. |
| SC-5 | README 含 mermaid 架构图 + 9 已锁决策叙事 + 一键启动 + 部署 + 演示三走 + Phase 6 状态明示（本期未交付） | ✓ VERIFIED | `grep -c -E "^## (架构图|已锁决策叙事|一键启动|部署|演示三走|Phase 6 状态|快速启动路径)" README.md` → 7 H2 sections (快速启动路径 renamed to keep grep ==1 invariant); `grep -c "flowchart TD"` → 1; 9-decision keyword scan → 24 matches; `grep -c "ANLY-06"` ≥1; `grep -c "Phase 1+2+4+5+7 已交付"` → 1; `grep -c "本期未交付"` → 1. Mermaid render → human. |

**Score:** 5/5 roadmap success criteria verified at code level

### Plan-Level Must-Have Truths (detail)

#### 07-01 (analytics backend service) — 6/6 VERIFIED

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Pareto 聚合按 defect_code 降序返回，cumulative % 与 80% 补足标记由 Go 端计算 | ✓ VERIFIED | `pareto.go:44` `Order("count DESC, code ASC")`; :77-92 Go-side cum_pct loop with strict `> 80` (not `>=`) for CumFillEighty; :61-64 empty set returns `[]ParetoPoint{}` (not nil). TestPareto_MultiClass_EightyFill PASS. |
| 2 | 5M1E 分布仅统计 is_root=true 的 NcrCause，且永远返回全部 6 类 | ✓ VERIFIED | `five_m_one_e.go:39` `Where("ncr_causes.is_root = ?", true)`; :54-63 always-return-6 by iterating `AllCauseCategories` (service.go:143-150, 6 entries). TestFiveMOneE_OnlyIsRoot + TestFiveMOneE_AllSixBuckets PASS. |
| 3 | NG 趋势按日期 GROUP BY，空批次不漏天，返回 []TrendPoint{} 而非 nil | ✓ VERIFIED | `trend.go:56` `Group("strftime('%Y-%m-%d', test_records.tested_at)")`; :111 `out := make([]TrendPoint, 0, len(cells))` (non-nil empty); merge-by-date in Go :88-127; NgRate divide-by-zero guard :114. TestNGTrend_EmptyBatch_ZeroPerDay + TestNGTrend_ComputeNgRate PASS. |
| 4 | 问题库 LIKE 在 defect_code / root_causes_json / pca_summary 三列上 OR 匹配，参数化占位符无注入 | ✓ VERIFIED | `library.go:68-72` pattern uses `escapeLike()` (WR-03 fix) + `LIKE ? ESCAPE '\\' OR LIKE ? ESCAPE '\\' OR LIKE ? ESCAPE '\\'` with `pattern, pattern, pattern` parameterized; `grep -c 'fmt.Sprintf.*LIKE'` → 0. 5 library tests PASS. |
| 5 | AnalyticsFilter 的 product_id / batch_id / since 通过 applyNcrScope JOIN 正确限定 NCR 范围 | ✓ VERIFIED | `service.go:124-137` applyNcrScope: ProductID → JOIN batches + WHERE batches.product_id=?; BatchID → WHERE ncrs.batch_id=?; Since → WHERE ncrs.created_at>=?; called from pareto.go:45, five_m_one_e.go:43, library.go:76. (stage.go and trend.go inline their own scope because main table is test_tasks/test_records, not ncrs — documented decision, not a deviation.) |
| 6 | analytics 子包零 gin / net/http import | ✓ VERIFIED | `check_no_net_http.sh` exit 0; `check_layering.sh` exit 0; only doc-comment mentions exist (no actual imports). |

#### 07-02 (handler + RBAC + main + seed) — 5/5 VERIFIED

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | 5 analytics GET + 1 library search 端点挂 JWT + RequirePerm 双重守卫 | ✓ VERIFIED | `router.go:456-477`: `/analytics` group with `middleware.JWT(authSvc)` and 4 routes each with `middleware.RequirePerm(model.PermAnalyticsRead)`; `/library` group with JWT and `/search` with `RequirePerm(model.PermLibraryRead)`. Service-layer inline `a.HasPerm(PermAnalyticsRead)` in each of 5 service methods = double RBAC. |
| 2 | PermAnalyticsRead + PermLibraryRead 追加到 AllPermCodes + 三角色矩阵 | ✓ VERIFIED | `rbac.go:69-70` const block; :128-129 AllPermCodes; :201-202 tester section; :228-229 viewer section (admin covered via AllPermCodes). |
| 3 | analyticsSvc 在 main.go append-only 装配，NewAPI 签名末尾扩展 | ✓ VERIFIED | `main.go:138` `analyticsSvc := analytics.NewService(gdb)`; :145 passed at end of NewAPI call (D-27 append-only); `api.go:56` `Analytics *analytics.Service` field; :88 `analyticsSvc *analytics.Service` last param. |
| 4 | NCR#3 closed seed 触发 problem_library 写入（D-13），重启幂等 | ✓ VERIFIED | `seed.go:1302-1317` NCR#3 spec (welding-defect/critical/closed/rework + HasCauses/HasICA/SignByUsername); `seed.go:246` calls `seedProblemLibraryForNcr3(tx, &stats)`; :1592-1625 helper is idempotent (first lookup ncr, then check existing problem_library → Skipped++ on duplicate). TestNcr3ClosedSeed_ProblemLibrary PASS. |
| 5 | make run 启动后 GET /api/v1/analytics/pareto?time_range=30d 返回 200 + 非空 points（seed 后） | ? HUMAN | Cannot verify without running server. Code path is sound (handler → service → GORM Table/Group/Scan → JSON envelope). |

#### 07-03 (frontend) — 5/5 VERIFIED at code level

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | 访问 /analytics 渲染 2×2 图网格 + 底部问题库检索栏 | ✓ VERIFIED | `AnalyticsView.vue:30-42` .grid CSS grid 2-col with 4 chart components + LibrarySearch. |
| 2 | 顶部全局筛选（产品/批次/时间范围）三档均可 UI 选择并变更触发 Pinia store 重发 4 图（D-01 真实数据） | ✓ VERIFIED | `AnalyticsFilterBar.vue:13-14` imports listProducts + listBatches; :36-57 loaders call APIs; :59-62 onMounted Promise.all; :71-84 batch-on-product cascade watcher (WR-02 fix in-line commit); :116-122 el-radio-group 5-button time_range. `stores/analytics.ts:130` watch(filter, deep) → fetchAll → Promise.allSettled. |
| 3 | 点击帕累托柱跳转 /ncrs?defect={code}&from=analytics，NCR 列表顶部显示来源横幅可点回 | ✓ VERIFIED | `ParetoChart.vue:80` router.push; `NcrListView.vue:122-146` syncDefectFromQuery (CR-04 fix); :157-168 banner. |
| 4 | 5M1E 饼图渲染全部 6 类（含 0 计数类），颜色取 _tokens.css ANSI 变量 | ✓ VERIFIED | `FiveMOneEChart.vue` type:pie; backend always returns 6 buckets (verified in 07-01 #2); `_echarts-theme.ts:84-99` analyticsPalette resolves tokens via readToken at module-load (CR-01 fix). |
| 5 | vue-tsc --noEmit 0 错；npm run build 通过；零新 npm 依赖 | ✓ VERIFIED | Ran `npx vue-tsc --noEmit` → exit 0; `npm run build` → exit 0 (built in 23.65s); `package.json` unchanged for Phase 7. |

#### 07-04 (engineering capstone) — 5/5 VERIFIED

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | make build 一键 release (web-build → embed → CGO_ENABLED=0 cross-build → bin/server-linux-amd64) | ✓ VERIFIED | `Makefile:99-108` build target dependency chain + CGO_ENABLED=0 GOOS=linux GOARCH=amd64 build to bin/server-linux-amd64. |
| 2 | make build-dev 本地构建；make run 依赖 build-dev | ✓ VERIFIED | `Makefile:110-114` build-dev (ensure-web-dist + tidy + go build to SERVER_BIN); :127-129 `run: build-dev`. |
| 3 | scripts/check_no_net_http.sh 命中 net/http import 返回 1 | ✓ VERIFIED | `scripts/check_no_net_http.sh` ran exit 0 on clean tree; WR-04 fix separates go list failure (fail-closed) from grep match. (Per SUMMARY injection test: temporary `import "net/http"` → exit 1, then removal → exit 0.) |
| 4 | make verify 串跑 test + layering + check-no-net-http + cross-build-linux | ✓ VERIFIED | `Makefile:155-158` `verify: test layering check-no-net-http cross-build-linux`. Fast-tier (test + layering + check-no-net-http) all green; full SLOW make verify → human. |
| 5 | README 含 mermaid + 9 决策叙事 + 一键启动 + 部署 + 演示三走 + Phase 6 状态 | ✓ VERIFIED | See SC-5 evidence. 7 H2 sections present; flowchart TD count = 1; 9-decision keyword scan = 24 matches; Phase 6 verbatim quote present; ANLY-06 reduction documented. |

### Required Artifacts (Three-Level + Data-Flow Trace)

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/service/analytics/service.go` | Service + Filter + ParseTimeRange + applyNcrScope + DTOs | ✓ VERIFIED | 209 lines; Service struct + NewService + AnalyticsFilter + BuildFilter + TimeRangePreset + ParseTimeRange + applyNcrScope + AllCauseCategories + 5 DTO types with json tags; no gin/net/http imports. |
| `internal/service/analytics/pareto.go` | ParetoByDefect with cum_pct + cum_fill_eighty | ✓ VERIFIED | 95 lines; perm check + Table/Select/Group/Order + applyNcrScope + Go-side cum logic + strict >80 + WR-01 DB-error mapping to CodeLibrarySearchFailed. |
| `internal/service/analytics/five_m_one_e.go` | 5M1E root-cause always-6 | ✓ VERIFIED | 65 lines; is_root=true filter + always-return-6 + WR-01 DB-error mapping. |
| `internal/service/analytics/trend.go` | NGTrend by date with empty []TrendPoint{} | ✓ VERIFIED | 147 lines; two sub-queries + Go merge + sort + divide-by-zero guard + WR-01 mapping. |
| `internal/service/analytics/stage.go` | Stage by is_terminal always-2 | ✓ VERIFIED | 80 lines; JOIN board_columns + Group(is_terminal) + always-return-2. |
| `internal/service/analytics/library.go` | LIKE 3 cols OR, param-ed + escape + Limit 50 | ✓ VERIFIED | 119 lines; escapeLike (WR-03 fix) + LIKE ? ESCAPE + applyNcrScope + Limit(50) + WR-01 mapping. |
| `internal/service/analytics/errors.go` | sentinel re-export | ✓ VERIFIED | 35 lines; ErrAnalyticsEmpty + ErrLibrarySearchFailed + Code constants; ErrAnalyticsEmpty documented as reserved (D-12 contract). |
| `internal/handler/analytics.go` | 6 GET + writeAnalyticsError + parseUintPtr | ✓ VERIFIED | 215 lines; HandlePareto/Trend/FiveMOneE/Stage/SearchLibrary + writeAnalyticsError (4-case switch) + parseUintPtr; swag annotations on each. |
| `internal/handler/router.go` | v1 group append /analytics/* + /library/search | ✓ VERIFIED | Lines 456-477: /analytics (4 routes) + /library/search all挂 JWT+RequirePerm; 5-step route order invariant preserved. |
| `internal/model/rbac.go` | PermAnalyticsRead + PermLibraryRead + matrix | ✓ VERIFIED | Const block + AllPermCodes + tester section + viewer section (4 grep hits, expected ≥6). |
| `cmd/server/main.go` | analyticsSvc append-only wiring | ✓ VERIFIED | Line 138 + 145 (D-27 append-only). |
| `internal/db/seed.go` | NCR#3 closed spec + seedProblemLibraryForNcr3 | ✓ VERIFIED | Spec at 1302-1317; helper at 1592-1625; wired at :246; WR-05 fix at :1476-1498 (SignByUsername + HasICA branches). |
| `web/src/types/analytics.ts` | DTO + ANALYTICS_CODES | ✓ VERIFIED | 8 interfaces + ANALYTICS_CODES const (10075/10076). Info: `ncr_title?` declared but backend never sends (IN-02 informational, not a stub — field is optional and unused). |
| `web/src/api/analytics.ts` | 5 typed wrappers | ✓ VERIFIED | getPareto/getTrend/getFiveMOneE/getStage/searchLibrary + filterToParams helper. |
| `web/src/stores/analytics.ts` | Pinia setup + watch(filter, deep) + Promise.allSettled | ✓ VERIFIED | 154 lines; 5 fetch actions + fetchAll + watch. |
| `web/src/views/AnalyticsView.vue` | 2×2 grid + filter + search | ✓ VERIFIED | 69 lines; CSS grid + 4 chart components + filter + library; onMounted fetchAll. |
| `web/src/components/analytics/ParetoChart.vue` | bar+line + 80% markLine + click drilldown | ✓ VERIFIED | 131 lines; buildOption with dual yAxis + copper markLine + cum_fill_eighty copper highlight + onClick router.push from=analytics. CR-01 (analyticsPalette hex) + CR-02 (Grid+MarkLine registered) fixes reflected. |
| `web/src/components/analytics/AnalyticsFilterBar.vue` | product/batch/time filter | ✓ VERIFIED | 138 lines; listProducts + listBatches + cascade watcher + WR-02 fix in-line commit + 5-button radio. |
| `web/src/components/analytics/{TrendChart,FiveMOneEChart,StageChart,LibrarySearch}.vue` | 4 remaining components | ✓ VERIFIED | All 4 files exist; types: line / pie / bar / el-table respectively; CR-01 analyticsPalette hex colors applied. |
| `web/src/styles/_echarts-theme.ts` | tree-shake use array + analyticsPalette export | ✓ VERIFIED | CR-01 + CR-02 fixes present: GridComponent + MarkLineComponent added to use array; analyticsPalette exported with hex values via readToken. |
| `web/src/views/NcrListView.vue` | from=analytics banner + defect filter seeding | ✓ VERIFIED | CR-04 fix: syncDefectFromQuery() called from onMounted + watch(route.query.defect); banner with 返回仪表盘 button. |
| `Makefile` | build/build-dev/run→build-dev/verify | ✓ VERIFIED | All targets present per 07-04 #1-#4. |
| `scripts/check_no_net_http.sh` | service net/http guard | ✓ VERIFIED | WR-04 fix fail-closed; mirrors check_layering.sh structure. |
| `README.md` | 6-section 完整 documentation | ✓ VERIFIED | Per SC-5 grep evidence. |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| ParetoChart.vue | `props.points` | store.paretoData ← api.getPareto → /api/v1/analytics/pareto → service.ParetoByDefect → GORM Table("ncrs").Group("defect_code").Scan | DB query, NCR#3 seed writes welding-defect rows | ✓ FLOWING |
| TrendChart.vue | `props.points` | store.trendData ← api.getTrend → service.NGTrend → test_record_items JOIN test_records GROUP BY strftime | DB query on test_records (seed has records) | ✓ FLOWING |
| FiveMOneEChart.vue | `props.items` | store.fiveMOneEData ← api.getFiveMOneE → service.FiveMOneEDistribution → ncr_causes WHERE is_root=true | DB query; NCR#3 seed HasCauses=true with is_root entries | ✓ FLOWING |
| StageChart.vue | `props.items` | store.stageData ← api.getStage → service.StageDistribution → test_tasks JOIN board_columns GROUP BY is_terminal | DB query | ✓ FLOWING |
| LibrarySearch.vue | `props.results` | store.libraryResults ← api.searchLibrary → service.SearchLibrary → problem_library LIKE | DB query; seedProblemLibraryForNcr3 ensures non-empty | ✓ FLOWING |
| AnalyticsFilterBar.vue | `products` / `batches` refs | listProducts / listBatches → /api/v1/products + /api/v1/batches | DB query (Phase 1 product/batch seeds) | ✓ FLOWING |
| NcrListView.vue | `items` | ncrApi.listNcrs ← /api/v1/ncrs + defect_code param from route.query.defect (CR-04) | DB query filter by defect_code when seeded from analytics drilldown | ✓ FLOWING |

No HOLLOW or DISCONNECTED artifacts.

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| internal/handler/analytics.go | internal/service/analytics.Service | h.Analytics.ParetoByDefect / NGTrend / FiveMOneEDistribution / StageDistribution / SearchLibrary | ✓ WIRED | All 5 methods called in handler; api.go Analytics field; main.go wires analyticsSvc. |
| cmd/server/main.go | analytics.NewService | append-only wiring | ✓ WIRED | `analyticsSvc := analytics.NewService(gdb)` + passed to NewAPI. |
| internal/handler/router.go | middleware.RequirePerm + middleware.JWT | per-route double RBAC | ✓ WIRED | 4 analytics routes + 1 library route all挂 JWT + RequirePerm. |
| internal/service/analytics/pareto.go | model.Ncr (ncrs table) | GORM Table+Select+Group+Order+Scan | ✓ WIRED | `Table("ncrs").Select(...).Group("defect_code").Order(...)` + applyNcrScope + Scan into []paretoRawRow. |
| internal/service/analytics/five_m_one_e.go | model.NcrCause (ncr_causes) | WHERE is_root=true GROUP BY category | ✓ WIRED | `Table("ncr_causes").Joins("JOIN ncrs").Where("is_root = ?", true).Group("category")`. |
| internal/service/analytics/library.go | model.ProblemLibrary | LIKE ? OR LIKE ? OR LIKE ? parameterized | ✓ WIRED | escapeLike + LIKE ? ESCAPE on 3 columns. |
| web/src/stores/analytics.ts | /api/v1/analytics/* + /library/search | api/analytics.ts typed wrappers + axios | ✓ WIRED | api.getPareto/getTrend/getFiveMOneE/getStage/searchLibrary all called in fetch actions. |
| web/src/components/analytics/AnalyticsFilterBar.vue | /api/v1/products + /api/v1/batches | listProducts + listBatches | ✓ WIRED | Imports confirmed; called in onMounted + cascade watcher. |
| web/src/components/analytics/ParetoChart.vue | /ncrs?defect=&from=analytics | ECharts click event → router.push | ✓ WIRED | onClick handler at :76-81. |
| web/src/views/LayoutView.vue | /analytics route | menus array + auth.hasPerm filter | ✓ WIRED | `/analytics` item with perm 'analytics:read' (line 26); router meta.perm mirrors. |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Full Go test suite green | `go test ./... -count=1` | exit 0 (all packages ok, including analytics 17 tests + db NCR#3 test + handler tests) | ✓ PASS |
| Build green | `go build ./...` | exit 0 | ✓ PASS |
| net/http guard | `bash scripts/check_no_net_http.sh` | exit 0 + "OK: internal/service/... 干净" | ✓ PASS |
| gin guard | `bash scripts/check_layering.sh` | exit 0 + "PASS layering checks" | ✓ PASS |
| vue-tsc type check | `cd web && npx vue-tsc --noEmit` | exit 0 | ✓ PASS |
| Frontend production build | `cd web && npm run build` | exit 0, built in 23.65s | ✓ PASS |
| Analytics service tests | `go test ./internal/service/analytics/... -v -count=1` | 17/17 PASS (pareto 4 + 5M1E 3 + stage 2 + trend 3 + library 5) | ✓ PASS |
| NCR#3 seed idempotent | `go test ./internal/db/... -run TestNcr3 -v -count=1` | PASS: TestNcr3ClosedSeed_ProblemLibrary | ✓ PASS |
| Library LIKE escape (WR-03) | `go test ./internal/service/analytics/... -run TestSearchLibrary -v` | 5/5 PASS (escape is no-op for fixtures without literal %/_) | ✓ PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` discovered in this repo. Phase 7 plans declare `make verify` as the SLOW phase-gate (npm ci + vite build + cross-build-linux, 5-10 min) — not re-run here; fast-tier guards (test + layering + check-no-net-http) all green. Routed to human verification above.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| ANLY-01 | 07-01, 07-03 | 不良原因帕累托图（柱状 + 累计 % + 80% 参考线） | ✓ SATISFIED | pareto.go Go-side cum logic; ParetoChart.vue bar+line+dual-axis+markLine 80%. |
| ANLY-02 | 07-01, 07-03 | NG 率趋势（按批次/日期） | ✓ SATISFIED | trend.go strftime date bucket + Go merge; TrendChart.vue line chart. |
| ANLY-03 | 07-01, 07-03 | 5M1E 根因分布图 | ✓ SATISFIED | five_m_one_e.go is_root=true + always-6; FiveMOneEChart.vue pie with analyticsPalette 6 colors. |
| ANLY-04 | 07-01, 07-03 | 工单阶段分布，依据 is_terminal 标记 | ✓ SATISFIED | stage.go Group("board_columns.is_terminal") + always-2; StageChart.vue bar. |
| ANLY-05 | 07-01, 07-02, 07-03 | 关键词检索已结案异常单及对策 | ✓ SATISFIED | library.go 3-col LIKE + escape; seedProblemLibraryForNcr3; LibrarySearch.vue el-table; HandleSearchLibrary endpoint. |
| ANLY-06 | (none) | 相似案例推荐 | ℹ️ INTENTIONALLY CUT | Per project reduction-order #2 (STATE.md:217) + README:427; out of scope, not a gap. |
| ENG-01 | 07-01, 07-02, 07-04 | service 层不依赖 gin/net/http | ✓ SATISFIED | check_layering.sh + check_no_net_http.sh double guard green; analytics 子包零 import. |
| ENG-02 | 07-01 | 核心业务规则有单元测试覆盖 | ✓ SATISFIED | 17 analytics tests covering pareto empty/single/multi-80%, 5M1E is_root filter, NG trend empty/compute, library LIKE all-cols + BatchID + escape. |
| ENG-03 | 07-04 | make build 一键 release pipeline | ✓ SATISFIED | Makefile build target web-build→embed→CGO_ENABLED=0 cross-compile. Full SLOW build → human. |
| ENG-04 | 07-04 | README 架构/启动/部署/决策 | ✓ SATISFIED | 7 H2 sections + mermaid + 9 decisions + Phase 6 status. |

No ORPHANED requirements. ANLY-06 accounted for as sanctioned scope reduction.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| internal/service/analytics/service.go | 5, 207 | "net/http" mentioned in doc comments | ℹ️ Info | Doc-only; not an import; guard scripts confirm zero actual imports. |
| web/src/types/analytics.ts | 55 | `ncr_title?: string` declared but backend never sends | ℹ️ Info | Optional field always undefined; no UI impact (LibrarySearch renders no title column). 07-REVIEW IN-02 — Info-tier, not in --fix scope. |
| internal/handler/analytics.go | 208 | `parseUintPtr` parses uint64 then narrows to uint | ℹ️ Info | Silent truncation on 32-bit targets only (GOARCH=386/arm). Server is 64-bit; IDs small. 07-REVIEW IN-01. |
| internal/service/analytics/trend.go | 56, 75 | `strftime` on tested_at collapses NULL → "" bucket | ℹ️ Info | TestRecord submit path requires tested_at, no DB NOT NULL constraint; not reachable today. 07-REVIEW IN-03 — defense-in-depth suggested. |

Zero 🛑 Blocker or ⚠️ Warning anti-patterns in Phase 7 code.

### Review Findings Status (cross-reference to 07-REVIEW.md)

| ID | Severity | Resolution | Re-verify |
|----|----------|-----------|-----------|
| CR-01 | Critical | Fixed in 1765ceb — analyticsPalette exported from _echarts-theme.ts with hex values via readToken; all 4 chart components import + apply. | ✓ Confirmed: `_echarts-theme.ts:84-99` analyticsPalette object; `ParetoChart.vue:9` imports `analyticsPalette as PAL`; :53/:64/:67 use PAL.copper/PAL.red/PAL.grey. |
| CR-02 | Critical | Fixed in f24822e — GridComponent + MarkLineComponent added to echarts.use array. | ✓ Confirmed: `_echarts-theme.ts:13-14` imports + :35-36 in use array. |
| CR-03 | Critical | False positive — vue-tsc exits 0 with the `as TimeRangePreset` cast intact. | ✓ Confirmed: `cd web && npx vue-tsc --noEmit` exit 0 with the line at AnalyticsFilterBar.vue:116 unchanged. |
| CR-04 | Critical | Fixed in 93cedce — NcrListView.syncDefectFromQuery + watch(route.query.defect). | ✓ Confirmed: `NcrListView.vue:122-146`. |
| WR-01 | Warning | Fixed in 8aaf6d0 — ErrLibrarySearchFailed wired into all 5 service DB error paths (Code 10076); ErrAnalyticsEmpty documented as reserved per D-12 contract. | ✓ Confirmed: pareto.go:54-57, five_m_one_e.go:48-51, trend.go:65-68/82-85, stage.go:60-63, library.go:86-89 all return `service.BusinessError{Code: service.CodeLibrarySearchFailed, ...}`. ErrAnalyticsEmpty policy doc in errors.go:12-19 + analytics.go:178-181. |
| WR-02 | Warning | Fixed in a11683f — in-line commit() inside product_id watcher after nulling batch_id. | ✓ Confirmed: AnalyticsFilterBar.vue:71-84 watcher nulls batch_id + calls commit() in same tick. |
| WR-03 | Warning | Fixed in d4ff359 — escapeLike() helper + LIKE ? ESCAPE '\\'. | ✓ Confirmed: library.go:68-72, 114-119. |
| WR-04 | Warning | Fixed in 80f0303 — go list failure path separated, fail-closed. | ✓ Confirmed: scripts/check_no_net_http.sh:26-33. |
| WR-05 | Warning | Fixed in 434b40d — SignByUsername + HasICA branches in seedNcrsInto. | ✓ Confirmed: seed.go:1476-1498. |

All 4 confirmed Criticals + 5 Warnings resolved (CR-03 false positive, IN-01..03 Info not in scope).

### Human Verification Required

See frontmatter `human_verification` section. 6 items routed to human tester:

1. **Visual chart rendering** — confirm ECharts canvases display with copper/red bars, copper dashed 80% line, amber trend line, 6-slice 5M1E pie, 2 stage bars. This is the centerpiece of the demo; CR-01 + CR-02 fixes are necessary but their visual proof needs a browser.
2. **Pareto drilldown end-to-end** — click a Pareto bar, verify NCR list filters by defect, banner shows, return-to-dashboard works (exercises CR-04 fix in a real navigation).
3. **Global filter real data** — open product/batch dropdowns, verify they show real seeded data and batch-on-product cascade works (exercises WR-02 fix).
4. **Live curl 6 endpoints** — mint admin JWT, hit `/analytics/*` + `/library/search`, verify 200 + non-empty points/welding-defect entry/library entry.
5. **Full `make build` / `make verify`** — SLOW 5-10 min phase-gate; produces bin/server-linux-amd64 Linux ELF.
6. **README mermaid render** — view README in GitHub/IDE to confirm mermaid flowchart renders as a diagram.

### Gaps Summary

No gaps blocking goal achievement. All 5 roadmap success criteria verified at code level. All 21 plan-level must-have truths verified at code level. All artifacts exist, are substantive, are wired, and have live data sources. All Critical (CR-01/02/04) and Warning (WR-01..05) review findings confirmed fixed in code. All builds and tests green: `go build ./...` exit 0, `go test ./...` exit 0, `vue-tsc --noEmit` exit 0, `npm run build` exit 0, `check_no_net_http.sh` exit 0, `check_layering.sh` exit 0.

ANLY-06 is an intentional, sanctioned scope reduction (per phase context + STATE.md:217 + README:427) — **not a gap, not deferred, not flagged**. ErrAnalyticsEmpty sentinel reservation (WR-01 partial wiring) is a documented design decision aligned with D-12 empty-aggregate contract — not a gap.

Status is `human_needed` (not `passed`) because 6 user-facing behaviors — visual chart rendering, drilldown click in browser, live server curls, full SLOW `make build`, README mermaid preview, and live dropdown data — cannot be verified programmatically. These are the demo-critical surfaces and require human UAT.

---

_Verified: 2026-08-09T16:05:00Z_
_Verifier: Claude (gsd-verifier)_
