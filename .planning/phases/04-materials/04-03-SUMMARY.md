---
phase: 04-materials
plan: 03
subsystem: 附件子系统 + 物料前端全集 + 集成收尾 (Attachment backend + Material/Attachment frontend + integration)
tags: [attachment, upload, gc, jwt-guard, el-table-v2, echarts, vue-pdf-embed, xlsx, vuedraggable, dsl]
requires:
  - phase: 04-01
    provides: "material.Service 聚合根 + DSL 引擎 + ColumnScheme user-scoped + 9 RBAC perm + 30 物料种子 + 8 handler 端点 + 5 npm 依赖（echarts/vue-pdf-embed/pdfjs-dist/xlsx/vuedraggable）+ vendored pdf worker"
  - phase: 04-02
    provides: "supplier(single-primary tx) + alt(BFS cycle from-dst) + graph(50-node cap BFS) 三 service + 6 handler 端点 + ErrAltCycle/ErrGraphTooLarge 哨兵"
provides:
  - "Attachment service：Upload(UUID stored_path + 20MiB/MIME 白名单 + state=temp) / ConfirmBatchTx(ownership T-ELEV) / RunGC(WHERE 硬编码 state=temp 永不删 confirmed T-REP) / ListByBiz / GetByID / Delete"
  - "6 handler 端点（/attachments POST/GET/DELETE + /confirm + /gc + /materials/:id/attachments）+ attachmentDTO + writeAttachmentError"
  - "/uploads 路由组挂 middleware.JWT（T-INFODISC 缓解）：无 Authorization → 401"
  - "schema delta D-12：attachment.state varchar(16) default 'temp' + temp_until *time.Time（AutoMigrate ADD COLUMN，唯一 schema 增量）"
  - "Material 前端全集：MaterialListView（ElTableV2 全列 width:number D-19 + DslInput + 列方案选择器含 vuedraggable 拖拽调序 MAT-02 + KpiStrip）/ MaterialDetailView 4 Tab（基本信息/供应商/替代料/关系图谱，懒加载）/ MaterialFormView（5 section + AttachmentUploader 串行队列 + confirm 失败回滚主单）"
  - "MaterialRelationshipGraph：ECharts force-graph（tree-shake echarts/core）+ lifecycle 着色 + 50 节点 el-empty 兜底（D-24）+ chart.dispose"
  - "Attachment 预览 4 路：image（el-image viewer）/ PDF（vue-pdf-embed 分页）/ xlsx（XLSX.read cellDates cap 200×50）/ 兜底下载"
  - "AttachmentUploader 串行队列（D-17：addFiles→nextUpload 禁并发）+ AttachmentChip（temp/confirmed/expired 态）"
  - "Pinia stores（material/columnScheme/attachment）+ api wrappers + useDslFieldMeta composable + _echarts-theme parchment 主题"
affects:
  - "Phase 4 全部 15 REQ 闭环（ATT-01..07 + MAT-01..08）；可触发 complete-milestone 合并主线"
  - "internal/{handler,service,config,model,db}/ 共享文件 append-only（router/api/main/migrate_test/errors/config/model）"
  - "web/src 共享文件 append（router/index.ts + LayoutView nav + main.ts ECharts 主题/pdf worker）"
tech-stack:
  added:
    - "google/uuid（promoted indirect→direct，UUID stored_path T-PATH）"
    - "前端 echarts/core tree-shake + vue-pdf-embed 1.2.0 + xlsx 0.18.5（04-01 已装，本 plan 消费）"
  patterns:
    - "附件状态机：upload(temp) → confirm(confirmed) → gc(temp+expired 双删)；WHERE 硬编码 state='temp' 永不删 confirmed"
    - "ownership 硬条件（uploaded_by_id==actor.UserID）：confirm/delete/gc 统一 T-ELEV；admin 不豁免"
    - "ConfirmBatchTx 部分 Success 语义：RowsAffected != len 时 slog.Warn 不报错（前端按 ID 回查）"
    - "/uploads JWT 守卫 + 前端 fetchBlob（带 Bearer 拉 blob + createObjectURL）绕过 img src 401"
    - "列拖拽调序在「列配置编辑器」内（vuedraggable 包裹列条目），非拖 el-table-v2 表头（columns prop 数组顺序决定）"
    - "Default 列方案 fallback（Q5）：用户无方案时虚拟全列可见，不写 DB，不白屏"
