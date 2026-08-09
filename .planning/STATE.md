---
gsd_state_version: 1.0
milestone: v1.0
milestone_name: milestone
status: executing
last_updated: "2026-08-09T03:55:56.356Z"
progress:
  total_phases: 1
  completed_phases: 1
  total_plans: 4
  completed_plans: 4
  percent: 100
---

# Project State — ProMgr

## Project Reference

**Core value**: 一条完整的质量闭环必须端到可演示：建产品型号 → 开试制批次 → 派测试工单（看板）→ 上报检验数据（动态表单，按 USL/LSL 自动判 OK/NG）→ 判 NG 一键生成异常单 → 8D 流程（鱼骨图根因）→ 套用模板生成测试报告 → 沉淀进问题库 → 报表看帕累托不良分布。**资源紧张时优先保主线；其余皆为增强。**

**Project nature**: 个人演示项目集项目（16 人日 / 3 周），对标"以禅道形式管理制造业生产流程"类 JD；评价标准是"能否在演示中讲出深度"。

**Mode**: Vertical MVP（每阶段交付端到端 DB+API+UI 切片）。

---

## Current Position

Phase: 07 (dashboard) — CLOSED ✓✓✓✓ (07-01 + 07-02 + 07-03 + 07-04 all done)
Plan: 4 of 4

**Phase 6 06-02b status**: 报告前端切片（Wave 2 slice B 已交付 1926a30 Task1 api+stores + c0ee849 Task2 views+components，2 commits / ~6min / 9 files）。typed API client + 2 Pinia setup stores 用 snapshot beginMutation/commit/rollback 模式 + 3 views 覆写 06-01b 占位 + 3 leaf components。`web/src/api/report.ts` 9 typed wrappers 全覆盖 06-02a 9 endpoint（5 模板 CRUD + generate + preview + pdf + excel blob）+ REPORT_CODES 常量块 10021-10029 + 别名 Conflict=10005/Validation=10003（与 NCR_CODES/SCHEDULE_CODES 同款集中，组件禁止裸写数字错误码）+ ReportType/ReportFormat/ReportTemplate/ReportInstance snake_case 类型对齐 backend DTO + extractFilename 解析 RFC 6266 Content-Disposition。`web/src/stores/reportTemplate.ts` T-06-02b-2 mitigation：模块作用域 `let snapshot` + beginMutation 深拷贝 templates 数组 → API → reload from server → commit；catch 分支 rollback 恢复。`web/src/stores/reportInstance.ts` 单实例 + 缓存 previewHtml 用同款 snapshot 模式（beginPreviewMutation/rollbackPreview/commitPreview），loadPreview 失败回滚到上次成功 HTML（避免 UI 陈旧预览）；generate 链式触发 loadPreview 避免 iframe 空白闪烁。3 views 覆写 06-01b 占位（路由路径不变，router/index.ts 无需改）：ReportTemplateListView admin CRUD list（el-table 非 v2，code/name/type/format/version/enabled/actions 列 + include-disabled toggle + 软删 ElMessageBox.confirm + v-perm 'report:write'）/ ReportTemplateFormView（form 镜像 MaterialFormView + TemplateEditor v-model + 64KB 客户端预校验 T-06-02-4）/ ReportGenerateView one-page flow（template picker + batch picker via listBatches + ReportPreviewPane + ReportExportButtons + triggerBrowserDownload URL.createObjectURL+anchor.click+setTimeout revoke）。3 leaf components：TemplateEditor textarea+click-to-insert 11 占位符（CompanyLetterhead/ProductCode/ProductName/BatchCode/BatchStage/range InspectionItems/Conclusion/Sign.Tester/Reviewer/Approver/GeneratedAt）+ var(--font-mono)；ReportPreviewPane `<iframe :srcdoc sandbox="allow-same-origin">` **排除 allow-scripts**（T-06-02b-1 mitigation 核心，即便 admin 模板含 `<script>` 浏览器拒执行）+ allow-same-origin 让样式资源正常加载；ReportExportButtons el-button-group PDF+Excel + emit export-pdf/export-excel + defineExpose triggerDownload/showExportError + REPORT_CODES 错误码映射。Blob 下载用 http 实例（非 bare axios，/reports/:id/{pdf,excel} 是 JWT+RequirePerm guarded，Bearer interceptor 必须触发；与 Phase 4 fetchBlob 的 bare axios 模式分流）。零新 npm 依赖（CLAUDE.md 硬约束保住，package.json 0 变更）。vue-tsc 0 err + npm run build PASS（ReportTemplateFormView 6.34KB / ReportGenerateView 6.88KB chunks）+ layering PASS + 06-02a backend 7 plan-named tests 全 PASS（无回归）。4 偏差（全部是 plan 范围内的决策非 bug：el-table 非 v2 对齐 admin CRUD 惯例 / iframe sandbox="allow-same-origin" 非 "" 让 CSS 加载但 allow-scripts 仍缺失 / generate 链式 loadPreview 避免 iframe 闪烁 / blob 下载用 http 实例触发 Bearer interceptor）。RPT-01..05 端到端可演示（admin 建模板 → user 选模板+批次 → 服务端 text/template HTML 预览 iframe sandbox 防 XSS → PDF/Excel blob 导出）。

**Phase 7 07-04 status**: 工程化收口切片（Wave 4 已交付 01fcc94 Makefile D-09/D-10 + f2cdd40 check_no_net_http.sh + 1500902 README D-11）。Makefile build 靶改 release pipeline（web-build → 嵌入 → CGO_ENABLED=0 linux/amd64）+ 新增 build-dev（本地秒级 go build）+ run→build-dev（规避开发期等 npm）+ cross-build-linux 前置 web-build（依赖图去重避免重复 npm ci）+ 新增 check-no-net-http 靶（调 scripts/check_no_net_http.sh）+ 新增 verify 靶（串跑 test + layering + check-no-net-http + cross-build-linux，SLOW phase-gate 5-10 min）；help 靶更新 3 新行 + build/cross-build-linux/run 描述同步；verify-foundation 保留向后兼容（Phase 1 烟雾）。scripts/check_no_net_http.sh 镜像 check_layering.sh 结构（set -euo pipefail + cd repo-root + go list -deps ./internal/service/... + anchored grep ^net/http$ + 退出码 0/1）；与 check_layering.sh 互补构成 CI 双门禁（前者拦 gin，本脚本单独拦 net/http，即便一个被改宽另一个独立生效）；注入测试灵敏度验证 PASS（临时 import "net/http" → VIOLATION exit 1 → 移除后 OK exit 0）。README D-11 append-only 扩写 6 章节（mermaid 架构图 + 9 已锁决策叙事 H3 段 + 一键启动 in-place 更新为 release pipeline + 快速启动路径 + 部署 + 演示三走 + Phase 6 状态明示 verbatim 引用 CONTEXT.md）；既有 Phase 1 文档保留在前；acceptance 6 H2 sections 各 ==1（## 一键启动 in-place 更新 + ## 快速启动路径 改名规避冲突）+ 9 决策关键词 ==9 + mermaid ==1。零新依赖（仅 Makefile + 脚本 + README 三件）。全量 make verify green-pass 延后（parallel Phase 6 会话 report 包状态波动；07-04 产物已隔离验证：fast tier check_no_net_http + check_layering + go test ./... 全绿 + mingw32-make -n dry-run 依赖图正确 + 注入测试灵敏度 PASS）；2 偏差（Rule-1 plan acceptance grep "grep -E '^\^net/http\$'" escaping 错误无法匹配 → 用注入测试功能等价验证 / Rule-1 plan §3 append ## 一键启动 与 acceptance grep ==1 冲突 → 新章节改名 ## 快速启动路径）。ENG-01（net/http 守卫）+ ENG-03（make build 一键）+ ENG-04（README）三 Req 收口。Phase 7 (Dashboard) CLOSED。

**Phase 6 06-02a status**: 报告后端垂直切片（Wave 2 slice A 已交付 c3ba69e 脚手架 + 293cb86 RED + d96c340 GREEN，3 commits / ~27min / 15 files）。TDD 严格 RED→GREEN：7 plan-named service tests RED first（fail with sentinel errors），GREEN 实装全 PASS。SHA-256 模板版本链（D-08：UpdateTemplate 改 content → soft-disable old enabled=false + 新建 Version=old+1 ParentID=&old.ID；不改 content → 原地更新）+ server-side text/template HTML preview（Q4 approved，auto-escape bound data T-06-02-1 XSS）+ go-pdf/fpdf.AddUTF8FontFromBytes PDF 渲染（10.5MB Noto Sans SC TTF vendored via //go:embed，sync.Once 进程级缓存，同 TTF 注册 ""+"B" style synthetic bold 节省 10MB）+ xuri/excelize/v2 Excel 渲染（sheet 重命名 "Report"，所有 cell 显式 Noto Sans SC 字体）+ 9 sentinels 10021-10029（D-27 append-only at end）+ ReportServiceAdapter 满足 06-01a jobs.ReportGenerator 接口（duck typing + var _ 编译期断言）+ dispatcher.SetReportGenerator 在 main.go wiring（T-06-02-6 mitigation: ONCE at startup）+ 9 handler 方法覆写 06-01b 501 stubs（保留 HandleGetReportPreview 路由名）+ RenderInstanceHTML/PDF/Excel ForHandler exported wrappers 用 synthetic system actor 绕过 service RBAC（router 中间件已 enforce）。2 新依赖（go-pdf/fpdf v0.9.0 + xuri/excelize/v2 v2.8.1，均纯 Go，CGO_ENABLED=0 cross-compile PASS）+ 8 偏差（Rule-1 fpdf 版本号 v0.9.0 非 v1.4.x / Rule-1 excelize 模块路径 xuri 非 qax-os / Rule-1 excelize v2.8.1 非 v2.10.x 保 go 1.24 / Rule-3 字体下载走 @expo-google-fonts npm tarball 因 GitHub 沙箱劫持 / Rule-1 v2.8.1 SetActiveSheet/GetSheetIndex 签名差异 / Rule-1 fpdf "B" style 需独立注册 / Rule-1 GeneratedByID=0 FK 失败 / Rule-1 test batch 过滤从 completed 改 any）。layering + cross-compile 绿。RPT-01..05 backend-ready：等 06-02b 前端落地后端到端可演示。

