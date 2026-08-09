# ProMgr — v1 Requirements

> 来源：`docs/plans/2026-08-08-mfg-test-platform-design.md`（权威设计文档）+ `.planning/research/`（领域与技术研究）
> 预算：16 人日 / 3 周 · Vertical MVP（每阶段交付端到端可演示切片）

---

## Core Loop（不可牺牲）

以下链路必须端到端跑通。任何范围削减都不得打断它：

```
产品型号 → 试制批次 → 测试工单 → 检验数据(自动判 OK/NG)
  → NG 生成异常单 → 8D 根因 → 测试报告 → 帕累托报表
```

---

## v1 Requirements

### 地基与权限 (FOUND)

- [x] **FOUND-01**: 用户可用账号密码登录，获得 JWT，令牌过期后被拒绝访问
- [x] **FOUND-02**: 用户刷新页面后保持登录态，无需重新输入密码
- [x] **FOUND-03**: 系统首次启动自动建表并写入种子数据，无需手工执行 SQL
- [x] **FOUND-04**: 单个二进制文件启动后即可访问完整前端页面，无需另行部署静态资源
- [x] **FOUND-05**: 前端深链接（如直接访问 `/board/3`）刷新不 404；`/api/*` 的 404 返回 JSON 而非 HTML
- [x] **FOUND-06**: admin 可访问全部功能；tester 仅可操作自己名下数据；viewer 只读
- [x] **FOUND-07**: 越过前端直接调用 API 时，后端仍按角色拒绝无权操作（双端校验）
- [x] **FOUND-08**: 无权限的按钮/菜单在前端不可见或禁用（`v-perm` 指令）
- [x] **FOUND-09**: 开发者可通过 `/swagger/*` 查看并试调所有接口
- [x] **FOUND-10**: 可用 `CGO_ENABLED=0` 从 Windows 交叉编译出 linux/amd64 可执行文件

### 产品与批次 (PROD)

- [x] **PROD-01**: 用户可创建、编辑、停用产品型号（编码/名称/类别/描述）
- [x] **PROD-02**: 用户可在产品下创建试制批次，指定阶段门（EVT/DVT/PVT/MP）、计划起止、负责人
- [x] **PROD-03**: 用户可按产品、阶段、状态筛选批次列表
- [x] **PROD-04**: 批次详情页展示其下工单、检验记录、异常单的汇总入口

### 看板 (BOARD)

- [x] **BOARD-01**: 用户可查看某批次的看板，卡片按列分组展示
- [x] **BOARD-02**: admin 可增删改看板列（名称/颜色/完成态标记/WIP 上限）
- [x] **BOARD-03**: 用户可横向拖拽列头调整列顺序，刷新后顺序保持
- [x] **BOARD-04**: 用户可拖拽卡片跨列移动与列内排序，刷新后位置保持
- [x] **BOARD-05**: 拖拽松手即刻更新界面（零等待）；请求失败时自动回滚到拖拽前状态并提示错误
- [x] **BOARD-06**: 用户可将工单标记为阻塞并选择原因（设备借出/校准/等待样品/物料/供应商/客户）
- [x] **BOARD-07**: 阻塞卡片有醒目视觉标识且**禁止拖动**，须先解除阻塞
- [x] **BOARD-08**: 后端拒绝任何移动阻塞工单的 API 请求（绕过前端也不行）
- [x] **BOARD-09**: 某列卡片数超过 WIP 上限时，列头显示告警样式
- [x] **BOARD-10**: 删除非空列时，用户必须先选择卡片迁移目标列，迁移与删除在同一事务内完成
- [x] **BOARD-11**: viewer 不能拖拽；tester 仅能拖拽自己名下卡片
- [x] **BOARD-12**: 用户可创建/编辑工单（标题/机型/优先级/指派人）

### 检验数据 (INSP)

- [x] **INSP-01**: admin 可维护检验项字典（名称/单位/规格下限 LSL/规格上限 USL/类别）
- [x] **INSP-02**: 用户可为工单新建检验记录，动态增删检验项行
- [x] **INSP-03**: 选择检验项后自动带出单位，并在输入框下提示规格范围
- [x] **INSP-04**: 输入实测值后实时按 LSL/USL 自动判定 OK/NG 并染色，无需手动选择
- [x] **INSP-05**: 提交时整表统一校验，任一行不合法则定位到该行并阻止提交
- [x] **INSP-06**: 主表、子表、附件关联在单个事务内写入，任一失败整体回滚
- [x] **INSP-07**: 判定为 NG 的行显示「生成异常单」入口，点击后携带来源上下文跳转

