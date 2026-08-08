# Roadmap — ProMgr (制造业试制测试管理平台)

> **Source**: `REQUIREMENTS.md` v1 (86 requirements across 12 modules) + `research/SUMMARY.md` § 建议阶段切分
> **Mode**: Vertical MVP — each phase ships end-to-end DB+API+UI slice
> **Budget**: 16 人日 / 3 周
> **Granularity**: standard (7 phases)

---

## Phases

- [x] **Phase 1: Foundation** — 地基与权限 (D1–D2)：schema + embed + GORM/SQLite + JWT/RBAC 双端 + Product/Batch CRUD + Swagger (completed 2026-08-08)
- [x] **Phase 2: Board** — 试制看板 (D3–D4)：列 CRUD + 双层拖拽 + 乐观更新 + `is_blocked` + WIP 告警 + 删列迁移 (planned 2026-08-08; 3 plans, plan-checker PASS) (completed 2026-08-08)
- [x] **Phase 3: Test** — 检验数据 (D5)：TestParam 字典 + 动态表单 + 自动 OK/NG + 主+子+附件单事务 (completed 2026-08-08)
- [x] **Phase 4: Materials** — 物料优选库 (D6–D9)：附件生命周期 + Material CRUD (含 LTB 种子) + ElTableV2 虚拟滚动 + DSL 筛选 + ECharts 关系图谱 (completed 2026-08-08)
- [x] **Phase 5: NCR/8D** — 异常单与 8D (D10–D11)：NCR 状态机 (含 Pending Disposition) + 鱼骨图 SVG + 5M1E 三级下钻 + 5Why (planned 2026-08-08; 3 plans, plan-checker PASS after iter 2; verified 2026-08-09)
- [ ] **Phase 6: Report/Sched** — 报告与调度 (D12–D14)：html/template + PDF/Excel + cron DB-scan 调度 + SSE 批量导入 + Mock ERP/MES
- [ ] **Phase 7: Dashboard** — 报表与工程化 (D15–D16)：帕累托双轴 + NG 趋势 + 5M1E 分布 + 问题库 + service 单测 + 交叉编译 + README

---

## Phase Details

### Phase 1: Foundation
**Goal**: 用户登录后可创建产品型号与试制批次（EVT/DVT/PVT/MP），整套系统作为单二进制可启动。
**Mode:** mvp
**Depends on**: Nothing (first phase)
**Requirements**: FOUND-01, FOUND-02, FOUND-03, FOUND-04, FOUND-05, FOUND-06, FOUND-07, FOUND-08, FOUND-09, FOUND-10, PROD-01, PROD-02, PROD-03, PROD-04
**Success Criteria** (what must be TRUE):
  1. 用户可凭账号密码登录并获得 JWT，刷新页面后保持登录态（FOUND-01, FOUND-02）
  2. admin 可见全部菜单与按钮，tester 仅可操作自己名下数据，viewer 只读；越权直调 API 仍被后端拒绝（FOUND-06, FOUND-07, FOUND-08）
  3. 用户可创建/编辑/停用产品型号，并在产品下创建试制批次、选择 EVT/DVT/PVT/MP 阶段门与计划起止（PROD-01, PROD-02）
  4. 首次启动自动建表与种子数据，单二进制启动后即可访问前端深链接（如 `/products/3` 刷新不 404）；`/api/*` 404 返回 JSON（FOUND-03, FOUND-04, FOUND-05）
  5. `CGO_ENABLED=0` 从 Windows 交叉编译出 linux/amd64 可执行文件，Swagger 暴露所有接口（FOUND-09, FOUND-10）
**Plans**: 3 plans
**Plan list**:
- [x] 01-01-PLAN.md — 工程骨架与数据底座（Go module + 20+ schema + AutoMigrate + embed + SPA fallback + 6-pragma DSN + 种子 + CGO 交叉编译 smoke）
- [x] 01-02-PLAN.md — 鉴权骨架 + 前端骨架 + Swagger（JWT + RBAC + Actor 注入 + 路由守卫 + v-perm + login/me handler + swag init）
- [x] 01-03-PLAN.md — Product/Batch 业务闭环（service + handler + 列表分页 + 详情聚合 0 值 + 角色矩阵 + UI + README）
**UI hint**: yes