**Phase 7 07-03 status**: 仪表盘前端切片（Wave 3 已交付 f0c8b47 json tags fix + 75fe356 types/api/store + c567f64 6 组件 + 0b7fd1a AnalyticsView+4 append-only mods）。10 新前端文件（types/analytics.ts 8 DTO+ANALYTICS_CODES / api/analytics.ts 5 typed wrapper+filterToParams / stores/analytics.ts setup store+watch(filter,deep)+Promise.allSettled / AnalyticsFilterBar listProducts+listBatches 真实数据+batch-on-product 级联+5 档时间 / ParetoChart bar+line 双轴+80% markLine+cum_fill_eighty copper 高亮+click 下钻 from=analytics D-04 / TrendChart line ansi-amber-600 / FiveMOneEChart pie 6 色 ANSI PALETTE+中文标签 / StageChart bar 2 桶 ansi-blue-700 / LibrarySearch el-input+el-table+severity el-tag+el-empty / AnalyticsView 2×2 CSS grid+1280px 响应式断点）+ 1 backend Rule-1 修正（service.go 5 struct 补 json tags，对齐 snake_case 走线契约）+ 4 append-only 修改（router /analytics route meta.perm=analytics:read / LayoutView 质量分析 nav icon DataAnalysis / NcrListView D-04 el-alert 来源横幅+[← 返回仪表盘]按钮 / _echarts-theme BarChart+LineChart+PieChart 进 use 数组保留 GraphChart）；4 ECharts 统一 registerParchmentTheme+onMounted init+watch deep setOption+onBeforeUnmount dispose 生命周期（PITFALLS §6）；零新 npm 依赖（package.json 0 变更，复用 Phase 4 echarts 5.6 tree-shake）；vue-tsc 0 err + npm run build PASS（AnalyticsView chunk 11.5KB）；3 偏差（Rule-1 analytics struct 缺 json tags 致 PascalCase 走线 / Rule-1 ANALYTICS_CODES 10070/10071 stale 引用 → 10075/10076 / Rule-1 注释「非占位」触发 grep 误判）。ANLY-01..05 全闭环：admin 登录 → /analytics 看到 4 图 + 全局筛选 + 检索栏 → 点帕累托柱下钻 /ncrs?defect=&from=analytics → 顶部横幅 → 返回仪表盘。Phase 7 主线（ANLY）交付完毕；剩 07-04（ENG 工程化收口：make build release + README + make verify）。

**Phase 6 06-01b status**: 调度 HTTP wiring + 前端 admin UI 切片（Wave 1 slice B 已交付 67d7459 backend + 74a7282 frontend）。Task1 backend 25-endpoint 骨架（schedule handler 5 endpoint 实装 sentinel 10070-10074 mapping + report/import/sync 20 个 501 stub handler 待 06-02a/06-03a/06-03b 覆写 + 6 route groups 全 JWT+RequirePerm 守卫 + API struct +7 fields + NewAPI 18 参 D-27 append + main.go buildSystemActor + dispatcher.Start + service/{report,import,sync}/stub.go 类型 home）+ 6 RBAC perm + seed perm 43/rp 88；Task2 Q5 cadence 0 9 * * * user-approved（无 code change）；Task3 前端 schedule admin UI（api 5 wrapper + SCHEDULE_CODES 集中 / Pinia setup store 无 snapshot W1 异常 / CronExpressionLabel 纯 formatter 0 9 * * *→每天 09:00 / ScheduleLogDrawer el-drawer+ANSI tag / ScheduleJobListView el-table+switch+trigger+drawer）+ Phase 6 nav/router skeleton（7 routes + 4 nav + 6 placeholder views）；vue-tsc 0 err + build PASS + layering PASS；4 偏差（Rule-3 6 placeholder views 解 npm build 阻塞 / Rule-3 el-table 非 v2 / Rule-1 dual script computed / Rule-1 @close）。SCHED-01..04 demonstrable end-to-end。Integration-ready for 06-02a（ReportGenerator concrete impl + report handler 覆写）+ 06-02b/06-03a/06-03b（前端填实）。

**Phase 6 06-01a status**: 调度引擎后端切片（Wave 1 slice A 已交付 a318df1 实现 + f39d9c4 测试）。robfig/cron @every 1m dispatcher + bounded worker pool (cap 4) + atomic next_run_at claim（T-06-01a/b mitigations）+ panic-safe handler invocation + 3 built-in handlers（attachment_gc / overdue_task_reminder / auto_report_completed_batch）+ ReportGenerator 接口（D-T-DI，06-02a 通过 SetReportGenerator 注入）+ 5 SCHED sentinels 10070-10074 + 2 RBAC perms（PermScheduleRead 全员 / PermScheduleWrite admin）+ 3 schedule_jobs 种子；28 测试 PASS（5 plan-named + 23 边界）+ layering + cross-compile 绿；5 偏差（result.go 类型 home / dispatcher 内部装 attSvc / seed_test 计数更新 / invokeForManual 双调 bug 修复 / NoReportImport 用 reflect 而非 source-scan）。Backend slice integration-ready for 06-01b。

**Phase 5 verdict**: PASS — 4/4 Success Criteria verified; 14/14 NCR REQ covered. 质量闭环脊柱端到端可演示：admin 登录 → NG 检验项 → 一键创建 NCR → D1-D8 逐步推进 → 处置会签 → D8 沉淀问题库。

**Phase 5 05-03 status**: D1-D8 表单集 + 集成（Wave 3 已交付 49f4d46 D1-D5 + NcrStepper + NcrCauseDialog / b0368c5 D6-D8 + ApproveDialog + NcrStatusMachine + _dstep-helpers node --test 15 cases / bbbd156 NcrDetailView 动态加载 + NCR 附件复用 Phase 4）。8 DStepForm 子组件 + NcrStepper 垂直 stepper + NcrCauseDialog 三级下钻 + ApproveDialog 6 disposition 选 1 + NcrStatusMachine 6 态条 + audit log；NcrDetailView `<component :is="formMap[currentDStep]">` 动态加载 + 附件 Tab（AttachmentUploader biz_type=ncr + ncrApi.listAttachments Fix 3.1 + AttachmentPreviewer 4 路预览复用 Phase 4）；_dstep-helpers.ts 纯函数（serializePrevent/parsePrevent/validatePreventRow/filterTestRecords/validateIcaScope/checkD3ThreeSegments）+ node --test 15 cases PASS；vue-tsc 0 err；npm run build PASS；0 新依赖；3 偏差（D7 JSON markers 在 helpers 非 form / AttachmentPreviewer :visible 非 v-model / watch 显式 getter）。

**Phase 5 05-01 status**: NCR service layer（11 sentinels 10054..10064, 6 RBAC perms admin 35 / tester 26 / viewer 12 = 73 role-perm rows）+ 6-status state machine + 8 D-step required-field guards + 50-node fishbone cap + 5Why tree levels + delete-with-children refusal + single-sign pending-disposition + ICA three-segment + idempotent problem library sink + 25 HTTP endpoints；30+ 测试 PASS；CGO_ENABLED=0 cross-compile 41 MB binary；3 处 schema 增量（ncr_ica_scopes 新表 + verification_record_id/signed_by_id/signed_at ALTER）；6 偏差（sentinel 起始码 10054、audit 唯一索引、NCR seed 批次 PRJ001-INSP-01、close+sink 双事务、cascade delete NCR 子树）

**Phase 5 05-02 status**: 前端壳 + 鱼骨 SVG（Wave 2 已交付 dddb0a8 API/store/SVG + ab7d8bc views/router/nav + f37c72c SUMMARY.md）。24 endpoint typed wrappers（含 Fix 3.1 listAttachments）+ parseHandoffFromQuery 纯函数（Fix 2.2 0 Phase-3 依赖）+ listDefectCategories（Fix 3.3）+ Pinia useNcrStore（snapshot begin/commit/rollback + lockstep helper）+ FishboneDiagram.vue 手写 SVG（60° 几何 + 24px hit-area + 根因高亮 + 折叠 + PNG 导出）+ 3 路由 + NcrListView/NcrNewView/NcrDetailView + LayoutView nav；10 Node --test cases（6 layout + 4 handoff）全 PASS；vue-tsc 0 err；0 新增依赖（CLAUDE.md 硬约束）；5 偏差（TS2322/2339 修复、URL key 别名 record→record_id、test 断言修正、numAliases 重构、deepEqual 空对象语义）

**Quota abort ledger — Phase 03 03-02** (legacy, superseded):

**Quota abort ledger — Phase 03 03-02:**

- Last action of executor before 429: writing production code under `internal/service/testrecord/` after committing RED tests `b31bd8f test(03-02): add failing tests for TestRecord service`
- On disk (uncommitted, must NOT be lost): 11 files in `internal/service/testrecord/` — `errors.go`, `service.go`, `judge.go`, `aggregate.go`, `submit.go`, `update.go`, `list.go`, `ncr_handoff.go`, plus 6 `*_test.go`
- `go build ./...` exits 0 — partial implementation is syntactically sound
- No SUMMARY.md written; 03-02 plan tasks: 1/3 complete (RED tests committed); 2/3 partial impl on disk; 3/3 endpoints/DI not started
- User chose: wait for plan top-up → re-dispatch 03-02; new agent reads b31bd8f + existing on-disk files, finishes Task 2 (impl) and Task 3 (endpoints/DI), writes SUMMARY.md
- Pre-existing dirty tree preserved (NOT touched by executor): `.planning/config.json`, `web/dist/index.html`, `.claude/worktrees/agent-*` (deleted entries), untracked `server` binary (41 MB; not in `.gitignore` — pre-existing hazard), `.planning/phases/04-*/*`, `.planning/phases/05-*/*`

- **Phase 4**: 04-01 ✓ DONE → 04-02 ✓ DONE → 04-03 ✓ DONE. 全 15 REQ 闭环（ATT-01..07 + MAT-01..08）。可触发 /gsd:complete-milestone 合并主线（web/dist rebuild + DB rename + seed 合并）
- **Phase 4 04-03 status**: 附件后端（Upload UUID stored_path + 20MiB/MIME 白名单 + state=temp / ConfirmBatchTx ownership 硬条件 / RunGC WHERE 硬编码 state=temp 永不删 confirmed / 6 端点 + /uploads JWT 守卫）+ Material 前端全集（ElTableV2 全列 width:number + DslInput + vuedraggable 列拖拽调序 MAT-02 + 4 Tab 详情含 ECharts 力导向图 50 节点兜底 + 表单 confirm 失败回滚）+ Attachment 4 路预览（image/PDF/xlsx/兜底）+ 串行上传队列；13 新测试全 PASS（service 9 + handler 3 + migrate 1）；vue-tsc 0 err；layering + cross-compile（41 MB）绿；4 偏差（ConfirmBatch WHERE biz_type 修正 / 具体路由 /materials/:id/attachments / NewAPI 6→7+NewRouter 3→4 / token 变量名对齐）
- **Phase 4 04-01 status**: DSL 引擎（~700 行 lexer/parser/compile）+ Material service ListWithDSL + ColumnScheme user-scoped + 9 RBAC perm + 30 物料 LTB 种子 + 8 handler 端点 + 5 npm 依赖（echarts/vue-pdf-embed/pdfjs-dist/xlsx/vuedraggable）+ vendored pdf worker；后端垂直切片全 PASS（25 新测试 + 活 curl 烟测）；T-04-SC 包合法性 checkpoint 经用户 approved
- **Phase 4 04-02 status**: supplier（single-primary tx 互斥）+ alt（BFS 环检测 from-dst 拒收 A→B→A + D-08 upstream 反向）+ graph（服务端 BFS 聚合 {nodes,edges} + 50 节点硬上限 ErrGraphTooLarge）三 service + 6 handler 端点（suppliers GET/PUT + alts GET/POST + DELETE /alts/:id + graph GET）+ handler 级 RBAC 矩阵单测；18 新测试全 PASS（service 14 + handler 4）；layering + cross-compile（~39 MB）绿；MAT-06/07/08 backend-ready（前端 Tab + ECharts 在 04-03）
- **Phase**: 2 (Board) — **CLOSED** ✓✓✓ — 02-01 backend + 02-02 frontend core + 02-03 UI-SPEC visual all done (Wave 1→2→3 sequential honored; 02-03 replaced the scoped CSS 02-02 established)
- **Progress bar**: [████░░░░░░] 38% (Phase 1 + Phase 2 Board + Phase 4 Materials closed; 3/8 phases + 9/9 plans complete)

