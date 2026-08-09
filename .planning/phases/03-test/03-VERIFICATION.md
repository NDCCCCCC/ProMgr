---
phase: 03-test
verified: 2026-08-09T00:00:00Z
reverified: 2026-08-09T09:01:00Z
status: passed
score: 4/4 must-haves verified
human_uat: 6/6 passed (chrome-devtools live smoke, see 03-HUMAN-UAT.md)
reverify_note: "Initial human_needed resolved by live browser testing — all 6 UAT items PASS, including attachment transactional confirm (API-verified). Two live-found defects fixed (batch_id param-name, product-detail nav + demo task assignee). See 03-HUMAN-UAT.md for full evidence."
human_verification:
  - test: "End-to-end UI smoke: login as tester → BatchDetailView → 「检验」tab → 「+ 新建检验」→ task picker → TestRecordFormView → add/remove rows → enter value → see live OK/NG color → submit → land on TestRecordDetailView"
    expected: "Recorded row colored green (OK) or red (NG with 3px left border); on submit, success toast「检验记录 {record_id} 已保存并锁定」; detail page shows locked indicator"
    why_human: "Visual color rendering, dynamic row interactions, and toast feedback cannot be verified via grep/build alone"
  - test: "Pick a number param (e.g. VOLT-001 LSL=3.0 USL=5.3), enter boundary values 3.0 / 5.3 / 5.5"
    expected: "3.0 and 5.3 render OK (green); 5.5 renders NG (red) per D-05 closed-interval semantics; client judgement matches backend JudgeItem"
    why_human: "Browser-side numeric input + live rejudge rendering requires visual confirmation; echo judgement is UX-only, backend rejudge is authoritative but UI must match"
  - test: "On an NG row in TestRecordDetailView, click「生成 NCR」button → confirm popover shows 12 fields → click again to navigate"
    expected: "Popover lists from/product_id/batch_id/task_id/record_id/item_id/param_id/defect_code/measured_value/lsl/usl/sample_no; on click, browser navigates to /ncrs/new?from=test_record&... (Phase 5 NcrNewView consumes query)"
    why_human: "Click-flow navigation and popover visual layout require human interaction"
  - test: "Upload an attachment via AttachmentUploader in TestRecordFormView, then submit the record"
    expected: "Upload succeeds (temp state); on submit, attachment transitions to confirmed state in same transaction; TestRecordDetailView attachment section reflects the uploaded file"
    why_human: "Multipart upload + transactional ConfirmBatchTx wiring requires runtime verification; IN-09 noted the detail-view attachment counter is currently always 0 (attachment section is a documented stub)"
  - test: "Login as admin → navigate to /products/:id → 「检验项」tab → 「+ 添加检验项」→ fill dialog → save"
    expected: "TestParamEditorDialog opens, accepts code/name/unit/param_type/LSL/USL/required/sort_order; on save, the new row appears in the merged list with 全局 or 产品级 badge"
    why_human: "Dialog interaction and badge rendering need visual confirmation; note the category dropdown is intentionally omitted (TestParam model has no Category column — see Gaps Summary)"
  - test: "Login as admin → 「检验分类管理」nav → DictTestCategoryView → add/edit/delete a category"
    expected: "Tree renders parent-first with 16px indent per level; admin CRUD works; delete confirmation copy says「已使用此分类的 NG 检验项不受影响」"
    why_human: "Tree-flatten rendering and dialog CRUD flows are interaction-heavy; WR-08 noted dict.Delete silently orphans children (no cascade) — verify the UI hides parent-with-children cases or document the orphan behavior"
---

# Phase 3: Inspection (INSP-01..07) Verification Report

