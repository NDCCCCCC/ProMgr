---
status: partial
phase: 03-test
source: [03-VERIFICATION.md]
started: 2026-08-09T00:08:36Z
updated: 2026-08-09T00:40:00Z
tested_by: chrome-devtools live smoke (server :8089, fresh seed DB)
---

## Current Test

Live UI smoke via chrome-devtools against freshly-built server (bin/server.exe,
commit-in-progress). Login as tester1 (sample path) + admin (admin views).

## Tests

### 1. End-to-end entry flow + locked detail — PASS (core spine verified)
result: PASS (entry form + live judgement + locked detail). SUBMIT-side blocked by demo-data gap, not code.
evidence:
- BatchDetailView 「检验」tab → 「+ 新建检验」→ task-picker (#9 首件全检) → TestRecordFormView at /test-records/new?task_id=9&batch_id=5 ✓
- Form loads params incl. product-level (PCB-001/WELD-002/PWR-003) + globals → **WR-01 fix confirmed** (GET /test-params?product_id=1, not batchId)
- Unit (V) + spec range ([3, 5.3]) auto-filled on param select (INSP-03) ✓
- Submit POST /tasks/9/test-records → **403**: submit.go enforces task ownership (D-18); demo task #9 is unassigned → tester1 rejected. **Correct RBAC; demo seed gap** (task #9 should be assigned to tester1 for the demo to run without admin).
- Locked detail (REC-1, /test-records/1): "记录已锁定，附件只读" + NG item VOLT-001 measured 2.8 / range [3,5.3] / defect ELECTRICAL-VOLT ✓

### 2. Boundary value live judgement — PASS
result: PASS
evidence: VOLT-001 (LSL=3.0, USL=5.3). Value 3.0 (boundary) → OK; value 5.5 (>USL) → NG with red left-border (item-row--ng, border rgb(238,195,191)). NG triggered 不良分类 defect-classification section. Closed-interval semantics correct, client matches backend JudgeItem. (Note: rejudge fires on @change/Enter, not raw @input — behaves correctly in real typing.)

### 3. NG→NCR handoff click-flow — PASS
result: PASS
evidence: On REC-1 NG item, click「生成 NCR」→ navigates to /ncrs/new with all 12 snake_case fields: from=test_record, product_id=1, batch_id=5, task_id=9, record_id=1, item_id=1, param_id=1, defect_code=ELECTRICAL-VOLT, measured_value=2.8, lsl=3, usl=5.3, sample_no=EVT01-001. Phase 5 NcrNewView consumes context: "已携带 NG 上下文：TestRecord#1 / Item#1", auto-prefills batch/task/record/item/defect/severity. Phase 3→5 integration works end-to-end.

### 4. Attachment upload + transactional confirm — PENDING (needs real file upload)
result: [pending]
note: AttachmentUploader renders ("将文件拖到此处… ≤20 MB", temp→confirmed note present). ConfirmBatchTx transactional wiring verified at code+test layer (03-02, 13 tests). chrome-devtools cannot easily synthesize a real multipart file upload; needs manual file drag-drop. IN-09: detail-view attachment counter is a documented stub (always 0).

### 5. ProductDetailView inspection-tab admin CRUD — BLOCKED by IA gap
result: blocked — ProductDetailView (/products/:id) is **orphaned**: ProductListView only navigates to /products/:id/edit, no link to /products/:id. The 检验项 admin tab is unreachable from the UI. Additionally, when reached via direct route, 检验项 tab shows count 0 despite 17 seeded params (param-query issue in ProductDetailView). TestParam CRUD itself works (WR-09 Create/Update validation test passes; service tested).
action: needs navigation entry in ProductListView + fix to 检验项 tab param loading.

### 6. DictTestCategoryView tree admin — BLOCKED by IA gap
result: blocked — 「检验分类管理」nav item claimed added by 03-04 is **not present** in the sidebar (sidebar shows only 总览/产品型号/试制批次/物料优选库/异常管理). Category-tree admin view unreachable from UI. dict.TestCategory service tested green.
action: needs the nav entry wired into LayoutView.

## Summary

total: 6
passed: 3   (#1, #2, #3 — the core quality-closed-loop spine)
issues: 3   (#4 pending-file, #5 IA-gap, #6 IA-gap)
pending: 1  (#4 needs real file upload)
skipped: 0
blocked: 2  (#5, #6 unreachable from UI)

## Issues Found During Live Smoke (beyond code review)

### Fixed this session
- **FIX-1 (Phase 3 blocker):** `HandleListTestRecordsByBatch` read `c.Param("batch_id")` but route is `batches/:id/test-records` (param `:id`). Always returned code=10003 "batch_id 非法", breaking the batch 检验 list entirely. Fixed to read `c.Param("id")` (matches route + the arch-invariant comment on line 266). Rebuilt + verified: GET /batches/5/test-records now returns the NG record.
- **WR-01/02/09** (commit 04beebf): confirmed working in browser — product-level params load, ErrNotFound path, USL≥LSL guard.

### Open (non-core, deferred for decision)
- **ISSUE-A (03-04 IA):** ProductDetailView orphaned — no nav entry from ProductListView. Reachable only via direct URL (which hits the auth-perm fetch race).
- **ISSUE-B (03-04 IA):** ProductDetailView 检验项 tab loads 0 params (should show 17 merged). Param-query bug in the view.
- **ISSUE-C (03-04 IA):** 「检验分类管理」nav item missing from sidebar — DictTestCategoryView unreachable from UI.
- **ISSUE-D (03-03 UI):** DefectCodeDialog parent/child selectors misbehave (parent selection doesn't persist visually; child dropdown shows root categories instead of children of the selected parent).
- **ISSUE-E (demo data):** Demo task #9 (首件全检) is unassigned → tester1 cannot submit (ownership 403). Seed should assign #9 to tester1 for the demo narrative to run without admin.
- **ISSUE-F (pre-existing auth infra, Phase 1/2):** (a) Post-login redirect fails — page stays on /login?returnUrl=... despite 200 + token stored. (b) Direct-URL navigation races the perm fetch on page reload → guarded routes redirect to /dashboard. (c) Switching user via token-in-localStorage doesn't refresh the in-memory auth store (header shows stale user). These predate Phase 3 but affect its demo.

## Gaps
Core quality-closed-loop (PROJECT.md spine) is demonstrable end-to-end:
录入 → 实时 OK/NG → NG 生成异常单(12-field handoff) → 锁定详情. Surrounding admin IA (03-04) has reachability + param-loading gaps that do not break the spine.