---

## Performance Metrics

| Metric | Target | Current |
|--------|--------|---------|
| Phases complete | 7 | 3 (Phase 1 + Phase 2 Board + Phase 4 Materials closed) |
| Requirements covered | 86/86 | 86 (in roadmap; Phase 4 ATT-01..07 + MAT-01..08 all complete) |
| Core loop demoable | end-to-end | board leg closed + material leg end-to-end (DSL list + 4-tab detail + relations graph + attachment upload/preview); main loop still pending Phase 3+ (inspection/NCR/report) |
| Cross-compile | CGO_ENABLED=0 linux/amd64 OK | OK (Phase 1 + Phase 2 + Phase 4 04-01/04-02/04-03 verified, 41 MB) |
| Service-layer unit tests | OK/NG, blocked, reorder, RBAC, DSL | OK (board 31 + material 31 + attachment 9 + columnscheme 4 + dsl 6 tests PASS) |
| Visual spec compliance | 12-pt UI-SPEC ANSI tokens | 7 auto-PASS + 4 visual pending human smoke + 1 partial deferred (COLOR_PRESETS) |
| Phase 03 P01 | 25m | 3 tasks | 16 files | DONE |
| Phase 03 P02 | quota-aborted | partial 2/3 | uncommitted 11 files | resume after plan top-up; b31bd8f RED landed |
| Phase 03 P02 | ~40min | 3 tasks | 17 files |
| Phase 05 P03 | 354 | 3 tasks | 16 files |
| Phase 03 P03-03 | ~22 min | 3 tasks | 9 files |
| Phase 07 P01 | 18m | 3 tasks | 13 files |
| Phase 07 P02 | 10m | 3 tasks | 11 files |
| Phase 07 P03 | 6m | 3 tasks | 15 files |
| Phase 07 P04 | 22m | 3 tasks | 3 files |
| Phase 06 P02b | 6min | 2 tasks | 9 files |

### Plan execution log

