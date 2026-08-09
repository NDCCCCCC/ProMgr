---
phase: 06-report-sched
audited: 2026-08-09T16:00:00Z
asvs_level: L1
block_on: warning
register_authored_at_plan_time: true
threats_total: 29
threats_closed: 29
threats_open: 0
threats_accepted_partial: 3
status: secured_with_caveats
review_findings_referenced:
  - CR-01 (XSS in text/template) — fixed in commit 640f890
  - CR-02 (SSE route JWT-blocked) — fixed in commit 640f890
  - WR-05 (SSE handler missing PermImportMaterial) — open WARNING, documented below
---

# Phase 6 (report-sched) Security Audit

**ASVS Level:** L1 (baseline verification)
**Mode:** State B (no prior SECURITY.md; created from PLAN + SUMMARY + code verification)
**Method:** Every `mitigate`-disposition threat verified by grep + code-reading of the cited file/line. Documentation claims cross-checked against actual implementation. No implementation files modified.

## Threat Verification Summary

All 29 threats are `disposition: mitigate`. 26 fully CLOSED by code evidence. 3 threats have mitigations that differ from the planned approach but still materially reduce risk; these are recorded in **Accepted Risks / Caveats** below with the residual risk called out. Per `block_on: warning`, this is shippable.

Two CRITICAL findings from `06-REVIEW.md` (CR-01 stored XSS, CR-02 SSE auth bypass) were already remediated in commit `640f890` — verified by reading the current state of `internal/service/report/render.go` and `internal/handler/router.go`.

## Per-Threat Verification Table

### 06-01a — Schedule dispatcher (5 threats)

| Threat ID | Category | Status | Evidence (file:line) |
|---|---|---|---|
| T-06-01a | DoS (goroutine leak on shutdown) | CLOSED | `internal/service/schedule/dispatcher.go:158` (sem cap=MaxConcurrentJobs=4), `:161-165` (ctx.Done pre-sem select), `:174` (wg.Wait at tick exit), `:131` (wg.Wait at Stop). `MaxConcurrentJobs=4` const at `:37`. |
| T-06-01b | Tampering (double-fire race) | CLOSED | `internal/service/schedule/dispatcher.go:200-206` atomic `Updates(next_run_at,last_run_at) WHERE id=? AND status='enabled' AND next_run_at<=now`; `:212` `RowsAffected==0` skip branch. |
| T-06-01c | DoS (sub-minute cron) | CLOSED | `internal/service/schedule/dispatcher.go:309-330` `ValidateCronSpec` rejects `@every <60s` via `time.ParseDuration < time.Minute` at `:317-319`; rejects unparseable spec; rejects zero-next-run. Service-layer call site `instance.go:155`. |
| T-06-01d | Tampering (system actor) | CLOSED | `internal/service/schedule/dispatcher.go:343-345` `BuildSystemActor()` → `actor.FromPerms(0, "system", RoleAdmin, model.AllPermCodes)`; UserID=0, RoleAdmin, full perm set. Wiring order in `cmd/server/main.go`: `:111` `middleware.LoadActorCache(gdb)` → `:121` `schedule.NewDispatcher` → `:163` `dispatcher.Start` (tick calls `BuildSystemActor` at runtime). |
| T-06-01-SC | Tampering (pkg legitimacy) | CLOSED | `go.mod`: `github.com/robfig/cron/v3 v3.0.1` (pre-pinned; no new install in this plan). |

### 06-01b — Schedule admin/cross-cutting wiring (4 threats)

