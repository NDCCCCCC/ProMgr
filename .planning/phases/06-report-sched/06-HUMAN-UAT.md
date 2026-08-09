---
status: partial
phase: 06-report-sched
source: [06-VERIFICATION.md]
started: 2026-08-09T13:45:00Z
updated: 2026-08-09T13:45:00Z
---

# Phase 6 — Human Verification (UAT)

All automated checks PASS (5/5 success criteria code-verified, 13/13 requirements accounted,
2 code-review criticals fixed in 640f890). The 5 items below need browser testing — they
verify visual rendering / live UX / sandbox enforcement that unit tests cannot observe.

## Current Test

[awaiting human testing]

## Tests

### 1. Schedule admin UI end-to-end (SCHED-01..04)
expected: /schedule shows 3 built-in jobs (attachment_gc / overdue_task_reminder / auto_report_completed_batch) with cron labels (每天 03:00 / 每天 09:00); enable toggle updates DB; manual trigger button creates a schedule_logs row visible in the drawer.
result: [pending]

### 2. PDF + Excel export binary inspection (RPT-03, RPT-04)
expected: POST /reports/generate then GET /reports/:id/pdf downloads a PDF opening in Edge/Acrobat with Chinese glyphs (测试/审核/批准) + all 5 sections (letterhead/product/table/conclusion/signature), file size <500KB; GET /reports/:id/excel downloads an XLSX opening in Excel/WPS with bold gray header, merged conclusion cell, signature row, Noto Sans SC glyphs.
result: [pending]

### 3. Report HTML preview iframe sandboxing (RPT-02, T-06-02b-1)
expected: As admin, create a template with placeholders {{.CompanyName}}, {{.BatchCode}}, {{range .InspectionItems}}{{.Name}}={{.MeasuredText}}; go to /reports/generate, pick template + a seeded batch, click 生成预览; iframe renders bound values; if template body contains `<script>alert(1)</script>`, browser console shows it did NOT execute (sandbox="allow-same-origin" without allow-scripts holds). [CR-01 fix means html/template also auto-escapes bound data.]
result: [pending]

### 4. Material import flow with WR-03 caveat (DATA-01..03)
expected: Upload a ~1000-row .xlsx; progress bar reaches 100% (NOTE WR-03: POST is synchronous so final state appears on upload completion — smooth 0→100 animation is structurally limited; real-time per-batch events pre-subscribe are dropped); if rows rejected, ImportFailureDownloader shows and downloads an XLSX with 行号/列/原始值/失败原因 columns; closing the tab mid-import releases the SSE channel (no goroutine leak).
result: [pending]

### 5. Sync determinism + retry chain (DATA-04, DATA-05)
expected: On /sync/configs, click Run on erp_mock_inbound twice; both runs produce identical records_in (3-7), records_out (1-3), and summary message (sha256 determinism). On /sync/logs, filter by failed result, click Retry on a failed row; a new log row appears with Message prefixed `[retry of #N]`.
result: [pending]

## Summary

total: 5
passed: 0
issues: 0
pending: 5
skipped: 0
blocked: 0

## Gaps

(none yet — populate if a human test fails)
