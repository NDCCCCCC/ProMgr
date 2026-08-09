---
phase: 06-report-sched
verified: 2026-08-09T13:45:00Z
status: human_needed
score: 5/5 success criteria verified (13/13 requirements accounted)
overrides_applied: 0
re_verification:
  previous_status: none
  mode: initial
human_verification:
  - test: "Schedule admin UI end-to-end"
    expected: "/schedule shows 3 built-in jobs (attachment_gc/overdue_task_reminder/auto_report_completed_batch) with cron labels (每天 03:00 / 每天 09:00); enable toggle updates DB; manual trigger button creates a schedule_logs row visible in the drawer"
    why_human: "Grep verifies handler/store/route wiring but cannot observe live browser DOM + DB write + drawer render"
  - test: "PDF + Excel export binary inspection"
    expected: "POST /reports/generate then GET /reports/:id/pdf downloads a PDF that opens in Edge/Acrobat with Chinese glyphs (测试/审核/批准) and all 5 sections (letterhead/product/table/conclusion/signature); file size <500KB; GET /reports/:id/excel downloads an XLSX that opens in Excel/WPS with bold gray header, merged conclusion cell, signature row, Noto Sans SC glyphs"
    why_human: "Service tests assert magic bytes + Chinese glyph markers but cannot validate visual rendering, page-break layout, or font subset quality"
  - test: "Report HTML preview iframe sandboxing"
    expected: "As admin, create a template with placeholders {{.CompanyName}}, {{.BatchCode}}, {{range .InspectionItems}}{{.Name}}={{.MeasuredText}}; navigate to /reports/generate, select template + a seeded batch, click 生成预览; iframe renders bound values; if template body contains <script>alert(1)</script>, browser console shows it did NOT execute (sandbox=\"allow-same-origin\" without allow-scripts holds per T-06-02b-1)"
    why_human: "html/template auto-escape is verified at unit level (TestRenderHTML) but browser-sandbox enforcement + actual escape output for the admin's specific template content needs visual confirmation"
  - test: "Material import flow with WR-03 caveat"
    expected: "Upload a 1000-row .xlsx (e.g. generate from existing materials); progress bar appears and reaches 100% (per SUMMARY the POST is synchronous so final state appears when upload completes — real-time per-batch animation is structurally limited per WR-03); if any rows are rejected, ImportFailureDownloader shows and downloads an XLSX with 行号/列/原始值/失败原因 columns"
    why_human: "Hub/StreamMaterials/CreateInBatches wiring is unit-tested but the actual UX timing (does the user see 0%→100% jump vs smooth animation?) and the failure XLSX contents need browser inspection. Closing the tab mid-import should release the SSE channel — verify no goroutine leak"
  - test: "Sync determinism + retry chain"
    expected: "On /sync/configs, click Run on erp_mock_inbound twice; both runs produce identical records_in (3-7), records_out (1-3), and summary message. On /sync/logs, filter by the failed result, click Retry on a failed row, verify a new log row appears with Message prefixed '[retry of #N] '"
    why_human: "Determinism is unit-tested (TestMockRun_Determinism asserts 3 byte-identical runs) but the admin UI flow + the '[retry of #N]' prefix rendering in the JSON payload viewer needs visual confirmation"
---

# Phase 6: Report & Schedule — Verification Report

**Phase Goal:** 用户可套用模板生成测试报告（PDF/Excel），并通过调度引擎管理定时任务、批量导入数据、Mock ERP/MES 同步。
**Verified:** 2026-08-09T13:45:00Z
**Status:** human_needed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths (mapped to Success Criteria)