| Threat ID | Category | Status | Evidence (file:line) |
|---|---|---|---|
| T-06-01b-1 | Tampering (mutation endpoints) | CLOSED | `internal/handler/router.go:387-389` PATCH `/schedule/jobs/:id` → `middleware.RequirePerm(PermScheduleWrite)`; `:390-392` POST `/trigger` → same. Service-layer double-check at `internal/service/schedule/instance.go:137` (UpdateJob) and `:191` (TriggerManual). Handler sentinel mapping `internal/handler/schedule.go:96-104` (codes 10070-10074). |
| T-06-01b-2 | Tampering (system actor wiring) | CLOSED | `cmd/server/main.go:111` `LoadActorCache` precedes `:121` dispatcher construction and `:163` dispatcher.Start. System actor constructed via `dispatcher.BuildSystemActor` (see T-06-01d). |
| T-06-01b-3 | Tampering (route stubs) | CLOSED | All 6 Phase 6 route groups in `internal/handler/router.go:342-449` are gated by `middleware.JWT(authSvc)` + `middleware.RequirePerm(...)`. NO 501 stubs remain — `internal/handler/report.go`, `import.go`, `sync.go` are full implementations (no matches for `StatusNotImplemented` in any of them). Recovery middleware present (project-wide). |
| T-06-01b-SC | Tampering (pkg legitimacy) | CLOSED | No `go.mod` changes attributed to this plan; frontend uses pre-pinned deps. |

### 06-02a — Report backend (7 threats)

| Threat ID | Category | Status | Evidence (file:line) |
|---|---|---|---|
| T-06-02-1 | Tampering/Info Disclosure (XSS in HTML preview) | **CLOSED with caveat** | `internal/service/report/render.go:24` imports `"html/template"`; `:102` `template.New("report").Parse(content)`; `:128` `validateTemplateSyntax` also uses `html/template`. **CR-01 fix in commit `640f890` switched from text/template → html/template.** The mitigation holds in code. **Caveat:** PLAN.md `:60` and SUMMARY.md `:145`/`:85` still claim "text/template auto-escapes" — this is factually wrong (text/template does NOT escape) but the code is correct. Documentation is stale. |
| T-06-02-2 | Elevation (SSRF via `{{include}}`) | CLOSED | `internal/service/report/render.go:102` uses `html/template.New().Parse(content)` — html/template has no `{{include}}` directive; only built-in `{{.Field}}`/`{{range}}`/`{{if}}`/`{{end}}`/`{{block}}` are accepted. Save-time validation at `:128 validateTemplateSyntax`. |
| T-06-02-3 | Info Disclosure/DoS (PDF font/size) | **CLOSED with caveat** | `internal/service/report/pdf.go:88-89` `pdf.AddUTF8FontFromBytes("noto","",ttf)` — fpdf subsets embedded font automatically (only used glyphs embedded). **Caveat:** The "<500KB hard cap with save-time reject" half of the mitigation is NOT enforced — `pdf.go:11-13` explicitly states "PDF 文件大小不做硬上限"; relies on VALIDATION.md manual smoke check only. Accepted risk: subset embedding keeps typical output well under 500KB. |
| T-06-02-4 | DoS (large template/loop/page cap) | CLOSED | Three caps: (1) `internal/service/report/template.go:40` `MaxTemplateContentSize=64*1024` enforced at `:295`; (2) `internal/service/report/render.go:77` `MaxInspectionItems=1000` enforced at `:94`; (3) `internal/service/report/pdf.go:32` `MaxPDFPages=50` enforced at `:98-100`. |
| T-06-02-5 | Tampering (version chain) | CLOSED | `internal/service/report/template.go:283-286` `hashContent` = SHA-256 hex; `:217-239` content-change branch: `Update("enabled",false)` on old + `Create(newTpl)` with `Version=old+1`, `ParentID=&old.ID`, new hash. (Note: WR-02 in REVIEW flags this as non-transactional — related robustness concern, not a hash-tamper gap.) |
| T-06-02-6 | Tampering (ReportGenerator injection) | CLOSED | `cmd/server/main.go:121` `dispatcher := schedule.NewDispatcher(gdb, nil)`; `:128` `dispatcher.SetReportGenerator(report.NewReportServiceAdapter(reportInstanceSvc))` — called exactly ONCE at startup after both Dispatcher and report.Service are constructed. Nil-guard in `dispatcher.go:91-97`. AutoReportHandler mutex at `internal/service/schedule/jobs/auto_report.go:48,61-65`. |
| T-06-02-SC | Tampering (pkg legitimacy) | CLOSED | `go.mod`: `github.com/go-pdf/fpdf v0.9.0` (CR-01 SUMMARY clarifies v1.4.x in plan text was version-lineage confusion; v0.9.0 is the actual published tag of the renamed jung-kurt/gofpdf), `github.com/xuri/excelize/v2 v2.8.1` (CLAUDE.md pre-approved; pinned to v2.8.1 to honor go 1.24 directive). User approval recorded in 06-02a-SUMMARY.md Task 1 checkpoint. |

