---
phase: 03-test
plan: 03
type: execute
subsystem: inspection-record-frontend
tags: [INSP-02, INSP-03, INSP-04, INSP-05, INSP-06, INSP-07, dynamic-form, locked-record, ncr-handoff, vue3, element-plus, no-new-deps]
dependency_graph:
  requires: [03-02]
  provides: [INSP-02..07.frontend, locked-detail-view, ncr-handoff-popover, test-record-routes]
  affects: [Phase 5 NCR 创建页 (consumes 12-field query)]
tech_stack:
  added: []
  patterns: [dynamic :prop template-literal paths, stable :key uid rows, client-side echo judgement (server-authoritative), ElPopover field-list preview, one-GET-one-router.push handoff, append-only routes]
key_files:
  created:
    - web/src/api/testrecord.ts
    - web/src/api/testparam.ts
    - web/src/stores/testRecord.ts
    - web/src/components/test/DefectCodeDialog.vue
    - web/src/components/test/NgNcrHandoffButton.vue
    - web/src/views/TestRecordFormView.vue
    - web/src/views/TestRecordDetailView.vue
  modified:
    - web/vite.config.ts
    - web/src/router/index.ts
decisions:
  - "Stable :key=row.uid + dynamic :prop=\"items.${index}.*\" (PITFALLS §8 + D-07) — not :key=index; template-literal paths keep el-form's whole-table validate() working after add/remove middle rows"
  - "Client-side echo judgement (number→closed-interval [LSL,USL]; text/enum/bool→manual OK/NG/NA radio) — UX only; backend JudgeItem is authoritative and rejudges in SubmitRecordTx (T-03-09 mitigation)"
  - "submitRecord body uses attachment_ids (snake_case, matches backend submitTestRecordRequest.AttachmentIDs); not 'attachments' (would be rejected by gin binding)"
  - "NcrHandoffFields = 12 snake_case keys (from + 11 context) — NCR_HANDOFF_KEYS readonly tuple; matches expectedHandoffKeys in internal/service/testrecord/ncr_handoff_test.go"
  - "NgNcrHandoffButton click flow = 1× GET /test-record-items/:id/handoff + 1× router.push({ name: 'ncr-new', query }) — **no POST** to any NCR endpoint (D-13/14/16 contract); Phase 5 NCR creation page consumes the query"
  - "DefectCodeDialog blocking but not required (D-15): close-on-click-modal=false + close-on-press-escape=false; user must choose '放弃选择' or '确认不良分类'; the dialog allows submitting NG rows without defect_code"
  - "Independent testRecord store (D-19): currentRecord/currentItems/attachmentIds/dirty/submitting/lastSubmitResult; does NOT share board/material store; attachment IDs sourced via attachmentStore.done (cross-store read)"
  - "Append-only router: 2 routes added after attachments group; test-record-new perm testrecord:submit, test-record-detail perm testrecord:read (D-21 RBAC split; same as 03-02 backend perms)"
  - "vite.config build.target = 'es2022' (was default es2020 + chrome87) — pdfjs-dist 4.0.x top-level await at module entry (pdf.worker.min.mjs) rejected by chrome87 target; bumped to es2022 to match tsconfig target. One-line infra fix, not test-record work."
  - "TestRecordDetailView attachments section ships as simplified read-only placeholder (D-12 lock semantics); full chip-with-preview deferred to Phase 4 attachment-on-record work — list view still exposes metadata"
metrics:
  duration: "~22 min (3 tasks)"
  completed_date: "2026-08-09"
---

# Phase 3 Plan 3: TestRecord Form/Detail/Handoff Slice — Summary

The primary inspection-entry user journey is now real in the browser: a tester can
add/remove rows, select a parameter, see unit/spec range, enter a value with live
OK/NG/TBD/NA judgement, upload attachments, submit the whole record atomically,
land on a locked detail view, and click `生成 NCR` on any NG row to hand off 12
stable context fields to the Phase 5 NCR creation page.

## Tasks & Commits

