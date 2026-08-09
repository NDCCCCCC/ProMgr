---
phase: 07-dashboard
plan: 01
subsystem: analytics (backend service slice)
tags: [analytics, pareto, ng-trend, 5m1e, library-search, tdd, gorm, layering]
requires:
  - Phase 5 NCR (Ncr / NcrCause / CauseCategory 6 枚举)
  - Phase 5 ProblemLibrary sink
  - Phase 3 TestRecord / TestRecordItem
  - Phase 2 BoardColumn.IsTerminal
provides:
  - "internal/service/analytics.Service + NewService（1:1 镜像 material.Service）"
  - "AnalyticsFilter + BuildFilter + ParseTimeRange + TimeRangePreset 5 档 + AllCauseCategories 6 类"
  - "ParetoByDefect(ctx, actor, filter) → []ParetoPoint{Code,Count,CumPct,CumFillEighty}（含 Go 端累计 % + 严格 >80 标记）"
  - "FiveMOneEDistribution(ctx, actor, filter) → always 6 CauseBucket（仅 is_root=true）"
  - "StageDistribution(ctx, actor, filter) → always 2 StageBucket（按 board_columns.is_terminal 分桶）"
  - "NGTrend(ctx, actor, filter) → []TrendPoint（按 strftime '%Y-%m-%d' GROUP BY，Go 端 merge ng/total）"
  - "SearchLibrary(ctx, actor, filter, kw) → []LibraryEntry（三列 OR LIKE ? 全参数化，Limit 50）"
  - "CodeAnalyticsEmpty=10075 + CodeLibrarySearchFailed=10076 + 2 sentinel（Phase 7 append）"
affects:
  - "internal/service/errors.go（append 2 codes + 2 sentinels；10075/10076 因 Phase 6 已占 10070-10074）"
tech-stack:
  added: []
  patterns:
    - "Service struct + NewService 镜像（material 子包）"
    - "Table().Joins().Select().Group().Order().Scan() 原生 GORM 聚合"
    - "inline perm check + service.ErrForbidden sentinel"
    - "applyNcrScope vs applyTrendScope（主表不同时分别 inline）"
    - "Go 端 cumulative % / NgRate / always-return-N 桶填充"
    - "RED → GREEN TDD 双 commit 节奏"
key-files:
  created:
    - internal/service/analytics/service.go
    - internal/service/analytics/errors.go
    - internal/service/analytics/pareto.go
    - internal/service/analytics/pareto_test.go
    - internal/service/analytics/five_m_one_e.go
    - internal/service/analytics/five_m_one_e_test.go
    - internal/service/analytics/stage.go
    - internal/service/analytics/stage_test.go
    - internal/service/analytics/trend.go
    - internal/service/analytics/trend_test.go
    - internal/service/analytics/library.go
    - internal/service/analytics/library_test.go
    - internal/service/analytics/analytics_test.go
  modified:
    - internal/service/errors.go
decisions:
  - "analytics 子包临时本地常量 PermAnalyticsRead/PermLibraryRead（model.PermAnalyticsRead 由 Plan 02 落地；字符串值对齐）"
  - "Stage / Trend 不走 applyNcrScope，因主表不是 ncrs（test_tasks / test_records）；各自内联 scope helper"
  - "Pareto CumFillEighty 用严格 > 80（非 >= 80），保证 5/3/2 场景的 80% 桶不误触发"
  - "Trend 用 ng/total 双子查询 + Go merge（避免 SQLite UNION+GROUP 跨方言问题）"
  - "Library LIKE 全参数化（grep 'fmt.Sprintf.*LIKE' == 0），pattern 仅作 ? 占位符的值传入"
metrics:
  duration: ~18 min
  completed: 2026-08-09
---

# Phase 7 Plan 01: 仪表盘 analytics 后端服务切片 Summary

新建 `internal/service/analytics/` 子包：5 个只读聚合服务（帕累托 / 5M1E / 工单阶段 / NG 趋势 / 问题库 LIKE）+ 17 个边界单测 + 2 个 Phase 7 业务错误码；零 gin/net/http import，TDD RED→GREEN 双 commit 节奏，3 偏差（错误码顺延 / scope helper 分流 / Trend scope 走 tested_at）。

---

## Tasks

### Task 1 — analytics 子包骨架 + 错误码 + AnalyticsFilter（fb5504e）

- **service.go**：`Service` struct + `NewService`（1:1 镜像 material.Service）+ `AnalyticsFilter{ProductID, BatchID, Since}` + `BuildFilter` 工厂 + `ParseTimeRange` 5 档映射 + `TimeRangePreset` 常量 + `applyNcrScope`（NCR 域过滤）+ `AllCauseCategories` 6 类 + 5 DTO 类型 + 本地 perm 常量（避免动 model/rbac.go，Plan 02 拥有）
- **errors.go**：re-export `ErrAnalyticsEmpty` / `ErrLibrarySearchFailed` + `CodeAnalyticsEmpty` / `CodeLibrarySearchFailed`
- **internal/service/errors.go**：append `CodeAnalyticsEmpty = 10075` + `CodeLibrarySearchFailed = 10076` + 2 sentinels