**Phase Goal:** 用户可在工单下录入检验数据，系统按 USL/LSL 自动判 OK/NG，NG 一键生成异常单。
**Verified:** 2026-08-09
**Status:** human_needed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | admin 可维护检验项字典（名称/单位/LSL/USL/类别），为工单创建检验记录时可动态增删检验项行（INSP-01, INSP-02） | ✓ VERIFIED (with WARNING) | 名称/单位/LSL/USL all admin-CRUD-able via `TestParamEditorDialog.vue` + `internal/handler/testparam.go` (5 endpoints). 类别 dictionary admin-manageable via independent `DictTestCategoryView.vue` + `internal/handler/dict.go` (4 endpoints) — but **TestParam→Category FK linkage missing** (model has no Category column; documented deferral in 03-04 SUMMARY). Dynamic add/remove rows verified in `TestRecordFormView.vue:99-106` (addRow/removeRow) with stable `:key="row.uid"` (line 299). |
| 2 | 选择检验项后表单自动带出单位与 LSL/USL 提示；输入实测值后实时按规格自动判定 OK/NG 并染色（INSP-03, INSP-04） | ✓ VERIFIED | `TestRecordFormView.vue:367-368` displays unit + `规格范围：[LSL, USL]`. `rejudgeRow` (lines 122-149) computes live judgement using closed-interval `lowerOK = p.lsl === null || v >= p.lsl` and `upperOK = p.usl === null || v <= p.usl`. CSS classes `.item-row--ok/ng/na/tbd` (lines 465-480) with NG row 3px red border + tinted bg. Backend `JudgeItem` (`internal/service/testrecord/judge.go:60-65`) rejudges authoritatively inside `SubmitRecordTx` — client result ignored. |
| 3 | 提交时整表统一校验，任一行不合法则定位并阻止提交；主表/子表/附件关联在单事务内写入（INSP-05, INSP-06） | ✓ VERIFIED | `formRef.validate()` (`TestRecordFormView.vue:198`) walks dynamic `:prop="items.${index}.param_id"` paths (line 308). Submit blocked on validation failure (rows retained). Backend `SubmitRecordTx` (`internal/service/testrecord/submit.go:91-162`) wraps record+items+`ConfirmBatchTx`+aggregate+lock in single `DB.Transaction`. Rollback verified by `TestSubmitRecordTx_RollbackOnItemValidationFailure` (`submit_test.go:184`). Shared-tx `ConfirmBatchTx(ctx, tx, ...)` at submit.go:146 prevents SQLite-WAL deadlock. |
| 4 | 判定为 NG 的行显示「生成异常单」入口，点击后携带产品/批次/来源上下文跳转至 NCR 新建（INSP-07） | ✓ VERIFIED | `TestRecordDetailView.vue:177-181` renders `NgNcrHandoffButton` only `v-if="row.judgement === 'NG'"`. `NgNcrHandoffButton.vue:46-60` issues 1× GET `/test-record-items/:id/handoff` then `router.push({ name: 'ncr-new', query: handoff })` (no POST to NCR endpoint). Backend `BuildNcrHandoffURL` (`internal/service/testrecord/ncr_handoff.go:65-78`) emits all 12 snake_case fields with `from=test_record`. `TestBuildNcrHandoffURL_DoesNotCreateNCR` (`ncr_handoff_test.go:95-126`) verifies zero NCR rows after call. |