| Task | Name | Commit | Files |
| ---- | ---- | ------ | ----- |
| 1    | Typed record client + independent store + failing browser contract | cbb4487 | web/src/api/testrecord.ts, web/src/stores/testRecord.ts |
| 2    | Dynamic inspection form + mandatory NG classification flow | 6a401b9 | web/src/views/TestRecordFormView.vue, web/src/components/test/DefectCodeDialog.vue, web/src/api/testparam.ts, web/vite.config.ts |
| 3    | Read-only detail + NCR handoff action + routes | 39d7358 | web/src/views/TestRecordDetailView.vue, web/src/components/test/NgNcrHandoffButton.vue, web/src/router/index.ts |

## Verification

- `vue-tsc --noEmit` — 0 errors (was 3 pre-existing errors in untracked NCR
  frontend files; resolved cleanly after parallel Phase 5 05-02 work landed
  their commits)
- `npm run build` — PASS (18.73s, 2334 modules, index chunk 1.96 MB)
- `grep -n 'row.uid' web/src/views/TestRecordFormView.vue` — 4 hits
  (template + script + dynamic :prop + comment)
- `grep -n '\`items.\${index}' web/src/views/TestRecordFormView.vue` — present
  at line 297 (template literal index path)
- `grep -n 'judgement === .NG.' web/src/views/TestRecordDetailView.vue` — line
  ~211 (NgNcrHandoffButton only rendered on NG rows)
- `grep -n '生成 NCR' web/src/views/TestRecordDetailView.vue` — present (button label)
- `grep -n '检验记录已锁定' web/src/views/TestRecordDetailView.vue` — present
  (locked indicator text)
- `grep -n 'router.push({ name: .ncr-new' web/src/components/test/NgNcrHandoffButton.vue` —
  present at line 53 (D-13/D-16 handoff to Phase 5 route)
- `web/src/router/index.ts` — `test-record-new` + `test-record-detail` routes
  registered after attachments, perm gating on testrecord:submit / testrecord:read
- `web/dist/index.html` — untouched (D-27: build verified then `git restore`
  applied to keep milestone single-binary rebuild semantics)

## Acceptance Check

- **INSP-02 (single-tx submit)** — submitTestRecord POST body has
  `{record: {batch_id, sample_no, remark}, items: [...], attachment_ids}`
  via SubmitRecordPayload; backend SubmitRecordTx wraps in single GORM tx
  (Plan 02). UI failure path: backend error message via axios interceptor;
  rows retained in form.items; user can fix + retry.
- **INSP-03 (server-authoritative judgement)** — frontend echoes
  client-side number judgement for UX but `value_num` is the only data sent;
  backend JudgeItem rejudges every item inside the tx. Result field is
  ignored at aggregate time (Plan 02 §D-08).
- **INSP-04 (closed-interval numeric)** — `value_num >= LSL && value_num <= USL` →
  OK; LSL/USL themselves render OK (Plan 02 §D-05); NaN/Infinity rejected
  by `Number.isFinite` guard before submit + backend validation.
- **INSP-05 (non-number manual judgement)** — text/enum/bool show manual
  OK/NG/NA radio (D-06); row.judgement updates via `manual_judgement`; backend
  JudgeItem requires manualJudgement for non-number with non-empty value.
- **INSP-06 (snapshot bounds)** — UI passes `param_id` + `value_num` only;
  backend stores `SnapshotUSL/LSL` from TestParam at submit time (Plan 02
  §D-06 — spec changes don't retroactively rewrite history).
- **INSP-07 (locked record)** — TestRecordDetailView renders `检验记录已锁定
  （提交于 {...}）` when `record.locked_at !== null`; subsequent edits
  rejected by backend UpdateTestRecord (Plan 02 §D-12); NG row shows
  `生成 NCR` button.
- **D-13/D-14/D-16 (NCR handoff contract)** — NgNcrHandoffButton popover lists
  exactly the 12 snake_case fields (from + product_id + batch_id + task_id
  + record_id + item_id + param_id + defect_code + measured_value + lsl +
  usl + sample_no); click flow is 1× GET + 1× router.push; no POST to any
  NCR endpoint (verify: only `recordStore.fetchHandoff` calls
  /test-record-items/:id/handoff).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Infra block] `npm run build` rejected pdfjs-dist 4.0.x top-level await**
