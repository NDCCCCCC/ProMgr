# Phase 5: NCR/8D - Context

**Gathered:** 2026-08-08
**Status:** Ready for planning
**Mode**: Vertical MVP（与 Phase 1/2/4 同模式）

## Phase Boundary

Phase 5 交付 NCR（Non-Conformance Report）+ 8D 主流程（NCR-01~14，14 项）：从 NG 检验项一键创建 NCR（带上下文），按 D1–D8 步骤逐步推进 8D 问题解决流程，含鱼骨图（5M1E 三级下钻 + 根因勾选）、5Why 追问、处置会签（PendingDisposition）卡点、ICA/PCA 三段影响范围、效果验证关联新检验记录、结案沉淀。本阶段是「质量闭环」的脊柱——把 NG 数据从 TestRecord 带到 D8 结案入问题库，承前启后到 Phase 6 报告与 Phase 7 帕累托。

Phase 1 已建 schema（`ncrs` / `ncr_steps` / `ncr_causes` / `ncr_team_members`），本阶段专注业务实现（service / handler / 前端组件 / 鱼骨 SVG 组件 / 8D 表单集）。**3 处 schema 例外增量**（详见 D-32/D-33/D-34），与 Phase 4 D-12 attachment 增 state 字段同类处理。

## Implementation Decisions

### NCR 创建入口与上下文传递（NCR-01/02）

- **D-01:** **独立路由 `/ncrs/new?record=ID&item=ID`**：点击 TestRecordItem 上「生成异常单」跳到此路由（Element Plus drawer / modal 都不合适——D-step 表单重，模态内嵌模态会越弹越深）。URL 可独立分享、刷新可恢复填写中状态、浏览器后退可放弃。命中 NCR-01「一键生成 + 携带上下文」要求。

- **D-02:** **独立顶层 `/ncrs` 列表页**：列表含 status / severity / defect / owner / batch 多维筛选 + 分页；NCR 详情走 `/ncrs/:id`。NCR 不挂在 BatchDetailView 的 tab 下（避免与 Phase 2 已有 4 tab 冲突）。命中 NCR-01「可独立访问」+ Phase 7 ANLY-05/06「问题库检索」铺垫。

- **D-03:** **NCR 创建表单字段分两档**：
  - 自动携带 5 项（不可改）：`batch_id` / `task_id` / `record_id` / `defect_code`（来自 TestRecordItem.DefectCode，UI 展示为不良分类字典的可读名）/ `severity`（默认 `major`，UI 可改）。
  - 手动补 5 项（必填或可选）：`title`（必填）/ `description`（可选）/ `owner_id`（默认当前 actor）/ `due_at`（可选，默认 = batch.DueAt - 7 天）/ `reported_by_id`（默认当前 actor，admin 可改指派人）。
  - 自动携带的语义：演示「一键」体验足够强；手动补的语义：业务判断留给人（严重度 / 谁负责 / 何时关闭），体现「业务不是全自动」的认知。

- **D-04:** **创建提交后路由跳转到 `/ncrs/:id`**：NCR 详情页默认 D-step 选择 D1（小组组建），状态机初始 `open`。避免「停在表单连续创建」（NCR 一键是带语境的，不适合连开多张）。

### 8D 步骤条 UI 与状态机推进（NCR-03/04/05/06/07/11/12/13/14）

- **D-05:** **垂直 stepper + 步骤页内嵌内容**：NCR 详情页左侧一列竖直 stepper（D1→D8 顺序排列，每项含图标 + 标题 + 完成时间 / 完成者），右侧主区域随 stepper 当前选中 D 渲染对应表单。后序 D 步骤可点开浏览（只读），但前序 D 未完成时不可保存修改。

- **D-06:** **严格锁步**：D1→D2→...→D8 必须按顺序完成。前序 D 的「必填字段集」（D-11 硬编码）未填齐时，下一 D 的表单提交按钮禁用 + tooltip「请先完成 D1」。后序 D 可「点开看」但 form 字段 `disabled`。

- **D-07:** **D-step 完成 → 推荐 NCR 状态推进，但保留手动覆盖**：
  - D1 完成 → 推荐 `containment`（围堵中）
  - D2 完成 → 仍是 `containment`（D2 是描述问题，不推进）
  - D3 完成 → 推荐 `pending_disposition`（进入会签卡点）
  - D4 完成 → 推荐 `corrective`（永久对策执行）
  - D5 完成 → 仍是 `corrective`
  - D6 完成 → 仍是 `corrective`
  - D7 完成 → 推荐 `closed`
  - D8 完成 → `closed` 不变（D8 即结案动作）
  - NCR 顶部「下一步状态」按钮：完成 D 后弹出「推荐推进至 [status]，是否应用？」用户可拒绝、保留手动控制权。

