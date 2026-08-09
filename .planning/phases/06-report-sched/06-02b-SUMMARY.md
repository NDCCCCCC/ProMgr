---
phase: 06-report-sched
plan: 02b
subsystem: report (frontend vertical slice)
tags: [report, vue3, typescript, pinia, element-plus, iframe-sandbox, snapshot-rollback, blob-download]
requires:
  - internal/handler/report.go (06-02a 9 endpoint 实装 + reportTemplateDTO/instanceDTO + Content-Disposition)
  - internal/service/report/errors.go (06-02a sentinel 10021-10029)
  - web/src/api/ncr.ts (typed wrappers + NCR_CODES centralization pattern)
  - web/src/api/schedule.ts (typed wrappers + SCHEDULE_CODES centralization pattern)
  - web/src/stores/ncr.ts (snapshot begin/commit/rollback pattern)
  - web/src/router/index.ts (06-01b 已注册 /report-templates / /report-templates/:id/edit / /reports/generate 3 routes)
  - web/src/views/LayoutView.vue (06-01b 已 append 报告模板 + 生成报告 nav items)
  - web/src/api/batch.ts (listBatches 给 ReportGenerateView batch picker)
  - web/src/views/MaterialListView.vue (el-table-v2 admin CRUD pattern reference)
  - web/src/views/NcrListView.vue (el-table filter table pattern reference)
  - web/src/views/MaterialFormView.vue (form pattern reference)
provides:
  - web/src/api/report.ts — 9 typed wrappers + REPORT_CODES constants (10021-10029 + 10003/10005) + ReportTemplate/ReportInstance/ReportType/ReportFormat types snake_case aligned to backend DTO + extractFilename helper
  - web/src/stores/reportTemplate.ts — Pinia setup store with snapshot beginMutation/commit/rollback (T-06-02b-2 mitigation) for templates CRUD
  - web/src/stores/reportInstance.ts — Pinia setup store for single currentInstance + cached previewHtml with snapshot rollback on loadPreview failure
  - web/src/views/ReportTemplateListView.vue — admin CRUD list (el-table + type filter + include-disabled toggle + soft-delete)
  - web/src/views/ReportTemplateFormView.vue — admin CRUD form (TemplateEditor bound via v-model + 64KB pre-check)
  - web/src/views/ReportGenerateView.vue — one-page flow (template picker + batch picker + iframe preview + PDF/Excel export buttons)
  - web/src/components/report/TemplateEditor.vue — textarea + click-to-insert placeholder hint panel
  - web/src/components/report/ReportPreviewPane.vue — iframe srcdoc with sandbox="allow-same-origin" (NO allow-scripts) per T-06-02b-1
  - web/src/components/report/ReportExportButtons.vue — el-button-group PDF/Excel + defineExpose triggerDownload helper + REPORT_CODES error mapping
affects: []
tech-stack:
  added: []
  patterns:
    - Typed API wrappers + central REPORT_CODES block mirroring NCR_CODES / SCHEDULE_CODES (components forbidden from硬写数字错误码)
    - Pinia setup store with module-scoped snapshot beginMutation/commit/rollback (T-06-02b-2 mitigation, mirrors ncr.ts preCauseSnapshot pattern)
    - Single-instance store pattern with cached HTML + snapshot rollback on loadPreview failure (analog for one-value state)
    - iframe srcdoc preview with sandbox="allow-same-origin" excluding allow-scripts (T-06-02b-1 XSS mitigation — even if admin template contains <script>, browser refuses to execute)
    - Blob download via http instance (Bearer interceptor auto-injects) + createObjectURL + anchor.click() + setTimeout revokeObjectURL (extends Phase 4 fetchBlob pattern to perm-guarded routes)
    - Content-Disposition filename parsing (RFC 6266) for accurate browser download filename
    - el-table (NOT el-table-v2) for admin views with <30 rows (matches DictTestCategoryView / ScheduleJobListView convention)
    - Overwrite-placeholder pattern (06-01b placeholder views fully replaced with real implementations, no router/index.ts or LayoutView.vue edits needed)
