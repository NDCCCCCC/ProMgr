---
phase: 04
slug: materials
status: verified
threats_open: 0
asvs_level: 1
created: 2026-08-08
verified: 2026-08-08
---

# Phase 4 — Security (Materials)

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Scope: Material DSL + Material/ColumnScheme CRUD + Supplier/Alt/Graph relations + Attachment subsystem + frontend MaterialListView / MaterialDetailView (4 Tab) / MaterialFormView / AttachmentPreviewer.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| User → DSL `?expr=` query param | Untrusted expression → DSL compiler → GORM WHERE; Phase 4 largest attack surface | SQL parameters (column whitelist + fully parameterised values) |
| User → `POST /materials` body | JSON fields via binding into service.Create/Update; validation + uniqueness | JSON: AVL state, lifecycle (incl. **LTB**), numeric specs, supplier/alt refs |
| User → `POST /users/me/column-schemes` body | Data-level ownership: user A attempting to modify user B's scheme | JSON: column visibility, order, name |
| User → `POST /materials/:id/alts` body | Untrusted `alt_material_id` + `alt_type` + `condition` → BFS cycle detection | Foreign material ID + free-text condition (XSS sink → frontend escape) |
| User → `GET /materials/:id/graph?depth=N` | Untrusted `depth` (≥1000 triggers deep recursion); graph node explosion | Numeric `depth` |
| User → `POST /attachments` multipart | Untrusted file + `Content-Type` + size → disk write + DB insert | Binary stream (≤20 MiB), `text/plain` MIME in whitelist |
| User → `POST /attachments/confirm` | Untrusted `attachment_ids` + `biz_type` + `biz_id` → ownership check | UUIDs + biz_type/biz_id strings |
| User → `GET /uploads/:stored_path` | Any client hitting `/uploads/*` — without JWT, anyone can download attachments | Stored UUID path (unguessable) |
| User → `MaterialFormView` submit chain | Multi-step (POST master + confirm attachments); partial failure leaves orphan material | Sequential HTTP calls |
| npm registry → `web/node_modules` | 4 [ASSUMED] packages + 1 CLAUDE.md-locked package enter build artefact | JS bundles |
| viewer / tester → DELETE paths | Cross-role privilege escalation attempts on write/delete endpoints | HTTP method + path |

---

## Threat Register

