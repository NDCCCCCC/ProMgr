---
phase: 06-report-sched
plan: 01b
type: execute
wave: 1
depends_on: [06-01a]
files_modified:
  - internal/handler/schedule.go
  - internal/handler/report.go
  - internal/handler/import.go
  - internal/handler/sync.go
  - internal/handler/api.go
  - internal/handler/router.go
  - cmd/server/main.go
  - web/src/api/schedule.ts
  - web/src/stores/scheduleJob.ts
  - web/src/views/ScheduleJobListView.vue
  - web/src/components/schedule/CronExpressionLabel.vue
  - web/src/components/schedule/ScheduleLogDrawer.vue
  - web/src/router/index.ts
  - web/src/views/LayoutView.vue
autonomous: false
requirements: [SCHED-01, SCHED-02, SCHED-03, SCHED-04]
must_haves:
  truths:
    - Admin can list/enable/disable/trigger scheduled jobs from the browser; logs drawer shows past runs.
    - System actor with all perms is constructed in main.go and passed to dispatcher.Start.
    - All Phase 6 service placeholders + API struct fields + routes are wired in 06-01b even though report/import/sync handlers are filled in by later plans.
  artifacts:
    - path: internal/handler/schedule.go
      provides: schedule handler with sentinel envelope mapping (codes 10070-10074)
    - path: internal/handler/api.go
      provides: API struct with appended ReportTemplate/ReportInstance/ScheduleJob/ImportJob/SyncConfig/ImportHub/Dispatcher fields
    - path: cmd/server/main.go
      provides: system actor construction + dispatcher.Start + cross-cutting wiring
    - path: web/src/views/ScheduleJobListView.vue
      provides: admin job management UI with enable switch, manual trigger, log drawer
  key_links:
    - from: cmd/server/main.go
      to: internal/service/schedule.Dispatcher
      via: actor.Actor{UserID:0, Username:"system", Role:RoleAdmin, Perms:AllPermCodes} passed to Start
    - from: internal/handler/router.go
      to: internal/handler/api.go
      via: appended v1 groups for /schedule/jobs, /report-templates, /reports, /import/materials, /sync/configs, /sync/logs
threat_model:
  trust_boundaries:
    - admin HTTP request to schedule mutation endpoints
    - cron scheduler to database and built-in handlers
  stride:
    - id: T-06-01b-1
      category: Tampering/Elevation
      component: schedule mutation endpoints
      disposition: mitigate
      mitigation: enforce admin PermScheduleWrite in middleware.RequirePerm + handler-level service perm check; manual trigger requires PermScheduleWrite
    - id: T-06-01b-2
      category: Tampering
      component: system actor wiring
      disposition: mitigate
      mitigation: buildSystemActor() only invoked after middleware.LoadActorCache; Perms is map from AllPermCodes; UserID is 0
    - id: T-06-01b-3
      category: Tampering
      component: cross-cutting route stubs added in 06-01b
      disposition: mitigate
      mitigation: route stubs registered with middleware.JWT + middleware.RequirePerm gate; handlers filled in by 06-02a/06-03a/06-03b before any real request; gin handler panic caught by middleware.Recovery()
    - id: T-06-01b-SC
      category: Tampering
      component: dependency installation
      disposition: mitigate
      mitigation: 0 new packages in this plan
---
<objective>
Wire the scheduler slice end-to-end: admin schedule handler + frontend UI, plus all Phase 6 cross-cutting wiring (API struct fields, NewAPI signature, main.go service construction, system actor, dispatcher.Start, router.go route stubs for ALL Phase 6 groups so later plans only implement handlers).

This is the second slice of Wave 1. Depends on 06-01a (scheduler service backend + ReportGenerator interface). 06-02a implements the ReportGenerator interface and main.go picks up the concrete impl; 06-03a/06-03b implement import/sync handlers that the router stubs already point at.