- **D-08:** **NCR 状态机反向允许**：admin 可在 NCR 详情页手动设置 status（例如从 `corrective` 退到 `investigation` 重做 D4），但需填写「退回原因」（写入 NCR Step 的 Content 字段），保留 audit trail。

- **D-09:** **NCR 6 态严格按字典序流转校验**：service 层 `TransitionStatus` 函数维护 `allowed[from] = []to` 列表（如 `open → [containment]`、`containment → [investigation, pending_disposition]`），非法跳转返 `ErrInvalidStatusTransition`（新增 Code，见 D-31）。

- **D-10:** **D1~D8 内容载体**：每 D 的用户填写内容存在 `ncr_steps` 表（已建）一行：
  - `Content` 字段：本步表单的主文本（5W2H / ICA / PCA / 预防措施等）
  - `Conclusion` 字段：本步的结论摘要（鱼骨图根因列表 / 处置决议 / 效果验证结论 等）
  - `CompletedAt` / `OwnerID` 字段：本步完成时间 + 完成者
  - 状态机推进的 audit 痕迹：每次 status 变化写一条 `ncr_steps` Content（如「[AUDIT] status: open → containment by admin at 2026-08-08」）。

- **D-11:** **D-step 必填字段集硬编码**（service 层 `RequiredFields[DStep]` map）：
  - **D1 成立小组**：≥1 个 `ncr_team_members` 行 + 至少 1 人 `RoleInD8 = "leader"`。
  - **D2 描述问题**：`title` 非空 + `description`（5W2H 字段）至少填 What/When/Where 三个。
  - **D3 临时对策 ICA**：`Content` 非空 + ICA 三段影响（库存/在制/已出货）每段至少 1 行（见 D-22）+ `due_at`（生效时间）非空。
  - **D4 根本原因**：≥1 个 `ncr_causes`（任意 category）+ ≥1 个 `is_root=true` 的根因 + ≥1 个 level=2 的 5Why 追问子项。
  - **D5 永久对策 PCA**：`Content` 非空 + 责任人 + 计划完成日。
  - **D6 效果验证**：`Conclusion` 非空 + `verification_record_id` 非空（FK 到 TestRecord，见 D-33）。
  - **D7 预防再发**：`Content` 非空 + ≥1 项 SOP/FMEA/控制计划措施（数组 JSON 存于 Content 末尾）。
  - **D8 结案**：`Conclusion` 非空 + 自动调 `ProblemLibrarySink`（D-30）写入问题库 + 设 `closed_at`。

### 鱼骨图 SVG 拓扑与交互模式（NCR-08/09/10）

- **D-12:** **手写 SVG 鱼骨图组件（Vue 3 `<script setup>` SFC）**，命名为 `FishboneDiagram.vue`：
  - **几何布局**：主脊水平（左→右），结果标签「结果 / Effect」在右端；六骨与主脊成 60° 角，**三骨上下错开**（上：Man / Method / Measurement；下：Machine / Material / Environment）。
  - **坐标计算**：以主脊中点 `(cx, cy)` 为基准，六骨端点坐标解析为 `(cx + L*cos(60° + i*60°), cy - L*sin(60° + i*60°))`（上骨 `sin` 取负，下骨取正），L 为主脊长度。每个 category 固定锚点（无重叠风险）。
  - **三级下钻**：每个大骨端点是个 hit-area，点击弹出 `<el-dialog>`：
    - 大骨录入：category 固定（点击的骨决定），`Content` 必填，level=1
    - 中骨（追问）：在 dialog 内嵌子列表，可逐项添加（`ParentID` 指向大骨），level=2
    - 小骨（追问的追问）：同一 dialog 可继续添加（`ParentID` 指向中骨），level=3+（无硬上限，但 level ≥4 给警告「5Why 通常不超过 5 层」）
  - **根因高亮**：每条 cause 在 SVG 上有 checkbox，勾选后该骨同时发生：a) 描边变粗 3px + 红（`--ansi-red-700`）；b) 末端填实心圆点；c) 显示「ROOT CAUSE」label（`<text>` 元素）。可多选（5M1E 实务是多根因场景）。