key-files:
  created:
    - "internal/service/attachment/{upload,confirm,gc,list,download,errors}.go"
    - "internal/service/attachment/{helpers,upload,confirm,gc}_test.go"
    - "internal/handler/attachment.go"
    - "internal/handler/attachment_rbac_test.go"
    - "web/src/api/{material,columnScheme,attachment}.ts"
    - "web/src/stores/{material,columnScheme,attachment}.ts"
    - "web/src/composables/useDslFieldMeta.ts"
    - "web/src/styles/_echarts-theme.ts"
    - "web/src/components/material/{DslInput,MaterialKpiStrip,MaterialColumnSchemeSelector,MaterialLifecycleChip,MaterialAltTypeChip,MaterialRelationshipGraph,SupplierListPanel,MaterialAltListPanel}.vue"
    - "web/src/components/attachment/{AttachmentChip,AttachmentUploader}.vue"
    - "web/src/components/attachment/previewers/{ImagePreviewPane,PdfPreviewPane,SpreadsheetPreviewPane,GenericDownloadFallback}.vue"
    - "web/src/views/material/{SupplierEditDialog,MaterialAltEditDialog,ColumnSchemeSaveDialog}.vue"
    - "web/src/views/attachment/{AttachmentPreviewer,AttachmentManager}.vue"
    - "web/src/views/{MaterialListView,MaterialDetailView,MaterialFormView}.vue"
  modified:
    - "internal/model/attachment.go（+State +TempUntil）"
    - "internal/config/config.go（+UploadDir +AttachmentTempTTLHours +envIntOr）"
    - "internal/service/errors.go（+CodeAttachmentTooLarge/Mime/Temp 10040-10042）"
    - "internal/handler/router.go（+/attachments 6 路由 + /materials/:id/attachments + /uploads JWT 守卫）"
    - "internal/handler/api.go（+Attachment 字段，NewAPI 6→7 参）"
    - "internal/handler/router_test.go（NewAPI nil 7 参 + NewRouter uploadDir）"
    - "internal/handler/handler_rbac_matrix_test.go（newMatrixRouter 注入 attachmentSvc + uploadDir）"
    - "internal/db/migrate_test.go（+TestAttachmentStateAndTempUntilAdded）"
    - "cmd/server/main.go（+attachmentSvc DI + NewRouter uploadDir）"
    - "go.mod（google/uuid indirect→direct）"
    - "web/src/views/LayoutView.vue（+物料优选库 nav）"
    - "web/src/router/index.ts（+5 路由）"
    - "web/src/main.ts（+registerParchmentTheme + pdfjs workerSrc）"
    - "web/src/styles/_tokens.css（+Phase 4 EP vars）"
decisions:
  - "ConfirmBatchTx Rule-1 修正：plan WHERE 含 biz_type=?(目标) 但新上传 temp 行 biz_type=\"\"（待绑定），过滤会匹配零行 → ATT-02 不可用。改为 SET biz_type=bizType + 保留 ownership(uploaded_by_id) 硬条件（T-ELEV 真实不变量）"
  - "biz 附件列表用具体路由 /materials/:id/attachments（Rule-1 修正 plan generic /:biz_type/:biz_id/attachments 草图）：避免 plural/singular 不一致（URL 'materials' vs stored 'material'）+ gin 静态/param 冲突。HandleListMaterialAttachments 硬编码 biz_type=material"
  - "NewAPI 6→7 参 + NewRouter 3→4 参（Rule-3 签名演进，D-27 末尾 append；router_test/newMatrixRouter nil/值 跟进）"
  - "前端 _tokens.css 用既有 ANSI/copper 变量名（--copper-500/--ansi-*-700），非 plan 草述的 --brand-copper-text/--steel-* （后者不存在，用之会产空值 CSS）"
  - "可访问性 temp 态 GetByID 仅 owner 可见（confirmed 全员可见）：TestRBACMatrixOnAttachments 先 confirm 再 GET（temp 私有是安全属性，非缺陷）"
metrics:
  duration: "~31 min"
  completed: "2026-08-08"
  tasks: "4 (Task 1 TDD RED+GREEN backend, Task 2a Material frontend, Task 2b Attachment frontend+wiring, Task 3 swag+smoke)"
  commits: 4
  tests_added: 13
requirements: [ATT-01, ATT-02, ATT-03, ATT-04, ATT-05, ATT-06, ATT-07, MAT-06, MAT-07, MAT-08]
---

# Phase 4 Plan 03: 附件子系统 + 物料前端全集 + 集成收尾 Summary

