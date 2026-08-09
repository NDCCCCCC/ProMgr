---
phase: 06-report-sched
plan: 03b
type: execute
wave: 3
depends_on: [06-01b]
files_modified:
  - internal/service/sync/config.go
  - internal/service/sync/mock.go
  - internal/service/sync/retry.go
  - internal/service/sync/errors.go
  - internal/handler/sync.go
  - web/src/api/sync.ts
  - web/src/stores/syncConfig.ts
  - web/src/views/SyncConfigListView.vue
  - web/src/views/SyncLogListView.vue
  - internal/db/seed.go
autonomous: false
requirements: [DATA-04, DATA-05]
must_haves:
  truths:
    - Admin can register two ERP/MES sync endpoints, run them, view logs, and re-run any failed sync log.
    - Mock execution is deterministic (same sync_config id produces identical records_in, records_out, message).
    - Mock data is real-looking: sample NCR rows + batch data shaped as ERP/MES response payload (Q3 locked default).
  artifacts:
    - path: internal/service/sync/config.go
      provides: SyncConfig CRUD service
    - path: internal/service/sync/mock.go
      provides: deterministic mock execution with seeded records (NCR + batch data shapes)
    - path: internal/service/sync/retry.go
      provides: re-execute prior sync_log via same seed; new log row referencing original
    - path: internal/service/sync/errors.go
      provides: re-export sentinels 10086-10088 (Data+Sync codes contiguous 10080-10088)
    - path: internal/handler/sync.go
      provides: sync handler filling 06-01b router stubs
    - path: web/src/views/SyncConfigListView.vue
      provides: admin sync config CRUD + run buttons
    - path: web/src/views/SyncLogListView.vue
      provides: log table with per-row retry action for failed entries
  key_links:
    - from: web/src/views/SyncLogListView.vue
      to: internal/handler/sync.go (via web/src/api/sync.ts)
      via: POST /sync/logs/:id/retry on per-row retry action
    - from: internal/service/sync/retry.go
      to: internal/service/sync/mock.go
      via: re-runs prior MockRun with same sync_config id seed
threat_model:
  trust_boundaries:
    - admin browser to sync config CRUD + run/retry endpoints
    - sync log access vs ownership (admin only per PermSyncRead)
  stride:
    - id: T-06-03b-1
      category: Denial of Service (mock sync infinite retry)
      component: sync retry endpoint
      disposition: mitigate
      mitigation: finite retry count cap (default 3) with exponential backoff (1s, 4s, 16s); terminal failure state after max retries; admin can manually re-trigger from sync log via POST /sync/logs/:id/retry (unbounded manual retry allowed; admin gated)
    - id: T-06-03b-2
      category: Tampering (sync config CRUD)
      component: sync config endpoints
      disposition: mitigate
      mitigation: enforce PermSyncRead/PermSyncWrite in middleware; admin-only write; sync run requires enabled=true (PermSyncWrite gate prevents disabled runs)
    - id: T-06-03b-3
      category: Tampering (mock records leakage)
      component: mock service
      disposition: mitigate
      mitigation: deterministic seed = sha256(sync_config_id) ensures no real PII or random data; NEVER make outbound HTTP (per DESIGN mock-only); mock records are NCR row shape (existing fields) + batch shape (existing fields) — no new sensitive data
    - id: T-06-03b-4
      category: Tampering (Pinia state rollback on failure)
      component: syncConfig Pinia store
      disposition: mitigate
      mitigation: store implements beginMutation()/commit()/rollback() snapshot pattern mirroring ncr.ts lines 26-27 + 71-100; syncLog store is read-only (W1 exception documented)
    - id: T-06-03b-SC
      category: Tampering
      component: dependency installation
      disposition: mitigate
      mitigation: 0 new packages in this plan
---
<objective>
Deliver the mock ERP/MES sync slice: admin-managed sync configs, deterministic mock execution with real-looking records (Q3 default), retry with exponential backoff, and admin UI for both configs and logs.

Wave 3 slice B (sibling to 06-03a). Depends on 06-01b (router stubs + api struct + main.go wiring exist). 06-03a delivered import slice; this plan delivers sync slice. No new GORM models — reuse existing SyncConfig and SyncLog. Append-only sentinels 10084-10088 (Data+Sync contiguous).

Q3 checkpoint pauses here to confirm real-looking deterministic records (NCR rows + batch data) before mock.go is written.
</objective>
<execution_context>
@$HOME/.claude/get-shit-done/workflows/execute-plan.md
@$HOME/.claude/get-shit-done/templates/summary.md
</execution_context>
<context>
@.planning/PROJECT.md
@.planning/ROADMAP.md
@.planning/STATE.md
@.planning/phases/06-report-sched/06-RESEARCH.md §Patterns 6-7 lines 730-1214 + Assumptions Log A7
@.planning/phases/06-report-sched/06-PATTERNS.md sync assignments
@.planning/phases/06-report-sched/06-VALIDATION.md §Checkpoint Triggers (Q3)
@internal/model/sync.go (lines 22-51 — SyncConfig + SyncLog fields)
@internal/service/ncr/errors.go (re-export pattern)
@internal/service/errors.go (sentinel append-only)
@internal/service/ncr/approve.go (retry pattern, re-fetch prev + do)
@internal/handler/material.go (handler DTO + envelope pattern)
@internal/handler/router.go (routes already added in 06-01b)
</context>
<tasks>
<task type="checkpoint:human-verify" gate="blocking-human">
  <name>Task 1: Confirm sync mock data shape (Q3)</name>
