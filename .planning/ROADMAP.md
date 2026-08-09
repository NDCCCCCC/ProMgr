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
- [ ] 06-01a-PLAN.md — 调度 BE slice（Wave 1, depends_on []）：internal/service/schedule/{dispatcher,jobs,jobs/attachment_gc,jobs/overdue_task_reminder,jobs/auto_report,instance,errors}.go + ReportGenerator interface (DI for 06-02a) + SCHED sentinels 10070-10074 + 2 schedule RBAC perms + 3 built-in job seeds (auto_report cron "0 9 * * *")
- [ ] 06-01b-PLAN.md — 调度 wiring slice（Wave 1, depends_on [06-01a]）：internal/handler/schedule.go + API struct append (7 fields incl. ReportTemplate/ReportInstance/ImportJob/SyncConfig/ImportHub/Dispatcher) + NewAPI signature extend + main.go construct all services + buildSystemActor (UserID=0/Role=Admin/AllPerms set) + dispatcher.Start + router.go 6 Phase 6 route groups (report-templates/reports/schedule.jobs/import.materials/sync.configs/sync.logs) + schedule FE (api/store/2 views/2 components/router/nav)
- [ ] 06-02a-PLAN.md — 报告 BE slice（Wave 2, depends_on [06-01b]）：Q1+Q2+Q4 blocking-human gate + go-pdf/fpdf + excelize/v2 install + Noto Sans SC TTF vendoring (//go:embed) + 9 RPT sentinels (10021-10029) + service/report/{template,render,pdf,excel,instance,errors}.go (SHA-256 version chain + text/template HTML + fpdf PDF + excelize Excel) + service/report/autoreport.go (ReportGenerator concrete impl) + handler/report.go (preview/pdf/excel endpoints) + main.go SetReportGenerator wiring
- [ ] 06-02b-PLAN.md — 报告 FE slice（Wave 2, depends_on [06-01b]）：web/src/api/report.ts + stores/{reportTemplate,reportInstance}.ts (snapshot begin/commit/rollback per W1) + 3 views (template list/form/generate) + 3 components (TemplateEditor/ReportPreviewPane/ReportExportButtons) — paths use PATTERNS.md canonical names
- [ ] 06-03a-PLAN.md — 导入 BE+FE slice（Wave 3, depends_on [06-01b]）：Q-locked option (a) EventSource token via ?token= query param + service/import/{material,hub,failure_report,errors}.go (excelize StreamReader + 100-row batch + sync.Map hub + formula injection prefix + 15s heartbeat) + handler/import.go + 4 DATA sentinels (10080-10083) + api/store/view + 2 components (ImportProgressBar/ImportFailureDownloader)
- [ ] 06-03b-PLAN.md — Mock 同步 BE+FE slice（Wave 3, depends_on [06-01b]）：Q3 mock data shape gate + service/sync/{config,mock,retry,errors}.go (sha256 deterministic seed + NCR/批次真实样例 + retry log with retry_of_log_id) + handler/sync.go + 3 SYNC sentinels (10086-10088) + 2 sync_config 种子 + api/store + 2 views (SyncConfigListView/SyncLogListView with retry action)
**UI hint**: yes