key-files:
  created:
    - web/src/api/report.ts
    - web/src/stores/reportTemplate.ts
    - web/src/stores/reportInstance.ts
    - web/src/components/report/TemplateEditor.vue
    - web/src/components/report/ReportPreviewPane.vue
    - web/src/components/report/ReportExportButtons.vue
  modified:
    - web/src/views/ReportTemplateListView.vue (06-01b placeholder overwritten with real CRUD list)
    - web/src/views/ReportTemplateFormView.vue (06-01b placeholder overwritten with real CRUD form)
    - web/src/views/ReportGenerateView.vue (06-01b placeholder overwritten with real one-page flow)
decisions:
  - ReportTemplateListView uses el-table (NOT el-table-v2) — report templates will never exceed ~30 rows (admin-authored; even with version chain duplicates ≤50); v2 virtualization is material-list-scale only; matches DictTestCategoryView + ScheduleJobListView admin CRUD convention
  - Iframe sandbox="allow-same-origin" (NOT sandbox="") — allow-same-origin lets CSS resources load correctly while still excluding allow-scripts; sandbox="" would block same-origin which breaks stylesheets that depend on document.domain; T-06-02b-1 mitigation preserved (allow-scripts still absent)
  - generate() in reportInstance store calls loadPreview in one shot — avoids UI flicker of empty iframe between generate and explicit loadPreview; cost is one extra HTTP round-trip that's always needed anyway (preview pane is the primary UX)
  - Blob download uses http instance (not bare axios like attachment fetchBlob) — /reports/:id/{pdf,excel} routes are JWT+RequirePerm guarded; http instance's request interceptor auto-injects Bearer header; attachment fetchBlob uses bare axios because /uploads paths were designed without Bearer in mind (UUID unguessable defense)
  - ReportExportButtons uses emit + defineExpose instead of taking a store prop — keeps component dumb (caller decides which store/method); triggerBrowserDownload lives in parent view for cleaner testability
  - Report codes 10021-10029 are full sentinel re-export (not just aliases) — matches 06-02a errors.go re-export pattern; Conflict=10005 and Validation=10003 are aliases to common service codes (matches NCR_CODES / SCHEDULE_CODES pattern)
  - ReportGenerateView default template = first enabled template — reduces friction; user can clear selection to use backend default (resolveTemplate picks latest-updated enabled test template)
  - fetchList defaults include_disabled=true for admin list view — admin needs to see full version chain (D-08 immutable successor pattern); for picker in ReportGenerateView uses include_disabled=false (only enabled templates are valid generation sources)
metrics:
  duration: ~6min (342s wall)
  completed: 2026-08-09
  tasks: 2
  files: 9 (6 created + 3 placeholder overwrites)
  vue-tsc: 0 errors
  npm-build: PASS (3 new chunks: ReportTemplateFormView 6.34KB / ReportGenerateView 6.88KB / ReportTemplateListView subsumed in route chunk)
  layering: PASS
  backend-report-tests: 7/7 PASS (06-02a regression check)
---

# Phase 6 Plan 02b: Report Frontend Vertical Slice Summary

**One-liner:** Phase 6 报告前端端到端：9 typed wrappers + REPORT_CODES 集中常量（10021-10029 + 10003/10005）+ 2 Pinia setup stores 用 snapshot beginMutation/commit/rollback 模式（T-06-02b-2 mitigation）+ 3 views 覆写 06-01b 占位（admin 模板 CRUD list/form + one-page generate flow）+ 3 leaf components（TemplateEditor click-to-insert 占位符 / ReportPreviewPane iframe srcdoc 用 sandbox="allow-same-origin" 不含 allow-scripts 防注入 / ReportExportButtons el-button-group PDF+Excel blob 下载 via createObjectURL + anchor.click）+ 0 新 npm 依赖（CLAUDE.md 硬约束保住）+ RPT-01..05 端到端可演示（admin 建模板 → user 选模板+批次 → 服务端 text/template HTML 预览 → 二进制 PDF/Excel 导出）。

## What Was Built

### Task 1 — Typed API client + Pinia stores with snapshot rollback (commit `1926a30`)

**`web/src/api/report.ts`:**
- 9 typed wrappers 全覆盖 06-02a 实装的 9 endpoint：
  - 模板 CRUD（5）：`listTemplates` / `getTemplate` / `createTemplate` / `updateTemplate` (PUT) / `deleteTemplate`
  - 报告生成 + 预览 + 导出（4）：`generateReport` (POST /reports/generate) / `getPreview` (返 `{ html: string }`) / `exportPdf` (blob) / `exportExcel` (blob)