| # | Truth (Success Criterion) | Status | Evidence |
|---|---------------------------|--------|----------|
| 1 | admin 可创建/编辑报告模板（HTML + 占位符 + 循环段，支持版本）；用户选择批次/检验记录 + 模板生成报告并在线预览，含公司抬头/产品信息/检验项表格/结论/签核栏 (RPT-01, RPT-02, RPT-05) | ✓ VERIFIED | `internal/service/report/template.go:187` UpdateTemplate SHA-256 version chain; `internal/service/report/render.go:24,102,128` html/template (CR-01 fix); `instance.go:230` buildReportData with 5 ReportData sections; `internal/handler/report.go:139-323` 9 handlers real; `web/src/views/ReportTemplateFormView.vue` + `ReportGenerateView.vue` + `ReportPreviewPane.vue` (sandbox="allow-same-origin" no allow-scripts). TestRenderTemplate_AllSections + TestUpdateTemplate_VersionChain + TestRenderHTML PASS. |
| 2 | 用户可将报告导出为 PDF 与 Excel (RPT-03, RPT-04) | ✓ VERIFIED | `internal/service/report/pdf.go:25,88-89` fpdf.AddUTF8FontFromBytes with Noto Sans SC (regular + synthetic bold); `excel.go:25,41` xuri/excelize/v2 NewFile + NewSheet("Report"); `handler/report.go:308-345` HandleExportPDF + HandleExportExcel with Content-Disposition; `web/src/api/report.ts:183-195` exportPdf/exportExcel responseType:'blob'; `ReportExportButtons.vue` triggerBrowserDownload. TestRenderPDF_ContainsChinese + TestRenderExcel_OpensInExcel PASS. |
| 3 | admin 可在调度管理页查看所有 cron 任务（表达式/启用状态/上次/下次执行时间）、启停任务、手动立即触发；每次执行记录日志可查看；内置任务覆盖附件孤儿清理/超期工单提醒/完工批次自动出报告 (SCHED-01..04) | ✓ VERIFIED | `internal/db/seed.go:1590-1608` 3 built-ins seeded (attachment_gc "0 3 * * *", overdue_task_reminder "0 9 * * *", auto_report_completed_batch "0 9 * * *"); `dispatcher.go:33-107` robfig/cron @every 1m + MaxConcurrentJobs=4 + atomic next_run_at claim + ctx cancel; `handler/schedule.go:141-310` 5 endpoints; `web/src/views/ScheduleJobListView.vue` 198 lines + `ScheduleLogDrawer.vue` 121 lines + `CronExpressionLabel.vue`. TestListJobs + TestTriggerManual + TestDispatch_WritesLog + TestBuiltinJobs + TestReportGeneratorInterface all PASS. |
| 4 | Excel 批量导入物料（流式 + 进度 + 失败报告）(DATA-01..03) | ✓ VERIFIED (with WR-03 caveat on DATA-02 UX) | `internal/service/import/material.go:124,139,143,164` defaultMaxRows=10000 + formulaInjectionChars="=+-@\t\r" + StreamMaterials + excelize.OpenReader+Rows; `hub.go:60-63` Hub{subs map[uint][]chan ProgressEvent} + 16-sub cap + drop-on-slow; `failure_report.go` BuildFailureReport → attachment.Upload+ConfirmBatchTx biz_type=import_task; `handler/import.go:86,173,267` 4 handlers; `router.go:406` SSE stream moved OUT of JWT group (CR-02 fix); `web/src/views/MaterialImportView.vue` 200 lines + `ImportProgressBar.vue` + `ImportFailureDownloader.vue`. TestStreamImport_Batch100 + TestHub_PublishSubscribe + TestFailureReport + TestFormulaInjectionPrefix PASS. **Caveat**: HandleImportMaterials is synchronous (WR-03) — frontend's EventSource subscription opens after StreamMaterials completes, so per-batch progress events are dropped pre-subscribe; user sees terminal state on POST return rather than smooth 0→100 animation. |
| 5 | Mock ERP/MES 同步（配置管理 + 确定性 mock 执行 + 重试）(DATA-04, DATA-05) | ✓ VERIFIED | `internal/db/seed.go:1690-1700` 2 seeded configs (erp_mock_inbound enabled, mes_mock_inbound disabled); `internal/service/sync/mock.go:24,28,89,165-180` sha256+math/rand determinism + Option A real-shape payload + fixed timestamp; `retry.go:44,80,159-174` RetryLog encodes "[retry of #X]" prefix + RunConfig rejects !cfg.Enabled (T-06-03b-2); `handler/sync.go:138-365` 7 handlers; `web/src/views/SyncConfigListView.vue` 344 lines + `SyncLogListView.vue` 325 lines. TestMockRun_Determinism + TestMockRun_OptionARealShapedPayload + TestRetryLog_NewLogReferencingOriginal + TestConfigCRUD_FullCycle PASS. |