### Phase 2: Board
**Goal**: 用户可在试制批次看板拖动工单、阻塞卡片、约束 WIP 上限。
**Mode:** mvp
**Depends on**: Phase 1
**Requirements**: BOARD-01, BOARD-02, BOARD-03, BOARD-04, BOARD-05, BOARD-06, BOARD-07, BOARD-08, BOARD-09, BOARD-10, BOARD-11, BOARD-12
**Success Criteria** (what must be TRUE):
  1. 用户可查看某批次看板，工单卡片按列分组展示；admin 可对列进行增删改（含 WIP 上限与 `is_terminal` 完成态标记）（BOARD-01, BOARD-02, BOARD-12）
  2. 用户横向拖拽列头调序、纵向/跨列拖拽卡片，松手即刻更新界面；请求失败自动回滚并提示（BOARD-03, BOARD-04, BOARD-05）
  3. 用户可将工单标记为阻塞（选原因：设备借出/校准/等待样品/物料/供应商/客户），阻塞卡片禁止拖动且后端拒绝任何移动请求；解除后卡片可正常操作（BOARD-06, BOARD-07, BOARD-08）
  4. 某列卡片数超过 WIP 上限时列头显示告警样式；删除非空列时用户选择迁移目标列，迁移与删除同事务（BOARD-09, BOARD-10）
  5. viewer 不能拖拽；tester 仅能拖拽自己名下的卡片（BOARD-11）
**Plans**: 3 plans (planned 2026-08-08, plan-checker PASS after revision iter 1)
**Plan list**:
- [x] 02-01-PLAN.md — 后端切片：service 层 GetBoard/CreateColumn/UpdateColumn/DeleteWithMigrate/ReorderColumns/CreateTask/UpdateTask/MoveTask/BlockTask/UnblockTask + handler 11 endpoint + RBAC 矩阵 + ErrBlocked 信封 + service 单测（Wave 1，autonomous）
- [x] 02-02-PLAN.md — 前端核心：Pinia store snapshot/opID + vuedraggable@4.1.0 + sortablejs@1.15.7 双层拖拽 + 4 dialog（创建/编辑/阻塞/删列迁移）+ BatchDetailView 3 tabs（Wave 2，autonomous）— DONE 2026-08-08; vue-tsc 0 err + build PASS; 4 Rule-1 auto-fix（reorder {items} wrap / Task wire-format types / begin-commit move pattern / onTaskDrop DOM targetCol）
- [x] 02-03-PLAN.md — UI-SPEC 视觉收敛：HMI dashboard 美学 + copper/parchment/ANSI Z535 调色板 + IBM Plex Sans/Mono + Noto Sans SC 字体 vendoring + 阻塞卡 hatched + KPI 5 段（Wave 3，autonomous）
**Cross-cutting constraints**:
- 02-02 + 02-03 共享 5 个 .vue 文件（BoardView.vue + 4 dialog）的 `<style scoped>`，必须 02-01 → 02-02 → 02-03 顺序执行，不可并行
- 删空列或 `migrate_to_column_id=0` 走 service 快速路径（不查 dst，直接 DELETE），前后端契约锁定于 02-01 Task 1 + 02-02 Task 2
**UI hint**: yes

### Phase 3: Test
**Goal**: 用户可在工单下录入检验数据，系统按 USL/LSL 自动判 OK/NG，NG 一键生成异常单。
**Mode:** mvp
**Depends on**: Phase 2
**Requirements**: INSP-01, INSP-02, INSP-03, INSP-04, INSP-05, INSP-06, INSP-07
**Success Criteria** (what must be TRUE):
  1. admin 可维护检验项字典（名称/单位/LSL/USL/类别），为工单创建检验记录时可动态增删检验项行（INSP-01, INSP-02）
  2. 选择检验项后表单自动带出单位与 LSL/USL 提示；输入实测值后实时按规格自动判定 OK/NG 并染色（INSP-03, INSP-04）
  3. 提交时整表统一校验，任一行不合法则定位并阻止提交；主表/子表/附件关联在单事务内写入（INSP-05, INSP-06）
  4. 判定为 NG 的行显示「生成异常单」入口，点击后携带产品/批次/来源上下文跳转至 NCR 新建（INSP-07）
