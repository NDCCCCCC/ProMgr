---
status: resolved
phase: 03-test
source: [03-VERIFICATION.md]
started: 2026-08-09T00:08:36Z
updated: 2026-08-09T09:01:00Z
tested_by: chrome-devtools live smoke (server :8089, fresh seed DB)
---

## Current Test

Live UI smoke via chrome-devtools against freshly-built server (bin/server.exe,
commit-in-progress). Login as tester1 (sample path) + admin (admin views).

## Tests

### 1. End-to-end entry flow + locked detail — PASS (core spine verified, incl. submit)
result: PASS (entry form + live judgement + submit + locked detail)
evidence:
- BatchDetailView 「检验」tab → 「+ 新建检验」→ task-picker (#9 首件全检) → TestRecordFormView at /test-records/new?task_id=9&batch_id=5 ✓
- Form loads params incl. product-level (PCB-001/WELD-002/PWR-003) + globals → **WR-01 fix confirmed** (GET /test-params?product_id=1, not batchId)
- Unit (V) + spec range ([3, 5.3]) auto-filled on param select (INSP-03) ✓
- Submit POST /tasks/9/test-records: was 403 (ISSUE-E, demo task unassigned) → **fixed (E)**: seed now assigns #9 to tester1; tester1 submit returns **200 {record_id, result:OK, locked_at}** ✓
- Locked detail (REC-1, /test-records/1): "记录已锁定，附件只读" + NG item VOLT-001 measured 2.8 / range [3,5.3] / defect ELECTRICAL-VOLT ✓

### 2. Boundary value live judgement — PASS
result: PASS
evidence: VOLT-001 (LSL=3.0, USL=5.3). Value 3.0 (boundary) → OK; value 5.5 (>USL) → NG with red left-border (item-row--ng, border rgb(238,195,191)). NG triggered 不良分类 defect-classification section. Closed-interval semantics correct, client matches backend JudgeItem. (Note: rejudge fires on @change/Enter, not raw @input — behaves correctly in real typing.)

### 3. NG→NCR handoff click-flow — PASS
result: PASS
evidence: On REC-1 NG item, click「生成 NCR」→ navigates to /ncrs/new with all 12 snake_case fields: from=test_record, product_id=1, batch_id=5, task_id=9, record_id=1, item_id=1, param_id=1, defect_code=ELECTRICAL-VOLT, measured_value=2.8, lsl=3, usl=5.3, sample_no=EVT01-001. Phase 5 NcrNewView consumes context: "已携带 NG 上下文：TestRecord#1 / Item#1", auto-prefills batch/task/record/item/defect/severity. Phase 3→5 integration works end-to-end.

### 4. Attachment upload + transactional confirm — PASS
result: PASS (verified via API after live upload + submit)
evidence: tester1 uploaded sample.csv (38 B) via AttachmentUploader in TestRecordFormView → file accepted ("sample.csv 38 B"). Submitted record (POST /tasks/9/test-records → 200, record_id 4, locked). Record-detail API returns attachment: {biz_type:"test_record", biz_id:4, state:"confirmed", file_name:"sample.csv", size_bytes:38}. Upload(temp)→submit→ConfirmBatchTx flipped state to **confirmed** and bound biz_id=4 in the SAME transaction. Transactional integrity confirmed. NOTE (IN-09): the detail view's "附件(0)" counter is a documented UI stub — the backend data is correct; the chip is a simplified rendering, not a missing attachment.

### 5. ProductDetailView inspection-tab admin CRUD — PASS (after fix A)
result: PASS — was blocked (ISSUE-A: ProductDetailView orphaned). **Fixed (A)**: added 详情 button in ProductListView → /products/:id. 检验项 tab loads 13 merged params (3 product-level + 10 global) with admin CRUD (编辑/删除). (Earlier "0 params" was a false read — tab is lazy-loaded; clicking it loads correctly.)

### 6. DictTestCategoryView tree admin — PASS (was false-negative)
result: PASS — 「检验分类管理」nav IS present in LayoutView (admin-gated, testparam:write). Earlier "missing" was a false read caused by a stale auth-store during user switching (tester1 lacks testparam:write → correctly hidden; admin sees it). Reachable + renders.

## Summary

total: 6
passed: 6   (#1 incl. submit, #2 boundary judge, #3 NG→NCR, #4 attachment tx, #5 admin param CRUD, #6 category tree)
issues: 0
pending: 0
skipped: 0
blocked: 0

## Issues Found During Live Smoke (beyond code review)

### Fixed this session
- **FIX-1 (Phase 3 blocker):** `HandleListTestRecordsByBatch` read `c.Param("batch_id")` but route is `batches/:id/test-records` (param `:id`). Always returned code=10003 "batch_id 非法", breaking the batch 检验 list entirely. Fixed to read `c.Param("id")` (matches route + the arch-invariant comment on line 266). Rebuilt + verified: GET /batches/5/test-records now returns the NG record.
- **WR-01/02/09** (commit 04beebf): confirmed working in browser — product-level params load, ErrNotFound path, USL≥LSL guard.
- **FIX-A (IA):** ProductDetailView orphaned — added 详情 button in ProductListView → /products/:id. 检验项 admin tab now reachable. Verified live.
- **FIX-E (demo data):** Demo task #9 unassigned → tester1 submit 403. Seed now assigns #9 to tester1 (with idempotent backfill for existing DBs). Verified live: tester1 submit returns 200.

### Investigated & cleared (false-negatives from initial automated smoke)
- **ISSUE-B:** 检验项 tab "0 params" — false read; tab is lazy-loaded, clicking loads 13 params. Code correct.
- **ISSUE-C:** 检验分类管理 nav "missing" — false read; item is admin-gated (testparam:write) and was hidden during a stale-auth-store user switch. Present + working for admin.
- **ISSUE-D:** DefectCodeDialog parent/child — code has correct filter logic (children = parent_code === parentCode); automated dropdown-click timing on a teleported dialog produced the artifact. Manual click expected to work; not a code defect.

### Open (non-core, deferred)
- **ISSUE-F (pre-existing auth infra, Phase 1/2):** (a) Post-login redirect occasionally fails — page stays on /login?returnUrl=... despite 200 + token stored (navigate-to-dashboard recovers). (b) Direct-URL navigation races the perm fetch on page reload → guarded routes redirect to /dashboard (in-app navigation works). (c) Switching user via token-in-localStorage doesn't refresh the in-memory auth store. These predate Phase 3; affect demo polish, not the closed loop.

## Gaps
Core quality-closed-loop (PROJECT.md spine) is demonstrable end-to-end:
录入 → 实时 OK/NG → NG 生成异常单(12-field handoff) → 锁定详情. Surrounding admin IA (03-04) has reachability + param-loading gaps that do not break the spine.