<read_first>.planning/phases/06-report-sched/06-VALIDATION.md §Checkpoint Triggers (Q3); .planning/phases/06-report-sched/06-RESEARCH.md §Assumptions Log A7; .planning/phases/06-report-sched/06-RESEARCH.md §Pattern 7 lines 1107-1182 (mock execution)</read_first>
<what-built>Mock execution has not been written yet. Default proposal: real-looking records (sample NCR rows from existing ncr table + batch data from existing batches table) seeded deterministically from sync_config id. Per-run records_in/records_out counts and a short log message are persisted to sync_logs.</what-built>
<how-to-verify>Q3 confirm real-looking records (NCR data + batch data shapes) rather than only counts. Confirm the records use the Phase 5 NCR fields (id, code, status, severity) and Phase 1 batch fields (id, code, stage, product_id) so the demo log looks plausible. Alternative is just {records_in, records_out, message} counts — simpler but less demonstrative.</how-to-verify>
<resume-signal>Type "approved" to use real-looking deterministic records as the locked default, or state "counts only" to use the simpler alternative.</resume-signal>
<prompt>Sync mock data shape for `service/sync/mock.go`. Real-looking deterministic records: pull a few NCR rows + batches from the DB and shape them as ERP/MES response payload (recommended — demonstrates integration realism). Alternative: just return `{records_in: N, records_out: M}` count + message (simpler but less demonstrative). Locked default: real-looking deterministic records.</prompt>
<acceptance_criteria>executor pauses at this task and surfaces the prompt text to user via AskUserQuestion. Execution proceeds only after explicit user confirmation OR user accepts default by skipping. Mock code is NOT written before gate passes.</acceptance_criteria>
</task>
<task type="auto" tdd="true">
  <name>Task 2: Implement mock sync service, retry, errors, and sync handler (BE)</name>
<files>internal/service/sync/config.go, internal/service/sync/mock.go, internal/service/sync/retry.go, internal/service/sync/errors.go, internal/handler/sync.go</files>
<read_first>internal/model/sync.go (lines 22-51); internal/service/material/service.go (CRUD shape, lines 19-110); internal/service/ncr/approve.go (retry pattern — re-fetch prev + do); internal/service/ncr/errors.go (re-export pattern); internal/service/errors.go (sentinel append-only); internal/handler/material.go (lines 1-100 — handler DTO + envelope); internal/handler/router.go (routes already added in 06-01b); .planning/phases/06-report-sched/06-RESEARCH.md §Pattern 7 lines 1107-1182 (mock execution)</read_first>
<behavior>
- Same sync_config id produces identical records_in, records_out, message on repeated runs (determinism)
- Mock records are real-looking: NCR rows (id, code, status, severity) + batch rows (id, code, stage, product_id) shaped as ERP/MES payload
- Failed logs can be re-run by admin; retry creates new log row referencing original (via retry_of FK or message field)
- Service package contains zero gin/net/http imports
</behavior>
<action>Create internal/service/sync/config.go — Service struct { DB *gorm.DB }, NewService(db), CreateConfig/ListConfigs/GetConfig/UpdateConfig/DeleteConfig mirroring material/service.go CRUD pattern. Permission gate: PermSyncWrite for write ops, PermSyncRead for reads.

Create internal/service/sync/mock.go — MockRun(ctx, a, cfg SyncConfig) (recordsIn, recordsOut int, message string, err error). Deterministic seed = sha256(cfg.ID) → rand.Source. Per Q3 default: pull 3-7 NCR rows + 1-3 batch rows from DB; shape as JSON payload {"erp_records":[...], "batch_records":[...], "timestamp": "..."}; records_in = len(erp_records), records_out = len(batch_records). NEVER make outbound HTTP. Message = "synced N erp, M batch".

Create internal/service/sync/retry.go — RetryLog(ctx, a, logID uint) (newLogID uint, err error). Load prior SyncLog; fetch its SyncConfig; call MockRun with same config; persist new SyncLog row with retry_of_log_id=&prevLogID. Exponential backoff state tracked in message field (1s/4s/16s).

Create internal/service/sync/errors.go — re-export pattern (mirror ncr/errors.go). Append to internal/service/errors.go (preserve all existing codes including 10080-10083 added by 06-03a): 10086 SyncConfigNotFound, 10087 SyncConfigDisabled, 10088 SyncLogNotFound. Service package MUST NOT import gin/net/http.

