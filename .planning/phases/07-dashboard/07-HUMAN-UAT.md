---
status: partial
phase: 07-dashboard
source: [07-VERIFICATION.md]
started: 2026-08-09T16:05:00Z
updated: 2026-08-09T16:30:00Z
---

# Phase 7 (Dashboard/Analytics) — Human UAT

Code-level verification is green (5/5 ROADMAP success criteria, 21/21 plan truths, all Critical/Warning review findings fixed & re-verified, `go build`/`go test`/`vue-tsc`/`npm run build` all exit 0).

**2026-08-09 — UAT performed via chrome-devtools** against a fresh `uat.db` seed on :8090 (admin/123456). Results below. One residual backend bug found and fixed (`dda5b77`).

## Current Test

UAT #1–#5 verified PASS via chrome-devtools + curl + cross-compile. #6 deferred (viewer-dependent).

## Tests

### 1. Visual render of /analytics 2×2 chart grid in a real browser
expected: 4 ECharts canvases — Pareto (red/copper bars + copper 80% reference line), NG trend (amber line), 5M1E (6-slice pie), stage (2-bar).
result: ✅ PASS — 4 canvases rendered with drawn content (programmatic pixel-sample counts 1345/104/615/731, none blank); 4 `_echarts_instance_` attrs. CR-01 (analyticsPalette hex via readToken) + CR-02 (GridComponent+MarkLineComponent registered) fixes verified present.

### 2. Click a Pareto bar — drilldown end-to-end
expected: navigates to `/ncrs?defect=<code>&from=analytics`; list shows ONLY NCRs of that defect_code; banner + return button.
result: ✅ PASS (after fix `dda5b77`) — click welding-defect bar → `/ncrs?defect=welding-defect&from=analytics` → banner "来源：质量仪表盘 / 筛选：不良分类 = welding-defect" + [← 返回仪表盘] + defect_code input seeded → list **Total 1** (only NCR-003). Was Total 3 before fix.
**Residual bug found & fixed**: `HandleListNcrs` read `c.Query("defect")` but frontend sends `defect_code` → filter silently dropped. Fixed to read `defect_code` (defect back-compat fallback). The CR-04 frontend fix (syncDefectFromQuery) was correct all along; the backend param-name mismatch was the real defect.

### 3. Global filter — real /products + /batches data
expected: product/batch dropdowns show real seeded data.
result: ✅ PASS — product dropdown: PRJ001/002/003 (3 real) + 全部产品; batch dropdown: 5 real batches (PRJ001-EVT-01, PRJ002-EVT-01, PRJ003-EVT-01, PRJ001-DVT-01, PRJ001-INSP-01) + 全部批次. /products + /batches endpoints 200.

### 4. Live curl the 6 GET analytics/library endpoints with admin JWT
expected: all return HTTP 200 + envelope code=0; pareto includes welding-defect; library returns ≥1 entry.
result: ✅ PASS — /analytics/pareto=3 (DIMENSION-OOT/ELECTRICAL-VOLT/welding-defect), /analytics/trend=1, /analytics/five-m-one-e=6, /analytics/stage=2, /library/search (empty kw)=1. All envelope code=0.

### 5. Run `make build` end-to-end → Linux ELF
expected: cross-compile produces bin/server-linux-amd64 (ELF x86-64).
result: ✅ PASS (cross-compile tier) — `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` → `ELF 64-bit LSB executable, x86-64, statically linked` (59.7 MB). (Full `make build` incl. web-build + tidy not run to avoid touching shared go.mod; cross-compile binary verified. Full pipeline validated structurally via `make -n`.)

### 6. README mermaid block renders correctly
expected: GitHub/IDE preview shows the architecture flowchart as a diagram.
result: deferred — viewer-dependent (mermaid block is present in README.md; renders in GitHub/IDE mermaid viewers, not asserted here).

## Summary

total: 6
passed: 5
issues: 0 (1 residual bug found during #2, fixed in `dda5b77`, re-verified)
pending: 1 (#6 — viewer-dependent, not blocking)
skipped: 0
blocked: 0

## Gaps

None blocking. The one functional issue surfaced by UAT (#2 drilldown filter) was a pre-existing Phase 5 backend param-name mismatch, fixed and re-verified.