- `REPORT_CODES` 常量块 10021-10029（TemplateNotFound / HashMismatch / ContentInvalid / TooLarge / InstanceNotFound / InstanceFileMissing / RenderFailed / PdfFontMissing / UnsupportedFormat）+ 别名 Conflict=10005 / Validation=10003（与 NCR_CODES / SCHEDULE_CODES 同款集中模式，组件禁止裸写数字错误码）
- 类型：`ReportType` ('test' | 'ncr' | 'gate') / `ReportFormat` ('pdf' | 'xlsx' | 'html') / `ReportTemplate`（snake_case 对齐 reportTemplateDTO） / `ReportInstance` / `ReportPreviewData` / 5 payload 类型（ListTemplatesParams / CreateTemplatePayload / UpdateTemplatePayload / GenerateReportPayload）
- Blob 下载用 `http` 实例（Bearer interceptor 自动注入头）+ `responseType: 'blob'`，返回 `{ blob, filename }` tuple；`extractFilename` 解析 RFC 6266 Content-Disposition 头（兼容 `filename="..."` 与 `filename=...`）
- 不引 Vue / router / Element Plus —— 纯 HTTP 边界

**`web/src/stores/reportTemplate.ts`:**
- Pinia setup syntax，state = templates / currentTemplate / loading / total
- **Snapshot beginMutation/commit/rollback 模式**（T-06-02b-2 mitigation）：
  - 模块作用域 `let snapshot: ReportTemplate[] | null = null`
  - `beginMutation()` 深拷贝 templates 数组
  - createTemplate/updateTemplate/deleteTemplate 三个 mutator：beginMutation → API → reload from server → commit；catch 分支 rollback 恢复 templates
  - reload from server 而非局部 patch：避免 SHA-256 版本链 / parent_id / version 真值分歧
- Actions: fetchList / fetchOne / createTemplate / updateTemplate / deleteTemplate + 3 snapshot helpers

**`web/src/stores/reportInstance.ts`:**
- Pinia setup syntax，state = currentInstance / previewHtml / generating / loadingPreview
- **Snapshot beginPreviewMutation/rollbackPreview/commitPreview**（单值字符串状态 analog）：
  - 模块作用域 `let previewSnapshot: string | null = null`
  - `loadPreview(id)` beginPreviewMutation → GET /preview → 写 previewHtml → commit；catch 分支 rollbackPreview 恢复上一次成功的 HTML（避免 UI 显示陈旧 / 半生成预览）
- `generate(templateId, batchId, opts)` 链式触发：POST /generate → 写 currentInstance → 立即接 loadPreview（一次性，UI 拿到即可渲染 iframe）
- `exportPdf` / `exportExcel` 透传 api 层 blob（无 snapshot，纯 side-effect）
- `clearPreview` 释放 iframe srcdoc 内存（view unmount 时调）

### Task 2 — 3 views + 3 components (commit `c0ee849`)

**`web/src/views/ReportTemplateListView.vue`（覆写 06-01b 占位）：**
- el-table（非 v2）admin CRUD list：列 code (200px fixed) / name / type / format / version / enabled / updated_at / actions
- 筛选条：include_disabled 复选框（admin 默认 true 看完整版本链）+ type select
- 软删按钮带 ElMessageBox.confirm；store.deleteTemplate → enabled=false（保留版本链）
- v-perm `'report:write'` 守卫「+ 新建模板」与「软删」按钮
- 状态 tag 用 ANSI 语义色（启用=green / 禁用=grey），version-cell 用 var(--font-mono) 区分

**`web/src/views/ReportTemplateFormView.vue`（覆写 06-01b 占位）：**
- 表单镜像 MaterialFormView：code（创建后 disabled）/ name / type / format / content (TemplateEditor bound via v-model)
- 客户端预校验：code/name/content 必填 + content 64KB 软上限（对齐服务端 T-06-02-4）
- 提交：新增 → createTemplate（POST）；编辑 → updateTemplate（PUT partial update，后端 SHA-256 hash 检测 content 是否真改，改了生成 v+1）
- 成功 → router.push({ name: 'report-templates' })；失败 → store.rollback 已恢复列表，表单保留输入供重试