| Threat ID | Category | Component | Disposition | Mitigation (code evidence) | Status |
|-----------|----------|-----------|-------------|----------------------------|--------|
| T-04-DSL | Tampering | DSL → GORM WHERE (`internal/service/material/dsl/{lexer,parser,compile}.go` + `service.go:ListWithDSL`) | mitigate | (1) `dsl.Compile` produces typed `WhereClause`; `Column` only from `FieldMeta` whitelist; unknown → `CompileError`. (2) `service.go:ListWithDSL` uses GORM `q.Where(col+" op ?", value)` — value fully parameterised; **no `fmt.Sprintf` of user values into WHERE** (grep `fmt.Sprintf.*WHERE internal/service/material/` → only comment lines, never runtime concat). (3) DSL engine forbidden from `gorm/database-sql/net/http` import (CI `scripts/check_layering.sh`). (4) WR-01 fix (commit `b0e844f`) escapes `%`/`_`/`\` in `contains` operator to prevent LIKE wildcard injection. | closed |
| T-04-ELEV-CS | Elevation of Privilege | ColumnScheme ownership (`internal/service/columnscheme/store.go:131`) | mitigate | (1) path-level JWT only (no `RequirePerm`); service-layer `scheme.UserID != a.UserID → ErrForbidden`. (2) **admin non-bypass** (D-22 `column_scheme:write` strictly owner-scoped). (3) `TestColumnSchemeOwnershipEnforced` covers admin deleting tester1's scheme → `ErrForbidden` (HTTP 403 via `writeColumnSchemeError` per 04-02 deviation #2). | closed |
| T-04-RBAC | Elevation of Privilege | 14 new endpoints (router.go across 04-01/02/03) | mitigate | (1) `GET /materials` + `GET /materials/:id` → `PermMaterialRead`; `POST/PUT` → `PermMaterialWrite`; `DELETE` → `PermMaterialDelete` (admin only per D-22). (2) Double-ended: path `RequirePerm` + service-layer `actor.HasPerm`. (3) `handler_rbac_matrix_test.go` (3 roles × endpoints) covers viewer POST → 403. | closed |
| T-04-DEFAULT | Tampering | ColumnScheme `is_default` multi-coexistence (Pitfall #12) | mitigate | `Save` in tx: first `UPDATE` all same user+scope to `is_default=false`, then write new row; `TestApplyScheme_ToggleVisibility` covers. | closed |
| T-04-SC | Tampering | npm package legitimacy (4 `[ASSUMED]` + `vuedraggable@4.1.0` CLAUDE.md-locked) | mitigate | (1) Task 3 Part C `checkpoint:human-verify` blocking gate — user eyeballed `web/node_modules` (grep `eval`/`fetch`, versions, worker size). (2) All exact-pinned (no `^`). (3) PDF worker vendored to `web/public/pdf.worker.min.mjs` (1,029,136 bytes, NOT CDN). (4) `workflow.auto_advance` ignored for this checkpoint. **Cleared by user "approved" (2026-08-08).** | closed |
| T-04-INJ-COL | Tampering | `WhereClause.Column` injection (non-whitelisted column names) | accept | `dsl.Compile` guarantees `Column` only from `FieldMeta[code]` lookup; unknown display/code → `CompileError`. Closed at compile time, no runtime validation needed. | closed |
| T-04-ALT-CYCLE | Tampering | AddAlt cycle (`internal/service/material/alt.go:detectCycleBeforeAdd`) | mitigate | (1) `AddAlt` runs `detectCycleBeforeAdd` BEFORE INSERT (never skipped). (2) BFS **from dst** along `MaterialAlt.material_id→alt_material_id` edges; if src reachable, then `dst→…→src` already exists → adding `src→dst` would close a cycle → reject `ErrAltCycle (code=10032)`. (3) `TestAddAlt_CycleRejected` asserts `A→B` already + try `B→A` → `ErrAltCycle`. (4) 04-02 deviation note: BFS-from-dst is correct; 04-PATTERNS.md §alt.go BFS-from-src sketch only worked for 2-node cycles (corrected). | closed |
| T-04-DOS-GRAPH | DoS | Graph depth/nodes (`internal/service/material/graph.go:GraphMaxNodes=50`) | mitigate | (1) `depth` clamped to `[1,3]` (out-of-range → default 2). (2) Per-layer BFS end check `if len(visited) > GraphMaxNodes (50) return ErrGraphTooLarge (10033)` — immediate return, **no silent drop**. (3) `TestAggregateGraph_TooLarge` constructs >50-node graph → asserts `ErrGraphTooLarge`. (4) Server-side aggregation `{nodes,edges}` prevents client N+1 (D-07). | closed |
| T-04-ELEV-SUPPLIER | Elevation of Privilege | supplier/alt write endpoints RBAC | mitigate | (1) Path `RequirePerm(PermMaterialSupplierWrite/AltWrite)` blocks viewer. (2) Service-layer `actor.HasPerm` same code. (3) `TestRBACMatrixOnMaterialRelations` covers viewer PUT suppliers / POST alts → 403. | closed |
| T-04-RBAC-DELETE-ALT | Elevation of Privilege | `DELETE /alts/:id` admin-only | mitigate | (1) Path-mounted `PermMaterialDelete` (admin only per D-22). (2) Service `DeleteAlt` same-code `HasPerm`. (3) Matrix test covers tester/viewer DELETE `/alts/:id` → 403. | closed |
| T-04-SINGLE-PRIMARY | Tampering | Single-primary invariant under concurrent updates (`internal/service/material/supplier.go:UpdateSupplier`) | mitigate | (1) `UpdateSupplier` sets new `is_primary=true` inside `s.DB.Transaction`: clear all same-material `is_primary=false`, then set this row `true` — atomic in single tx. (2) SQLite WAL single-writer effective (architectural invariant #3) naturally serialises concurrent UPDATE on same material. (3) `TestSupplier_SinglePrimaryInvariant` + `TestMaterialRelation_SupplierSinglePrimaryViaHTTP` both layers. | closed |
| T-04-INJ-CONDITION | Tampering | `MaterialAlt.Condition` text injection (XSS via upstream display) | accept | `condition` is plain text stored in `model.MaterialAlt.Condition(text)`. Frontend (04-03) renders via Vue `{{ }}` text interpolation → auto-escaped. **Backend stores only, never renders.** Frontend responsibility: `MaterialAltListPanel.vue` must not `v-html` this field (verified via review of 04-03 SFC). | closed |
| T-04-PATH | Tampering | `upload.go` UUID `stored_path` (`internal/service/attachment/upload.go:75`) | mitigate | (1) `storedName := uuid.New().String() + ext` — original filename NEVER in path. (2) Original filename only stored in `att.FileName` field. (3) `TestUpload_FilenameSanitize` asserts `../../etc/passwd` input → stored_path is UUID+ext. (4) Code-grep guard `grep -v '^//' upload.go \| grep -c 'filepath.Join.*in.FileName' == 0`. | closed |
| T-04-ELEV-CONFIRM | Elevation of Privilege | ConfirmBatch ownership (`internal/service/attachment/confirm.go`) | mitigate | (1) `WHERE id IN ? AND biz_type=? AND biz_id=? AND state='temp' AND uploaded_by_id=actor.UserID` — ownership hard condition (non-owner rows not confirmed). (2) **admin non-bypass** (D-22 ownership strict). (3) `TestConfirmBatch_OwnershipCheck` asserts non-owner call `RowsAffected==0` + rows remain `state='temp'`. | closed |
| T-04-REP-GC | Repudiation | RunGC could delete confirmed (`internal/service/attachment/gc.go:28`) | mitigate | (1) `Where("state = ? AND temp_until < ?", "temp", time.Now())` — `state="temp"` **hard-coded as literal**, never parameterised. (2) `TestRunGC_NeverDeletesConfirmed` covers confirmed+expired-TTL rows NOT deleted. (3) Code-grep guard `grep -c "state.*=.*''temp''" gc.go` ≥ 1. (4) Cron GC independent of confirm logic. | closed |
| T-04-INFODISC | Information Disclosure | `/uploads/:stored_path` unauthenticated (`internal/handler/router.go:195`) | mitigate | (1) `uploads := r.Group("/uploads", middleware.JWT(authSvc))` — JWT required for all `/uploads/*`. (2) Stored UUID unguessable (defense-in-depth, but JWT is primary). (3) `TestUploadsRouteRequiresJWT` asserts no `Authorization` → 401. (4) Route chain preserved: API → Swagger → `/uploads(JWT)` → `/assets` → NoRoute (SPA fallback intact). | closed |
| T-04-SIZE-MIME | Tampering | Upload size + content-type (`internal/service/attachment/upload.go`) | mitigate | (1) `MaxUploadBytes = 20 * 1024 * 1024` + `allowedMimeTypes` whitelist (pdf/image/xlsx/csv). (2) Upload entry validates; errors return `ErrAttachmentTooLarge` / `ErrAttachmentMime`. (3) `TestUpload_SizeAndMimeGuards` asserts 20 MiB+1 byte + `application/octet-stream` → rejected. | closed |
| T-04-ORPHAN | Tampering | `MaterialFormView` submit-chain failure leaves orphan material | mitigate | (1) Frontend submit() serial chain: `POST /materials` → `confirmBatch` → on failure `DELETE /materials/:id` rollback. (2) Toast message reflects actual outcome. (3) WR-02 fix (commit `ee30c58`) **surfaces rollback delete failure** (no silent `.catch(() => {})`); user now sees real error if delete fails (e.g. FK constraint) instead of being told "撤销成功" when it failed. | closed |
| T-04-CONCURRENCY | DoS | AttachmentUploader concurrent uploads hammer SQLite WAL (Pitfall #4) | mitigate | (1) `el-upload :http-request override` + custom queue + `nextUpload()` serial dispatch (**no concurrency**, D-17). (2) `AttachmentUploader.vue` carries `onUploadProgress` + `nextUpload` + `isUploading` markers (acceptance guard). (3) SQLite WAL single-writer effective (architectural invariant #3) as backstop. | closed |
| T-04-DOS-GRAPH-FE | DoS | Frontend graph >50 nodes freezes browser (Pitfall #3) | mitigate | (1) Backend `AggregateGraph` already caps 50 nodes → `ErrGraphTooLarge (10033)` (T-04-DOS-GRAPH). (2) `MaterialRelationshipGraph.vue` catches `err.code == 10033` → renders `el-empty` "关系过多" + "返回物料列表" button. (3) Acceptance guard grep `10033 + el-empty` in `MaterialRelationshipGraph.vue`. | closed |

*Disposition: **mitigate** (implementation required) · **accept** (documented risk, mitigated by surrounding control).*
*Status: **open** · **closed**.*

**Totals:** 17 mitigated · 2 accepted · 0 open · 20 unique threats (deduplicated; `T-04-SC` appears in 04-01 and 04-03; `T-04-INJ-CONDITION` and `T-04-XSS-CONDITION` in 04-03 are the same threat — merged).

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|------------|------|
| T-04-INJ-COL | T-04-INJ-COL | `WhereClause.Column` only ever originates from `dsl.Compile`'s `FieldMeta[code]` lookup. User-supplied display names or codes that miss the whitelist raise `CompileError` at parse time — **no runtime column-injection surface exists**. Adding a runtime check would be redundant defence-in-depth at the cost of test complexity. | Threat-model author (04-01-PLAN.md §threat_model) | 2026-08-08 |
| T-04-INJ-CONDITION | T-04-INJ-CONDITION | `MaterialAlt.Condition` is plain text. Backend stores it as opaque text. Frontend renders via Vue `{{ }}` text interpolation (auto-escaped). The XSS surface is **closed at the renderer** by Vue's default escaping, not at the store. Frontend contract: `MaterialAltListPanel.vue` (and any future viewer) MUST NOT `v-html` this field. Audit by code review (04-03 review) confirmed no `v-html` binding on this field. | Threat-model author (04-02-PLAN.md §threat_model) | 2026-08-08 |

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-08-08 | 20 | 20 | 0 | Independent verification (VERIFICATION.md) + code-grep spot checks (this file) |

**Independent evidence (`VERIFICATION.md`, 2026-08-08):**
- `T-DSL`: `grep 'fmt.Sprintf.*WHERE' internal/service/material/` returns only comment lines (no runtime concat).
- `T-04-REP-GC`: `gc.go:28` `Where("state = ? AND temp_until < ?", "temp", time.Now())` — `"temp"` literal, never parameterised.
- `T-04-INFODISC`: `router.go:195` `r.Group("/uploads", middleware.JWT(authSvc))` — JWT guard before `StaticFS`.
- `T-04-PATH`: `upload.go:75` `storedName := uuid.New().String() + ext`.
- `T-04-ELEV-CONFIRM`: `confirm.go:46` `uploaded_by_id=actor.UserID` hard-condition.
- `T-04-ELEV-CS`: `columnscheme/store.go:131` `scheme.UserID != a.UserID → ErrForbidden` (admin non-bypass).
- `T-04-ALT-CYCLE`: `alt.go:detectCycleBeforeAdd` BFS from dst (Pitfall #9 corrected direction).
- `T-04-DOS-GRAPH`: `graph.go:26` `const GraphMaxNodes = 50`.

**Fix cycle (REVIEW-FIX.md, 2026-08-08):**
- WR-01 (`b0e844f`): DSL `contains` LIKE wildcard escape — closes `T-DSL` LIKE wildcard sub-vector.
- WR-03 (`1bd31ee`): `ListAlts` downstream `nil → []` normalisation — JSON contract hygiene.
- WR-02 (`ee30c58`): `MaterialFormView` rollback honesty — closes `T-04-ORPHAN` UX-lying sub-vector.

**Human-verify checkpoint clearance (T-04-SC, 2026-08-08):**
- 5 npm packages (`echarts@5.6.0`, `vue-pdf-embed@1.2.0`, `pdfjs-dist@4.0.379`, `xlsx@0.18.5`, `vuedraggable@4.1.0`) + vendored `web/public/pdf.worker.min.mjs` (1,029,136 bytes) manually verified by user.
- Mechanical scan (eval/Function/fetch/XMLHttpRequest/atob counts) corroborated legitimate package behavior (pdfjs network IO is core functionality; vue-pdf-embed fully clean; vuedraggable `new Function("return this")` is standard UMD global-this detection; echarts `atob` is base64 image decode).
- User reply: **"approved"**.

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-08-08 (independent VERIFICATION.md + spot-grep evidence; fix commits `b0e844f` / `1bd31ee` / `ee30c58` applied; human-verify checkpoint `T-04-SC` cleared by user approval).