---
phase: 06-report-sched
plan: 01a
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/service/schedule/dispatcher.go
  - internal/service/schedule/jobs.go
  - internal/service/schedule/jobs/attachment_gc.go
  - internal/service/schedule/jobs/overdue_task_reminder.go
  - internal/service/schedule/jobs/auto_report.go
  - internal/service/schedule/instance.go
  - internal/service/schedule/errors.go
  - internal/model/rbac.go
  - internal/service/errors.go
  - internal/db/seed.go
autonomous: true
requirements: [SCHED-01, SCHED-02, SCHED-03, SCHED-04]
must_haves:
  truths:
    - Three built-in jobs are seeded (attachment_gc, overdue_task_reminder, auto_report_completed_batch) with auto_report default cron "0 9 * * *".
    - A pure-Go dispatcher scans due rows every minute and invokes a typed handler registry.
    - Auto-report built-in dispatches via an injected ReportGenerator interface (not a direct cross-service call) so 06-02a can plug in the concrete impl.
  artifacts:
    - path: internal/service/schedule/dispatcher.go
      provides: robfig/cron @every 1m dispatcher with bounded worker pool and context cancellation
    - path: internal/service/schedule/jobs/auto_report.go
      provides: ReportGenerator interface definition with constructor wiring (T-DI; 06-02a supplies impl)
    - path: internal/service/schedule/errors.go
      provides: sentinel re-export pattern mirroring ncr/errors.go (codes 10070-10074)
  key_links:
    - from: internal/service/schedule/dispatcher.go
      to: internal/model.ScheduleJob
      via: atomic next_run_at claim before handler invocation
    - from: internal/service/schedule/jobs/auto_report.go
      to: internal/service/report (Phase 6 06-02a)
      via: ReportGenerator interface, constructor-injected (dependency inversion)
threat_model:
  trust_boundaries:
    - cron scheduler to database and built-in handler registry
    - main.go startup wiring of system actor into dispatcher
  stride:
    - id: T-06-01a
      category: Denial of Service (goroutine leak on shutdown)
      component: scheduler tick + worker pool
      disposition: mitigate
      mitigation: dispatcher holds ctx.Done() channel; bounded sem (cap 4); defer wg.Wait(); main.go shutdown signal cancels dispatcher.ctx via context.WithCancel
    - id: T-06-01b
      category: Tampering/Elevation (manual-trigger race with cron)
      component: dispatcher manual-trigger endpoint vs cron tick
      disposition: mitigate
      mitigation: atomic UPDATE schedule_jobs SET last_run_at=NOW(), next_run_at=old_next_run_at WHERE id=? AND status='enabled' BEFORE handler call; if 0 rows affected, skip (already triggered)
    - id: T-06-01c
      category: Denial of Service (cron expression parsing / mutation rate-limit)
      component: schedule_jobs.Handler/CronSpec fields
      disposition: mitigate
      mitigation: cron.ParseStandard() validation rejects sub-minute granularity; admin-only edit (PermScheduleWrite); audit-log every schedule_jobs update
    - id: T-06-01d
      category: Tampering
      component: system actor construction
      disposition: mitigate
      mitigation: buildSystemActor() in main.go constructs UserID=0, Username="system", Role=RoleAdmin, Perms=AllPermCodes-as-set only after middleware.LoadActorCache (T-03-02 reuse pattern)
    - id: T-06-01-SC
      category: Tampering
      component: dependency installation
      disposition: mitigate
      mitigation: robfig/cron/v3 v3.0.1 already pinned in go.mod; no new install in this plan
---
<objective>
Build the scheduler service backend slice: dispatcher, built-in job registry, sentinels, RBAC codes, seed data, and the ReportGenerator interface contract that 06-02a will implement.

This plan delivers the BE-only slice. Plan 06-01b follows with cross-cutting wiring (API/router/main.go) + schedule handler + frontend UI. The ReportGenerator interface is defined here so 06-02a can implement it without creating a cross-wave dependency on a concrete service.

Wave 1 slice A. Existing ScheduleJob and ScheduleLog GORM models are reused; do NOT add AutoMigrate calls or new models. Sentinel codes append 10070-10074 without renumbering existing codes.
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
@.planning/phases/06-report-sched/06-VALIDATION.md §Checkpoint Triggers (Q5: auto-report cadence)
@internal/model/schedule.go
@internal/model/rbac.go
@internal/service/attachment/gc.go
@internal/service/ncr/errors.go
@internal/service/errors.go
@internal/db/seed.go
</context>
<tasks>

<task type="auto">
  <name>Task 1: Implement scheduler service, built-ins, sentinels, RBAC, and ReportGenerator interface</name>
  <files>internal/service/schedule/dispatcher.go, internal/service/schedule/jobs.go, internal/service/schedule/jobs/attachment_gc.go, internal/service/schedule/jobs/overdue_task_reminder.go, internal/service/schedule/jobs/auto_report.go, internal/service/schedule/instance.go, internal/service/schedule/errors.go, internal/model/rbac.go, internal/service/errors.go, internal/db/seed.go</files>
<read_first>internal/model/schedule.go (lines 1-56 — cron architecture comment); internal/model/rbac.go (lines 6-181 — append-only perm/RBAC pattern); internal/service/attachment/gc.go (lines 1-80 — RunGC signature); internal/service/ncr/errors.go (lines 1-36 — re-export sentinel pattern); internal/service/errors.go (lines 14-100 — sentinel registry append-only); internal/db/seed.go (lines 1-120 — append-only seed pattern); .planning/phases/06-report-sched/06-RESEARCH.md §Patterns 5 and 7 lines 827-1214