The Q5 checkpoint pauses here to confirm auto-report cadence before frontend is committed (gates the locked default "0 9 * * *").
</objective>
<execution_context>
@$HOME/.claude/get-shit-done/workflows/execute-plan.md
@$HOME/.claude/get-shit-done/templates/summary.md
</execution_context>
<context>
@.planning/PROJECT.md
@.planning/ROADMAP.md
@.planning/STATE.md
@.planning/phases/06-report-sched/06-RESEARCH.md §Patterns 5 and 7, lines 263-1214
@.planning/phases/06-report-sched/06-PATTERNS.md pattern assignments #16-22, #31-40, #43-68
@.planning/phases/06-report-sched/06-VALIDATION.md §Checkpoint Triggers (Q5)
@internal/model/schedule.go
@internal/model/rbac.go
@internal/service/attachment/gc.go
@internal/handler/api.go (lines 30-76 — API struct + NewAPI append-only pattern)
@internal/handler/router.go (lines 240-324 — NCR group shape to mirror for new groups)
@cmd/server/main.go (lines 86-118 — append-only service construction)
@web/src/api/ncr.ts (typed wrappers + NCR_CODES pattern)
@web/src/stores/ncr.ts (lines 26-27 + 71-100 — snapshot begin/commit/rollback)
@web/src/views/MaterialListView.vue (ElTableV2 scoped CSS pattern)
</context>
<tasks>
<task type="auto">
  <name>Task 1: Append API struct + NewAPI + main.go + router.go cross-cutting wiring with schedule handler</name>
  <files>internal/handler/api.go, internal/handler/router.go, internal/handler/schedule.go, internal/handler/report.go, internal/handler/import.go, internal/handler/sync.go, cmd/server/main.go</files>
<read_first>internal/handler/api.go (lines 30-76 — current API struct + NewAPI signature); internal/handler/router.go (lines 240-324 — NCR group shape to mirror); internal/handler/ncr.go (lines 200-239 — writeNcrError sentinel switch pattern); cmd/server/main.go (lines 86-118 — service construction block); internal/service/schedule/dispatcher.go (after 06-01a creation — NewDispatcher signature); .planning/phases/06-report-sched/06-PATTERNS.md §Append-Only Service Construction; .planning/phases/06-report-sched/06-PATTERNS.md §Route Registration Append-Only</read_first>
<action>Append to internal/handler/api.go (D-27 — never reorder): add 7 fields at the end of API struct — ScheduleJob *schedule.Service, ReportTemplate *report.Service, ReportInstance *report.Service, ImportJob *importSvc.Service, SyncConfig *sync.Service, ImportHub *importSvc.Hub, Dispatcher *schedule.Dispatcher. Extend NewAPI signature with 7 params at the end; place the call site accordingly.

Append to internal/handler/router.go (D-27 — append BEFORE the closing brace of v1 := r.Group("/api/v1") block at line 337, AFTER the existing NCR block at lines 240-324):
- /report-templates group (6 endpoints; concrete paths per checker B1):
  GET "", POST "", GET "/:id", PUT "/:id", DELETE "/:id"  (gated by PermReportRead/PermReportWrite)
- /reports group (4 endpoints):
  POST "/generate" (PermReportGenerate), GET "/:id/preview" (PermReportRead, returns HTML), GET "/:id/pdf" (PermReportGenerate), GET "/:id/excel" (PermReportGenerate)
- /schedule/jobs group (5 endpoints):
  GET "", GET "/:id", PATCH "/:id", POST "/:id/trigger", GET "/:id/logs" (gated by PermScheduleRead/PermScheduleWrite)
- /import/materials group (4 endpoints):
  POST "" (PermImportMaterial), GET "/:job_id" (PermImportMaterial), GET "/:job_id/stream" (JWT-only, no RequestID middleware — token via ?token= per PATTERNS.md EventSource option a), GET "/:job_id/failures" (PermImportMaterial)
- /sync/configs group (5 endpoints):
  GET "", POST "", PATCH "/:id", DELETE "/:id", POST "/:id/run" (gated by PermSyncRead/PermSyncWrite)
- /sync/logs group (2 endpoints):
  GET "", POST "/:id/retry" (PermSyncRead/PermSyncWrite)

Create stub handler files so all router-referenced symbols compile in 06-01b (T-06-01b-3 mitigation — stubs return HTTP 501, owning plans overwrite with real implementations):
- internal/handler/report.go: stub methods on *API — HandleListReportTemplates, HandleCreateReportTemplate, HandleGetReportTemplate, HandleUpdateReportTemplate, HandleDeleteReportTemplate, HandleGenerateReport, HandleGetReportInstance (preview), HandleExportPDF, HandleExportExcel. Method names aligned with owning plan 06-02a + PATTERNS.md router canonical block (lines 690-701). Overwritten by 06-02a.
- internal/handler/import.go: stub methods — HandleImportMaterials, HandleGetImportJob, HandleImportStream (must set Content-Type: text/event-stream + WriteHeader(200) then return; SSE impl in 06-03a), HandleDownloadImportFailures. Method names aligned with owning plan 06-03a + PATTERNS.md (lines 717-718). Overwritten by 06-03a.
- internal/handler/sync.go: stub methods — HandleListSyncConfigs, HandleCreateSyncConfig, HandleUpdateSyncConfig, HandleDeleteSyncConfig, HandleRunSync, HandleListSyncLogs, HandleRetrySyncLog. Overwritten by 06-03b.
Each stub body: `c.JSON(http.StatusNotImplemented, handler.Envelope{Code: <placeholder>, Message: "not implemented — pending <owning-plan>"})`. This keeps `go build ./...` green at end of 06-01b (Task 1 verify); owning plans replace these files with real implementations.

