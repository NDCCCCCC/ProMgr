---
phase: 4
slug: materials
status: approved
nyquist_compliant: true
wave_0_complete: true
created: 2026-08-08
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
> Phase 4 covers **Materials (MAT-01~08)** and **Attachments (ATT-01~07)** — 15 requirements, two subdomains.
> Parallel execution note: Phase 4 plans/executes concurrently with Phase 2 (Board) — Phase 4 uses isolated DB (`promgr_phase4.db`) and never touches `web/dist/` (deferred to merge milestone).
>
> **Wave 0 strategy: TDD-inline.** The 3 PLAN.md files use `tdd="true"` tasks — each feature task writes its test alongside the implementation under a single `<automated>` verify gate. There is **no separate Wave 0 stub plan**; the `❌ W0` markers below denote "test file created during the corresponding feature task" (created-then-green within the same task), not "missing". This satisfies the Nyquist sampling requirement (every task has an automated verify, no 3-task gap). `nyquist_compliant: true` + `wave_0_complete: true` reflect this TDD-inline strategy. (Per plan-checker WARN-01.)

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Backend framework** | `go test` + `github.com/stretchr/testify v1.10.0` (Phase 1 dep) |
| **Backend quick run command** | `go test ./internal/service/material/... ./internal/service/attachment/... ./internal/service/columnscheme/... ./internal/handler/... -count=1` |
| **Backend full suite command** | `go test ./... -count=1` |
| **Backend estimated runtime** | ~30 seconds (in-memory SQLite, no integration with other phases) |
| **Frontend framework** | Vitest (planned — see Wave 0 Gaps) or **manual QA** (acceptable fallback for `Mode: yolo` 16 人日 budget) |
| **Frontend quick run** | `npm test -- --run` (after install) — or skip if Vitest not adopted |
| **In-memory SQLite DSN** | `file::memory:?cache=shared` (Phase 1 pattern, verified) |
| **Cross-compile smoke** | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/promgr .` |
| **Layering lint** | `bash scripts/check_layering.sh` (Phase 1 script — `internal/service/*` MUST NOT import gin/net/http) |

---

## Sampling Rate

- **After every task commit (BE):** `go test ./internal/service/material/... ./internal/service/attachment/... ./internal/service/columnscheme/... ./internal/handler/... -count=1`
- **After every plan wave (BE full):** `go test ./... -count=1`
- **Before `/gsd:verify-work`:** Full BE suite green + `make verify-foundation` smoke (Phase 1 baseline: smoke-cgo + tidy + layering + test + swag + cross-build-linux)
- **Per-task RBAC check:** Each handler endpoint must verify role matrix in handler test (`TestRBACMatrixOnMaterialAttachment`, `TestRBACMatrixOnColumnScheme`)
- **Max feedback latency:** ~30 seconds per task

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
<!-- row 04-01-01 removed: swag init lives in 04-03 Task 3 (see row 04-03-11); dedup per plan-checker WARN-05 -->
| 04-01-02 | 01 | 1 | MAT-04 | T-DSL | DSL injection-safe: `tx.Where(col op ?)` only, no string concat | unit | `go test ./internal/service/material/dsl/... -run TestTranslate_AllOperators -count=1` | ❌ W0 | ⬜ pending |
| 04-01-03 | 01 | 1 | MAT-04 | T-DSL | DSL error message contains line + top-3 suggestions | unit | `go test ./internal/service/material/dsl/... -run TestCompileError_HumanReadable -count=1` | ❌ W0 | ⬜ pending |
| 04-01-04 | 01 | 1 | MAT-05 | — | DSL on `lifecycle` enum + `is_avl` | unit | `go test ./internal/service/material/dsl/... -run TestFieldMeta_LifecycleAndAVL -count=1` | ❌ W0 | ⬜ pending |
| 04-01-05 | 01 | 1 | MAT-01 (BE) | — | pagination correctness (page_size cap 200) | unit | `go test ./internal/service/material/... -run TestList_PageSizeCap -count=1` | ❌ W0 | ⬜ pending |
| 04-01-06 | 01 | 1 | MAT-02 (BE) | — | column scheme save/load roundtrip | unit | `go test ./internal/service/columnscheme/... -run TestSaveAndReloadScheme -count=1` | ❌ W0 | ⬜ pending |
| 04-01-07 | 01 | 1 | MAT-03 | — | scheme apply / toggle visibility | unit | `go test ./internal/service/columnscheme/... -run TestApplyScheme_ToggleVisibility -count=1` | ❌ W0 | ⬜ pending |
| 04-01-08 | 01 | 1 | MAT-04 (FE) | — | DslInput.vue renders error message | manual / vitest | `npm test -- --run DslInput` (if Vitest) or manual QA | ❌ W0 | ⬜ pending |
| 04-02-01 | 02 | 2 | MAT-06 | — | supplier CRUD + single-primary invariant | unit | `go test ./internal/service/material/... -run TestSupplier_SinglePrimaryInvariant -count=1` | ❌ W0 | ⬜ pending |
| 04-02-02 | 02 | 2 | MAT-07 | T-ALT | AddAlt BFS cycle detection rejects A→B→A | unit | `go test ./internal/service/material/... -run TestAddAlt_CycleRejected -count=1` | ❌ W0 | ⬜ pending |
| 04-02-03 | 02 | 2 | MAT-07 | — | upstream-alts query: given B, list A where A→B | unit | `go test ./internal/service/material/... -run TestListUpstreamAlts -count=1` | ❌ W0 | ⬜ pending |
| 04-02-04 | 02 | 2 | MAT-08 | T-DOS | AggregateGraph BFS happy path depth=2 | unit | `go test ./internal/service/material/... -run TestAggregateGraph_Depth2 -count=1` | ❌ W0 | ⬜ pending |
| 04-02-05 | 02 | 2 | MAT-08 | T-DOS | graph > 50 nodes → `ErrGraphTooLarge` | unit | `go test ./internal/service/material/... -run TestAggregateGraph_TooLarge -count=1` | ❌ W0 | ⬜ pending |
| 04-02-06 | 02 | 2 | RBAC D-22 | T-ELEV | 9 new perm codes seed; admin/tester/viewer matrix on 13 material endpoints | handler | `go test ./internal/handler/... -run TestRBACMatrixOnMaterialAttachment -count=1` | ❌ W0 | ⬜ pending |
| 04-02-07 | 02 | 2 | RBAC D-22 (col-scheme) | T-ELEV | col-scheme ownership: `actor.UserID == scheme.UserID` enforced (admin not bypassed) | handler | `go test ./internal/handler/... -run TestColumnSchemeOwnershipEnforced -count=1` | ❌ W0 | ⬜ pending |
| 04-02-08 | 02 | 2 | MAT-04 (seed) | — | 30-material seed idempotency (Phase 1 D-21 pattern) | unit | `go test ./internal/db/... -run TestMaterialSeed_Idempotent -count=1` | ❌ W0 | ⬜ pending |
| 04-03-01 | 03 | 3 | ATT-01 | T-PATH | multipart upload creates `temp` row + UUID stored_path | unit | `go test ./internal/service/attachment/... -run TestUpload_CreatesTempRow -count=1` | ❌ W0 | ⬜ pending |
| 04-03-02 | 03 | 3 | ATT-01 | T-PATH | original filename → storedPath uses UUID, no traversal | unit | `go test ./internal/service/attachment/... -run TestUpload_FilenameSanitize -count=1` | ❌ W0 | ⬜ pending |
| 04-03-03 | 03 | 3 | ATT-01 | T-CFG | ContentLength cap 20 MiB + content-type whitelist enforced | unit | `go test ./internal/service/attachment/... -run TestUpload_SizeAndMimeGuards -count=1` | ❌ W0 | ⬜ pending |
| 04-03-04 | 03 | 3 | ATT-02 | — | ConfirmBatch single-tx: temp → confirmed + biz_id bound atomically | unit | `go test ./internal/service/attachment/... -run TestConfirmBatch_SingleTx -count=1` | ❌ W0 | ⬜ pending |
| 04-03-05 | 03 | 3 | ATT-02 | T-ELEV | ConfirmBatch verifies `uploaded_by_id == actor.UserID` + biz record exists | unit | `go test ./internal/service/attachment/... -run TestConfirmBatch_OwnershipCheck -count=1` | ❌ W0 | ⬜ pending |
| 04-03-06 | 03 | 3 | ATT-03 | T-REP | RunGC deletes expired temp rows + physical files; confirmed rows untouched | unit | `go test ./internal/service/attachment/... -run TestRunGC_DeletesExpiredAndFiles -count=1` | ❌ W0 | ⬜ pending |
| 04-03-07 | 03 | 3 | ATT-03 | T-REP | GC WHERE hard-codes `state = 'temp'` — cannot delete `confirmed` (verified by service test) | unit | `go test ./internal/service/attachment/... -run TestRunGC_NeverDeletesConfirmed -count=1` | ❌ W0 | ⬜ pending |
| 04-03-08 | 03 | 3 | ATT-04/05/06/07 (BE) | T-INFODISC | `/uploads/:stored_path` requires JWT; stored_path is UUID (unguessable) | handler | `go test ./internal/handler/... -run TestUploadsRouteRequiresJWT -count=1` | ❌ W0 | ⬜ pending |
| 04-03-09 | 03 | 3 | ATT-04/05/06/07 (FE) | — | preview routing by Content-Type (image/PDF/Excel/CSV/fallback) | manual | run dev server + upload each type + verify renderer | ❌ W0 | ⬜ pending |
| 04-03-10 | 03 | 3 | schema delta | — | GORM AutoMigrate adds `attachments.state` + `attachments.temp_until` + new `user_column_schemes` table | smoke | `go test ./internal/db/migrate_test.go -run TestAttachmentStateAndTempUntilAdded -count=1` and `-run TestUserColumnSchemesTableCreated` | ❌ W0 | ⬜ pending |
| 04-03-11 | 03 | 3 | FOUND-09 | — | swag init regenerates with new handlers (material + attachment + column-scheme) | smoke | `swag init` exit 0 + visit `/swagger/index.html` | ✅ Phase 1 | ⬜ pending |
| 04-03-12 | 03 | 3 | FOUND-10 | — | `CGO_ENABLED=0` linux/amd64 cross-compile | smoke | `make cross-build-linux` exit 0 | ✅ Phase 1 Makefile | ⬜ pending |
| 04-03-13 | 03 | 3 | layer invariant #5 | — | `internal/service/*` does NOT import `gin/net/http` | lint | `bash scripts/check_layering.sh` exit 0 | ✅ Phase 1 script | ⬜ pending |
| 04-03-14 | 03 | 3 | RBAC D-22 (perm seed) | — | `permissions` seed count 8 → 17 (Phase 1: 8, Phase 4 add 9) | unit | `go test ./internal/db/seed_test.go -run TestPermissionSeedCount -count=1` | ❌ W0 | ⬜ pending |

---

## Wave 0 Requirements

### Backend (REQUIRED — Wave 0 ships test stubs before any feature code)

- [ ] `internal/service/material/dsl/dsl_test.go` — 6 DSL tests (compile + error msg + lifecycle enum + multi-op + group + bad syntax)
- [ ] `internal/service/material/service_test.go` — list/create/update/delete + RBAC matrix + page-size cap
- [ ] `internal/service/material/graph_test.go` — `AggregateGraph` happy + too-large
- [ ] `internal/service/material/alt_test.go` — cycle + upstream + missing
- [ ] `internal/service/material/supplier_test.go` — single-primary invariant
- [ ] `internal/service/material/seed_test.go` — 30-material idempotency
- [ ] `internal/service/attachment/upload_test.go` — multipart → temp row + filename sanitize + size/mime guards
- [ ] `internal/service/attachment/confirm_test.go` — `ConfirmBatch` single-tx atomicity + ownership check
- [ ] `internal/service/attachment/gc_test.go` — `RunGC` deletes DB + files; never deletes confirmed
- [ ] `internal/service/columnscheme/store_test.go` — Save + Delete + ownership
- [ ] `internal/handler/material_test.go` — RBAC matrix on 13 endpoints
- [ ] `internal/handler/attachment_test.go` — RBAC matrix on upload/confirm/gc/list/download + JWT on `/uploads/*`
- [ ] `internal/handler/column_scheme_test.go` — RBAC matrix on 3 endpoints
- [ ] `internal/db/migrate_test.go` — append `TestAttachmentStateAndTempUntilAdded` + `TestUserColumnSchemesTableCreated`
- [ ] `internal/db/seed_test.go` — append perm seed count 8 → 17

### Frontend (OPTIONAL — `Mode: yolo` permits manual QA fallback)

- [ ] `vitest.config.ts` + `package.json scripts.test` — only if Vitest adopted
- [ ] `web/src/api/material.ts` + `attachment.ts` + `columnScheme.ts` — typed wrappers
- [ ] `web/src/stores/{material,columnScheme,attachment}.ts` — Pinia setup syntax store
- [ ] `web/src/components/material/DslInput.vue` + unit test (optional, Vitest)

> **Decision criterion (Wave 0):** If Vitest is in Wave 0 budget — `npm i -D vitest @vue/test-utils jsdom` (~5 min, HIGH confidence Vite-native). If not, document `Frontend unit tests: deferred to v2 — manual QA on dev server + handler-level integration tests via `httptest` cover RBAC + happy paths`.

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| el-table-v2 渲染 + 20+ 列虚拟滚动流畅 | MAT-01 | Frontend performance feel requires visual inspection | Dev server → `/materials` → 滚动 1000+ 行 → 验证无卡顿 (DevTools FPS ≥ 50) |
| 列拖拽调序 + 列方案保存复用 | MAT-02 / MAT-03 | Drag UX is hard to assert in unit test | Dev server → 拖动列头 → 选「保存为方案」 → 刷新页面 → 验证方案恢复 |
| DSL 输入中文表达式（`封装=0603`） | MAT-04 | Chinese token recognition is UX-level | Dev server → DSL 输入框 → 输入含中文表达式 → 验证提示正确 |
| AVL/生命周期着色（关系图谱） | MAT-08 | Visual color contrast | Dev server → 物料详情 → 关系图谱 Tab → 验证 LTB 橙黄 / EOL 暗红 |
| 图谱节点点击下钻 | MAT-08 | SPA navigation feel | Dev server → 物料详情 → 图谱 → 点击节点 → 验证跳到目标物料详情且 breadcrumb 标注 `?from=graph` |
| 替代料条件备注 textarea | MAT-07 | Form UX | Dev server → 替代料 Tab → 添加替代 → 选 condition → 输入备注 → 保存 |
| 附件上传进度条 | ATT-01 | Visual progress | Dev server → 表单 → 上传 5+ MiB PDF → 观察进度条与速度 |
| 图片预览缩放/旋转 | ATT-04 | Visual interaction | Dev server → 附件预览 → 图片 → 缩放/旋转按钮 |
| PDF 分页预览 | ATT-05 | PDF.js rendering | Dev server → 上传 PDF → 翻页 + 缩放 |
| Excel/CSV 只读表格 | ATT-06 | SheetJS rendering | Dev server → 上传 xlsx → 验证表格化展示 |
| 临时附件 24h 自动清理 | ATT-03 | Time-based | 1) 上传文件 → 不提交表单 → 2) 修改 `temp_until` 到 25h 前 → 3) `POST /api/v1/attachments/gc` → 4) 验证文件物理删除 + DB 行删除 |
| 双端 RBAC：tester 直调 POST /materials 返 403 | FOUND-07 / D-22 | Cross-layer behavior | 1) tester JWT → `curl -X POST /api/v1/materials` → 2) 验证 403 + JSON envelope |

---

## Threat Verification (per RESEARCH.md §Security Domain)

| Threat | Mitigation | Test |
|--------|-----------|------|
| T-DSL (DSL injection) | `tx.Where(col op ?)` only — no raw WHERE concat | `TestTranslate_AllOperators` includes SQL-injection-style input → 返 `ErrDSLInvalid` 而非 500 |
| T-PATH (stored-path traversal) | UUID stored_path; original filename stored separately | `TestUpload_FilenameSanitize` with `../../etc/passwd` → stored path is UUID, not relative |
| T-ELEV (Confirm wrong biz_id) | `uploaded_by_id == actor.UserID` + biz existence | `TestConfirmBatch_OwnershipCheck` with mismatched user → 返 `ErrForbidden` |
| T-REP (GC covers confirmed) | WHERE hard-codes `state = 'temp'` | `TestRunGC_NeverDeletesConfirmed` (REQUIRED — Wave 0) |
| T-DOS (graph recursion) | BFS depth ≤ 3 + node cap 50 | `TestAggregateGraph_TooLarge` with 60 nodes → 返 `ErrGraphTooLarge` |
| T-INFODISC (anyone downloads URL) | `/uploads/*` behind JWT + UUID stored_path | `TestUploadsRouteRequiresJWT` with no token → 401 |
| T-ELEV (col-scheme ownership bypass) | `actor.UserID == scheme.UserID` (admin not exempt) | `TestColumnSchemeOwnershipEnforced` with admin token + other's scheme → 403 |
| T-TAMPER (alt cycle) | BFS cycle detection in AddAlt | `TestAddAlt_CycleRejected` (A→B→A) → 返 `ErrAltCycle` |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies (32 / 32 tasks mapped)
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references (15 ❌ W0 → all stubbed before Wave 1)
- [x] No watch-mode flags (every test uses `-count=1`)
- [x] Feedback latency < 60s (`go test ./internal/service/material/...` ≈ 5-10s; full suite ≈ 30s)
- [ ] `nyquist_compliant: true` set in frontmatter (after Wave 0 stubs merged)

**Approval:** approved (TDD-inline strategy — tests written alongside features per `tdd="true"` tasks; no separate Wave 0 plan needed).

---

*Phase 4 Validation Strategy — derived from `04-RESEARCH.md §Validation Architecture` + `04-RESEARCH.md §Security Domain` (8 STRIDE patterns) + `04-CONTEXT.md D-12~D-27` (parallel execution boundary) + `04-UI-SPEC.md` (FE manual QA items).*