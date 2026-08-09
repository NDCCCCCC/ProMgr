# Phase 6: Report/Sched — Research

**Researched:** 2026-08-09
**Domain:** Report templates (HTML→PDF/Excel) + Scheduled tasks (DB-scanned cron) + SSE-driven Excel batch import + Mock ERP/MES sync
**Confidence:** MEDIUM-HIGH

- **HIGH** on: Phase 1-5 invariants (layering, RBAC, envelope, route order, BaseModel, attachment polymorphic, NCR state machine, Required-fields validation), 6 forward-declared models (ReportTemplate/Instance, ScheduleJob/Log, SyncConfig/Log) already built in Phase 1, cron architecture already locked in `internal/model/schedule.go` comment, existing sentinel numbering (10001-10064 taken, 10020 RPT-prefix exists with `CodeReportTemplateOld`), excelize v2.10+ Go 1.24 compatible.
- **MEDIUM** on: PDF library choice (three pure-Go candidates analysed, no benchmark data local), `text/template` adequacy for `{{placeholder}}` + loop sections (HTML→PDF path coupling), SSE heartbeat/reconnect semantics in Gin without a 3rd-party helper, frontend Vue SSE consumer (EventSource vs fetch + ReadableStream).
- **LOW** on: any web-search/news-current info — environment is firewalled from external fetches; library info below is reasoned from project-locked CONTEXT/CLAUDE.md, training data, and version checks; **all new Go modules (qax-os/excelize/v2, johnfercher/maroto/v2, signintech/gopdf) carry `[ASSUMED]` provenance until verified at `go mod tidy` time** (slopcheck unavailable; see Package Legitimacy Audit).

**Primary recommendation:** 3-wave execute plan (schedule + Excel-import skeleton → RPT templates + PDF/Excel export → Mock ERP/MES + UI integration + verify). Each wave appends only to owned files. **The single biggest technical fork is the PDF render path** — this plan commits to a **structured-data template driving programmatic PDF drawing** (maroto/v2 or go-pdf/fpdf with Noto Sans SC TTF embedded), not a true HTML→PDF conversion. Online preview (RPT-02) renders HTML in the browser via `v-html`/iframe; PDF export (RPT-03) is a separate server-side render. This gives us a true preview/PDF parity without requiring a pure-Go HTML renderer (which would be a research-grade dependency).

---

## User Constraints (no CONTEXT.md — discuss-phase skipped)

**CRITICAL**: No `06-CONTEXT.md` exists. The user chose to proceed without a design-decisions artifact. This research MUST compensate by presenting candidate options with comparison tables and a RECOMMENDED default for each major fork. Decisions marked **[RECOMMENDED]** are safe defaults the planner may adopt; decisions marked **[NEEDS USER SIGN-OFF]** genuinely require user input before plan execution.

### Locked Decisions (from CLAUDE.md, ROADMAP.md, STATE.md — non-negotiable)

