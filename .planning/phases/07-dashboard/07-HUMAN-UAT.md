---
status: partial
phase: 07-dashboard
source: [07-VERIFICATION.md]
started: 2026-08-09T16:05:00Z
updated: 2026-08-09T16:05:00Z
---

# Phase 7 (Dashboard/Analytics) — Human UAT

Code-level verification is green (5/5 ROADMAP success criteria, 21/21 plan truths, all Critical/Warning review findings fixed & re-verified, `go build`/`go test`/`vue-tsc`/`npm run build` all exit 0). The 6 items below are demo-critical surfaces that cannot be asserted by automation and need human eyes on a running app.

## Current Test

[awaiting human testing]

## Tests

### 1. Visual render of /analytics 2×2 chart grid in a real browser
expected: 4 ECharts canvases visible — Pareto (red/copper bars + copper dashed 80% reference line), NG trend (amber line), 5M1E (6-slice pie), stage (2-bar). CR-02 fix registered GridComponent+MarkLineComponent; CR-01 fix routes analyticsPalette hex values into itemStyle.
result: [pending]

### 2. Click a Pareto bar — drilldown end-to-end
expected: navigates to `/ncrs?defect=<code>&from=analytics`; list shows ONLY NCRs of that defect_code (CR-04 syncDefectFromQuery seeds filters.defect_code before fetchList); info banner shows with [← 返回仪表盘]; clicking it returns to /analytics.
result: [pending]

### 3. Global filter — real /products + /batches data
expected: product dropdown shows ≥1 real product (beyond 全部产品); batch dropdown shows ≥1 real batch; selecting a product narrows batches (cascade); WR-02 fix prevents orphan batch_id race (no empty flicker).
result: [pending]

### 4. Live curl the 6 GET analytics/library endpoints with admin JWT
expected: `GET /api/v1/analytics/{pareto,trend,five-m-one-e,stage}?time_range=30d` + `/api/v1/library/search?kw=虚焊` + `/library/search` (empty kw) all return HTTP 200 + envelope code=0; pareto points include the welding-defect entry driven by NCR#3 seed; library search returns ≥1 entry with PCA summary.
result: [pending]

### 5. Run `make build` (or `make verify`) end-to-end
expected: web-build (npm ci + vite build) → //go:embed → CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build → `bin/server-linux-amd64` (ELF x86-64). `file bin/server-linux-amd64` confirms Linux ELF. `make verify` chains test+layering+check-no-net-http+cross-build-linux all green. (5–10 min SLOW phase-gate.)
result: [pending]

### 6. README mermaid block renders correctly
expected: GitHub/IDE preview shows the architecture flowchart (Browser → Gin → Handler → Service → GORM → SQLite + //go:embed web/dist) as a diagram, not raw markdown.
result: [pending]

## Summary

total: 6
passed: 0
issues: 0
pending: 6
skipped: 0
blocked: 0

## Gaps