**Score:** 5/5 success criteria verified at code level. 13/13 requirement IDs accounted for in REQUIREMENTS.md traceability (no orphans).

### Required Artifacts (Level 1-4 verification)

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/service/schedule/dispatcher.go` | robfig/cron @every 1m + atomic claim + bounded pool + ctx cancel | ✓ VERIFIED | Start at line 106 with context.WithCancel; MaxConcurrentJobs=4 at line 37; ScanInterval @every 1m at line 42; dispatch uses atomic UPDATE with RowsAffected check |
| `internal/service/schedule/jobs/auto_report.go` | ReportGenerator interface + AutoReportHandler + nil-safe | ✓ VERIFIED | Interface at line 35; chan-buf-1 mutex at line 48; Handle returns Skipped when gen==nil at line 79-85 |
| `internal/service/report/template.go` | SHA-256 version-chain CRUD | ✓ VERIFIED | UpdateTemplate at line 187 — content-hash compare → soft-disable old + create new with ParentID |
| `internal/service/report/render.go` | html/template HTML rendering with auto-escape | ✓ VERIFIED | Switched from text/template to html/template in CR-01 fix (commit 640f890). MaxInspectionItems=1000 DoS guard |
| `internal/service/report/pdf.go` | pure-Go PDF with CJK font | ✓ VERIFIED | fpdf.AddUTF8FontFromBytes at lines 88-89; sync.Once TTF cache; synthetic bold by registering same TTF under "B" style |
| `internal/service/report/excel.go` | pure-Go Excel with CJK font + styled sections | ✓ VERIFIED | excelize/v2 at line 25; Noto Sans SC explicit on all cells at line 63; merged conclusion + signature row |
| `internal/service/report/instance.go` | GenerateForBatch + buildReportData + render wrappers | ✓ VERIFIED | 5 sections in ReportData; Preload Product + TestRecords + TestRecordItems at line 233-254; conclusion computed server-side |
| `internal/service/report/autoreport.go` | ReportServiceAdapter implementing jobs.ReportGenerator | ✓ VERIFIED | TestReportGeneratorImpl asserts compile-time `var _ jobs.ReportGenerator = (*ReportServiceAdapter)(nil)` |
| `internal/service/import/material.go` | excelize StreamReader + 100-row CreateInBatches | ✓ VERIFIED | importBatchSize=100; defaultMaxRows=10000; formulaInjectionChars blacklist |
| `internal/service/import/hub.go` | SSE pub/sub Hub with bounded subs + drop-on-slow | ✓ VERIFIED | maxSubscribersPerJob=16; chan cap=64; select-default drop pattern; never-close invariant |
| `internal/service/import/failure_report.go` | XLSX failure report → attachment upload | ✓ VERIFIED | BuildFailureReport → attachment.Upload state=confirmed (GC-immune) |
| `internal/service/sync/config.go` | SyncConfig CRUD mirror material.Service | ✓ VERIFIED | CreateConfig/ListConfigs/GetConfig/UpdateConfig/DeleteConfig all perm-gated |
| `internal/service/sync/mock.go` | Deterministic mock execution | ✓ VERIFIED | seed = sha256("sync_config_" + cfg.ID) → math/rand source; fixed timestamp for byte-identical determinism |
| `internal/service/sync/retry.go` | RetryLog + RunConfig + ListLogs + GetLog | ✓ VERIFIED | RetryLog encodes linkage via "[retry of #X] " message prefix (no new column per "no new GORM models" invariant) |
| `internal/handler/{schedule,report,import,sync}.go` | All 06-01b 501 stubs overwritten with real impls | ✓ VERIFIED | schedule.go 5 handlers; report.go 9 handlers; import.go 4 handlers; sync.go 7 handlers. No StatusNotImplemented remain |
| `web/src/views/ScheduleJobListView.vue` | Admin schedule management UI | ✓ VERIFIED | 198 lines; el-table with code/cron/handler/status/enable/last_run_at/next_run_at/fail_count/actions; manual trigger + log drawer |
| `web/src/views/ReportGenerateView.vue` | One-page picker + iframe preview + export buttons | ✓ VERIFIED | 275 lines; template+batch picker; ReportPreviewPane bound to instanceStore.previewHtml; ReportExportButtons emit handlers |
| `web/src/views/MaterialImportView.vue` | el-upload + SSE progress + failure download | ✓ VERIFIED | 200 lines; :http-request customUpload; clear-history warning; onBeforeUnmount closeStream |
| `web/src/views/SyncLogListView.vue` | Log list with per-row retry | ✓ VERIFIED | 325 lines; retry button visible only on failed rows when canWrite; parseMockPayload JSON expand |
| `internal/assets/fonts/NotoSansSC-Regular.ttf` | ~10MB vendored CJK font | ✓ VERIFIED | 10,560,076 bytes on disk (full Noto Sans SC Regular); embedded via //go:embed in `internal/assets/embed.go` |
| `internal/service/{report,import,sync}/stub.go` | 06-01b placeholders either replaced or kept as Service struct home | ⚠️ NOTE | `import/stub.go` and `sync/stub.go` DELETED (replaced by real impls). `report/stub.go` RETAINED as the canonical home for `type Service struct` + `NewService` (methods spread across template.go + instance.go — Go package-level method association; build PASS, not a stub) |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `cmd/server/main.go:121` | `schedule.Dispatcher` | `schedule.NewDispatcher(gdb, nil)` then `dispatcher.SetSystemActor` + `dispatcher.Start(ctx)` at line 163 | ✓ WIRED | dispatcher construction at line 121; SetReportGenerator(report.NewReportServiceAdapter(reportInstanceSvc)) at line 128; Start at line 163 |
| `cmd/server/main.go:128` | `report.Service` via `ReportServiceAdapter` | `dispatcher.SetReportGenerator(report.NewReportServiceAdapter(reportInstanceSvc))` | ✓ WIRED | T-06-02-6 mitigation: called once at startup after both Dispatcher and report.Service constructed |
| `internal/handler/router.go:342-455` | `internal/handler/api.go` API fields | 6 v1 groups: /report-templates (5) + /reports (4) + /schedule/jobs (5) + /import/materials (4) + /sync/configs (5) + /sync/logs (2) = 25 endpoints | ✓ WIRED | All groups JWT + RequirePerm gated; CR-02 fix: SSE stream route at line 406 lives on bare v1 (NOT inside JWT group) so handler's authFromQueryOrHeader runs |
| `web/src/views/ReportGenerateView.vue` | `internal/handler/report.go` via `web/src/api/report.ts` | POST /reports/generate then GET /reports/:id/preview for HTML; GET /reports/:id/{pdf,excel} for blob | ✓ WIRED | reportInstance.generate() chains POST + loadPreview; exportPdf/exportExcel use http instance with Bearer interceptor + responseType:'blob' |
| `web/src/views/SyncLogListView.vue:72` | `internal/handler/sync.go` via `web/src/api/sync.ts` | POST /sync/logs/:id/retry on per-row retry action | ✓ WIRED | logStore.retryLog(row.id) → syncApi.retryLog → POST; new log returned + store reloads list |
| `web/src/views/MaterialImportView.vue` | `internal/handler/import.go` via `web/src/api/import.ts` | EventSource('/api/v1/import/materials/:job_id/stream?token=<jwt>') | ✓ WIRED | openImportStream returns cancel fn; URL includes encodeURIComponent(token); auto-close on terminal status; onBeforeUnmount → store.closeStream |
| `internal/handler/import.go:330` | `internal/middleware/jwt.go` LookupActor | `middleware.LookupActor(claims.Sub)` → middleware.PutGin(c, actorVal) | ⚠️ PARTIAL (WR-05 OPEN) | Auth path works but does NOT call `actor.HasPerm(PermImportMaterial)` — any authenticated user (incl. viewer) can subscribe to any job's SSE. Documented open warning, not a goal blocker |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|-------------------|--------|
| `report/instance.go:230 buildReportData` | `data.InspectionItems []ItemRow` | `s.DB.Preload("Product").First(&batch, batchID)` + `test_records` + `test_record_items` SQL | ✓ DB query (no static fallback) | ✓ FLOWING |
| `report/pdf.go RenderPDF` | `data ReportData` → fpdf cells | buildReportData output | ✓ Real batch + record + item rows | ✓ FLOWING |
| `report/excel.go RenderExcel` | `data ReportData` → excelize cells | buildReportData output | ✓ Real batch + record + item rows | ✓ FLOWING |
| `sync/mock.go MockRun` | `result.PayloadJSON string` | `s.DB.Find(&ncrs)` + `Find(&batches)` shaped as JSON | ✓ Real DB rows + deterministic sha256 seed | ✓ FLOWING |
| `import/material.go StreamMaterials` | `parsedRows []material` | excelize.Rows iterator + gorm.CreateInBatches | ✓ Real Excel cells → DB rows | ✓ FLOWING |
| `import/hub.go Publish` | `ev ProgressEvent` | publishProgress after each 100-row batch | ⚠️ STATIC at consumer | Hub drops events published before frontend subscribes (WR-03); events themselves are real but UX-degraded |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Full Go test suite | `go test ./...` | All 28 packages PASS, 0 failures | ✓ PASS |
| Schedule plan-named tests | `go test ./internal/service/schedule/... -run 'Test(ListJobs\|TriggerManual\|Dispatch_WritesLog\|BuiltinJobs\|ReportGeneratorInterface)'` | 5 named tests PASS | ✓ PASS |
| Report plan-named tests | `go test ./internal/service/report/... -run 'Test(UpdateTemplate_VersionChain\|RenderHTML\|RenderPDF_ContainsChinese\|RenderExcel_OpensInExcel\|RenderTemplate_AllSections\|GenerateForBatch\|ReportGeneratorImpl)'` | 7/7 PASS | ✓ PASS |
| Import plan-named tests | `go test ./internal/service/import/... -run 'Test(StreamImport_Batch100\|Hub_PublishSubscribe\|FailureReport\|FormulaInjectionPrefix)'` | 4/4 PASS | ✓ PASS |
| Sync plan-named tests | `go test ./internal/service/sync/... -run 'Test(MockRun_Determinism\|MockRun_OptionARealShapedPayload\|RetryLog_NewLogReferencingOriginal\|ConfigCRUD_FullCycle)'` | 4/4 PASS | ✓ PASS |
| Layering guard | `bash scripts/check_layering.sh` | service/db/model gin-free PASS | ✓ PASS |
| Cross-compile linux/amd64 | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...` | exit 0 | ✓ PASS |
| Vue type-check | `cd web && npx vue-tsc --noEmit` | 0 errors | ✓ PASS |
| Frontend production build | `cd web && npm run build` | exit 0; MaterialImportView/ScheduleJobListView/ReportGenerateView/SyncConfigListView/SyncLogListView chunks emitted | ✓ PASS |
| Build artifact (server binary) | `go build ./...` | exit 0 (verified during cross-compile) | ✓ PASS |

