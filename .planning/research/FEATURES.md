# Feature Research — 制造业试制/测试管理平台

**Domain:** 硬件 NPI (New Product Introduction) / 试制 / 质量管理
**Researched:** 2026-08-08
**Confidence:** HIGH (for canonical definitions of EVT/DVT/PVT/MP, 8D, 5M1E, Pareto, SIP/USL/LSL); MEDIUM (for competitor pain-point attribution); LOW-MEDIUM (for whether design doc's collapsible D5-D6 is industry-accepted shorthand)

---

## 0. Domain Accuracy Audit (HIGH PRIORITY — INTERVIEW DIFFERENTIATOR)

设计文档的术语主线**总体准确**，但有 4 处与行业标准**不一致或可商榷**，评审者会扣分。以下逐条标注。

### 0.1 EVT / DVT / PVT / MP — ✅ 用法正确

| 阶段 | 标准定义 | 设计文档用法 | 校验 |
|------|---------|-------------|------|
| EVT (Engineering Verification Test, 工程验证测试) | 工程样本（3D 打印手板 / Big Board），由 RD 单方验证基本功能、安规、可靠性摸底；通常不进产线 | "EVT/DVT/PVT/MP 阶段门"作 Batch 枚举 | ✅ 一致 |
| DVT (Design Verification Test, 设计验证测试) | RD + DQA 联合；完成全部功能/性能/安规/合规/机械/六性测试；机构外壳与实板定型 | 同上 | ✅ 一致 |
| PVT (Production Verification Test, 生产验证测试) | 小批量；FACA/ECN/AF/PPAP/制程能力验证；按 SOP 跑通产线 | 同上 | ✅ 一致 |
| MP (Mass Production, 量产) | 大批量，面向市场 | 同上 | ✅ 一致 |

**注意**: 这四者是**项目里程碑 / 阶段门（Stage Gate）**，而非"试制批次"的同义语。设计文档将 Batch 与 Stage Gate 绑死（一对一）是个简化，但无损演示叙事。**建议**：在 Seed Data 与 README 中明确 "每个 Stage Gate 可挂多 Batch"，预留语义空间。

### 0.2 8D 步骤定义 — ⚠️ 三处偏差

经典 8D（Ford Q101 / VDA / AIAG）步骤：

| 步骤 | 经典定义 | 设计文档用法 | 偏差 |
|------|---------|-------------|------|
| D0 | 征兆紧急反应 / Emergency Response | 未列出 | **缺 D0**（业界可选；QS9000/Q1 体系有时纳入） |
| D1 | 成立小组 / Form the Team | "D1 成立小组" | ✅ |
| D2 | 问题描述 / Describe the Problem (5W2H) | "D2 描述问题 5W2H" | ✅ |
| D3 | 实施并验证临时措施 / **ICA** (Interim Corrective Action) | "D3 临时对策 ICA 围堵措施" | ✅ ICA 提法正确 |
| D4 | 根本原因分析 / Root Cause (Fishbone + 5Why + FTA) | "D4 根本原因 鱼骨图 5M1E + 5Why" | ✅ |
| D5 | **选择并验证** 永久纠正措施 / Choose & Verify PCA | **"D5 永久对策 PCA 对策内容、责任人、计划完成日"** | ⚠️ 设计文档把 D5/D6 合并了 |
| D6 | **实施**永久纠正措施 / Implement PCA | 未单列 | ⚠️ 同上 |
| D7 | 防止再发 / Prevent Recurrence（SOP/FMEA/CP 更新、横向部署） | "D7 预防再发 SOP/FMEA/控制计划更新项" | ✅ |
| D8 | 小组祝贺 + 结案 / Recognize Team | **"D8 结案 结论、经验沉淀 → 进问题库"** | ⚠️ 把"结案"塞进 D8，丢掉"团队祝贺"语义 |

**结论与建议**：
1. **保留 8 步框架**。8D 经典就是 D1–D8，D0 是变体。但实现里把 D5/D6 合并**在制造业内部可接受**——很多工厂 8D 模板确实只有 7 步（D5+D6 合一）。可在 README 写"遵循 VDA 8D 简化版（7 步核心）"做合规自洽。
2. **D8 双意**：建议在 NCR UI 把"小组祝贺"做成一个庆祝动画/感谢墙（成本极低、互动极强），把"结案沉淀到问题库"作为 D8 的派生动作而非 D8 本身。这是低成本高情绪价值的功能。
3. **设计说明补强**：*"我们采用制造业常见的 D1–D7 + 团队认可闭环，D0 应急反应通过 NCR 创建时的紧急程度字段前置触发。"*

### 0.3 5M1E — ✅ 用法正确

| 要素 | 英文 | 含义（标准） | 设计文档用法 |
|------|------|-------------|-------------|
| 人 | Man | 操作者技能、培训、持证、责任 | ✅ |
| 机 | Machine | 设备精度、点检、保养 | ✅ |
| 料 | Material | 物料质量、型号、保质期 | ✅ |
| 法 | Method | 工艺、工装、操作规程 | ✅ |
| 环 | Environment | 温湿度、照明、清洁 | ✅ |
| 测 | Measurement | 测量方法、仪器、抽样方案 | ✅ |

**加分项**（设计说明）："5M1E 起源于 4M1E（Deming），后由石川馨在鱼骨图中系统化；我们把"测"独立成 M+1，强调制造业量具管理这一长期痛点。"

### 0.4 Pareto 80% 线 — ✅ 用法正确

- 标准：**左侧柱**（累积曲线升至 80% 之前）= "Vital Few"（关键少数），优先处理。
- 设计文档："80% markLine"——正确。但**实现时**建议：
  - Y 轴双轴：左柱状（频次），右折线（累积百分比 0–100%）。
  - 80% 线应画在**累积折线**对应位置（不是 X 轴分类点）。
  - 累积线用 `step: 'end'` 或 `'middle'`，不要默认 `line`，否则视觉不专业。

### 0.5 NCR vs Software Bug — ✅ 定位正确

| 维度 | Software Bug | Manufacturing NCR |
|------|-------------|-------------------|
| 触发 | 测试发现 / 用户上报 | 检验 NG / 产线异常 / 客户投诉 |
| 状态机 | New → Open → Fixed → Verified → Closed | Open → Containment → Investigation → **Disposition** → Corrective → Closed |
| 关键差异 | 无 | **Disposition（处置）**：返工/让步/报废/挑选/降级；影响库存、在制、已出货三段 |
| 关联实体 | 需求/任务/版本 | 批次/物料/SN/工单/检验记录 |
| 关闭标准 | 验证通过 | 永久对策验证 + 防止再发措施落地 |

**设计文档已经把 NCR 与 Bug 区分**：✅。但 `NcrStatus` 枚举建议补 "**待处置** / Disposition Pending"——这是 Bug 流程没有、NCR 独有的卡点（处置决定需要 QA/工艺/生产三方会签）。在 16 人日约束下可以简化，但**话术必须讲清"为什么 NCR 状态机比 Bug 复杂"**。

### 0.6 SIP / USL / LSL / OK-NG — ✅ 用法正确

- **SIP** = Standard Inspection Procedure / 制程检验标准程序
- **USL** = Upper Specification Limit（上限规格）
- **LSL** = Lower Specification Limit（下限规格）
- **判定**：LSL ≤ x ≤ USL → OK；x < LSL 或 x > USL → NG
- 设计文档已实现：✅
- **加分项**：制造业还有 **UCL/LCL**（控制图，控制限 ≠ 规格限）。可在 Seed Data 里给一个 `TestParam` 标 UCL/LCL，并在报表里展示"控制图 vs 规格图"的差别。这是低成本高区分度的演示数据。

### 0.7 AVL / NRND / EOL — ⚠️ 缺 LTB

| 状态 | 标准定义 | 设计文档 |
|------|---------|---------|
| AVL | Approved Vendor List，合格供应商 | ✅ `avl_status: AVL内/待认证/不合格`（注：内部 AVL 状态） |
| NRND | Not Recommended for New Design，**不推荐用于新设计**（不禁用，但有 EOL 风险） | ✅ `lifecycle: 量产/NRND停产预警/EOL已停产` |
| EOL | End of Life，已停产 | ✅ |
| **LTB** | **Last Time Buy，最后购买窗口** | ❌ **未实现** |
| **Obsolete** | 完全淘汰 | ❌ 未实现 |

**建议**：
- `lifecycle` 枚举调整为：`量产 / NRND / LTB / EOL`（4 态而非 3 态）
- 在 Seed Data 里至少有一条物料标 LTB，另一条标 EOL。展示 "DSL 筛选 `生命周期!=EOL and 生命周期!=LTB`" 的实际用法——这是演示叙事"为什么 DSL 过滤比写死下拉强"的活教材。
- 如果工期紧，宁可砍 DVT 子模块也要保这个种子数据。

### 0.8 WIP 限制 — ✅ 用法正确，但话术可补

- 来源：大野耐一 / TPS → Just-In-Time → Kanban → WIP 上限（Heijunka 平准化前置）
- 看板列 `wip_limit` 设计文档用法：✅
- **设计说明补强**：*"WIP 超限不只是 UI 提示——在 TPS 里这是 Andon（安东灯），触发产线停线。我们的看板用橙色列头 + Toast + 自动派单预警三个层次表达这个严重性。"*

---

## 1. Feature Landscape

### 1.1 Table Stakes — 制造业评审者"听到就过"，缺失则 demo 不可信

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| **产品型号 CRUD** | 试制必须有"产品"实体作为根 | LOW | 设计文档已规划 |
| **试制批次 + 阶段门 (EVT/DVT/PVT/MP)** | 8D/PPAP/FMEA 都挂在批次上 | LOW | ✅ 用法准确 |
| **测试工单 + 看板** | 试制排程的核心可视化 | MEDIUM-HIGH | 阻塞态 / WIP 是亮点（见 1.2） |
| **检验数据录入 + USL/LSL 自动判 OK/NG** | SIP 最基本动作 | MEDIUM | 动态 prop 路径校验是技术坎 |
| **附件上传与预览** | NCR/检验项必须挂图 | MEDIUM | 多态关联 + 孤儿治理是亮点 |
| **NCR 异常单 + 8D 主流程** | 8D 是行业入场券 | HIGH | 步骤合并建议见 0.2 |
| **鱼骨图 (5M1E)** | 8D-D4 标配可视化 | HIGH | 手写 SVG 是亮点 |
| **报告模板 + 生成 + 导出 PDF** | 试制结案必出报告 | MEDIUM | html/template + @media print |
| **Pareto 不良分布图** | QC 七大手法核心 | LOW-MEDIUM | 双轴 + 80% markLine |
| **物料字典 (含 AVL/生命周期)** | 选型基础 | MEDIUM | DSL 是亮点（见 1.2） |
| **批量导入 (Excel)** | 首启必导入历史 BOM | MEDIUM | SSE 实时进度是亮点 |

### 1.2 Differentiators — 演示差异化筹码

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| **`is_blocked` 正交于列状态** | 状态机不爆炸；任务在"测试中"被设备卡住可正确表达 | LOW | **演示第一话术** |
| **`is_terminal` 语义解耦** | 列可改名而报表不崩 | LOW | **演示第二话术** |
| **乐观更新 + 失败回滚** | 复杂交互的工程证据 | MEDIUM | 松手零延迟 |
| **整列重排 vs 中值法** | 有依据的权衡 | LOW | 写比较表比实现值钱 |
| **物料 DSL 表达式筛选** | "筛选 AVL 内且非 EOL 且封装 0603 的电阻" 一句话表达 | MEDIUM | 前端 tokenizer + 后端翻译为 SQL WHERE |
| **列方案保存复用** | 千人千面的工程师视角 | MEDIUM | "我的常用列"持久化 |
| **物料-供应商-替代料 ECharts 图谱** | 选型可视化 | MEDIUM | 力导向图 + 状态着色 |
| **鱼骨图手写 SVG** | 不套通用图模型；包体积小；可交互录入 | HIGH | 坐标解析计算 + 三级下钻 |
| **附件孤儿生命周期治理** | 做过产品的证据 | MEDIUM | temp→confirmed + 定时清理 |
| **NG → 一键生成 NCR（带上下文）** | 闭环叙事脊柱 | MEDIUM | 携带来源 record/batch/param |
| **调度引擎 + 自动出报告** | "模板 + 调度 + 报告" 一条链点亮 3 个 技术关键词 | MEDIUM | robfig/cron + 任务表 + 可视化 |
| **SSE 实时导入进度** | 工程深度证据 | MEDIUM | 流式解析 + 分批入库 |
| **Mock ERP/MES 同步设计** | 体现集成思维（不真对接） | LOW-MEDIUM | 配置页 + 同步日志 |

### 1.3 Anti-Features — 显式不构建（防范围蔓延 + 避免能力陷阱）

| Anti-Feature | Why Requested | Why Problematic | Alternative |
|--------------|---------------|-----------------|-------------|
| 完整 PPAP / APQP 流程 | "制造业 NPI 应该做" | PPAP 是汽车业 (IATF 16949) 专属，超出 16 人日且需要 PDM/PLM 集成 | 仅在报告模板里预留 PPAP 章节占位符 |
| 实时多人协作看板 (WebSocket) | "看起来高级" | 16 人日做不出来；非 技术关键词 | 单人 + 乐观更新足够 demo |
| FMEA 完整编辑器 | "8D-D7 提到 FMEA" | FMEA 是独立软件品类（SQFMEA, APIS IQ-FMEA） | 报告模板里引用 FMEA 文档附件，不做编辑器 |
| 完整 SPC 控制图模块 | "QC 七大手法" | SPC = 统计过程控制，需 Minitab 级实现 | 用一张控制图种子数据演示概念 |
| 移动端 | "现场扫码" | 16 人日无余量；产线 PC 端为主 | 设计文档已排除 |
| 多租户 / 组织树 | "中大型客户需要" | 单组织假设足够 demo | RBAC 角色枚举足够 |
| 国际化 i18n | "工程化标志" | 16 人日投入到翻译不划算；国内制造业为主 | 不做 |
| 真实 ERP/MES 对接 | "行业落地感" | 无真实系统；Mock 足够 | 设计文档已排除 |
| 公差分析 (Tolerance Stack-up) | "机械试制需要" | 与电子试制主线不符；复杂度高 | 不做 |
| ECAD/MCAD 集成 (Altium/Catia) | "BOM 来源" | 商业授权 + 解析复杂 | BOM 用 Excel 导入 |
| 自动 DOA 分析 | "自动判根因" | AI 模型训练成本 + 解释性差 | 人工 5Why + 鱼骨图 |
| 区块链溯源 | "防伪追溯" | 完全脱离演示叙事 | 不做 |

---

## 2. Feature Dependencies

```
产品型号
    └──requires──> 试制批次 (Batch)
                       └──requires──> 看板列 (BoardColumn)
                       └──requires──> 测试工单 (TestTask)
                                           └──requires──> 检验项字典 (TestParam)
                                           └──enhances──> 检验记录 (TestRecord + Items)
                                                                       ├──enhances──> 附件 (Attachment)
                                                                       └──enhances──> NG → NCR 一键生成
                                                                                                              └──enhances──> 8D D1–D7
                                                                                                                       ├──requires──> 鱼骨图 (5M1E)
                                                                                                                       └──enhances──> 报告模板 → Report
                                                                                                                                                  └──enhances──> 调度自动出报告
物料字典
    └──enhances──> 物料-供应商-替代料图谱
    └──enhances──> DSL 筛选 (AVL/EOL/LTB)

NCR 结案
    └──enhances──> 问题库 (Knowledge Base)
                            └──enhances──> 新建 NCR 时推荐相似案例

批量导入 (Excel BOM)
    └──requires──> 物料字典
    └──enhances──> SSE 进度

Mock ERP/MES
    └──conflicts──> 真实 ERP/MES（互斥；项目仅做 Mock）
```

### 2.1 Dependency Notes

- **看板 requires 批次**：批次是看板的容器；先有批次才能开看板。
- **NG → NCR requires 检验记录**：必须有 `verdict=NG` 才能触发。
- **8D requires NCR**：8D 是 NCR 的子流程，不能独立存在。
- **鱼骨图 requires 8D D4**：是 D4 的可视化产物，不是孤立组件。
- **报告 requires 模板 + 批次**：模板是参数化的，批次是数据源。
- **调度自动出报告 requires 报告模板 + 完工判定**：完工 = `is_terminal=true`，与列名解耦（设计亮点）。
- **物料图谱 requires 物料 + 供应商 + 替代料**：三实体联动。
- **DSL 筛选 conflicts 简单下拉**：实施时二选一，不要并存。

---

## 3. MVP Definition (16 人日约束)

### 3.1 Launch With — 主线闭环（断一环则 demo 失语）

> 这 8 项是**演示叙事的脊柱**，必须跑通且数据自洽。

- [x] 产品型号 + 试制批次 CRUD（含 EVT/DVT/PVT/MP 阶段门）
- [x] 看板（双层拖拽 + 阻塞 + WIP 告警 + 整列重排 + 乐观更新）
- [x] 检验项字典 + 动态检验表单 + USL/LSL 自动判 OK/NG
- [x] 附件（多态 + 孤儿治理 + 三类预览）
- [x] NG 一键生成 NCR + 8D D1–D7 主流程（鱼骨图 + 5Why）
- [x] 报告模板 + 套用生成 + 导出 PDF
- [x] 帕累托图（柱+累计折线+80% markLine）
- [x] RBAC + JWT + Swagger

### 3.2 Add After Main Loop — 主线点亮后的强化

- [x] 物料字典 + 虚拟滚动 + 列方案 + DSL 筛选
- [x] 物料-供应商-替代料 ECharts 图谱
- [x] 调度引擎 + 自动出报告 + ERP/MES Mock
- [x] Excel 批量导入 + SSE 进度
- [x] 问题库 + 历史相似案例推荐
- [x] NG 趋势 / 5M1E 分布 / 工单阶段分布报表

### 3.3 Future Consideration — v2+（本期不做）

- [ ] D0 紧急反应（独立步骤）
- [ ] D8 团队祝贺动画
- [ ] LTB 状态补全
- [ ] Disposition 三方会签子流程
- [ ] UCL/LCL 控制图（独立种子数据演示即可）
- [ ] PPAP 报告章节占位符
- [ ] FMEA 文档引用
- [ ] 多人实时协作（WebSocket）

---

## 4. Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| 看板（双层拖拽+阻塞+WIP） | HIGH | HIGH | **P0** |
| 动态检验表单（OK/NG 自动判） | HIGH | MEDIUM | **P0** |
| NCR + 8D（D1–D7） | HIGH | HIGH | **P0** |
| 鱼骨图 SVG | HIGH | HIGH | **P0** |
| 报告模板 + PDF 导出 | HIGH | MEDIUM | **P0** |
| 帕累托图 | HIGH | LOW | **P0** |
| RBAC + JWT | HIGH | LOW | **P0** |
| Swagger | MEDIUM | LOW | **P0** |
| 物料 DSL 筛选 | HIGH | MEDIUM | P1 |
| 物料图谱 ECharts | MEDIUM | MEDIUM | P1 |
| 附件孤儿治理 | MEDIUM | MEDIUM | P1 |
| 调度引擎 | MEDIUM | MEDIUM | P1 |
| Excel 批量导入 + SSE | MEDIUM | MEDIUM | P1 |
| Mock ERP/MES | LOW | LOW | P2 |
| 问题库相似推荐 | MEDIUM | MEDIUM | P2 |
| NG 趋势 / 5M1E 分布 | LOW | LOW | P2 |
| 列方案保存 | LOW | MEDIUM | P3 |

**P0 = 主线闭环；P1 = 主线之上的强化；P2 = 锦上添花；P3 = 工期宽裕再做**

---

## 5. Competitor Feature Analysis

> 注：竞争对手的实际痛点来自公开评测和社区帖子（Csdn/知乎/8dsoftware.com 等），**未做付费试用**，结论基于二手信息，置信度 MEDIUM。

| Feature | 禅道 (项目管理) | 明基逐鹿 / 蓝凌 (传统 QMS) | Jira-based QMS (e.g. eazyBI) | 本项目策略 |
|---------|----------------|---------------------------|-------------------------------|-----------|
| 看板 | 通用任务看板 | 流程审批为主，无敏捷看板 | 强 | 复用禅道范式 + 制造业特化（WIP/阻塞/阶段门） |
| 8D | 无 | 有，但通常 Word 模板 | 插件实现 | **手写 SVG 鱼骨 + 7 步合并** 是差异点 |
| USL/LSL 自动判 | 无 | 部分有但耦合在表单配置 | 无 | **字典 + 自动判 + NG 一键** 是核心叙事 |
| 物料库 | 无 | 有但笨重（重型 ERP 思维） | 无 | **DSL 筛选 + 图谱** 是亮点 |
| Pareto / QC 七工具 | 无 | 静态 BI 报表 | 需插件 | **80% markLine + 5M1E 分布** 是行业语言 |
| 实施周期 | 1 周 | 6 个月+ | 1 月 | 单二进制 = 演示即部署 |

### 5.1 实务痛点（来自 8dsoftware.com / ETQ 公开博客与社区帖）

| 痛点 | 在本项目中的应对 |
|------|----------------|
| 8D 报告 Word/Excel 流转，版本失控 | NCR + 8D 步骤内联，状态机强约束 |
| 纸质 8D 卡 / 检验单无法追溯 | 全部结构化 + 附件多态关联 |
| 鱼骨图画完无法回填根因字段 | 手写 SVG 同时是**可视化+表单**（点骨弹窗录入） |
| SPC/Minitab 重型工具 | 仅做 Pareto + 控制图种子演示 |
| 审批流复杂、实施周期长 | RBAC 角色枚举 + 状态机，不做工作流引擎 |
| Excel BOM 导入卡死 | SSE 流式 + 分批入库 + 失败行导出 |

---

## 6. 建议清单（基于本审计）

按 ROI 排序：

1. **【必改】** `lifecycle` 枚举增加 **LTB**（Last Time Buy），Seed Data 演示 "EOL/LTB 过滤" 实际用法。
2. **【建议改】** README 写明 "采用制造业常见的 **D1–D7 + 团队认可** 7 步核心，D0 通过 NCR 紧急度字段前置触发"——把"步骤数不对"的问题变成"我们有意简化"的主动叙事。
3. **【建议加】** NCR 状态机增加 `Pending Disposition` 一态（QA/工艺/生产三方会签卡点），即可讲"为什么 NCR 状态机比 Bug 复杂"。
4. **【建议加】** Seed Data 加一条带 UCL/LCL 的 TestParam（控制图种子），演示"SPC 控制限 ≠ 规格限"概念。**工期紧可砍**。
5. **【可选加】** D8 团队祝贺动画（成本极低、情绪价值高）：结案时弹团队成员名单 + 累计处理 NCR 数。
6. **【可选加】** 5M1E 在鱼骨图上展示"中骨/小骨"层级标签（不只是三级下钻）。

---

## Sources

- EVT/DVT/PVT/MP 定义与交付物：https://blog.csdn.net/weixin_30522183/article/details/97243199
- 8D D1–D8 完整步骤与 ICA/PCA：https://doc.mbalib.com/view/2f5502f05ba37fc9e67375f8944a72a7.html
- 8D QC 七工具整合：https://www.163.com/dy/article/JBODB63R0518WKOQ.html
- 5M1E 六大要素标准含义：https://baike.baidu.com/item/5M1E分析法/4791234
- 5M1E 分析角度：https://blog.csdn.net/wang163cang/article/details/146512325
- Pareto 80% 惯例：综合 ASQ / iSixSigma 公开材料
- 鱼骨图 / Ishikawa 起源：https://www.toolshero.com/problem-solving/fishbone-diagram-ishikawa/
- NCR / 8D 实务痛点：https://www.8dsoftware.com/blog/paper-plague-8d-complaint-handling-manufacturing/
- 8D 软件特性诉求：https://www.8dsoftware.com/blog/top-8d-report-software-features/
- AVL/NRND/EOL/LTB 定义：https://www.docin.com/p-2936231821.html
- SIP / USL / LSL 定义：https://www.youdao.com/w/eng/sipstandard_inspection_procedure/
- WIP / TPS / 大野耐一：https://baike.baidu.com/item/大野耐一/933935
- 不合格品处理流程：https://baike.baidu.com/item/不合格品/6069603
- 设计文档源：`.planning/PROJECT.md` 与 `docs/plans/2026-08-08-mfg-test-platform-design.md`

---

*Feature research for: 制造业试制/测试管理平台 (ProMgr)*
*Researched: 2026-08-08*
