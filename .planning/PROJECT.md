# 制造业试制测试管理平台 (ProMgr)

## What This Is

面向硬件**试制 / 测试**环节的全流程管理平台：用禅道式的项目管理**骨架**，承载制造业试制的**业务实质**。产品型号对应禅道的产品，试制批次（EVT/DVT/PVT/MP 阶段门）对应迭代，测试工单对应任务，而禅道的 Bug 在这里是**异常单 NCR**，走 8D 不良处理流程。

定位是**演示级 MVP**，对标"以禅道的形式管理制造业生产流程"类管理形态。既要有可演示的完整业务闭环，也要在实现中留下可讲的工程决策。

## Core Value

**一条完整的质量闭环必须跑通并可演示：**

```
建产品型号 → 开试制批次 → 派测试工单（看板）
  → 上报检验数据（动态表单，按 USL/LSL 自动判 OK/NG）
  → 判 NG 一键生成异常单 → 8D 流程（鱼骨图根因）
  → 套用模板生成测试报告 → 沉淀进问题库
  → 报表看帕累托不良分布
```

其余一切（物料库、调度、集成、导入）都是这条主线的增强。**若资源紧张，优先保证主线端到端可跑通**——这是演示叙事的脊柱，断一环则整个平台失去说服力。

## Requirements

### Validated

<!-- Shipped and confirmed valuable. -->

**Phase 5 — NCR/8D (2026-08-09)**
- NG 检验项一键创建 NCR（URL query 纯函数预填 11 字段 + 后端 handoff 端点）— NCR-01
- 唯一编号 NCR-YYYYMMDD-NNN + 不良分类 + 严重度 — NCR-02
- 6 态状态机字典序流转 + PendingDisposition 单人签核卡点（返工/挑选/让步/报废）— NCR-03
- 8D 向导 D1–D8 逐步解锁（`RequiredFields[DStep]` map 硬编码必填 + 锁步 UX）— NCR-04~07, 09~14
- 鱼骨图手写 SVG（60° 解析几何 + 24px hit-area + 根因高亮 + 折叠 + PNG 导出）— NCR-08, 09
- 5M1E 三级下钻 + 5Why 追问（level≥4 警告 + 50 节点硬上限 + 孤儿防护）— NCR-10
- D6 效果验证 FK 强校验（同 batch）+ D7 JSON 序列化 try-catch + D8 结案幂等沉淀问题库 — NCR-12, 13, 14
- 测试：后端 30+ service/handler 单测 + 前端 fishbone-layout 10 cases + _dstep-helpers 15 cases（node --test，0 新依赖）

**Phase 4 — Materials (2026-08-08)**
- 多附件上传（多态关联 `biz_type + biz_id`）— ATT-01
- 孤儿治理：temp → confirmed 状态机 + 定时清理超期临时文件 — ATT-02, ATT-03
- 文件预览：图片灯箱 / PDF 分页 / Excel 只读表格 / 其他下载兜底 — ATT-04, ATT-05, ATT-06, ATT-07
- 物料表虚拟滚动（20+ 参数列，`el-table-v2` 全列 `width:number`）— MAT-01
- 列自由显隐 + 拖拽调序（`vuedraggable@4.1.0`）+ 列方案 user-scoped 保存复用 — MAT-02, MAT-03
- 表达式筛选 DSL：`阻值<10 and 封装=0603 and 生命周期!=EOL`，行号错误 + top-3 字段提示 — MAT-04
- AVL / 生命周期（量产 / NRND / **LTB** / EOL）参与筛选 — MAT-05
- 物料-供应商-替代料 ECharts 力导向图谱（50 节点硬上限 + `el-empty` 兜底）— MAT-06, MAT-07, MAT-08

### Active

<!-- Current scope. Building toward these. 详细拆解见 REQUIREMENTS.md -->

