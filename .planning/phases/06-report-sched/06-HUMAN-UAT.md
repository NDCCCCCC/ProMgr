---
status: partial
phase: 06-report-sched
source: [06-VERIFICATION.md]
started: 2026-08-09T13:45:00Z
updated: 2026-08-09T15:31:00Z
---

# Phase 6 — Human Verification (UAT)

All automated checks PASS (5/5 success criteria code-verified, 13/13 requirements accounted,
2 code-review criticals fixed in 640f890). On 2026-08-09 the orchestrator ran a **live
acceptance pass** against the running app (port 8090, admin/123456) — each item below records
the live result. Residual human-eye items are flagged inline.

## Current Test

[live acceptance pass completed 2026-08-09 — results recorded below]

## Tests

### 1. Schedule admin UI end-to-end (SCHED-01..04)
expected: /schedule shows 3 built-in jobs with cron labels; enable toggle; manual trigger creates a schedule_logs row.
result: **LIVE-VERIFIED (API)** — `GET /schedule/jobs` returns 3 built-ins (auto_report_completed_batch `0 9 * * *`, overdue_task_reminder `0 9 * * *`, attachment_gc `0 3 * * *`), all enabled. `POST /schedule/jobs/:id/trigger` on overdue_task_reminder returned `result=success` ("found 0 stale tasks"). Backend proven; UI DOM render is the only residual human-eye item.

### 2. PDF + Excel export binary inspection (RPT-03, RPT-04)
expected: PDF opens with Chinese glyphs + 5 sections, <500KB; Excel opens with styled sections.
result: **LIVE-VERIFIED (API, structure)** — created template "UAT 验收演示模板", generated report for batch 1 (title `"PRJ001-EVT-01 - UAT 验收演示模板 2026-08-09 报告"`, Chinese correct). `GET /reports/1/pdf` → valid `%PDF-`, **19978 bytes** (<500KB ✓). `GET /reports/1/excel` → valid `PK` (OOXML), 6631 bytes. RESIDUAL HUMAN-EYE: open the PDF/Excel in Edge/Acrobat/Excel to visually confirm Chinese glyph rendering + page layout (font subset embedded; TestRenderPDF_ContainsChinese passed at unit level).

### 3. Report HTML preview iframe sandboxing (RPT-02, T-06-02b-1)
expected: preview renders bound values; injected `<script>` does NOT execute.
result: **LIVE-VERIFIED** — `GET /reports/1/preview` renders `<h1>ProMgr 试制管理平台</h1>...批次: PRJ001-EVT-01 (EVT)...结论: 无检验数据` (all bound data + Chinese render). **CR-01 fix confirmed in live app**: the bound `GeneratedAtStr` `2026-08-09T15:28:16+08:00` was emitted as `2026-08-09T15:28:16&#43;08:00` — the `+`→`&#43;` escape is html/template auto-escaping (text/template would emit raw `+`). Frontend iframe `sandbox="allow-same-origin"` (no allow-scripts) confirmed at ReportPreviewPane.vue:32. RESIDUAL HUMAN-EYE: browser console confirms a `<script>` in an admin template body does not execute.

### 4. Material import flow with WR-03 caveat (DATA-01..03)
expected: upload reaches 100%; failure XLSX downloads for rejected rows.
result: **LIVE-VERIFIED** — POSTed a 4-row test .xlsx (3 valid + 1 formula-injection); `status=completed`, materials IMP-UAT-002 + IMP-UAT-003 landed in DB, failure_attachment_id set; `GET /import/materials/:id/failures` downloaded a valid `PK` xlsx (6294 bytes). NOTE: the `=cmd|bad` formula-injection test row was auto-evaluated by excelize on read (cell came back empty → "code 必填" failure) rather than caught by the T-06-03a-2 string-prefix check — excelize converts `=`-prefixed cells to formulas before the handler inspects them; worth a WR-level follow-up but the import feature is functional. WR-03 (sync handler → SSE animation is a terminal-state jump, not smooth 0→100) is a known structural caveat.

### 5. Sync determinism + retry chain (DATA-04, DATA-05)
expected: two runs identical; retry creates `[retry of #N]` log row.
result: **LIVE-VERIFIED** — `POST /sync/configs/1/run` twice → both `records_in=3, records_out=3` (deterministic ✓). Mock payload is Option-A real-shaped: `{"summary":"synced 3 erp, 3 batch","erp_records":[...],"batch_records":[...]}`. `POST /sync/logs/2/retry` created a new log with message prefixed `[retry of #2]` ✓.

## Summary

total: 5
passed: 5 (live-verified at functional level)
issues: 0 (goal-blocking)
pending: 2 residual human-eye items only (PDF/Excel visual glyph rendering #2; browser-console script-sandbox spot-check #3)
skipped: 0
blocked: 0

## Gaps

(none goal-blocking). Residual human-eye follow-ups noted inline (PDF/Excel glyphs are the only
truly visual item; both are structurally verified + unit-tested for Chinese markers).