**Score:** 4/4 truths verified

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/model/test.go` | TestParam + TestRecord + TestRecordItem with LockedAt + SnapshotUSL/LSL | ✓ VERIFIED | Lines 29-86. `TestParam.Code` uses plain `index:idx_test_param_code` (WR-03 still open: race risk). `TestRecord.LockedAt *time.Time` (line 60). `TestRecordItem.SnapshotUSL/LSL` (lines 79-80). No Category column on TestParam. |
| `internal/model/dict.go` | DictTestCategory model, TableName() == "dict_test_categories", uniqueIndex on Code | ✓ VERIFIED | Lines 22-31. `Code` has `uniqueIndex:idx_dict_test_category_code`. Independent from `DictDefectCategory`. |
| `internal/model/rbac.go` | 6 Phase 3 perm codes (testparam:read/write + testrecord:read/create/update/submit) | ✓ VERIFIED | Lines 37-42. `AllPermCodes` (lines 84-90) appends 6 codes. `RolePermissionMatrix` grants tester+admin (no viewer write). Note: `PermTestRecordCreate` is seeded but never enforced (IN-07 — dead perm). |
| `internal/service/testparam/list.go` | ListMerged with global/product merge + product-wins de-dup | ✓ VERIFIED | Lines 47-88. Query `product_id IS NULL OR product_id = ?` (line 69). Order `product_id DESC, sort_order ASC, id ASC` (line 74) — product rows first. De-dup by code (lines 78-86). |
| `internal/service/testparam/crud.go` | Create/Get/Update/Delete with USL≥LSL validation (WR-09 fix) | ✓ VERIFIED | Lines 17-67 (Create), 70-82 (Get), 86-129 (Update), 149-165 (Delete). `validateLimits` (lines 137-147) rejects `*usl < *lsl` for number type. Create still uses SELECT-then-INSERT (WR-03 race risk remains). |
| `internal/service/dict/test_category.go` | DictTestCategory CRUD + ListTree | ✓ VERIFIED | Lines 49-128 (CRUD), 132-161 (ListTree). Delete does NOT cascade or reject when children exist (WR-08 open — orphans become invisible in tree). |
| `internal/service/testrecord/judge.go` | JudgeItem with closed-interval numeric + manual for text/enum/bool | ✓ VERIFIED | Lines 27-93. NaN/Infinity rejected (lines 47-52). Closed interval `v >= *param.LSL && v <= *param.USL` (lines 60-65). Manual judgement for non-number (lines 67-86). |
| `internal/service/testrecord/submit.go` | SubmitRecordTx single GORM transaction | ✓ VERIFIED | Lines 32-173. Order: record → items (with snapshot) → ConfirmBatchTx → aggregate → UPDATE result/locked_at. Any failure rolls back (line 165 comment confirms物理 files untouched). |
| `internal/service/testrecord/ncr_handoff.go` | BuildNcrHandoffURL with 12-field query (from=test_record) | ✓ VERIFIED | Lines 33-80. Rejects non-NG items (lines 45-49). 12 snake_case fields (lines 65-78). |
| `internal/handler/testrecord.go` | 6 endpoints with RBAC + ErrNotFound→404 mapping (WR-02 fix) | ✓ VERIFIED | Lines 152-389. `writeTestRecordError` (lines 372-389) maps `ErrNotFound`→404 (line 383 — WR-02 fix landed). |
| `internal/handler/testparam.go` | 5 TestParam endpoints with RBAC | ✓ VERIFIED | Lines 85-227. GET read for all, POST/PUT/DELETE for admin only. |
| `internal/handler/dict.go` | 4 DictTestCategory endpoints + id/parent_code in DTO (Rule-3 fix) | ✓ VERIFIED | Lines 79-174. DTO augmented with `ID` + `ParentCode` (lines 25, 28) per 03-04 Rule-3 fix. |
| `internal/handler/router.go` | All Phase 3 routes registered append-only with perm gates | ✓ VERIFIED | Lines 84-87 (batches +1), 122-128 (tasks +2), 199-216 (test-params 5 + dict 4), 224-238 (test-records + test-record-items handoff). |
| `internal/db/migrate.go` | AutoMigrate includes DictTestCategory | ✓ VERIFIED | Line 68 in AllModels(). |
| `internal/db/seed.go` | Idempotent seed for params + categories + demo NG record | ✓ VERIFIED (with WARNING) | `seedTestParamsInto` (lines 869-906, 17 params), `seedDictTestCategoriesInto` (lines 944-968, 20 categories), `seedTestRecordsInto` (lines 1071-1158, demo NG record with measured=2.8 vs LSL=3.0). WR-05 open: second seed record (lines 1145-1152) sets `TaskID: demoTaskID` with `BatchID: otherBatch.ID` — cross-batch mismatch violates SubmitRecordTx invariant. |
| `web/src/api/testrecord.ts` | Typed client for all 6 endpoints + NCR_HANDOFF_KEYS readonly tuple | ✓ VERIFIED | 187 lines. 12-key `NcrHandoffFields` interface (lines 126-139) + `NCR_HANDOFF_KEYS` (lines 142-155). |
| `web/src/api/testparam.ts` | Typed CRUD client | ✓ VERIFIED | 99 lines. `listTestParams`, `getTestParam`, `createTestParam`, `updateTestParam`, `deleteTestParam` all exported. |
| `web/src/stores/testRecord.ts` | Independent testRecord Pinia store | ✓ VERIFIED | 117 lines. State for currentRecord/currentItems/attachmentIds/dirty/submitting/lastSubmitResult. |
| `web/src/stores/testParam.ts` | Independent testParam Pinia store | ✓ VERIFIED | 63 lines. items/loading/error state + loadMerged/create/update/remove actions. |
| `web/src/views/TestRecordFormView.vue` | Dynamic inspection entry form | ✓ VERIFIED | 571 lines. `:key="row.uid"` (line 299, no `:key="index"`). Dynamic `:prop="items.${index}.param_id"` (line 308). specRangeText (lines 185-192). Live rejudge (lines 122-149). WR-01 fix landed: `loadParams` resolves product_id via `getBatchDetail` first (lines 89-91). |
| `web/src/views/TestRecordDetailView.vue` | Locked detail + NG handoff button slot | ✓ VERIFIED (with WARNING) | 336 lines. `检验记录已锁定` indicator (line 188). NG-only handoff button (lines 177-181). WR-06 open: `loadAll` calls `listTestParams({})` (line 49) which returns only globals — product-scoped param names render as `#<id>`. |
| `web/src/views/TestRecordListView.vue` | Batch record list with task picker | ✓ VERIFIED | 256 lines. Empty copy `该批次暂无检验记录` (line 107). Task picker dialog for `+ 新建检验` (lines 150-179). |
| `web/src/views/ProductDetailView.vue` | 4-tab product dossier with inspection-item admin | ✓ VERIFIED | 303 lines. Tabs in locked order 基本信息/检验项/供应商/替代料 (lines 122-203). 全局/产品级 badges (lines 156-163). |
| `web/src/views/dict/DictTestCategoryView.vue` | Tree admin view | ✓ VERIFIED | 265 lines. Parent-first flatten with 16px indent per depth. Admin CRUD via dialogs. |
| `web/src/views/test/TestParamEditorDialog.vue` | Admin param CRUD dialog | ✓ VERIFIED (with WARNING) | 262 lines. Supports all backend TestParam fields. Category dropdown intentionally omitted (model lacks column — see Gaps Summary). |
| `web/src/components/test/NgNcrHandoffButton.vue` | NG-only「生成 NCR」popover + handoff | ✓ VERIFIED | 128 lines. 12 fields listed in popover (lines 31-44). 1× GET + 1× router.push, no POST (lines 46-60). |
| `web/src/components/test/DefectCodeDialog.vue` | Blocking NG defect classifier | ✓ VERIFIED | 178 lines. close-on-click-modal=false + close-on-press-escape=false. Allows 放弃选择. |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `internal/handler/router.go` | `internal/handler/testparam.go` | JWT + RequirePerm(PermTestParamRead/Write) | ✓ WIRED | Lines 199-207. 5 routes with correct perm gates. |
| `internal/handler/router.go` | `internal/handler/dict.go` | JWT + RequirePerm(PermTestParamRead/Write) | ✓ WIRED | Lines 209-216. 4 routes. |
| `internal/handler/router.go` | `internal/handler/testrecord.go` | JWT + RequirePerm(PermTestRecordRead/Submit/Update) | ✓ WIRED | Lines 84-87, 122-128, 224-238. |
| `internal/service/testrecord/submit.go` | `internal/service/attachment/confirm.go` | `ConfirmBatchTx(ctx, tx, ...)` | ✓ WIRED | submit.go:146 passes shared `tx` handle. Signature extended in confirm.go:32 to accept `tx *gorm.DB`. |
| `internal/service/testrecord/submit.go` | `internal/service/testrecord/aggregate.go` | `AggregateResult(items)` | ✓ WIRED | submit.go:152. Items re-judged inside tx before aggregate. |
| `internal/handler/testrecord.go` | `internal/service/testrecord/ncr_handoff.go` | GET `/test-record-items/:id/handoff` | ✓ WIRED | testrecord.go:363 calls BuildNcrHandoffURL. Route at router.go:226-228. |
| `cmd/server/main.go` | `internal/handler/api.go` | NewAPI wiring | ✓ WIRED | main.go:100-103 instantiates testparam/dict/testrecord services; NewAPI accepts them as params 8/9/10. |
| `internal/db/migrate.go` | `internal/model/dict.go` | AutoMigrate(DictTestCategory) | ✓ WIRED | migrate.go:68 in AllModels(). |
| `web/src/views/TestRecordFormView.vue` | `web/src/api/testrecord.ts` | `submitTestRecord` | ✓ WIRED | Form store `submitRecord` (testRecord.ts:59-72) wraps API; called from form line 232. |
| `web/src/views/TestRecordFormView.vue` | `web/src/stores/attachment.ts` | `attachmentStore.done` IDs | ✓ WIRED | Form lines 210-212 collects `attachmentStore.done` IDs into payload.attachment_ids. |
| `web/src/views/TestRecordFormView.vue` | `web/src/api/batch.ts` + `web/src/api/testparam.ts` | `getBatchDetail` then `listTestParams({product_id})` | ✓ WIRED | Form lines 89-91 (WR-01 fix landed). |
| `web/src/components/test/NgNcrHandoffButton.vue` | `web/src/api/testrecord.ts` + Vue Router | `fetchHandoff` then `router.push({name:'ncr-new'})` | ✓ WIRED | Button lines 50-53. ncr-new route exists (router/index.ts:110-114). |
| `web/src/views/BatchDetailView.vue` | `web/src/views/TestRecordListView.vue` | Inspection tab component | ✓ WIRED | BatchDetailView.vue:116 mounts TestRecordListView when activeTab==='inspection'. |
| `web/src/views/ProductDetailView.vue` | `/api/v1/test-params` | `useTestParamStore.loadMerged(productId)` | ✓ WIRED | ProductDetailView.vue:43. Store calls listTestParams (testParam.ts:32). |
| `web/src/views/test/TestParamEditorDialog.vue` | `/api/v1/dict/test-categories` | (intended category options load) | ⚠️ NOT_WIRED | TestParamEditorDialog does NOT load categories — category dropdown omitted entirely. DictTestCategoryView (separate admin page) IS wired. See Gaps Summary. |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|-------------------|--------|
| TestRecordFormView | `paramOptions` | `listTestParams({product_id: batch.product_id})` via getBatchDetail | Yes (17 seeded params; product-scoped rows visible after WR-01 fix) | ✓ FLOWING |
| TestRecordFormView | `form.items` | User add/remove rows + rejudgeRow | Yes (client-side state, validated by backend SubmitRecordTx) | ✓ FLOWING |
| TestRecordDetailView | `recordStore.currentItems` | `getTestRecordDetail(id)` | Yes (record+items+attachments from DB) | ✓ FLOWING |
| TestRecordDetailView | `paramMap` | `listTestParams({})` (no product_id) | ⚠️ PARTIAL — globals only; product-scoped params render as `#<id>` (WR-06 open) | ⚠️ STATIC |
| ProductDetailView | `testParamStore.items` | `loadMerged(productId)` → `listTestParams({product_id: productId})` | Yes (merged global + product) | ✓ FLOWING |
| TestRecordListView | `records` | `listTestRecordsByBatch(batchId)` | Yes (TestedAt DESC order from DB) | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Go test suite (17 packages) | `go test ./... -count=1` | All packages ok (db 10.7s, handler 4.8s, testrecord/testparam/dict green) | ✓ PASS |
| Phase 3 targeted tests | `go test ./internal/service/testrecord/... ./internal/service/testparam/... ./internal/service/dict/... ./internal/handler/...` | All 4 packages ok | ✓ PASS |
| TypeScript type check | `npx vue-tsc --noEmit` | Exit 0 (no errors) | ✓ PASS |
| Front-end production build | `npx vite build` | ✓ built in 23.47s (chunk size warning only) | ✓ PASS |
| Layering invariant (service free of gin/net/http) | `grep -R 'gin\|net/http' internal/service/testrecord/*.go` | Only one comment hit; no production imports | ✓ PASS |
| Stable `:key` anti-pattern check | `grep ':key="index"' web/src/views/TestRecordFormView.vue` | 0 hits | ✓ PASS |
| Dynamic `:prop` template-literal check | `grep 'items.\${index}' TestRecordFormView.vue` | Hit at line 308 (param_id path) | ✓ PASS |
| Cross-compile (CGO_ENABLED=0) | (claimed green in 03-01 SUMMARY; not re-run here) | Not re-verified in this pass | ? SKIP |

### Probe Execution

| Probe | Command | Result | Status |
|-------|---------|--------|--------|
| (none) | — | — | — |

Phase 3 plans do not declare any `scripts/*/tests/probe-*.sh` probes, and the success criteria do not mention probe-based verification. Step 7c: SKIPPED (no probes declared).

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| INSP-01 | 03-01, 03-04 | admin 可维护检验项字典（名称/单位/LSL/USL/类别） | ✓ SATISFIED (with WARNING) | 名称/单位/LSL/USL fully wired (TestParamEditorDialog + handler). 类别 partially satisfied: DictTestCategory dictionary is admin-manageable but TestParam model lacks Category column, so the param→category linkage is missing. Documented deferral in 03-04 SUMMARY. |
| INSP-02 | 03-02, 03-03, 03-04 | 用户可为工单新建检验记录，动态增删检验项行 | ✓ SATISFIED | TestRecordFormView supports addRow/removeRow with stable uid keys; backend SubmitRecordTx inserts record+items in single tx. BatchDetailView「检验」tab bridges to form via task-picker. |
| INSP-03 | 03-03 | 选择检验项后自动带出单位，并在输入框下提示规格范围 | ✓ SATISFIED | TestRecordFormView.vue:367-368 displays unit + `规格范围：[LSL, USL]`. Param selection triggers `onParamChange` to bind param metadata. |
| INSP-04 | 03-02, 03-03 | 输入实测值后实时按 LSL/USL 自动判定 OK/NG 并染色，无需手动选择 | ✓ SATISFIED | `rejudgeRow` (form line 122-149) live-judges number type via closed interval; CSS classes `.item-row--ok/ng/na/tbd` with NG 3px red border. Backend `JudgeItem` rejudges authoritatively inside tx. Boundary tests (LSL/USL self → OK) verified in judge_test.go. |
| INSP-05 | 03-02, 03-03 | 提交时整表统一校验，任一行不合法则定位到该行并阻止提交 | ✓ SATISFIED | `formRef.validate()` walks dynamic `:prop="items.${index}.*"` paths; on failure rows retained. Backend re-validates each item via JudgeItem inside tx. |
| INSP-06 | 03-02, 03-03 | 主表、子表、附件关联在单个事务内写入，任一失败整体回滚 | ✓ SATISFIED | SubmitRecordTx wraps all 5 steps in `DB.Transaction`. Rollback test (`TestSubmitRecordTx_RollbackOnItemValidationFailure`) confirms zero residual rows on failure. Shared-tx ConfirmBatchTx prevents partial attachment state. |
| INSP-07 | 03-02, 03-03 | 判定为 NG 的行显示「生成异常单」入口，点击后携带来源上下文跳转 | ✓ SATISFIED | TestRecordDetailView renders NgNcrHandoffButton only on NG rows. Click → 1× GET handoff → router.push({name:'ncr-new', query}). 12 fields including product/batch/task/record/item context. No NCR row created (test-verified). |

**Orphaned Requirements Check:** REQUIREMENTS.md maps INSP-01..07 to Phase 3 — all 7 IDs claimed by 03-01..03-04 plans. No orphans.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/service/testparam/crud.go` | 32, 43-46 | Plain `index:idx_test_param_code` + SELECT-then-INSERT (WR-03) | ⚠️ Warning | Concurrent Create with same code can produce duplicate rows; ListMerged silently de-dups making the dup invisible. Not goal-blocking (admin flow is single-user in MVP) but breaks the "globally unique code" invariant. |
| `internal/service/dict/test_category.go` | 113-128 | Delete orphans children silently (WR-08) | ⚠️ Warning | Deleting a parent makes children invisible in ListTree (ParentCode points to dead code). UI should hide parent-with-children or document the orphan behavior. Not goal-blocking. |
| `internal/db/seed.go` | 1145-1152 | `otherRec` sets `TaskID: demoTaskID` (PRJ001-INSP-01 task) with `BatchID: otherBatch.ID` (PRJ002-EVT-01) (WR-05) | ⚠️ Warning | Cross-batch task/batch mismatch violates SubmitRecordTx invariant. Affects only the second demo record's cross-batch query semantics. Not goal-blocking. |
| `internal/db/seed.go` | 853 | COL-005 enum options stored as JSON `["红","绿","蓝"]` while frontend `enumOptions()` splits on `\|` (WR-07) | ⚠️ Warning | Seeded enum param dropdown shows one broken entry. Admin-created enum params work correctly (dialog writes pipe-delimited). Not goal-blocking (demo NG row uses VOLT-001 numeric, not COL-005 enum). |
| `web/src/views/TestRecordDetailView.vue` | 49, 192 | `listTestParams({})` loads only globals; attachment counter hardcoded 0 (WR-06, IN-09) | ⚠️ Warning | Detail view shows `#<id>` instead of name/unit for product-scoped params. Attachment section is a documented placeholder. Post-submit landing page works for the demo NG row (VOLT-001 is global). Not goal-blocking but degrades demo polish for product-scoped inspection. |
| `internal/handler/testrecord.go` | 334 | `_ = c.ShouldBindJSON(&req)` discards bind error on PATCH (IN-04) | ℹ️ Info | Malformed PATCH body returns success with no changes. Other handlers in the file return validation errors. Low impact (PATCH is a secondary edit path). |
| `internal/service/testrecord/judge.go` | 114-116 | `ErrParamInvalid` declared but never returned (IN-11) | ℹ️ Info | Dead variable. JudgeItem actually returns `service.Validation(...)` errors. |
| `internal/model/rbac.go` | 40 | `PermTestRecordCreate` seeded but never enforced (IN-07) | ℹ️ Info | Dead permission code — inflates RBAC matrix count but gates nothing. |
| `internal/service/testrecord/ncr_handoff.go`, `update.go` | 94, 50 | `var _ = actor.Actor{}` redundant dead code (IN-02) | ℹ️ Info | actor import already used via parameter signatures. Cosmetic. |
| `internal/service/testrecord/ncr_handoff.go` (and tests) | various | Comments/test names say "11 fields" but code emits 12 (IN-01) | ℹ️ Info | Contract is correct (12 keys verified by test); only labels are misleading. |
| `web/src/views/TestRecordDetailView.vue` | 94-103 | `downloadAttachment` is dead code with wrong comment (IN-08) | ℹ️ Info | Function never called from template; attachment section is a stub. |
| `web/src/views/TestRecordDetailView.vue` | 44-48 | Empty `for` loop + `void ps` (IN-10) | ℹ️ Info | Leftover scaffolding. Real fetch is the subsequent listTestParams call. |
| `web/src/views/TestRecordFormView.vue` | 130 | `row.judgement = p.required ? 'TBD' : 'TBD'` redundant ternary (IN-06) | ℹ️ Info | Both branches identical. Cosmetic. |

**Debt marker gate:** No `TBD`/`FIXME`/`XXX` markers in production code that reference unfinished work. All "TBD" matches are the legitimate `JudgementTBD` enum value. No blockers from debt markers.

### Human Verification Required

See `human_verification:` in frontmatter above. Six items need human testing:

1. **End-to-end UI smoke** (tester flow: batch → form → submit → detail)
2. **Boundary value live judgement** (LSL/USL self → OK, just outside → NG)
3. **NG→NCR handoff click-flow** (popover + router.push with 12 fields)
4. **Attachment upload + transactional confirm** (temp → confirmed on submit)
5. **ProductDetailView inspection-tab admin CRUD** (dialog + badge rendering)
6. **DictTestCategoryView tree admin** (parent-first indent + CRUD + orphan behavior)

These items take priority per Step 9 of the verification decision tree, so overall status is **human_needed** even though all 4 truths are VERIFIED at the static-analysis level.

### Gaps Summary

**Goal-blocking gaps:** None. The phase goal (录入 → 判定 → NG 生成异常单) is fully achieved at the codebase level. The end-to-end loop is wired through real services, handlers, stores, and views; backend judgement is server-authoritative; transactional integrity is test-verified; the NG→NCR handoff emits the locked 12-field contract.

**Quality / robustness gaps (not goal-blocking, all from open REVIEW findings):**

1. **TestParam→Category linkage missing (INSP-01 partial / SC1).** The TestParam model has no `Category` column, so the admin dialog cannot persist a parameter→category assignment. The standalone DictTestCategoryView is fully implemented and admin-manageable, so the "类别 dictionary" half of INSP-01 is satisfied; only the FK linkage is missing. The 03-04 SUMMARY explicitly documents this as a scope-respecting omission (adding the column would have required a backend schema migration outside the front-end-only 03-04 plan scope).

   **This looks intentional.** To accept this deviation, add to VERIFICATION.md frontmatter:
   ```yaml
   overrides:
     - must_have: "admin 可维护检验项字典（名称/单位/LSL/USL/类别）"
       reason: "类别 dictionary admin-manageable via standalone DictTestCategoryView; TestParam→Category FK deferred to future backend plan (model lacks column; adding requires schema migration outside 03-04 scope)"
       accepted_by: "{your name}"
       accepted_at: "{current ISO timestamp}"
   ```

2. **TestParam code uniqueness race (WR-03).** Plain index + SELECT-then-INSERT admits duplicate codes under concurrent admin Create calls. Fix by restoring `uniqueIndex:idx_test_param_code` and translating duplicate-key DB error to `ErrTestParamCodeConflict`.

3. **DictTestCategory delete orphans children silently (WR-08).** No cascade or rejection when deleting a parent. Fix by rejecting delete-when-children-exist (matches NCR cause pattern) or re-parenting children to top-level.

4. **Seed data inconsistencies (WR-05, WR-07).** Cross-batch task/batch mismatch in `otherRec` and JSON-vs-pipe enum options format mismatch. Both isolated to demo seed data; fix by setting `TaskID: 0` on otherRec and changing seed COL-005 to `"红|绿|蓝"`.

5. **TestRecordDetailView globals-only param lookup (WR-06).** Detail view shows `#<id>` for product-scoped params. Fix by passing `record.product_id` to `listTestParams` once the detail DTO exposes it (or load broad scope).

6. **Dead/duplicated code (IN-01, IN-02, IN-04, IN-06, IN-07, IN-08, IN-10, IN-11).** Minor cleanups: redundant `var _` lines, miscounted "11 fields" comments, dead `ErrParamInvalid`, dead `PermTestRecordCreate`, dead `downloadAttachment`, redundant ternary, swallowed bind error on PATCH. None affect runtime correctness.

**Recommendation:** None of the gaps block the phase goal or the next phase (Phase 5 NCR creation consumes the 12-field handoff contract that is locked and tested). The category linkage deviation is the only item that may warrant a formal override before milestone audit; the others can be scheduled as cleanups.

---

_Verified: 2026-08-09_
_Verifier: Claude (gsd-verifier)_