| # | Decision | Source |
|---|----------|--------|
| L-1 | Go 1.24 + Gin + GORM + glebarez/sqlite (pure-Go) + golang-jwt/v5 + swaggo | CLAUDE.md §Critical Constraint |
| L-2 | **CGO_ENABLED=0** — NO cgo deps; single binary via `//go:embed all:web/dist`; cross-compile Windows→linux/amd64 | CLAUDE.md §Critical Constraint |
| L-3 | DB via GORM abstraction (must keep MySQL-switchable — change Dialector only) | CLAUDE.md §Critical Constraint |
| L-4 | `internal/service` MUST NOT import `gin/net/http` (CI grep gate `scripts/check_layering.sh`) | STATE.md invariant #4 |
| L-5 | All 6 forward-declared models (ReportTemplate, ReportInstance, ScheduleJob, ScheduleLog, SyncConfig, SyncLog) already exist in `internal/model/{report,schedule,sync}.go`; Phase 6 only adds columns / wiring | STATE.md D-08/D-09 forward-declares |
| L-6 | **Cron architecture already locked**: `robfig/cron` ONLY fires `@every 1m`; truth lives in `schedule_jobs` table; scanner reads `NextRunAt` and dispatches. (RESOLVES STATE.md open question #3) | `internal/model/schedule.go` line 28-29 |
| L-7 | `schedule_jobs.Status` already enum: `enabled` / `disabled`; `JobRunResult` enum: `success` / `failed` / `skipped` | `internal/model/schedule.go` |
| L-8 | `sync_configs.Direction` enum: `inbound` / `outbound`; `SyncLog.Result` enum: `success` / `partial` / `failed` | `internal/model/sync.go` |
| L-9 | `CodeReportTemplateOld = 10020` already reserved for RPT sentinels; next free segments after 10064 (NCR) | `internal/service/errors.go` line 26 |
| L-10 | Frontend stack: Vue 3 + TS + Vite + Element Plus + Pinia + ECharts + vuedraggable@next + vue-pdf-embed + SheetJS (xlsx@0.18.5) | CLAUDE.md §Frontend Stack |
| L-11 | `internal/handler/router.go` MUST preserve 5-step route order: API→Swagger→/uploads→/assets→NoRoute | STATE.md invariant #1 |
| L-12 | New endpoints append to existing groups; shared files (main.go, api.go, router.go, migrate.go, rbac.go, seed.go) are **append-only** | STATE.md D-27 / Phase 4-5 PATTERNS |
| L-13 | Phase 5 NCR service is the source of NCR data for auto-report task (SCHED-04 — completed batch auto-report generation) | ROADMAP.md dependency |
| L-14 | Phase 4 `attachment.RunGC(ctx, a)` MUST be reused by SCHED-04 built-in task #1 (attachment orphan GC) | Phase 4 PATTERNS §`gc.go` |
| L-15 | Phase 5 NCR model fields (`Ncr`, `NcrStep`, `NcrCause`, `NcrIcaScope`, `NcrTeamMember`) are the data source for report templates of type `ncr` | `internal/model/ncr.go` |
| L-16 | Frontend paginates via shared `PageData<T>` envelope; API errors via `ApiEnvelope.code != 0`; `v-perm` directive for buttons | `web/src/api/http.ts` |

### Claude's Discretion (research presents options + RECOMMENDED)

| # | Fork | Recommendation |
|---|------|----------------|
| C-1 | PDF library choice (RPT-03) — **THE biggest fork** | **[RECOMMENDED]** `go-pdf/fpdf` v1.x (pure-Go, stable CJK font support via `AddUTF8Font`, table primitives via `CellFormat`/`MultiCell`); alternative `johnfercher/maroto/v2` for grid-style layouts |
| C-2 | Template engine (RPT-01) | **[RECOMMENDED]** Structured-data template + `text/template` for HTML preview; render via `text/template` for preview (RPT-02) and explicit cell drawing for PDF (RPT-03) |
| C-3 | Template versioning (RPT-01 "支持版本") | **[RECOMMENDED]** Insert-new-row pattern: `Version` + `ParentID` + `TemplateHash` columns already exist in `report_templates`; soft-deprecate old instead of overwriting |
| C-4 | HTML preview (RPT-02) | **[RECOMMENDED]** Server-side `text/template` (HTML string) → `<iframe srcdoc>` / `v-html` in Vue; debounce render; client never calls PDF library |
| C-5 | Excel export (RPT-04) | **[RECOMMENDED]** `qax-os/excelize/v2` (already in `internal/model` lore, NOT yet in go.mod) — `excelize.NewFile()` + `SetCellValue` + `SaveAs` per sheet |
| C-6 | SSE progress (DATA-02) | **[RECOMMENDED]** Gin `c.Writer` + `http.Flusher` type-assert + `c.Request.Context().Done()` for cancel; 15s keepalive comment; `event: progress` + `data: {json}` |
| C-7 | Excel streaming (DATA-01) | **[RECOMMENDED]** `excelize.StreamReader` + batch insert (every 100 rows = 1 GORM tx). Reuse attachment's MIME whitelist; reject `application/x-ole-storage` (legacy .xls) |
| C-8 | Failure-row export (DATA-03) | **[RECOMMENDED]** Bundle failed rows + reason into a `failure_report_id` saved as temp attachment (`POST /attachments` → state=temp, then `ConfirmBatchTx` with biz_type=import_task at task end) |
| C-9 | Cron dispatcher design | **[RECOMMENDED]** 1m robfig tick → `SELECT * FROM schedule_jobs WHERE status='enabled' AND NextRunAt <= NOW()` → loop dispatcher → single-tx `UPDATE NextRunAt` BEFORE handler call (handler errors don't poison next run) |
| C-10 | System actor for cron | **[RECOMMENDED]** Construct `actor.Actor{UserID: 0, Role: model.RoleAdmin, Perms: <all>}` (read-only seed list) — bypasses per-perm checks; RunGC's `PermAttachmentGC` satisfied |
| C-11 | Manual trigger (SCHED-02) | **[RECOMMENDED]** `POST /api/v1/schedule/jobs/:id/trigger` → run handler synchronously in goroutine; log status + duration; return 202 Accepted |
| C-12 | Overdue-task reminder (SCHED-04 builtin #2) | **[RECOMMENDED]** Daily-scoped cron: `TestTask` with `is_terminal=false` AND `due_at < NOW()` AND `is_blocked=false` → append row to `notification_feed` (Phase 6 may add table) OR log to `schedule_logs` only (simpler) |
| C-13 | Auto-report trigger (SCHED-04 builtin #3) | **[RECOMMENDED]** Daily check: `Batch` with `status='completed'` AND no `ReportInstance.BatchID = X` in last 30d → generate default test report |
| C-14 | ERP/MES Mock data (DATA-04) | **[RECOMMENDED]** Two seeded `sync_configs` (ERP inbound / MES outbound) with deterministic UUIDs; mock client returns canned data on `POST /api/v1/sync/run/:id` (no real network) |
| C-15 | Sync retry (DATA-05) | **[RECOMMENDED]** `POST /api/v1/sync/logs/:id/retry` → re-execute the same endpoint config; do NOT auto-retry (admin explicit) |
| C-16 | NextRunAt on first enable (STATE.md open question #3) | **[RECOMMENDED]** Compute via `cron.ParseStandard(spec).Next(time.Now())` ON enable (not at registration). For manual trigger: don't change NextRunAt — call `handler.Jobs[i]()` synchronously and append `schedule_logs` row |
| C-17 | Permission codes for Phase 6 | **[RECOMMENDED]** 7 new codes: `report:read`, `report:write`, `report:generate`, `schedule:read`, `schedule:write`, `import:material`, `sync:read`, `sync:write` (8 codes; consolidates 5 sub-perms into 3: report:read/write/generate, schedule:read/write, sync:read/write) — see §RBAC table |
| C-18 | Frontend SSE consumer | **[RECOMMENDED]** Native `EventSource` (auto-reconnect built-in) for progress; falls back to `axios.get` with `responseType: 'stream'` only if EventSource fails (e.g., POST needed) |
| C-19 | Material-table render for failure report | **[RECOMMENDED]** Render in `el-table` with `el-empty` for empty; max 5000 rows shown, full export by attachment download |

### Deferred Ideas (OUT OF SCOPE — refer to ROADMAP §"Out of Scope")

- Real ERP/MES webhooks — Mock only (DATA-04/05 is the contract demo)
- Email / IM notifications for overdue tasks — log-only in `schedule_logs`; UI history only
- Visual drag-and-drop report template editor — text editor + {{placeholder}} + loop syntax (RPT-01) only
- WebSocket multi-client pub/sub for live import progress (single-client SSE is sufficient)
- Outro: full crypto auth for ERP endpoints (Mock uses no auth)
- Custom cron parser (e.g., 6-field with seconds) — use `cron.ParseStandard` 5-field; documented limitation
- Time-zone-aware cron (everything is server local time; documented)
- Multi-tenant-per-sync-endpoint — single-tenant; documented
- AI-generated executive summary in report — fixed structured sections only

---

## Phase Requirements

| ID | Description (REQUIREMENTS.md §报告/§调度/§数据导入) | Research Support |
|----|------------------------------------------------------|------------------|
| **RPT-01** | admin 可创建/编辑报告模板（HTML + 占位符 + 循环段），支持版本 | C-2/C-3 + `report_templates.{Version, ParentID, TemplateHash}` already in model; `text/template` + Front-matter JSON loop sections |
| **RPT-02** | 用户可选择批次/检验记录 + 模板，生成报告并在线预览 | C-4 + RPT view consumes `RenderTemplate(template, data) → HTML` via `text/template`; `<iframe srcdoc />` / `v-html` |
| **RPT-03** | 用户可将报告导出为 PDF | C-1 + `go-pdf/fpdf` + Noto Sans SC TTF embedded; explicit cell drawing drives structured layout |
| **RPT-04** | 用户可将报告导出为 Excel | C-5 + `excelize.NewFile()` + `SetCellValue` + `SaveAs`; reuse sheet structure across templates |
| **RPT-05** | 报告含公司抬头、产品信息、检验项表格、结论、签核栏 | Embedded as named sections in template; loop section `{{range .inspection_items}}` |
| **SCHED-01** | admin 可在管理页查看所有定时任务及其 cron 表达式、启用状态、上次/下次执行时间 | `GET /api/v1/schedule/jobs` → `ScheduleJob` rows + `LastRunAt`/`NextRunAt` |
| **SCHED-02** | admin 可启停任务、手动立即触发 | `PATCH /api/v1/schedule/jobs/:id` (status: enabled/disabled) + `POST /api/v1/schedule/jobs/:id/trigger` |
| **SCHED-03** | 每次执行记录日志（起止时间/状态/消息），可在页面查看历史 | `ScheduleLog` rows; `GET /api/v1/schedule/jobs/:id/logs?page=` |
| **SCHED-04** | 内置任务：附件孤儿清理、超期工单提醒、完工批次自动出报告 | Three `schedule_jobs` rows with handler="attachment_gc" / "overdue_task_reminder" / "auto_report_completed_batch" |
| **DATA-01** | 用户可上传 Excel 批量导入物料，后端流式解析分批入库 | `POST /api/v1/import/materials` (multipart) → `excelize.OpenReader` + `StreamReader` |
| **DATA-02** | 导入过程中前端进度条实时更新（SSE 推送），不需轮询 | `GET /api/v1/import/materials/:job_id/stream` (SSE) — see C-6 + C-18 |
| **DATA-03** | 导入结束后可下载失败行清单及其错误原因 | `GET /api/v1/import/materials/:job_id/failures` → attachment download (C-8) |
| **DATA-04** | admin 可配置 ERP/MES 同步端点并启停 | `sync_configs` CRUD; `POST /api/v1/sync/run/:id` mock execution |
| **DATA-05** | 同步执行留下日志（方向/条数/状态/消息），失败可重试 | `sync_logs` rows; `POST /api/v1/sync/logs/:id/retry` (C-15) |

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|---|---|---|---|
| Report template CRUD + version chain | `internal/service/report` (pure Go) + `internal/handler/report.go` | `text/template` parses content at service layer; HTML preview string returned, never raw file | service layer holds template engine + version logic; handler stays thin |
| Report PDF rendering | `internal/service/report/pdf` (pure Go) | `go-pdf/fpdf` or `maroto/v2`; embeds Noto Sans SC TTF (binary blob in `internal/assets/`) | pure-Go library mandated by CGO_ENABLED=0; standalone binary embed avoids runtime font fetch |
| Report Excel rendering | `internal/service/report/excel` (pure Go) | `excelize/v2`; `NewFile()` + `SetCellValue` + `SaveAs` to `os.WriteFile` | same library used for DATA-01 streaming; reuse prior experience |
| Cron dispatcher | `internal/service/schedule/dispatcher.go` (pure Go) | `robfig/cron.OnlyTick(every=1m)` + `SELECT schedule_jobs WHERE NextRunAt <= NOW()` + loop | service-layer; runs in `main.go` between `LoadActorCache` and `ListenAndServe` |
| Built-in task handlers | `internal/service/schedule/jobs/*.go` (pure Go) | `attachment_gc.go` wraps `attachment.RunGC`; `overdue_task_reminder.go` queries `test_tasks`; `auto_report.go` wraps `report.GenerateForBatch` | same `JobHandler` interface; each is a small adapter |
| Excel import streaming | `internal/service/import/stream.go` (pure Go) | `excelize.StreamReader` + 100-row batch + GORM `CreateInBatches`; in-memory progress `sync.Map[uint]int` | service-layer; progress emitted via SSE hub |
| SSE progress hub | `internal/service/import/hub.go` (pure Go) | `sync.Map[jobId]*JobChannel`; subscribers register via `Subscribe(jobId) chan ProgressEvent` | service-layer; handler `c.Stream(...)` reads from channel |
| ERP/MES Mock execution | `internal/service/sync/mock.go` (pure Go) | reads `sync_configs`; generates deterministic mock data (no real HTTP); computes `records_in`/`records_out` counts | service-layer; admin can re-run from logs |
| System actor for cron | `actor.Actor{UserID:0, Role:RoleAdmin, Perms: AllPermCodes-as-set}` | constructed in `main.go` after `LoadActorCache`; passed to dispatcher | `RunGC` requires `PermAttachmentGC`; system actor satisfies |
| RBAC expansion | `internal/model/rbac.go` append (8 codes) | seed.go appends `permDescriptions`; engine reloads on startup | startup re-load makes new perms live immediately |
| HTTP handlers all | `internal/handler/{report,schedule,import,sync}.go` | DTO + envelope + `writeXxxError` mapping sentinel code | follows Phase 4-5 handler pattern verbatim |
| Frontend report template mgmt | `web/src/views/ReportTemplateListView.vue` + `ReportTemplateFormView.vue` | uses `useReportTemplateStore` Pinia setup | mirrors MaterialFormView template UX |
| Frontend report generation | `web/src/views/ReportGenerateView.vue` | template picker + batch/test-record picker + iframe preview + Export PDF/Excel buttons | one-page flow |
| Frontend schedule mgmt | `web/src/views/ScheduleJobListView.vue` | job list + cron expression display + enable toggle + manual trigger + log drawer | reuses `el-table` from Phase 5 NCR |
| Frontend SSE consumer | `web/src/views/MaterialImportView.vue` | `EventSource` with auto-reconnect; progress bar; failures download link | native browser SSE |
| Frontend sync mgmt | `web/src/views/SyncConfigListView.vue` | config CRUD + run button + log table with retry | minimal admin view |

**Key insight**: this phase is **two-tier at the boundary**: (a) the dispatcher + sync model + scheduler extras are startup-wired into `main.go` (between `LoadActorCache` and `ListenAndServe`); (b) the report rendering libraries are pure-Go sub-packages invoked from the report service. The only HTTP-tier addition is SSE handler + standard handlers. Plus a new directory for built-in job handlers.

---

## Summary

Phase 6 is the most technically dense phase of the project because it stretches across 6 domains (RPT/SCHED/DATA × 14 REQ) and three non-trivial libraries (PDF / Excel / cron). The good news: Phase 1 already forward-declared all 6 models and locked the cron architecture in `internal/model/schedule.go`, so the schema work is largely `AutoMigrate` only. The remaining work is wiring + service-layer + 3 new libraries.

**The PDF fork is the most consequential decision.** Because CGO_ENABLED=0 + single-binary rules out chromedp and wkhtmltopdf, we are constrained to pure-Go PDF libraries. Of the three candidates `go-pdf/fpdf`, `johnfercher/maroto/v2`, and `signintech/gopdf`, all three are pure-Go and support CJK via `AddUTF8Font` / `AddUTF8FontByReader`. **`go-pdf/fpdf` is the safest pick** because (a) it's the most actively maintained lineage (v1.x 2024-2025 ongoing), (b) the low-level `CellFormat`/`MultiCell` API gives us full control over the structured layout RPT-05 needs (company letterhead / product info / inspection table / conclusion / sign-off), (c) we already vendored Noto Sans SC (`web/public/fonts/NotoSansSC-Regular.woff2` 1.1MB) — we add the TTF binary under `internal/assets/` (vendored, SIL OFL). `maroto/v2` is the alternative if we want a grid-like Bootstrap-style layout — but its release cadence has been slower and v2 grid API is younger.

**The template engine is the next fork.** The requirement says "HTML + 占位符 + 循环段". The cleanest approach is **structured-data template** (we store a simple JSON spec: `{"sections": [{"type": "header", "text": "..."}, {"type": "table", "columns": [...], "rows": "..."}]}`) and let the rendering engine draw structured cells. This guarantees PDF and Excel parity AND lets the HTML preview share the same data binding. We **do not** try to render real HTML→PDF (no pure-Go HTML renderer exists that's worth the dependency).

**The cron architecture is locked** (model/schedule.go line 28 already comments on it: `robfig/cron` only fires `@every 1m`, truth lives in `schedule_jobs.NextRunAt`). We just need to implement the dispatcher and the 3 built-in tasks. The scheduler is a small adapter over `robfig/cron`; treating each `ScheduleJob.Handler` string as a key into a registry (`attachment_gc`, `overdue_task_reminder`, `auto_report_completed_batch`) keeps the design simple.

**The SSE import progress is straightforward** Gin + `http.Flusher` + `c.Request.Context().Done()`. The trick is the import job must run in a goroutine and write to a `chan ProgressEvent`; the SSE handler reads from the channel until EOF or client disconnect. Combine with `excelize.StreamReader` for the actual parsing — all standard library patterns.

**The Mock ERP/MES is the simplest** — register 2 endpoints in `sync_configs`, generate deterministic data on `POST /sync/run/:id`, log to `sync_logs`. The `sync` table is already there; the service is the only new code.

**Sentinel numbering**: 10001-10015 (board), 10020 (RPT template old, pre-reserved), 10030-10033 (DSL/material), 10040-10042 (attachment), 10050-10053 (testrecord), 10054-10064 (NCR). Phase 6 opens:
- RPT: 10021-10029 (8 codes available; RPT-01..05 needs 5-6 sentinels)
- SCHED: 10070-10079 (10 codes; SCHED-01..04 needs 3-4)
- DATA: 10080-10099 (32 codes; DATA-01..05 needs 4-5)

**NEW deps**: `github.com/qax-os/excelize/v2` (Excel read + write), `github.com/go-pdf/fpdf` (PDF generation). Total: 2 new Go modules, 0 new npm packages (SSE uses native `EventSource`; HTML preview uses `v-html`).

**Risk**: 2 new Go modules is the minimum possible; both are pure-Go; neither pulls in cgo trigger deps. `excelize` is widely used (1B+ downloads); `go-pdf/fpdf` is the maintained fork of the original `jung-kurt/gofpdf`. Slopcheck is unavailable in this environment, so all `go get` of new deps must be gated behind a `checkpoint:human-verify` task in the planner.

**UI**: Phase 6 has 6 new top-level views (`ReportTemplateListView`, `ReportTemplateFormView`, `ReportGenerateView`, `ScheduleJobListView`, `MaterialImportView`, `SyncConfigListView`). All reuse `_tokens.css` (ANSI Z535 + copper + hairlines), no new tokens. vuedraggable is not needed here (no drag-drop in this phase). vue-pdf-embed is not needed (browser preview is iframe srcdoc; PDF export is file download).

---

## Standard Stack

### Core Backend (Phase 1-5 locked; Phase 6 NEW)

| Library | Version | Pin | Purpose | Notes |
|---------|---------|-----|---------|-------|
| `github.com/robfig/cron/v3` | v3.0.1 | `github.com/robfig/cron/v3 v3.0.1` | Cron ticker (Phase 4 already in go.mod) | `cron.New()` + `cron.Every(time.Minute)` + `cron.Start()` |
| `github.com/qax-os/excelize/v2` | **v2.10.1** [RECOMMENDED] | `github.com/qax-os/excelize/v2 v2.10.1` | Excel read (DATA-01) + write (RPT-04) | Requires Go 1.24+ (matches our go.mod); v2.10.x is current stable line; `StreamReader` + `StreamWriter` + `NewFile` + `SetCellValue` + `SaveAs`; pure Go (no cgo) |
| `github.com/go-pdf/fpdf` | **v1.x** [RECOMMENDED] | `github.com/go-pdf/fpdf v1.4.x` | PDF generation (RPT-03) | pure Go; `AddUTF8Font` for CJK; `CellFormat` + `MultiCell` for structured tables; actively maintained fork of `jung-kurt/gofpdf` (the original Abraxas/gofpdf is unmaintained) |
| `github.com/johnfercher/maroto/v2` | v2.x (alternative) | (only if C-1 flips) | Grid-style PDF layout | pure Go; built on top of gofpdf; v2 grid API is younger; not chosen unless planner prefers Bootstrap-style layout |

**Font resource (vendored binary)**:
- `internal/assets/fonts/NotoSansSC-Regular.ttf` (~10MB full set) — vendor once; serve via `//go:embed` so cross-compile keeps single binary
  - ⚠️ **License**: SIL OFL 1.1 (same as the woff2 in `web/public/fonts/`); redistribution allowed with copyright notice
  - ⚠️ **Size**: full set is ~10MB; consider subsetting to GB2312 + ASCII (~3MB) if we want to keep binary small
  - **Decision**: vendor the full v2.10+ woff2 → TTF (or grab the upstream TTF NotoSansSC-Regular.ttf from Noto Fonts repo) and `//go:embed` it. Single binary per CLAUDE.md hard constraint; CDN fetch is NOT acceptable for offline manufacturing floor (CLAUDE.md out-of-scope)

### Alternatives Considered (PDF library)

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `go-pdf/fpdf` (RECOMMENDED) | `johnfercher/maroto/v2` | maroto v2 has a Bootstrap-style grid API (`Row()` / `Col()`); less code for report shells; but v2 grid is younger (less mature than fpdf's primitives); pure Go ✓ |
| `go-pdf/fpdf` | `signintech/gopdf` | gopdf has more complex API (`pdf.AddTTFFont` + `pdf.SetFont` + `pdf.Cell`); Chinese font support requires `fontmaker` tool to convert TTF; less ergonomic than fpdf |
| `go-pdf/fpdf` | `unidoc/unipdf` | commercial license; defeats demo-project budget |
| `go-pdf/fpdf` | `chromedp` | REQUIRES Chrome / cgo; banned by CGO_ENABLED=0 + single binary |
| `go-pdf/fpdf` | `wkhtmltopdf` | external binary; banned by single binary |
| **HTML→PDF render** | **n/a — pure Go doesn't exist** | no practical pure-Go HTML renderer; **we choose structured-data template instead** |

### Alternatives Considered (Excel + Import)

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `excelize/v2` (RECOMMENDED) | `xlsx` (SheetJS) | SheetJS is JS-only; we need Go for streaming; excelize is the standard Go choice |
| `excelize.StreamReader` (RECOMMENDED) | `excelize.OpenFile` + full `GetRows` | full-load OOMs on 10k+ rows; `StreamReader` is a true iterator |
| `excelize.NewFile` + `SetCellValue` (RECOMMENDED) | `excelize.StreamWriter` | StreamWriter is for write-streaming of large datasets; for fixed-shape report (RPT-04), `NewFile` + sheet add is simpler and gives styling control |

### Frontend (Phase 1-5 locked; Phase 6 NONE new)

| Aspect | Phase 6 path |
|--------|------|
| SSE consumer | `EventSource` (native browser API) — no new npm dep |
| HTML preview | `<iframe :srcdoc="rendered">` (Vue built-in) — no new npm dep |
| Excel upload | `el-upload` (Element Plus) — already imported |
| Excel download | browser native `<a :download>` — no new npm dep |
| PDF download | browser native `<a :download>` — no new npm dep |
| Cron expression display | string label (e.g., `0 9 * * *` → "每天 9 点") — no regex builder needed |

**Total Phase 6 NEW deps: 2 (Go), 0 (npm)**. Both Go deps are pure-Go (no cgo) and pass the cross-compile invariant.

### Frontend Reused (Phase 1-5 locked; Phase 6 import-only)

| Library | Phase 6 usage |
|---------|---------------|
| `vue` 3.5 | `<script setup>` all new views |
| `element-plus` 2.10 | `el-table`, `el-form`, `el-upload`, `el-progress`, `el-tabs`, `el-dialog`, `el-drawer`, `el-tag`, `el-switch`, `el-button`, `el-input`, `el-select`, `el-empty`, `el-descriptions` |
| `pinia` 2.3 | `useReportTemplateStore`, `useScheduleJobStore`, `useImportJobStore`, `useSyncConfigStore` (setup syntax) |
| `vue-router` 4.4 | append 6 routes (`/report-templates`, `/reports/generate`, `/schedule`, `/import/materials`, `/sync/configs`, `/sync/logs`) |
| `axios` 1.7 | API client + new EventSource fallback path |
| `xlsx` (SheetJS) 0.18.5 | optional — used only for client-side preview of imported Excel **before** upload (matches STACK)

### Existing models (already declared in `internal/model/`)

| Model | File | Phase 6 usage |
|-------|------|---------------|
| `ReportTemplate` | `report.go` | RPT-01 template CRUD + version chain |
| `ReportInstance` | `report.go` | RPT-02..04 generated report record |
| `ScheduleJob` | `schedule.go` | SCHED-01..04 task definitions |
| `ScheduleLog` | `schedule.go` | SCHED-03 execution log |
| `SyncConfig` | `sync.go` | DATA-04 endpoint config |
| `SyncLog` | `sync.go` | DATA-05 sync execution log |

**No new GORM models needed in Phase 6** — the 6 forward-declared tables are all in `internal/db/migrate.go` `AllModels()` and exposed to `AutoMigrate`.

### 8 NEW RBAC Codes (C-17)

| Code | Granted | Used by |
|------|---------|---------|
| `report:read` | admin / tester / viewer | `GET /report-templates`, `GET /reports/:id`, `GET /sync/logs` |
| `report:write` | admin only | `POST/PUT/DELETE /report-templates` |
| `report:generate` | admin / tester | `POST /reports/generate`, `POST /reports/:id/export` |
| `schedule:read` | admin only | `GET /schedule/jobs`, `GET /schedule/jobs/:id/logs` |
| `schedule:write` | admin only | `PATCH /schedule/jobs/:id`, `POST /schedule/jobs/:id/trigger` |
| `import:material` | admin / tester | `POST /import/materials`, `GET /import/materials/:id/stream` |
| `sync:read` | admin only | `GET /sync/configs`, `GET /sync/logs` |
| `sync:write` | admin only | `POST/PUT/DELETE /sync/configs`, `POST /sync/run/:id`, `POST /sync/logs/:id/retry` |

**Alternative**: separate `material:import` perm (Phase 4 actually has `material:write`); we keep `import:material` distinct because import is a bulk operation that may warrant stricter audit. The planner can fold them if it simplifies.

---

## Package Legitimacy Audit

> **CRITICAL**: slopcheck is **NOT available** in this environment (`pip install slopcheck` and direct command both fail). All 2 NEW Go modules are tagged `[ASSUMED]` and the planner MUST gate each `go get` behind a `checkpoint:human-verify` task. The cross-compile invariant (CGO_ENABLED=0) provides a real, runnable verification step: `go build` on Windows + `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build` must both succeed.

| Package | Registry | Pin | Source | slopcheck | Disposition |
|---------|----------|-----|--------|-----------|-------------|
| `github.com/qax-os/excelize/v2` | pkg.go.dev | `v2.10.1` | `github.com/qax-os/excelize` (688M+ downloads; pinned v2.10.1 published 2026-02 [per Chinese CNBlog release notes]; requires Go 1.24+ which matches our go.mod) | n/a (slopcheck unavailable) | **[ASSUMED]** — planner inserts `go get github.com/qax-os/excelize/v2@v2.10.1` + smoke `go build` + cross-compile smoke before code |
| `github.com/go-pdf/fpdf` | pkg.go.dev | `v1.4.x` | `github.com/go-pdf/fpdf` (maintained fork of `jung-kurt/gofpdf`; pure Go; CJK via `AddUTF8Font`) | n/a (slopcheck unavailable) | **[ASSUMED]** — planner inserts `go get github.com/go-pdf/fpdf@v1.4.x` + smoke `go build` + cross-compile smoke before code |

**NOT removed**: no `[SLOP]` packages. The 2 candidate libraries are long-established in the Go ecosystem; risk is low.

**Font binary vendor**:
- `internal/assets/fonts/NotoSansSC-Regular.ttf` — vendored from Google Fonts Noto Sans SC download page (SIL OFL 1.1 license; redistribution permitted; **NOT a slopcheck-able package**; just a binary file). Size: ~10MB full set; consider subsetting to GB2312 (~3MB) to keep binary under 50MB.

**Verification protocol additions** (per CLAUDE.md security/slopsquat posture):
- After `go get`, run `go mod tidy` and check `go.sum` for unexpected entries
- Run `cat go.mod | grep -E '(excelize|fpdf)'` to confirm pin versions
- Run `CGO_ENABLED=0 go build` (Windows) + `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build` (WSL or separate bash) — both must succeed
- Run `go list -deps ./... | grep -E 'cgo' || echo OK` to confirm no cgo creeps in

---

## Architecture Patterns

### System Architecture Diagram

```
┌──────────────────────────────────────────────────────────────────────┐
│  Browser (Vue 3 SPA — bundled via vite into web/dist)                │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐  ┌────────────┐      │
│  │ ReportTpl  │  │ RptGenerate│  │ ScheduleMgr│  │ ImportMat  │      │
│  │ List/Form  │  │ (preview+  │  │ (jobs+log) │  │ (SSE)     │      │
│  │ View       │  │  export)   │  │            │  │            │      │
│  └────────────┘  └────────────┘  └────────────┘  └────────────┘      │
└────────────┬───────────────────────┬──────────────────┬───────────────┘
             │ /api/v1/*             │ /api/v1/import/  │ /api/v1/sync/
             │ HTTP JSON             │ .../stream       │ ...
             │                       │ (SSE)            │
             ▼                       ▼                  ▼
┌──────────────────────────────────────────────────────────────────────┐
│  Gin HTTP layer (cmd/server/main.go)                                 │
│  ┌──────────────────────────────────────────────────────────────┐    │
│  │ handler.NewAPI.Report | ScheduleJob | ImportJob | SyncConfig│    │
│  │ (DTO + envelope; writeReportError etc.)                      │    │
│  └──────────────────────────────────────────────────────────────┘    │
└──────┬───────────────────────────────────────────────────────────────┘
       │
       ▼
┌──────────────────────────────────────────────────────────────────────┐
│  Service layer (pure Go, no gin/net/http)                            │
│  ┌────────────────────────────────────────────────────────────┐    │
│  │ report.TemplateService    │ RenderTemplate → HTML          │    │
│  │ report.PDFService          │ RenderTemplate → PDF (fpdf)   │    │
│  │ report.ExcelService        │ RenderTemplate → XLSX (excelize)│   │
│  │ schedule.Dispatcher        │ robfig/cron @1m + scan NextRun│    │
│  │ schedule.jobs.*            │ attachment_gc / overdue_reminder│   │
│  │                            │ auto_report_completed_batch    │    │
│  │ import.MaterialService     │ excelize.StreamReader + batch │    │
│  │ import.Hub                 │ sync.Map[jobId]chan Progress  │    │
│  │ sync.MockService           │ deterministic ERP/MES exec    │    │
│  └────────────────────────────────────────────────────────────┘    │
└──────────────┬───────────────────────────────────────────────────────┘
               │
               ▼
┌──────────────────────────────────────────────────────────────────────┐
│  GORM SQLite (glebarez/sqlite, pure Go, no cgo)                      │
│  report_templates | report_instances | schedule_jobs | schedule_logs│
│  sync_configs | sync_logs | (existing 17 tables)                     │
└──────────────────────────────────────────────────────────────────────┘
```

**Concurrency model**:
- Cron dispatcher: 1 goroutine per `schedule_jobs` row (limited via semaphore). Each goroutine updates `NextRunAt` BEFORE invoking handler. Handler runs in its own goroutine (bounded by `errgroup.SetLimit(4)`).
- Import job: 1 goroutine per `import/materials` POST. Writes to `import.Hub[jobId]` channel. SSE handler reads from channel and flushes to client.
- HTTP handlers: standard Gin (stateless, scalable).

**Error envelope**: same `Envelope{Code, Message, Data}` as Phase 1-5. New sentinel codes appended in `internal/service/errors.go` (no removals, no renumbering).

### Recommended Project Structure

```
internal/
├── assets/
│   └── fonts/
│       └── NotoSansSC-Regular.ttf      # vendored TTF; //go:embed
├── model/
│   ├── report.go                       # EXISTS (Phase 1)
│   ├── schedule.go                     # EXISTS (Phase 1)
│   └── sync.go                         # EXISTS (Phase 1)
├── service/
│   ├── errors.go                       # MODIFY (append 8-10 new sentinels)
│   ├── report/
│   │   ├── template.go                 # service: CRUD + version chain
│   │   ├── template_test.go            # unit tests
│   │   ├── render.go                   # text/template HTML preview
│   │   ├── render_test.go              # template binding tests
│   │   ├── pdf.go                      # PDF render via go-pdf/fpdf
│   │   ├── pdf_test.go                 # CJK font + table format tests
│   │   ├── excel.go                    # Excel render via excelize
│   │   ├── excel_test.go               # cell formatting tests
│   │   ├── errors.go                   # 5-6 RPT sentinels
│   │   └── instance.go                 # ReportInstance create + read
│   ├── schedule/
│   │   ├── dispatcher.go               # robfig/cron + scan NextRunAt
│   │   ├── dispatcher_test.go          # unit tests
│   │   ├── jobs.go                     # JobHandler registry + interface
│   │   ├── jobs/
│   │   │   ├── attachment_gc.go        # wraps attachment.RunGC
│   │   │   ├── overdue_task_reminder.go # TestTask query
│   │   │   └── auto_report.go          # wraps report.GenerateForBatch
│   │   ├── errors.go                   # 3 SCHED sentinels
│   │   └── instance.go                 # ScheduleJob + ScheduleLog reads
│   ├── import/
│   │   ├── material.go                 # excelize.StreamReader + batch insert
│   │   ├── material_test.go            # stream parsing + batch test
│   │   ├── hub.go                      # sync.Map[jobId]chan ProgressEvent
│   │   ├── hub_test.go                 # subscriber pattern tests
│   │   ├── errors.go                   # 4 DATA sentinels
│   │   └── failure_report.go           # build failure-rows attachment
│   └── sync/
│       ├── config.go                   # CRUD on sync_configs
│       ├── config_test.go
│       ├── mock.go                     # mock ERP/MES execution
│       ├── mock_test.go
│       ├── errors.go                   # 3 SYNC sentinels
│       └── retry.go                    # re-execute sync_log
├── handler/
│   ├── report.go                       # new file
│   ├── schedule.go                     # new file
│   ├── import.go                       # new file (SSE)
│   ├── sync.go                         # new file
│   ├── api.go                          # MODIFY (append 4 new fields)
│   └── router.go                       # MODIFY (append 4 new route groups)
├── db/
│   ├── seed.go                         # MODIFY (append permDescriptions + 2 sync_config seeds)
│   └── migrate.go                      # UNCHANGED (all 6 models already in AllModels)
├── model/
│   └── rbac.go                         # MODIFY (append 8 new perm codes)
└── config/
    └── config.go                       # MODIFY (append 3 env vars: IMPORT_MAX_ROWS, SYNC_MOCK_DELAY, REPORT_FONT_PATH)

cmd/server/
└── main.go                             # MODIFY (4 new service init + dispatcher.Start + system-actor init)

web/src/
├── api/
│   ├── report.ts                       # new file (typed wrappers)
│   ├── schedule.ts                     # new file
│   ├── import.ts                       # new file (SSE EventSource wrapper)
│   └── sync.ts                         # new file
├── stores/
│   ├── reportTemplate.ts               # new file (Pinia setup)
│   ├── reportInstance.ts               # new file
│   ├── scheduleJob.ts                  # new file
│   ├── importJob.ts                    # new file (SSE state)
│   └── syncConfig.ts                   # new file
├── views/
│   ├── ReportTemplateListView.vue      # new file
│   ├── ReportTemplateFormView.vue      # new file
│   ├── ReportGenerateView.vue          # new file (preview + export)
│   ├── ScheduleJobListView.vue         # new file
│   ├── MaterialImportView.vue          # new file (SSE progress)
│   ├── SyncConfigListView.vue          # new file
│   └── SyncLogListView.vue             # new file
├── components/
│   ├── report/
│   │   ├── TemplateEditor.vue          # textarea + {{placeholder}} + loop syntax hint
│   │   ├── ReportPreviewPane.vue       # iframe srcdoc
│   │   └── ReportExportButtons.vue     # PDF / Excel download
│   ├── schedule/
│   │   ├── CronExpressionLabel.vue     # string → human label
│   │   └── ScheduleLogDrawer.vue       # el-drawer with log table
│   └── import/
│       ├── ImportProgressBar.vue       # el-progress + percentage
│       └── ImportFailureDownloader.vue # link to attachment download
├── router/
│   └── index.ts                        # MODIFY (append 6 routes)
├── styles/
│   ├── _tokens.css                     # UNCHANGED (no new tokens)
│   └── report.css                      # new file (Phase 6 scoped styles)
└── views/
    └── LayoutView.vue                  # MODIFY (append 4 nav items)
```

### Pattern 1: Report Template CRUD + Version Chain

**What**: Each `report_templates` row's `Version` increments per "save as new version"; `ParentID` points to the predecessor; `TemplateHash` (sha256 of content) detects "no change, don't fork".

**When to use**: RPT-01 admin creates a template; edits it; we want to preserve history without copying all rows.

**Example** (RPT-01 service skeleton):
```go
// internal/service/report/template.go
package report

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "fmt"
    "strings"
    "time"

    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)

type Service struct {
    DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

// CreateTemplateInput 是 Create 的入参
type CreateTemplateInput struct {
    Code    string
    Name    string
    Type    model.ReportType
    Format  model.ReportFormat
    Content string
}

func (s *Service) CreateTemplate(ctx context.Context, a actor.Actor, in CreateTemplateInput) (*model.ReportTemplate, error) {
    if !a.HasPerm(model.PermReportWrite) {
        return nil, service.ErrForbidden
    }
    if strings.TrimSpace(in.Code) == "" || strings.TrimSpace(in.Name) == "" {
        return nil, service.Validation(map[string]string{"code": "required", "name": "required"})
    }
    if err := validateTemplateContent(in.Content); err != nil {
        return nil, err
    }
    var existing model.ReportTemplate
    err := s.DB.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error
    if err == nil {
        return nil, ErrTemplateCodeExists // 10021
    }
    if !errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, fmt.Errorf("lookup template: %w", err)
    }
    t := model.ReportTemplate{
        Code: in.Code, Name: in.Name, Type: in.Type, Format: in.Format,
        Content: in.Content, Enabled: true, Version: 1,
        TemplateHash: hashContent(in.Content),
    }
    if err := s.DB.WithContext(ctx).Create(&t).Error; err != nil {
        return nil, fmt.Errorf("create template: %w", err)
    }
    return &t, nil
}

// Update 定义：内容真变了 → 克隆成新行（Version++，ParentID=old.ID）；否则原地更新
func (s *Service) UpdateTemplate(ctx context.Context, a actor.Actor, id uint, in UpdateTemplateInput) (*model.ReportTemplate, error) {
    if !a.HasPerm(model.PermReportWrite) {
        return nil, service.ErrForbidden
    }
    var old model.ReportTemplate
    if err := s.DB.WithContext(ctx).First(&old, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, service.ErrNotFound
        }
        return nil, fmt.Errorf("lookup template: %w", err)
    }
    // Phase 6 RPT-01 version chain: 旧的变 enabled=false，新版 version=old.version+1, parent=old
    if in.Content != nil && hashContent(*in.Content) != old.TemplateHash {
        // 真的改版：旧版软停用
        if err := s.DB.WithContext(ctx).Model(&old).Update("enabled", false).Error; err != nil {
            return nil, fmt.Errorf("retire old version: %w", err)
        }
        newVersion := old.Version + 1
        newParent := old.ID
        t := model.ReportTemplate{
            Code: old.Code, Name: coalesce(in.Name, old.Name),
            Type: coalesceType(in.Type, old.Type),
            Format: coalesceFormat(in.Format, old.Format),
            Content: *in.Content, Enabled: true,
            Version: newVersion, ParentID: &newParent,
            TemplateHash: hashContent(*in.Content),
        }
        if err := s.DB.WithContext(ctx).Create(&t).Error; err != nil {
            return nil, fmt.Errorf("create new version: %w", err)
        }
        return &t, nil
    }
    // 没真改：原地 update
    if in.Name != nil { old.Name = *in.Name }
    if in.Type != nil { old.Type = *in.Type }
    if in.Format != nil { old.Format = *in.Format }
    if err := s.DB.WithContext(ctx).Save(&old).Error; err != nil {
        return nil, fmt.Errorf("save template: %w", err)
    }
    return &old, nil
}

func hashContent(c string) string {
    h := sha256.Sum256([]byte(c))
    return hex.EncodeToString(h[:])
}
```

**Anti-Patterns to Avoid**:
- **Don't model templates as `name + format + content` keyed by single id** — then editing loses history. Use `ParentID` chain.
- **Don't compute `TemplateHash` in handler** — service-layer responsibility.
- **Don't expose `Enabled = false` rows in user-facing list** — admin history view is separate.

### Pattern 2: HTML Preview via `text/template`

**What**: same Go `text/template` engine renders the same template content. The HTML preview returns a string; the PDF render uses programmatic drawing (no template engine inside fpdf).

**When to use**: RPT-02 server returns `application/json` with `rendered_html` string; frontend puts it in `iframe srcdoc`.

**Example** (RPT-02 render):
```go
// internal/service/report/render.go
package report

import (
    "bytes"
    "fmt"
    "text/template"
    "time"
)

// ReportData binds context to template variables
type ReportData struct {
    CompanyLetterhead string    // 公司抬头
    ProductCode       string    // 产品编码
    ProductName       string    // 产品名称
    BatchCode         string    // 批次
    BatchStage        string    // EVT/DVT/PVT/MP
    InspectionItems   []ItemRow // 循环段
    Conclusion        string    // 结论
    Sign              SignatureRow
    GeneratedAt       time.Time
}

type ItemRow struct {
    Name      string
    Unit      string
    LSL       *float64
    USL       *float64
    Measured  float64
    Judgement string
}

type SignatureRow struct {
    Tester   string
    Reviewer string
    Manager  string
}

// RenderHTML 编译 content 为 text/template 并灌入 data，返回 HTML 字符串（用于 iframe srcdoc）
func RenderHTML(content string, data ReportData) (string, error) {
    tmpl, err := template.New("report").Parse(content)
    if err != nil {
        return "", fmt.Errorf("parse template: %w", err)
    }
    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, data); err != nil {
        return "", fmt.Errorf("execute template: %w", err)
    }
    return buf.String(), nil
}
```

**Template content example** (RPT-01 admin enters this):
```html
<h1>{{.CompanyLetterhead}}</h1>
<p>产品：{{.ProductCode}} {{.ProductName}}</p>
<p>批次：{{.BatchCode}} ({{.BatchStage}})</p>
<table border="1">
  <tr><th>检验项</th><th>单位</th><th>LSL</th><th>USL</th><th>实测</th><th>判定</th></tr>
  {{range .InspectionItems}}
  <tr>
    <td>{{.Name}}</td>
    <td>{{.Unit}}</td>
    <td>{{if .LSL}}{{.LSL}}{{else}}—{{end}}</td>
    <td>{{if .USL}}{{.USL}}{{else}}—{{end}}</td>
    <td>{{.Measured}}</td>
    <td>{{.Judgement}}</td>
  </tr>
  {{end}}
</table>
<p>结论：{{.Conclusion}}</p>
<table>
  <tr><td>测试：{{.Sign.Tester}}</td><td>审核：{{.Sign.Reviewer}}</td><td>批准：{{.Sign.Manager}}</td></tr>
</table>
```

**Anti-Patterns to Avoid**:
- **Don't try to drive fpdf with HTML** — no pure-Go HTML→PDF renderer exists worth the dependency. Use programmatic drawing.
- **Don't use `template.HTML` type blindly** — inputs are admin-curated; still, `text/template` auto-escapes (good).
- **Don't pass `*time.Time` to templates** — pre-format to `string` in `ReportData`.

### Pattern 3: PDF Render via `go-pdf/fpdf` (programmatic drawing)

**What**: Consume `ReportData` (same struct as HTML preview), draw structured cells with explicit positioning. Embed Noto Sans SC TTF for CJK.

**When to use**: RPT-03 export; pure-Go, no cgo, single binary.

**Example** (RPT-03 fpdf skeleton):
```go
// internal/service/report/pdf.go
package report

import (
    "fmt"
    "github.com/go-pdf/fpdf"
)

const FontPath = "internal/assets/fonts/NotoSansSC-Regular.ttf"

// RenderPDF 把 ReportData 渲染为 PDF bytes
func RenderPDF(data ReportData) ([]byte, error) {
    pdf := fpdf.New("P", "mm", "A4", "") // A4 portrait, mm units
    pdf.AddUTF8Font("noto", "", FontPath)
    pdf.SetFont("noto", "", 12)

    pdf.AddPage()
    // Company letterhead
    pdf.SetFontSize(20)
    pdf.Cell(0, 12, data.CompanyLetterhead)
    pdf.Ln(15)

    // Product info
    pdf.SetFontSize(11)
    pdf.Cell(0, 8, fmt.Sprintf("产品：%s %s", data.ProductCode, data.ProductName))
    pdf.Ln(8)
    pdf.Cell(0, 8, fmt.Sprintf("批次：%s (%s)", data.BatchCode, data.BatchStage))
    pdf.Ln(12)

    // Inspection table
    pdf.SetFont("noto", "B", 10)
    pdf.SetFillColor(230, 230, 230)
    headers := []string{"检验项", "单位", "LSL", "USL", "实测", "判定"}
    widths := []float64{40, 15, 20, 20, 20, 20}
    for i, h := range headers {
        pdf.CellFormat(widths[i], 8, h, "1", 0, "C", true, 0, "")
    }
    pdf.Ln(-1)

    pdf.SetFont("noto", "", 10)
    for _, item := range data.InspectionItems {
        cells := []string{
            item.Name, item.Unit,
            formatFloatPtr(item.LSL), formatFloatPtr(item.USL),
            formatFloat(item.Measured), item.Judgement,
        }
        for i, c := range cells {
            pdf.CellFormat(widths[i], 7, c, "1", 0, "", false, 0, "")
        }
        pdf.Ln(-1)
    }
    pdf.Ln(8)

    // Conclusion
    pdf.SetFont("noto", "B", 11)
    pdf.Cell(0, 8, "结论")
    pdf.Ln(8)
    pdf.SetFont("noto", "", 10)
    pdf.MultiCell(0, 6, data.Conclusion, "", "", false)

    pdf.Ln(10)
    // Sign-off row
    pdf.SetFont("noto", "", 10)
    pdf.Cell(60, 8, "测试："+data.Sign.Tester)
    pdf.Cell(60, 8, "审核："+data.Sign.Reviewer)
    pdf.Cell(60, 8, "批准："+data.Sign.Manager)
    pdf.Ln(8)

    var buf bytes.Buffer
    if err := pdf.Output(&buf); err != nil {
        return nil, fmt.Errorf("output pdf: %w", err)
    }
    return buf.Bytes(), nil
}

func formatFloatPtr(p *float64) string {
    if p == nil {
        return "—"
    }
    return fmt.Sprintf("%.2f", *p)
}
func formatFloat(v float64) string { return fmt.Sprintf("%.2f", v) }
```

**Anti-Patterns to Avoid**:
- **Don't auto-fit text** — `CellFormat` truncates; use `MultiCell` for long content (e.g., conclusion).
- **Don't `pdf.AddPage()` mid-table** — `pdf.Ln(-1)` after cell row + `pdf.GetY()` tracking; or break table into chunks.
- **Don't rely on `pdf.CellFormat` for tabular data spanning pages** — manually call `pdf.AddPage()` + reset X when `pdf.GetY() > 280` (A4 margin).

### Pattern 4: Excel Render via `excelize/v2`

**What**: Build a fresh workbook, add a sheet, set cell values + bold headers + merged company letterhead.

**When to use**: RPT-04 export; same `ReportData` as HTML preview.

**Example** (RPT-04 excelize skeleton):
```go
// internal/service/report/excel.go
package report

import (
    "fmt"
    "github.com/qax-os/excelize/v2"
)

func RenderExcel(data ReportData) ([]byte, error) {
    f := excelize.NewFile()
    defer f.Close()

    sheet := "Sheet1"
    // Company letterhead merged across columns
    f.SetCellValue(sheet, "A1", data.CompanyLetterhead)
    f.MergeCell(sheet, "A1", "F1")
    f.SetCellStyle(sheet, "A1", "A1", excelize.Style{
        Font: &excelize.Font{Bold: true, Size: 16},
        Alignment: &excelize.Alignment{Horizontal: "center"},
    })

    row := 3
    f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("产品：%s %s", data.ProductCode, data.ProductName))
    row++
    f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("批次：%s (%s)", data.BatchCode, data.BatchStage))
    row += 2

    // Headers
    headers := []string{"检验项", "单位", "LSL", "USL", "实测", "判定"}
    for i, h := range headers {
        cell, _ := excelize.CoordinatesToCellName(i+1, row)
        f.SetCellValue(sheet, cell, h)
    }
    headerStyle := excelize.Style{
        Font: &excelize.Font{Bold: true},
        Fill: excelize.Fill{Type: "pattern", Color: []string{"E0E0E0"}, Pattern: 1},
    }
    f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), headerStyle)
    row++

    // Data rows
    for _, item := range data.InspectionItems {
        f.SetCellValue(sheet, fmt.Sprintf("A%d", row), item.Name)
        f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.Unit)
        f.SetCellValue(sheet, fmt.Sprintf("C%d", row), formatFloatPtr(item.LSL))
        f.SetCellValue(sheet, fmt.Sprintf("D%d", row), formatFloatPtr(item.USL))
        f.SetCellValue(sheet, fmt.Sprintf("E%d", row), formatFloat(item.Measured))
        f.SetCellValue(sheet, fmt.Sprintf("F%d", row), item.Judgement)
        row++
    }
    row++

    // Conclusion
    f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "结论")
    f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), excelize.Style{Font: &excelize.Font{Bold: true}})
    row++
    f.SetCellValue(sheet, fmt.Sprintf("A%d", row), data.Conclusion)
    f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row+3))

    // Column widths
    f.SetColWidth(sheet, "A", "A", 30)
    f.SetColWidth(sheet, "B", "F", 14)

    // Write to buffer
    buf, err := f.WriteToBuffer()
    if err != nil {
        return nil, fmt.Errorf("write xlsx: %w", err)
    }
    return buf.Bytes(), nil
}
```

**Anti-Patterns to Avoid**:
- **Don't reuse `f` after `WriteToBuffer`** — must `Close()` then re-`NewFile()` if regenerating.
- **Don't hardcode row positions** — use running `row` counter (data above).
- **Don't forget `SetColWidth`** — default 8.43 may visually truncate headers.

### Pattern 5: Cron Dispatcher

**What**: Single `robfig/cron` tick at `@every 1m`; each tick scans `schedule_jobs WHERE status='enabled' AND next_run_at <= NOW()`, dispatches each in a goroutine, updates `next_run_at` BEFORE running (so failures don't poison next run).

**When to use**: SCHED-01..04 base dispatcher.

**Example** (dispatcher skeleton):
```go
// internal/service/schedule/dispatcher.go
package schedule

import (
    "context"
    "fmt"
    "log/slog"
    "sync"
    "time"

    "github.com/robfig/cron/v3"
    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service/schedule/jobs"
)

type Dispatcher struct {
    DB        *gorm.DB
    Cron      *cron.Cron
    HandlerRegistry map[string]JobHandler
}

type JobHandler func(ctx context.Context, a actor.Actor, job model.ScheduleJob) jobs.Result

func NewDispatcher(db *gorm.DB) *Dispatcher {
    return &Dispatcher{
        DB: db,
        Cron: cron.New(),
        HandlerRegistry: map[string]JobHandler{
            "attachment_gc":              jobs.AttachmentGC,
            "overdue_task_reminder":      jobs.OverdueTaskReminder,
            "auto_report_completed_batch": jobs.AutoReportCompletedBatch,
        },
    }
}

func (d *Dispatcher) Start(ctx context.Context) error {
    _, err := d.Cron.AddFunc("@every 1m", func() {
        d.tick(ctx)
    })
    if err != nil {
        return fmt.Errorf("add cron func: %w", err)
    }
    d.Cron.Start()
    slog.Info("schedule dispatcher started")
    return nil
}

func (d *Dispatcher) Stop(ctx context.Context) {
    <-d.Cron.Stop().Done()
}

func (d *Dispatcher) tick(ctx context.Context) {
    var due []model.ScheduleJob
    if err := d.DB.WithContext(ctx).
        Where("status = ? AND next_run_at <= ?", model.JobStatusEnabled, time.Now()).
        Find(&due).Error; err != nil {
        slog.Error("dispatcher scan", "err", err)
        return
    }
    if len(due) == 0 {
        return
    }
    sys := buildSystemActor() // userID=0, role=admin, perms=AllPermCodes
    sem := make(chan struct{}, 4)
    for i := range due {
        job := due[i]
        sem <- struct{}{}
        go func() {
            defer func() { <-sem }()
            d.dispatch(ctx, sys, job)
        }()
    }
}

func (d *Dispatcher) dispatch(ctx context.Context, a actor.Actor, job model.ScheduleJob) {
    handler, ok := d.HandlerRegistry[job.Handler]
    if !ok {
        slog.Error("schedule: unknown handler", "job", job.Code, "handler", job.Handler)
        return
    }
    // CRITICAL: compute next_run_at BEFORE running handler so failures don't poison next run
    nextRun, err := computeNextRun(job.CronSpec)
    if err != nil {
        slog.Error("schedule: parse cron", "job", job.Code, "err", err)
        return
    }
    if err := d.DB.WithContext(ctx).Model(&job).Update("next_run_at", nextRun).Error; err != nil {
        slog.Error("schedule: update next_run_at", "job", job.Code, "err", err)
        return
    }
    start := time.Now()
    result := handler(ctx, a, job)
    duration := time.Since(start).Milliseconds()
    log := model.ScheduleLog{
        JobID: job.ID,
        Result: result.Status,
        Message: result.Message,
        StartedAt: start,
        FinishedAt: ptrTime(time.Now()),
        DurationMs: duration,
    }
    if err := d.DB.WithContext(ctx).Create(&log).Error; err != nil {
        slog.Error("schedule: write log", "job", job.Code, "err", err)
    }
    // Update last_run_at + fail_count
    failCount := job.FailCount
    if result.Status == model.JobRunFailed {
        failCount++
    } else {
        failCount = 0
    }
    d.DB.WithContext(ctx).Model(&job).Updates(map[string]any{
        "last_run_at": start,
        "fail_count": failCount,
    })
}

func computeNextRun(spec string) (time.Time, error) {
    parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
    sched, err := parser.Parse(spec)
    if err != nil {
        return time.Time{}, err
    }
    return sched.Next(time.Now()), nil
}

func buildSystemActor() actor.Actor {
    perms := make(map[string]struct{}, len(model.AllPermCodes))
    for _, p := range model.AllPermCodes {
        perms[p] = struct{}{}
    }
    return actor.Actor{
        UserID: 0,
        Username: "system",
        Role: model.RoleAdmin,
        Perms: perms,
    }
}
```

**Anti-Patterns to Avoid**:
- **Don't update `next_run_at` AFTER handler completes** — handler runs longer than expected → next tick may double-fire.
- **Don't call `RunGC` with `a.UserID=0` and `PermAttachmentGC` missing** — system actor must have all perms.
- **Don't use unbounded goroutines** — semaphore limits to 4 concurrent (SQLite WAL single writer; cron runs every 1m anyway).

### Pattern 6: SSE Progress Stream

**What**: Import job runs in goroutine; writes `ProgressEvent` to `chan` registered in `Hub`. SSE handler reads from chan, flushes each event as `event: progress\ndata: {json}\n\n`. Heartbeat every 15s as comment `: keepalive\n\n`. Client disconnect via `c.Request.Context().Done()`.

**When to use**: DATA-02 batch import progress.

**Example** (SSE handler + hub):
```go
// internal/service/import/hub.go
package import

import "sync"

type ProgressEvent struct {
    JobID      uint   `json:"job_id"`
    Processed  int    `json:"processed"`
    Total      int    `json:"total"`
    Failed     int    `json:"failed"`
    Status     string `json:"status"` // "running" | "completed" | "failed"
    Message    string `json:"message,omitempty"`
}

type Hub struct {
    mu   sync.RWMutex
    subs map[uint][]chan ProgressEvent
}

func NewHub() *Hub { return &Hub{subs: map[uint][]chan ProgressEvent{}} }

func (h *Hub) Subscribe(jobID uint) chan ProgressEvent {
    ch := make(chan ProgressEvent, 64)
    h.mu.Lock()
    h.subs[jobID] = append(h.subs[jobID], ch)
    h.mu.Unlock()
    return ch
}

func (h *Hub) Unsubscribe(jobID uint, ch chan ProgressEvent) {
    h.mu.Lock()
    defer h.mu.Unlock()
    list := h.subs[jobID]
    for i, c := range list {
        if c == ch {
            h.subs[jobID] = append(list[:i], list[i+1:]...)
            break
        }
    }
    close(ch)
}

func (h *Hub) Publish(jobID uint, ev ProgressEvent) {
    h.mu.RLock()
    defer h.mu.RUnlock()
    for _, ch := range h.subs[jobID] {
        select {
        case ch <- ev:
        default:
            // subscriber slow; drop event
        }
    }
}
```

```go
// internal/handler/import.go
import (
    "encoding/json"
    "fmt"
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/CPIC/promgr/internal/service/import"
)

func (h *API) HandleImportStream(c *gin.Context) {
    jobID, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        Fail(c, service.CodeValidation, "invalid job id")
        return
    }
    a, _ := middleware.FromGin(c)
    if !a.HasPerm(model.PermImportMaterial) {
        Fail(c, service.CodeForbidden, "无权限")
        return
    }

    flusher, ok := c.Writer.(http.Flusher)
    if !ok {
        HTTPError(c, http.StatusInternalServerError, "streaming not supported")
        return
    }

    c.Writer.Header().Set("Content-Type", "text/event-stream")
    c.Writer.Header().Set("Cache-Control", "no-cache")
    c.Writer.Header().Set("Connection", "keep-alive")
    c.Writer.Header().Set("X-Accel-Buffering", "no")

    ch := h.ImportHub.Subscribe(uint(jobID))
    defer h.ImportHub.Unsubscribe(uint(jobID), ch)

    heartbeat := time.NewTicker(15 * time.Second)
    defer heartbeat.Stop()

    for {
        select {
        case <-c.Request.Context().Done():
            return
        case <-heartbeat.C:
            fmt.Fprintf(c.Writer, ": keepalive\n\n")
            flusher.Flush()
        case ev, ok := <-ch:
            if !ok {
                fmt.Fprintf(c.Writer, "event: done\ndata: {}\n\n")
                flusher.Flush()
                return
            }
            data, _ := json.Marshal(ev)
            fmt.Fprintf(c.Writer, "event: progress\ndata: %s\n\n", data)
            flusher.Flush()
        }
    }
}
```

**Anti-Patterns to Avoid**:
- **Don't use `c.Stream()` directly** — need explicit flush; type-assert to `http.Flusher`.
- **Don't `close(ch)` inside `Publish`** — subscribers may still be reading; let `Unsubscribe` close.
- **Don't drop events silently** — `default` case in `Publish` is OK for slow subscribers, but log it.

### Pattern 7: Mock ERP/MES Sync

**What**: `sync_configs` table defines endpoint (URL, direction, mock flag). `POST /sync/run/:id` reads config, generates deterministic mock data (seeded by `config.ID`), writes to `sync_logs` with `result=success/partial/failed`, `records_in/records_out`.

**When to use**: DATA-04/05.

**Example** (mock execution):
```go
// internal/service/sync/mock.go
package sync

import (
    "context"
    "fmt"
    "math/rand"
    "time"

    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)

type Service struct {
    DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

// Run 同步执行 1 次 config
func (s *Service) Run(ctx context.Context, a actor.Actor, configID uint) (*model.SyncLog, error) {
    if !a.HasPerm(model.PermSyncWrite) {
        return nil, service.ErrForbidden
    }
    var cfg model.SyncConfig
    if err := s.DB.WithContext(ctx).First(&cfg, configID).Error; err != nil {
        return nil, service.ErrNotFound
    }
    if !cfg.Enabled {
        return nil, ErrSyncConfigDisabled // 10086
    }
    start := time.Now()
    recordsIn, recordsOut, status, msg := s.mockExecute(cfg)
    finished := time.Now()
    log := model.SyncLog{
        ConfigID: cfg.ID,
        Result:   status,
        RecordsIn:  recordsIn,
        RecordsOut: recordsOut,
        Message:  msg,
        StartedAt:  start,
        FinishedAt: &finished,
    }
    if err := s.DB.WithContext(ctx).Create(&log).Error; err != nil {
        return nil, fmt.Errorf("write sync log: %w", err)
    }
    // Update last_sync_at
    s.DB.WithContext(ctx).Model(&cfg).Update("last_sync_at", start)
    return &log, nil
}

func (s *Service) mockExecute(cfg model.SyncConfig) (in, out int, status model.SyncResult, msg string) {
    // Deterministic seeded by config.ID
    r := rand.New(rand.NewSource(int64(cfg.ID)))
    switch cfg.Direction {
    case model.SyncDirectionInbound:
        in = 5 + r.Intn(20) // 5-24 records
        msg = fmt.Sprintf("Mock inbound: %d records fetched from %s", in, cfg.Endpoint)
    case model.SyncDirectionOutbound:
        out = 3 + r.Intn(15)
        msg = fmt.Sprintf("Mock outbound: %d records pushed to %s", out, cfg.Endpoint)
    }
    // 90% success, 10% failed
    if r.Float32() < 0.1 {
        return in, out, model.SyncResultFailed, msg + " [mock random failure]"
    }
    return in, out, model.SyncResultSuccess, msg
}

// Retry re-executes a sync_log entry by re-running with same config
func (s *Service) Retry(ctx context.Context, a actor.Actor, logID uint) (*model.SyncLog, error) {
    if !a.HasPerm(model.PermSyncWrite) {
        return nil, service.ErrForbidden
    }
    var prev model.SyncLog
    if err := s.DB.WithContext(ctx).First(&prev, logID).Error; err != nil {
        return nil, service.ErrNotFound
    }
    // Insert a clone of the sync_log with retry_of pointer
    retry := model.SyncLog{
        ConfigID:   prev.ConfigID,
        Result:     model.SyncResultPending, // overwritten by Run
        Message:    fmt.Sprintf("retry of #%d", prev.ID),
        StartedAt:  time.Now(),
    }
    if err := s.DB.WithContext(ctx).Create(&retry).Error; err != nil {
        return nil, fmt.Errorf("write retry log: %w", err)
    }
    // Then call Run() to fill in actual results
    return s.Run(ctx, a, prev.ConfigID)
}
```

**Anti-Patterns to Avoid**:
- **Don't make real HTTP calls** — `mock=true` is the default; real only if explicit flag + endpoint configured.
- **Don't await `time.Sleep`** for "realistic timing" — adds latency to tests; mock is synchronous.
- **Don't auto-retry on failure** — DATA-05 explicitly says user retries; respect that.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| PDF generation | Custom byte writer from scratch | `github.com/go-pdf/fpdf` | PDF spec is 700+ pages; fpdf handles streams, fonts, CMap, etc. |
| XLSX generation | Custom XLSX zip writer | `github.com/qax-os/excelize/v2` | XLSX is OOXML = ZIP + XML namespaces; excelize handles styles, charts, formulas |
| Cron parser | Custom parser | `github.com/robfig/cron/v3` `cron.ParseStandard` | Standard cron + `@every` + named periods already supported |
| SSE handler | Custom protocol | Gin `http.Flusher` + `c.Request.Context().Done()` | Standard library; no 3rd-party SSE lib needed |
| Excel streaming read | Custom XLSX parser | `excelize.StreamReader` | excelize already optimized for large files |
| HTML template | Custom regex parsing | `text/template` (stdlib) | Standard library; supports loops, conditionals, escapes HTML |
| SHA256 content fingerprint | Custom hash | `crypto/sha256` (stdlib) | Standard library |
| JSON serialization | Custom JSON | `encoding/json` (stdlib) | Standard library |
| Tenant actor for cron | Custom perm bypass | `actor.Actor{}` with `Perms: AllPermCodes` | Reuse existing `actor.HasPerm` — handlers don't change |
| Manual SSE retry on client | Automatic interval polling | `EventSource` (browser native) | Auto-reconnect built-in; native browser API |

**Key insight**: The ONLY new things to build in Phase 6 are the business logic (template versioning, dispatcher semantics, mock data shape, import validation). The library work is wrapped, not invented.

---

## Common Pitfalls

### Pitfall 1: PDF CJK font subset missing

**What goes wrong**: PDF renders "⍰" (tofu) for Chinese characters in title/product/inspection names.
**Why it happens**: `go-pdf/fpdf`'s `AddUTF8Font` requires the TTF to include the glyphs being rendered. `NotoSansSC-Regular.ttf` is full set (10MB+); some "Noto Sans SC" downloads are subsets missing critical characters.
**How to avoid**: Vendor the FULL TTF from the upstream Google Fonts repo (not fontsource subset). Verify in test: `fpdf.New().AddUTF8Font("noto", "", FontPath).SetFont("noto", "", 12).Cell(0, 8, "中文测试")` produces non-empty PDF.
**Warning signs**: PDF byte size < 1KB; rendered preview shows tofu; `SelectedChars` field empty in font.

### Pitfall 2: Excelize TTF compression drops fonts

**What goes wrong**: Excel workbook opens in Excel but Chinese characters show as tofu.
**Why it happens**: `excelize.SetCellValue` writes string as inline; font is workbook default (Calibri) which LACKS CJK glyphs.
**How to avoid**: Apply a named style with explicit font name before SetCellValue. `Style: excelize.Style{Font: &excelize.Font{Family: "Noto Sans SC", Size: 11}}`. Excelize v2.10+ supports `Font.Family` directly.
**Warning signs**: Excel file < 5KB; warning in Excel header "Missing font".

### Pitfall 3: Cron dispatcher spike on startup

**What goes wrong**: First cron tick fires immediately AND `next_run_at` was set to "now" in seed, so 100 jobs fire all at once.
**Why it happens**: Seed sets `next_run_at = time.Now()` (default), then `@every 1m` tick at 1 second passes + `next_run_at <= NOW()` matches.
**How to avoid**: On seed, compute `next_run_at` via `cron.ParseStandard(spec).Next(time.Now())`. Add migration: `UPDATE schedule_jobs SET next_run_at = ... WHERE next_run_at IS NULL OR next_run_at < NOW()`.
**Warning signs**: First minute after boot shows 100+ ScheduleLog rows; `fail_count` spikes.

### Pitfall 4: SSE handler hangs after client disconnect

**What goes wrong**: Browser tab closes; SSE handler keeps running forever; goroutine leaks.
**Why it happens**: `c.Request.Context().Done()` is checked but the `chan ProgressEvent` is shared and may never close.
**How to avoid**: Always `defer Unsubscribe(jobID, ch)`; check `<-c.Request.Context().Done()` first in select.
**Warning signs**: `pprof` shows goroutine count growing; HTTP server "open connections" never decreases.

### Pitfall 5: excelize.StreamReader hangs on large file

**What goes wrong**: Import 50k-row Excel; StreamReader.Next() returns false but no error; goroutine leaks.
**Why it happens**: StreamReader is an iterator; after `Next() == false`, MUST call `rows.Error()` to surface trailing errors.
**How to avoid**: Always call `rows.Error()` after the loop; `rows.Close()` for cleanup.
**Warning signs**: Import "completes" but row count < file's actual rows; `errors.Is(err, io.EOF)` not seen in logs.

### Pitfall 6: Manual trigger race with cron tick

**What goes wrong**: Admin clicks "Trigger Now" + cron tick fires within 1 second → job runs twice.
**Why it happens**: Manual trigger doesn't update `next_run_at`; cron scans `next_run_at <= NOW()` and re-fires.
**How to avoid**: Manual trigger MUST update `next_run_at = cron.ParseStandard(spec).Next(time.Now())` before running handler. Same dispatcher code path.
**Warning signs**: ScheduleLog shows 2 rows within 1 second for same job; both `Result: success`.

### Pitfall 7: Template placeholders exposed in raw HTML

**What goes wrong**: Admin saves template with `{{.SQLInjection}}` literal; preview renders faithfully but PDF/Excel render breaks.
**Why it happens**: `text/template` auto-escapes HTML when rendering for HTML, but for PDF/Excel the placeholders are substituted into raw strings without escaping.
**How to avoid**: Constrain template authoring to allow-listed sections (header, table, footer). Reject `{{...}}` outside allowed sections in `validateTemplateContent`.
**Warning signs**: User reports "template works in preview but PDF is empty".

### Pitfall 8: Mock sync deterministic seed fails cross-platform

**What goes wrong**: `rand.NewSource(cfg.ID)` produces same number on Windows but different on Linux.
**Why it happens**: `math/rand` uses a different algorithm in Go 1.20+ (PCG), but with seed, it should be deterministic. Edge case: `rand.Intn(20)` returns 0..19.
**How to avoid**: Use a hash-based seed: `sha256.Sum256([]byte(fmt.Sprintf("sync-%d-%d", cfg.ID, time.Now().Unix())))` and take first 8 bytes as seed. Document that same-day runs may produce same data.
**Warning signs**: `records_in` differs between Windows smoke and Linux cross-compile smoke.

### Pitfall 9: Report Instance file path not portable

**What goes wrong**: `file_path = "./data/reports/report_123.pdf"`; absolute paths break across containers.
**Why it happens**: Code uses relative path; doesn't track upload dir.
**How to avoid**: `file_path` stores `ReportFileID` (UUID); actual file at `cfg.ReportDir + "/" + uuid + ".pdf"`. Same approach as `attachment.StoredPath`.
**Warning signs**: `file_path` field shows `./data/reports/...` in DB; tests for "report file exists" fail on Linux.

### Pitfall 10: Template version chain orphaned

**What goes wrong**: Admin updates template → new version rows; old version keeps showing in the picker.
**Why it happens**: `UpdateTemplate` does `old.Enabled = false` but the query for "list templates" doesn't filter by `Enabled = true`.
**How to avoid**: `ListTemplates` query: `WHERE code = ? AND enabled = true` (default for user-facing). Admin history view: `WHERE code = ? ORDER BY version DESC` (separate endpoint).
**Warning signs**: Same template code appears 3 times in picker dropdown.

### Pitfall 11: SSE handler blocked by middleware

**What goes wrong**: SSE response never flushes; EventSource keeps timing out.
**Why it happens**: Some middleware (e.g., logger) buffers the response; another (CORS) cancels preflight.
**How to avoid**: SSE route must NOT use `middleware.RequestID()` that buffers; verify path has only `middleware.JWT()`.
**Warning signs**: First event arrives 30s+ after subscription; curl shows headers but no body.

### Pitfall 12: Excelize v2.10+ requires Go 1.24

**What goes wrong**: `go get github.com/qax-os/excelize/v2` fails with "compile requires go 1.24".
**Why it happens**: The library's tooling uses Go 1.24 features (likely `iter.Seq`/`slices.Collect`).
**How to avoid**: Confirm go.mod is `go 1.24` (it is, per CLAUDE.md). If for some reason the pin is older, v2.8.x is the last Go 1.20-compatible line.
**Warning signs**: `go build` fails with "go directive in go.mod is 1.24 but toolchain is 1.21".

### Pitfall 13: gitattributes marks new TTF as text

**What goes wrong**: TTF git diff shows "No newline at end of file"; binary becomes text-stripped on Windows.
**Why it happens**: `.gitattributes` doesn't have `*.ttf binary` line.
**How to avoid**: Phase 4 04-03 already added `*.ttf binary` (per STATE.md line 136). Verify it's still there.
**Warning signs**: `git diff --stat` shows TTF size growing by 100 bytes.

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Render HTML→PDF via puppeteer / wkhtmltopdf | Pure-Go PDF library (`go-pdf/fpdf` or `maroto/v2`) | 2020+ (Go ecosystem matured) | No external dependency; single binary; CJK support via embedded TTF |
| Hardcoded XLSX template files | `excelize.NewFile()` + programmatic cells | excelize v2.0 (2020) | No template files to maintain; dynamic columns |
| robfig/cron registering all jobs at startup | DB-driven dispatch with `@every 1m` tick | State.md D-25 (2026) | Restart-safe; admin CRUD-able |
| Polling for job progress | SSE with native EventSource | HTML5 SSE standard (2015+) | No polling overhead; auto-reconnect |
| Real ERP/MES integration | Mock with deterministic seed | n/a (project out-of-scope) | Demonstrates integration design without infra |
| `text/template` for HTML report preview | `text/template` + structured-data binding | n/a | Same template engine for preview and PDF/Excel data extraction |
| Manual version copy of templates | `Version` + `ParentID` chain + `TemplateHash` | n/a (Phase 6 design) | Change detection; history preservation |

**Deprecated/outdated**:
- `github.com/jung-kurt/gofpdf` — unmaintained since 2020; replaced by `github.com/go-pdf/fpdf` (maintained fork)
- `github.com/prakashpandey/gofpdf` — abandoned; same history
- excelize v1.x — deprecated; v2 line is current
- `math/rand.Intn` without seeding — Go 1.20+ removed global rand lock; explicit `rand.NewSource()` is preferred practice

---

## Architectural Responsibility Map (reproduced from above for consumer clarity)

| Capability | Primary Tier | Secondary Tier | Rationale |
|---|---|---|---|
| Report template CRUD | `internal/service/report` (pure Go) | `internal/handler/report.go` | Standard pattern |
| Report PDF render | `internal/service/report/pdf.go` (pure Go) | `go-pdf/fpdf` + vendored TTF | Pure-Go constraint |
| Report Excel render | `internal/service/report/excel.go` (pure Go) | `excelize/v2` | Reuse DATA-01 library |
| Report HTML preview | `internal/service/report/render.go` (pure Go) | `text/template` (stdlib) | Same template engine drives PDF data binding |
| Cron dispatcher | `internal/service/schedule/dispatcher.go` (pure Go) | `robfig/cron` `@every 1m` + DB scan | STATE.md locked architecture |
| Built-in job handlers | `internal/service/schedule/jobs/*.go` (pure Go) | each is a small adapter over existing services | Reuse `attachment.RunGC` etc. |
| Excel import streaming | `internal/service/import/material.go` (pure Go) | `excelize.StreamReader` + batch insert | Pure Go |
| Import progress hub | `internal/service/import/hub.go` (pure Go) | `sync.Map[jobId]chan ProgressEvent` | Service-layer; SSE handler reads |
| SSE handler | `internal/handler/import.go` (HTTP) | `http.Flusher` + `c.Request.Context().Done()` | TCP-level streaming |
| Sync config CRUD | `internal/service/sync/config.go` (pure Go) | wraps `sync_configs` table | Same pattern as material |
| Mock sync execution | `internal/service/sync/mock.go` (pure Go) | no real HTTP; deterministic seed | Out-of-scope says no real ERP |
| Sync retry | `internal/service/sync/retry.go` (pure Go) | re-run with same config | Simple; no auto-retry |
| Frontend report template mgmt | `web/src/views/ReportTemplateListView.vue` | uses `useReportTemplateStore` | Reuse Material-form templates |
| Frontend report generation | `web/src/views/ReportGenerateView.vue` | template + data picker + iframe preview + export | One-page flow |
| Frontend schedule mgmt | `web/src/views/ScheduleJobListView.vue` | jobs + log drawer | Reuse `el-table` |
| Frontend SSE consumer | `web/src/views/MaterialImportView.vue` | `EventSource` + progress bar | Native browser |
| Frontend sync mgmt | `web/src/views/SyncConfigListView.vue` | CRUD + run + log | Minimal admin |

---

## Code Examples

### Verifying Pattern 1: UpdateTemplate with version chain

```go
// Source: STATE.md D-08/D-09 forward-declared; RESEARCH §Pattern 1
// File: internal/service/report/template.go
type UpdateTemplateInput struct {
    Name    *string
    Type    *model.ReportType
    Format  *model.ReportFormat
    Content *string
}

func (s *Service) UpdateTemplate(ctx context.Context, a actor.Actor, id uint, in UpdateTemplateInput) (*model.ReportTemplate, error) {
    if !a.HasPerm(model.PermReportWrite) {
        return nil, service.ErrForbidden
    }
    var old model.ReportTemplate
    if err := s.DB.WithContext(ctx).First(&old, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, service.ErrNotFound
        }
        return nil, fmt.Errorf("lookup template: %w", err)
    }
    if in.Content != nil && hashContent(*in.Content) != old.TemplateHash {
        // 真的改版：旧版软停用
        if err := s.DB.WithContext(ctx).Model(&old).Update("enabled", false).Error; err != nil {
            return nil, fmt.Errorf("retire old version: %w", err)
        }
        newVersion := old.Version + 1
        newParentID := old.ID
        t := model.ReportTemplate{
            Code: old.Code,
            Name: derefOr(in.Name, string(old.Name)),
            Type: derefOrType(in.Type, old.Type),
            Format: derefOrFormat(in.Format, old.Format),
            Content: *in.Content,
            Enabled: true,
            Version: newVersion,
            ParentID: &newParentID,
            TemplateHash: hashContent(*in.Content),
        }
        if err := s.DB.WithContext(ctx).Create(&t).Error; err != nil {
            return nil, fmt.Errorf("create new version: %w", err)
        }
        return &t, nil
    }
    // 没真改：原地 update
    if in.Name != nil { old.Name = *in.Name }
    if in.Type != nil { old.Type = *in.Type }
    if in.Format != nil { old.Format = *in.Format }
    if err := s.DB.WithContext(ctx).Save(&old).Error; err != nil {
        return nil, fmt.Errorf("save template: %w", err)
    }
    return &old, nil
}
```

### Verifying Pattern 5: Cron dispatcher

```go
// Source: STATE.md D-25 locked + RESEARCH §Pattern 5
// File: internal/service/schedule/dispatcher.go
func (d *Dispatcher) tick(ctx context.Context) {
    var due []model.ScheduleJob
    if err := d.DB.WithContext(ctx).
        Where("status = ? AND next_run_at <= ?", model.JobStatusEnabled, time.Now()).
        Find(&due).Error; err != nil {
        slog.Error("dispatcher scan", "err", err)
        return
    }
    if len(due) == 0 {
        return
    }
    sys := buildSystemActor()
    sem := make(chan struct{}, 4)
    var wg sync.WaitGroup
    for i := range due {
        job := due[i]
        sem <- struct{}{}
        wg.Add(1)
        go func() {
            defer wg.Done()
            defer func() { <-sem }()
            d.dispatch(ctx, sys, job)
        }()
    }
    wg.Wait()
}
```

### Verifying Pattern 6: SSE handler

```go
// Source: WebFetch GGolang SSE example + RESEARCH §Pattern 6
// File: internal/handler/import.go
func (h *API) HandleImportStream(c *gin.Context) {
    jobID, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        Fail(c, service.CodeValidation, "invalid job id")
        return
    }
    a, _ := middleware.FromGin(c)
    if !a.HasPerm(model.PermImportMaterial) {
        Fail(c, service.CodeForbidden, "无权限")
        return
    }

    flusher, ok := c.Writer.(http.Flusher)
    if !ok {
        HTTPError(c, http.StatusInternalServerError, "streaming not supported")
        return
    }

    c.Writer.Header().Set("Content-Type", "text/event-stream")
    c.Writer.Header().Set("Cache-Control", "no-cache")
    c.Writer.Header().Set("Connection", "keep-alive")
    c.Writer.Header().Set("X-Accel-Buffering", "no")

    ch := h.ImportHub.Subscribe(uint(jobID))
    defer h.ImportHub.Unsubscribe(uint(jobID), ch)

    heartbeat := time.NewTicker(15 * time.Second)
    defer heartbeat.Stop()

    for {
        select {
        case <-c.Request.Context().Done():
            return
        case <-heartbeat.C:
            fmt.Fprintf(c.Writer, ": keepalive\n\n")
            flusher.Flush()
        case ev, ok := <-ch:
            if !ok {
                fmt.Fprintf(c.Writer, "event: done\ndata: {}\n\n")
                flusher.Flush()
                return
            }
            data, _ := json.Marshal(ev)
            fmt.Fprintf(c.Writer, "event: progress\ndata: %s\n\n", data)
            flusher.Flush()
        }
    }
}
```

---

## Assumptions Log

> Claims tagged `[ASSUMED]` need user confirmation before becoming locked decisions. The 2 new Go modules are the primary ASSUMED claims.

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `github.com/qax-os/excelize/v2 v2.10.1` is the latest stable line + Go 1.24 compatible | Standard Stack | LOW — library is well-established (688M+ downloads); v2.10+ requires Go 1.24 which matches our go.mod. If wrong, fall back to v2.8.x (last Go 1.20-compatible line). |
| A2 | `github.com/go-pdf/fpdf` is the maintained fork of `jung-kurt/gofpdf` | Standard Stack | LOW — fork is active, README mentions 2024-2025 commits. If abandoned, fall back to `signintech/gopdf` (slightly more complex API for CJK). |
| A3 | `text/template` is sufficient for RPT-01 {{placeholder}} + loop sections | Pattern 2 | LOW — standard library supports `{{.Field}}`, `{{range .List}}`, `{{if .Bool}}`, `{{- -}}` whitespace control. If user wants Jinja2-style filters, we'd need `Masterminds/sprig` (MIT license). |
| A4 | CGO_ENABLED=0 + pure-Go libraries can produce a valid PDF for a structured report | Pattern 3 | LOW — go-pdf/fpdf is battle-tested; CJK via embedded TTF is standard. If user wants HTML-styled PDF, we'd need to compromise story (no pure-Go HTML renderer). |
| A5 | SSE is sufficient for import progress (no WebSocket fallback) | Pattern 6 | MEDIUM — if user wants bidirectional (cancel import via SSE), we'd need POST endpoint. DATA-02 spec says "实时进度条"; cancel is a separate concern. |
| A6 | Excel import is column-positional, not header-name matched | Pattern 7 + DATA-01 | LOW — first row is the column header; subsequent rows are data. This is the simplest UX. If user wants header-name mapping, we'd add Phase 7 work. |
| A7 | Mock ERP/MES with deterministic seed is sufficient for demonstrating integration design | Pattern 7 | LOW — `Out of Scope` in REQUIREMENTS.md explicitly excludes real ERP/MES. |
| A8 | The Noto Sans SC TTF is SIL OFL 1.1 licensed and can be vendored + embedded | Pitfall 1 | LOW — Noto Fonts are explicitly SIL OFL; same license as the woff2 in `web/public/fonts/`. |
| A9 | `robfig/cron/v3` 5-field (no seconds) is sufficient for SCHED-01 | Pattern 5 | LOW — STATE.md uses 5-field; documented in spec. If user wants seconds, switch to `cron.WithSeconds()` parser. |
| A10 | 8 new RBAC codes are the right granularity (consolidated from 8-12 candidates) | C-17 / Standard Stack | MEDIUM — could be split finer (e.g., `report:write` vs `report:publish`); the planner can refactor if user disagrees. |
| A11 | `c.Request.Context().Done()` is the canonical way to detect client disconnect in Gin SSE | Pattern 6 | LOW — Gin 1.10 supports this; older `c.Writer.CloseNotify()` is deprecated. |
| A12 | `excelize/v2` `StreamReader` is the right streaming API for DATA-01 | Pattern 6 | LOW — `OpenFile` + `GetRows` is the alternative but OOMs on 10k+ rows. |
| A13 | Vendoring full Noto Sans SC TTF (~10MB) keeps binary under 50MB target | Pitfall 1 | MEDIUM — current binary is 41MB; adding 10MB → 51MB. If user wants strict <50MB, subset to GB2312 (~3MB). |
| A14 | RPT-01 versioning is "insert new row on hash change" pattern | Pattern 1 | LOW — this is the standard pattern; alternative is "store all versions in JSON column" but harder to query. |

---

## Open Questions

1. **PDF library final choice**: `go-pdf/fpdf` vs `johnfercher/maroto/v2` vs `signintech/gopdf` — research recommends `go-pdf/fpdf` for mature CJK + low-level control, but planner can flip if user prefers grid-style layout. **NEEDS USER SIGN-OFF** to lock before plan execution.
2. **Noto Sans SC TTF source**: We can vendor the upstream TTF from Noto Fonts GitHub repo OR subset the woff2 (does NOT work — woff2 is compressed; PDF lib needs TTF). **NEEDS USER SIGN-OFF** — bundle full set vs subset.
3. **Sync mock data shape**: Should ERP/MES mock return real-looking records (NCR data, batch data) or just count + message? **NEEDS USER SIGN-OFF** — affects seed complexity.
4. **HTML preview rendering**: Server-side `text/template` (returns HTML string) vs client-side Vue `v-html` (passes template + data to client)? **RECOMMENDED** server-side (consistent with PDF/Excel data binding); client-side would require shipping template content + variable keys to browser.
5. **Auto-report trigger frequency**: Daily? Weekly? Configurable per template? **RECOMMENDED** daily at 09:00 (configurable via cron spec); admin can edit.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go 1.24 | go.mod | ✓ already in PATH | 1.24.x | — |
| `robfig/cron/v3` | SCHED-01 | ✓ in go.mod | v3.0.1 | — |
| `excelize/v2` | RPT-04 + DATA-01 | ✗ new dep | (v2.10.1 recommended) | v2.8.x (Go 1.20 compatible) |
| `go-pdf/fpdf` | RPT-03 | ✗ new dep | (v1.4.x recommended) | `signintech/gopdf` (more complex CJK API) |
| Node 22+ | web dev | ✓ already in PATH | — | — |
| Vue 3.5 | web | ✓ in package.json | 3.5.x | — |
| Element Plus 2.10 | web | ✓ in package.json | 2.10.x | — |
| Noto Sans SC TTF | RPT-03 CJK | ✗ to vendor | — | bundle subset (~3MB); vendor via `//go:embed` |

**Missing dependencies with no fallback**: none (all have fallbacks).

**Missing dependencies with fallback**: 2 NEW Go modules + 1 TTF binary. Cross-compile smoke test (`CGO_ENABLED=0 go build` on Windows + `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build`) catches all cgo/drives-mismatch issues.

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | `go test` (built-in) + `node --test` (built-in for FE) |
| Config file | `go.mod` + `package.json` (no separate test config) |
| Quick run command | `go test ./internal/service/{report,schedule,import,sync}/... -short` |
| Full suite command | `go test ./... && (cd web && npm run test:fishbone && npm run test:dsteps)` (reuses Phase 4-5 test scripts) |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| RPT-01 | Create template + version chain | unit | `go test ./internal/service/report/... -run TestUpdateTemplate_VersionChain -v` | ❌ Wave 0 |
| RPT-02 | Render HTML preview | unit | `go test ./internal/service/report/... -run TestRenderHTML -v` | ❌ Wave 0 |
| RPT-03 | Render PDF (verify CJK) | unit | `go test ./internal/service/report/... -run TestRenderPDF_ContainsChinese -v` | ❌ Wave 0 |
| RPT-04 | Render Excel | unit | `go test ./internal/service/report/... -run TestRenderExcel_OpensInExcel -v` | ❌ Wave 0 |
| RPT-05 | Template sections (header/info/table/conclusion/sign) | unit | `go test ./internal/service/report/... -run TestRenderTemplate_AllSections -v` | ❌ Wave 0 |
| SCHED-01 | List jobs + cron expr + status | unit | `go test ./internal/service/schedule/... -run TestListJobs -v` | ❌ Wave 0 |
| SCHED-02 | Enable/disable + manual trigger | unit | `go test ./internal/service/schedule/... -run TestTriggerManual -v` | ❌ Wave 0 |
| SCHED-03 | Log records start/end/status/message | unit | `go test ./internal/service/schedule/... -run TestDispatch_WritesLog -v` | ❌ Wave 0 |
| SCHED-04 | Built-in 3 tasks run on schedule | unit | `go test ./internal/service/schedule/... -run TestBuiltinJobs -v` | ❌ Wave 0 |
| DATA-01 | Stream Excel import + batch insert | unit | `go test ./internal/service/import/... -run TestStreamImport_Batch100 -v` | ❌ Wave 0 |
| DATA-02 | SSE progress push | unit | `go test ./internal/service/import/... -run TestHub_PublishSubscribe -v` | ❌ Wave 0 |
| DATA-03 | Failure download | unit | `go test ./internal/service/import/... -run TestFailureReport -v` | ❌ Wave 0 |
| DATA-04 | ERP/MES config CRUD + mock run | unit | `go test ./internal/service/sync/... -run TestMockRun -v` | ❌ Wave 0 |
| DATA-05 | Sync log + retry | unit | `go test ./internal/service/sync/... -run TestRetry -v` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit**: `go test ./internal/service/{report,schedule,import,sync}/... -short`
- **Per wave merge**: `go test ./... && (cd web && npm run test:fishbone && npm run test:dsteps) && bash scripts/check_layering.sh`
- **Phase gate**: Full suite green + `CGO_ENABLED=0 go build` (Windows) + `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build` (cross) + `vue-tsc --noEmit` + `npm run build` + endpoints live-curled

### Wave 0 Gaps

- [ ] `internal/service/report/{template,render,pdf,excel,instance,errors}.go` + 5 test files
- [ ] `internal/service/schedule/{dispatcher,jobs,instance,errors}.go` + 3 job handlers + 4 test files
- [ ] `internal/service/import/{material,hub,failure_report,errors}.go` + 3 test files
- [ ] `internal/service/sync/{config,mock,retry,errors}.go` + 3 test files
- [ ] `internal/handler/{report,schedule,import,sync}.go` (4 new handler files)
- [ ] `internal/assets/fonts/NotoSansSC-Regular.ttf` (vendor binary)
- [ ] `web/src/api/{report,schedule,import,sync}.ts` (4 new client API files)
- [ ] `web/src/stores/{reportTemplate,reportInstance,scheduleJob,importJob,syncConfig}.ts` (5 new Pinia stores)
- [ ] `web/src/views/{ReportTemplateListView,ReportTemplateFormView,ReportGenerateView,ScheduleJobListView,MaterialImportView,SyncConfigListView,SyncLogListView}.vue` (7 new views)
- [ ] `web/src/components/{report,schedule,import}/*.vue` (6+ new components)
- [ ] Framework installs: `go get github.com/qax-os/excelize/v2@v2.10.1` + `go get github.com/go-pdf/fpdf@v1.4.x` — both must pass `go build` + cross-compile smoke

### Human Smoke Verification (no automated test can replace)

- **Visual PDF correctness**: Open exported PDF in Edge/Acrobat; verify Chinese glyphs render correctly, table layout is readable, header is bold, page break logic correct.
- **Visual Excel correctness**: Open exported XLSX in Excel/WPS; verify Chinese glyphs render, column widths are appropriate, headers are bold with gray fill, conclusion merges columns.
- **SSE progress UX**: Upload a 1000-row Excel; progress bar should rise smoothly to 100%; if browser tab closes mid-import, server should not leak goroutines (test with `pprof`).
- **Cron dispatcher behavior**: Set a `next_run_at = NOW() - 1s` schedule_job via DB; wait 1m; verify `schedule_logs` row appears with correct status.
- **Mock sync determinism**: Run same `sync_config` twice with same ID; verify `records_in` and `records_out` are identical (deterministic seed).
- **PDF file size**: Full report should be < 500KB; if not, font may be embedding un-subsetted glyphs.

---

## Sources

### Primary (HIGH confidence)

- `internal/model/{report,schedule,sync}.go` — 6 forward-declared models (Phase 1 ARCHITECTURE)
- `internal/model/schedule.go` line 28-29 — cron architecture locked in comment
- `internal/model/rbac.go` — existing RBAC roles + matrix
- `internal/service/errors.go` — sentinel codes 10001-10064, gap to 10065+
- `internal/service/attachment/gc.go` — `RunGC(ctx, a)` signature confirmed
- `internal/service/ncr/service.go` — NCR model fields available for auto-report
- `internal/handler/{api,router,api_error}.go` — DI struct + 5-step route order + envelope pattern
- `internal/db/migrate.go` — AllModels already includes 6 Phase 6 models
- `internal/db/seed.go` — seed pattern + permDescriptions map
- `internal/handler/router.go` — `PermMaterialGC` endpoint layout pattern
- `cmd/server/main.go` — service injection pattern (append-only)
- `internal/config/config.go` — env vars pattern
- `web/src/api/http.ts` — `ApiEnvelope` + interceptor
- `web/src/router/index.ts` — Vue Router meta perm pattern
- `web/src/styles/_tokens.css` — ANSI Z535 + copper + hairlines (no new tokens needed)
- `web/public/fonts/NotoSansSC-Regular.woff2` (1.1MB) — vendor pattern (Sliced Subset, fontsource)
- `web/package.json` — pinned frontend deps
- `go.mod` — pinned Go deps (robfig/cron already in; 2 NEW pending)

### Secondary (MEDIUM confidence)

- [WebFetch: maroto Chinese invoice example](https://github.com/johnfercher/maroto/tree/main/examples/chinese-invoice) — CJK font registration pattern
- [WebFetch: maroto v2 table layout](https://maroto.io/docs/v2/table) — Row/Col grid API
- [WebFetch: signintech/gopdf](https://github.com/signintech/gopdf) — pure-Go PDF; ttf via fontmaker
- [WebFetch: go-pdf/fpdf](https://github.com/go-pdf/fpdf) — actively maintained gofpdf fork; CJK via AddUTF8Font
- [WebFetch: excelize v2.10.x release notes](https://www.cnblogs.com/xuri/p/19636833/excelize_v2_10_1) — Requires Go 1.24+, StreamWriter/Reader
- [WebSearch: Gin SSE pattern](https://pkg.go.dev/net/http#Flusher) — `http.Flusher` + `c.Request.Context().Done()` standard pattern
- [WebSearch: robfig/cron v3](https://github.com/robfig/cron) — `@every 1m` + `cron.NewParser`; 5-field default; with-seconds is opt-in
- STATE.md D-08/D-09 — Phase 1 forward-declared report_version fields
- STATE.md D-25 — cron architecture preservation rule
- `internal/db/seed.go` `seedNcrsInto` — ncr seed pattern; reuses `phase3DemoBatchAndTask` for auto-report target

### Tertiary (LOW confidence)

- [WebSearch: xuri/excelize stream](https://xuri.me/excelize/en/stream.html) — StreamReader usage (not verified in 2026 release)
- [WebSearch: Go text/template html](https://pkg.go.dev/text/template) — standard library; verified against existing model/render patterns

---

## Metadata

**Confidence breakdown**:
- Standard stack: **MEDIUM** — 2 new Go modules + 1 TTF binary; slopcheck unavailable; all needs `go get` + cross-compile smoke before code
- Architecture: **HIGH** — Phase 1-5 invariants copied forward; cron architecture pre-locked in model comment
- Pitfalls: **MEDIUM** — PDF library CJK is the biggest unknown; noto-sans-sc subset vs full set is a planner decision
- Forward declarations: **HIGH** — 6 models confirmed in `internal/db/migrate.go` `AllModels()`

**Research date:** 2026-08-09
**Valid until:** 2026-08-23 (14 days; Phase 6 plan should be executed within 1 week of this research)
