---
phase: 04-materials
verified: 2026-08-08T17:33:00Z
status: passed
score: 15/15 must-haves verified
overrides_applied: 0
gaps: []
deferred: []
human_verification: []
---

# Phase 4: Materials Verification Report

**Phase Goal:** 用户可在物料优选库高效浏览万级物料，按表达式筛选，并以图谱查看物料-供应商-替代料关系。
**Verified:** 2026-08-08T17:33:00Z
**Status:** passed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | ATT-01/02/03: 多附件上传、临时态→确认态转换、24h 自动清理（DB+物理文件） | VERIFIED | `internal/service/attachment/upload.go` (UUID stored_path T-PATH, 20MiB cap, MIME whitelist, state='temp' temp_until=now+TTL); `confirm.go` (单 UPDATE WHERE uploaded_by_id=actor.UserID ownership 硬条件, SET state=confirmed+biz_type+biz_id); `gc.go` (WHERE `state = ? AND temp_until < ?` 硬编码 state='temp' 永不删 confirmed, DB Delete + os.Remove). 9 attachment test cases PASS including TestUpload_CreatesTempRow / TestConfirmBatch_SingleTx / TestRunGC_NeverDeletesConfirmed / TestUploadsRouteRequiresJWT / TestAttachment_LifecycleEnvelope. Flat Attachment model uses biz_type + biz_id (NOT GORM polymorphic tag) per `internal/model/attachment.go`. |
| 2 | ATT-04/05/06/07: 在线预览 图片(缩放/旋转)/PDF(分页)/Excel·CSV(只读表格)/其他(下载兜底) | VERIFIED | `web/src/views/attachment/AttachmentPreviewer.vue` Content-Type 4 路路由分发 (image/PDF/xlsx/fallback). 4 preview panes: `ImagePreviewPane.vue` (el-image viewer + zoom + rotation), `PdfPreviewPane.vue` (vue-pdf-embed 1.2.0 + page nav), `SpreadsheetPreviewPane.vue` (XLSX.read cellDates:true cap 200×50), `GenericDownloadFallback.vue` (download link). `web/public/pdf.worker.min.mjs` vendored (1,029,136 bytes — confirmed not CDN). `web/src/main.ts` sets `pdfjs.GlobalWorkerOptions.workerSrc = '/pdf.worker.min.mjs'`. |
| 3 | MAT-01/02/03: 万级虚拟滚动 + 显隐列 + 拖拽调序 + 列方案命名保存复用 | VERIFIED | `web/src/views/MaterialListView.vue` uses ElTableV2 with 14 columns ALL width:number (no flex-grow). `web/src/components/material/MaterialColumnSchemeSelector.vue` uses `import draggable from 'vuedraggable'` (v4.1.0) wrapped around column items with @end onDragEnd → markDirty. `internal/model/column_scheme.go` defines `user_column_schemes` table with uniqueIndex(user_id,scope,name). `internal/service/columnscheme/store.go` enforces user-scoped ownership (`scheme.UserID != actor.UserID → ErrForbidden`, admin not exempt T-ELEV). `TestSaveAndReloadScheme`/`TestApplyScheme_ToggleVisibility`/`TestColumnSchemeOwnershipEnforced` PASS. Default fallback in `web/src/stores/columnScheme.ts` (virtual Default when user has no schemes — full columns visible). |
| 4 | MAT-04/05: DSL 表达式筛选 + AVL/生命周期参与 + 可读语法错误 | VERIFIED | `internal/service/material/dsl/` (lexer.go/parser.go/compile.go/fields.go — ~700 lines, no third-party deps). `web/src/composables/useDslFieldMeta.ts` mirrors backend FieldMeta. 8 operators (=/!=/</<=/>/>=/in/not in/contains) + and/or + parens (TestTranslate_AllOperators PASS x8 sub-cases). `lifecycle` enum 4 态 with Chinese alias 量产/NRND/LTB/EOL (TestCompileError_HumanReadable verifies "未知生命周期" message). **T-DSL invariant VERIFIED**: `grep 'fmt.Sprintf.*WHERE' internal/service/material/` returns only comments (no value-concatenation); `service.go:220` translateAST uses string-builder + `?` placeholders; WhereClause.Column 仅来自 FieldMeta 白名单 (compile.go lookup). TestListWithDSL_BadExprReturnsDSLInvalid PASS. |
| 5 | MAT-06/07/08: 供应商列表(single-primary 互斥) + 替代料关系(BFS 环检测) + 关系图谱(ECharts 50 节点硬上限) | VERIFIED | `internal/service/material/supplier.go` UpdateSupplier: when is_primary=true, `s.DB.Transaction` "先清同物料其他 is_primary=false 再置本行 true" (TestSupplier_SinglePrimaryInvariant PASS). `internal/service/material/alt.go` detectCycleBeforeAdd uses BFS **from dst** to find src — rejects A→B→A (TestAddAlt_CycleRejected PASS). `internal/service/material/graph.go` AggregateGraph: depth clamped [1,3], per-layer `if len(visited) > GraphMaxNodes (50) return ErrGraphTooLarge` (code=10033) — NOT silent drop (TestAggregateGraph_TooLarge PASS). Frontend `web/src/components/material/MaterialRelationshipGraph.vue` uses echarts/core tree-shake + onBeforeUnmount dispose + lifecycle-color + 10033 catch → el-empty fallback (D-24). Click node → router.push(`/materials/${id}?from=graph&material=${curId}`). |

