# Phase 5: NCR/8D - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-08-08
**Phase:** 5-NCR/8D
**Areas discussed:** NCR 创建入口与上下文传递, 8D 步骤条解锁与进度语义, 鱼骨图 SVG 拓扑与交互模式, PendingDisposition 卡点 + D5/D6 流转

---

## NCR 创建入口与上下文传递

| Option | Description | Selected |
|--------|-------------|----------|
| 独立路由 + 预填 query（推荐） | 点击「生成异常单」跳到 `/ncrs/new?record=ID&item=ID`，URL 可分享、刷新可恢复、上下文清晰 | ✓ |
| Modal 弹窗创建 | TestRecord 详情直接弹 modal，提交后关闭 | |
| 侧拉 Drawer | 从右侧拉出 Drawer 创建表单，提交后留在原页 | |

**User's choice:** 独立路由 + 预填 query
**Notes:** D-step 表单重，modal 内嵌模态会越弹越深；路由 + 预填 URL 更适合 D1~D8 复杂表单展开。

| Option | Description | Selected |
|--------|-------------|----------|
| 自动带 5 项 + 手动补 5 项（推荐） | 自动：batch/task/record/defect_code/severity；手动：title/description/owner/due_at/reported_by | ✓ |
| 上下文全自动 + 只手填标题 | 全部从 NG 上下文推 | |
| 上下文只锁主键 + 其余全手动 | 只锁 batch/task/record，其余全手选 | |

**User's choice:** 自动带 5 项 + 手动补 5 项
**Notes:** 体现「业务人员判断」语义而非「全自动」。

| Option | Description | Selected |
|--------|-------------|----------|
| 跳到 NCR 详情/D1 入口（推荐） | 创建成功后路由跳转到 `/ncrs/:id` 默认 D1 | ✓ |
| 留在 NCR 创建页 | 连续选不同 NG 批量生成 | |
| 跳回 TestRecord 详情 | 看到「已生成异常单」badge | |

**User's choice:** 跳到 NCR 详情/D1 入口
**Notes:** 体验连续，符合「一键生成后立即开始 8D」叙事。

| Option | Description | Selected |
|--------|-------------|----------|
| 独立 NCR 列表页 + 详情可独立分享（推荐） | 新增 `/ncrs` 顶层页，NCR 详情走 `/ncrs/:id` | ✓ |
| 不独立顶层页，NCR 仅作子域 | NCR 走 BatchDetailView tab | |
| 两套入口同时提供 | 顶层 + 批次内 tab | |

**User's choice:** 独立 NCR 列表页 + 详情可独立分享
**Notes:** 与 Phase 4 Material 模式一致；Phase 7 问题库 ANLY-05 检索需要顶层入口。

---

## 8D 步骤条解锁与进度语义

| Option | Description | Selected |
|--------|-------------|----------|
| 垂直 stepper + 步骤页内嵌内容（推荐） | NCR 详情页顶部竖直 stepper，点中 D 在同页画下方表单 | ✓ |
| Element Plus Steps 水平顶栏 | 水平步骤条 + tab 切换 | |
| 独立子路由 + 侧栏导航 | 独立 `/ncrs/:id/d1` 到 `/d8` | |

**User's choice:** 垂直 stepper + 步骤页内嵌内容
**Notes:** 上下文不丢，D5/D6/D7 表单重时尤其需要。

| Option | Description | Selected |
|--------|-------------|----------|
| 严格锁步 + 后步可看只读（推荐） | 前序 D 未填完不可进下一 D，后序 D 可看只读 | ✓ |
| 软警告可跳但需手动勾「确认越序」 | 跳时弹警告但允许 | |
| 全部可并行填写 | 所有 D 同时填写 | |

**User's choice:** 严格锁步 + 后步可看只读
**Notes:** 命中 NCR-04 原文要求 + 设计说明「状态机防护」。

| Option | Description | Selected |
|--------|-------------|----------|
| D 完成 → 自动推 NcrStatus（推荐） | service 层自动改 status | |
| D 完成只填 ncr_steps 表，状态手动调 | D 完成仅写 ncr_steps，状态手动推进 | |
| D 完成 → 推荐状态，但保留手动覆盖 | D 完成弹「推荐推进至 X」按钮，用户决定 | ✓ |

**User's choice:** D 完成 → 推荐状态，但保留手动覆盖
**Notes:** 制造业实务中人是控制主体；service 推荐 + UI 按钮让用户决定，保留 audit trail。

| Option | Description | Selected |
|--------|-------------|----------|
| 各 D 必填字段集硬编码（推荐） | service 层 `RequiredFields[DStep]` map 硬编码每 D 必填集 | ✓ |
| 只验「该 D 步有提交」即可推进 | 每步只验 `Conclusion` 非空 | |
| D-step 完成 = 必填项 + 状态推进二者都达成 | 必填字段 + 手动勾「完成」 | |

**User's choice:** 各 D 必填字段集硬编码
**Notes:** 可校验、可演示讲；service 层决定不靠 UI。

---

## 鱼骨图 SVG 拓扑与交互模式

| Option | Description | Selected |
|--------|-------------|----------|
| 主脊水平 + 三骨上下错开 60°（推荐） | 经典鱼骨：上 3 骨（Man/Method/Measurement）下 3 骨（Machine/Material/Environment） | ✓ |
| 主脊垂直 + 六骨水平辐射 | 现代风格 | |
| 主脊水平 + 六骨全部在上 | 树状布局 | |