- **D-13:** **鱼骨图节点硬上限 50**（与 Phase 4 D-24 关系图谱一致）：`NcrCause` 总数 > 50 时，UI 隐藏提交按钮 + 提示「原因过多（当前 N），请先收拢（合并相似项或删除非根原因）」。service 层 `AddCause` 同样拒收，返 `ErrFishboneTooLarge`（Code 见 D-31）。

- **D-14:** **同骨可折叠**：每根大骨有展开/折叠 toggle（▼/▶），折叠时只显示该骨端点的根因标签（小标签数），不展开中骨/小骨。便于根因总数多时纵览全局。

- **D-15:** **鱼骨 SVG 与表单状态同步**：cause 数据由 Pinia `ncrStore.currentNcr.causes` 持有，添加/删除/勾选根因均走 service API（NCR cause CRUD），失败时本地 store 回滚到 pre-mutation 快照（沿用 Phase 2 D-11 模式）。

### D1 小组 / D5/D6 业务流转（NCR-05/06/07/11/12）

- **D-16:** **D1 小组组建**：`ncr_team_members` 表新增行（一个 NCR 可有多名成员，含一位 leader）。UI 走「选用户」下拉（从 `users` 表所有 admin / tester 选）+ 「角色」单选（研发 / 品质 / 工艺 / 生产）+ 「是否为 leader」单选。同一用户同一 NCR 不可重复（DB 唯一索引 `idx_ncr_team`）。

- **D-17:** **小组权限**：任何小组成员（含 leader）可编辑 NCR 后续步骤；非小组成员 + 非 admin 仅可看只读。`service.NcrDetail` 取 `actor.IsTeamMember` 决定字段是否禁用。

- **D-18:** **D3 ICA 三段影响范围（库存 / 在制 / 已出货）**：
  - **数据模型**：新增 `ncr_ica_scopes(id, ncr_id, segment ENUM('stock'|'wip'|'shipped'), qty INT, action ENUM('rework'|'rework_select'|'use_as_is'|'scrap'|'return'), effective_at TIMESTAMP, note TEXT)`（D-32 schema 增量）。
  - **必填校验**：D3 必填 = 三段每段至少 1 行（即 `len(ncr_ica_scopes WHERE ncr_id=?) ≥ 3` 且 3 个 segment 各有 1）。
  - **业务校验**：每段 `qty > 0`、`action != ''`、`effective_at` 不为空。`qty = 0` 时返 `ErrValidation`（提示「件数必须大于 0 或删除该段」）。

- **D-19:** **D5 PCA 可选库存影响**（不是必填）：D5 表单提供「PCA 措施」+「入库/在制处理」可选填，存同一张 `ncr_ica_scopes`（`segment = 'post_pca'`）以备查询。

- **D-20:** **D6 效果验证关联检验记录**：NCR 表加 `verification_record_id *uint` FK（D-33 schema 增量），UI 走 `<el-select>` 远程搜索 TestRecord（同批次 / 同 task 下的新记录），可选。`required_at = D6`（D-11 必填校验之一）。

- **D-21:** **D7 预防措施**：Content 字段存 JSON 数组（`[{"type": "sop", "name": "焊点检验 SOP v2.3", "owner": "...", "due": "..."}, ...]`），UI 用 `<el-table>` 录入，service 层用 `encoding/json` 解析。

### PendingDisposition 处置会签（NCR-03）

- **D-22:** **单人签核即可推进**：任何拥有 `ncr:approve` 权限码的用户（admin 自动有 / 品质角色可分配）在 NCR 上点「处置会签」按钮 → 弹 dialog 选处置决议（rework / repair / use_as_is / scrap / return / undecided 6 选 1）+ 签核意见 → 提交后 `ncr.disposition` 字段写入 + `signed_by_id` / `signed_at` 写入（D-34 schema 增量）+ 状态从 `pending_disposition` → `corrective`。

- **D-23:** **不强制三方会签**：v1 简化为单人签核（制造业实务中 QA/工艺/生产三方签核是高级特性，超出 16 人日预算）。README 注明「v1 单人签核，v2 可扩三方顺序签核」。

- **D-24:** **签核后不可撤销**：签核记录写入后，`signed_at` / `signed_by_id` 不可改；如需重签，需 admin 走「强制重置」并填理由（写入 `ncr_steps` Content 作为 audit）。