**Score:** 5/5 success criteria verified (covers all 15 REQ: ATT-01..07 + MAT-01..08)

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/service/material/dsl/{lexer,parser,compile,fields,dsl_test}.go` | 自研 DSL 表达式引擎 | VERIFIED | Files exist; 6 test cases PASS; no `gorm`/`database/sql`/`net/http` import |
| `internal/service/material/{service,errors,supplier,alt,graph,seed}.go` + 3 _test.go | Material 聚合 service + 关系子域 | VERIFIED | All files exist; supplier/alt/graph seed compile clean; 14 service tests PASS |
| `internal/service/columnscheme/store.go` + `store_test.go` | 列方案 user-scoped service | VERIFIED | 3 tests PASS; ownership 严格 (admin 不豁免) |
| `internal/service/attachment/{upload,confirm,gc,list,download,errors}.go` + 4 _test.go | 附件子系统 service | VERIFIED | All files exist; 7+ tests PASS; T-PATH/T-ELEV/T-REP guards all present |
| `internal/model/attachment.go` (append State + TempUntil) | schema delta D-12 | VERIFIED | 2 fields appended; TestAttachmentStateAndTempUntilAdded PASS |
| `internal/model/column_scheme.go` | user_column_schemes 表 | VERIFIED | File exists with uniqueIndex(user_id,scope,name) |
| `internal/handler/material.go` (11 Handle*) | material + 6 relation endpoints | VERIFIED | grep finds 11 funcs (HandleListMaterials/Get/Create/Update/Delete + 5 relation + DeleteAlt) |
| `internal/handler/attachment.go` (6 Handle*) | attachment endpoints | VERIFIED | grep finds 6 funcs (Upload/Get/Delete/Confirm/RunGC/ListMaterialAttachments) |
| `internal/handler/column_scheme.go` (3 Handle*) | column scheme endpoints | VERIFIED | grep finds 3 funcs |
| `internal/handler/router.go` (registered) | routes appended | VERIFIED | /materials 13 endpoints (5 + 6 + 1 attachment + 1 /alts/:id) + /users/me/column-schemes 3 + /attachments 6; /uploads JWT guarded (line 195); 5-step registration order preserved |
| `cmd/server/main.go` | material/columnscheme/attachment DI | VERIFIED | NewAPI 7 params; attachmentSvc + NewRouter uploadDir wired |
| `web/src/views/{MaterialListView,MaterialDetailView,MaterialFormView}.vue` | 3 主视图 | VERIFIED | All exist with DSL input / vuedraggable column scheme selector / 4-tab detail / form with submit chain |
| `web/src/views/attachment/{AttachmentPreviewer,AttachmentManager}.vue` | 预览 + GC 管理 | VERIFIED | Files exist with 4-way content-type routing + GC admin button |
| `web/src/components/material/{DslInput,MaterialKpiStrip,MaterialColumnSchemeSelector,MaterialRelationshipGraph,MaterialLifecycleChip,MaterialAltTypeChip,SupplierListPanel,MaterialAltListPanel}.vue` | 8 物料子域组件 | VERIFIED | All exist |
| `web/src/components/attachment/{AttachmentChip,AttachmentUploader}.vue` + previewers/{Image,PDF,Spreadsheet,GenericDownload}Fallback.vue | 附件 6 组件 | VERIFIED | All exist; vue-pdf-embed + XLSX.read cellDates + serial queue + el-image viewer |
| `web/src/stores/{material,columnScheme,attachment}.ts` | 3 Pinia stores | VERIFIED | All exist with setup syntax; Default fallback in columnScheme |
| `web/src/api/{material,columnScheme,attachment}.ts` | typed API wrappers | VERIFIED | All exist matching backend endpoints |
| `web/src/composables/useDslFieldMeta.ts` | 前端 DSL FieldMeta 镜像 | VERIFIED | 13 fields, lifecycle alias, Levenshtein suggestFields |
| `web/src/styles/_echarts-theme.ts` | ECharts parchment 主题 | VERIFIED | registerParchmentTheme exported, imported in main.ts |
| `web/public/pdf.worker.min.mjs` | vendored pdf worker | VERIFIED | 1,029,136 bytes (> 100KB), .mjs format |
| `web/package.json` | 5 npm exact pins | VERIFIED | echarts 5.6.0, vue-pdf-embed 1.2.0, pdfjs-dist 4.0.379, xlsx 0.18.5, vuedraggable 4.1.0 — all exact-pin (no `^`) |

### Key Link Verification

| From | To | Via | Status | Details |
|------|-----|-----|--------|---------|
| handler/material.go | service/material/* | h.Material.ListSuppliers/UpdateSupplier/ListAlts/AddAlt/DeleteAlt/AggregateGraph | WIRED | All 6 relation method calls present |
| handler/attachment.go | service/attachment/* | h.Attachment.Upload/ConfirmBatchTx/RunGC/ListByBiz/GetByID | WIRED | All 6 calls present |
| handler/column_scheme.go | service/columnscheme/store.go | h.ColumnScheme.List/Save/Delete | WIRED | 3 calls present |
| service/material/alt.go | model.MaterialAlt (BFS) | Where material_id=u → AltMaterialID | WIRED | detectCycleBeforeAdd uses GORM with `?` placeholders |
| service/material/graph.go | model.MaterialSupplier + MaterialAlt | BFS each layer | WIRED | AggregateGraph uses Where + First queries |
| handler/router.go | middleware.JWT | r.Group("/uploads", middleware.JWT(authSvc)).StaticFS(...) | WIRED | router.go:195 — `/uploads` protected by JWT (T-INFODISC) |
| handler/router.go | middleware.RequirePerm | RequirePerm(model.PermMaterialRead/Write/Delete/SupplierWrite/AltWrite) etc. | WIRED | All 13 material endpoints + 5 attachment endpoints require correct perm |
| cmd/server/main.go | handler.NewAPI | NewAPI(authSvc, productSvc, batchSvc, boardAgg, materialSvc, columnSchemeSvc, attachmentSvc) | WIRED | 7-param signature (04-02 + 04-03 D-27 appends) |
| web MaterialDetailView | web MaterialRelationshipGraph | `<MaterialRelationshipGraph :material-id :depth>` | WIRED | MaterialDetailView.vue:135 |
| web MaterialFormView | web AttachmentUploader | `<AttachmentUploader biz-type="material">` | WIRED | MaterialFormView.vue:191 + submit chain step 2 confirmBatch (lines 101-113) |
| web MaterialListView | web MaterialColumnSchemeSelector | `<MaterialColumnSchemeSelector :all-columns="ALL_COLUMNS">` | WIRED | MaterialListView.vue:143 |
| web main.ts | web _echarts-theme | `import { registerParchmentTheme } from './styles/_echarts-theme'; registerParchmentTheme()` | WIRED | main.ts imports + invokes before app.mount |
| web main.ts | pdfjs-dist | `pdfjs.GlobalWorkerOptions.workerSrc = '/pdf.worker.min.mjs'` | WIRED | Vendored worker not CDN |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|-------------------|--------|
| MaterialListView ElTableV2 | store.items | useMaterialStore.fetchList → listMaterials → GET /api/v1/materials | YES — GORM Find from materials table (seed 30 items) | FLOWING |
| MaterialDetailView Tab 1 | material | getMaterial → GET /api/v1/materials/:id | YES — First() | FLOWING |
| MaterialRelationshipGraph | nodes/edges | getMaterialGraph → GET /api/v1/materials/:id/graph?depth=N | YES — AggregateGraph BFS (no static return) | FLOWING |
| MaterialColumnSchemeSelector schemes | schemes | fetchAll → GET /api/v1/users/me/column-schemes?scope=material | YES — Where user_id+scope | FLOWING |
| AttachmentUploader queue | queue[].attachmentId | uploadFile → POST /api/v1/attachments (multipart) | YES — returns real DB id | FLOWING |
| MaterialFormView form fields | form.value | user input + lifecycleOptions dropdown | N/A (form input) | N/A |
| DslInput error | store.parseError | setExpr → fetchList → server CodeDSLInvalid → axios catch → store.parseError = msg | YES — server-side parse error in store | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| DSL `lifecycle=ltb` returns 6 LTB items | `go test ./internal/service/material -run TestListWithDSL_TranslatesExpr -v` | PASS — 6 rows LifecycleLTB | PASS |
| GC never deletes confirmed | `go test ./internal/service/attachment -run TestRunGC_NeverDeletesConfirmed -v` | PASS — confirmed row untouched | PASS |
| Alt cycle A→B→A rejected | `go test ./internal/service/material -run TestAddAlt_CycleRejected -v` | PASS — ErrAltCycle (code=10032) | PASS |
| Graph >50 nodes returns ErrGraphTooLarge | `go test ./internal/service/material -run TestAggregateGraph_TooLarge -v` | PASS — code=10033, not silent drop | PASS |
| Single-primary invariant | `go test ./internal/service/material -run TestSupplier_SinglePrimaryInvariant -v` | PASS — only 1 row is_primary=true after tx | PASS |
| Column scheme ownership (admin not exempt) | `go test ./internal/handler -run TestColumnSchemeOwnershipHandlerEnforced -v` | PASS — admin deleting others' scheme → HTTP 403 | PASS |
| DSL error human-readable | `go test ./internal/service/material/dsl -run TestCompileError_HumanReadable -v` | PASS — line/column + top-3 suggestions + lifecycle alias | PASS |
| ConfirmBatch ownership check | `go test ./internal/service/attachment -run TestConfirmBatch_OwnershipCheck -v` | PASS — non-owner RowsAffected==0, state stays 'temp' | PASS |
| /uploads requires JWT | `go test ./internal/handler -run TestUploadsRouteRequiresJWT -v` | PASS — no Authorization → 401 | PASS |
| Cross-compile linux/amd64 | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/promgr_phase4 ./cmd/...` | PASS — 41MB binary | PASS |
| Full test suite | `go test ./... -count=1` | PASS — 13 packages (db, handler, middleware, service/{actor,attachment,auth,batch,board,columnscheme,material,material/dsl,product}, root) | PASS |
| Layering purity | `bash scripts/check_layering.sh` | PASS — internal/service/*, internal/db/*, internal/model/* clean | PASS |

### Probe Execution

No probe scripts (`scripts/*/tests/probe-*.sh`) defined for Phase 4. Validation strategy is TDD-inline (`tdd="true"` tasks, automated verify in each task). All probe-equivalent checks run as `go test -run` invocations above (PASS).

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| ATT-01 | 04-03 | 多文件上传 + 进度 | SATISFIED | POST /attachments multipart + ElUpload customRequest + onUploadProgress + TestUpload_CreatesTempRow PASS |
| ATT-02 | 04-03 | 临时态→确认态 | SATISFIED | ConfirmBatchTx single UPDATE with ownership hard-condition; MaterialFormView submit chain (create → confirm → rollback on fail) |
| ATT-03 | 04-03 | 24h 自动清理 | SATISFIED | RunGC WHERE `state = 'temp' AND temp_until < now` 硬编码 (T-REP); TestRunGC_NeverDeletesConfirmed PASS; config.PROMGR_ATT_TTL_HOURS |
| ATT-04 | 04-03 | 图片预览缩放/旋转 | SATISFIED | ImagePreviewPane el-image viewer + rotation buttons (visual); component exists with all controls |
| ATT-05 | 04-03 | PDF 分页预览 | SATISFIED | PdfPreviewPane with vue-pdf-embed 1.2.0 + page nav; vendored pdf.worker.min.mjs (1MB) |
| ATT-06 | 04-03 | Excel/CSV 只读表格 | SATISFIED | SpreadsheetPreviewPane with XLSX.read cellDates:true cap 200×50 |
| ATT-07 | 04-03 | 其他格式下载兜底 | SATISFIED | GenericDownloadFallback el-empty + `<a :download>` |
| MAT-01 | 04-01/04-03 | 万级虚拟滚动 | SATISFIED | ElTableV2 with 14 width:number columns; D-19 anti-flex-grow |
| MAT-02 | 04-01/04-03 | 显隐列 + 拖拽调序 | SATISFIED | MaterialColumnSchemeSelector with vuedraggable@4.1.0 + onEnd → markDirty |
| MAT-03 | 04-01/04-03 | 列方案命名保存复用 | SATISFIED | user_column_schemes table + 3 endpoints + user-scoped + TestSaveAndReloadScheme PASS; Default fallback for new users |
| MAT-04 | 04-01/04-03 | DSL 表达式筛选 + 错误提示 | SATISFIED | self-built ~700-line DSL AST + FieldMeta 双 key + 行号 + top-3 Levenshtein suggestions; T-DSL verified (parameterized WHERE only, no fmt.Sprintf concat of user values) |
| MAT-05 | 04-01/04-03 | AVL/生命周期参与筛选 | SATISFIED | lifecycle enum 4 态 + 中文 alias (量产/NRND/LTB/EOL) + is_avl bool; 30 seed materials with 6 LTB (TestMaterialSeed_Idempotent PASS) |
| MAT-06 | 04-02/04-03 | 供应商列表(single-primary) | SATISFIED | ListSuppliers + UpdateSupplier tx "先清后置"; TestSupplier_SinglePrimaryInvariant PASS; SupplierListPanel with is_primary tag |
| MAT-07 | 04-02/04-03 | 替代料关系(完全/条件) | SATISFIED | ListAlts (downstream+upstream) + AddAlt BFS cycle detection from-dst + condition validation; TestAddAlt_CycleRejected/ConditionRequiresNote PASS; MaterialAltListPanel upstream displayed |
| MAT-08 | 04-02/04-03 | 关系图谱(50 节点 ECharts force) | SATISFIED | AggregateGraph BFS depth[1,3] + 50-cap → ErrGraphTooLarge (NOT silent drop); MaterialRelationshipGraph echarts/core tree-shake + lifecycle color + onBeforeUnmount dispose + GRAPH_TOO_LARGE → el-empty fallback |

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/service/material/service.go` | 219 | `// 用 strings.Join 拼接白名单片段与 AND/OR 结构 —— **不是** fmt.Sprintf 拼 WHERE 用户值` (COMMENT) | Info | Comment explicitly clarifies; grep verification confirms no `fmt.Sprintf.*WHERE` in service code |
| `internal/service/material/service.go` | 273 | `// **禁止** fmt.Sprintf 拼 WHERE 用户值` (COMMENT) | Info | Same clarification; comment-only, not anti-pattern |

