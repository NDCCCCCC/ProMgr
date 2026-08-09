---
phase: 06-report-sched
plan: 03a
type: execute
wave: 3
depends_on: [06-01b]
files_modified:
  - internal/service/import/material.go
  - internal/service/import/hub.go
  - internal/service/import/failure_report.go
  - internal/service/import/errors.go
  - internal/handler/import.go
  - internal/service/errors.go
  - web/src/api/import.ts
  - web/src/stores/importJob.ts
  - web/src/views/MaterialImportView.vue
  - web/src/components/import/ImportProgressBar.vue
  - web/src/components/import/FailureReportDownloader.vue
autonomous: true
requirements: [DATA-01, DATA-02, DATA-03]
must_haves:
  truths:
    - User uploads an Excel file; backend streams it via excelize StreamReader in 100-row batches and persists rows.
    - SSE pushes progress events from 0% to 100% in real-time; client disconnect cancels the stream without goroutine leak.
    - On completion (or partial failure), user can download a failure report attachment listing each failed row and reason.
  artifacts:
    - path: internal/service/import/material.go
      provides: excelize StreamReader + CreateInBatches ingestion (DATA-01)
    - path: internal/service/import/hub.go
      provides: SSE pub/sub hub keyed by job_id (DATA-02)
    - path: internal/service/import/failure_report.go
      provides: failure rows → XLSX → attachment upload (DATA-03)
    - path: internal/handler/import.go
      provides: multipart upload + SSE stream handler filling 06-01b router stubs; EventSource auth via ?token= query param (Q-locked option a)
    - path: web/src/views/MaterialImportView.vue
      provides: el-upload + EventSource + el-progress UX (DATA-02)
  key_links:
    - from: web/src/views/MaterialImportView.vue
      to: internal/handler/import.go (via web/src/api/import.ts)
      via: native EventSource('/api/v1/import/materials/:job_id/stream?token=<jwt>') — token in query per 06-01b router stub + PATTERNS.md locked choice
    - from: internal/service/import/hub.go
      to: internal/service/import/material.go
      via: hub.Publish(jobID, progressEvent) called from material.go after each 100-row batch insert
threat_model:
  trust_boundaries:
    - user browser to SSE stream and import endpoint
    - admin browser to failure report download (PermImportMaterial)
  stride:
    - id: T-06-03a-1
      category: Denial of Service / Information Disclosure (SSE hub + goroutine fanout)
      component: import hub
      disposition: mitigate
      mitigation: bounded subscribers per job_id (cap 16); drop channels on client disconnect via c.Request.Context().Done(); 15s heartbeat to detect dead subscribers; cap progress event rate at 1 per 100ms
    - id: T-06-03a-2
      category: Tampering (Excel formula injection)
      component: Excel cell values from uploaded spreadsheet
      disposition: mitigate
      mitigation: prefix cell values starting with =, +, -, @, tab, CR with single-quote ' (Excel-safe prefix); reject and add row to failure report; StreamReader reads cell value as string (no formula evaluation)
    - id: T-06-03a-3
      category: Information Disclosure (EventSource token leakage via URL history)
      component: SSE route token query param
      disposition: mitigate
      mitigation: short JWT TTL (15min per FOUND-01); NEVER log query string in handler middleware (no c.Request.URL.RawQuery in logs); admin UI displays a one-time clear-history warning when opening the SSE stream
    - id: T-06-03a-4
      category: Tampering (upload validation)
      component: import endpoint
      disposition: mitigate
      mitigation: enforce PermImportMaterial in middleware; MIME/XLSX magic-byte validation; sheet-name allowlist; row limit cap (default 10000) with reason on truncation
    - id: T-06-03a-SC
      category: Tampering
      component: dependency installation
      disposition: mitigate
      mitigation: excelize/v2 v2.10.1 already approved via 06-02a gate; no new install in this plan
---
<objective>
Deliver the Excel streaming import slice with SSE progress fanout and failure report download. Includes both backend (excelize StreamReader + hub + failure report) and frontend (MaterialImportView + progress bar + failure downloader) so this plan ships end-to-end demoability.

Wave 3 slice A (sibling to 06-03b). Depends on 06-01b (router stubs + api struct + main.go wiring exist). No new GORM models — reuse existing attachments for failure report storage. Append-only sentinels 10080-10083.