| Phase/Plan | Duration | Tasks | Files | Notes |
|------------|----------|-------|-------|-------|
| 02-01 | 18 min | 3 | 20 | Board backend slice: 11 endpoint + 6 perm + D-13/16/18 + 删列事务 + 空列快速路径 |
| 02-02 | 12 min | 3 | 9 | Board frontend core: Pinia store (snapshot/opCounter) + 双层 vuedraggable + 4 dialog + BatchDetailView 3 tabs; vue-tsc 0 err + build PASS; 4 Rule-1 auto-fix (reorder {items} wrap, Task wire-format types, begin/commit move pattern, onTaskDrop DOM targetCol) |
| 02-03 | 24 min | 3 | 16 | Board UI-SPEC visual polish: _tokens.css (18 ANSI + 4 shape + 3 font stack + 5 KPI seg) + base.css + 5 vendored woff2 (IBM Plex Sans/Mono + Noto SC) + 2 @font-face CSS + BoardView + 4 dialog ANSI migration (blocked hatched / WIP pulse / KPI 5-seg gradient); 2 plan defects (woff2 path bug + 4-vs-5 @font-face inconsistency) + 1 Rule-2 (.gitattributes binary marking); vue-tsc 0 / build PASS; 12-pt UI-SPEC acceptance 7 auto-PASS + 4 visual pending human + 1 partial deferred |
| 04-01 | ~45 min | 3 | 28 | Material baseline: 自研 DSL 引擎（lexer/parser/compile 布尔树）+ Material service ListWithDSL + ColumnScheme user-scoped + 9 RBAC perm + 30 物料 LTB 种子 + 8 handler 端点 + 5 npm 依赖 + vendored pdf worker; 25 新测试 + 活 curl 烟测全 PASS; T-04-SC checkpoint approved; 4 偏差（AST Root 布尔树 / seed 计数 / DSL 测试用真实列 / NewAPI 4→6 参）|
| 04-02 | ~15 min | 2 | 11 | Material relations: supplier（single-primary tx 互斥）+ alt（BFS 环检测 from-dst 拒收 A→B→A + D-08 upstream）+ graph（服务端 BFS 聚合 + 50 节点硬上限 ErrGraphTooLarge）+ 6 handler 端点 + handler RBAC 矩阵; 18 新测试全 PASS（service 14 + handler 4）; 3 偏差（RED stub 非哨兵 / ownership 测试断 403 / 测试命名）; MAT-06/07/08 backend-ready|
| 04-03 | ~31 min | 4 | 51 | Attachment + frontend全集 + 集成: 附件后端（Upload UUID+20MiB/MIME / ConfirmBatchTx ownership / RunGC WHERE state=temp 硬编码 / 6 端点 + /uploads JWT T-INFODISC）+ schema delta D-12（state+temp_until）+ Material 前端（ElTableV2 width:number D-19 + DslInput + vuedraggable 列拖拽 MAT-02 + 4 Tab 含 ECharts 50 节点兜底 + 表单 confirm 失败回滚）+ Attachment 4 路预览 + 串行队列; 13 新测试全 PASS; vue-tsc 0 err; layering+cross-build 41MB; 4 偏差（ConfirmBatch WHERE biz_type 修正 / 具体路由 /materials/:id/attachments / NewAPI 6→7+NewRouter 3→4 / token 变量名对齐）; ATT-01..07+MAT-06/07/08 全闭环|
| 05-01 | ~80 min | 3 | 35 | NCR backend vertical slice: 3 schema 增量（ncr_ica_scopes 新表 + verification_record_id/signed_by_id/signed_at ALTER）+ 11 sentinels 10054..10064 + 6 RBAC perms admin 35/tester 26/viewer 12 + 6-status state machine 字典序流转 + 8 D-step required-field guards + 50-node fishbone cap + 5Why 三级 + delete-with-children refusal + 单签 pending-disposition + ICA 三段 + idempotent problem library sink + 25 HTTP endpoints; 30+ 新测试 PASS; vue-tsc 0 err; layering+cross-compile 41 MB; 6 偏差（sentinel 起始码 10054 / audit 唯一索引 / NCR seed 批次 PRJ001-INSP-01 / close+sink 双事务 / cascade delete NCR 子树 / D1 leader 角色名）|
| 05-02 | ~28 min | 2 | 12 | NCR frontend shell + Fishbone SVG: 24 endpoint typed wrappers（含 Fix 3.1 listAttachments）+ parseHandoffFromQuery 纯函数（Fix 2.2 0 Phase-3 依赖）+ listDefectCategories（Fix 3.3）+ Pinia useNcrStore（snapshot begin/commit/rollback + lockstep helper）+ FishboneDiagram.vue 手写 SVG（60° 几何 + 24px hit-area + 根因高亮 + 折叠 + PNG 导出）+ 3 路由 + NcrListView/NcrNewView/NcrDetailView + LayoutView nav; 10 Node --test cases（6 layout + 4 handoff）全 PASS; vue-tsc 0 err; 0 新增依赖; 5 偏差（TS2322/2339 修复 / URL key 别名 / test 断言修正 / numAliases 重构 / deepEqual 空对象语义）|
| 03-04 | ~12 min | 3 | 13 | Phase 3 inspection IA closure: ProductDetailView 4-tab dossier（基本信息/检验项/供应商/替代料 锁定顺序）+ TestRecordListView（批次检验记录 newest-first + task-picker 新建流程复用 getBoard）+ BatchDetailView 检验 tab 实装 + DictTestCategoryView（树形 parent-first 16px 缩进 + 启用/禁用 ANSI badge + admin CRUD）+ TestParamEditorDialog + DictTestCategoryEditDialog + useTestParamStore（D-19 独立）+ testparam/dict API 全 CRUD + 3 append 路由 + LayoutView nav + _tokens.css Phase 3 EP overrides; vue-tsc 0 err; build PASS; 0 新依赖; 3 偏差（Rule-3 dict DTO 增 id+parent_code / Globe→Connection icon / el-table row any cast）+ 1 scope-omission（TestParam category 列缺失，dialog 暂不渲染）|
| 06-01a | ~10 min | 2 | 15 | Phase 6 scheduler backend slice: robfig/cron @every 1m dispatcher + bounded worker pool (cap 4) + atomic next_run_at claim（T-06-01a/b）+ panic-safe safeInvoke + 3 built-in handlers（attachment_gc wraps RunGC / overdue_task_reminder JOIN board_columns 7d staleness / auto_report_completed_batch 通过 ReportGenerator 接口委托 06-02a）+ ReportGenerator late binding via SetReportGenerator + 5 SCHED sentinels 10070-10074 + 2 RBAC perms（tester+viewer:read / admin:write）+ 3 schedule_jobs 种子（next_run_at 在 seed 时按 cron 解析推进）; 28 测试 PASS（5 plan-named + 23 边界 / panic-safe / ValidateCronSpec 9 cases / BuildSystemActor）+ layering 绿 + CGO_ENABLED=0 linux/amd64 cross-compile 绿；5 偏差（Rule-3 jobs/result.go 类型 home / Rule-3 dispatcher 内部装 attSvc 空 UploadDir GC-only 安全 / Rule-3 seed_test hardcoded 计数更新 35→37 / Rule-1 invokeForManual 双调 bug 修复 / Rule-2 NoReportImport 用 reflect 替代 source-scan）|
| 06-01b | ~15 min | 3 | 28 | Phase 6 scheduler wiring + frontend UI: Task1 backend 25-endpoint 骨架（6 route groups report/import/sync 全 501 stub + schedule handler 5 endpoint 实装 sentinel mapping 10070-10074 + API struct +7 fields + NewAPI 18 参 + main.go system actor + dispatcher.Start + service/{report,import,sync}/stub.go 类型 home）+ 6 RBAC perm（report 3+import 1+sync 2）+ seed perm count 37→43/rp 77→88; Task2 Q5 cadence 0 9 * * * user-approved（无 code change）; Task3 schedule admin UI（api 5 wrapper+SCHEDULE_CODES / Pinia setup store 无 snapshot W1 异常 / CronExpressionLabel 纯 formatter / ScheduleLogDrawer / ScheduleJobListView el-table+switch+trigger+drawer）+ Phase 6 nav/router skeleton（7 routes + 4 nav + 6 placeholder views 由 06-02a/06-02b/06-03a/06-03b 填实）; vue-tsc 0 err + build PASS + layering PASS; 4 偏差（Rule-3 6 placeholder views 解 npm build 阻塞 / Rule-3 el-table 非 v2 <20 行惯例对齐 / Rule-1 dual script block computed import / Rule-1 移除不存在的 @close 事件）|
| 07-01 | ~18 min | 3 | 13 | Phase 7 analytics backend service slice: Service struct + NewService + AnalyticsFilter{ProductID,BatchID,Since} + BuildFilter + ParseTimeRange(7d/30d/90d/1y/all) + applyNcrScope + AllCauseCategories 6 类 + 5 DTO（Pareto/Trend/Cause/Stage/Library）+ 2 本地 perm 常量（PermAnalyticsRead/PermLibraryRead，Plan 02 落 model）；5 聚合方法（ParetoByDefect Go-side cum% 严格>80 / FiveMOneEDistribution always-6 is_root=true / StageDistribution always-2 is_terminal / NGTrend 双子查询+Go merge by date / SearchLibrary 三列 OR LIKE ? 全参数化 Limit 50）+ 17 测试 PASS（Pareto 4 + 5M1E 3 + Stage 2 + Trend 3 + Library 5）+ layering 绿 + CGO_ENABLED=0 linux/amd64 cross-compile 绿；3 偏差（Rule-1 错误码顺延 10070/10071→10075/10076 因 06-01a 已占 10070-10074 / Rule-1 applyNcrScope 不适用 stage.trend 主表非 ncrs，各自内联 scope helper / Rule-2 Trend Since 走 tested_at 而非 created_at 对齐业务语义）|
| 06-02a | ~27 min | 2 | 15 | Phase 6 报告后端垂直切片: SHA-256 模板版本链（D-08，UpdateTemplate 改 content → soft-disable old + Create new Version=old+1 ParentID=&old.ID；不改 content → 原地更新）+ server-side text/template HTML preview（Q4 approved，auto-escape bound data T-06-02-1 XSS）+ go-pdf/fpdf.AddUTF8FontFromBytes PDF 渲染（10.5MB Noto Sans SC TTF vendored via //go:embed + sync.Once 进程级缓存 + 同 TTF 注册 ""+"B" style synthetic bold 节省 10MB）+ xuri/excelize/v2 Excel 渲染（sheet "Report" + 显式 Noto Sans SC 字体所有 cell + bold gray header + merged conclusion + signature row）+ 9 sentinels 10021-10029（D-27 append-only at end）+ ReportServiceAdapter 满足 06-01a jobs.ReportGenerator 接口（duck typing + var _ 编译期断言）+ dispatcher.SetReportGenerator 在 main.go wiring（T-06-02-6 ONCE at startup）+ 9 handler 方法覆写 06-01b 501 stubs（保留 HandleGetReportPreview 路由名）+ RenderInstanceHTML/PDF/Excel ForHandler exported wrappers；2 新依赖（go-pdf/fpdf v0.9.0 + xuri/excelize/v2 v2.8.1，均纯 Go，CGO_ENABLED=0 cross-compile PASS）；7 plan-named tests RED→GREEN PASS（TestUpdateTemplate_VersionChain / TestRenderHTML / TestRenderPDF_ContainsChinese / TestRenderExcel_OpensInExcel / TestRenderTemplate_AllSections / TestGenerateForBatch / TestReportGeneratorImpl）+ layering + cross-compile 绿；8 偏差（Rule-1 fpdf 版本号 v0.9.0 非 v1.4.x jung-kurt/gofpdf→go-pdf/fpdf 重命名 / Rule-1 excelize 模块路径 xuri 非 qax-os / Rule-1 excelize v2.8.1 非 v2.10.x 保 go 1.24 / Rule-3 字体下载走 @expo-google-fonts npm tarball 因 GitHub 沙箱劫持 / Rule-1 v2.8.1 SetActiveSheet/GetSheetIndex 签名差异 / Rule-1 fpdf "B" style 需独立注册 / Rule-1 GeneratedByID=0 FK 失败 / Rule-1 test batch 过滤从 completed 改 any）；RPT-01..05 backend-ready|
| 07-02 | ~10 min | 3 | 11 | Phase 7 analytics HTTP 边界 + RBAC + main 装配 + NCR#3 seed: 6 GET handler（Pareto/Trend/FiveMOneE/Stage/SearchLibrary）+ writeAnalyticsError（ErrAnalyticsEmpty→10075/ErrLibrarySearchFailed→10076）+ parseUintPtr（T-07-10）+ 6 路由 append（/analytics 4 + /library/search 1，全挂 JWT+RequirePerm 双端守卫）+ 2 RBAC perm（PermAnalyticsRead+PermLibraryRead 全员 read-only，三角色矩阵 43→45 perm / 88→94 rp）+ main.go append-only analyticsSvc 装配 + NewAPI 18→19 参（D-27 末尾）+ NCR#3 closed seed（welding-defect/critical/closed/rework + HasCauses 6 类 is_root=true）+ seedProblemLibraryForNcr3 幂等 helper（D-13，problem_library 启动即非空）+ seedNcrsInto Disposition wiring 修正（Rule-2：字段被忽略）；5 偏差（Rule-3 三 test NewAPI 签名同步 / Rule-3 seed_test 计数 135→143 / Rule-3 analytics NoPerm helper 修正 viewerActor 显式剥离 analytics perm / Rule-2 Disposition wiring / Rule-2 NCR#3 测试新增）；build+vet+test+layering+cross-compile 全绿 |
| 07-03 | ~6 min | 3 | 15 | Phase 7 analytics 前端切片: 10 新前端文件（types/analytics.ts 8 DTO+ANALYTICS_CODES 10075/10076 / api/analytics.ts 5 typed wrapper+filterToParams / stores/analytics.ts Pinia setup+watch(filter,deep)+Promise.allSettled fault isolation / AnalyticsFilterBar D-01 全维 listProducts+listBatches 真实数据+batch-on-product 级联+5 档时间 / ParetoChart bar+line 双轴+80% markLine+cum_fill_eighty copper 高亮+click 下钻 from=analytics D-04 / TrendChart line / FiveMOneEChart pie 6 色 ANSI PALETTE / StageChart bar / LibrarySearch el-table / AnalyticsView 2×2 CSS grid+1280px 响应式）+ 1 backend Rule-1 fix（service.go 5 struct 补 json tags 对齐 snake_case）+ 4 append-only（router /analytics route / LayoutView 质量分析 nav / NcrListView D-04 来源横幅 / _echarts-theme Bar+Line+Pie 进 use）；4 ECharts 统一 register+init+watch+dispose 生命周期；零新 npm 依赖（package.json 0 变更）；vue-tsc 0 err + npm run build PASS；3 偏差（Rule-1 json tags contract bug / Rule-1 ANALYTICS_CODES stale 10070→10075 / Rule-1 注释「非占位」grep 误判）；ANLY-01..05 全闭环端到端可演示 |
| 07-04 | ~22 min | 3 | 3 | Phase 7 工程化收口（ENG capstone）: Makefile D-09 build 靶改 release pipeline（web-build → 嵌入 → CGO_ENABLED=0 linux/amd64 cross-compile）+ 新增 build-dev（本地秒级 go build 占位 web-dist）+ run→build-dev（规避开发期等 npm）+ cross-build-linux 前置 web-build（依赖图去重）+ check-no-net-http 靶（调 scripts/check_no_net_http.sh）+ verify 靶（串跑 test+layering+check-no-net-http+cross-build-linux，SLOW phase-gate 5-10 min）+ help 同步 + verify-foundation 保留向后兼容；scripts/check_no_net_http.sh 镜像 check_layering.sh 结构（set -euo pipefail + go list -deps + anchored grep ^net/http$ + 退出码 0/1）与 check_layering.sh 互补 CI 双门禁；注入测试灵敏度 PASS（临时 import net/http → VIOLATION exit 1 → 移除 OK exit 0）；README D-11 append 6 章节（mermaid 架构图 + 9 已锁决策叙事 H3 + 一键启动 in-place 更新为 release pipeline + 快速启动路径 + 部署单二进制 + 演示三走 + Phase 6 状态明示 verbatim 引用 CONTEXT.md）；既有 Phase 1 文档保留；acceptance 6 H2 sections 各 ==1（## 一键启动 in-place + ## 快速启动路径 改名）+ 9 决策关键词 ==9 + mermaid ==1；零新依赖（仅 Makefile + 脚本 + README）；2 偏差（Rule-1 plan acceptance grep escaping 错误用注入测试功能等价 / Rule-1 plan §3 append ## 一键启动 与 grep ==1 冲突改名 ## 快速启动路径）；ENG-01+ENG-03+ENG-04 三 Req 收口；全量 make verify green-pass 延后（parallel 06-02b report 状态波动，07-04 产物已隔离验证 fast tier + dry-run + 注入测试全绿）|
| 06-02b | ~6 min | 2 | 9 | Phase 6 报告前端切片: typed API client + 2 Pinia setup stores 用 snapshot beginMutation/commit/rollback 模式 + 3 views 覆写 06-01b 占位 + 3 leaf components。`web/src/api/report.ts` 9 typed wrappers 全覆盖 06-02a 9 endpoint（5 模板 CRUD + generate + preview + pdf + excel blob）+ REPORT_CODES 常量块 10021-10029 + 别名 Conflict=10005/Validation=10003 + ReportType/ReportFormat/ReportTemplate/ReportInstance snake_case 类型对齐 backend DTO + extractFilename 解析 RFC 6266 Content-Disposition；`web/src/stores/reportTemplate.ts` T-06-02b-2 mitigation：模块作用域 `let snapshot` + beginMutation 深拷贝 templates 数组 → API → reload from server → commit；catch 分支 rollback 恢复；`web/src/stores/reportInstance.ts` 单实例 + 缓存 previewHtml 用同款 snapshot 模式（beginPreviewMutation/rollbackPreview/commitPreview），loadPreview 失败回滚到上次成功 HTML，generate 链式触发 loadPreview 避免 iframe 空白闪烁；3 views 覆写 06-01b 占位（路由路径不变）：ReportTemplateListView admin CRUD list（el-table 非 v2，code/name/type/format/version/enabled/actions 列 + include-disabled toggle + 软删 ElMessageBox.confirm + v-perm 'report:write'）/ ReportTemplateFormView（form 镜像 MaterialFormView + TemplateEditor v-model + 64KB 客户端预校验 T-06-02-4）/ ReportGenerateView one-page flow（template picker + batch picker via listBatches + ReportPreviewPane + ReportExportButtons + triggerBrowserDownload URL.createObjectURL+anchor.click+setTimeout revoke）；3 leaf components：TemplateEditor textarea+click-to-insert 11 占位符 + var(--font-mono)；ReportPreviewPane `<iframe :srcdoc sandbox="allow-same-origin">` **排除 allow-scripts**（T-06-02b-1 mitigation 核心）+ allow-same-origin 让样式资源加载；ReportExportButtons el-button-group PDF+Excel + emit + defineExpose triggerDownload/showExportError + REPORT_CODES 错误码映射；Blob 下载用 http 实例（非 bare axios，Bearer interceptor 必须触发）；零新 npm 依赖（package.json 0 变更）；vue-tsc 0 err + npm run build PASS（ReportTemplateFormView 6.34KB / ReportGenerateView 6.88KB chunks）+ layering PASS + 06-02a backend 7 plan-named tests 全 PASS 无回归；4 偏差（全部 plan 范围内决策非 bug：el-table 非 v2 / iframe sandbox="allow-same-origin" 非 "" / generate 链式 loadPreview / blob 下载用 http 实例）；RPT-01..05 端到端可演示（admin 建模板 → user 选模板+批次 → 服务端 text/template HTML 预览 iframe sandbox 防 XSS → PDF/Excel blob 导出）|

## Accumulated Context

### Architectural invariants locked at Phase 1 (non-negotiable)