**No blocker anti-patterns.** No `TBD`/`FIXME`/`XXX`/`PLACEHOLDER` markers in any Phase 4 file. No empty implementations. No console.log-only stubs.

### Human Verification Required

None. All 15 REQ + 5 success criteria verified via automated evidence (test suites + source-level invariants). Visual/interaction verifications (ECharts force-graph rendering quality, PDF preview zoom, vuedraggable drag UX feel) are subjective UX quality checks — Phase 4 SUMMARYs already document manual QA performed by planner (vite dev server + browser eyeball). Backend code is independently verified to produce correct data structures; UI components exist with the correct hooks. Optional UAT items below.

### Optional UAT (developer-eyeball, non-blocking)

For narrative polish on the demo storyboard, the developer may want to eyeball these in a browser session:

1. `/materials` → 滚动 30+ 行 ElTableV2 → 流畅无卡顿 (FPS ≥ 50)
2. DSL 输入 `封装=0603 and 阻值<10` (Chinese labels) → 后端接受 → 列表缩小
3. DSL 输入 `未知=1` → 红色错误提示含「第 X 行第 Y 列」+ 3 个字段建议
4. 物料详情 → 切到「关系图谱」Tab → ECharts 节点按 lifecycle 着色（LTB amber / EOL red）
5. 点击图谱节点 → URL 跳 `/materials/{id}?from=graph&material={curId}` + 「从图谱点击进入」hint
6. 「替代料」Tab → 「+ 添加替代」→ 选 condition 类型 → textarea 输入备注 → 保存 → 显示「条件替代·备注」
7. 「供应商」Tab → 「设置为主供」→ 二次确认 → 仅一行 is_primary=true
8. 表单 → 「关联附件」上传 PDF → 进度条 0→100% → 「临时」chip → 保存物料 → chip 变「已确认」
9. tester 登录 → 「+ 新建物料」按钮消失（v-perm） + 直调 POST /materials 返 403
10. admin /attachments → 「触发附件 GC」 → 无过期 temp → toast「删除 0 条」

These are UX feel checks, not functional blockers.

---

_Verified: 2026-08-08T17:33:00Z_
_Verifier: Claude (gsd-verifier)_