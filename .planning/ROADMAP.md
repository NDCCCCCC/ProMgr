**Goal**: 用户可套用模板生成测试报告（PDF/Excel），并通过调度引擎管理定时任务、批量导入数据、Mock ERP/MES 同步。
**Mode:** mvp
**Depends on**: Phase 1, Phase 4 (cron GC); Phase 5 (自动出报告任务依赖 NCR)
**Requirements**: RPT-01, RPT-02, RPT-03, RPT-04, RPT-05, SCHED-01, SCHED-02, SCHED-03, SCHED-04, DATA-01, DATA-02, DATA-03, DATA-04, DATA-05
**Success Criteria** (what must be TRUE):
  1. admin 可创建/编辑报告模板（HTML + `{{占位符}}` + 循环段，支持版本）；用户选择批次/检验记录 + 模板生成报告并在线预览，含公司抬头、产品信息、检验项表格、结论、签核栏（RPT-01, RPT-02, RPT-05）
  2. 用户可将报告导出为 PDF 与 Excel（RPT-03, RPT-04）
  3. admin 可在调度管理页查看所有 cron 任务（表达式/启用状态/上次下次执行时间）、启停任务、手动立即触发；每次执行记录日志（起止时间/状态/消息）可在页面查看；内置任务覆盖附件孤儿清理、超期工单提醒、完工批次自动出报告（SCHED-01, SCHED-02, SCHED-03, SCHED-04）
  4. 用户可上传 Excel 批量导入物料，后端流式解析分批入库，前端通过 SSE 实时进度条显示（不需轮询），结束后可下载失败行清单（DATA-01, DATA-02, DATA-03）
  5. admin 可配置 ERP/MES 同步端点并启停；同步执行留下日志（方向/条数/状态/消息），失败可重试（DATA-04, DATA-05）