1. Route order: API → Swagger → `/uploads` → `/assets` → NoRoute (guards `/api/*` JSON 404)
2. `//go:embed all:web/dist` + `fs.Sub` for SPA fallback
3. SQLite DSN: `?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL&_txlock=immediate` + `SetMaxOpenConns(8)`
4. `internal/service` MUST NOT import `gin/net/http` (CI grep gate)
5. Flat attachment model: `biz_type + biz_id` + composite index, **not** GORM polymorphic tag
6. Enum reservations: `lifecycle` includes **LTB**; NCR state machine includes **Pending Disposition**

### Decisions (carry-over from PROJECT.md + Phase 2 02-01)

- `glebarez/sqlite` (pure-Go) over `mattn/go-sqlite3` (cgo) — keeps cross-compile
- `is_blocked` as orthogonal dimension (not 4th column state) — avoids state-machine explosion
- `is_terminal` for analytics (not column name) — semantic/UI decoupling
- Whole-column reorder (not linked-list / median) — O(n) wins at expected cardinality
- Optimistic update + rollback (not wait-then-reload) — UX + failure handling
- Fishbone **handwritten SVG** (not ECharts graph) — topology is fixed, coordinate-computable
- Double-ended RBAC (frontend `v-perm` + backend service-layer check) — security posture

**Phase 2 02-01 新增：**

- D-16 业务错误信封：`ErrBlocked` 走 HTTP 200 + envelope.code=10014（非真 4xx），与权限/NotFound 解耦 — 前端 axios 拦截器只读 code 字段
- `DeleteWithMigrate` 快速路径：`taskCount==0 OR migrateToColumnID==0` → 跳过 dst lookup 直接 DELETE（Open Question #4 RESOLVED，避免空列场景误返 404）
- `renumberColumn` 用 contiguous renumber（10/20/30...）而非 10-based gap + 中位数插值 — 简单可测，期望基数 <50 张/列下 O(n) 写穿足够
- Phase 2 新增 6 perm 用合并语义：`column:create+update` → `board:column:write`；`task:create+update` → `board:task:write`（减少 perm 矩阵复杂度）
- Gin 路由 param-name 一致性：同前缀子组必须用同一 param name（既有 `batches/:id/detail` 决定新 routes 也用 `:id`）

**Phase 2 02-02 新增（前端）：**

- vuedraggable `:list`/`v-model` 直接 mutate store 数组（零延迟乐观更新）；store 用 begin/commit 模式在 `@start` 拍 pre-drag snapshot、`@end` 修正字段 + PATCH + 失败回滚（避免数组双移 + opCounter 防串行竞态）
- `onTaskDrop` 用 `evt.to.dataset.columnId` 派生目标列（PITFALLS #7：`@end` 在源列 Sortable 触发，闭包 col.id 是源列）
- 阻塞卡双重防御：SortableJS `:filter="'.card--blocked'"` + `:prevent-on-filter="true"` + 模板 `@mousedown/@touchstart` stop+prevent（PITFALLS #5）
- 业务错误信封由 axios 拦截器统一弹 toast（store catch 不重复弹 ElMessage）
- 02-02 视觉用最小 scoped CSS（grayscale(0.6) opacity(0.85)）；02-03 用 _tokens.css ANSI 颜色 + IBM Plex 替换

**Phase 2 02-03 新增（视觉收敛 + 字体 vendoring）：**

- `_tokens.css` 作为 single source of truth：18 ANSI Z535 安全色 + 2 copper accent + 1 hairline + 4 shape vars + 3 font stack + 5 KPI segment vars；其他 CSS 通过 var() 消费——不动 EP 的 --el-color-* 全局（避免副作用）
- WOFF2 path resolution：co-locate woff2 + @font-face CSS under web/public/fonts/ + same-dir relative URLs（`./IBM*.woff2`）。Plan 原方案的 `url('../assets/fonts/')` 会解析到 `/assets/fonts/`（不存在），字体静默失败
- 字体来源：IBM 官方 `IBM/plex@v6.4.2` complete woff2（不是 fontsource latin subset；后者天然 ~22KB，过不了 plan 的 50KB gate）+ fontsource noto-sans-sc chinese-simplified 子集。SIL OFL，离线 vendored，无 CDN 依赖
- 阻塞卡 4 通道冗余（color + lock icon + "阻塞" text + hatched texture + cursor）超出 UI-SPEC §0.4 ≥3 通道要求——`filter: none` 显式去除 02-02 grayscale
- KPI 5 段渐变（绿→黄→橙→红→深红）通过 `data-ratio="0..4"` 属性选择器切换 1..5 linear-gradient stops——纯 CSS，无 JS class swap
- WCAG 2.5.8：`--touch-target-min: 24px` 应用到 button / .el-button / [role="button"] / drag handle / action icon
- `.gitattributes` 标记 woff2/png/jpg/pdf 等为 binary——防 Windows `core.autocrlf=true` 在 status pass 时把二进制 LF 字节扩展为 CRLF（caught when NotoSansSC-Bold.woff2 grew +1890 bytes）

**Phase 4 04-01 新增（物料主线基座）：**

- DSL AST 用布尔树（CondAnd/CondOr/CondLeaf）保 OR 语义，非 plan 最小的扁平 Clauses + 全 AND（Rule-1 修正：扁平化会让 `or` 静默变 `and`）；Clauses 字段保留作测试自省
- T-DSL 不变量：WhereClause.Column 仅来自 FieldMeta 白名单（非用户原文），Value 全 `?` 参数化；dsl 子包不引 gorm/sql/http，不产 SQL 字符串；`grep 'fmt.Sprintf.*WHERE'` 无命中
- 列方案 user-scoped ownership：`scheme.UserID != actor.UserID` → ErrForbidden，**admin 不豁免**（D-22 + T-ELEV 缓解）；is_default 切换在 tx 内先清后写（Pitfall #12）
- D-01 锁 Material schema 不加列 → package/resistance 等 FieldMeta 字段无 DB 实列，活查询只能用真实列（lifecycle/category/manufacturer）；headline 演示 `lifecycle=ltb → 6 条` 可跑通
- NewAPI 4→6 参（append materialSvc+columnSchemeSvc 在 boardAgg 之后，D-27 append-only）
- D-27 并行安全：共享文件 router/api/main/migrate/rbac/seed 全 append-only；promgr_phase4.db 隔离；web/dist 不 rebuild（留 milestone）；5 npm 依赖 exact-pin + vendored pdf worker，T-04-SC checkpoint approved

**Phase 4 04-02 新增（物料关系后端）：**

- BFS 环检测方向选「**from dst 找 src**」（非 PATTERNS §alt.go 草图 from-src）：加 src→dst 闭合环当且仅当 dst 已能到 src，对 2/3+ 节点环通用正确（草图仅对 2 节点环偶然成立）；detectCycleBeforeAdd 注释固化选型理由
- single-primary 不变量用 `s.DB.Transaction` 单 tx「先清同物料其他 is_primary=false 再置本行 true」原子保证（T-04-SINGLE-PRIMARY）；SQLite WAL 单 writer 天然串行化同物料并发 UPDATE
- 图谱节点硬上限 50 是**每层 BFS 末检查 + 立即返 ErrGraphTooLarge（不 silent drop）**——用户须知道为何空（前端 04-03 el-empty 提示），而非拿空 nodes 误以为无关系
- 业务错误哨兵 append：CodeAltCycle=10032 + CodeGraphTooLarge=10033（D-27：在 CodeDSLInvalid=10030 段后 append，不动既有码）；material 包 re-export 同 04-01 ErrDSLInvalid 模式
- TDD RED stub 用**非哨兵 errNotImplemented**（非 ErrValidation）：避免 sentinel 巧合让断言 ErrValidation 的测试假 GREEN（TestAddAlt_SelfRejected 触发 TDD fail-fast 修正）
- MAT-06/07/08 backend-ready **不标 complete**：前端 3 Tab + ECharts 在 04-03，留给 phase verifier 终判

**Phase 4 04-03 新增（附件子系统 + 物料前端全集）：**

- 附件状态机：upload(state=temp) → ConfirmBatchTx(state=confirmed, 绑定 biz) → RunGC(temp+expired 双删)。WHERE 硬编码 `state='temp'` 永不删 confirmed（T-REP）；admin 不豁免 ownership（T-ELEV，confirm/delete/gc 统一 uploaded_by_id==actor.UserID 硬条件）
- ConfirmBatchTx Rule-1 修正：plan WHERE 含 `biz_type=?`(目标) 但 temp 行 biz_type="" 待绑定 → 匹配零行 ATT-02 不可用。改为 SET biz_type + 保留 ownership 硬条件（真实 T-ELEV 不变量）
- biz 附件列表用具体路由 `/materials/:id/attachments`（Rule-1 修正 plan generic `/:biz_type/:biz_id/attachments`）：URL "materials"(plural) vs stored `BizTypeMaterial="material"`(singular) 不一致 + gin 静态/param 冲突
- `/uploads` 路由组挂 middleware.JWT（T-INFODISC）：stored_path 是 UUID 不可猜（深度防御）+ 前端 fetchBlob（带 Bearer 拉 blob + createObjectURL）绕 `<img src>` 的 401
- 前端串行上传队列（D-17）：el-upload :http-request override → store.addFiles → nextUpload 递归（禁并发，SQLite WAL 单 writer 天然兜底）；axios onUploadProgress 驱动进度条
- 表单 submit 链 PITFALLS §5：建主单 → confirm 附件 → 失败回滚 DELETE 主单（仅 create 模式）；toast「附件关联失败，已撤销物料创建」
- 列拖拽调序在「列配置编辑器」内（vuedraggable 包裹列条目 onEnd→markDirty），非拖 el-table-v2 表头（columns prop 数组顺序决定）；Default 列方案 fallback（Q5：无方案时虚拟全列可见，不写 DB，不白屏）
- 前端用既有 _tokens.css ANSI/copper 变量名（--copper-500/--ansi-*-700），非 plan UI-SPEC 草述的 --brand-copper-text/--steel-*（后者不存在）；与 02-03 视觉语言一致

### Domain terms (must remain correct)

8D · 5M1E · 5Why · WIP · EVT/DVT/PVT/MP · AVL · NRND · **LTB** · EOL · NCR · ICA · PCA · SIP · USL/LSL · Pareto · FMEA · 控制计划 · 让步接收

### Terminology corrections (from research, already in REQUIREMENTS.md)

- `lifecycle` 增 LTB
- NCR 状态机增 Pending Disposition
- D5/D6 保持分立 (PCA ≠ 效果验证)
- D8 经典定义"团队祝贺"；本系统以"结案+沉淀"实现并在 README 说明

### Out of scope (locked)

Docker/K8s · 真实 ERP/MES · MySQL 生产部署 · 移动端 · 多租户 · WebSocket 多人协作 · i18n · 完整 PPAP/APQP · FMEA 编辑器 · 完整 SPC

### Reduction order if behind schedule

1. DATA-04/05 Mock ERP/MES
2. ANLY-06 相似案例推荐
3. MAT-08 关系图谱
4. DATA-01~03 Excel + SSE
5. RPT-04 Excel 导出
6. NCR-10 5Why
7. MAT-04 DSL (降级为多条件筛选)

**绝不削减**: FOUND-*、PROD-*、BOARD-01~08、INSP-*、NCR-01~09、RPT-01~03、ANLY-01

### Open questions for plan-phase

