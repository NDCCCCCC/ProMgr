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
**Plans**: 3 plans
**Plan list**:
- [x] 06-01-PLAN.md — 调度垂直切片（Wave 1）：robfig/cron @every 1m dispatcher + 3 内置任务（attachment_gc/overdue_task_reminder/auto_report_completed_batch）+ 5 SCHED sentinels（10070-10074）+ 8 RBAC perm + system actor + schedule handler/store/view + Q5 cadence checkpoint
- [x] 06-02-PLAN.md — 报告垂直切片（Wave 2）：Q1/Q2/Q4 包合法性 blocking-human gate + go-pdf/fpdf + excelize/v2 安装 + Noto Sans SC TTF vendoring + 9 RPT sentinels（10021-10029）+ ReportTemplate/Instance service（SHA-256 版本链 + text/template HTML + fpdf PDF + excelize Excel）+ handler 7 端点 + 3 view + 3 component + 3 store + 2 route
- [x] 06-03-PLAN.md — 数据导入与 Mock ERP/MES（Wave 3）：Q3 mock data shape gate + excelize StreamReader + 100 行 batch + sync.Map SSE hub + 失败行 attachment + mock sync（确定性种子 + NCR/批次真实样例 + retry）+ 6 sentinels（10080-10085）+ 2 sync_config 种子 + handler + 3 view + 2 component + 2 store + 3 route
**UI hint**: yes