**Plans**: 6 plans (split for file-budget compliance: 20+ files → ~10 files/plan; 26 files → ~12; 23 files + 4 tasks → ~11 + 3)
**Plan list**:
- [x] 06-01a-PLAN.md — 调度 BE slice（Wave 1, depends_on []）：internal/service/schedule/{dispatcher,jobs,jobs/attachment_gc,jobs/overdue_task_reminder,jobs/auto_report,instance,errors}.go + ReportGenerator interface (DI for 06-02a) + SCHED sentinels 10070-10074 + 2 schedule RBAC perms + 3 built-in job seeds (auto_report cron "0 9 * * *") **[DONE 2026-08-09 a318df1+f39d9c4 — 28 tests PASS, layering+cross-compile 绿, 5 偏差全 Rule-1/2/3 自动处理]**
- [x] 06-01b-PLAN.md — 调度 wiring slice（Wave 1, depends_on [06-01a]）：internal/handler/schedule.go + API struct append (7 fields incl. ReportTemplate/ReportInstance/ImportJob/SyncConfig/ImportHub/Dispatcher) + NewAPI signature extend + main.go construct all services + buildSystemActor (UserID=0/Role=Admin/AllPerms set) + dispatcher.Start + router.go 6 Phase 6 route groups (report-templates/reports/schedule.jobs/import.materials/sync.configs/sync.logs) + schedule FE (api/store/2 views/2 components/router/nav) **[DONE 2026-08-09 67d7459+74a7282 — Task 1 backend 25-endpoint 骨架 + 501 stubs + Task 2 Q5 cadence 0 9 * * * approved + Task 3 schedule admin UI + Phase 6 nav/router skeleton; vue-tsc 0 err + build PASS + layering PASS; 4 偏差全 Rule-1/3 自动处理]**
- [x] 06-02a-PLAN.md — 报告 BE slice（Wave 2, depends_on [06-01b]）：Q1+Q2+Q4 blocking-human gate + go-pdf/fpdf + excelize/v2 install + Noto Sans SC TTF vendoring (//go:embed) + 9 RPT sentinels (10021-10029) + service/report/{template,render,pdf,excel,instance,errors}.go (SHA-256 version chain + text/template HTML + fpdf PDF + excelize Excel) + service/report/autoreport.go (ReportGenerator concrete impl) + handler/report.go (preview/pdf/excel endpoints) + main.go SetReportGenerator wiring **[DONE 2026-08-09 c3ba69e+293cb86+d96c340 — Task 1 脚手架 (deps + 10.5MB TTF + //go:embed) + Task 2 TDD RED→GREEN (7 plan-named tests PASS) + 9 handler 覆写 06-01b 501 stubs + dispatcher.SetReportGenerator main.go wiring; layering + CGO_ENABLED=0 cross-compile 绿; 8 偏差全 Rule-1/3 自动处理（fpdf v0.9.0 非 v1.4.x / excelize 路径 xuri 非 qax-os / excelize v2.8.1 非 v2.10.x / 字体 npm tarball / SetActiveSheet 签名 / fpdf B style / GeneratedByID FK / test batch 过滤）; RPT-01..05 backend-ready]**
- [x] 06-02b-PLAN.md — 报告 FE slice（Wave 2, depends_on [06-01b]）：web/src/api/report.ts + stores/{reportTemplate,reportInstance}.ts (snapshot begin/commit/rollback per W1) + 3 views (template list/form/generate) + 3 components (TemplateEditor/ReportPreviewPane/ReportExportButtons) — paths use PATTERNS.md canonical names **[DONE 2026-08-09 1926a30+c0ee849 — Task 1 typed API client (9 wrappers + REPORT_CODES 10021-10029 + snake_case types) + 2 Pinia setup stores 用 snapshot beginMutation/commit/rollback (T-06-02b-2 mitigation) + Task 2 3 views 覆写 06-01b 占位 (路由路径不变) + 3 leaf components; ReportPreviewPane iframe sandbox="allow-same-origin" 排除 allow-scripts (T-06-02b-1 mitigation); 零新 npm 依赖 (CLAUDE.md 硬约束); vue-tsc 0 err + build PASS + layering PASS + 06-02a backend 7 tests 无回归; 4 偏差全 plan 范围内决策非 bug; RPT-01..05 端到端可演示]**
- [ ] 06-03a-PLAN.md — 导入 BE+FE slice（Wave 3, depends_on [06-01b]）：Q-locked option (a) EventSource token via ?token= query param + service/import/{material,hub,failure_report,errors}.go (excelize StreamReader + 100-row batch + sync.Map hub + formula injection prefix + 15s heartbeat) + handler/import.go + 4 DATA sentinels (10080-10083) + api/store/view + 2 components (ImportProgressBar/ImportFailureDownloader)
- [ ] 06-03b-PLAN.md — Mock 同步 BE+FE slice（Wave 3, depends_on [06-01b]）：Q3 mock data shape gate + service/sync/{config,mock,retry,errors}.go (sha256 deterministic seed + NCR/批次真实样例 + retry log with retry_of_log_id) + handler/sync.go + 3 SYNC sentinels (10086-10088) + 2 sync_config 种子 + api/store + 2 views (SyncConfigListView/SyncLogListView with retry action)
**UI hint**: yes

---

### Phase 7: Dashboard

**Goal**: 用户可在 /analytics 仪表盘查看帕累托/NG 趋势/5M1E/工单阶段四类质量图表（点击帕累托柱下钻 NCR 列表）+ 检索问题库；工程化收口：make build 一键 release、net/http import 守卫、完整 README。
**Mode:** standard（4 plans 按 horizontal layer 切分：BE service → BE handler/wiring/seed → FE 全集 → 构建管线 + README；wave 顺序执行）
**Depends on**: Phase 5 NCR + 问题库 sink（已完成）；Phase 1 架构不变量（已完成）。Phase 6 非依赖，但 README 须明示其未交付状态。
**Requirements**: ANLY-01, ANLY-02, ANLY-03, ANLY-04, ANLY-05, ENG-01, ENG-02, ENG-03, ENG-04（ANLY-06 相似案例推荐按范围削减顺序 #2 砍掉，本期不交付；README 交代）
**Success Criteria** (what must be TRUE):
  1. 用户访问 /analytics 看到 2×2 图网格（帕累托主图含 80% 参考线 + NG 趋势线 + 5M1E 饼图 + 工单阶段柱图）+ 顶部全局筛选（产品/批次/时间范围）+ 底部问题库检索栏（ANLY-01, ANLY-02, ANLY-03, ANLY-04, ANLY-05）
  2. 点击帕累托某根柱跳转 /ncrs?defect={code}&from=analytics，NCR 列表顶部显示「来源：质量仪表盘」横幅可点回；5M1E 仅统计 is_root=true；阶段统计依据 is_terminal 语义标记而非列名（ANLY-01 下钻, ANLY-03, ANLY-04）
  3. analytics service 子包零 gin/net/http import，≥6 边界单测覆盖（帕累托空/单类/多类 80% 补足、5M1E is_root 过滤、NG 趋势空批次、LIKE root_causes_json、BatchID filter）（ENG-01, ENG-02）
  4. `make build` 一键完成 web-build → 嵌入 → CGO_ENABLED=0 交叉编译 linux/amd64；`make verify` 串跑 test + layering + check-no-net-http + cross-build-linux 全绿（ENG-03 + ENG-01 守卫）
  5. README 含 mermaid 架构图 + 9 已锁决策叙事 + 一键启动 + 部署 + 演示三走 + Phase 6 状态明示（本期未交付）（ENG-04）
**Plans**: 4 plans（horizontal layer，wave 1→2→3→4 顺序）
**Plan list**:
- [x] 07-01-PLAN.md — BE analytics service slice（Wave 1, depends_on []）：internal/service/analytics/{service,pareto,trend,five_m_one_e,stage,library,errors}.go + 5 *_test.go（≥7 测试覆盖 D-12）+ errors.go append CodeAnalyticsEmpty=10075/CodeLibrarySearchFailed=10076（Phase 6 已占 10070-10074）；零 gin/net/http import；DONE 2026-08-09（17 测试 PASS + 5 commit）
- [x] 07-02-PLAN.md — BE handler + router + RBAC + main wiring + seed slice（Wave 2, depends_on [07-01]）：internal/handler/analytics.go（6 GET handler + writeAnalyticsError + parseUintPtr）+ router.go append /analytics/* + /library/search + api.go append Analytics field + rbac.go append PermAnalyticsRead/PermLibraryRead（全员）+ main.go append analyticsSvc 装配 + seed.go append NCR#3 closed + seedProblemLibraryForNcr3（D-13 让 problem_library 非空）
- [x] 07-03-PLAN.md — FE 全集 slice（Wave 3, depends_on [07-02]）：web/src/{types,api,stores}/analytics.ts + views/AnalyticsView.vue + components/analytics/{AnalyticsFilterBar,ParetoChart,TrendChart,FiveMOneEChart,StageChart,LibrarySearch}.vue + router append /analytics + LayoutView nav + NcrListView from=analytics 横幅（D-04）+ _echarts-theme.ts append Bar/Line/Pie；vue-tsc 0 错；零新 npm 依赖
- [x] 07-04-PLAN.md — 构建管线 + 守卫 + README slice（Wave 4, depends_on [07-03]）：Makefile D-09 改造（build=release + build-dev + run→build-dev + cross-build→web-build）+ scripts/check_no_net_http.sh 新建（D-10 net/http 守卫，与 check_layering.sh 互补）+ make verify 串跑 4 步 + README D-11 扩写（架构图 + 9 决策叙事 + 一键启动 + 部署 + 演示三走 + Phase 6 状态明示）；DONE 2026-08-09（3 commits 01fcc94/f2cdd40/1500902 + 2 偏差 Rule-1；ENG-01+ENG-03+ENG-04 收口；全量 make verify green-pass 延后 parallel 06-02b，07-04 产物已隔离验证）
**UI hint**: yes（2×2 ECharts 图网格 + 全局筛选 + 下钻交互，视觉验收需 phase verifier 通读）