### 权限码矩阵（NCR 整体）

- **D-25:** **新增权限码**（写入 `permissions` + `role_permissions` seed）：
  - `ncr:read` → 全员（admin / tester / viewer）
  - `ncr:write` → admin + tester（小组成员或 admin）
  - `ncr:approve` → admin（处置会签，单人签核即可推进）
  - `ncr:team:write` → admin + tester（D1 小组组建）
  - `ncr:cause:write` → admin + tester（D4 鱼骨图原因 CRUD）
  - `ncr:close` → admin（D8 结案动作，admin 限定）
  - 合并语义沿用 Phase 2 D-17：`ncr:write` = `ncr:create + update`，避免 perm 矩阵爆炸。

- **D-26:** **数据级 ownership**：`tester` 角色发起 `ncr:write` 时，service 层校验：
  - `actor.IsTeamMember(ncr)`  OR  `actor.IsNcrReporter(ncr)`  OR  `actor.Role == admin`
  - 否则返 `ErrForbidden`。`viewer` 在路径层就被禁（路径层返 403）。
  - admin 不旁路 `ncr:approve` 路径级（admin 自动 perm），但需要 `ncr:approve` 才能签核。

### API 合约（NCR + 8D 子路由）

- **D-27:** **NCR 主路由**（全部插 `/api/v1` 组，append-only）：
  - `GET /ncrs?status=&severity=&defect=&owner=&batch=&page=` → 列表（带分页元）
  - `POST /ncrs` → 从 NG 创建（请求体：`{record_id, item_id, title, description?, owner_id?, due_at?, severity?}`，service 自动带 5 项）
  - `GET /ncrs/:id` → 详情（含 `causes` / `team_members` / `ica_scopes` / `steps` / `verification_record` 子资源）
  - `PATCH /ncrs/:id` → 改 title / description / owner / due_at / severity
  - `POST /ncrs/:id/transition` → 推进状态（请求体：`{to_status, reason?}`，admin 限定）
  - `POST /ncrs/:id/approve` → 处置会签（请求体：`{disposition, sign_note?}`）
  - `POST /ncrs/:id/close` → D8 结案（请求体：`{conclusion}`）
- **D-28:** **D-step 子路由**（每个 NCR 走「step key」）：
  - `PUT /ncrs/:id/steps/:step` → 写本步内容（请求体：`{content, conclusion?, owner_id?}`，service 按 D-11 校验必填）
  - `GET /ncrs/:id/steps` → 取全部 8 步（含 audit）
- **D-29:** **D4 鱼骨图 cause 子路由**：
  - `GET /ncrs/:id/causes` → 该 NCR 全部原因
  - `POST /ncrs/:id/causes` → 新增（请求体：`{category, content, parent_id?}`）
  - `PATCH /ncrs/:id/causes/:cid` → 改 content / is_root / sort_order
  - `DELETE /ncrs/:id/causes/:cid` → 删
  - `POST /ncrs/:id/causes/:cid/toggle-root` → 切换 is_root
- **D-30:** **问题库沉淀**（NCR-14）：
  - `POST /ncrs/:id/sink-to-library` → D8 完成时自动调，或 admin 手动调
  - service `ProblemLibrarySink(ctx, ncr)` 把 NCR 摘要（产品/批次/不良分类/根因/PCA）写入 `problem_library` 表（Phase 7 ANLY-05 用）
  - v1 表 schema 由 Phase 5 建（最小字段：`id, ncr_id, defect_code, severity, root_causes_json, pca_summary, created_at`），Phase 7 报表侧加全文检索索引

### 错误码 / 哨兵扩展

- **D-31:** **新增业务错误码**（在 `internal/service/errors.go` 既有 `CodeAttachmentTemp=10042` 之后 append）：
  - `CodeNcrNotFound = 10050`
  - `CodeNcrInvalidStatus = 10051`（状态机非法跳转）
  - `CodeNcrTeamEmpty = 10052`（D1 必填：至少 1 个小组成员）
  - `CodeNcrNoLeader = 10053`（D1 必填：至少 1 个 leader）
  - `CodeNcrNoRootCause = 10054`（D4 必填：≥1 个 is_root=true 原因）
  - `CodeNcrNoWhy5 = 10055`（D4 必填：≥1 个 level=2 子项）
  - `CodeNcrIcaMissingSegment = 10056`（D3 必填：三段每段至少 1 行）
  - `CodeNcrNoVerificationRecord = 10057`（D6 必填：verification_record_id 必填）
  - `CodeNcrFishboneTooLarge = 10058`（D4：NcrCause 总数 > 50）
  - `CodeNcrAlreadySigned = 10059`（处置会签已签核，不可重复）
  - 新 sentinel：`ErrNcrNotFound` / `ErrNcrInvalidStatus` / `ErrNcrFishboneTooLarge` 等，仿 Phase 4 04-02 `ErrAltCycle` 模式。

