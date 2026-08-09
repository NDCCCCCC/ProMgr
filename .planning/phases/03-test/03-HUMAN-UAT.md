---
status: partial
phase: 03-test
source: [03-VERIFICATION.md]
started: 2026-08-09T00:08:36Z
updated: 2026-08-09T00:08:36Z
---

## Current Test

[awaiting human testing]

## Tests

### 1. End-to-end UI smoke (tester flow)
expected: login as tester → BatchDetailView → 「检验」tab → 「+ 新建检验」→ task picker → TestRecordFormView → add/remove rows → enter value → see live OK/NG color → submit → land on TestRecordDetailView. Recorded row colored green (OK) or red (NG with 3px left border); on submit, success toast「检验记录 {record_id} 已保存并锁定」; detail page shows locked indicator.
result: [pending]

### 2. Boundary value live judgement
expected: Pick a number param (e.g. VOLT-001 LSL=3.0 USL=5.3), enter boundary values 3.0 / 5.3 / 5.5. 3.0 and 5.3 render OK (green); 5.5 renders NG (red) per D-05 closed-interval semantics; client judgement matches backend JudgeItem.
result: [pending]

### 3. NG→NCR handoff click-flow
expected: On an NG row in TestRecordDetailView, click「生成 NCR」→ confirm popover shows 12 fields → click again to navigate to /ncrs/new?from=test_record&... (Phase 5 NcrNewView consumes query).
result: [pending]

### 4. Attachment upload + transactional confirm
expected: Upload an attachment via AttachmentUploader in TestRecordFormView, then submit the record. Upload succeeds (temp state); on submit, attachment transitions to confirmed state in same transaction; detail reflects the file. NOTE: IN-09 — detail-view attachment counter is currently always 0 (section is a documented stub).
result: [pending]

### 5. ProductDetailView inspection-tab admin CRUD
expected: Login as admin → /products/:id → 「检验项」tab → 「+ 添加检验项」→ fill TestParamEditorDialog → save. New row appears in merged list with 全局/产品级 badge. NOTE: category dropdown intentionally omitted (TestParam model has no Category column — see Gaps Summary in 03-VERIFICATION.md).
result: [pending]

### 6. DictTestCategoryView tree admin
expected: Login as admin → 「检验分类管理」nav → add/edit/delete a category. Tree renders parent-first with 16px indent per level. NOTE: WR-08 — dict.Delete silently orphans children (no cascade); verify the UI hides parent-with-children cases or document the orphan behavior.
result: [pending]

## Summary

total: 6
passed: 0
issues: 0
pending: 6
skipped: 0
blocked: 0

## Gaps