附件后端（Upload UUID stored_path + 20MiB/MIME 白名单 + state=temp / ConfirmBatchTx ownership 硬条件 / RunGC WHERE 硬编码 state=temp 永不删 confirmed / /uploads JWT 守卫）+ Material 前端全集（ElTableV2 全列 width:number + DSL 输入 + vuedraggable 列拖拽调序 + 4 Tab 详情含 ECharts 力导向图 50 节点兜底 + 表单 submit 链 confirm 失败回滚）+ Attachment 4 路预览（image/PDF/xlsx/兜底）+ 串行上传队列。Phase 4 三波收官，15 REQ 全闭环。

## What Was Built

### 1. 附件后端 service（`internal/service/attachment/`，T-PATH/T-ELEV/T-REP/T-SIZE/T-MIME 集中缓解点）
- **Upload**：UUID stored_path（`uuid.New()+ext`，禁原文件名拼路径 T-PATH）+ 20 MiB 上限（T-SIZE）+ 8 类 MIME 白名单（T-MIME）+ 写盘后 DB 行 state=temp temp_until=now+TTL。
- **ConfirmBatchTx**：单 UPDATE `WHERE id IN ? AND state='temp' AND uploaded_by_id=actor.UserID` SET state=confirmed + biz_type + biz_id。**ownership 硬条件**（admin 不豁免，T-ELEV）。部分 Success 时 slog.Warn 不报错。
- **RunGC**：`WHERE state='temp' AND temp_until<now`（**硬编码 state=temp 永不删 confirmed**，T-REP）→ DB Delete + os.Remove 双清。GC admin only。
- **ListByBiz/GetByID/Delete**：confirmed 列表 + 可见性（temp 仅 owner）+ owner-only 删除。

### 2. 6 handler 端点 + /uploads JWT 守卫（`handler/attachment.go` + `router.go`）
- POST /attachments（multipart）/ GET /:id / DELETE /:id / POST /confirm / POST /gc / GET /materials/:id/attachments。
- 路由顺序：/attachments/confirm 与 /gc 注册在 /:id 之前（gin 静态优先于动态 :id）。
- **/uploads 路由组挂 middleware.JWT（T-INFODISC）**：无 Authorization → 401，不返文件。

### 3. schema delta D-12（唯一 schema 增量）
- `attachment.state varchar(16) default 'temp'` + `temp_until *time.Time`，GORM AutoMigrate ADD COLUMN（glebarez/sqlite 支持，无 raw SQL）。

### 4. Material 前端全集（27 新文件）
- **MaterialListView**：ElTableV2 14 列全 width:number（D-19 禁弹性列宽）+ DslInput（行号错误 + top-3 建议）+ MaterialColumnSchemeSelector（**vuedraggable 列拖拽调序 MAT-02** + Default fallback Q5）+ MaterialKpiStrip（量产/NRND/LTB/EOL 计数）。
- **MaterialDetailView**：4 Tab（基本信息/供应商/替代料/关系图谱）懒加载；图谱节点点击 router.push 跳详情。
- **MaterialRelationshipGraph**：echarts/core tree-shake + parchment 主题（force repulsion200/gravity0.05）+ lifecycle 着色 + **10033→el-empty 兜底（D-24）** + onBeforeUnmount chart.dispose。
- **MaterialFormView**：5 section collapse + AttachmentUploader + **submit 链：建主单 → confirm 附件 → 失败回滚 DELETE 主单（PITFALLS §5）**。
- **stores/composables**：useMaterialStore（fetchList + lifecycleCounts）+ useColumnSchemeStore（Default fallback + dirty 跟踪）+ useAttachmentStore（串行队列）+ useDslFieldMeta（镜像后端 fields.go）。

### 5. Attachment 前端 + 4 路预览
- **AttachmentUploader**：el-upload :http-request override → store.addFiles → **nextUpload 串行（D-17 禁并发）** + axios onUploadProgress 进度条。
- **AttachmentPreviewer 4 路**：image（el-image viewer）/ PDF（vue-pdf-embed 分页，vendored worker）/ xlsx（XLSX.read cellDates cap 200×50）/ 兜底下载。3px steel-900 bezel frame。
- 前端用 fetchBlob（带 Bearer 拉 blob + createObjectURL）绕过 /uploads JWT 下 `<img src>` 的 401。

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 — 正确性] ConfirmBatchTx WHERE 条件修正**
- **Found during:** Task 1 GREEN（confirm 实现）
- **Issue:** plan 的 WHERE 含 `biz_type = ?`（目标 bizType，如 "material"），但新上传的 temp 行 biz_type="" （Upload 显式置空，待 confirm 时才绑定），用目标 bizType 过滤会匹配零行 → ATT-02 主流程不可用。
- **Fix:** WHERE 仅保留 `id IN ? AND state='temp' AND uploaded_by_id=actor.UserID`（ownership 是 T-ELEV 真实不变量），SET 改为同时赋 `biz_type=bizType + biz_id=bizID`。TestConfirmBatch_SingleTx 显式验证 3 行均 confirmed + biz_id 绑定。
- **Files modified:** internal/service/attachment/confirm.go
- **Commit:** 9466a96