Append to cmd/server/main.go (D-27 — never reorder, place AFTER ncrSvc construction):
- Construct: reportTemplateSvc := report.NewService(gdb); reportInstanceSvc := report.NewService(gdb); scheduleSvc := schedule.NewService(gdb); importSvcSvc := importSvc.NewService(gdb); syncSvc := sync.NewService(gdb); importHub := importSvc.NewHub(); dispatcher := schedule.NewDispatcher(gdb, nil)  // ReportGenerator nil here; 06-02a registers concrete impl via dispatcher.SetReportGenerator(reportAdapter)
- Build system actor: permsSet := make(map[string]struct{}); for _, p := range model.AllPermCodes { permsSet[p] = struct{}{} }; sysActor := actor.Actor{UserID: 0, Username: "system", Role: model.RoleAdmin, Perms: permsSet}
- Update NewAPI call site to pass 7 new services + 2 infra fields
- Insert BETWEEN api construction and ListenAndServe: dispatcher.SetSystemActor(sysActor); if err := dispatcher.Start(context.Background()); err != nil { return fmt.Errorf("start dispatcher: %w", err) }

Create internal/handler/schedule.go — admin schedule handler with DTO shape (jobDTO, logDTO) + toJobDTO/toLogDTO helpers + writeScheduleError mapping sentinels 10070-10074 via standard envelope. Endpoints: HandleListScheduleJobs, HandleGetScheduleJob, HandleUpdateScheduleJob (enable/disable via PATCH with pointer fields), HandleTriggerScheduleJob, HandleListScheduleLogs (paginated).</action>
<verify><automated>go build ./... && go test ./internal/handler/... -run Schedule -v && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...</automated></verify>
<acceptance_criteria>api.go API struct ends with ScheduleJob, ReportTemplate, ReportInstance, ImportJob, SyncConfig, ImportHub, Dispatcher (D-27 append-only); main.go constructs buildSystemActor() AFTER middleware.LoadActorCache and passes to dispatcher.Start; router.go contains the 6 appended route groups with concrete endpoints per spec; handler/schedule.go maps sentinels 10070-10074 to envelope codes; cross-compile exits 0.</acceptance_criteria>
<done>Cross-cutting wiring done. Schedule handler and all Phase 6 route stubs live. Report/import/sync handlers will fill in stubs in their respective plans.</done>
</task>
<task type="checkpoint:human-verify" gate="blocking">
  <name>Task 2: Confirm auto-report cadence (Q5)</name>
<read_first>internal/service/schedule/jobs/auto_report.go (after 06-01a creation — ReportGenerator interface and Q5 default constant); internal/db/seed.go (after 06-01a modification — seed row with cron_spec="0 9 * * *")</read_first>
<what-built>Built-in auto_report_completed_batch job is seeded with cron_spec="0 9 * * *" and remains configurable per job via admin UI (PATCH /schedule/jobs/:id with cron_spec update). The default cadence "0 9 * * *" matches Q5 LOCKED DEFAULT from VALIDATION.md.</what-built>
<how-to-verify>Confirm that the default schedule is daily at 09:00 (server-local timezone) and that the admin UI exposes enable/disable + cron expression editing without changing the stored handler key "auto_report_completed_batch". Open /admin/schedule-jobs after seed and verify the row displays "每天 9:00" via CronExpressionLabel.</how-to-verify>
<resume-signal>Type "approved" to confirm "0 9 * * *" as the locked default, or state the desired cron expression (e.g., "0 8 * * 1-5" for weekday 08:00).</resume-signal>
<prompt>Confirm the auto-report cadence for the built-in `auto_report_completed_batch` job. Locked default: daily at 09:00 (`0 9 * * *`), configurable per schedule job via cron expression editor. Confirm or override.</prompt>
<acceptance_criteria>executor pauses at this task and surfaces the prompt text to user via AskUserQuestion; execution proceeds only after explicit user confirmation OR user accepts default by skipping.</acceptance_criteria>
</task>
<task type="auto">
  <name>Task 3: Build schedule management UI + cross-cutting navigation/router append</name>