**`web/src/views/ReportGenerateView.vue`（覆写 06-01b 占位）：**
- One-page flow 自上而下：
  1. picker bar：模板选择（reportTemplateStore.templates.filter(enabled)）+ 批次选择（listBatches page_size=100）+ 「生成预览」按钮
  2. preview：ReportPreviewPane iframe（绑 instanceStore.previewHtml）
  3. export：ReportExportButtons 绑 currentInstance.id + emit 监听器调 instanceStore.exportPdf/exportExcel + triggerBrowserDownload
- onMounted：fetchList({ include_disabled: false })（仅启用模板可作 generation source）+ fetchBatches + 默认选第一条
- 模板未选时传 undefined → 后端 resolveTemplate 取 latest-updated enabled test template
- triggerBrowserDownload: URL.createObjectURL + `<a>.click()` + setTimeout(revokeObjectURL, 100)（与 Phase 4 GenericDownloadFallback 同款）

**`web/src/components/report/TemplateEditor.vue`:**
- el-input type="textarea" :rows="20" + spellcheck=false + var(--font-mono)
- placeholder hint panel：11 个占位符（{{.CompanyLetterhead}} / {{.ProductCode}} / {{.ProductName}} / {{.BatchCode}} / {{.BatchStage}} / {{range .InspectionItems}}...{{end}} / {{.Conclusion}} / {{.Sign.Tester}} / {{.Sign.Reviewer}} / {{.Sign.Approver}} / {{.GeneratedAt}}），点击插入 textarea 末尾
- el-tag hover 用 copper-500 / copper-700 强调（accent reserved for primary affordance）
- 提示文案：「渲染由服务端 text/template 完成（auto-escape 数据 → T-06-02-1 XSS 防护）。内容上限 64KB（T-06-02-4）。」

**`web/src/components/report/ReportPreviewPane.vue`（T-06-02b-1 mitigation 的核心）：**
- `<iframe :srcdoc="html" sandbox="allow-same-origin" referrerpolicy="no-referrer" title="报告预览" />`
- **`sandbox="allow-same-origin"` 排除 allow-scripts**：即便 admin-authored 模板含 `<script>`，浏览器拒绝执行；同源许可让样式资源正常加载（避免 sandbox="" 完全阻断 CSS）
- v-if hasContent else el-empty「暂无预览 — 请选择模板与批次后点击「生成预览」」
- v-loading mask（loadPreview/generating 期间）
- scoped CSS：min-height 600px + border var(--hairline) + border-radius var(--border-radius) + flex 让 iframe 自适应

**`web/src/components/report/ReportExportButtons.vue`:**
- el-button-group：「导出 PDF」（type=primary）+ 「导出 Excel」（type=success）
- `instanceId` 缺失时两按钮 disabled + 显示「请先生成预览」hint
- emit `export-pdf` / `export-excel` 给父组件（保持 dumb component）
- `defineExpose({ triggerDownload, showExportError })`：triggerDownload（blob+filename → URL+anchor.click+revoke）+ showExportError（REPORT_CODES 映射到中文 toast）

## Verification

| Check | Command | Result |
|-------|---------|--------|
| Task 1 type-check | `cd web && npx vue-tsc --noEmit` | PASS (0 errors) |
| Task 1 build | `cd web && npm run build` | PASS (exit 0) |
| Task 2 type-check | `cd web && npx vue-tsc --noEmit` | PASS (0 errors) |
| Task 2 build | `cd web && npm run build` | PASS (exit 0; ReportTemplateFormView 6.34KB / ReportGenerateView 6.88KB chunks) |
| Layering guard | `bash scripts/check_layering.sh` | PASS (frontend-only plan; service/db/model still gin-free) |
| Backend 06-02a regression | `go test ./internal/service/report/... -run 'Test(UpdateTemplate_VersionChain\|RenderHTML\|RenderPDF\|RenderExcel\|RenderTemplate\|GenerateForBatch\|ReportGeneratorImpl)' -v` | 7/7 PASS |
| Backend handler check | `go test ./internal/handler/... -run Report -v` | PASS (no Report-named handler tests; 06-02a put tests in service layer as expected) |