**User's choice:** 主脊水平 + 三骨上下错开 60°
**Notes:** 传统鱼骨标准布局，评审者一眼认出；坐标可解析计算。

| Option | Description | Selected |
|--------|-------------|----------|
| 点大骨弹 dialog + 内嵌多级子项（推荐） | 点中大骨弹 dialog 录中骨、再嵌小骨 | ✓ |
| 侧栏表单 + SVG 同步预图 | 右侧表单面板逐项录入 | |
| 点大骨弹 dialog + 侧栏列表 | SVG + 全骨列表双视图 | |

**User's choice:** 点大骨弹 dialog + 内嵌多级子项
**Notes:** 与 NCR-10 5Why 一致，可逐层追问。

| Option | Description | Selected |
|--------|-------------|----------|
| 鱼骨上勾选 + 多重高亮（推荐） | 每条原因有 checkbox，勾选后描边变粗 + 红 + 圆点 + ROOT CAUSE label | ✓ |
| 单选根因 + 高亮 | 只能勾一项 | |
| 根因高亮 + 计数 + 锁定进入 D5 | 高亮 + D-step 顶部计数 | |

**User's choice:** 鱼骨上勾选 + 多重高亮
**Notes:** 5M1E 实务是多根因场景；勾选 UX 与制造业习惯一致。

| Option | Description | Selected |
|--------|-------------|----------|
| 上限 50 节点 + 同骨可折叠（推荐） | NcrCause 总数 > 50 时隐藏提交按钮；每骨可展开/折叠 | ✓ |
| 不设上限，全量绘制 | 无限节点 | |
| 虚拟滚动 + 折叠二级 | 默认只画中骨，击中骨后展开小骨 | |

**User's choice:** 上限 50 节点 + 同骨可折叠
**Notes:** 与 Phase 4 D-24 关系图谱一致；5M1E 本该收敛。

---

## PendingDisposition 卡点 + D5/D6 流转

| Option | Description | Selected |
|--------|-------------|----------|
| 单人签核可推进（推荐） | 任意有 `ncr:approve` 权限的用户签核即可推进 | ✓ |
| 三个部门顺序签核 | QA + 工艺 + 生产任选其一 | |
| 多人任意一人签可推进 | 需 3 人中任意 2 人签 | |

**User's choice:** 单人签核可推进
**Notes:** v1 16 人日预算下实现成本可控；v2 可扩三方顺序签核。

| Option | Description | Selected |
|--------|-------------|----------|
| ncr.disposition 字段 + NCR表内「签核人/签核时间」（推荐） | disposition 字段已建，再加 signed_by_id / signed_at | ✓ |
| 新增 ncr_dispositions 表 | 一个 NCR 可多个决议 | |
| 决议与 NCR 完全解耦独立表 | NCR 表不动 | |

**User's choice:** ncr.disposition 字段 + NCR 表内「签核人/签核时间」
**Notes:** v1 不需重签；保留 disposition 字段 + 加 2 列。

| Option | Description | Selected |
|--------|-------------|----------|
| 三段 + 数量 + 处置（推荐） | 每段含件数 + 处置方式 + 生效时间 | ✓ |
| 只录总件数 | 三段总件数 + 总体处置 | |
| 三段不量化只选定性标签 | 是/否 + 状态标签 | |

**User's choice:** 三段 + 数量 + 处置
**Notes:** 与制造业 NCMR/MRB 表单对齐；可汇总到「全公司处置件数」。

| Option | Description | Selected |
|--------|-------------|----------|
| 只记录「新检验记录 ID」（推荐） | FK 到 TestRecord | ✓ |
| 只填说明文字 | 文字描述 + 可选附件 | |
| 多检验记录可加 + 文字描述 | 多 ID + 文字 | |

**User's choice:** 只记录「新检验记录 ID」
**Notes:** FK 可追、报表可联；v1 不需多对多。

---

## Claude's Discretion

- 鱼骨 SVG 的具体 path 算法（主脊长度自适应文字标签宽度）由前端实现决定
- D-step 表单字段细节（如 D3 ICA 三段是否提供「快速模板」按钮）
- 鱼骨图节点 ≤50 时是否需要折叠 / 全展开默认行为
- `ncr_steps` audit log 何时清理（v1 不清理，留作决策痕迹）
- `problem_library` 表的字段集（v1 最小集，Phase 7 可能扩）

## Deferred Ideas

- **三方顺序签核**（QA + 工艺 + 生产）：v2；本阶段单人签核（README 注明扩展点）。
- **8D 报告导出**（PDF / Word）：Phase 6 RPT-* 实现，鱼骨图 PNG 导出钩子已留。
- **鱼骨图模板预设**（如「焊接不良」预设 5 大类常见原因）：v2。
- **NCR 超时自动升级**（due_at 过 7 天自动通知 admin）：v2。
- **NCR 评论流**（小组成员讨论）：v2。
- **完整 SPC 控制图**（Xbar-R）：v2，本阶段 D6 只需 FK 关联 TestRecord。
- **多语言 NCR 模板**：v2；面向国内制造业，中文单语言。
- **NCR 全文检索**（FTS5）：Phase 7 问题库 ANLY-05 实现。
- **附件自动按 D-step 分组**：Phase 6 报告阶段可实现。