**地基**
- [ ] 单二进制交付：Go 内嵌前端产物，同时服务 API 与静态资源，SPA fallback
- [ ] SQLite 首启自动迁移 + 种子数据
- [ ] JWT 登录认证
- [ ] RBAC 权限：角色枚举 + 权限码 + Gin 中间件 + 前端 `v-perm` 指令**双端**校验
- [ ] 产品型号 CRUD
- [ ] 试制批次 CRUD（EVT/DVT/PVT/MP 阶段门）
- [ ] Swagger 接口文档

**看板**
- [ ] 列 CRUD + 列头横向拖拽调序
- [ ] 卡片纵向/跨列拖拽，整列重排持久化
- [ ] 乐观更新 + 失败回滚
- [ ] 阻塞态：独立于列的 `is_blocked` 维度，禁止拖动，前后端双端拦截
- [ ] WIP 在制品上限告警
- [ ] 删列时卡片迁移（事务保证引用完整性）

**检验数据**
- [ ] 检验项字典 `TestParam`（含单位与规格上下限 USL/LSL）
- [ ] 动态检验表单：可增删行，`el-form-item` 动态 prop 路径校验
- [ ] 按 LSL/USL 实时自动判定 OK/NG
- [ ] 主表 + 子表 + 附件单事务提交
- [ ] NG 行一键携带上下文生成异常单

**附件**
- （已验证 — Phase 4）

**物料优选库**
- （已验证 — Phase 4）

**异常单 NCR / 8D**
- （已验证 — Phase 5）

**报告与自动化**
- [ ] 报告模板管理（HTML + `{{占位符}}` + 循环段）
- [ ] 套用模板生成报告 + 预览 + 导出 PDF / Excel
- [ ] 调度引擎：cron + 任务表 + 执行日志 + 可视化管理页（启停/手动触发/历史）
- [ ] 内置任务：附件清理、超期提醒、完工批次自动出报告

**数据与集成**
- [ ] Excel 批量导入：流式解析 + 分批入库 + **SSE 实时进度** + 失败行导出
- [ ] Mock ERP/MES 同步配置页 + 同步日志

**报表与沉淀**
- [ ] **不良原因帕累托图**（柱状 + 累计百分比折线 + 80% markLine）
- [ ] NG 率趋势 / 5M1E 根因分布 / 工单阶段分布（依 `is_terminal` 统计）
- [ ] 问题库：NCR 结案沉淀，按不良分类检索，新建时推荐相似历史案例

**工程化**
- [ ] service 层单元测试（脱离 HTTP 可测）
- [ ] Makefile 一键交叉编译 Linux amd64
- [ ] README + 部署说明

### Out of Scope

- **Docker / K8s 容器化交付** — 制造业产线内网通常无容器基础设施，单二进制才是该行业最现实的交付形态；容器化会削弱这个叙事而非增强
- **真实 ERP/MES 对接** — 无真实系统可对接，以 Mock + 同步日志体现集成设计能力即可
- **MySQL 生产部署** — 开发期用 SQLite；GORM 抽象保留切换能力（改 Dialector 一行），但不实际部署验证
- **移动端 / 响应式适配** — 产线场景以 PC 端为主，投入产出比低
- **多租户 / 组织架构树** — 单组织假设，避免权限模型复杂度爆炸
- **实时协作（WebSocket 多人同步看板）** — 超出 16 人日预算，且非 技术关键词
- **国际化 i18n** — 面向国内制造业场景，中文单语言

## Context

**项目性质**：个人演示项目集项目，非真实商业交付。因此评价标准是**"能否在演示中讲出深度"**，而不仅是"功能是否齐全"。这直接影响取舍——宁可少做一个模块，也要把做了的模块做出可讲的技术决策。

**目标读者**：制造业软件岗位评审者。他们既懂技术，也懂业务。因此行业术语的准确性（8D、5M1E、QC 七大手法、AVL/EOL、WIP、EVT/DVT/PVT）本身就是专业信号——用错术语比不用更糟。