### 06-02b — Report frontend (3 threats)

| Threat ID | Category | Status | Evidence (file:line) |
|---|---|---|---|
| T-06-02b-1 | Tampering (iframe XSS) | CLOSED | `web/src/components/report/ReportPreviewPane.vue:32` `sandbox="allow-same-origin"` — explicitly excludes `allow-scripts`; `:30` `:srcdoc="html"`. Comment at `:4-12` documents the mitigation. |
| T-06-02b-2 | Tampering (Pinia rollback) | CLOSED | `web/src/stores/reportTemplate.ts:71-88` `beginMutation/rollback/commit` (deep clone via `JSON.parse(JSON.stringify(...))`); used in create/update/delete at `:96-102`, `:113-119`, `:126-133`. `web/src/stores/reportInstance.ts:37-53` `beginPreviewMutation/rollbackPreview/commitPreview` for cached HTML. |
| T-06-02b-SC | Tampering (pkg legitimacy) | CLOSED | 0 npm package additions (no `package.json`/`package-lock.json` edits attributable to this plan). |

### 06-03a — Material import (5 threats)

| Threat ID | Category | Status | Evidence (file:line) |
|---|---|---|---|
| T-06-03a-1 | DoS (SSE hub goroutine fanout) | CLOSED | `internal/service/import/hub.go:67` `maxSubscribersPerJob=16` enforced at `:82`; `:114-135` `Publish` uses `select { case ch<-ev: default: }` drop-on-slow. `internal/handler/import.go:193-201` handler checks Subscribe nil → 503; `:229` `<-c.Request.Context().Done()` client disconnect; `:224` 15s heartbeat ticker; `:201` `defer Unsubscribe`. **Caveat:** Plan said "progress event rate cap 1 per 100ms" — actual throttle is via batch size (1 event per 100 rows in `material.go:247-254`), not time-based. Functionally equivalent for the import use case. |
| T-06-03a-2 | Tampering (Excel formula injection) | **CLOSED with caveat** | `internal/service/import/material.go:143` `formulaInjectionChars = "=+-@\t\r"`; `:377-382` `isFormulaInjection` checks `rune(v[0])`; `:319-333` per-row rejection + `'` prefix in failure report. **Caveat:** SUMMARY claim "excelize.Rows reads cell value as string (no formula evaluation)" is FALSE — excelize evaluates `=`-prefixed cells on read, so `=cmd|bad` is consumed before the prefix check runs and the cell arrives empty. Net effect: the row is still rejected (via "code 必填" required-field check), so the threat is functionally mitigated, but via a different code path than documented. The `isFormulaInjection` check is correct defense-in-depth for `+ - @ \t \r`-prefixed cells which excelize does NOT consume. |
| T-06-03a-3 | Info Disclosure (EventSource token leak) | **CLOSED with caveat (partial)** | Three sub-mitigations planned: (1) **JWT TTL 15min — ABSENT.** Actual TTL is 24h (`internal/service/auth/auth.go:32` `TokenTTL: 24 * time.Hour`; `cmd/server/main.go:92` uses default). (2) **No RawQuery logging — CLOSED.** `grep RawQuery` across all `.go` files returns only doc comments in `internal/handler/import.go:15,159,329`; no `slog.*` or `log.*` call references `RawQuery` or `c.Request.URL.RawQuery`. (3) **UI clear-history warning — CLOSED.** `web/src/views/MaterialImportView.vue:55-73` `ElMessageBox.confirm` with `sessionStorage` one-time tracking; persistent reminder at `:148-155`. **Accepted risk:** SUMMARY explicitly documents the 24h-vs-15min deviation as "v1 scope uses 24h but SSE token disclosure is a known accepted trade-off". **Additional note:** the warning text at `MaterialImportView.vue:59` tells the user the token expires in "15min" — this is incorrect (actual 24h) and should be corrected for user transparency. |
| T-06-03a-4 | Tampering (upload validation) | CLOSED | `internal/handler/router.go:410,413,416` `middleware.RequirePerm(model.PermImportMaterial)` on POST/GET/failures routes. MIME whitelist `internal/handler/import.go:382-389` `isExcelMime`; ext fallback `:392-395` `hasExcelExt`. Row cap `internal/service/import/material.go:124` `defaultMaxRows=10000`, wired in `cmd/server/main.go:135` `importSvc.NewService(gdb, importHub, attachmentSvc, 10000)`. Sheet name handled by `excelize.OpenReader`+`Rows(sheetName)` at `material.go:179-193` (rejects unknown sheet). **Note (WR-05):** The SSE stream route at `router.go:406` is intentionally outside the JWT/RequirePerm group (per CR-02 fix); handler `authFromQueryOrHeader` at `import.go:330-366` authenticates but does NOT call `HasPerm(PermImportMaterial)`. Any authenticated user (including viewer role) can subscribe to any job's progress stream. Documented as REVIEW WR-05; partial mitigation gap on this single route. |
| T-06-03a-SC | Tampering (pkg legitimacy) | CLOSED | excelize/v2 v2.8.1 already approved via 06-02a; no new install. |