EventSource auth is locked to option (a): JWT in `?token=` query param (PATTERNS.md "EventSource token workaround" section). 15-min TTL mitigates URL-history exposure; handler middleware MUST NOT log query string.
</objective>
<execution_context>
@$HOME/.claude/get-shit-done/workflows/execute-plan.md
@$HOME/.claude/get-shit-done/templates/summary.md
</execution_context>
<context>
@.planning/PROJECT.md
@.planning/ROADMAP.md
@.planning/STATE.md
@.planning/phases/06-report-sched/06-RESEARCH.md §Patterns 6-7 lines 730-1214 + Assumptions Log A5/A6/A11/A12
@.planning/phases/06-report-sched/06-PATTERNS.md import assignments (paths: web/src/components/import/ImportFailureDownloader.vue — NOT FailureReportDownload.vue)
@.planning/phases/06-report-sched/06-VALIDATION.md DATA-01..03
@internal/service/attachment/upload.go (Upload signature, lines 1-80)
@internal/handler/attachment.go (multipart handler pattern, lines 73-93)
@internal/model/attachment.go (biz_type + biz_id + state=temp pattern)
@internal/service/ncr/errors.go (re-export pattern)
@internal/service/errors.go (sentinel append-only)
@internal/handler/router.go (routes already added in 06-01b)
</context>
<tasks>
<task type="auto" tdd="true">
  <name>Task 1: Implement streaming Excel import, SSE hub, and failure report (BE)</name>
<files>internal/service/import/material.go, internal/service/import/hub.go, internal/service/import/failure_report.go, internal/service/import/errors.go, internal/handler/import.go, internal/service/errors.go</files>
<read_first>internal/service/material/service.go (CRUD shape, lines 19-110); internal/service/attachment/upload.go (Upload signature, lines 1-80); internal/model/attachment.go (biz_type + state fields); internal/handler/attachment.go (multipart upload pattern, lines 73-93); internal/handler/router.go (routes already added in 06-01b); internal/service/ncr/errors.go (re-export pattern); internal/service/errors.go (sentinel append-only); .planning/phases/06-report-sched/06-RESEARCH.md §Pattern 6 lines 985-1037 (SSE hub); §Pattern DATA-01 lines 730-799 (Excel streaming); §Common Pitfalls #4 (SSE goroutine leak)</read_first>
<behavior>
- Import job processes 100 rows per batch, emits ProgressEvent after every batch, succeeds when total equals input rows
- After client close (c.Request.Context().Done()), the channel is unsubscribed and goroutine terminates (no leak)
- Materialize failure attachment when any row is rejected; failure report XLSX has row #, error reason, original values
- Formula-injection prefix applied: cell values starting with =, +, -, @, tab, CR prefixed with ' (T-06-03a-2)
</behavior>
<action>Create internal/service/import/hub.go — Hub struct { mu sync.RWMutex; subs map[uint][]chan ProgressEvent } with Subscribe/Unsubscribe/Publish. Subscribe returns a buffered chan (cap 64). Publish drops on slow subscribers via select { case ch <- ev: default: }.

Create internal/service/import/material.go — Service struct { DB *gorm.DB; Hub *Hub; AttachmentSvc *attachment.Service }. StreamMaterials(ctx, a, reader io.Reader, sheetName string, hub *Hub) (jobID uint, err error). Use excelize.OpenReader(reader) + StreamReader; flush each 100-row batch via gorm CreateInBatches; collect row-level errors; after loop, if len(errors)>0 call failure_report.go to materialize XLSX + upload via attachment service. Emit ProgressEvent after each batch. Apply T-06-03a-2 formula-injection prefix before insert.