### Schema 例外增量（Phase 1 D-01 例外，本阶段 3 处新增字段）

- **D-32:** **新增 `ncr_ica_scopes` 表**（D-18 三段影响）：
  - 字段：`id, ncr_id, segment ENUM('stock'|'wip'|'shipped'|'post_pca'), qty INT NOT NULL, action ENUM, effective_at TIMESTAMP, note TEXT, created_at, updated_at`
  - 不引入到 BaseModel（含 `BaseModel.ID + CreatedAt + UpdatedAt`，沿用既有模式）
  - FK `ncr_id → ncrs.id ON DELETE RESTRICT`

- **D-33:** **NCR 表加 `verification_record_id *uint`**（D-20）：FK 到 `test_records.id`，gorm AutoMigrate 加列即可（glebarez/sqlite 支持 ADD COLUMN）。

- **D-34:** **NCR 表加 `signed_by_id *uint` + `signed_at *time.Time`**（D-22）：处置会签后写入。FK `signed_by_id → users.id`。

> 这 3 处 schema 增量与 Phase 1 D-01「不改表」原则的例外，理由：Phase 4 已有先例（Attachment 加 state/temp_until，Phase 4 D-12）。本阶段三处均为 NCR 子域内部增量，不影响其他表 / 其他 phase 的 DB 调用。

### 鱼骨 SVG 视觉语言（与 Phase 2 UI-SPEC 收敛）

- **D-35:** **颜色 token 沿用 `_tokens.css`**：根因高亮用 `--ansi-red-700`，大骨默认 `--copper-500`，中骨 `--steel-400`，小骨 `--steel-300`。文字标签用 `--ink-900`（沿用 Phase 2 02-03 视觉语言），不引入新变量。

- **D-36:** **鱼骨图响应式**：SVG `viewBox="0 0 1000 600"`，容器 CSS `max-width: 100%; height: auto`。节点 hit-area ≥ 24px（WCAG 2.5.8，与 Phase 2 02-03 一致）。

- **D-37:** **鱼骨图导出为 PNG**（可选，Phase 6 报告集成时使用）：用浏览器原生 `<canvas>` + `XMLSerializer` 把 SVG 转 PNG blob，提供「下载鱼骨图」按钮。

### 前端骨架

- **D-38:** **新增页面 / 组件**（路由顺序不影响 Phase 2/4）：
  - `/ncrs` → `NcrListView.vue`：多维筛选 + el-table 分页 + 「新建 NCR」按钮（可不依赖 NG 一键；admin 可手动开）
  - `/ncrs/new` → `NcrNewView.vue`：表单页（路由参数 `record` / `item` 可选）
  - `/ncrs/:id` → `NcrDetailView.vue`：左侧垂直 stepper + 右侧 D-step 表单 + 顶部状态机条 + 鱼骨图 Tab
  - `/ncrs/:id?d=D4` → 同详情页，D-step 路由 query 决定默认展示哪一步（深链接）
  - `/components/FishboneDiagram.vue` → 可复用 SFC，被 NcrDetailView 的 D4 表单区域引入
- **D-39:** **Pinia 新增 `ncrStore`**：持 `currentNcr`（含 causes / team_members / ica_scopes / steps）+ `availableTransitions`（server 给出可跳转态列表）+ `currentDStep`。`useNcr` composable 暴露 `addCause / toggleRoot / transition / approve / close` 等 action。

### 种子数据扩展

- **D-40:** **新增种子**：
  - 2 张演示 NCR：1 张 `open` 状态（D1 未填），1 张 `corrective` 状态（D1-D4 全填，可演示鱼骨图 + 5Why）
  - 第 1 张 NCR 关联现有 seed 批次（PRJ001-EVT-01）+ 现有工单
  - 第 2 张 NCR 的 causes 包含 6 类别全覆盖（man/machine/material/method/measurement/environment）+ 至少 1 个 5Why 子项
  - 第 2 张 NCR 的 team_members 包含 admin + tester1 + tester2，leader = admin