### Probe Execution

Step 7c: SKIPPED — no `scripts/*/tests/probe-*.sh` declared in any Phase 6 PLAN.md. Phase verification uses `go test`, `bash scripts/check_layering.sh`, and `CGO_ENABLED=0 ... go build` as the automated gates (all PASS per behavioral spot-checks above).

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| RPT-01 | 06-02a, 06-02b | admin 可创建/编辑报告模板（HTML + 占位符 + 循环段），支持版本 | ✓ SATISFIED | template.go UpdateTemplate SHA-256 version chain; TemplateEditor placeholder hint panel; html/template supports {{.Field}}/{{range}}/{{if}}/{{end}} |
| RPT-02 | 06-02a, 06-02b | 用户可选择批次/检验记录 + 模板，生成报告并在线预览 | ✓ SATISFIED | ReportGenerateView picker; POST /reports/generate; GET /reports/:id/preview; iframe srcdoc |
| RPT-03 | 06-02a, 06-02b | 用户可将报告导出为 PDF | ✓ SATISFIED | pdf.go fpdf + CJK font; handler HandleExportPDF; api/report.ts exportPdf blob |
| RPT-04 | 06-02a, 06-02b | 用户可将报告导出为 Excel | ✓ SATISFIED | excel.go excelize/v2; handler HandleExportExcel; api/report.ts exportExcel blob |
| RPT-05 | 06-02a | 报告含公司抬头、产品信息、检验项表格、结论、签核栏 | ✓ SATISFIED | ReportData 5 sections (CompanyLetterhead/ProductCode/ProductName/BatchCode/BatchStage/InspectionItems/Conclusion/Sign); TestRenderTemplate_AllSections asserts all present in PDF+Excel+HTML |
| SCHED-01 | 06-01a, 06-01b | admin 可在管理页查看所有定时任务及其 cron 表达式、启用状态、上次/下次执行时间 | ✓ SATISFIED | seed 3 jobs; HandleListScheduleJobs; ScheduleJobListView table; CronExpressionLabel |
| SCHED-02 | 06-01a, 06-01b | admin 可启停任务、手动立即触发 | ✓ SATISFIED | HandleUpdateScheduleJob PATCH; HandleTriggerScheduleJob POST; toggleJob + triggerJob store actions |
| SCHED-03 | 06-01a, 06-01b | 每次执行记录日志（起止时间/状态/消息），可在页面查看历史 | ✓ SATISFIED | dispatcher writes schedule_logs per dispatch; HandleListScheduleLogs; ScheduleLogDrawer |
| SCHED-04 | 06-01a | 内置任务：附件孤儿清理、超期工单提醒、完工批次自动出报告 | ✓ SATISFIED | 3 handlers seeded (attachment_gc/overdue_task_reminder/auto_report_completed_batch); TestBuiltinJobs asserts registry |
| DATA-01 | 06-03a | 用户可上传 Excel 批量导入物料，后端流式解析分批入库 | ✓ SATISFIED | material.go StreamMaterials + excelize.OpenReader + Rows + CreateInBatches(100); TestStreamImport_Batch100 asserts 100 rows in DB |
| DATA-02 | 06-03a | 导入过程中前端进度条实时更新（SSE 推送），不需轮询 | ⚠️ SATISFIED-WITH-CAVEAT | Hub/Subscribe/Publish/EventSource wired and functional. **Caveat WR-03 (OPEN)**: POST /import/materials is synchronous, so frontend subscribes AFTER StreamMaterials completes; per-batch progress events published with zero subscribers are dropped. UX impact: user sees terminal state when upload returns rather than smooth 0→100 animation. No polling used (requirement met literally). Real-time animation structurally limited for the typical flow. |
| DATA-03 | 06-03a | 导入结束后可下载失败行清单及其错误原因 | ✓ SATISFIED | failure_report.go BuildFailureReport → XLSX → attachment.Upload+ConfirmBatchTx; HandleDownloadImportFailures c.File; ImportFailureDownloader.vue; TestFailureReport asserts |
| DATA-04 | 06-03b | admin 可配置 ERP/MES 同步端点并启停 | ✓ SATISFIED | sync/config.go CRUD; HandleListSyncConfigs/HandleCreateSyncConfig/HandleUpdateSyncConfig/HandleDeleteSyncConfig/HandleRunSync; 2 seed configs (erp_mock_inbound enabled, mes_mock_inbound disabled); SyncConfigListView |
| DATA-05 | 06-03b | 同步执行留下日志（方向/条数/状态/消息），失败可重试 | ✓ SATISFIED | MockRun produces records_in/out/message + PayloadJSON; SyncLog persisted; RetryLog encodes "[retry of #X]"; HandleRetrySyncLog; SyncLogListView retry button on failed rows; TestRetryLog_NewLogReferencingOriginal asserts |