### 附件 (ATT)

- [x] **ATT-01**: 用户可为工单/检验项/异常单上传多个附件，显示上传进度
- [x] **ATT-02**: 附件上传后处于临时态，表单提交成功才转为确认态
- [x] **ATT-03**: 超过 24 小时仍为临时态的附件，其数据库记录与物理文件被自动清理
- [x] **ATT-04**: 用户可在线预览图片（缩放/旋转）
- [x] **ATT-05**: 用户可在线分页预览 PDF
- [x] **ATT-06**: 用户可在线以只读表格查看 Excel/CSV
- [x] **ATT-07**: 其他格式提供下载兜底

### 物料优选库 (MAT)

- [x] **MAT-01**: 用户可浏览含 20+ 参数列的物料表，万级数据量下滚动不卡顿
- [x] **MAT-02**: 用户可自由勾选显示/隐藏列，并拖拽调整列顺序
- [x] **MAT-03**: 用户可保存列方案并命名复用，下次进入自动应用
- [x] **MAT-04**: 用户可用表达式搜索（如 `阻值<10 and 封装=0603 and 生命周期!=EOL`），语法错误时给出可读提示
- [x] **MAT-05**: 物料含 AVL 状态（AVL内/待认证/不合格）与生命周期状态（量产/NRND/**LTB**/EOL），均可参与筛选
- [x] **MAT-06**: 用户可查看物料的供应商列表（含价格/货期/是否主供）
- [x] **MAT-07**: 用户可查看并维护物料的替代料关系（完全替代/条件替代）
- [x] **MAT-08**: 用户可查看以物料为中心的关系图谱，节点按 AVL/生命周期着色，可点击下钻

> **MAT-05 说明**：设计文档原为三态，研究发现缺 **LTB（Last Time Buy，最后一次采购）**。LTB 是 EOL 前的关键采购决策窗口，制造业选型场景不可省。种子数据需覆盖 EOL/LTB 以便演示筛选。

### 异常单与 8D (NCR)

- [ ] **NCR-01**: 用户可从 NG 检验项一键创建异常单，自动带入产品/批次/来源记录
- [ ] **NCR-02**: 异常单自动生成编号（如 `NCR-20260808-001`），含不良分类与严重度
- [x] **NCR-03**: 异常单按状态机流转，含**处置会签（Pending Disposition）**卡点
- [ ] **NCR-04**: 用户可按 D1–D8 步骤条逐步推进，未完成前序步骤不能跳步
- [ ] **NCR-05**: D1 可组建跨部门小组（研发/品质/工艺/生产）并指定组长
- [x] **NCR-06**: D2 可用 5W2H 结构化描述问题，附不良图片与影响批次数量
- [ ] **NCR-07**: D3 可记录临时围堵对策 ICA，含库存/在制/已出货处置与生效时间
- [ ] **NCR-08**: D4 可在**鱼骨图**上按人机料法环测六类录入原因，支持大骨/中骨/小骨三级下钻
- [ ] **NCR-09**: 用户可将某原因勾选为根本原因，图上高亮加粗
- [ ] **NCR-10**: D4 支持 5Why 逐层追问记录
- [x] **NCR-11**: D5 可记录永久对策 PCA（内容/责任人/计划完成日）
- [x] **NCR-12**: D6 可记录效果验证结论并关联新的检验记录作为证据
- [x] **NCR-13**: D7 可记录预防再发措施（SOP/FMEA/控制计划更新项）
- [x] **NCR-14**: D8 结案并将经验沉淀进问题库

> **NCR-03/NCR-14 说明**：研究指出 NCR 与软件 Bug 的关键差异是**物料处置会签**（返工/挑选/让步接收/报废需签核），故状态机补 Pending Disposition。D8 经典定义为「团队祝贺与结案」，README 需说明本系统将其实现为结案+沉淀。D5/D6 保持分立不合并。

### 报告 (RPT)

- [x] **RPT-01**: admin 可创建/编辑报告模板（HTML + 占位符 + 循环段），支持版本
- [x] **RPT-02**: 用户可选择批次/检验记录 + 模板，生成报告并在线预览
- [x] **RPT-03**: 用户可将报告导出为 PDF
- [x] **RPT-04**: 用户可将报告导出为 Excel
- [x] **RPT-05**: 报告含公司抬头、产品信息、检验项表格、结论、签核栏

### 调度 (SCHED)