### Claude's Discretion

- 鱼骨 SVG 的具体 path 算法（主脊长度自适应文字标签宽度）由前端实现决定
- D-step 表单字段细节（如 D3 ICA 三段是否提供「快速模板」按钮）
- 鱼骨图节点 ≤50 时是否需要折叠 / 全展开默认行为
- `ncr_steps` audit log 何时清理（v1 不清理，留作决策痕迹）
- `problem_library` 表的字段集（v1 最小集，Phase 7 可能扩）

## Canonical References

Downstream agents MUST read these before planning or implementing.

### Project context
- `.planning/PROJECT.md` — 项目定位 / 核心价值（Quality Loop 完整闭环必须跑通）/ 16 人日预算 / 已锁决策（Phase 1 D-01 schema 一次建完 + Phase 4 物料关系 + Phase 2 看板乐观更新）
- `.planning/REQUIREMENTS.md` §异常单与 8D (NCR-01~14) — 14 项验收口径；§Core Loop — NCR 是 NG → 异常单 → 8D 根因 → 测试报告 → 问题库的脊柱一环
- `.planning/STATE.md` — Phase 1 架构不变量 6 项 + 已锁决策（D-01 schema 一次建完 / D-23 编号生成器 / 业务错误码 append-only / Service 禁 import gin）
- `.planning/ROADMAP.md` §Phase 5 — 成功标准 4 条 + 与 Phase 3 / 6 / 7 的依赖边（NCR 依赖 TestRecord NG → 报告引用 NCR → 帕累托拉 NCR 聚合）
- `.planning/phases/01-foundation/01-CONTEXT.md` — Phase 1 已锁决策全集（D-01~D-23），本阶段不重提
- `.planning/phases/02-board/02-CONTEXT.md` — Phase 2 决策 + 中间层模式（D-10~D-12 乐观更新 + 快照回滚 + D-17 RBAC 合并语义）
- `.planning/phases/04-materials/04-CONTEXT.md` — Phase 4 决策（D-12 attachment 增 state 字段的 schema 例外先例 + D-22 perm 矩阵 + D-23 API 合约 + D-27 错误码 append-only）

### Research
- `.planning/research/SUMMARY.md` §实施模式 — 阶段切分 / Phase 5 沿用 Phase 1 不变量 + Phase 4 错误码 append 模式
- `.planning/research/ARCHITECTURE.md` — 单二进制 / 分层意图 / Service 禁 import gin 不变量
- `.planning/research/STACK.md` — Vue 3.5 + Element Plus 2.10 + Pinia 2.3 版本矩阵
- `.planning/research/PITFALLS.md` §Vue 3 drag pitfalls — 鱼骨图 SVG 不涉及拖拽，但要警惕 SVG 节点 hit-area 与 Vue 重渲
- `.planning/research/FEATURES.md` §0.2 8D 步骤定义 / §0.3 5M1E / §0.5 NCR vs Software Bug — 行业语境（PendingDisposition / 5M1E 6 要素 / D5/D6 分立 / D8 双意）

### Authoritative design doc
- `docs/plans/2026-08-08-mfg-test-platform-design.md` §NCR 模块设计 — NCR 数据模型 / 状态机 / 8D 步骤 / 鱼骨图选型理由
- `internal/model/ncr.go` — Phase 1 已建 `Ncr` / `NcrStep` / `NcrCause` / `NcrTeamMember` 完整字段（**Phase 1 已交付**，本阶段不重写；D-32~D-34 是 schema 例外增量）
- `internal/model/test.go` — `TestRecord` / `TestRecordItem`（NCR 创建来源 INSP-07「NG 一键」依赖）
- `internal/model/dict.go` — `DictDefectCategory`（NCR-02 不良分类字典来源；D-03 自动带的 defect_code 解析）