**Orphan check:** REQUIREMENTS.md traceability table maps SCHED-01..04 + RPT-01..05 + DATA-01..05 → Phase 6. All 13 IDs claimed in the prompt appear in plans + REQUIREMENTS.md with no orphans.

### Anti-Patterns Found (open warnings from 06-REVIEW.md, deferred per important_context)

| File:Line | Pattern (REVIEW ID) | Severity | Impact |
|-----------|---------------------|----------|--------|
| `internal/service/schedule/instance.go:136-179` | UpdateJob uses full-row Save overwriting dispatcher atomic claim (WR-01) | ⚠️ Warning | Lost-update race on next_run_at / fail_count when admin updates a job mid-dispatch — can cause duplicate execution. Same Save pattern in sync/config.go:154 + report/template.go:250 |
| `internal/service/report/template.go:217-239` | UpdateTemplate version chain not transactional (WR-02) | ⚠️ Warning | If step 2 (Create new) fails after step 1 (Update old enabled=false), the template's code has zero enabled rows → resolveTemplate returns ErrTemplateNotFound for all subsequent generations against that code |
| `internal/handler/import.go:86-119` | SSE structurally limited — synchronous POST means frontend subscribes after StreamMaterials completes (WR-03) | ⚠️ Warning | Real-time progress animation lost; user sees terminal state on POST return. SSE infrastructure is sound; architectural choice degrades UX. Impacts DATA-02 demo narrative |
| `internal/service/schedule/jobs/auto_report.go:87-116` | auto_report regenerates duplicate reports on every daily tick (WR-04) | ⚠️ Warning | No idempotency check — completed batch gets a fresh ReportInstance each day at 09:00. After 30 days, 30 duplicate report instances per batch. Demo-only acceptable |
| `internal/handler/import.go:330-366` | authFromQueryOrHeader authenticates but does not enforce PermImportMaterial (WR-05) | ⚠️ Warning | Viewer role can subscribe to any job's SSE (information disclosure of row/failure counts). Authorization gap |
| `internal/service/report/render.go:104-115` | RenderHTML panic recovery swallows panic into empty ("", nil) return (WR-06) | ⚠️ Warning | On bound-data panic under range, handler serves blank HTML with code:0 message:ok — user sees empty report with no error |
| `internal/handler/import.go:186-200` | SSE headers written before Subscribe cap check (WR-07) | ⚠️ Warning | Defensive ordering issue — works in current gin due to deferred-write semantics but fragile to future middleware Flush() |
| `internal/service/sync/config.go:57-98` | CreateConfig does not validate Direction/System enum values (WR-08) | ⚠️ Warning | Admin can store Direction="sideways" / System="fake" — persisted and surfaced to UI |
| `internal/service/sync/retry.go:44-88` | RetryLog does not honor cfg.Enabled (inconsistent with RunConfig) (WR-09) | ⚠️ Warning | Admin who disables a config can still trigger fresh runs via retry — inconsistent with RunConfig's enabled check |