### Task 2 — 帕累托 + 5M1E + 阶段分布聚合（RED be28a8c → GREEN 24eb0f9）

- **pareto.go**：`Table(ncrs).Select(code,count).Where(defect_code<>'').Group.Order(count DESC, code ASC)` + `applyNcrScope` + Go 端累计 %（math.Round 2dp）+ 严格 >80 标记 `CumFillEighty`
- **five_m_one_e.go**：`Table(ncr_causes) JOIN ncrs Where(is_root=true, category<>'').Group(category)` + always-return-6（D-05，遍历 `AllCauseCategories` 补 0 桶）
- **stage.go**：`Table(test_tasks) JOIN board_columns + batches Group(is_terminal)` + always-return-2（「进行中/已完结」）+ inline scope（主表 test_tasks 非 ncrs）
- **测试**：9 cases（Pareto 4 / 5M1E 3 / Stage 2），覆盖空集 / 单类 100% / 多类 80% 补足 / is_root 过滤 / 6 桶常返 / 2 桶常返 / NoPerm

### Task 3 — NG 趋势 + 问题库 LIKE 检索（RED cd6f666 → GREEN a720a39）

- **trend.go**：双子查询（ng/total）+ Go 端 merge by date + `strftime('%Y-%m-%d', tested_at)` 按天聚合 + `applyTrendScope`（主表 test_records 非 ncrs）+ NgRate 防除零
- **library.go**：`Table(problem_library) JOIN ncrs` + 三列 OR LIKE ? 全参数化（defect_code / root_causes_json / pca_summary）+ `Limit(50)`（T-07-06）+ `Order(created_at DESC)`
- **测试**：8 cases（Trend 3 / Library 5），覆盖空批次 / 40% NgRate / 「虚焊」LIKE root_causes_json / 三列任一命中 / BatchID 过滤 / 空 kw 全返 / NoPerm

---

## TDD Gate Compliance

本 plan 的 2 个 `tdd="true"` task 严格按 RED → GREEN 双 commit 节奏执行，git log 可验证：

| Gate | Task 2 | Task 3 |
|------|--------|--------|
| RED `test(...)` commit | be28a8c | cd6f666 |
| GREEN `feat(...)` commit | 24eb0f9 | a720a39 |

每个 RED commit 都跑过 `go test` 显式失败（stubs 返 nil 触发 assertion 错误，非 build error）；每个 GREEN commit 都让对应测试全 PASS。无 REFACTOR commit（代码已干净，无需重构）。

---

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] 错误码顺延 10070/10071 → 10075/10076**
- **Found during:** Task 1
- **Issue:** Plan action §162 写「`CodeAnalyticsEmpty = 10070` + `CodeLibrarySearchFailed = 10071`」，假设 Phase 6 占用 10065-10069。但 06-01a 实际落地占用 10070-10074（scheduler 5 个 sentinels）。Plan 写于 06-01a 之前，引用了过时的「下一空闲码」假设。
- **Fix:** 改用 10075 + 10076（Phase 6 已占用的下一空闲），保持 D-27 append-only 不动既有码。同时把 plan 注释里的「10065-10069 reserved for Phase 6」更新为「10070-10074 = Phase 6 scheduler，10075-10076 = Phase 7 analytics」。
- **Files modified:** internal/service/errors.go（const 段 + var 段 append）
- **Commit:** fb5504e

**2. [Rule 1 - Bug] applyNcrScope 不能用于 Stage / Trend（主表不是 ncrs）**
- **Found during:** Task 2 / Task 3 实现
- **Issue:** Plan action 让 stage.go 与 trend.go 调 `filter.applyNcrScope(q)`，但 `applyNcrScope` 硬编码 `ncrs.batch_id` / `ncrs.created_at`，而 stage 主表是 `test_tasks`、trend 主表是 `test_record_items + test_records`，SQL 中根本没有 `ncrs` 别名，会导致 SQL 执行错。
- **Fix:** stage.go 内联 scope 三行（product/batch/since 直接作用 test_tasks / batches）；trend.go 引入 `applyTrendScope(q, filter)` 辅助函数，作用在 test_records / batches 上（since 改为 `test_records.tested_at` 而非 created_at，对齐趋势业务语义）。applyNcrScope 仅用于真正查 ncrs 的方法（pareto / 5M1E / library）。
- **Files modified:** internal/service/analytics/stage.go（inline scope）, internal/service/analytics/trend.go（applyTrendScope helper）
- **Commits:** 24eb0f9, a720a39

**3. [Rule 2 - 补关键功能] Trend Since 走 tested_at 而非 created_at**
- **Found during:** Task 3 实现
- **Issue:** Plan 让 `applyNcrScope` 把 Since 作用在 `ncrs.created_at`，但趋势关心的是 `test_records.tested_at`（检验发生时刻）—— 用 created_at 会让补录数据漏掉时间窗口。
- **Fix:** `applyTrendScope` 把 Since 显式作用在 `test_records.tested_at`，并在注释中说明业务语义差异。
- **Files modified:** internal/service/analytics/trend.go
- **Commit:** a720a39