- `vue-pdf-embed` worker/CSP surface — Phase 4/6 spike needed
- SheetJS 0.18.5 vs 0.20.x — pin before Phase 4
- cron `next_run_at` first-execution semantics — Phase 6
- ECharts force-graph CPU ceiling — **已缓解**（04-02 GraphMaxNodes=50 服务端硬上限 + depth≤3 + 一次返 {nodes,edges}，T-DOS mitigated）
- GORM `AutoMigrate` rename behavior with corrected enums — Phase 1 smoke

### Todos

- [x] Execute Phase 1 plans in order: 01-01 → 01-02 → 01-03
- [x] Phase 1 smoke: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` must pass on D1
- [x] Complete human verification checkpoints for embed/SPA/RBAC/Product/Batch UI
- [x] Phase 2 02-01: Board backend slice (11 endpoint + 6 perm + 31 service test + 5 handler test)
- [x] Phase 2 02-02: Frontend Board core (Pinia store + vuedraggable + 4 modal) — vue-tsc 0 err + npm run build PASS; 4 Rule-1 auto-fix
- [x] Phase 2 02-03: UI-SPEC visual polish (ANSI Z535 + IBM Plex + Noto SC + KPI 5-seg + blocked hatched + WIP pulse) — Phase 2 (Board) closed; 7/12 UI-SPEC auto-PASS + 4 visual pending human smoke + 1 partial deferred (COLOR_PRESETS)
- [x] Phase 4 04-01: Material baseline (DSL engine + service + columnScheme + RBAC + 30 seed + 8 endpoint + 5 npm deps) — T-04-SC checkpoint approved; 25 new tests PASS
- [x] Phase 4 04-02: supplier/alt/graph relations (single-primary tx + BFS cycle from-dst + 50-node graph cap + 6 endpoints) — 18 new tests PASS; MAT-06/07/08 backend-ready
- [x] Phase 4 04-03: attachments + frontend UI（附件后端 6 端点 + /uploads JWT + schema delta D-12 + Material 前端全集 ElTableV2 + 4 Tab + ECharts + 4 路预览 + 串行队列）— 13 新测试全 PASS; vue-tsc 0 err; 41MB cross-build; Phase 4 CLOSED

### Blockers

None.

---

## Session Continuity

- **Last action (Phase 6 06-02b)**: 06-02b committed (2 commits 1926a30 Task1 api+stores + c0ee849 Task2 views+components) — 报告前端切片 delivered; 9 typed wrappers 全覆盖 06-02a 9 endpoint + REPORT_CODES 集中常量（10021-10029 + 别名 10003/10005）+ 2 Pinia setup stores 用 snapshot beginMutation/commit/rollback 模式（T-06-02b-2 mitigation）+ 3 views 覆写 06-01b 占位（路由路径不变）+ 3 leaf components（TemplateEditor click-to-insert 11 占位符 / ReportPreviewPane `<iframe :srcdoc sandbox="allow-same-origin">` **排除 allow-scripts** T-06-02b-1 mitigation 核心 / ReportExportButtons el-button-group PDF+Excel blob 下载 via http 实例 Bearer interceptor + createObjectURL+anchor.click+setTimeout revoke）+ ReportGenerateView one-page flow（template+batch picker → iframe preview → PDF/Excel export buttons）+ ReportTemplateListView admin CRUD（el-table 非 v2，对齐 DictTestCategoryView + ScheduleJobListView admin 惯例，模板行数永远 ≤ ~30）+ ReportTemplateFormView（form 镜像 MaterialFormView + TemplateEditor v-model + 64KB 客户端预校验 T-06-02-4）；零新 npm 依赖（package.json 0 变更，CLAUDE.md 硬约束保住）；vue-tsc 0 err + npm run build PASS（ReportTemplateFormView 6.34KB / ReportGenerateView 6.88KB chunks）+ layering PASS + 06-02a backend 7 plan-named tests 全 PASS 无回归；4 偏差（全部 plan 范围内决策非 bug：el-table 非 v2 / iframe sandbox="allow-same-origin" 非 "" 让 CSS 加载但 allow-scripts 仍缺失 / generate 链式 loadPreview 避免 iframe 闪烁 / blob 下载用 http 实例触发 Bearer interceptor）；RPT-01..05 端到端可演示（admin 建模板 → user 选模板+批次 → 服务端 text/template HTML 预览 iframe sandbox 防 XSS → PDF/Excel blob 导出）
- **Last action (Phase 7 07-04)**: 07-04 committed (3 commits 01fcc94 Makefile D-09/D-10 + f2cdd40 check_no_net_http.sh + 1500902 README D-11) — 工程化收口 delivered; Makefile build 改 release pipeline（web-build → 嵌入 → CGO_ENABLED=0 linux/amd64）+ 新增 build-dev（本地秒级）+ run→build-dev + cross-build-linux 前置 web-build + 新增 check-no-net-http + verify 串跑 4 步靶（test+layering+check-no-net-http+cross-build-linux）+ help 同步 + verify-foundation 保留; scripts/check_no_net_http.sh 镜像 check_layering.sh 结构（set -euo pipefail + go list -deps + anchored grep ^net/http$ + 退出码 0/1）与 check_layering.sh 互补 CI 双门禁; 注入测试灵敏度 PASS（临时 import net/http → VIOLATION exit 1 → 移除 OK exit 0）; README D-11 append 6 章节（mermaid 架构图 + 9 已锁决策叙事 H3 + 一键启动 in-place 更新为 release pipeline + 快速启动路径 + 部署单二进制 + 演示三走 + Phase 6 状态明示 verbatim 引用 CONTEXT.md）; 既有 Phase 1 文档保留; acceptance 6 H2 sections 各 ==1 + 9 决策关键词 ==9 + mermaid ==1; 零新依赖（仅 Makefile + 脚本 + README）; 2 偏差（Rule-1 plan acceptance grep escaping 错误用注入测试功能等价 / Rule-1 plan §3 append ## 一键启动 与 grep ==1 冲突改名 ## 快速启动路径）; ENG-01+ENG-03+ENG-04 三 Req 收口; 全量 make verify green-pass 延后（parallel 06-02b report 状态波动，07-04 产物已隔离验证 fast tier + dry-run + 注入测试全绿）; Phase 7 (Dashboard) CLOSED ✓✓✓✓
- **Next action**: Phase 7 (Dashboard) 已 CLOSED ✓✓✓✓；Phase 6 06-02b（报告前端切片）已交付（1926a30 + c0ee849），RPT-01..05 端到端可演示。Phase 6 还剩 06-03a（物料 Excel 导入）+ 06-03b（外部同步 Mock）两 plan。可选：(a) `/gsd:verify-work 6` 触发 phase verifier 跑 `make verify` 全套（含 npm ci + cross-build-linux 5-10 min）+ admin 登录走报告生成→PDF/Excel 导出人工烟测；(b) `/gsd:plan-phase` 启动下一阶段（Phase 6 仍剩 06-03a/03b 或新阶段）；(c) `/gsd:complete-milestone` 合并主线（web/dist rebuild + DB rename + seed 合并）。

- **Last action (Phase 7 07-03)**: 07-03 committed (4 commits f0c8b47 Pre-step json tags fix / 75fe356 Task1 types+api+store / c567f64 Task2 6 components / 0b7fd1a Task3 AnalyticsView+4 append-only mods) — analytics 前端切片 delivered; 10 新前端文件（types/analytics.ts 8 DTO+ANALYTICS_CODES / api/analytics.ts 5 typed wrapper+filterToParams / stores/analytics.ts Pinia setup+watch(filter,deep)→fetchAll+Promise.allSettled / AnalyticsFilterBar D-01 全维 listProducts+listBatches 真实数据+batch-on-product 级联+5 档时间 / ParetoChart bar+line+80% markLine+cum_fill_eighty copper+click 下钻 from=analytics D-04 / TrendChart line / FiveMOneEChart pie 6 色 ANSI / StageChart bar / LibrarySearch el-table / AnalyticsView 2×2 grid+1280px 响应式）+ 1 backend Rule-1 fix（service.go 5 struct 补 json tags）+ 4 append-only（router /analytics / LayoutView 质量分析 nav / NcrListView D-04 来源横幅 / _echarts-theme Bar+Line+Pie 进 use）; 4 ECharts 统一 register+init+watch+dispose 生命周期（PITFALLS §6）; 零新 npm 依赖（package.json 0 变更）; vue-tsc 0 err + npm run build PASS（AnalyticsView chunk 11.5KB）; 3 偏差（Rule-1 json tags contract bug / Rule-1 ANALYTICS_CODES stale 10070→10075 / Rule-1 注释「非占位」grep 误判）; ANLY-01..05 全闭环端到端可演示（admin → /analytics → 4 图 + 全局筛选 + 检索 → 点帕累托柱下钻 /ncrs?defect=&from=analytics → 顶部横幅 → 返回仪表盘）
- **Last action (Phase 6 06-02a)**: 06-02a committed (3 commits c3ba69e 脚手架 + 293cb86 RED + d96c340 GREEN) — 报告后端垂直切片 delivered; SHA-256 模板版本链（D-08）+ server-side text/template HTML preview（Q4 approved，auto-escape T-06-02-1 XSS）+ go-pdf/fpdf.AddUTF8FontFromBytes PDF 渲染（10.5MB Noto Sans SC TTF vendored via //go:embed + sync.Once 进程级缓存 + 同 TTF ""+"B" style synthetic bold）+ xuri/excelize/v2 Excel 渲染（sheet "Report" + Noto Sans SC 字体所有 cell）+ 9 sentinels 10021-10029（D-27 append-only at end）+ ReportServiceAdapter 满足 06-01a jobs.ReportGenerator 接口（var _ 编译期断言 + 动态 delegate 测试）+ dispatcher.SetReportGenerator main.go wiring（T-06-02-6 ONCE at startup）+ 9 handler 方法覆写 06-01b 501 stubs（保留 HandleGetReportPreview 路由名）+ RenderInstanceHTML/PDF/Excel ForHandler exported wrappers；2 新依赖（go-pdf/fpdf v0.9.0 + xuri/excelize/v2 v2.8.1，均纯 Go，CGO_ENABLED=0 cross-compile PASS）；7 plan-named tests RED→GREEN PASS（TestUpdateTemplate_VersionChain / TestRenderHTML / TestRenderPDF_ContainsChinese / TestRenderExcel_OpensInExcel / TestRenderTemplate_AllSections / TestGenerateForBatch / TestReportGeneratorImpl）+ layering + cross-compile 绿；8 偏差（Rule-1 fpdf 版本 v0.9.0 非 v1.4.x / Rule-1 excelize 路径 xuri 非 qax-os / Rule-1 excelize v2.8.1 非 v2.10.x / Rule-3 字体下载走 npm tarball / Rule-1 v2.8.1 签名差异 / Rule-1 fpdf "B" style 独立注册 / Rule-1 GeneratedByID=0 FK / Rule-1 test batch 过滤 any）；RPT-01..05 backend-ready，等 06-02b 前端落地后端到端可演示
- **Next action (Phase 6)**: dispatch 06-02b executor (报告前端切片). 06-02b 直接消费本 plan 提供的 *report.Service 全部方法 + 9 sentinel 10021-10029 + HandleGetReportPreview name（非 HandleGetReportInstance）+ /reports/:id/{preview,pdf,excel} 3 个二进制下载端点。需在 web/src/api/report.ts 加 REPORT_CODES 集中常量 + typed wrappers (list/create/get/update/delete templates + generate + getPreview + exportPDF + exportExcel blob)；stores/reportTemplate.ts + reportInstance.ts 用 ncr.ts snapshot 模式；3 views (ReportTemplateListView/FormView/GenerateView) + 3 components (TemplateEditor/ReportPreviewPane/ReportExportButtons)；router/index.ts + LayoutView.vue 已有 06-01b 的 2 routes + 2 nav items，无需改
- **Last action (Phase 7 07-02)**: 07-02 committed (3 commits 354e609 Task1 analytics handler / 30d8f38 Task2 wiring+RBAC+main+test fixes / aa6a703 Task3 NCR#3 seed+problem_library) — analytics HTTP 边界 + RBAC + main 装配 + NCR#3 seed delivered; 6 GET handler（HandlePareto/Trend/FiveMOneE/Stage/SearchLibrary）+ writeAnalyticsError（ErrAnalyticsEmpty→10075/ErrLibrarySearchFailed→10076）+ parseUintPtr（T-07-10）+ 6 路由 append（/analytics 4 GET + /library/search 1，全挂 JWT + RequirePerm 双端守卫 T-07-08/09）+ 2 RBAC perm（PermAnalyticsRead="analytics:read" + PermLibraryRead="library:read"，全员 read-only，三角色矩阵 43→45 perm / 88→94 rp）+ main.go append-only analyticsSvc := analytics.NewService(gdb) + NewAPI 18→19 参（D-27 末尾追加）+ NCR#3 closed seed（NCR-20260808-003 welding-defect/critical/closed/rework + HasCauses 6 类别 is_root=true）+ seedProblemLibraryForNcr3 幂等 helper（D-13，problem_library 启动即非空）+ seedNcrsInto Disposition wiring 修正（Rule-2：spec.Disposition 字段存在但被硬编码忽略）; build + vet + test（含 Plan 01 的 17 analytics + 新增 NCR#3）+ layering + CGO_ENABLED=0 linux/amd64 cross-compile 全绿; 5 偏差（Rule-3 三 test NewAPI 签名同步 / Rule-3 seed_test 计数 135→143 / Rule-3 analytics_test viewerActorNoAnalytics 显式剥离 analytics perm / Rule-2 Disposition wiring / Rule-2 TestNcr3ClosedSeed_ProblemLibrary 新增）
- **Last action (Phase 7 07-01)**: 07-01 committed (5 commits fb5504e Task1 skeleton+errors+filter / be28a8c Task2 RED pareto+5M1E+stage / 24eb0f9 Task2 GREEN / cd6f666 Task3 RED trend+library / a720a39 Task3 GREEN) — analytics backend service slice delivered; Service struct + 5 聚合方法（ParetoByDefect / FiveMOneEDistribution / StageDistribution / NGTrend / SearchLibrary）+ AnalyticsFilter{ProductID,BatchID,Since} + BuildFilter + ParseTimeRange(7d/30d/90d/1y/all) + AllCauseCategories 6 类 + 5 DTO + applyNcrScope(NCR 域) + applyTrendScope(test_records 域) + 2 sentinels CodeAnalyticsEmpty=10075 + CodeLibrarySearchFailed=10076（顺延，因 06-01a 已占 10070-10074）+ 2 本地 perm 常量（Plan 02 同步落地 model/rbac.go）; 17 测试 PASS（Pareto 4 + 5M1E 3 + Stage 2 + Trend 3 + Library 5）+ layering 绿 + CGO_ENABLED=0 linux/amd64 cross-compile 绿; 3 偏差（Rule-1 错误码顺延 / Rule-1 applyNcrScope 分流 stage.trend / Rule-2 Trend Since=tested_at）; TDD RED→GREEN 双 commit 节奏（be28a8c/24eb0f9 + cd6f666/a720a39）
- **Last action (Phase 6 06-01a)**: 06-01a committed (2 commits a318df1 feat + f39d9c4 test) — scheduler backend slice delivered; robfig/cron @every 1m dispatcher + bounded worker pool (cap 4) + atomic next_run_at claim (T-06-01a/b) + panic-safe safeInvoke + 3 built-in handlers + ReportGenerator interface (D-T-D-I) + SetReportGenerator late binding + 5 SCHED sentinels 10070-10074 + 2 RBAC perms + 3 schedule_jobs 种子; 28 tests PASS (5 plan-named + 23 edge) + layering + cross-compile 绿; 5 偏差 (Rule-3 jobs/result.go 类型 home / Rule-3 dispatcher 内部装 attSvc / Rule-3 seed_test 计数更新 35→37 / Rule-1 invokeForManual 双调 bug / Rule-2 NoReportImport 用 reflect)
- **Next action (Phase 6)**: dispatch 06-01b executor (cross-cutting wiring: handler/router/main.go + schedule HTTP handler + frontend UI). 06-01b 直接消费本 plan 提供的 Service.ListJobs/TriggerManual/UpdateJob/ListLogs + Dispatcher.SetReportGenerator 入口
- **Last action (Phase 5 05-02)**: 05-02 committed (3 commits dddb0a8 API/store/SVG + ab7d8bc views/router/nav + f37c72c SUMMARY.md) — NCR frontend shell + Fishbone SVG delivered; 24 endpoint wrappers + parseHandoffFromQuery pure func + listDefectCategories + Pinia useNcrStore snapshot pattern + 3 routes + 3 views + LayoutView nav; 10 Node --test cases (6 layout + 4 handoff) PASS; vue-tsc 0 err; 0 new deps (CLAUDE.md hard constraint honored); 5 deviations (TS2322/2339 fixes, URL key aliases record→record_id, test assertion relaxation, numAliases refactor, deepEqual empty semantics)
- **Next action (Phase 5)**: dispatch 05-03 executor (DStepForm*D1..D8 child components + ApproveDialog + NCR attachments + cause add-cause dialog + verification record remote search); 05-03 can directly inline child components behind v-if/v-else-if on ncr.currentDStep ref (already wired by 05-02)
- **Last action (Phase 5 05-01)**: 05-01 committed (3 commits 5eacb31 NCR schema+6 perms+11 sentinels / 8901c4c service layer / 1f6f9eb handlers+25 endpoints) — backend NCR service + RBAC matrix + state machine + fishbone cap + 5Why + ICA + problem sink live; 30+ tests PASS; cross-compile 41 MB; 6 deviations
- **Last action (Phase 4)**: 04-03 committed (4 task commits e84de65 RED / 9466a96 GREEN backend / c4ed17d Material frontend / fa946a5 attachment frontend+wiring) — attachment backend + Material/Attachment frontend全集 + integration smoke live; Phase 4 (Materials) CLOSED; 13 新测试 + vue-tsc 0 err + 41MB cross-build; ATT-01..07 + MAT-06/07/08 全闭环
- **Next action**: `/gsd:verify-work 4` for Phase 4 end-to-end smoke (material list/DSL/detail 4-tab/graph/attachment upload+preview), then `/gsd:plan-phase 5` or `/gsd:complete-milestone` (web/dist rebuild + DB rename promgr_phase4.db→promgr.db + seed 合并)
- **Resume point**: Phase 4 完成；下一步由 orchestrator 触发 code-review + regression + schema-drift gates，再 spawn phase verifier
- **Last action (Phase 2, parallel)**: 02-03 committed (3 task commits 6268b85 / ecbedf0 / 33e31ce) — board UI-SPEC visual polish live; _tokens.css + base.css + 5 vendored woff2 + BoardView + 4 dialog ANSI migration; Phase 2 (Board) CLOSED
- **Phase 4 status**: 04-01 + 04-02 + 04-03 all done; Phase 4 (Materials) CLOSED — material leg end-to-end runnable (DSL list + detail 4-tab + relations graph + attachment upload/confirm/preview)
- **Phase 1 status**: 3 plans executed; Phase 1 closed; foundation ready
- **Phase 2 status**: 02-01 + 02-02 + 02-03 all done; Phase 2 (Board) CLOSED — kanban leg of core demo loop is end-to-end runnable
- **Parallel note**: Phase 2 UAT commit (c38bad0) landed interstitially during 04-03 execution; 04-03 全程 pathspec-scoped 提交，未触 Phase 2 文件

## Decisions

- [Phase ?]: Independent dict_test_categories table separated from dict_defect_categories (INSP-01) — Inspection vocabulary and NCR defect vocabulary serve different reporting domains and have different owners. Sharing one table forces them to evolve together.
- [Phase ?]: TestRecord.LockedAt *time.Time column added in Phase 3 03-01 (forward-declared before Plan 02 actually writes to it) — glebarez/sqlite ADD COLUMN is verified Phase 4 04-03-compatible. Adding the column now means Plan 02 only needs to write code, not change schema.
- [Phase 03]: Server-authoritative judgement in JudgeItem/AggregateResult — client result field cannot override service-recomputed value; closes T-03-04 tampering path
- [Phase 03]: attachment.ConfirmBatchTx signature extended with tx *gorm.DB parameter — required to share outer SubmitRecordTx connection; nil path remains for standalone HandleConfirmAttachments; closes SQLite WAL single-writer deadlock
- [Phase 03]: BuildNcrHandoffURL exposes 11 snake_case fields with from=test_record — Phase 5 NCR creation page consumes via router.push; no NCR row insert at handoff time (D-13/D-14/D-16 stable contract)
- [Phase 03]: LockedAt != nil is the v1 hard lock on TestRecord — admin not exempt — D-12 invariant; correction path is reverse-record in v2 (audit-trail), not unlock
- [Phase ?]: Fix 3.4 zero-deps test strategy: pure functions in _dstep-helpers.ts (serializePrevent/filterTestRecords/validateIcaScope), Node --test covers 15 cases
- [Phase ?]: Fix 3.1 attachment routing: NcrDetailView calls ncrApi.listAttachments (GET /ncrs/:id/attachments) instead of attachmentApi.listBizAttachments placeholder
- [Phase ?]: Fix 3.4 users API abolished: D1/D5 hardcode 4 seed users (Phase 1 has no users list endpoint); Phase 6 will expand
- [Phase 03]: Client-side echo judgement for UX (number closed-interval + manual radio); backend JudgeItem is authoritative — T-03-09 mitigation: client judgement is for UX only; backend rejudges every item in SubmitRecordTx and ignores client result
- [Phase 03]: vite.config build.target=es2022 (was default chrome87/es2020) — pdfjs-dist 4.0.x top-level await in pdf.worker.min.mjs rejected by chrome87 target; bumped to es2022 to match tsconfig target. Pre-existing infra fix blocking npm run build verify gate.
- [Phase 03]: NgNcrHandoffButton 1× GET + 1× router.push({ name: 'ncr-new', query }) — no POST to NCR — D-13/D-14/D-16 NCR handoff contract: popover lists 12 snake_case fields; click triggers exactly one GET /test-record-items/:id/handoff + one Vue Router navigation. No NCR row created at this stage; Phase 5 NCR creation page consumes the query.
- [Phase 03 03-04]: Independent useTestParamStore (D-19) for ProductDetail 检验项 tab — decoupled from testRecord/board/material stores; CRUD after write auto loadMerged() refresh. Phase 3 (Test) now fully closed: 4/4 plans (03-01 dict+RBAC / 03-02 record service / 03-03 form+detail+handoff / 03-04 IA+admin).
- [Phase 03 03-04]: dictTestCategoryNodeDTO augmented with id + parent_code (Rule-3 backend fix in internal/handler/dict.go) — admin PUT/DELETE /dict/test-categories/:id require a row id the 03-01 DTO omitted; append-only struct change, no migration. GET /dict/test-categories returns a direct tree array (not {items,total}).
- [Phase 03 03-04]: TestParamEditorDialog omits UI-SPEC §5.6 category dropdown — TestParam model has NO category column (03-01 schema), so linkage is non-persistable; deferred to a future backend plan (scope-respecting omission, not a deviation). Standalone DictTestCategoryView (category tree admin) IS fully implemented.
- [Phase 6 06-01a]: Dispatcher 用 robfig/cron @every 1m 触发 + DB-scan 真相表（schedule_jobs.next_run_at 决定执行），而非 cron 直接调任务 —— 重启不丢任务，任务可在 UI 增删改（架构不变量，与 model/schedule.go 注释锁定一致）
- [Phase 6 06-01a]: atomic UPDATE WHERE next_run_at<=now 是 manual-trigger 与 cron-tick 防双触发的最低层防线（T-06-01b）；manual-trigger 走独立 invokeForManual 路径不 claim next_run_at，避免与 cron 互相干扰调度规律
- [Phase 6 06-01a]: ReportGenerator 接口定义在 jobs 子包（非 parent schedule 包），NewDispatcher 接受 jobs.ReportGenerator（plan 的 unqualified ReportGenerator 是简写）—— 避免 schedule→report→schedule 潜在依赖环；06-02a 落地后 main.go 用 SetReportGenerator late binding 注入具体 report.Service
- [Phase 6 06-01a]: Dispatcher 内部构造 attachment.NewService(db, "", time.Hour) —— RunGC 只读 DB + att.StoredPath 全路径，UploadDir/TempTTL 仅 Upload 路径读，GC 路径不读；空串+零值是 GC-only 安全的（保住 plan 的 NewDispatcher(db, reportGen) 二参签名）
- [Phase 6 06-01a]: overdue_task_reminder 用 updated_at 7d staleness 而非 due_at —— TestTask 无 due_at 列（model/board.go 已验证）；JOIN board_columns.is_terminal=false 过滤掉终态卡；7d 阈值与试制周期对齐（1d 太短噪声大，30d 太长失去预警价值）
- [Phase 6 06-01a]: ValidateCronSpec 字符串前缀检查拒 @every <60s（T-06-01c）—— cron 库本身接受 @every 30s，调度引擎按设计只跑分钟级（与 @every 1m 扫描频率对齐）
- [Phase 6 06-01a]: panic-safe safeInvoke（defer recover）保证单 handler panic 不污染调度循环 —— fault isolation，每个任务独立故障域（与 microservices 的 bulkhead 模式同思想）
- [Phase ?]: [Phase 7 07-01]: analytics 子包临时本地常量 PermAnalyticsRead/PermLibraryRead（model.PermAnalyticsRead 由 Plan 02 落地，字符串值对齐 analytics:read/library:read）
- [Phase ?]: [Phase 7 07-01]: Stage/Trend 不走 applyNcrScope（主表非 ncrs），各自内联 scope helper（test_tasks / test_records）；applyNcrScope 仅用于真正查 ncrs 的方法（pareto/5M1E/library）
- [Phase ?]: [Phase 7 07-01]: 错误码顺延 10070/10071 → 10075/10076 — Phase 6 scheduler 已占 10070-10074，plan 写于 06-01a 之前引用过时假设；Rule 1 自动修正保持 D-27 append-only
- [Phase 6 06-02a]: go-pdf/fpdf 版本是 v0.9.0（不是 plan 写的 v1.4.x）—— jung-kurt/gofpdf 项目被 fork/重命名为 github.com/go-pdf/fpdf，版本号从 v1.x 重置为 v0.x；API surface 包括 AddUTF8FontFromBytes 完全不变；Rule 1 自动修正
- [Phase 6 06-02a]: excelize/v2 模块路径是 github.com/xuri/excelize/v2（不是 CLAUDE.md 写的 qax-os/excelize/v2）—— 上游 qax-os 组织已迁移到 xuri 个人账号；qax-os/* 版本现在 go get 直接报错；CLAUDE.md 待更新
- [Phase 6 06-02a]: excelize/v2 锁定 v2.8.1（CLAUDE.md 最低版本）而非 v2.10.x —— v2.10.x 通过 testify→tiendc/go-deepcopy 链传递依赖 go 1.25，与 CLAUDE.md 「Go 1.24」硬约束冲突；用 GOTOOLCHAIN=local 防 tidy 自动 bump go directive
- [Phase 6 06-02a]: 字体二进制获取走 @expo-google-fonts/noto-sans-sc npm tarball —— 沙箱 DNS 劫持 github.com/fonts.gstatic.com 到 127.0.0.1，curl 直接下载 HTTP 000；npm registry 可达，故 npm pack → tar extract 单 TTF；SIL OFL 同源 Google Fonts
- [Phase 6 06-02a]: fpdf synthetic bold —— 同一份 Regular TTF 注册 ""+"B" 两种 style，fpdf 用 stroke-based 模拟加粗；节省 10MB vs 单独 vendor Bold TTF；CJK PDF 管线通行做法
- [Phase 6 06-02a]: GenerateReport 不预渲染 PDF/XLSX 字节 —— instance 行只存 metadata，二进制按需在 renderInstanceHTML/PDF/Excel 方法即时生成；避免 10MB×N 内存膨胀；render 路径优雅处理缺失数据
- [Phase 6 06-02a]: GeneratedByID 仅在 actor.UserID > 0 时填 —— synthetic system actor (UserID=0) 会让 FK constraint failed（users 表无 id=0）；测试和调度路径用合成 actor 时留 NULL，生产 admin (UserID=1+) 正常记录
- [Phase 7 07-02]: analytics 全员 read-only（analytics:read + library:read 给 tester+viewer；admin 经 AllPermCodes 覆盖）—— 与 NCR/board read-only 模式对齐；library 用独立 URL group /library/search（非 /analytics/library），因问题库是一等资源（D-08）
- [Phase 7 07-02]: seedNcrsInto Disposition wiring —— spec.Disposition 字段存在但被硬编码忽略（latent bug）；Rule 2 修正为非空用 spec 值否则回退 Undecided，NCR#1/#2 零值不受影响，NCR#3 拿到 Rework
- [Phase 7 07-02]: analytics_test viewerActorNoAnalytics 显式剥离 analytics perm —— Plan 02 落地后 viewer 矩阵已含 analytics:read，NoPerm 测试必须构造真正的边界 actor（过滤掉 analytics 码）才能验证 service 内联 HasPerm 的 forbidden 路径
- [Phase 7 07-03]: analytics service 5 struct 补 json:"..." tags（Rule 1 contract bug fix）—— Go encoding/json 缺省用 Go field name 原样输出（PascalCase Code/CumPct/CumFillEighty），与 plan 07-03 interfaces 节 + 全应用既有 DTO 约定（materialDTO/ncrDTO snake_case）不符；5 struct 补 tag 强制 snake_case 走线，对齐前端 types/analytics.ts 契约
- [Phase 7 07-03]: ANALYTICS_CODES 用 10075/10076（Rule 1 stale reference fix）—— plan Task 1 action 写 10070/10071 是 stale 引用，07-01-SUMMARY 已记录 06-01a scheduler 占 10070-10074，analytics 码顺延；前端常量对齐后端 errors.go 实际值
- [Phase 7 07-03]: AnalyticsFilterBar product 切换时一律清空 batch_id —— 简化 batch-on-product 级联语义，避免悬空 batch_id 与新 product 不匹配；用户需重新选批次（vs 自动保留可能无效的 batch_id）
- [Phase 7 07-03]: AnalyticsView 用 2×2 CSS grid + 1280px 断点单列堆叠 —— 窄屏不挤压（4 图单列堆叠可读），宽屏充分利用横向空间；与 Phase 4 MaterialDetailView 4-tab 锁定顺序不同的设计选择（仪表盘图等权，非顺序消费）
- [Phase 7 07-04]: Makefile build 靶 = release pipeline（web-build → 嵌入 → CGO_ENABLED=0 linux/amd64），build-dev 靶 = 本地秒级 go build 占位 web-dist —— 避免开发期等 npm ci 5-10 min；run 靶走 build-dev；cross-build-linux 前置 web-build 与 build 共享 make 依赖图去重避免重复 npm ci
- [Phase 7 07-04]: check_no_net_http.sh 单独存在而非合并进 check_layering.sh —— 双门禁即便一个被改宽另一个独立生效；脚本镜像 check_layering.sh 结构（set -euo pipefail + go list -deps + anchored grep ^net/http$ + 退出码 0/1）；附 README §9 决策叙事
- [Phase 7 07-04]: verify 靶 = SLOW phase-gate（5-10 min），串跑 test + layering + check-no-net-http + cross-build-linux（含 npm ci）；per-commit 走 fast tier（仅 check + 单测 <30s）；两级采样对齐 VALIDATION.md §Sampling Rate
- [Phase 7 07-04]: README append-only 扩写 —— 既有 Phase 1 文档保留在前，6 章节追加在末尾；不破坏 Phase 1 启动叙事；新章节 ## 快速启动路径 改名而非复用 ## 一键启动（满足 acceptance grep ==1）
- [Phase 7 07-04]: README §Phase 6 状态 verbatim 引用 CONTEXT.md D-11 文字模板（Phase 1+2+4+5+7 已交付；Phase 6 RPT/SCHED/DATA/Mock ERP-MES 本期未交付）—— 按 ENG-04 诚实表态，README 不描述未交付模块的接口与配置
- [Phase 7 07-04]: README §已锁决策叙事 9 段 H3 —— 每段含选择/否决/理由/代码位置 4 元组；评审者按 §1..§9 提问，开发者直接指 internal/... 代码定位；ANLY-06 削减顺序 #2 在 §Phase 6 状态明示交代
- [Phase 06 06-02b]: ReportTemplateListView 用 el-table（非 ElTableV2）— 报告模板永远 ≤ ~30 行（admin 自定义 + 版本链 duplicates），v2 virtualization 是 material-list-scale 专属；对齐 DictTestCategoryView + ScheduleJobListView admin CRUD 惯例
- [Phase 06 06-02b]: iframe sandbox="allow-same-origin"（非 sandbox=""）— plan T-06-02b-1 mitigation 显式允许两个选项；选 allow-same-origin 因 empty sandbox 会阻断同源 stylesheet 加载，allow-scripts 仍缺失故 XSS 防护保留
- [Phase 06 06-02b]: reportInstance.generate() 链式触发 loadPreview — 避免 generate 与显式 loadPreview 之间 iframe 空白闪烁；ReportGenerateView 总需 instance + html 两者，合并为一次用户操作语义更清晰
- [Phase 06 06-02b]: Blob 下载用 http 实例（非 bare axios）— /reports/:id/{pdf,excel} 路由是 JWT+RequirePerm guarded，http 实例的 Bearer interceptor 必须触发；attachment fetchBlob 用 bare axios 是因 /uploads 路径设计未考虑 Bearer header（UUID 不可猜深度防御）