- **Found during:** Task 2 verify (`npm run build`)
- **Issue:** esbuild default targets (chrome87 + es2020) do not support
  top-level await; pdfjs worker entry uses
  `globalThis.pdfjsLib = await (globalThis.pdfjsLibPromise = __webpack_exports__)`
  at module top level → esbuild error:
  "Top-level await is not available in the configured target environment"
- **Fix:** `vite.config.ts build.target = 'es2022'` (one-line; matches
  tsconfig.json target which was already es2022). This is baseline infra,
  not test-record logic, but required for the plan verify gate.
- **Files modified:** web/vite.config.ts
- **Commit:** 6a401b9

**2. [Rule 1 - TS type narrowing] NgNcrHandoffButton handoff query type mismatch**
- **Found during:** Task 3 vue-tsc verify
- **Issue:** `router.push({ name: 'ncr-new', query: handoff })` — `handoff` is
  `NcrHandoffFields` (12 named keys) but Vue Router's `query` expects
  `Record<string, string>` with index signature. TS2352 conversion error.
- **Fix:** `handoff as unknown as Record<string, string>` — explicit two-step
  cast documents intent (router accepts string-only values; NcrHandoffFields
  is exactly 12 string values).
- **Files modified:** web/src/components/test/NgNcrHandoffButton.vue
- **Commit:** 39d7358

### None — package legitimacy

No `npm install` / `go install` was performed. Plan 03-03 uses only
dependencies already audited in Phase 1 / Phase 2 / Phase 4 (Element Plus,
Pinia, axios, Vue Router, existing AttachmentUploader). The
`build.target='es2022'` change is a config-only delta, not a new dependency.

## Notes for Plan 03-04 (Inspection Dictionary Management UI + Batch「检验」tab + ProductDetailView)

- `useTestRecordStore.fetchHandoff(itemId)` returns `NcrHandoffFields` (12
  string values); Phase 5 NCR creation page already has `parseHandoffFromQuery`
  that parses these keys back to `HandoffFields` (typed loosely as `number?`
  on numeric keys). The wire format is locked.
- `TestRecordFormView` expects route query `task_id` + `batch_id`. Plan 04
  should wire BatchDetailView 「检验」tab's `+ 新建检验` button to
  `router.push({ name: 'test-record-new', query: { task_id: t.id, batch_id: t.batch_id } })`
  to preserve context. route name = `test-record-new` (per router/index.ts).
- Detail view's attachment section currently shows a placeholder; full
  chip-with-preview is deferred to a future plan that integrates Phase 4
  AttachmentPreviewer with the test-record DTO (which lacks `inline_url`).
  `recordStore.loadDetail` already loads `record/items`; attachments can
  be added by extending the store + view when needed.
- `vite.config.ts build.target` change is permanent — future plans
  inheriting the build pipeline benefit automatically.
- `task_id` perm gate (`testrecord:submit`) is enforced via route meta
  + auth.beforeEach guard; viewer role will be redirected to /dashboard
  if they hit `/test-records/new` directly.

## Files Touched (full inventory)

**Created (7):**
- web/src/api/testrecord.ts — typed client (197 lines)
- web/src/api/testparam.ts — typed list helper (32 lines)
- web/src/stores/testRecord.ts — independent store (90 lines)
- web/src/components/test/DefectCodeDialog.vue — blocking NG dialog (175 lines)
- web/src/components/test/NgNcrHandoffButton.vue — popover + handoff (130 lines)
- web/src/views/TestRecordFormView.vue — dynamic form (412 lines)
- web/src/views/TestRecordDetailView.vue — read-only detail (333 lines)

**Modified (2):**
- web/vite.config.ts — build.target: 'es2022'
- web/src/router/index.ts — 2 append-only routes (D-27)

Total: 7 created + 2 modified = 9 files, ~1370 LoC added (test-record frontend slice)