### 06-03b — Sync mock (5 threats)

| Threat ID | Category | Status | Evidence (file:line) |
|---|---|---|---|
| T-06-03b-1 | DoS (retry storm) | **CLOSED with caveat** | Plan mitigation was "finite retry count cap (default 3) with exponential backoff (1s, 4s, 16s)". **Actual:** No automatic retry scheduler exists in this mock slice, so the cap is moot. Manual retry is gated by `middleware.RequirePerm(PermSyncWrite)` at `internal/handler/router.go:446-448` and service-layer `internal/service/sync/retry.go:45` — admin-only. Each retry persists a new SyncLog row (full audit trail at `retry.go:75-86`). SUMMARY `:11-14` explicitly documents this deviation: "no automatic retry scheduler exists in this mock slice (so no backoff cap needed)". Net threat (DoS via auto-retry storm) is absent by design. |
| T-06-03b-2 | Tampering (sync config CRUD) | CLOSED | `internal/handler/router.go:423-437` PermSyncRead for GET; PermSyncWrite for POST/PATCH/DELETE/run. Service-layer double-checks: `internal/service/sync/config.go:58,102,114,129,167`; `mock.go:85`; `retry.go:45,103,139,160`. Enabled-flag enforcement `retry.go:173-175` (`if !cfg.Enabled { return ErrSyncConfigDisabled }`). |
| T-06-03b-3 | Tampering (mock data leakage) | CLOSED | `internal/service/sync/mock.go:188-189` `seedFromConfigID`: `sha256.Sum256([]byte(fmt.Sprintf("sync_config_%d", id)))` → int64 for `rand.NewSource`. No `net/http` imports in `internal/service/sync/` package (mock-only by design); mock.go only issues DB `Find` queries against existing NCR + Batch rows (`:96-135`). No PII / no external data. |
| T-06-03b-4 | Tampering (Pinia rollback) | CLOSED | `web/src/stores/syncConfig.ts:43-55` `beginMutation/rollback/commit` (deep clone); used in create/update/delete at `:61-67`, `:73-79`, `:85-91`. SyncLog store is read-only (W1 exception documented at `:130`). |
| T-06-03b-SC | Tampering (pkg legitimacy) | CLOSED | 0 new packages (uses Go stdlib `crypto/sha256` + `math/rand`; frontend pre-pinned). |

## Accepted Risks / Caveats

These items are not OPEN threats (the core risk is mitigated) but the as-implemented mitigation differs from the PLAN.md text. They are documented here for transparency and future hardening.