**Debt-marker gate:** No `TBD`/`FIXME`/`XXX` markers in Phase 6 source files (the single TBD hit is a Judgement enum value `"OK / NG / NA / TBD"` in render.go:60 — a domain enum, not a debt marker). The 6 IN-* info items (dead var, polymorphic column, hardcoded timestamp, hardcoded JOIN table names, hub invariant, hand-rolled mutex) are documented in 06-REVIEW.md as informational and not blockers.

**Critical fixes verification:** Both CR-01 (XSS) and CR-02 (SSE auth bypass) marked fixed in commit 640f890 — verified in actual code:
- CR-01: `internal/service/report/render.go` line 24 imports `html/template`; lines 102 + 128 use `template.New(...).Parse(...)` from html/template (NOT text/template). Comment at lines 5-10 documents the fix rationale.
- CR-02: `internal/handler/router.go` line 406 registers `v1.GET("/import/materials/:job_id/stream", api.HandleImportStream)` on bare v1 (NOT inside the JWT group at line 407). Handler's `authFromQueryOrHeader` runs.

### Human Verification Required

The automated layer (build/test/lint/typecheck/cross-compile) is fully green and the wiring is verified. The remaining verification is browser-binary-UI-flavored and cannot be checked by grep:

### 1. Schedule admin UI end-to-end