**Plans**: TBD
**UI hint**: yes

### Phase 4: Materials
**Goal**: 用户可在物料优选库高效浏览万级物料，按表达式筛选，并以图谱查看物料-供应商-替代料关系。
**Mode:** mvp
**Depends on**: Phase 1
**Requirements**: ATT-01, ATT-02, ATT-03, ATT-04, ATT-05, ATT-06, ATT-07, MAT-01, MAT-02, MAT-03, MAT-04, MAT-05, MAT-06, MAT-07, MAT-08
**Success Criteria** (what must be TRUE):
  1. 用户可上传多个附件（多态关联 `biz_type+biz_id`），附件先处临时态，表单确认后转确认态；超 24h 仍为临时态的附件被自动清理（含物理文件）（ATT-01, ATT-02, ATT-03）
  2. 用户可在线预览图片（缩放/旋转）、PDF 分页、Excel/CSV 只读表格；其他格式提供下载兜底（ATT-04, ATT-05, ATT-06, ATT-07）
  3. 物料表支持万级数据虚拟滚动（20+ 参数列），用户可自由显隐列、拖拽调序，并保存列方案命名复用（MAT-01, MAT-02, MAT-03）
  4. 用户可用表达式筛选物料（如 `阻值<10 and 封装=0603 and 生命周期!=EOL`），AVL/生命周期（含量产/NRND/LTB/EOL）参与筛选，语法错误时给出可读提示（MAT-04, MAT-05）
  5. 用户可查看物料的供应商列表（含价格/货期/是否主供）、维护替代料关系（完全/条件替代），并查看以物料为中心的关系图谱（节点按 AVL/生命周期着色、可点击下钻）（MAT-06, MAT-07, MAT-08）
**Plans**: TBD
**UI hint**: yes

### Phase 5: NCR/8D
**Goal**: 用户可从 NG 检验项一键开 NCR，按 D1–D8 步骤逐步推进 8D 流程，并在鱼骨图上完成 5M1E 根因定位。
**Mode:** mvp
**Depends on**: Phase 3 (NCR 依赖 TestRecord)
**Requirements**: NCR-01, NCR-02, NCR-03, NCR-04, NCR-05, NCR-06, NCR-07, NCR-08, NCR-09, NCR-10, NCR-11, NCR-12, NCR-13, NCR-14
**Success Criteria** (what must be TRUE):
  1. 用户可从 NG 检验项一键创建异常单，自动带入产品/批次/来源记录，并生成唯一编号（含不良分类与严重度）（NCR-01, NCR-02）
  2. NCR 按状态机流转，含**处置会签 Pending Disposition** 卡点（返工/挑选/让步接收/报废需签核）（NCR-03）
  3. 用户按 D1–D8 步骤条逐步推进，未完成前序步骤不能跳步：组建跨部门小组、5W2H 描述问题、ICA 临时围堵、5M1E 鱼骨图根因 + 5Why 追问、PCA 永久对策、效果验证、SOP/FMEA/控制计划预防再发、D8 结案沉淀至问题库（NCR-04, NCR-05, NCR-06, NCR-07, NCR-09, NCR-10, NCR-11, NCR-12, NCR-13, NCR-14）
  4. D4 鱼骨图（手写 SVG）支持人机料法环测六骨 + 大骨/中骨/小骨三级下钻 + 根因勾选高亮（NCR-08, NCR-09）
**Plans**: 3 plans (planned 2026-08-08, plan-checker PASS after iter 2; verified 2026-08-09)
**Plan list**:
- [x] 05-01-PLAN.md — 后端垂直切片：NcrIcaScope 新表 + Ncr 3 字段增量 + 6 perm + 11 sentinel + service（状态机/必填/ICA/Sign/Sink）+ 25 endpoint + RBAC 矩阵 + 2 demo NCR（Wave 1）
- [x] 05-02-PLAN.md — 前端壳：24 endpoint api wrappers + parseHandoffFromQuery 纯函数 + dict api + ncrStore（snapshot begin/commit/rollback）+ FishboneDiagram 手写 SVG + fishbone-layout node --test + 3 路由 + 3 view（Wave 2）
- [x] 05-03-PLAN.md — 集成：8 DStepForm 子组件 + NcrStepper + NcrCauseDialog 三级下钻 + ApproveDialog + NcrStatusMachine + _dstep-helpers node --test + NcrDetailView 动态加载 + NCR 附件复用 Phase 4（Wave 3）
**UI hint**: yes

