---
phase: 06-report-sched
plan: 02b
type: execute
wave: 2
depends_on: [06-01b]
files_modified:
  - web/src/api/report.ts
  - web/src/stores/reportTemplate.ts
  - web/src/stores/reportInstance.ts
  - web/src/views/ReportTemplateListView.vue
  - web/src/views/ReportTemplateFormView.vue
  - web/src/views/ReportGenerateView.vue
  - web/src/components/report/TemplateEditor.vue
  - web/src/components/report/ReportPreviewPane.vue
  - web/src/components/report/ReportExportButtons.vue
autonomous: true
requirements: [RPT-01, RPT-02, RPT-03, RPT-04, RPT-05]
must_haves:
  truths:
    - Admin can list/create/edit versioned report templates from the browser.
    - User can select template + batch and trigger server-side HTML preview, then export PDF/Excel.
    - Pinia stores implement snapshot begin/commit/rollback for reportTemplate (mutable CRUD) and reportInstance (single-instance state).
  artifacts:
    - path: web/src/api/report.ts
      provides: typed wrappers for /report-templates + /reports/* endpoints + REPORT_CODES constants
    - path: web/src/stores/reportTemplate.ts
      provides: Pinia setup store with snapshot begin/commit/rollback pattern (per W1)
    - path: web/src/views/ReportGenerateView.vue
      provides: one-page picker + iframe preview + export buttons flow
    - path: web/src/components/report/ReportPreviewPane.vue
      provides: iframe srcdoc preview pane with sandbox excluding allow-scripts
  key_links:
    - from: web/src/views/ReportGenerateView.vue
      to: internal/handler/report.go (via web/src/api/report.ts)
      via: HTTP GET /reports/:id/preview for HTML; HTTP GET /reports/:id/pdf + /reports/:id/excel for blob download
    - from: web/src/stores/reportTemplate.ts
      to: web/src/api/report.ts
      via: reportApi.listTemplates / createTemplate / updateTemplate with snapshot rollback on failure
threat_model:
  trust_boundaries:
    - admin browser to report template CRUD endpoints
    - user browser to report preview iframe (sandbox boundary)
  stride:
    - id: T-06-02b-1
      category: Tampering (XSS via template injection)
      component: iframe preview pane
      disposition: mitigate
      mitigation: iframe uses sandbox attribute EXCLUDING allow-scripts (sandbox="" default or sandbox="allow-same-origin" only); preview HTML is server-rendered text/template output that auto-escapes bound data
    - id: T-06-02b-2
      category: Tampering (Pinia state rollback on failure)
      component: reportTemplate Pinia store
      disposition: mitigate
      mitigation: store implements beginMutation()/commit()/rollback() snapshot pattern mirroring ncr.ts lines 26-27 + 71-100; on POST/PATCH failure, restore pre-snapshot
    - id: T-06-02b-SC
      category: Tampering
      component: dependency installation
      disposition: mitigate
      mitigation: 0 new npm packages in this plan
---
<objective>
Deliver the report frontend slice: typed API wrappers, Pinia stores with snapshot rollback, template list/form/generate views, and the iframe preview pane.

Wave 2 slice B (sibling to 06-02a). Depends on 06-01b (cross-cutting routing/nav already added). 06-02a wires the backend handlers this frontend calls.

No router.ts or LayoutView.vue modifications here — 06-01b already appended the 6 Phase 6 routes and 4 nav items. This plan fills in the 3 report views + 3 report components + 1 api + 2 stores.

All views consume only existing _tokens.css tokens (no new tokens needed). ZERO new npm dependencies (CLAUDE.md hard constraint).
</objective>
<execution_context>
@$HOME/.claude/get-shit-done/workflows/execute-plan.md
@$HOME/.claude/get-shit-done/templates/summary.md
</execution_context>
<context>
@.planning/PROJECT.md
@.planning/ROADMAP.md
@.planning/STATE.md
@.planning/phases/06-report-sched/06-PATTERNS.md report frontend assignments (paths: web/src/components/report/ReportPreviewPane.vue — NOT PreviewPane.vue)
@web/src/api/ncr.ts (typed wrappers + NCR_CODES pattern)
@web/src/stores/ncr.ts (lines 26-27 + 71-100 — snapshot begin/commit/rollback pattern)
@web/src/views/MaterialListView.vue (ElTableV2 + D-19 width:number + scoped CSS)
@web/src/views/MaterialFormView.vue (form pattern)
@web/src/components/attachment/previewers/GenericDownloadFallback.vue (download link pattern)
@web/src/styles/_tokens.css (lines 28-136 ANSI Z535 + copper + hairlines — NO new tokens)
@.planning/phases/06-report-sched/06-PATTERNS.md §Pinia Setup-Store with snapshot/begin/commit/rollback
</context>
<tasks>
<task type="auto">
  <name>Task 1: Add typed API wrappers and snapshot-rolled-back Pinia stores for report</name>
  <files>web/src/api/report.ts, web/src/stores/reportTemplate.ts, web/src/stores/reportInstance.ts</files>
<read_first>web/src/api/ncr.ts (typed wrappers + NCR_CODES single-source-of-truth pattern, lines 72-88); web/src/stores/ncr.ts (snapshot beginCauseMutation + addCause pattern, lines 26-27 + 71-100); web/src/stores/board.ts (reloadLight pattern, lines 17-23 + 63-129); web/src/api/http.ts (ApiEnvelope type); web/src/api/ncr.ts (NCR_CODES export pattern)</read_first>
<action>Create web/src/api/report.ts — typed wrappers for: listTemplates, getTemplate, createTemplate, updateTemplate, deleteTemplate, generateReport (POST /reports/generate with {batch_id, template_id}), getPreview (GET /reports/:id/preview → returns string), exportPdf (GET /reports/:id/pdf → blob), exportExcel (GET /reports/:id/excel → blob). Add REPORT_CODES constants block per W1 (codes 10021-10029, plus 10003, 10005 from validation/conflict). Add interface ReportTemplate (snake_case matching backend DTO: id, code, name, type, format, content, enabled, version, parent_id, template_hash, created_at, updated_at). Add interface ReportInstance.

Create web/src/stores/reportTemplate.ts — Pinia setup store with snapshot begin/commit/rollback (per W1: stores mutating server state MUST snapshot). Module-scoped `let snapshot: ReportTemplate[] | null = null`. Actions: fetchList, createTemplate (begin → POST → reload on success → rollback on error), updateTemplate (same pattern), deleteTemplate (same pattern), getTemplate(id).

Create web/src/stores/reportInstance.ts — Pinia setup store for single current instance + cached preview HTML. Module-scoped `let previewSnapshot: string | null = null`. Actions: generate(templateId, batchId) (POST /reports/generate → returns instance), loadPreview(instanceId) (GET /reports/:id/preview), clearPreview().</action>
<verify><automated>cd web && npx vue-tsc --noEmit && npm run build</automated></verify>
<acceptance_criteria>web/src/api/report.ts exports REPORT_CODES with all 9 RPT codes (10021-10029) plus 10003/10005; reportTemplate store has beginMutation() and rollback() methods that mirror ncr.ts lines 26-27 + 71-100; reportInstance store has beginPreviewMutation() and rollback() (analog for cached HTML snapshot); all new types are snake_case aligned with backend DTO; vue-tsc --noEmit exits 0; npm run build exits 0.</acceptance_criteria>
<done>Report api + stores ready. Backend already wired by 06-02a; types aligned end-to-end.</done>
</task>
<task type="auto">
  <name>Task 2: Build report template list/form, generate view, and 3 supporting components</name>
<files>web/src/views/ReportTemplateListView.vue, web/src/views/ReportTemplateFormView.vue, web/src/views/ReportGenerateView.vue, web/src/components/report/TemplateEditor.vue, web/src/components/report/ReportPreviewPane.vue, web/src/components/report/ReportExportButtons.vue</files>
<read_first>web/src/views/MaterialListView.vue (ElTableV2 + D-19 width:number + scoped CSS pattern); web/src/views/MaterialFormView.vue (form pattern); web/src/views/NcrListView.vue (filter table pattern); web/src/views/attachment/AttachmentPreviewer.vue (file download trigger pattern); web/src/components/attachment/previewers/GenericDownloadFallback.vue; web/src/styles/_tokens.css (lines 28-136 tokens — use only existing vars); .planning/phases/06-report-sched/06-PATTERNS.md §ReportTemplateListView / ReportGenerateView / TemplateEditor / ReportPreviewPane (canonical path) / ReportExportButtons assignments</read_first>
<action>Create web/src/views/ReportTemplateListView.vue — admin CRUD list. ElTableV2 with columns (code, name, type, format, version, enabled, actions) using explicit width:number per D-19. Use only existing _tokens.css vars in scoped CSS (no new tokens). Edit button navigates to /report-templates/:id/edit; New button navigates to /report-templates/-1/edit (or new pattern).

Create web/src/views/ReportTemplateFormView.vue — admin CRUD form mirroring MaterialFormView.vue. Fields: code, name, type (el-select: test/ncr/gate), format (el-select: pdf/xlsx/html), enabled (el-switch), content (TemplateEditor). Save button calls reportTemplate store create/update; on success navigates back to list.

Create web/src/components/report/TemplateEditor.vue — textarea + syntax hint. el-input type="textarea" :rows="20" with placeholder text. Hint panel lists supported placeholders: {{.CompanyLetterhead}}, {{.ProductCode}}, {{.ProductName}}, {{.BatchCode}}, {{.BatchStage}}, {{range .InspectionItems}}...{{end}}, {{.Conclusion}}, {{.Sign}}, {{.GeneratedAt}}. NO new tokens; pure local component.

Create web/src/components/report/ReportPreviewPane.vue — iframe srcdoc with sandbox excluding allow-scripts (T-06-02b-1). v-if html else el-empty description="暂无预览". Scoped CSS: .preview-frame { width: 100%; min-height: 600px; border: 1px solid var(--hairline); border-radius: var(--border-radius); }.

Create web/src/components/report/ReportExportButtons.vue — el-button-group with "导出 PDF" + "导出 Excel". Each calls reportInstance.exportPdf / reportInstance.exportExcel → returns blob → triggers browser download via createObjectURL + anchor.click().

Create web/src/views/ReportGenerateView.vue — one-page flow. Top: 2 el-selects (template picker from reportTemplateStore.templates; batch picker from existing batch store) + "生成预览" button. Middle: ReportPreviewPane bound to reportInstance.previewHtml. Bottom: ReportExportButtons bound to reportInstance.currentInstanceId. Use only existing _tokens.css vars (no new tokens).</action>
<verify><automated>cd web && npx vue-tsc --noEmit && npm run build && go test ./internal/handler/... -run Report -v</automated></verify>
<acceptance_criteria>/report-templates route resolves to ReportTemplateListView with admin gate; /report-templates/:id/edit resolves to ReportTemplateFormView; /reports/generate resolves to ReportGenerateView; admin can save a template and user can select it; preview source comes from POST /reports/generate then GET /reports/:id/preview (NOT client-side interpolation); iframe sandbox attribute excludes allow-scripts (verify in rendered HTML); PDF and Excel buttons download blobs with correct filenames (verify Content-Disposition header handling); ElTableV2 columns use explicit width:number; ReportPreviewPane path is /components/report/ReportPreviewPane.vue (NOT PreviewPane.vue) — per PATTERNS.md path reconciliation W2; vue-tsc reports 0 errors; build exits 0.</acceptance_criteria>
<done>Report frontend slice complete end-to-end. Admin can author templates, users can pick+preview+export.</done>
</task>
</tasks>
<verification><automated>cd web && npx vue-tsc --noEmit && npm run build && bash scripts/check_layering.sh</automated><human-check>Log in as admin, navigate to /report-templates, create a template with placeholders {{.ProductCode}}, {{.BatchCode}}, {{range .InspectionItems}}{{.Name}}={{.Result}}; navigate to /reports/generate, select the template + a batch, click 生成预览 — verify HTML preview renders Chinese product name in iframe without scripts. Click 导出 PDF — verify download has Chinese glyphs. Click 导出 Excel — verify XLSX opens with merged conclusion.</human-check></verification>
<success_criteria>RPT-01..05 fully demonstrable end-to-end from template authoring through HTML preview to PDF/Excel export. All 3 report views + 3 components created. Pinia stores implement snapshot begin/commit/rollback per W1.</success_criteria>
<output>Create `.planning/phases/06-report-sched/06-02b-SUMMARY.md` when done</output>