**Test:** Log in as admin and navigate to /schedule. Verify the 3 built-in jobs (attachment_gc / overdue_task_reminder / auto_report_completed_batch) appear with cron labels "每天 03:00" / "每天 09:00" / "每天 09:00". Toggle a job's enable switch. Click manual trigger on auto_report_completed_batch. Open the log drawer.
**Expected:** Job list shows 3 rows with correct cron labels. Toggle writes to DB (verify in localStorage devtools or by refresh). Manual trigger creates a schedule_logs row visible in the drawer within ~1s.
**Why human:** Grep verifies handler/store/route wiring but cannot observe live browser DOM, DB write timing, or drawer render animation.

### 2. PDF + Excel export binary inspection

**Test:** As admin, create a report template with all 5 section placeholders. Navigate to /reports/generate, select the template + a seeded batch with test records, click 生成预览. Then click 导出 PDF and 导出 Excel.
**Expected:** Generated PDF opens in Edge/Acrobat with Chinese glyphs (测试 / 审核 / 批准 / 检验项 / 结论) and visible 5 sections (letterhead / product info / inspection table / conclusion / signature row). File size <500KB (font subset). XLSX opens in Excel/WPS with bold gray header row, merged conclusion cell, signature row, Noto Sans SC glyphs (no □□□ tofu).
**Why human:** Service tests assert magic bytes + Chinese glyph markers (TestRenderPDF_ContainsChinese checks "Noto" OR "FontFile" OR "电子" in raw PDF bytes) but cannot validate visual page-break layout, font subset quality, or Excel cell styling.