**技术环境**：
- 开发机 Windows，需交叉编译 Linux amd64 部署
- 因此**必须规避 cgo**：`glebarez/sqlite`（底层 `modernc.org/sqlite`，纯 Go）而非 `mattn/go-sqlite3`（需 gcc，破坏交叉编译）
- 开发期前后端分离热更新（Vite proxy → :8080），生产期同源无跨域（embed）

**已完成的前置工作**：完整设计文档见 `docs/plans/2026-08-08-mfg-test-platform-design.md`（390 行），已定架构、数据模型（20+ 实体）、12 个模块设计、技术栈选型与理由、16 人日排期。本项目的需求与路线图以该文档为权威输入。

**分层意图**：`handler`（仅参数校验与响应）/ `service`（业务逻辑）/ `model` 三层分离，目的是让 **service 层脱离 HTTP 可单测**——这是"工程化能力"最省力的证据。

## Constraints

- **Timeline**: 16 人日 / 3 周 — 演示项目需在有限窗口交付，超期即失去意义
- **Tech stack (后端)**: Go 1.24 + Gin + GORM + glebarez/sqlite + golang-jwt + robfig/cron + excelize + swaggo — 对齐目标技术栈 技术要求
- **Tech stack (前端)**: Vue 3 + TypeScript + Vite + Element Plus + Pinia + ECharts + vuedraggable@next + vue-pdf-embed + SheetJS
- **Dependencies**: **禁用 cgo 依赖** — Windows 开发机无 gcc，且 cgo 破坏交叉编译
- **Delivery**: 单进程单二进制（`//go:embed all:web/dist`）— 制造业内网无 Docker/K8s
- **Compatibility**: DB 层必须走 GORM 抽象，保留切 MySQL 的能力（仅改 Dialector）
- **Scope**: 主线闭环优先级高于任何单个增强模块

## Key Decisions