**2. [Rule 1 — 正确性] biz 附件列表用具体路由 /materials/:id/attachments**
- **Found during:** Task 1 GREEN（handler lifecycle 测试调试）
- **Issue:** plan 草图用 generic `v1.GET("/:biz_type/:biz_id/attachments")`，但 URL `/materials/1/attachments` 捕获到 plural "materials"，而 stored `model.BizTypeMaterial="material"` 是 singular → ListByBiz WHERE biz_type='materials' 匹配零行。且 generic `/:biz_type/...` 与 `/materials` 静态组有 gin 路由树冲突风险。
- **Fix:** 改为具体路由 `materials.GET("/:id/attachments")`（materials 组内）+ 新 handler `HandleListMaterialAttachments` 硬编码 biz_type=material。matches stored 常量，无 plural/singular 不一致。
- **Files modified:** internal/handler/router.go、internal/handler/attachment.go
- **Commit:** 9466a96

**3. [Rule 3 — 签名演进] NewAPI 6→7 参 + NewRouter 3→4 参（D-27 末尾 append）**
- **Found during:** Task 1 GREEN（DI wiring）
- **Issue:** 附件 service 需注入 API 聚合根 + router 需 uploadDir 配 /uploads StaticFS。
- **Fix:** NewAPI 末尾 append attachmentSvc 第 7 参；NewRouter 末尾 append uploadDir 第 4 参。router_test.go（nil×7 + uploadDir ""）+ newMatrixRouter（attachment.NewService + t.TempDir）跟进。
- **Files modified:** api.go、router.go、router_test.go、handler_rbac_matrix_test.go、main.go
- **Commit:** 9466a96

**4. [文档/视觉] _tokens.css 既有变量名 vs plan 草述变量名**
- **Issue:** plan UI-SPEC 草述用 `--brand-copper-text` / `--parchment-200` / `--steel-700` / `--ansi-green-text` 等变量，但 02-03 实际落地的 _tokens.css 用 `--copper-500` / `--ansi-grey-100` / `--ansi-grey-700` / `--ansi-green-700`。
- **Fix:** 前端全程用既有 REAL token 名（copper-500/ansi-*-700 等），保证与 02-03 视觉语言一致 + 非空值 CSS。非缺陷，是 plan 草述与 02-03 落地的命名对齐。

---

**Total deviations:** 4（2 Rule-1 正确性必需 + 1 Rule-3 签名演进 + 1 命名对齐）
**Impact on plan:** 零 scope creep；D-27 并行边界全程遵守（共享文件 append-only，web/dist 不 rebuild，promgr_phase4.db 隔离）。

## Verification Evidence