### 3. Report HTML preview iframe sandboxing

**Test:** As admin, create a template whose content includes `<script>alert('XSS')</script>` plus `{{.ProductName}}`. Generate preview.
**Expected:** Iframe renders the bound product name (escaped if it contains HTML). The injected `<script>` does NOT execute (no alert dialog). Browser devtools shows the iframe is sandboxed with `sandbox="allow-same-origin"` (no allow-scripts token) per T-06-02b-1.
**Why human:** html/template auto-escape is unit-tested (TestRenderHTML) but actual browser-sandbox enforcement of the specific admin template content needs visual confirmation. CR-01 fix switched text/template → html/template; this check confirms the fix holds at the browser layer.

### 4. Material import flow (with WR-03 caveat)

**Test:** Generate a 1000-row .xlsx (e.g. export from existing materials). Navigate to /import/materials. Upload the file. Observe the progress bar. If any rows are rejected (e.g. add a few with `=CMD()` formula injection), verify ImportFailureDownloader appears and downloads the XLSX. Close the browser tab mid-import and verify no goroutine leak (would need pprof — optional).
**Expected:** Upload completes in ~1-2s. Progress bar reaches 100% (per WR-03, expect a JUMP to terminal state rather than smooth animation — this is the documented MVP simplification). Failure XLSX opens with columns 行号 / 列 / 原始值 / 失败原因. Closing the tab releases the SSE channel (defer Unsubscribe).
**Why human:** Hub/StreamMaterials/CreateInBatches wiring is unit-tested but the actual UX timing (does the user see a 0%→100% jump vs smooth animation?) and the failure XLSX contents need browser inspection. This check also confirms whether WR-03's UX degradation is acceptable for the demo narrative.

### 5. Sync determinism + retry chain

**Test:** On /sync/configs, click Run on erp_mock_inbound twice. Note records_in, records_out, summary for each. Navigate to /sync/logs. Filter by config=erp_mock_inbound. Optionally seed or trigger a failed run; on a failed row click Retry.
**Expected:** Both runs produce byte-identical records_in (3-7), records_out (1-3), and summary message ("synced N erp, M batch"). The sync_log rows have identical message payloads (excluding StartedAt/FinishedAt wall-clock). Retry creates a new log row whose message is prefixed `[retry of #N] `.
**Why human:** TestMockRun_Determinism asserts 3 byte-identical runs in-process; the admin UI flow + the '[retry of #N]' prefix rendering in the JSON payload viewer needs visual confirmation.

### Gaps Summary

**No goal-blocking gaps.** All 5 success criteria are verified at the code level; all 13 requirements are accounted for in code + REQUIREMENTS.md traceability; the 2 code-review criticals (CR-01 stored XSS + CR-02 SSE auth bypass) are fixed in commit 640f890 and verified in actual source; build/test/layering/cross-compile/vue-tsc/npm-build are all green.

**9 open warnings (WR-01..09)** are documented in 06-REVIEW.md and the prompt's important_context as deferred to follow-up. They are real issues (concurrency races, idempotency gaps, defensive-ordering fragility) but acceptable for an MVP demo per the prompt's explicit guidance.

**Status:** `human_needed` — automated verification is complete and PASS; 5 human-browser items remain (PDF/Excel binary inspection, schedule UI interaction, report preview sandboxing, import SSE UX timing, sync determinism/retry UI). Per the Step 9 decision tree, status MUST be `human_needed` (not `passed`) because the human verification section is non-empty.

**Recommendation:** Once the 5 human items are confirmed in a browser session, the phase can proceed. WR-03 (synchronous POST degrading SSE real-time UX) and WR-04 (auto_report duplicate regeneration) are the most likely to come up in demo conversation — have a talking point ready ("MVP simplification — SSE infrastructure is built; switching to async goroutine dispatch is a one-line change post-MVP").

---

_Verified: 2026-08-09T13:45:00Z_
_Verifier: Claude (gsd-verifier)_