- [ ] **SCHED-01**: admin 可在管理页查看所有定时任务及其 cron 表达式、启用状态、上次/下次执行时间
- [ ] **SCHED-02**: admin 可启停任务、手动立即触发
- [ ] **SCHED-03**: 每次执行记录日志（起止时间/状态/消息），可在页面查看历史
- [ ] **SCHED-04**: 内置任务：附件孤儿清理、超期工单提醒、完工批次自动出报告

### 数据导入与集成 (DATA)

- [x] **DATA-01**: 用户可上传 Excel 批量导入物料，后端流式解析分批入库
- [x] **DATA-02**: 导入过程中前端进度条实时更新（SSE 推送），不需轮询
- [x] **DATA-03**: 导入结束后可下载失败行清单及其错误原因
- [x] **DATA-04**: admin 可配置 ERP/MES 同步端点并启停
- [x] **DATA-05**: 同步执行留下日志（方向/条数/状态/消息），失败可重试

### 报表与问题库 (ANLY)

- [x] **ANLY-01**: 用户可查看**不良原因帕累托图**：柱状按不良分类降序 + 累计百分比折线 + 80% 参考线
- [x] **ANLY-02**: 用户可查看 NG 率趋势（按批次/日期）
- [x] **ANLY-03**: 用户可查看 5M1E 根因分布图
- [x] **ANLY-04**: 用户可查看工单阶段分布，统计依据 `is_terminal` 标记而非列名（列改名后报表不崩）
- [x] **ANLY-05**: 用户可按不良分类/产品/关键词检索历史已结案异常单及其对策
- [ ] **ANLY-06**: 新建异常单时系统推荐相似历史案例

### 工程化 (ENG)

- [x] **ENG-01**: service 层不依赖 gin/net/http，可脱离 HTTP 直接单元测试
- [x] **ENG-02**: 核心业务规则有单元测试覆盖（OK/NG 判定、阻塞拦截、整列重排、权限校验）
- [x] **ENG-03**: `make build` 一键完成前端构建 → 嵌入 → 交叉编译 linux/amd64
- [x] **ENG-04**: README 说明架构、启动方式、部署步骤与关键设计决策

---

## v2 Requirements（延后，非本次交付）

- 工单评论与 @提醒
- 检验数据的 SPC 控制图（Xbar-R）
- 报告模板可视化拖拽编辑器
- 异常单超时自动升级与邮件通知
- 物料价格历史与成本趋势
- 看板泳道（按负责人/优先级分组）
- 操作审计日志全量留痕

---

## Out of Scope（明确排除）

| 排除项 | 原因 |
|---|---|
| Docker / K8s 容器化 | 制造业产线内网无容器基础设施；单二进制才是行业最现实交付形态，容器化削弱而非增强叙事 |
| 真实 ERP/MES 对接 | 无真实系统可对接，Mock + 同步日志已足够体现集成设计能力 |
| MySQL 生产部署验证 | GORM 抽象保留切换能力（改 Dialector 一行），但不实际部署验证 |
| 完整 PPAP / APQP 流程 | 体量远超 16 人日，且非 技术关键词 |
| FMEA 编辑器 | D7 中以引用/文本记录代替，完整 FMEA 表是独立产品 |
| 完整 SPC 控制图模块 | v1 以 NG 率趋势代替；完整 SPC 需 Cpk/Ppk/判异规则，体量过大 |
| 移动端 / 响应式适配 | 产线场景以 PC 为主，投入产出比低 |
| 多租户 / 组织架构树 | 单组织假设，避免权限模型复杂度爆炸 |
| 实时协作（WebSocket 多人同步看板） | 超预算，非 技术关键词 |
| 国际化 i18n | 面向国内制造业，中文单语言 |
| ECAD / MCAD 集成 | 与核心质量闭环无关 |

---

## 范围削减顺序（进度落后时按序放弃）

保底红线：**Core Loop 必须完整**。若进度告急，按以下顺序削减：

1. `DATA-04/05` ERP/MES Mock 集成
2. `ANLY-06` 相似案例推荐
3. `MAT-08` 物料关系图谱
4. `DATA-01~03` Excel 批量导入 + SSE
5. `RPT-04` Excel 导出（保留 PDF）
6. `NCR-10` 5Why（保留鱼骨图）
7. `MAT-04` 表达式 DSL（降级为普通多条件筛选）

**绝不削减**：FOUND-\*、PROD-\*、BOARD-01~08、INSP-\*、NCR-01~09、RPT-01~03、ANLY-01。