### Plan Adhered

其余全部按 plan 执行：Service struct 1:1 镜像、5M1E always-return-6、Stage always-return-2、Pareto 严格 >80 标记、Library 三列 OR LIKE ? 全参数化、Limit 50、空集返 `[]T{}` 非 nil、内联 perm check + ErrForbidden、零 gin/net/http import。

---

## TDD / Quality Gates

| Gate | Result |
|------|--------|
| `go build ./...` | PASS |
| `go vet ./internal/service/analytics/...` | PASS |
| `go test ./internal/service/analytics/... -count=1` | PASS（17 cases） |
| `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/server` | PASS |
| `bash scripts/check_layering.sh` | PASS（service 子树零 gin/net/http） |
| `grep 'fmt.Sprintf.*LIKE' library.go` | 0 命中（无字符串拼 SQL） |
| `grep 'gin-gonic/gin\|"net/http"' internal/service/analytics/*.go` | 0 命中 |

D-12 ≥7 case 硬指标超额完成：实际 17 case（Pareto 4 + 5M1E 3 + Stage 2 + Trend 3 + Library 5），覆盖 plan 列出的全部场景 + NoPerm RBAC + 三列 OR + BatchID JOIN + 严格 >80 边界 + divide-by-zero 守卫。

---

## Threat Model Mitigation Verification

| Threat ID | Mitigation in code | Status |
|-----------|-------------------|--------|
| T-07-01 (Info Disclosure: 4 aggregations) | 每方法首行 `if !a.HasPerm(PermAnalyticsRead) { return nil, service.ErrForbidden }`（TestPareto_NoPerm / TestFiveMOneE_NoPerm / TestStageDistribution_NoPerm / TestNGTrend_NoPerm 4 测试断言） | ✓ |
| T-07-02 (Info Disclosure: SearchLibrary) | `if !a.HasPerm(PermLibraryRead) { ... }`（TestSearchLibrary_NoPerm 断言） | ✓ |
| T-07-03 (Tampering: AnalyticsFilter) | product/batch 是 `*uint` 强类型；handler 层 strconv 解析（Wave 2 Plan 02），service 只收指针；WHERE 全 `?` 占位符 | ✓ |
| T-07-04 (Tampering: ParseTimeRange) | 5 档枚举 switch，default 返 nil（不构造非法 duration） | ✓ |
| T-07-05 (Tampering: SearchLibrary LIKE) | `pattern := "%" + kw + "%"` 仅作 `?` 值传入，GORM 驱动转义；`grep 'fmt.Sprintf.*LIKE' == 0` | ✓ |
| T-07-06 (DoS: SearchLibrary 无界返回) | `q.Order(...).Limit(50)` 硬上限 | ✓ |
| T-07-07 (Info Disclosure: NG 趋势跨批次) | `applyTrendScope` 同时作用于 ng 子查询 + total 子查询（plan action §3 明确） | ✓ |

---

## Known Stubs

无。所有 5 个聚合方法均已实装真实查询逻辑；前端 Wave 2 handler / ECharts 由 Plan 02/03 落地。

---

## Threat Flags

无新威胁面。所有聚合方法是只读 SQL；不引入新网络端点（handler 在 Plan 02 落地）；不修改 schema（既有 NcrCause / ProblemLibrary / TestRecord / BoardColumn 表的 read-only 消费）。

---

## Self-Check: PASSED

**Created files exist:**
- FOUND: internal/service/analytics/service.go
- FOUND: internal/service/analytics/errors.go
- FOUND: internal/service/analytics/pareto.go
- FOUND: internal/service/analytics/five_m_one_e.go
- FOUND: internal/service/analytics/stage.go
- FOUND: internal/service/analytics/trend.go
- FOUND: internal/service/analytics/library.go
- FOUND: internal/service/analytics/pareto_test.go
- FOUND: internal/service/analytics/five_m_one_e_test.go
- FOUND: internal/service/analytics/stage_test.go
- FOUND: internal/service/analytics/trend_test.go
- FOUND: internal/service/analytics/library_test.go
- FOUND: internal/service/analytics/analytics_test.go

**Modified files exist:**
- FOUND: internal/service/errors.go (CodeAnalyticsEmpty=10075 + CodeLibrarySearchFailed=10076 + 2 sentinels appended)

**Commits exist:**
- FOUND: fb5504e (feat — Task 1 skeleton + errors + AnalyticsFilter)
- FOUND: be28a8c (test — Task 2 RED)
- FOUND: 24eb0f9 (feat — Task 2 GREEN)
- FOUND: cd6f666 (test — Task 3 RED)
- FOUND: a720a39 (feat — Task 3 GREEN)

**Build / test / layering / cross-compile:** all PASS (verified via `go build ./...`, `go test ./internal/service/analytics/...`, `bash scripts/check_layering.sh`, `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build`).