### Phase 6: Report/Sched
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
**Plans**: TBD
**UI hint**: yes

### Phase 7: Dashboard
**Goal**: 用户可从帕累托/NG 趋势/5M1E 分布看质量态势，从问题库检索历史对策；工程化指标（service 单测、交叉编译、README）一并收口。
**Mode:** mvp
**Depends on**: Phase 5 (Pareto 拉取 NCR); Phase 1 (架构不变量验证)
**Requirements**: ANLY-01, ANLY-02, ANLY-03, ANLY-04, ANLY-05, ANLY-06, ENG-01, ENG-02, ENG-03, ENG-04
**Success Criteria** (what must be TRUE):
  1. 用户可查看不良原因帕累托图：按不良分类降序的柱状 + 累计百分比折线 + 80% markLine 参考线（ANLY-01）
  2. 用户可查看 NG 率趋势（按批次/日期）、5M1E 根因分布、工单阶段分布（统计依据 `is_terminal` 标记而非列名 —— 列改名后报表不崩）（ANLY-02, ANLY-03, ANLY-04）
  3. 用户可按不良分类/产品/关键词检索历史已结案异常单及其对策；新建异常单时系统推荐相似历史案例（ANLY-05, ANLY-06）
  4. service 层不依赖 gin/net/http，可脱离 HTTP 直接单元测试；核心业务规则（OK/NG 判定、阻塞拦截、整列重排、权限校验）有单元测试覆盖（ENG-01, ENG-02）
  5. `make build` 一键完成前端构建 → 嵌入 → 交叉编译 linux/amd64；README 详述架构、启动方式、部署步骤与关键设计决策（ENG-03, ENG-04）
**Plans**: TBD
**UI hint**: yes

---

## Dependency Graph (Strict)

| From | To | Why |
|------|----|----|
| Phase 1 | — | Foundation, no upstream |
| Phase 2 | Phase 1 | Board depends on Product/Batch created in P1 |
| Phase 3 | Phase 2 | TestRecord attaches to TestTask (created in Board) |
| Phase 4 | Phase 1 | Material schema + Attachment skeleton only |
| Phase 5 | Phase 3 | NCR creation pulls from NG TestRecord (INSP-07 → NCR-01) |
| Phase 6 | Phase 1, Phase 4, Phase 5 | Report uses NCR data; cron GC uses Attachment (P4) |
| Phase 7 | Phase 5, Phase 1 | Pareto pulls NCR aggregation; ENG validates Phase-1 invariants |

**Strictly sequential edges** (from research):
- Phase 3 → Phase 5 (NCR depends on TestRecord)
- Phase 5 → Phase 7 (Pareto pulls from NCR)
- Phase 5 → Phase 6 (auto-report scheduled task depends on NCR)

**Parallelizable edges** (from research):
- Phase 1 ↔ Phase 4 (Material/Attachment schema only)
- Phase 1 ↔ Phase 6 (Sched skeleton)
- Phase 4 ↔ Phase 6 (cron GC via `GCOlderThan()` contract)

---

## Progress

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Foundation | 3/3 | Complete    | 2026-08-08 |
| 2. Board | 3/3 | Complete   | 2026-08-08 |
| 3. Test | 4/4 | Complete   | 2026-08-08 |
| 4. Materials | 3/3 | Complete   | 2026-08-08 |
| 5. NCR/8D | 3/3 | Complete | 2026-08-09 |
| 6. Report/Sched | 0/0 | Not started | - |
| 7. Dashboard | 0/0 | Not started | - |

---

## Coverage Summary

- **Total v1 requirements**: 86
- **Mapped to phases**: 86 / 86 (100%)
- **Orphaned**: 0
- **Validation**: each REQ-ID appears in exactly one `### Phase N: ...` `**Requirements**` line above
