---
phase: 06-report-sched
plan: 02a
type: execute
wave: 2
depends_on: [06-01b]
files_modified:
  - go.mod
  - go.sum
  - internal/assets/embed.go
  - internal/assets/fonts/NotoSansSC-Regular.ttf
  - internal/service/errors.go
  - internal/service/report/template.go
  - internal/service/report/render.go
  - internal/service/report/pdf.go
  - internal/service/report/excel.go
  - internal/service/report/instance.go
  - internal/service/report/errors.go
  - internal/service/report/autoreport.go
  - internal/service/schedule/jobs/auto_report.go
  - internal/handler/report.go
  - cmd/server/main.go
autonomous: false
requirements: [RPT-01, RPT-02, RPT-03, RPT-04, RPT-05]
must_haves:
  truths:
    - Admin can create versioned report templates with placeholder syntax; updated content creates version+1 with ParentID.
    - Server renders HTML preview via text/template (auto-escapes bound data), PDF with embedded CJK font, and Excel with styled header/conclusion/signature.
    - The auto-report built-in job uses a concrete ReportGenerator impl that calls GenerateForBatch against the real report Service.
  artifacts:
    - path: internal/service/report/template.go
      provides: SHA-256 version-chain CRUD service
    - path: internal/service/report/render.go
      provides: server-side text/template HTML rendering (Q4 default)
    - path: internal/service/report/pdf.go
      provides: pure-Go PDF rendering with embedded Noto Sans SC TTF (Q1 default)
    - path: internal/service/report/excel.go
      provides: pure-Go Excel rendering with CJK font + styled sections
    - path: internal/service/report/autoreport.go
      provides: ReportGenerator concrete impl bridging schedule/jobs → report.Service (per 06-01a ReportGenerator interface)
    - path: internal/handler/report.go
      provides: report handler filling router stubs from 06-01b
  key_links:
    - from: internal/service/schedule/jobs/auto_report.go (modified)
      to: internal/service/report/autoreport.go
      via: dispatcher.SetReportGenerator(autoreportAdapter) called from main.go wiring in 06-02a
    - from: internal/handler/report.go
      to: internal/service/report/*.go
      via: typed service calls + sentinel envelope mapping
threat_model:
  trust_boundaries:
    - admin-authored template content to server renderer and browser preview
    - report context identifiers to database queries (BatchID → inspections)
    - generated binary response to browser download
  stride:
    - id: T-06-02-1
      category: Tampering/Information Disclosure (HTML injection → XSS)
      component: report HTML preview (Q4 server-side text/template)
      disposition: mitigate
      mitigation: use text/template (NOT html/template) for HTML preview — bound data is auto-escaped; template content is admin-only; never template content.HTML() on bound data
    - id: T-06-02-2
      category: Elevation (SSRF via {{include}} syntax)
      component: template parser
      disposition: mitigate
      mitigation: whitelist directive syntax — only {{.Field}}, {{range .List}}...{{end}}, {{if .Bool}}...{{end}} supported; DO NOT implement {{include "url"}} or any directive that fetches external resources
    - id: T-06-02-3
      category: Information Disclosure / DoS (PDF font-subset leakage / binary size)
      component: PDF render path
      disposition: mitigate
      mitigation: use go-pdf/fpdf AddUTF8FontFromBytes with subset enabled; assert PDF file size < 500KB per VALIDATION.md manual smoke; reject templates whose render would exceed this at save-time
    - id: T-06-02-4
      category: Denial of Service (large template / unbounded loop / page cap)
      component: template service and renderers
      disposition: mitigate
      mitigation: enforce template.Content size ≤ 64KB at save-time (HTTP 400); loop iteration cap ≤ 1000 in RenderHTML; PDF output page cap ≤ 50 pages (add page break logic)
    - id: T-06-02-5
      category: Tampering
      component: report version chain
      disposition: mitigate
      mitigation: SHA-256 content hash controls immutable successor creation; old version disabled transactionally; concurrent edits via SQL UPDATE row-lock
    - id: T-06-02-6
      category: Tampering (ReportGenerator injection)
      component: schedule Dispatcher.SetReportGenerator wiring
      disposition: mitigate
      mitigation: dispatcher.SetReportGenerator() called ONCE at main.go startup after both schedule.Dispatcher and report.Service are constructed; nil-check guard before invoking
    - id: T-06-02-SC
      category: Tampering
      component: excelize/v2 + go-pdf/fpdf installs
      disposition: mitigate
      mitigation: blocking human legitimacy confirmation precedes installation (Q1 + Q2 checkpoints); reject any SLOP package via slopcheck; pin exact versions (excelize/v2 v2.10.1, go-pdf/fpdf v1.4.x)
---
<objective>
Deliver the report backend vertical slice: template versioning, server-side HTML preview, PDF + Excel rendering, sentinels, vendored Noto Sans SC TTF, and the concrete ReportGenerator implementation that 06-01a's interface requires.

Wave 2 slice A. Depends on 06-01b (cross-cutting wiring + route stubs). Report frontend lives in 06-02b. No new GORM models — reuse existing ReportTemplate and ReportInstance. Append-only sentinels 10021-10029.

Q1 (PDF lib), Q2 (TTF size), Q4 (HTML preview tier) are LOCKED DEFAULTS but require user confirmation in Task 1 before installation proceeds (checkpoint:human-verify gate).
</objective>
<execution_context>
@$HOME/.claude/get-shit-done/workflows/execute-plan.md
@$HOME/.claude/get-shit-done/templates/summary.md
</execution_context>
<context>
@.planning/PROJECT.md
@.planning/ROADMAP.md
@.planning/STATE.md
@.planning/phases/06-report-sched/06-RESEARCH.md §Patterns 1-4 lines 432-814 + Validation Architecture lines 1574-1634 + Assumptions Log A1-A4
@.planning/phases/06-report-sched/06-PATTERNS.md report assignments (paths: internal/service/report/{template,render,pdf,excel,instance,errors}.go + internal/handler/report.go)
@.planning/phases/06-report-sched/06-VALIDATION.md §Checkpoint Triggers (Q1, Q2, Q4)
@internal/model/report.go (lines 1-73 — fields, Phase 6 D-08/D-09 forward-declared)
@internal/service/ncr/errors.go (re-export pattern)
@internal/service/errors.go (sentinel append-only)
@internal/handler/material.go (lines 1-100 — handler DTO + envelope pattern)
@internal/handler/router.go (routes already added in 06-01b)
@internal/service/schedule/jobs/auto_report.go (ReportGenerator interface from 06-01a)
@cmd/server/main.go (currently has dispatcher := schedule.NewDispatcher(gdb, nil); 06-02a wires concrete adapter)
</context>
<tasks>
<task type="checkpoint:human-verify" gate="blocking-human">
  <name>Task 1: Confirm PDF library, Noto Sans SC font asset, and HTML preview tier (Q1, Q2, Q4)</name>
<read_first>.planning/phases/06-report-sched/06-VALIDATION.md §Checkpoint Triggers (Q1, Q2, Q4); .planning/phases/06-report-sched/06-RESEARCH.md §Assumptions Log (A1, A2, A4); .planning/phases/06-report-sched/06-RESEARCH.md §Patterns 2-4 lines 551-814</read_first>
<what-built>No packages are installed before this gate. The plan proposes the locked defaults below. Concrete choices are subject to user approval.</what-built>
<how-to-verify>
**Q1**: Confirm `github.com/go-pdf/fpdf v1.4.x` (recommended — mature CJK, low-level cell API) over `johnfercher/maroto/v2` (Bootstrap-style grid) or `signintech/gopdf` (more complex API). Verify the package on pkg.go.dev/github.com/go-pdf/fpdf and GitHub that it is pure Go (no cgo imports in its dependency tree).
**Q2**: Confirm full Noto Sans SC TTF ~10MB set (renders any Chinese glyph) over subset ~3MB (rare chars may render as □). Verify the file is SIL OFL licensed for vendoring.
**Q4**: Confirm server-side `text/template` rendering (returns HTML string) over client-side Vue `v-html` (ships template + data to browser). Server-side is consistent with PDF/Excel data binding and auto-escapes bound data.
</how-to-verify>
<resume-signal>Type "approved" to use all locked defaults, or state Q1/Q2/Q4 changes explicitly. To switch to maroto/gopdf/subset/client-v-html, name the alternative.</resume-signal>
<prompt>
**Q1 (PDF library)**: Locked default is `go-pdf/fpdf v1.4.x`. Confirm or override.
**Q2 (Noto Sans SC TTF)**: Locked default is full set ~10MB. Confirm or override.
**Q4 (HTML preview rendering tier)**: Locked default is server-side `text/template`. Confirm or override.
</prompt>
<acceptance_criteria>executor pauses at this task and surfaces all 3 questions to user via AskUserQuestion. Execution proceeds only after explicit user confirmation per question OR user accepts all defaults by skipping. No packages installed before gate passes.</acceptance_criteria>
</task>
<task type="auto" tdd="true">
  <name>Task 2: Implement report template, rendering, instance, sentinels, and vendored Noto Sans SC TTF</name>
<files>go.mod, go.sum, internal/assets/embed.go, internal/assets/fonts/NotoSansSC-Regular.ttf, internal/service/errors.go, internal/service/report/template.go, internal/service/report/render.go, internal/service/report/pdf.go, internal/service/report/excel.go, internal/service/report/instance.go, internal/service/report/errors.go, internal/service/report/autoreport.go, internal/service/schedule/jobs/auto_report.go, internal/handler/report.go</files>
<read_first>internal/model/report.go (lines 1-73); internal/service/material/service.go (Create/Update shape, lines 19-110); internal/service/ncr/service.go (lines 223-326 GetDetail + List patterns); internal/service/ncr/errors.go (lines 1-36 — re-export pattern); internal/service/errors.go (lines 14-100 — sentinel append-only); internal/handler/material.go (lines 1-100 — DTO + envelope + writeXxxError); .planning/phases/06-report-sched/06-RESEARCH.md §Patterns 1-4 lines 432-814 (template versioning, text/template render, go-pdf/fpdf, excelize/v2); .planning/phases/06-report-sched/06-PATTERNS.md report/{template,render,pdf,excel,instance,errors}.go paths (canonical); .planning/phases/06-report-sched/06-PATTERNS.md §Handler envelope + Routes (already wired by 06-01b)</read_first>
<behavior>
- Template content hash unchanged → in-place metadata update (no new version row)
- Template content hash changed → old row enabled=false, new row created with Version=old+1, ParentID=&old.ID
- RenderHTML binds ReportData sections and returns HTML string with bound values present
- RenderPDF returns bytes containing Chinese glyphs (CJK glyph "测" or "异常" present in extracted text or stringifiable form)
- RenderExcel returns bytes that open in Excel (signature "PK\\x03\\x04" + sheet name "Report"); styled header + merged conclusion + signature row
- GenerateForBatch persists ReportInstance row and returns consistent structured context
</behavior>
<action>After package approval gate, pin excelize/v2 v2.10.1 and go-pdf/fpdf v1.4.x via go get. Vendor full NotoSansSC-Regular.ttf into internal/assets/fonts/. Create internal/assets/embed.go with //go:embed fonts/NotoSansSC-Regular.ttf + fs.Sub wrapper. DO NOT modify .gitattributes (it already has `*.ttf binary` per PATTERNS.md line 14, verified) — verify via `grep '*.ttf binary' .gitattributes` exits 0 and stop if missing.

Create internal/service/report/template.go — Service struct { DB *gorm.DB }, NewService(db), CreateTemplate/ListTemplates/GetTemplate/UpdateTemplate with SHA-256 version chain. CreateTemplate validates Content size ≤ 64KB at save (T-06-02-4). UpdateTemplate computes SHA-256(Content); if hash unchanged → in-place metadata update; if changed → tx{Update(old.ID, "enabled", false); Create(new row with ParentID=&old.ID, Version=old.Version+1)}.

Create internal/service/report/render.go — ReportData struct + ItemRow + SignatureRow + RenderHTML(content, data) (string, error) using text/template. Loop iteration cap ≤ 1000 (T-06-02-4). Whitelist template directives — no {{include}} or external resource loading (T-06-02-2). text/template auto-escapes bound data (T-06-02-1).

Create internal/service/report/pdf.go — RenderPDF(data, templateContent) ([]byte, error) using go-pdf/fpdf. Load TTF via assets.Fonts() FS + pdf.AddUTF8FontFromBytes("noto", "", ttfBytes). Output to bytes.Buffer. Manual page break when GetY() > 280. Page cap ≤ 50 (T-06-02-4). All service files under internal/service/report/** remain free of gin/net/http imports (B5 acceptance criteria).

Create internal/service/report/excel.go — RenderExcel(data) ([]byte, error) using excelize/v2 NewFile + StreamWriter. Set Noto Sans SC font on all cells (Calibri default lacks CJK). Bold gray header, column widths, inspection rows, merged conclusion, signature row.

Create internal/service/report/instance.go — GenerateForBatch(ctx, a, batchID, templateID) (instanceID uint, error). Loads Batch + TestRecords, constructs ReportData, renders PDF + XLSX, persists ReportInstance row (file_path set to "" — bytes held in memory until /export endpoint retrieves).

Create internal/service/report/errors.go — re-export sentinels 10021-10029 following ncr/errors.go pattern (B5 layering invariant). Append to internal/service/errors.go (preserve CodeReportTemplateOld=10020 and all existing codes; append 10021-10029 contiguous). Sentinels: ErrTemplateNotFound, ErrTemplateHashMismatch, ErrTemplateContentInvalid, ErrTemplateTooLarge, ErrInstanceNotFound, ErrInstanceFileMissing, ErrRenderFailed, ErrPdfFontMissing, ErrUnsupportedFormat.

Create internal/service/report/autoreport.go — ReportServiceAdapter struct{ Svc *report.Service } implementing the ReportGenerator interface from 06-01a: func (a *ReportServiceAdapter) GenerateForBatch(ctx, actor, batchID, templateID) (uint, error) { return a.Svc.GenerateForBatch(ctx, actor, batchID, templateID) }. This is the concrete impl that 06-01a's auto_report.go delegates to.

Modify internal/service/schedule/jobs/auto_report.go — the existing AutoReportCompletedBatch handler now receives the ReportGenerator via the dispatcher's interface field (set in main.go via dispatcher.SetReportGenerator(adapter)). No code change to handler signature; just ensure the interface lookup happens at dispatch time, not at handler registration.

Create internal/handler/report.go — thin DTO handler filling router stubs from 06-01b. Endpoints: HandleListReportTemplates, HandleGetReportTemplate, HandleCreateReportTemplate, HandleUpdateReportTemplate, HandleDeleteReportTemplate (PermReportRead/PermReportWrite gated by 06-01b router), HandleGenerateReport (POST /reports/generate), HandleGetReportInstance (GET /reports/:id/preview returns HTML), HandleExportPDF (GET /reports/:id/pdf), HandleExportExcel (GET /reports/:id/excel). writeReportError switches over sentinels 10021-10029 + ErrValidation + ErrConflict.</action>
<verify><automated>go test ./internal/service/report/... -run 'Test(UpdateTemplate_VersionChain|RenderHTML|RenderPDF_ContainsChinese|RenderExcel_OpensInExcel|RenderTemplate_AllSections|GenerateForBatch|ReportGeneratorImpl)' -v && go test ./internal/handler/... -run Report -v && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...</automated></verify>
<acceptance_criteria>errors.go preserves 10020, 10054-10064, 10070-10074 and adds 10021-10029 contiguous; changed template content creates ParentID and incremented Version (test asserts); POST preview returns HTML string containing company/product/table/conclusion/signature values; PDF bytes contain Chinese glyph (test extracts text or checks PDF font dict for "Noto"); XLSX opens as valid Excel (test checks signature "PK\\x03\\x04" + first sheet "Report"); GenerateForBatch persists ReportInstance row with template_id, batch_id, generated_at; ReportGenerator impl passes interface satisfaction test (compile-time + test calling Svc.GenerateForBatch via adapter); all files under internal/service/report/** remain free of gin/net/http imports; scripts/check_layering.sh exits 0; cross-compile exits 0; .gitattributes contains `*.ttf binary` (no edit performed); named tests exit 0.</acceptance_criteria>
<done>Report backend slice complete: templates (version chain), HTML preview (server-side text/template), PDF (CJK font), Excel (styled), sentinels, vendored TTF, ReportGenerator impl. Report frontend lands in 06-02b. Handler endpoints wired to routes that 06-01b already registered.</done>
</task>
</tasks>
<verification><automated>go test ./... && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./... && cd web && npx vue-tsc --noEmit && npm run build</automated><human-check>Open the generated PDF in Edge/Acrobat and verify Chinese glyphs render, all 5 sections (header/product/table/conclusion/signature) are visible, page break logic correct; PDF file size under 500KB. Open the generated XLSX in Excel/WPS and verify Chinese glyphs, column widths, bold gray header, merged conclusion, signature row.</human-check></verification>
<success_criteria>RPT-01..05 demonstrable from template versioning through server-side HTML preview to PDF/Excel export. ReportGenerator interface concrete impl ready so 06-02a main.go wiring activates auto-report built-in against real report service.</success_criteria>
<output>Create `.planning/phases/06-report-sched/06-02a-SUMMARY.md` when done</output>