### Existing implementation (Phase 1 + 2 + 4 已交付)
- `internal/handler/router.go` — 现有路由注册模板，本阶段仅 append NCR 路由
- `internal/handler/api.go` + `api_error.go` — 信封体 `OK(c, data)` / `Fail(c, code, msg)` 复用
- `internal/service/errors.go` — 业务错误码追加点（D-31 新增 10 个码）
- `internal/service/{auth,product,batch,board,material,attachment,columnscheme}/` — 三层分层 + `ErrForbidden` 哨兵模式可复用；新 `ncr` / `problem_library` 子包沿用
- `internal/middleware/{actor_gin,jwt,rbac}.go` — `RequirePerm(c, "x:y")` 中间件 + Actor ctx 注入；本阶段新增 6 个 perm（D-25）
- `internal/db/migrate.go` — GORM AutoMigrate 列表；本阶段新增 `NcrIcaScope` 模型
- `web/src/views/BatchDetailView.vue` — Tab 拆分组件模式可复用（NCR 详情也走类似左侧 stepper + 右侧表单）
- `web/src/router/` + `web/src/directives/v-perm.ts` — `v-perm` 已注册；本阶段 NCR 路由 meta.perm 直接用
- `web/src/api/{client,interceptors}.ts` — axios 拦截器已配置 Bearer / 401 / 非 0 code 弹 toast
- `web/src/stores/{auth,board,material,columnScheme}.ts` — Pinia store setup 语法模式可复用（ncrStore 沿用）
- `web/src/assets/tokens.css`（Phase 2 02-03 视觉收敛） — 鱼骨图用 `--ansi-red-700` / `--copper-500` / `--steel-400` / `--steel-300` / `--ink-900` 等既有变量

## Existing Code Insights

### Reusable Assets
- **`Ncr` / `NcrStep` / `NcrCause` / `NcrTeamMember` 模型**（Phase 1 已建）：本阶段 service 直接调用，不重写。
- **`CauseCategory` 6 常量**（man/machine/material/method/measurement/environment）：鱼骨图组件直接遍历 `AllCauseCategories` 渲染六骨。
- **`NcrStatus` 6 态枚举**：D-07 状态推进映射、D-09 非法跳转校验直接用。
- **`NcrDisposition` 6 处置决议**：D-22 处置会签 dialog 选项直接遍历。
- **`DStep` D1~D8 枚举**：D-11 必填字段集 `RequiredFields` map key 直接用。
- **种子 helper（Phase 1 D-21 幂等插入）**：D-40 新增 2 张 NCR 种子沿用相同模式。
- **状态机 append-only 错误码模式**（Phase 4 D-27）：本阶段 10 个新码（D-31）继续在 `CodeAttachmentTemp=10042` 后追加。
- **鱼骨 SVG 几何常量**：主脊长度 L = 600（主脊从 x=200 到 x=800），六骨与主脊 60° 交角，端点偏移 dy = L/2 * sin(60°) ≈ 260。颜色 token 沿用既有 `_tokens.css`。

### Established Patterns
- **三层分层**：handler (参数校验 + 信封) / service (业务 + Actor 判权) / model (GORM)。Service 必须不 import gin/net/http（CI grep gate）；本阶段新 service 一律不引。
- **Actor 注入 ctx**：service 方法统一收 `ctx context.Context`；权限 / ownership 校 `actor.FromCtx(ctx)`。
- **乐观更新 + 快照回滚**（Phase 2 D-11 模式）：鱼骨图 cause CRUD 沿用 `ncrStore.beginCauseMutation` + 服务端失败回滚。
- **业务错误哨兵**：本阶段新增 10 个 sentinel，定义在 `internal/service/ncr/errors.go`。
- **路由注册顺序**：API → Swagger → `/uploads` → `/assets` → NoRoute（架构不变量 #5），NCR 新路由 append 在 v1 组内。
- **schema 例外增量**（Phase 4 D-12 先例）：本阶段 3 处字段新增（D-32~D-34）写在 NCR 表迁移说明里，README 加「NCR 模块 schema 增量」一行。

### Integration Points
- **路由**：`internal/handler/router.go` v1 组 append NCR 路由（D-27~D-30）。
- **附件**：`Attachment.BizTypeNCR = "ncr"` 常量复用 Phase 1 已建（Phase 1 已预留）；本阶段 NCR 创建 / D-step 表单可挂附件（沿用 Phase 4 ConfirmBatch 模式）。
- **鱼骨图 SVG 与 ECharts 的关系**：鱼骨图**手写 SVG**（不套 ECharts，沿用 Phase 1 已锁决策），ECharts 仅用于 Phase 7 的 5M1E 分布报表。
- **JWT / 守卫**：NCR 详情页与上传文件下载同样走 `/uploads` JWT 守卫（Phase 4 T-INFODISC）；NCR 详情可挂附件（biz_type=ncr）预览。
- **种子合并**：D-40 NCR 种子在 `internal/db/seed.go` 追加，与现有 Phase 1/4 种子一起按幂等插入。