<files>web/src/api/schedule.ts, web/src/stores/scheduleJob.ts, web/src/views/ScheduleJobListView.vue, web/src/components/schedule/CronExpressionLabel.vue, web/src/components/schedule/ScheduleLogDrawer.vue, web/src/router/index.ts, web/src/views/LayoutView.vue</files>
<read_first>web/src/api/ncr.ts (typed wrappers + NCR_CODES pattern); web/src/stores/ncr.ts (snapshot begin/commit/rollback pattern, lines 26-27 + 71-100); web/src/views/MaterialListView.vue (ElTableV2 scoped CSS + D-19 width:number pattern); web/src/views/NcrDetailView.vue (el-drawer + log table pattern); web/src/components/attachment/previewers/GenericDownloadFallback.vue; web/src/router/index.ts (lines 102-120 NCR routes pattern); web/src/views/LayoutView.vue (lines 9-19 menu append pattern); web/src/styles/_tokens.css (lines 28-136 ANSI Z535 + copper tokens); .planning/phases/06-report-sched/06-PATTERNS.md §Pinia Setup-Store with snapshot/begin/commit/rollback</read_first>
<action>Add web/src/api/schedule.ts — typed wrappers following ncr.ts pattern. Add 5 endpoints: listJobs, getJob, updateJob, triggerJob, listLogs. Add SCHEDULE_CODES constants block (10070-10074, 10003, 10005).

Add web/src/stores/scheduleJob.ts — Pinia setup store. NO snapshot/rollback (admin clicks trigger/toggle which auto-refresh from server; data is read-only view-of-truth). State: jobs, logs, loading. Actions: fetchJobs, triggerJob, toggleJob (updateJob with {status: enabled/disabled}), fetchLogs(jobId).

Add web/src/components/schedule/CronExpressionLabel.vue — string → human label formatter. Map: "@every 1m" → "每分钟"; "0 9 * * *" → "每天 9:00"; "0 3 * * *" → "每天 3:00"; "0 0 * * *" → "每天 0:00"; fallback: return props.spec verbatim. Pure formatter component (no store/api imports).

Add web/src/components/schedule/ScheduleLogDrawer.vue — el-drawer + el-table showing schedule_logs for a job (started_at, finished_at, duration_ms, result, message). v-model:visible from parent.

Add web/src/views/ScheduleJobListView.vue — admin job management view. Toolbar: refresh button. Table (ElTableV2): code, name, handler (CronExpressionLabel), enabled (el-switch), last_run_at, next_run_at, actions (manual trigger button + view logs button). Use existing _tokens.css variables only; no new tokens.

Append 4 Phase 6 nav items to web/src/views/LayoutView.vue: /report-templates (report:read), /reports/generate (report:generate), /schedule (schedule:read), /sync/configs (sync:read). Append 6 Phase 6 routes to web/src/router/index.ts (mirroring ncrs route block at lines 102-120): /report-templates (ReportTemplateListView), /report-templates/:id/edit (ReportTemplateFormView), /reports/generate (ReportGenerateView), /schedule (ScheduleJobListView), /import/materials (MaterialImportView — placeholder, filled by 06-03a), /sync/configs (SyncConfigListView — placeholder, filled by 06-03b), /sync/logs (SyncLogListView — placeholder, filled by 06-03b).</action>
<verify><automated>cd web && npx vue-tsc --noEmit && npm run build && bash scripts/check_layering.sh</automated></verify>
<acceptance_criteria>vue-tsc --noEmit exits 0; npm run build exits 0; /schedule route resolves to ScheduleJobListView with admin gate; CronExpressionLabel renders "0 9 * * *" as "每天 9:00"; LayoutView contains 4 new nav items with perm codes (report:read, report:generate, schedule:read, sync:read); router/index.ts contains 6 new routes; scheduleJob store has no snapshot pattern (event-driven per W1 exception); reportTemplate/reportInstance stores NOT YET created (lands in 06-02b).</acceptance_criteria>
<done>Schedule admin UI + Phase 6 nav skeleton live. Ready for 06-02a to implement report handler endpoints (already routed) and 06-02b to fill in report frontend.</done>
</task>
</tasks>
<verification><automated>go test ./... && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./... && cd web && npx vue-tsc --noEmit && npm run build</automated><human-check>Open /schedule in admin UI, verify job list shows the 3 built-ins with cron labels, enable toggle works, manual trigger produces a log entry visible in the drawer.</human-check></verification>
<success_criteria>SCHED-01..04 demonstrable end to end: admin UI lists jobs, toggles enable, triggers manual, sees logs. Cross-cutting wiring for all Phase 6 routes is live (report/import/sync handlers will fill stubs in their plans). System actor constructed and passed to dispatcher.Start. Q5 cadence confirmed or overridden.</success_criteria>
<output>Create `.planning/phases/06-report-sched/06-01b-SUMMARY.md` when done</output>