Create internal/service/import/failure_report.go — BuildFailureReport(ctx, a, failures []RowError) (attachmentID uint, err error). Generate XLSX with headers (row#, column, value, error), one row per failure. Upload via attachment.Service.Upload with biz_type="import_task" and state="confirmed" (not temp — import task IS the biz owner).

Create internal/service/import/errors.go — re-export pattern (mirror ncr/errors.go). Append to internal/service/errors.go (preserve all existing codes including 10021-10029, 10070-10074): 10080 ImportInvalidExcel, 10081 ImportEmpty, 10082 ImportTooLarge, 10083 ImportJobNotFound. Service package MUST NOT import gin/net/http.

Create internal/handler/import.go — thin handler filling 06-01b router stubs. Endpoints: HandleImportMaterials (POST /import/materials — multipart, calls StreamMaterials then returns job_id), HandleGetImportJob (GET /import/materials/:job_id — returns status), HandleImportStream (GET /import/materials/:job_id/stream — SSE; auth via c.Query("token") parsed by authSvc.ParseJWT, fallback to Authorization header; c.Request.Context().Done() drives loop exit; 15s heartbeat; defer hub.Unsubscribe), HandleDownloadImportFailures (GET /import/materials/:job_id/failures — serves attachment bytes).</action>
<verify><automated>go test ./internal/service/import/... -run 'Test(StreamImport_Batch100|Hub_PublishSubscribe|FailureReport|FormulaInjectionPrefix)' -v && go test ./internal/handler/... -run Import -v && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...</automated></verify>
<acceptance_criteria>errors.go contains 10080-10083 contiguous codes (preserves 10020, 10054-10064, 10070-10074, 10021-10029); StreamImport emits per-batch events; failure endpoint returns downloadable attachment with XLSX content-type; handler registers POST /import/materials and GET /import/materials/:job_id/stream with EventSource auth via ?token=; handler middleware does NOT log c.Request.URL.RawQuery anywhere; service package has zero gin/net/http imports; named tests exit 0; cross-compile exits 0.</acceptance_criteria>
<done>Import backend live end-to-end. SSE stream + failure download work via API. Frontend slice in Task 2.</done>
</task>
<task type="auto">
  <name>Task 2: Build material import UI (FE) with SSE progress + failure download</name>
  <files>web/src/api/import.ts, web/src/stores/importJob.ts, web/src/views/MaterialImportView.vue, web/src/components/import/ImportProgressBar.vue, web/src/components/import/FailureReportDownloader.vue</files>
<read_first>web/src/api/ncr.ts (typed wrappers + NCR_CODES pattern); web/src/api/http.ts (ApiEnvelope type); web/src/views/MaterialListView.vue (scoped CSS pattern); web/src/components/attachment/previewers/GenericDownloadFallback.vue (download link pattern); web/src/styles/_tokens.css (lines 28-136 — use only existing vars); .planning/phases/06-report-sched/06-PATTERNS.md §importJob store + MaterialImportView + ImportProgressBar + ImportFailureDownloader assignments (canonical path ImportFailureDownloader.vue — NOT FailureReportDownload.vue per W2)</read_first>
<action>Create web/src/api/import.ts — typed wrappers: uploadMaterials(multipart FormData) → returns {job_id, total_rows}, getImportJob(jobId), downloadFailures(jobId) → blob. Add openImportStream(jobId, token, onProgress, onDone, onError) → returns cancel function. EventSource URL: `/api/v1/import/materials/${jobId}/stream?token=${encodeURIComponent(token)}` — JWT token via query per 06-01b router stub + PATTERNS.md EventSource option a. Token passed in from auth store / login.

Create web/src/stores/importJob.ts — Pinia setup store. State: currentJobId (number|null), progress ({processed, total, failed, status}). Actions: startUpload(file) (POST upload → set jobId → open SSE stream with auth token from localStorage/JWT store), closeStream() (EventSource.close()).

Create web/src/components/import/ImportProgressBar.vue — el-progress bound to props.progress. percentage = total>0 ? round(processed/total*100) : 0. status: completed→success, failed→exception, else undefined. Use --el-progress-bar-color from _tokens.css (already var(--copper-500)). NO new tokens.

Create web/src/components/import/ImportFailureDownloader.vue — link to download failures via importApi.downloadFailures(jobId). Triggers blob download. Show only when progress.status==='completed' AND progress.failed>0.

Create web/src/views/MaterialImportView.vue — el-upload with :http-request customUpload (NOT auto-upload) + accept=".xlsx,.xls". customUpload calls importJobStore.startUpload(file). Below upload: ImportProgressBar bound to store.progress. Below progress: ImportFailureDownloader bound to store.currentJobId (when applicable). Scoped CSS uses only existing _tokens.css vars. ONE-TIME clear-history warning displayed when SSE stream opens (T-06-03a-3 UI mitigation).</action>
<verify><automated>cd web && npx vue-tsc --noEmit && npm run build && go test ./internal/handler/... -run Import -v</automated></verify>
<acceptance_criteria>/import/materials route resolves to MaterialImportView; ElTableV2 / el-upload uses explicit props; EventSource URL contains ?token=<jwt> from auth store; ImportFailureDownloader path is /components/import/ImportFailureDownloader.vue (NOT FailureReportDownload.vue) per PATTERNS.md path reconciliation W2; Pinia store implements open/close lifecycle for EventSource (no snapshot/rollback needed — SSE is event-driven; W1 exception documented); clear-history warning is visible in UI when SSE stream opens; vue-tsc reports 0 errors; build exits 0.</acceptance_criteria>
<done>Material import UI live. User can upload Excel, watch live SSE progress, and download failure report. End-to-end DATA-01/02/03 demonstrable.</done>
</task>
</tasks>
<verification><automated>go test ./... && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./... && cd web && npx vue-tsc --noEmit && npm run build</automated><human-check>Upload a 1000-row XLSX, observe a smooth progress bar to 100% with no client disconnect goroutine leak (verify with `pprof` after closing tab mid-import). Close the tab mid-import and confirm the SSE channel is released (no goroutine growth). Download failure report if any rows rejected.</human-check></verification>
<success_criteria>DATA-01..03 demonstrable end-to-end: upload Excel → SSE progress 0-100% → failure report download. EventSource auth via locked option (a) — query param token — with short TTL mitigation. No goroutine leaks on client disconnect.</success_criteria>
<output>Create `.planning/phases/06-report-sched/06-03a-SUMMARY.md` when done</output>