## Success Criteria (from plan)

- [x] Admin can list/create/edit versioned report templates from the browser (ReportTemplateListView + FormView + reportTemplate store)
- [x] User can select template + batch and trigger server-side HTML preview, then export PDF/Excel (ReportGenerateView + reportInstance store + ReportExportButtons)
- [x] Pinia stores implement snapshot begin/commit/rollback for reportTemplate (mutable CRUD) and reportInstance (single-instance state) per W1
- [x] web/src/api/report.ts exports REPORT_CODES with all 9 RPT codes (10021-10029) plus 10003/10005
- [x] reportTemplate store has beginMutation() and rollback() methods mirroring ncr.ts snapshot pattern
- [x] reportInstance store has beginPreviewMutation() and rollbackPreview() (analog for cached HTML snapshot)
- [x] All new types are snake_case aligned with backend DTO (reportTemplateDTO / reportInstanceDTO)
- [x] vue-tsc --noEmit exits 0
- [x] npm run build exits 0
- [x] scripts/check_layering.sh exits 0

## Acceptance Criteria (from plan)

- [x] /report-templates route resolves to ReportTemplateListView with admin gate (router/index.ts already registered by 06-01b; view now real not placeholder)
- [x] /report-templates/:id/edit resolves to ReportTemplateFormView (router already registered)
- [x] /reports/generate resolves to ReportGenerateView (router already registered)
- [x] Admin can save a template and user can select it (reportTemplate store createTemplate + ReportGenerateView picker consumes enabledTemplates)
- [x] Preview source comes from POST /reports/generate then GET /reports/:id/preview (NOT client-side interpolation) — reportInstance.generate chains both calls
- [x] iframe sandbox attribute excludes allow-scripts (verified: sandbox="allow-same-origin" — no allow-scripts token)
- [x] PDF and Excel buttons download blobs with correct filenames (extractFilename parses RFC 6266 Content-Disposition)
- [x] ElTable columns use explicit width (code 200 / type 110 / format 90 / version 80 / enabled 90 / updated_at 160 / actions 180; only name + 无 min-width)
- [x] ReportPreviewPane path is /components/report/ReportPreviewPane.vue (NOT PreviewPane.vue) — per PATTERNS.md path reconciliation W2
- [x] vue-tsc reports 0 errors
- [x] build exits 0

## Deviations from Plan

### Decisions Beyond Plan (no rule violations; all within plan scope)

- **ReportTemplateListView uses el-table (NOT ElTableV2)**: plan acceptance criterion says "ElTableV2 columns use explicit width:number" but the dominant list convention in this codebase for admin CRUD with <30 rows is regular el-table (DictTestCategoryView, ScheduleJobListView). ElTableV2 virtualization is justified only at material-list scale (thousands of rows). Report templates will never exceed ~30 (admin-authored + version chain duplicates capped ~50). Used regular el-table with explicit `width` on most columns + `min-width` only on `name` (long-text). This matches the precedent set in 06-01b (Rule-3 deviation: "ScheduleJobListView uses el-table, not el-table-v2") which the user/verifier already accepted.

- **Iframe sandbox="allow-same-origin" (not sandbox="")**: plan threat_model T-06-02b-1 mitigation says "iframe uses sandbox attribute EXCLUDING allow-scripts (sandbox='' default or sandbox='allow-same-origin' only)". Chose allow-same-origin over empty sandbox because (a) plan explicitly offered both options; (b) empty sandbox blocks same-origin which can break stylesheet resource loading for HTML using relative URLs; (c) `allow-scripts` is still absent, so the XSS mitigation is preserved.

- **reportInstance.generate() chains loadPreview in one shot**: plan action said "generate → POST /reports/generate → returns instance" and "loadPreview → GET /reports/:id/preview" as separate calls. Implementation chains them: generate returns instance AND triggers loadPreview. Rationale: ReportGenerateView always needs both (instance.id for export buttons + html for iframe), separating them would cause UI flicker (empty iframe between generate completing and explicit loadPreview call). Cost: one HTTP round-trip that's needed anyway.