---

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| FOUND-01 | Phase 1 | Complete |
| FOUND-02 | Phase 1 | Complete |
| FOUND-03 | Phase 1 | Complete |
| FOUND-04 | Phase 1 | Complete |
| FOUND-05 | Phase 1 | Complete |
| FOUND-06 | Phase 1 | Complete |
| FOUND-07 | Phase 1 | Complete |
| FOUND-08 | Phase 1 | Complete |
| FOUND-09 | Phase 1 | Complete |
| FOUND-10 | Phase 1 | Complete |
| PROD-01 | Phase 1 | Complete |
| PROD-02 | Phase 1 | Complete |
| PROD-03 | Phase 1 | Complete |
| PROD-04 | Phase 1 | Complete |
| BOARD-01 | Phase 2 | Complete |
| BOARD-02 | Phase 2 | Complete |
| BOARD-03 | Phase 2 | Complete |
| BOARD-04 | Phase 2 | Complete |
| BOARD-05 | Phase 2 | Complete |
| BOARD-06 | Phase 2 | Complete |
| BOARD-07 | Phase 2 | Complete |
| BOARD-08 | Phase 2 | Complete |
| BOARD-09 | Phase 2 | Complete |
| BOARD-10 | Phase 2 | Complete |
| BOARD-11 | Phase 2 | Complete |
| BOARD-12 | Phase 2 | Complete |
| INSP-01 | Phase 3 | Complete |
| INSP-02 | Phase 3 | Complete |
| INSP-03 | Phase 3 | Complete |
| INSP-04 | Phase 3 | Complete |
| INSP-05 | Phase 3 | Complete |
| INSP-06 | Phase 3 | Complete |
| INSP-07 | Phase 3 | Complete |
| ATT-01 | Phase 4 | Complete |
| ATT-02 | Phase 4 | Complete |
| ATT-03 | Phase 4 | Complete |
| ATT-04 | Phase 4 | Complete |
| ATT-05 | Phase 4 | Complete |
| ATT-06 | Phase 4 | Complete |
| ATT-07 | Phase 4 | Complete |
| MAT-01 | Phase 4 | Complete |
| MAT-02 | Phase 4 | Complete |
| MAT-03 | Phase 4 | Complete |
| MAT-04 | Phase 4 | Complete |
| MAT-05 | Phase 4 | Complete |
| MAT-06 | Phase 4 | Complete |
| MAT-07 | Phase 4 | Complete |
| MAT-08 | Phase 4 | Complete |
| NCR-01 | Phase 5 | Pending |
| NCR-02 | Phase 5 | Pending |
| NCR-03 | Phase 5 | Complete |
| NCR-04 | Phase 5 | Pending |
| NCR-05 | Phase 5 | Pending |
| NCR-06 | Phase 5 | Complete |
| NCR-07 | Phase 5 | Pending |
| NCR-08 | Phase 5 | Pending |
| NCR-09 | Phase 5 | Pending |
| NCR-10 | Phase 5 | Pending |
| NCR-11 | Phase 5 | Complete |
| NCR-12 | Phase 5 | Complete |
| NCR-13 | Phase 5 | Complete |
| NCR-14 | Phase 5 | Complete |
| RPT-01 | Phase 6 | Complete |
| RPT-02 | Phase 6 | Complete |
| RPT-03 | Phase 6 | Complete |
| RPT-04 | Phase 6 | Complete |
| RPT-05 | Phase 6 | Complete |
| SCHED-01 | Phase 6 | Pending |
| SCHED-02 | Phase 6 | Pending |
| SCHED-03 | Phase 6 | Pending |
| SCHED-04 | Phase 6 | Pending |
| DATA-01 | Phase 6 | Done (06-03a) |
| DATA-02 | Phase 6 | Done (06-03a) |
| DATA-03 | Phase 6 | Done (06-03a) |
| DATA-04 | Phase 6 | Complete |
| DATA-05 | Phase 6 | Complete |
| ANLY-01 | Phase 7 | Complete |
| ANLY-02 | Phase 7 | Complete |
| ANLY-03 | Phase 7 | Complete |
| ANLY-04 | Phase 7 | Complete |
| ANLY-05 | Phase 7 | Complete |
| ANLY-06 | Phase 7 | Pending |
| ENG-01 | Phase 7 | Complete |
| ENG-02 | Phase 7 | Complete |
| ENG-03 | Phase 7 | Complete |
| ENG-04 | Phase 7 | Complete |

**Coverage**: 86/86 v1 requirements mapped (100%). No orphans.