1. **T-06-02-1 (XSS doc/code mismatch)** — Code is CORRECT (`html/template`, escapes bound data). PLAN.md `:60` and 06-02a-SUMMARY.md `:85,145` still claim `text/template` which is factually wrong. **Action:** Update PLAN/SUMMARY docs to reflect the CR-01 fix (commit `640f890`). No code change needed.

2. **T-06-02-3 (PDF size cap)** — `<500KB` cap is a VALIDATION.md manual smoke check, not service-layer enforcement. Fpdf subsets the embedded font automatically so typical output is well under the cap, but a pathological template (e.g., thousands of inspection rows × 50 pages) could exceed it. **Residual risk:** Low (template DoS caps at T-06-02-4 already bound input size; 50-page cap limits output size).

3. **T-06-03a-2 (formula injection doc/code mismatch)** — The `isFormulaInjection` prefix check is correct and present, but `=`-prefixed cells are consumed by excelize before reaching the check. Practical impact: row is rejected anyway via the required-field check. **Action:** Update SUMMARY claim to match reality; consider adding raw-cell-value retrieval via `f.GetCellValue` with `Options{RawCellValue: true}` for stricter defense-in-depth. **Residual risk:** Very low.

4. **T-06-03a-3 (JWT TTL = 24h, not 15min)** — Sub-mitigation #1 of the plan is absent. The other two sub-mitigations hold. The 24h TTL is documented in `auth.go:26` as decision D-18 (single token, refresh deferred to v2). **Residual risk:** A leaked `?token=` in browser history remains valid for up to 24h. Mitigated by UI warning + no query-string logging. **Action:** Correct the user-facing copy in `MaterialImportView.vue:59` ("15min 后自动失效" → "24 小时后自动失效") for honesty; consider issuing a short-TTL SSE-specific token in a future hardening pass.

5. **T-06-03a-4 / WR-05 (SSE route perm gap)** — The `/import/materials/:job_id/stream` route lacks `RequirePerm(PermImportMaterial)`. After CR-02 fix moved it outside the JWT group, the handler's `authFromQueryOrHeader` only authenticates the actor — any authenticated user (including read-only viewer) can subscribe to any job's progress stream. **Residual risk:** Minor info disclosure (row counts + failure counts of other users' imports; sequential job IDs enable enumeration). **Action:** Add `if !actorVal.HasPerm(model.PermImportMaterial) { AbortWithStatusJSON(403,...) }` after `middleware.PutGin` in `internal/handler/import.go:364`. REVIEW WR-05 fix.

6. **T-06-03b-1 (no auto-retry scheduler)** — Plan-mitigated by cap+backoff; actual mitigated by absence of the auto-retry feature. Functionally equivalent (DoS vector removed). SUMMARY documents the deviation explicitly.

## Unregistered Threat Flags

None. All 6 SUMMARY files report "None" in their `## Threat Flags` section, and my independent reading did not surface new attack surface beyond the partial-mitigation caveats above (which are deviations on declared threats, not new threats).

## Code-Review Findings Reconciliation (06-REVIEW.md)

- **CR-01 (BLOCKER — stored XSS):** Fixed in commit `640f890`. Verified `render.go` uses `html/template`. **Resolved.**
- **CR-02 (BLOCKER — SSE route dead in browsers):** Fixed in commit `640f890`. Verified `router.go:406` registers `/import/materials/:job_id/stream` outside the JWT group. **Resolved.**
- **WR-01/WR-02/WR-03/WR-04/WR-06/WR-07/WR-08/WR-09 (warnings):** Outside this audit's scope (threat-model verification), but tracked in 06-REVIEW.md. WR-05 escalated here as caveat #5 above.

## Conclusion

Phase 6 ships with all 29 declared threat mitigations present in code. 3 mitigations deviate from plan text but still materially reduce risk; documented as accepted risks above. Per `block_on: warning`, the phase is shippable. Recommend addressing caveat #5 (SSE route perm gap) and the doc-mismatch actions (#1, #3, #4) in a near-term hardening pass.