**New files this task creates (referenced by Task 2 and downstream plans):**
- internal/service/schedule/dispatcher.go
- internal/service/schedule/jobs.go
- internal/service/schedule/jobs/attachment_gc.go
- internal/service/schedule/jobs/overdue_task_reminder.go
- internal/service/schedule/jobs/auto_report.go
- internal/service/schedule/instance.go
- internal/service/schedule/errors.go</read_first>
<action>Create new files: internal/service/schedule/dispatcher.go (DB-scan dispatcher with robfig/cron @every 1m + bounded worker pool + atomic next_run_at claim), internal/service/schedule/jobs.go (JobHandler registry), internal/service/schedule/jobs/attachment_gc.go (wraps attachment.RunGC), internal/service/schedule/jobs/overdue_task_reminder.go (TestTask deadline scan), internal/service/schedule/jobs/auto_report.go (ReportGenerator interface + AutoReportCompletedBatch handler that delegates to the interface; no direct import of report package), internal/service/schedule/instance.go (ListJobs/ListLogs CRUD), internal/service/schedule/errors.go (re-export sentinels 10070-10074).

Dispatcher signature must accept an injected ReportGenerator:
  func NewDispatcher(db *gorm.DB, reportGen ReportGenerator) *Dispatcher
with SetReportGenerator(g ReportGenerator) setter for late binding (used by 06-02a to inject concrete impl after main.go construction).

Append (NEVER renumber): SCHED sentinel codes 10070-10074 to internal/service/errors.go (CodeReportTemplateOld=10020 and NCR 10054-10064 must remain untouched); 2 schedule RBAC perms to internal/model/rbac.go (PermScheduleRead, PermScheduleWrite) + their entries in AllPermCodes and RolePermissionMatrix; 2 schedule perm descriptions to internal/db/seed.go permDescriptions map. Seed exactly 3 built-in jobs in SeedBusinessIfEmpty: attachment_gc ("0 3 * * *"), overdue_task_reminder ("0 9 * * *"), auto_report_completed_batch ("0 9 * * *" — Q5 default). DO NOT create new GORM models or AutoMigrate calls.</action>
<verify><automated>go test ./internal/service/schedule/... -run 'Test(ListJobs|TriggerManual|Dispatch_WritesLog|BuiltinJobs|ReportGeneratorInterface)' -v && bash scripts/check_layering.sh</automated></verify>
<acceptance_criteria>errors.go preserves 10020, 10054-10064 and adds 10070-10074 contiguous; rbac.go AllPermCodes ends with PermScheduleRead, PermScheduleWrite; seed.go creates exactly 3 schedule_jobs with the named handlers and auto_report cron_spec="0 9 * * *"; schedule/jobs/auto_report.go defines ReportGenerator interface with single method GenerateForBatch(ctx, actor.Actor, batchID uint, templateID uint) (uint, error); NewDispatcher accepts ReportGenerator param; auto_report.go imports NOTHING from internal/service/report (no cross-package cycle); service/schedule/** contains zero gin/net/http imports; named tests exit 0.</acceptance_criteria>
<done>Scheduler service backend slice is complete: dispatcher, three built-ins, sentinels, RBAC, ReportGenerator interface. Ready for 06-01b to wire handler + frontend + cross-cutting startup.</done>
</task>
<task type="auto">
  <name>Task 2: Add service-layer tests for cron scan, manual trigger, built-ins, and interface injection</name>
  <files>internal/service/schedule/dispatcher_test.go, internal/service/schedule/instance_test.go, internal/service/schedule/jobs/auto_report_test.go</files>
<read_first>internal/service/attachment/gc.go (RunGC return signature); internal/service/schedule/dispatcher.go (after Task 1 creation); internal/service/schedule/jobs/auto_report.go (after Task 1 creation); internal/service/ncr/service_test.go (test patterns for service-layer unit tests); .planning/phases/06-report-sched/06-VALIDATION.md §Per-Task Verification Map (SCHED-01..04)</read_first>
<action>Create 3 test files using go test (built-in) with sqlite in-memory via glebarez/sqlite. Tests: TestListJobs (SCHED-01 — ListJobs returns enabled/disabled, cron_spec, last_run_at, next_run_at); TestTriggerManual (SCHED-02 — manual trigger creates ScheduleLog with correct result/message); TestDispatch_WritesLog (SCHED-03 — due-row dispatch writes start/end/status/message log; uses stub JobHandler to avoid real side effects); TestBuiltinJobs (SCHED-04 — all 3 handlers present in registry and invocable); TestReportGeneratorInterface (AutoReport handler delegates to injected mock interface; verifies NO direct import of report package — use a stub ReportGenerator impl).</action>
<verify><automated>go test ./internal/service/schedule/... -v && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...</automated></verify>
<acceptance_criteria>go test ./internal/service/schedule/... exits 0 (all 5 named tests PASS); scripts/check_layering.sh exits 0; cross-compile exits 0; coverage report shows dispatcher.tick, dispatch, jobs.AutoReportCompletedBatch branches covered.</acceptance_criteria>
<done>Scheduler service layer is fully tested and cross-platform cross-compiles clean. Backend slice is integration-ready for 06-01b.</done>
</task>
</tasks>
<verification><automated>go test ./... && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...</automated></verification>
<success_criteria>Three built-in jobs seeded, dispatcher scans due rows every minute, manual trigger writes log, ReportGenerator interface ready for 06-02a to implement. No new GORM models, no renumbered sentinels, no service-layer gin/net/http imports.</success_criteria>
<output>Create `.planning/phases/06-report-sched/06-01a-SUMMARY.md` when done</output>