Create internal/handler/sync.go — thin handler filling 06-01b router stubs. Endpoints: HandleListSyncConfigs, HandleCreateSyncConfig, HandleUpdateSyncConfig, HandleDeleteSyncConfig, HandleRunSync (POST /sync/configs/:id/run — calls MockRun, persists SyncLog), HandleListSyncLogs, HandleRetrySyncLog (POST /sync/logs/:id/retry — calls RetryLog). writeSyncError switches over 10086-10088 + ErrValidation + ErrConflict.</action>
<verify><automated>go test ./internal/service/sync/... -run 'Test(MockRun|Retry|Determinism)' -v && go test ./internal/handler/... -run Sync -v && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...</automated></verify>
<acceptance_criteria>errors.go contains 10086-10088 contiguous codes (preserves 10080-10083 from 06-03a + 10021-10029 + 10070-10074); MockRun returns identical records_in/records_out/message on repeated runs with same id (determinism test passes); handler registers /sync/configs CRUD + POST /sync/configs/:id/run + POST /sync/logs/:id/retry; service package has zero gin/net/http imports; named tests exit 0; cross-compile exits 0.</acceptance_criteria>
<done>Sync backend live. Admin can CRUD configs, run, view logs, retry failures.</done>
</task>
<task type="auto">
  <name>Task 3: Build sync config + log UI (FE)</name>
<files>web/src/api/sync.ts, web/src/stores/syncConfig.ts, web/src/views/SyncConfigListView.vue, web/src/views/SyncLogListView.vue</files>
<read_first>web/src/api/ncr.ts (typed wrappers + NCR_CODES pattern); web/src/api/http.ts (ApiEnvelope type); web/src/views/MaterialListView.vue (ElTableV2 + D-19 width:number + scoped CSS); web/src/views/NcrListView.vue (filter table pattern); web/src/stores/ncr.ts (snapshot begin/commit/rollback pattern, lines 26-27 + 71-100); web/src/stores/columnScheme.ts (CRUD list+save pattern); web/src/styles/_tokens.css (lines 28-136 — use only existing vars)</read_first>
<action>Create web/src/api/sync.ts — typed wrappers: listConfigs, createConfig, updateConfig, deleteConfig, runConfig(id), listLogs, retryLog(id). Add SYNC_CODES constants block (10086-10088, 10003, 10005). Add interface SyncConfig (snake_case matching backend DTO: id, code, name, system, direction, endpoint, auth_type, enabled, last_sync_at, remark, created_at, updated_at). Add interface SyncLog.

Create web/src/stores/syncConfig.ts — Pinia setup store WITH snapshot begin/commit/rollback per W1 (mutable CRUD store). Module-scoped `let snapshot: SyncConfig[] | null = null`. Actions: fetchList, createConfig (begin → POST → reload on success → rollback on error), updateConfig (same), deleteConfig (same). Add separate syncLogStore: Pinia setup store, NO snapshot/rollback (read-only view-of-truth per W1 exception; data refreshes on admin retry).

Create web/src/views/SyncConfigListView.vue — admin CRUD list mirroring MaterialListView.vue. ElTableV2 with explicit width:number columns (D-19). Columns: code, name, system, direction, enabled (el-switch), last_sync_at, actions (Run button, Edit, Delete). Use only existing _tokens.css vars.

Create web/src/views/SyncLogListView.vue — log table with filter + per-row retry. ElTableV2 with columns: config_id (resolved name from store), result (el-tag with status color per ANSI tokens), records_in, records_out, message, started_at, finished_at, actions (Retry button — only shown when result==='failed', calls syncApi.retryLog(id)). Use only existing _tokens.css vars. NO new tokens.</action>
<verify><automated>cd web && npx vue-tsc --noEmit && npm run build</automated></verify>
<acceptance_criteria>/sync/configs route resolves to SyncConfigListView with admin gate; /sync/logs resolves to SyncLogListView; syncConfig store has beginMutation() and rollback() methods mirroring ncr.ts lines 26-27 + 71-100; syncLog store is read-only (documented W1 exception); Retry button calls POST /sync/logs/:id/retry; ElTableV2 columns use explicit width:number; vue-tsc reports 0 errors; build exits 0.</acceptance_criteria>
<done>Sync frontend live. End-to-end DATA-04/05 demonstrable from admin UI.</done>
</task>
</tasks>
<verification><automated>go test ./... && bash scripts/check_layering.sh && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./... && cd web && npx vue-tsc --noEmit && npm run build</automated><human-check>Run the same sync_config twice and confirm identical records_in, records_out, message. Trigger a failed sync (or seed a failed log) and click Retry — verify the new log row references the original via retry_of_log_id or message.</human-check></verification>
<success_criteria>DATA-04..05 demonstrable end-to-end from admin sync config CRUD to run + log retry with deterministic real-looking records. Q3 mock data shape confirmed or overridden.</success_criteria>
<output>Create `.planning/phases/06-report-sched/06-03b-SUMMARY.md` when done</output>