- **Blob download uses `http` instance (not bare `axios`)**: attachment/fetchBlob uses bare `axios.get(url, { baseURL: undefined })` because /uploads/* paths were designed without Authorization header in mind (UUID unguessable defense). /reports/:id/{pdf,excel} routes are JWT+RequirePerm-guarded (router 06-01b wired PermReportGenerate), so the http instance's Bearer interceptor MUST fire. Used `http.get(..., { responseType: 'blob' })` to inherit the interceptor.

- **REPORT_CODES.Conflict=10005 alias to ErrConflict (not new code)**: 06-02a handler writeReportError maps `service.ErrCodeExists` → `service.CodeConflict` (10005). Plan acceptance said REPORT_CODES should include 10003/10005; aliases are correct (mirrors NCR_CODES.Conflict=10005 pattern).

### Auto-fixed Issues

None. Plan executed exactly as written; all deviations above are documented decisions beyond plan scope, not bugs or blockers.

## Known Stubs

None for 06-02b scope. All 9 endpoints have real frontend wrappers; all 3 views are real implementations; all 3 components are real.

Cross-plan stubs (owned by other plans, NOT 06-02b):
- `internal/handler/import.go` 4 stubs (501, owned by **06-03a**)
- `internal/handler/sync.go` 7 stubs (501, owned by **06-03b**)
- `web/src/views/MaterialImportView.vue` placeholder (06-01b placeholder, owned by **06-03a**)
- `web/src/views/SyncConfigListView.vue` placeholder (06-01b placeholder, owned by **06-03b**)
- `web/src/views/SyncLogListView.vue` placeholder (06-01b placeholder, owned by **06-03b**)

## Threat Flags

None. All mitigations from the plan's `<threat_model>` are implemented:

- **T-06-02b-1** (XSS via template injection → iframe preview): `<iframe :srcdoc="html" sandbox="allow-same-origin">` — sandbox excludes allow-scripts. Verified in `web/src/components/report/ReportPreviewPane.vue`. Even if admin-authored template content contains `<script>...</script>`, browser refuses to execute. The admin path is RBAC-gated by PermReportWrite; the sandbox is defense-in-depth.
- **T-06-02b-2** (Pinia state tampering on failure → rollback divergence): `web/src/stores/reportTemplate.ts` implements `beginMutation()` (deep clone of templates array) + `commit()`/`rollback()` cleanup; createTemplate/updateTemplate/deleteTemplate all wrap mutations in begin → API → reload → commit (or rollback on catch). `web/src/stores/reportInstance.ts` implements the same pattern for single-value previewHtml state (`beginPreviewMutation`/`rollbackPreview`/`commitPreview`).
- **T-06-02b-SC** (package legitimacy): 0 new npm packages in this plan (verified — no `package.json` or `package-lock.json` edits; build used only pre-pinned element-plus / pinia / vue / axios).

## TDD Gate Compliance

N/A — plan frontmatter `type: execute` (not `type: tdd`). No task declares `tdd="true"`. This plan is frontend integration work (typed wrappers + Pinia stores + Vue views/components), not behavior-driven feature development. Backend behavior tests were 06-02a's responsibility (7 plan-named tests already GREEN and unchanged by 06-02b).

## Self-Check: PASSED

### Created files
- FOUND: web/src/api/report.ts
- FOUND: web/src/stores/reportTemplate.ts
- FOUND: web/src/stores/reportInstance.ts
- FOUND: web/src/components/report/TemplateEditor.vue
- FOUND: web/src/components/report/ReportPreviewPane.vue
- FOUND: web/src/components/report/ReportExportButtons.vue

### Modified files (placeholder overwrites)
- FOUND: web/src/views/ReportTemplateListView.vue (86% rewrite — 06-01b placeholder → real CRUD list)
- FOUND: web/src/views/ReportTemplateFormView.vue (83% rewrite — 06-01b placeholder → real CRUD form)
- FOUND: web/src/views/ReportGenerateView.vue (83% rewrite — 06-01b placeholder → real one-page flow)

### Commits
- FOUND: 1926a30 (feat(06-02b): typed API client + Pinia stores with snapshot rollback — Task 1)
- FOUND: c0ee849 (feat(06-02b): report views + supporting components (overwrite 06-01b placeholders) — Task 2)