### 自动化（全绿）
- `go test ./...` —— 19 包全 PASS（attachment 9 新 [service 9 + migrate 1] + handler 3 新 + 04-01/04-02/Phase 1/2 全不退化）。
- `bash scripts/check_layering.sh` —— PASS（attachment 新包不引 gin/net/http）。
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` —— PASS，41 MB 单二进制（无 cgo，FOUND-10 不退化）。
- `go list -deps ./...` —— 无 mattn/go-sqlite3 / gorm.io/driver/sqlite（cgo 守卫）。
- `npx vue-tsc --noEmit` —— 0 errors（Composition API + `<script setup>` + TS 全程）。
- `swag init` —— 40 summaries（含 Phase 4 全部 attachment/relation/column_scheme 端点）。

### 源码安全断言
- **T-PATH**：`grep -c 'uuid.New' upload.go` = 1；`grep -c 'filepath.Join.*in.FileName' upload.go` = 0（原文件名不拼路径）。
- **T-REP**：`grep -c 'state.*=.*temp' gc.go` ≥ 1（RunGC WHERE 硬编码 state='temp'）。
- **T-INFODISC**：`grep 'r.Group("/uploads", middleware.JWT' router.go` ≥ 1（/uploads 加 JWT）。
- **D-19**：`grep -c 'width:[0-9]' MaterialListView.vue` = 15（≥15）；`grep -c 'flex-grow'` = 0（禁弹性列）。
- **D-17**：AttachmentUploader.vue `onUploadProgress|nextUpload|isUploading` = 4（≥3，串行队列）。
- **D-16**：4 路预览（image/PDF/xlsx/fallback）+ vue-pdf-embed + XLSX.read cellDates + el-image preview-src-list + `<a download>`。
- **D-24**：MaterialRelationshipGraph 10033 分支 + el-empty + draggable:false + roam:true + onBeforeUnmount dispose。

### D-27 并行安全
- 共享文件全 append-only：router.go（products/batches/materials/users 段 23 处 handler 引用不变 + /uploads 段升级加 JWT）、api.go（6 字段顺序不变 + Attachment 末尾）、main.go（既有装配顺序不变 + attachmentSvc 末尾）、migrate_test（仅 append TestAttachmentStateAndTempUntilAdded）、errors.go（仅 append 10040-10042）、model/attachment.go（仅 append 2 字段）。
- web/dist 未被本 phase 修改（`git diff HEAD~4 -- web/dist/` 空；既有 M 是 phase 2 残留）。
- promgr_phase4.db 隔离（未 rename 到 promgr.db，留 complete-milestone）。

## Commits

| SHA | 类型 | 摘要 |
|-----|------|------|
| `e84de65` | test(04-03) RED | attachment service tests + schema delta + errNotImplemented stubs（13 测试全 FAIL） |
| `9466a96` | feat(04-03) GREEN | attachment backend（Upload/Confirm/GC/List/Delete + 6 端点 + /uploads JWT + DI）|
| `c4ed17d` | feat(04-03) | Material frontend（list/detail/graph/dialogs/stores/ECharts 主题，20 文件）|
| `fa946a5` | feat(04-03) | attachment frontend + MaterialFormView + 共享 wiring（14 文件）|

Task 3（swag init + verify-foundation smoke）无新提交：docs/swagger/* 被 .gitignore 视为构建产物，smoke 为验证步骤（layering + go test + cross-build 全绿）。

## TDD Gate Compliance

Task 1（`tdd="true"`）走 RED/GREEN 双提交：
- RED `e84de65`：service 包 stubs 返 errNotImplemented（非哨兵，04-02 模式），13 测试全 FAIL（断言失败，无假 GREEN）。
- GREEN `9466a96`：真实实现，13 测试全 PASS。
gate 序列合规（test → feat）。无 REFACTOR 单独提交（实现已简洁）。

## Parallel Execution Boundary（D-27 遵守）

- 共享文件全 append-only（见上 Verification §D-27）。
- 所有提交 pathspec-scoped（仅 04-03 的 51 文件 + go.mod），Phase 2 UAT 提交（`c38bad0`）在 Task 1 RED/GREEN 间 interstitial 落地，未扫入 04-03 任一提交。
- web/dist 不 rebuild（D-27，留 complete-milestone）；前端 vue-tsc 0 err 验证。

## Known Stubs

无。后端 6 端点 + 前端全集端到端可跑通（httptest 矩阵 + 业务错误信封 + lifecycle envelope + /uploads JWT 401 全绿；前端 vue-tsc 0 err）。手动 QA（vite dev server 滚动/DSL/图谱/上传/预览）留给 phase verifier。

## Threat Flags

无新增攻击面超出 plan `<threat_model>`。T-04-PATH / T-04-ELEV-CONFIRM / T-04-REP-GC / T-04-INFODISC / T-04-SIZE-MIME / T-04-ORPHAN / T-04-CONCURRENCY / T-04-DOS-GRAPH-FE 八项 mitigate 全部就位（UUID stored_path + ownership 硬条件 + WHERE 硬编码 state=temp + /uploads JWT + 20MiB/MIME 白名单 + submit 链回滚 + 串行队列 + 50 节点 el-empty）。T-04-XSS-CONDITION 接受态（condition 纯文本 {{ }} 自动转义）。T-04-SC 包合法性 04-01 已 checkpoint approved。

## Self-Check: PASSED

- 全部 key-files.created 路径存在（attachment service 6 + tests 4 + handler 2 + 前端 api 3 + stores 3 + composables 1 + styles 1 + components 14 + views 8 = 42）。
- 全部 key-files.modified 路径存在（14）。
- 4 提交 SHA 全在 `git log`（e84de65 / 9466a96 / c4ed17d / fa946a5）。
- 最终回归 `go test ./...` 全 PASS（19 包）；layering PASS；vue-tsc 0 err；CGO_ENABLED=0 linux/amd64 41 MB PASS；swag init 40 summaries。