## Specific Ideas

- **演示叙事开场（NCR）**：admin 登录 → 进 TestRecord 详情 → 看到 NG 行 → 点「生成异常单」 → 跳 `/ncrs/new?record=2&item=5` → 5 项自动带 + 手动补 title / owner / due_at → 提交 → 跳 `/ncrs/3` → 默认显示 D1 小组组建 → 选 admin + tester1 + tester2，leader=admin → 提交 D1 → 顶部弹出「推荐推进至 containment」 → 应用 → 状态变 containment → 演示状态机 + D-step 联动。
- **演示鱼骨图**：进 D4 → 看鱼骨图（手写 SVG）→ 点「机」骨 → 弹 dialog 录入「主轴磨损」 → 添加中骨「润滑不足」 → 添加小骨「维护周期未按时」 → 勾选「主轴磨损」为根因 → 该骨描边变粗变红 → 多根因勾选演示完成 → 提交 D4 → 推荐推进至 corrective。
- **演示处置会签**：进 D3 → 录入 ICA 三段影响（库存 10 件返工 / 在制 5 件挑选 / 已出货 3 件让步接收）→ 提交 D3 → 推荐推进至 pending_disposition → 应用 → 顶部出现「处置会签」按钮（admin 限定）→ 点 → 选「rework」+ 签核意见 → 提交 → 状态变 corrective + signed_by / signed_at 写入 → 演示 PendingDisposition 单人签核。
- **演示 D6 关联新检验记录**：进 D6 → 「效果验证记录」下拉选同批次新 TestRecord → 填结论「重新检验 50 件全部 OK」 → 提交 D6 → 演示 FK 关联 + 跨表引用。
- **演示 D8 结案沉淀**：进 D7 → 录 SOP 更新 / FMEA 更新 / 控制计划更新各一项 → 提交 D7 → 推荐推进至 closed → 应用 → 进 D8 → 填结案总结 → 提交 → 自动调 `ProblemLibrarySink` → 问题库多 1 条 → 状态 closed + closed_at 写入 → 演示「结案沉淀到问题库」。
- **演示切角色**：登录 tester → 进 NCR 详情 → D-step 提交按钮变为「只读」（非小组成员）→ 直调 PATCH /ncrs/:id 返 403 → 演示 ownership 校验。
- **设计说明关键代码定位**：
  - 鱼骨图坐标算法 → `web/src/components/FishboneDiagram.vue:computeLayout()`（60° 解析计算）
  - 鱼骨图组件 → `web/src/components/FishboneDiagram.vue`
  - D-step 必填校验 → `internal/service/ncr/required.go:RequiredFields[DStep]`
  - 状态机推进 + 非法跳转校验 → `internal/service/ncr/transition.go:TransitionStatus()`
  - 处置会签 → `internal/service/ncr/approve.go:Sign()`
  - ICA 三段影响 → `internal/service/ncr/ica_scope.go:ListScopes()` / `AddScope()`
  - 问题库沉淀 → `internal/service/ncr/problem_sink.go:SinkToLibrary()`
  - 根因高亮 → `web/src/components/FishboneDiagram.vue:highlightRootCause()`

## Deferred Ideas

- **三方顺序签核**（QA + 工艺 + 生产）：v2；本阶段单人签核（README 注明扩展点）。
- **8D 报告导出**（PDF / Word）：Phase 6 RPT-* 实现，鱼骨图 PNG 导出钩子（D-37 已留）。
- **鱼骨图模板预设**（如「焊接不良」预设 5 大类常见原因）：v2；本阶段手录。
- **NCR 超时自动升级**（due_at 过 7 天自动通知 admin）：v2。
- **NCR 评论流**（小组成员讨论）：v2。
- **完整 SPC 控制图**（Xbar-R）：v2，本阶段 D6 只需 FK 关联 TestRecord。
- **多语言 NCR 模板**（中英双语切换）：面向国内制造业，中文单语言。
- **NCR 全文检索**（FTS5）：Phase 7 问题库 ANLY-05 实现，本阶段 `problem_library` 表留字段。
- **附件自动按 D-step 分组**：Phase 6 报告阶段可实现「D3 ICA 附件」「D4 鱼骨图附件」自动归档，本阶段仅用 `biz_type=ncr + biz_id=ncr.id` 平铺。

---

*Phase: 5-NCR/8D*
*Context gathered: 2026-08-08*