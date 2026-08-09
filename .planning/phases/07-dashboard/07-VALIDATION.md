---
phase: 7
slug: dashboard
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-08-09
---

# Phase 7 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go `testing` stdlib + `github.com/stretchr/testify/require` (existing) |
| **Config file** | None — Go stdlib testing |
| **Quick run command** | `go test ./internal/service/analytics/... -count=1` |
| **Full suite command** | `go test ./... -count=1` |
| **Estimated runtime** | ~30 seconds (in-memory SQLite for analytics) |

---

## Sampling Rate

- **After every task commit:** `go test ./internal/service/analytics/... -count=1` (≤ 5s for in-memory SQLite)
- **After every plan wave:** `go test ./... -count=1` + `bash scripts/check_layering.sh` + `bash scripts/check_no_net_http.sh` + `make cross-build-linux`
- **Before `/gsd:verify-work`:** Full suite green + `make verify` exits 0 + cross-build produces `bin/server-linux-amd64` + manual UI walkthrough confirms 4 charts render
- **Max feedback latency:** 30 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 07-01-01 | 01 | 1 | ANLY-01 | T-07-01 / — | N/A | unit (service) | `go test ./internal/service/analytics/... -run TestPareto -count=1` | ❌ Wave 0 | ⬜ pending |
| 07-01-02 | 01 | 1 | ANLY-02 | T-07-02 / — | N/A | unit (service) | `go test ./internal/service/analytics/... -run TestNGTrend -count=1` | ❌ Wave 0 | ⬜ pending |
| 07-01-03 | 01 | 1 | ANLY-03 | T-07-03 / — | N/A | unit (service) | `go test ./internal/service/analytics/... -run TestFiveMOneE -count=1` | ❌ Wave 0 | ⬜ pending |
| 07-01-04 | 01 | 1 | ANLY-04 | T-07-04 / — | N/A | unit (service) | `go test ./internal/service/analytics/... -run TestStage -count=1` | ❌ Wave 0 | ⬜ pending |
| 07-01-05 | 01 | 1 | ANLY-05 | T-07-05 / — | N/A | unit (service) | `go test ./internal/service/analytics/... -run TestSearchLibrary -count=1` | ❌ Wave 0 | ⬜ pending |
| 07-02-01 | 02 | 2 | ENG-01 | T-07-06 / — | N/A | static (bash) | `bash scripts/check_no_net_http.sh` | ❌ Wave 0 (script new) | ⬜ pending |
| 07-02-02 | 02 | 2 | ENG-02 | T-07-07 / — | N/A | unit (service) | `go test ./internal/service/analytics/... -count=1` | ❌ Wave 0 | ⬜ pending |
| 07-03-01 | 03 | 3 | ENG-03 | T-07-08 / — | N/A | CI (Makefile) | `make build` | ❌ Wave 0 (Makefile edit) | ⬜ pending |
| 07-04-01 | 04 | 4 | ENG-04 | T-07-09 / — | N/A | manual review | (read README.md) | ❌ Wave 0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/service/analytics/pareto.go` + `pareto_test.go` — covers ANLY-01 (D-12 test cases #1-3)
- [ ] `internal/service/analytics/trend.go` + `trend_test.go` — covers ANLY-02 (D-12 test case #4)
- [ ] `internal/service/analytics/five_m_one_e.go` + `five_m_one_e_test.go` — covers ANLY-03 (D-12 "is_root filter")
- [ ] `internal/service/analytics/stage.go` + `stage_test.go` — covers ANLY-04
- [ ] `internal/service/analytics/library.go` + `library_test.go` — covers ANLY-05 (D-12 "LIKE RootCausesJSON" + "BatchID filter")
- [ ] `internal/service/analytics/errors.go` — sentinel + Code constants (start at 10070 per RESEARCH.md)
- [ ] `internal/service/analytics/service.go` — `Service` struct + `AnalyticsFilter` + `parseTimeRange`
- [ ] `internal/handler/analytics.go` — 5 handlers (pareto/trend/five_m_one_e/stage/library)
- [ ] `internal/handler/router.go` (MODIFY) — append `/api/v1/analytics/*` + `/api/v1/library/*`
- [ ] `internal/handler/api.go` (MODIFY) — append `Analytics *analytics.Service`
- [ ] `cmd/server/main.go` (MODIFY) — append analyticsSvc init
- [ ] `internal/model/rbac.go` (MODIFY) — append `PermAnalyticsRead` + `PermLibraryRead`
- [ ] `internal/service/errors.go` (MODIFY) — append CodeAnalytics* sentinels (start at 10070)
- [ ] `internal/db/seed.go` (MODIFY) — append NCR#3 closed spec + seedProblemLibraryForNcr3
- [ ] `scripts/check_no_net_http.sh` — NEW mirror of `check_layering.sh`
- [ ] `Makefile` (MODIFY) — D-09/D-10 refactor
- [ ] `README.md` (MODIFY) — append D-11 sections
- [ ] `web/src/api/analytics.ts` — typed wrappers
- [ ] `web/src/types/analytics.ts` — DTO types
- [ ] `web/src/stores/analytics.ts` — Pinia setup
- [ ] `web/src/views/AnalyticsView.vue` — page entry
- [ ] `web/src/components/analytics/{AnalyticsFilterBar,ParetoChart,TrendChart,FiveMOneEChart,StageChart,LibrarySearch}.vue` — 6 components
- [ ] `web/src/router/index.ts` (MODIFY) — append `/analytics` route
- [ ] `web/src/views/LayoutView.vue` (MODIFY) — append nav item
- [ ] `web/src/views/NcrListView.vue` (MODIFY) — append `from=analytics` banner
- [ ] `web/src/styles/_echarts-theme.ts` (MODIFY) — append `registerParchmentTheme()` Bar/Line/Pie imports

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| README documents architecture + 9 locked decisions + Phase 6 status | ENG-04 | Content review is qualitative | Open README.md; verify §架构图 (mermaid renders), §已锁决策 (9 anchors present), §Phase 6 状态 (explicit "本期未交付" statement) |
| Pareto bar click drills to /ncrs with `from=analytics` banner | ANLY-01 (UX path) | Cross-page navigation visual check | In browser at `/analytics`, click top Pareto bar; verify URL becomes `/ncrs?defect=X&from=analytics` and banner shows "来源：质量仪表盘" with "← 返回仪表盘" link |
| 4 charts render in 2×2 grid | ANLY-01..04 (visual layout) | ECharts DOM rendering needs eyes | Load `/analytics`; verify Pareto top-left, Trend top-right, 5M1E bottom-left, Stage bottom-right; chart fills container not zero-size |
| Library LIKE false-positive documented | ANLY-05 (scope limitation) | Read README §Scope limitations | grep README for "LIKE substring" or "FTS5" disclaimer |

*If none: skip — but ENG-04 + ANLY-01 UX path are critical for the "demo demo" use case.*

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending