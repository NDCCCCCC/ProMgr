---
phase: 03-test
plan: 04
type: execute
subsystem: inspection-information-architecture
tags: [INSP-01, INSP-02, INSP-03, vue3, element-plus, no-new-deps, product-detail, dict-tree, batch-inspection-tab]
dependency_graph:
  requires: [03-03]
  provides: [INSP-01.dict-admin-ui, INSP-02.batch-record-list-ui, INSP-03.product-dossier-ui, product-detail-4tab, dict-test-categories-admin-tree]
  affects: [Phase 5 NCR (consumes NG→NCR handoff already wired in 03-03)]
tech_stack:
  added: []
  patterns: [append-only router, independent Pinia store (D-19), tree-flatten for parent-first indent, ANSI scope badges (全局/产品级), EP CSS-var overrides append-only, task-picker dialog reusing getBoard]
key_files:
  created:
    - web/src/stores/testParam.ts
    - web/src/views/TestRecordListView.vue
    - web/src/views/ProductDetailView.vue
    - web/src/views/test/TestParamEditorDialog.vue
    - web/src/views/dict/DictTestCategoryView.vue
    - web/src/views/dict/DictTestCategoryEditDialog.vue
  modified:
    - web/src/api/testparam.ts
    - web/src/api/dict.ts
    - web/src/views/BatchDetailView.vue
    - web/src/views/LayoutView.vue
    - web/src/router/index.ts
    - web/src/styles/_tokens.css
    - internal/handler/dict.go
decisions:
  - "Independent useTestParamStore (D-19) for ProductDetail 检验项 tab — does NOT share testRecord/board/material store; CRUD after write auto loadMerged() to refresh"
  - "New-record flow uses a task-picker dialog: BatchDetailView「检验」tab only knows batch_id, but TestRecordFormView (03-03) requires task_id+batch_id in route query. Reuses getBoard(batchId) to flatten column tasks → user picks → router.push test-record-new with both IDs. Avoids restructuring the 03-03 form."
  - "dictTestCategoryNodeDTO augmented with id + parent_code (Rule-3 backend fix in internal/handler/dict.go) — admin PUT/DELETE /dict/test-categories/:id require a row id; the 03-01 DTO omitted it. Append-only struct change, no key renames, no migration."
  - "GET /dict/test-categories returns data as a direct tree array (not {items,total}); listDictTestCategories() typed as ApiEnvelope<DictTestCategoryNode[]> accordingly"
  - "ProductDetailView 供应商/替代料 tabs render intentional empty-state notes — products have no direct supplier/alt relation (those live on materials). Plan explicitly says 'leave empty rather than invent relations'; not a stub, a correct empty-state."
  - "TestParamEditorDialog omits the UI-SPEC §5.6 category dropdown — TestParam model has NO category column (03-01 schema), so the linkage cannot be persisted. Omitting avoids a misleading UI; deferred to a future backend plan that adds the column. The standalone DictTestCategoryView (the actual category tree admin) IS fully implemented."
  - "Scope badge uses Connection icon for 全局 (Globe icon does not exist in @element-plus/icons-vue) + Box for 产品级; both reuse ANSI blue / copper token families, no new color"
  - "Router append-only: 3 new routes (batch-test-records / product-detail / dict-test-categories); products/:id placed after products/:id/edit — Vue Router 4 rank-based matching keeps /edit static segment higher priority"
metrics:
  duration: "~12 min (3 tasks)"
  completed_date: "2026-08-09"
---

# Phase 3 Plan 4: Inspection Information Architecture — Summary

The inspection sub-domain is now fully reachable in the browser: a batch's 检验
tab lists its locked records newest-first with a task-aware "新建检验" entry, a
product's dossier exposes a locked 4-tab IA (基本信息/检验项/供应商/替代料) with
admin CRUD over merged global+product parameters, and the independent inspection
category tree has its own admin page. All seven INSP surfaces are wired to real
typed clients, and the Phase 3 visual contract lands as append-only EP token
overrides consuming the existing ANSI/copper palette.

## Tasks & Commits

| Task | Name | Commit | Files |
| ---- | ---- | ------ | ----- |
| 1 | Typed dict clients, store, dialogs, category tree | 416aba4 | web/src/api/{testparam,dict}.ts, web/src/stores/testParam.ts, web/src/views/test/TestParamEditorDialog.vue, web/src/views/dict/{DictTestCategoryView,DictTestCategoryEditDialog}.vue, internal/handler/dict.go |
| 2 | Product + batch inspection navigation slices | 7b9478f | web/src/views/{ProductDetailView,TestRecordListView,BatchDetailView,LayoutView}.vue, web/src/router/index.ts |
| 3 | Phase 3 visual contract + integrated checks | d63f977 | web/src/styles/_tokens.css, web/src/views/TestRecordFormView.vue |

## Verification

- `npm run build` (= `vue-tsc --noEmit && vite build`) — **PASS** all 3 tasks (24.86s final; 0 TS errors)
- `git diff --check` — clean (no whitespace errors)
- `grep ':key="index"' web/src` — **0 hits** (no anti-pattern index keys)
- `grep 'items.${index}' TestRecordFormView.vue` — 2 hits (template-literal dynamic prop path intact from 03-03)
- `grep ':key="row.uid"' TestRecordFormView.vue` — stable uid key intact
- `_tokens.css` contains `--el-form-item-error-message-color`, `--el-popover-border-radius`, `--el-popover-border-color`, `--el-radio-checked-bg-color` (all 4 required EP overrides present; all consume existing ANSI/copper/hairline tokens, no new color family)
- `web/dist/index.html` — **NOT staged** (build wrote dist for verify only; plan Task 3 explicitly forbids rebuilding web/dist; pre-existing dirty dist left untouched)
- Go backend: `go build ./internal/handler/` — PASS after the Rule-3 DTO change

## Acceptance Check

- **INSP-01 (dict reachability from UI)**: ProductDetailView 检验项 tab lazy-loads merged global+product params (`useTestParamStore.loadMerged`); admin can create/edit/delete via TestParamEditorDialog (`v-perm="'testparam:write'"`); viewer sees read-only rows. The standalone DictTestCategoryView administers the independent category tree (parent-first indent, 启用/禁用 badges, admin CRUD).
- **INSP-02 (single-tx submit reachable)**: BatchDetailView 检验 tab → "+ 新建检验" → task picker → TestRecordFormView (03-03) submits via the single-transaction POST. No new submit path added; the navigation bridge is the task-picker.
- **INSP-03 (form reachable from batch)**: TestRecordListView mounts in the batch inspection tab; "+ 新建检验" + per-row "查看" navigate to form/detail with correct IDs.
- **Batch tab list**: records newest-first (server orders tested_at DESC); columns 记录编号/工单/样品/结果/检验员/时间/操作; skeleton+empty+error states; `该批次暂无检验记录` exact copy.
- **Product 4-tab IA**: locked order 基本信息 / 检验项 / 供应商 / 替代料; 检验项 rows distinguish 全局 (blue, dashed border) vs 产品级 (copper, solid border) by `product_id === null`.
- **Role-aware controls**: create + dictionary-write controls gated by `v-perm` (v-perm removes element, not disabled); viewer sees neither "+ 新建检验" nor "编辑检验项/删除检验项" nor the 检验分类管理 nav item (perm `testparam:write`, admin-only).
- **D-12 historical validity**: delete-confirm copy states "已使用此检验项的检验记录不受影响（仍按快照规格判定）" for both params and categories.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] dictTestCategoryNodeDTO missing id/parent_code for admin edit/delete**
- **Found during:** Task 1 (building DictTestCategoryView edit/delete)
- **Issue:** The 03-01 backend `dictTestCategoryNodeDTO` exposed only `{code,name,sort_order,enabled,children}`. Admin PUT/DELETE `/dict/test-categories/:id` need a numeric id, but the list response carried none — edit/delete buttons had nothing to target.
- **Fix:** Append-only addition of `ID uint json:"id"` and `ParentCode string json:"parent_code"` to `dictTestCategoryNodeDTO` + `toDictTestCategoryDTO` in `internal/handler/dict.go`. No key renames, no migration, no behaviour change for existing consumers (the keys are strictly additive).
- **Files modified:** internal/handler/dict.go
- **Commit:** 416aba4

**2. [Rule 1 - TS] @element-plus/icons-vue has no `Globe` export**
- **Found during:** Task 2 build (`TS2305: Module has no exported member 'Globe'`)
- **Issue:** UI-SPEC §5.4 sketches a `Globe` icon for the 全局 badge, but `@element-plus/icons-vue` does not ship that name.
- **Fix:** Used the existing `Connection` icon for 全局 (kept `Box` for 产品级). Badge still meets §0.3 ≥3 channels (color + icon + text + border).
- **Files modified:** web/src/views/ProductDetailView.vue
- **Commit:** 7b9478f

**3. [Rule 1 - TS] el-table slot row implicitly any → ResultIcons index error**
- **Found during:** Task 2 build (`TS7053`)
- **Issue:** `ResultIcons[row.result]` — el-table `#default="{ row }"` row is implicitly `any`; indexing the typed `Record<Judgement,…>` with `any` triggered noImplicitAny.
- **Fix:** Typed `ResultIcons: Record<Judgement, typeof CircleCheckFilled>` and cast the lookup `row.result as Judgement`.
- **Files modified:** web/src/views/TestRecordListView.vue
- **Commit:** 7b9478f

### Scope-respecting omissions (NOT deviations; pre-existing backend gaps)

**TestParam category field (UI-SPEC §5.6 category dropdown omitted).** The UI-SPEC specifies a "类别" dropdown bound to `dict_test_categories` inside TestParamEditorDialog, but the `TestParam` model (internal/model/test.go) has **no `category` column** and the testparam DTO/create/update requests expose none. Adding the column would be a Rule-4 schema migration outside this frontend-only plan's declared file scope. The dialog therefore ships without the category field (all backend-supported fields are present: scope/code/name/unit/param_type/LSL/USL/options/required/sort_order). The standalone **DictTestCategoryView** (the category tree admin, which IS fully backend-supported) is implemented in full. The TestParam→category linkage is deferred to a future backend plan.

### None — package legitimacy

No `npm install` / `go install` was performed. Plan 03-04 uses only dependencies
already audited in Phase 1/2/4 (Element Plus, Pinia, Vue Router, axios, existing
icons). Zero new packages.

## Known Stubs

| Stub | File | Reason |
|------|------|--------|
| ProductDetailView 供应商/替代料 tabs render `el-empty` notes | web/src/views/ProductDetailView.vue | **Intentional** empty-state per plan ("leave empty rather than invent product relations"). Suppliers/alts live on materials, not products. Not an unwired stub. |
| TestParamEditorDialog has no category dropdown | web/src/views/test/TestParamEditorDialog.vue | TestParam model lacks `category` column (pre-existing backend gap). Deferred to a future backend plan; see Deviations. |
| TestRecordDetailView attachment section is read-only placeholder | web/src/views/TestRecordDetailView.vue | **Pre-existing from 03-03** (D-12 deferral); not introduced by this plan. Full chip-with-preview deferred to a future attachment-on-record plan. |

None of these stubs prevent the plan's goal (inspection IA reachable + admin CRUD
+ batch record list + 4-tab product dossier) from being achieved.

## Threat Flags

None. No new network endpoints, auth paths, file access, or trust-boundary schema
changes were introduced. The `dict.go` DTO change adds fields to an existing
authenticated, admin-gated (`testparam:write`) response — no new surface.

## Notes for Phase Verifier

- The full UI smoke path: ProductListView → product row → (no detail link yet —
  navigate to `/products/:id` directly) → 检验项 tab → + 添加检验项 (admin).
  BatchListView → batch → 检验 tab → + 新建检验 → task picker → form → submit
  → detail → NG row → 生成 NCR (Phase 5 handoff, wired in 03-03).
- ProductListView rows do not yet link to ProductDetailView (Phase 1 list view
  predates the detail route). Adding a "查看" link there is a one-liner for a
  future polish plan; the `/products/:id` route + view are live and reachable by
  URL now.
- The 检验分类管理 nav item only appears for admin (`testparam:write`); login as
  admin to see it. Login as viewer to confirm write controls vanish.

## Files Touched (full inventory)

**Created (6):**
- web/src/stores/testParam.ts — independent Pinia store (D-19), ~60 lines
- web/src/views/TestRecordListView.vue — batch record list + task picker, ~230 lines
- web/src/views/ProductDetailView.vue — 4-tab product dossier, ~250 lines
- web/src/views/test/TestParamEditorDialog.vue — admin param CRUD dialog, ~210 lines
- web/src/views/dict/DictTestCategoryView.vue — category tree admin, ~210 lines
- web/src/views/dict/DictTestCategoryEditDialog.vue — category CRUD dialog, ~150 lines

**Modified (7):**
- web/src/api/testparam.ts — extended list-only to full CRUD (get/create/update/delete)
- web/src/api/dict.ts — appended dict_test_categories tree API (list/create/update/delete); existing defect-categories API unchanged
- web/src/views/BatchDetailView.vue — replaced 检验 tab placeholder with TestRecordListView
- web/src/views/LayoutView.vue — appended 检验分类管理 nav item
- web/src/router/index.ts — appended 3 routes (batch-test-records, product-detail, dict-test-categories)
- web/src/styles/_tokens.css — appended Phase 3 EP token overrides (form-item error, popover, tag, radio)
- internal/handler/dict.go — Rule-3 fix: id + parent_code in dictTestCategoryNodeDTO

Total: 6 created + 7 modified = 13 files, ~1130 LoC added.

## Self-Check: PASSED

- All 6 created files exist on disk (FOUND).
- All 3 task commits exist in git log (416aba4, 7b9478f, d63f977 — FOUND).
- `npm run build` + `git diff --check` clean.
- Dirty-tree hazards (server/server.exe binaries, config.json, web/dist/index.html, 04/05 planning, agent-* gitlinks) NOT staged or modified by this plan.