<!-- 这些决策同时是设计说明清单（设计文档第 7 节）。实现时同步积累证据。 -->

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| 单二进制交付（embed 前端） | 制造业产线内网无 Docker/K8s/外网，这是行业最现实的交付形态；能从技术聊到业务理解 | — Pending |
| `glebarez/sqlite` 而非 `mattn/go-sqlite3` | 纯 Go 无 cgo：Windows 免装 gcc，且保住交叉编译能力 | — Pending |
| GORM 抽象保留 MySQL 切换 | 需求按 MySQL，实际跑 SQLite；切换只改 Dialector 一行 —— 开发便利与生产要求兼顾，是工程决策而非妥协 | — Pending |
| `is_blocked` 独立于列，不做第四种状态 | 阻塞与进行中是**正交维度**：任务在"测试中"被"设备借出"卡住，解除后仍回"测试中"。做成状态枚举会导致状态机爆炸 | — Pending |
| `is_terminal` 标记完成态，不靠列名判断 | 用户把列改名"已交付"后报表不能崩 —— 语义与展示解耦 | — Pending |
| 看板排序用「整列重排」而非中值法/链表 | 单列基数极少超 50，O(n) 的常数远小于维护 rebalance 逻辑的复杂度成本。权衡表述比实现本身值钱 | — Pending |
| 乐观更新 + 失败回滚 | 松手即更新本地 store（零延迟），失败回滚快照。多数人只做到"发请求→等响应→刷列表" | — Pending |
| 动态表单用 `prop` 模板字符串下标路径 | 保住整表 `validate()` 能力；多数人在此翻车改用手动 if 判断 | — Pending |
| 业务规则前后端**双端**校验 | 前端禁用仅为 UX，绕过前端直调 API 必须被 service 层拒绝 —— 安全意识 | ✓ Phase 4 + Phase 5（NCR 状态机 + D-step 必填双端校验）|
| 附件孤儿生命周期治理（temp→confirmed + 定时清理） | 体现"做过产品"而非"做过功能" | — Pending |
| 鱼骨图**手写 SVG** 而非套 ECharts | ECharts 无鱼骨图，硬用 graph/tree 拟合不伦不类。鱼骨图拓扑固定（一主脊 + 六 60° 斜刺），坐标可解析计算，手写更可控且包体积更小 —— 有判断力地**不用**库 | ✓ Phase 5（`web/src/components/ncr/FishboneDiagram.vue` + `fishbone-layout.ts` computeLayout 60° 解析 + node --test 10 cases）|
| 行业语言贯穿（WIP/帕累托/5M1E/8D/AVL/EOL） | 制造业评审者秒懂，建立专业信任 | — Pending |
| NCR 状态机字典序流转校验（6 态 + PendingDisposition 会签卡点） | service 层 `TransitionStatus` 维护 `allowed[from]=[]to`，非法跳转返 `ErrNcrInvalidStatus`；UI 不硬编码流转，读服务端 `availableTransitions` | ✓ Phase 5（`internal/service/ncr/transition.go`）|
| 8D D-step 必填字段集硬编码（`RequiredFields[DStep]` map） | D1 小组 leader / D3 ICA 三段 / D4 根因 + 5Why / D6 FK 校验 / D7 JSON —— 业务规则落在代码而非规约 | ✓ Phase 5（`internal/service/ncr/required.go`）|
| 处置会签单事务 + 签核不可撤销（D-22/24） | signed_by_id/signed_at 写入后不可改；重签需 admin 强制重置 + audit | ✓ Phase 5（`internal/service/ncr/approve.go`）|
| 问题库沉淀幂等（SinkToLibrary 先 SELECT 后 INSERT） | 重复结案/手动重沉淀不产生重复行；唯一索引兜底 | ✓ Phase 5（`internal/service/ncr/problem_sink.go`）|
| 鱼骨图根因树孤儿防护（DeleteCause 拒删带子 cause） | 删 level-1 会留 dangling parent_id 破坏三级下钻；选项 A 拒绝比级联删更安全 | ✓ Phase 5（`internal/service/ncr/causes.go`，Code 10060）|
| 自研 ~700 行 AST DSL 引擎（lexer/parser/compile-to-GORM，含布尔树 + 行号错误 + top-3 字段提示） | 控制力 + 安全面 + 演示纵深；列名白名单 + 全参数化阻止注入；OR/AND 布尔树避免 plan 的扁平 Clauses 把 `or` 静默 AND 化 | ✓ Phase 4（`internal/service/material/dsl/`）|
| Attachment `gc.go` WHERE **硬编码** `state = "temp"` 永不删 confirmed | 不变量写在代码里而非规约；附 24h TTL cron | ✓ Phase 4（`internal/service/attachment/gc.go`）|
| `/uploads` JWT 守卫（T-INFODISC）嵌入路由链 | 制造业内网下载文件也是受控操作；下载不绕过登录 | ✓ Phase 4（`internal/handler/router.go`）|
| ECharts 关系图谱 50 节点**硬上限** → `el-empty` 兜底（D-24） | 节点爆炸时静默截断是数据丢失；显式返 `ErrGraphTooLarge` + 前端空态 | ✓ Phase 4（`internal/service/material/graph.go` + `MaterialRelationshipGraph.vue`）|
| 供应商 single-primary 互斥在**事务内**清旧置新 | 应用层先清后设的窗口会双主；DB 层一次 UPDATE 保证引用完整性 | ✓ Phase 4（`internal/service/material/supplier.go`）|
| 替代料 BFS **环检测**拒收 A→B→A（写入前） | 防止关系成环导致图谱 BFS 无限；测试在 RED 阶段就锁定 | ✓ Phase 4（`internal/service/material/alt.go`）|

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd:complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-08-09 after Phase 5 completion (NCR/8D — NCR-01..14 all validated, 4/4 SC verified PASS; quality loop spine closed)*
