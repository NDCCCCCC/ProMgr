# Phase 5: NCR/8D - Research

**Researched:** 2026-08-08
**Domain:** Non-Conformance Report (NCR) + 8D 问题解决流程 + 手写 SVG 鱼骨图 + 5M1E 三级下钻 + 5Why + 处置会签 + 问题库沉淀
**Confidence:** **MEDIUM-HIGH**

- **HIGH** on: established Phase 1/2/3/4 patterns (layering, RBAC, envelope, route order, BaseModel, attachment polymorphic model, snapshot rollback, Append-only error codes), 22-endpoint shape mirroring Phase 2 board handler (1:1), Pinia `begin/commit/rollback` from board store, dict 字典已建好 (`DictDefectCategory`), seed 模式 幂等.
- **MEDIUM** on: GORM `AutoMigrate` ALTER TABLE ADD COLUMN with `*uint` + `*time.Time` + new table `ncr_ica_scopes` 是否同时支持 (**needs verification** at first migrate run), Vue 3 `<script setup>` SVG 集成 `viewBox` 自适应算法 (坐标公式需 spike 验证), Element Plus `el-select` 远程搜索 TestRecord 同批次联动, XMLSerializer SVG → PNG blob 的浏览器兼容性.
- **LOW** on: 鱼骨图根因勾选 SVG 重渲边界 (state 变更触发 vs 整图重渲), WCAG 2.5.8 hit-area ≥24px 跨浏览器命中测试 (仅参考 Phase 2 02-03 已落地模式).

**Primary recommendation:** Build a 3-wave execute plan (NCR 主体 + 状态机/8D 步骤 + 处置会签/鱼骨图/问题库), 每 wave append-only 到既有文件. 复用 Phase 1/2/3/4 的所有不变量: service 纯 Go (不引 gin/net/http), 三层分层 + Actor ctx, append-only 错误码 (10050~10059 段), RBAC 双端校验 (路径级 RequirePerm + service-level ownership), Attachment 扁平 biz_type + biz_id, ConfirmBatchTx 单事务 (Phase 4 已落地模式), Pinia snapshot begin/commit/rollback (Phase 2 board store 已建). **0 新增依赖**——所有库 (Vue 3.5, Element Plus 2.10, Pinia 2.3, Gin, GORM) 已在 Phase 1 锁版; 鱼骨图手写 SVG (D-12) + XMLSerializer 转 PNG 是浏览器原生 API, 无需新 npm 包.

---

<user_constraints>

## User Constraints (from 05-CONTEXT.md)

### Locked Decisions (verbatim, do not re-litigate)

| # | Decision | Source |
|---|----------|--------|
| D-01 | **独立路由 `/ncrs/new?record=ID&item=ID`**: 点击 TestRecordItem 上「生成异常单」跳到此路由; URL 可独立分享, 刷新可恢复填写中状态, 浏览器后退可放弃 | CONTEXT §NCR 创建入口 |
| D-02 | **独立顶层 `/ncrs` 列表页**: 含 status / severity / defect / owner / batch 多维筛选 + 分页; NCR 详情走 `/ncrs/:id`; 不挂 BatchDetailView tab | CONTEXT §NCR 创建入口 |
| D-03 | **NCR 创建表单字段分两档**: 自动携带 5 项 (不可改) `batch_id/task_id/record_id/defect_code/severity`; 手动补 5 项 (必填或可选) `title/description/owner_id/due_at/reported_by_id` | CONTEXT §NCR 创建入口 |
| D-04 | **创建提交后路由跳转到 `/ncrs/:id`**: 详情页默认 D-step 选择 D1, 状态机初始 `open`; 避免「停在表单连续创建」 | CONTEXT §NCR 创建入口 |
| D-05 | **垂直 stepper + 步骤页内嵌内容**: 详情页左侧一列竖直 stepper (D1→D8), 右侧主区域随 stepper 当前选中 D 渲染对应表单; 后序 D 可点开浏览 (只读), 前序 D 未完成时不可保存修改 | CONTEXT §8D 步骤条 |
| D-06 | **严格锁步**: D1→D2→...→D8 必须按顺序完成; 前序 D 的「必填字段集」(D-11) 未填齐时, 下一 D 的表单提交按钮禁用 + tooltip「请先完成 D1」; 后序 D 可「点开看」但 form 字段 `disabled` | CONTEXT §8D 步骤条 |
| D-07 | **D-step 完成 → 推荐 NCR 状态推进, 但保留手动覆盖**: D1 完成 → `containment`; D2 → 仍 `containment`; D3 → `pending_disposition`; D4 → `corrective`; D5 → 仍 `corrective`; D6 → 仍 `corrective`; D7 → `closed`; D8 → `closed` 不变; 顶部「下一步状态」按钮: 完成 D 后弹出「推荐推进至 [status], 是否应用?」 | CONTEXT §8D 步骤条 |
| D-08 | **NCR 状态机反向允许**: admin 可手动设置 status (如 `corrective` 退到 `investigation` 重做 D4), 需填写「退回原因」(写入 NCR Step 的 Content 字段), 保留 audit trail | CONTEXT §8D 步骤条 |
| D-09 | **NCR 6 态严格按字典序流转校验**: service 层 `TransitionStatus` 函数维护 `allowed[from] = []to` 列表, 非法跳转返 `ErrInvalidStatusTransition` (新增 Code, 见 D-31) | CONTEXT §8D 步骤条 |
| D-10 | **D1~D8 内容载体**: 每 D 的用户填写内容存在 `ncr_steps` 表 (已建) 一行: `Content` (本步表单主文本) + `Conclusion` (本步结论摘要) + `CompletedAt` + `OwnerID`; 状态机推进 audit 痕迹: 每次 status 变化写一条 `ncr_steps` Content | CONTEXT §8D 步骤条 |
| D-11 | **D-step 必填字段集硬编码** (service 层 `RequiredFields[DStep]` map): D1 ≥1 成员 + ≥1 leader; D2 title + 5W2H (What/When/Where); D3 ICA 三段每段 ≥1 行 + due_at; D4 ≥1 cause + ≥1 is_root + ≥1 level=2 5Why; D5 Content + owner + due_at; D6 Conclusion + verification_record_id; D7 Content + ≥1 SOP/FMEA/CP 措施 JSON; D8 Conclusion + 自动 `ProblemLibrarySink` + closed_at | CONTEXT §8D 步骤条 |
| D-12 | **手写 SVG 鱼骨图组件 (Vue 3 `<script setup>` SFC)**: 主脊水平, 六骨 60° 交角, 三骨上下错开 (上: Man/Method/Measurement; 下: Machine/Material/Environment); 坐标算法: `(cx + L*cos(60° + i*60°), cy ± L*sin(60° + i*60°))`; 三级下钻 dialog; 根因勾选 SVG 重绘策略: state 变更触发 `<g class="root-cause">` 切换而非整图重渲 | CONTEXT §鱼骨图 |
| D-13 | **鱼骨图节点硬上限 50** (与 Phase 4 D-24 关系图谱一致): `NcrCause` 总数 > 50 时, UI 隐藏提交按钮 + 提示; service 层 `AddCause` 同样拒收, 返 `ErrFishboneTooLarge` | CONTEXT §鱼骨图 |
| D-14 | **同骨可折叠**: 每根大骨有展开/折叠 toggle (▼/▶), 折叠时只显示该骨端点的根因标签, 不展开中骨/小骨 | CONTEXT §鱼骨图 |
| D-15 | **鱼骨 SVG 与表单状态同步**: cause 数据由 Pinia `ncrStore.currentNcr.causes` 持有, 添加/删除/勾选根因均走 service API (NCR cause CRUD), 失败时本地 store 回滚到 pre-mutation 快照 (沿用 Phase 2 D-11 模式) | CONTEXT §鱼骨图 |
| D-16 | **D1 小组组建**: `ncr_team_members` 表新增行 (一个 NCR 可有多名成员, 含一位 leader); UI 走「选用户」下拉 + 「角色」单选 + 「是否为 leader」单选; 同一用户同一 NCR 不可重复 (DB 唯一索引 `idx_ncr_team`) | CONTEXT §D1 小组 |
| D-17 | **小组权限**: 任何小组成员 (含 leader) 可编辑 NCR 后续步骤; 非小组成员 + 非 admin 仅可看只读; `service.NcrDetail` 取 `actor.IsTeamMember` 决定字段是否禁用 | CONTEXT §D1 小组 |
| D-18 | **D3 ICA 三段影响范围 (库存 / 在制 / 已出货)**: 新增 `ncr_ica_scopes` 表 (D-32 schema 增量); 必填校验: 三段每段 ≥1 行 (`len(ncr_ica_scopes WHERE ncr_id=?) ≥ 3` 且 3 个 segment 各有 1); 业务校验: 每段 `qty > 0`, `action != ''`, `effective_at` 非空 | CONTEXT §D3 ICA |
| D-19 | **D5 PCA 可选库存影响** (不是必填): D5 表单提供「PCA 措施」+「入库/在制处理」可选填, 存同一张 `ncr_ica_scopes` (`segment = 'post_pca'`) | CONTEXT §D5 PCA |
| D-20 | **D6 效果验证关联检验记录**: NCR 表加 `verification_record_id *uint` FK (D-33 schema 增量); UI 走 `<el-select>` 远程搜索 TestRecord; `required_at = D6` | CONTEXT §D6 验证 |
| D-21 | **D7 预防措施**: Content 字段存 JSON 数组 (`[{"type": "sop", "name": "...", "owner": "...", "due": "..."}, ...]`); UI 用 `<el-table>` 录入, service 层用 `encoding/json` 解析 | CONTEXT §D7 预防 |
| D-22 | **单人签核即可推进**: 任何拥有 `ncr:approve` 权限码的用户 (admin 自动有 / 品质角色可分配) 在 NCR 上点「处置会签」按钮 → 弹 dialog 选处置决议 (rework/repair/use_as_is/scrap/return/undecided 6 选 1) + 签核意见 → 提交后 `ncr.disposition` 字段写入 + `signed_by_id` / `signed_at` 写入 (D-34 schema 增量) + 状态从 `pending_disposition` → `corrective` | CONTEXT §PendingDisposition |
| D-23 | **不强制三方会签**: v1 简化为单人签核 (制造业实务中 QA/工艺/生产三方签核是高级特性, 超出 16 人日预算); README 注明「v1 单人签核, v2 可扩三方顺序签核」 | CONTEXT §PendingDisposition |
| D-24 | **签核后不可撤销**: 签核记录写入后, `signed_at` / `signed_by_id` 不可改; 如需重签, 需 admin 走「强制重置」并填理由 (写入 `ncr_steps` Content 作为 audit) | CONTEXT §PendingDisposition |
| D-25 | **新增权限码** (写入 `permissions` + `role_permissions` seed): `ncr:read` (全员), `ncr:write` (admin + tester), `ncr:approve` (admin), `ncr:team:write` (admin + tester), `ncr:cause:write` (admin + tester), `ncr:close` (admin); 合并语义沿用 Phase 2 D-17: `ncr:write` = `ncr:create + update` | CONTEXT §权限码 |
| D-26 | **数据级 ownership**: `tester` 角色发起 `ncr:write` 时, service 层校验: `actor.IsTeamMember(ncr)` OR `actor.IsNcrReporter(ncr)` OR `actor.Role == admin`, 否则返 `ErrForbidden`; `viewer` 在路径层就被禁; admin 不旁路 `ncr:approve` | CONTEXT §权限码 |
| D-27 | **NCR 主路由** (全部插 `/api/v1` 组, append-only): `GET /ncrs` (列表), `POST /ncrs` (从 NG 创建), `GET /ncrs/:id` (详情含子资源), `PATCH /ncrs/:id` (改 title/description/owner/due_at/severity), `POST /ncrs/:id/transition` (推进状态, admin), `POST /ncrs/:id/approve` (处置会签), `POST /ncrs/:id/close` (D8 结案) | CONTEXT §API |
| D-28 | **D-step 子路由** (每个 NCR 走「step key」): `PUT /ncrs/:id/steps/:step` (写本步内容), `GET /ncrs/:id/steps` (取全部 8 步含 audit) | CONTEXT §API |
| D-29 | **D4 鱼骨图 cause 子路由**: `GET /ncrs/:id/causes`, `POST /ncrs/:id/causes`, `PATCH /ncrs/:id/causes/:cid` (改 content/is_root/sort_order), `DELETE /ncrs/:id/causes/:cid`, `POST /ncrs/:id/causes/:cid/toggle-root` | CONTEXT §API |
| D-30 | **问题库沉淀** (NCR-14): `POST /ncrs/:id/sink-to-library` (D8 完成时自动调, 或 admin 手动调); service `ProblemLibrarySink(ctx, ncr)` 把 NCR 摘要 (产品/批次/不良分类/根因/PCA) 写入 `problem_library` 表 (Phase 7 ANLY-05 用); v1 表 schema 由 Phase 5 建 (最小字段: `id, ncr_id, defect_code, severity, root_causes_json, pca_summary, created_at`), Phase 7 报表侧加全文检索索引 | CONTEXT §API |
| D-31 | **新增业务错误码** (在 `internal/service/errors.go` 既有 `CodeAttachmentTemp=10042` 之后 append): `CodeNcrNotFound=10050`, `CodeNcrInvalidStatus=10051`, `CodeNcrTeamEmpty=10052`, `CodeNcrNoLeader=10053`, `CodeNcrNoRootCause=10054`, `CodeNcrNoWhy5=10055`, `CodeNcrIcaMissingSegment=10056`, `CodeNcrNoVerificationRecord=10057`, `CodeNcrFishboneTooLarge=10058`, `CodeNcrAlreadySigned=10059` | CONTEXT §错误码 |
| D-32 | **新增 `ncr_ica_scopes` 表** (D-18 三段影响): 字段 `id, ncr_id, segment ENUM('stock'|'wip'|'shipped'|'post_pca'), qty INT NOT NULL, action ENUM, effective_at TIMESTAMP, note TEXT, created_at, updated_at`; **不引入到 BaseModel** (含 `BaseModel.ID + CreatedAt + UpdatedAt`, 沿用既有模式); FK `ncr_id → ncrs.id ON DELETE RESTRICT` | CONTEXT §Schema |
| D-33 | **NCR 表加 `verification_record_id *uint`** (D-20): FK 到 `test_records.id`, gorm AutoMigrate 加列即可 (glebarez/sqlite 支持 ADD COLUMN) | CONTEXT §Schema |
| D-34 | **NCR 表加 `signed_by_id *uint` + `signed_at *time.Time`** (D-22): 处置会签后写入; FK `signed_by_id → users.id` | CONTEXT §Schema |
| D-35 | **颜色 token 沿用 `_tokens.css`**: 根因高亮用 `--ansi-red-700`, 大骨默认 `--copper-500`, 中骨 `--steel-400`, 小骨 `--steel-300`; 文字标签用 `--ink-900` (沿用 Phase 2 02-03 视觉语言), 不引入新变量 | CONTEXT §视觉 |
| D-36 | **鱼骨图响应式**: SVG `viewBox=\"0 0 1000 600\"`, 容器 CSS `max-width: 100%; height: auto`; 节点 hit-area ≥ 24px (WCAG 2.5.8, 与 Phase 2 02-03 一致) | CONTEXT §视觉 |
| D-37 | **鱼骨图导出为 PNG** (可选, Phase 6 报告集成时使用): 用浏览器原生 `<canvas>` + `XMLSerializer` 把 SVG 转 PNG blob, 提供「下载鱼骨图」按钮 | CONTEXT §视觉 |
| D-38 | **新增页面 / 组件** (路由顺序不影响 Phase 2/4): `/ncrs` → `NcrListView.vue` (多维筛选 + el-table 分页 + 「新建 NCR」按钮); `/ncrs/new` → `NcrNewView.vue` (表单页, 路由参数 `record` / `item` 可选); `/ncrs/:id` → `NcrDetailView.vue` (左侧垂直 stepper + 右侧 D-step 表单 + 顶部状态机条 + 鱼骨图 Tab); `/components/FishboneDiagram.vue` → 可复用 SFC | CONTEXT §前端骨架 |
| D-39 | **Pinia 新增 `ncrStore`**: 持 `currentNcr` (含 causes / team_members / ica_scopes / steps) + `availableTransitions` (server 给出可跳转态列表) + `currentDStep`; `useNcr` composable 暴露 `addCause / toggleRoot / transition / approve / close` 等 action | CONTEXT §前端骨架 |
| D-40 | **新增种子**: 2 张演示 NCR: 1 张 `open` 状态 (D1 未填), 1 张 `corrective` 状态 (D1-D4 全填, 可演示鱼骨图 + 5Why); 第 1 张 NCR 关联现有 seed 批次 (PRJ001-EVT-01) + 现有工单; 第 2 张 NCR 的 causes 包含 6 类别全覆盖 + 至少 1 个 5Why 子项; 第 2 张 NCR 的 team_members 包含 admin + tester1 + tester2, leader = admin | CONTEXT §种子 |

### Claude's Discretion (planner / executor 自行决定)

- 鱼骨 SVG 的具体 path 算法 (主脊长度自适应文字标签宽度) 由前端实现决定
- D-step 表单字段细节 (如 D3 ICA 三段是否提供「快速模板」按钮)
- 鱼骨图节点 ≤50 时是否需要折叠 / 全展开默认行为
- `ncr_steps` audit log 何时清理 (v1 不清理, 留作决策痕迹)
- `problem_library` 表的字段集 (v1 最小集, Phase 7 可能扩)

### Deferred Ideas (OUT OF SCOPE — do not touch)

- **三方顺序签核** (QA + 工艺 + 生产): v2; 本阶段单人签核 (README 注明扩展点)
- **8D 报告导出** (PDF / Word): Phase 6 RPT-* 实现, 鱼骨图 PNG 导出钩子 (D-37 已留)
- **鱼骨图模板预设** (如「焊接不良」预设 5 大类常见原因): v2; 本阶段手录
- **NCR 超时自动升级** (due_at 过 7 天自动通知 admin): v2
- **NCR 评论流** (小组成员讨论): v2
- **完整 SPC 控制图** (Xbar-R): v2, 本阶段 D6 只需 FK 关联 TestRecord
- **多语言 NCR 模板** (中英双语切换): 面向国内制造业, 中文单语言
- **NCR 全文检索** (FTS5): Phase 7 问题库 ANLY-05 实现, 本阶段 `problem_library` 表留字段
- **附件自动按 D-step 分组**: Phase 6 报告阶段可实现「D3 ICA 附件」「D4 鱼骨图附件」自动归档, 本阶段仅用 `biz_type=ncr + biz_id=ncr.id` 平铺

</user_constraints>

<phase_requirements>

## Phase Requirements

| ID | Description (REQUIREMENTS.md §异常单与 8D NCR-01~14) | Research Support |
|----|--------------------------------------------------|-------------------|
| **NCR-01** | 用户可从 NG 检验项一键创建异常单, 自动带入产品/批次/来源记录 | §Standard Stack (零新增依赖) + §Architecture §NCR 创建入口 (D-01/D-03) + §Code Examples §BuildFromRecord |
| **NCR-02** | 异常单自动生成编号 (如 `NCR-20260808-001`), 含不良分类与严重度 | §Code Examples §code generator (Phase 1 D-23 复用模式) + D-03 自动带 defect_code/severity |
| **NCR-03** | 异常单按状态机流转, 含**处置会签 (Pending Disposition)** 卡点 | §Architecture §NCR 状态机服务层实现路径 + D-09 `TransitionStatus` + D-22 单人签核 + D-29 `POST /ncrs/:id/approve` |
| **NCR-04** | 用户可按 D1–D8 步骤条逐步推进, 未完成前序步骤不能跳步 | D-05/D-06 锁步 + §Architecture §D-step 必填校验 (D-11 `RequiredFields` map) + D-28 `PUT /ncrs/:id/steps/:step` |
| **NCR-05** | D1 可组建跨部门小组 (研发/品质/工艺/生产) 并指定组长 | D-16 `ncr_team_members` 表 + `idx_ncr_team` 唯一索引 + 服务端「同 NCR 同用户不可重复」 |
| **NCR-06** | D2 可用 5W2H 结构化描述问题, 附不良图片与影响批次数量 | D-11 D2 必填 title + What/When/Where; Attachment 复用 Phase 4 `biz_type=ncr` 模式 |
| **NCR-07** | D3 可记录临时围堵对策 ICA, 含库存/在制/已出货处置与生效时间 | D-18 `ncr_ica_scopes` 表 (D-32 新表) + 三段影响必填 (D-11) |
| **NCR-08** | D4 可在**鱼骨图**上按人机料法环测六类录入原因, 支持大骨/中骨/小骨三级下钻 | §Architecture §鱼骨图 SVG 拓扑与交互模式 + D-12 手写 SVG + D-29 cause 子路由 |
| **NCR-09** | 用户可将某原因勾选为根本原因, 图上高亮加粗 | D-12 根因高亮 SVG 重绘策略 + D-15 store 同步 + D-29 `POST /ncrs/:id/causes/:cid/toggle-root` |
| **NCR-10** | D4 支持 5Why 逐层追问记录 | D-12 三级下钻 dialog + `NcrCause.ParentID` 树形结构 + D-11 D4 必填 ≥1 level=2 |
| **NCR-11** | D5 可记录永久对策 PCA (内容/责任人/计划完成日) | D-11 D5 必填 Content + owner + due_at + D-19 `ncr_ica_scopes segment='post_pca'` 可选 |
| **NCR-12** | D6 可记录效果验证结论并关联新的检验记录作为证据 | D-20 `verification_record_id *uint` FK (D-33 schema 增量) + D-11 D6 必填 |
| **NCR-13** | D7 可记录预防再发措施 (SOP/FMEA/控制计划更新项) | D-21 Content JSON 数组 + D-11 D7 必填 ≥1 项 |
| **NCR-14** | D8 结案并将经验沉淀进问题库 | D-30 `POST /ncrs/:id/sink-to-library` + `ProblemLibrarySink` service + D-11 D8 必填 |

</phase_requirements>

---

## Summary

Phase 5 端到端切片已锁定: NCR 创建 (从 NG 一键 + URL 携带 11 字段) + 6 态状态机 + 8D 锁步推进 (含严格必填校验) + 鱼骨图 SVG 手写 (5M1E 三级下钻 + 根因勾选) + 处置会签 (Pending Disposition 单人签核) + 问题库沉淀. **0 新增依赖**——所有库 (gin/gorm/element-plus/pinia) 已在 Phase 1/2/3/4 落地; **3 处 schema 例外增量** (D-32 新表 `ncr_ica_scopes` + D-33 NCR 加 `verification_record_id *uint` + D-34 NCR 加 `signed_by_id *uint` + `signed_at *time.Time`), 与 Phase 4 D-12 attachment 加 `state + temp_until` 同类处理. 核心工程决策沿用既有不变量: service 不引 gin、actor 注入判权、append-only 错误码 (10050~10059 段, Phase 1 D-01 例外)、ConfirmBatchTx 单事务 (附件)、Pinia snapshot begin/commit/rollback (鱼骨图 cause CRUD). 鱼骨图**手写 SVG** 是 Phase 1 已锁决策 (CLAUDE.md Key Decisions), 浏览器原生 `<canvas>` + `XMLSerializer` 转 PNG blob (D-37) 无需新依赖.

**Primary recommendation:** 按 3 个 plan 切片:
1. **05-01** NCR 主体 + 状态机 + 8D 步骤 (后端 service 层 `ncr/` 子包 + handler 22 endpoint + schema 3 处例外增量 + 6 perm 追加 + seed 2 张 NCR + 错误码 10050~10059)
2. **05-02** 前端 NCR 列表/创建/详情 4 视图 + 垂直 stepper + D-step 表单集 + Pinia ncrStore + 鱼骨图 SVG 组件 (FishboneDiagram.vue) + 服务端 `availableTransitions` 推送给 UI
3. **05-03** 鱼骨图交互细节 (根因勾选高亮 + 5Why 三级下钻 dialog + 折叠 + PNG 导出) + 处置会签 dialog (D-22) + D6 关联 TestRecord el-select 远程搜索 + 问题库沉淀 (ProblemLibrarySink)

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|--------------|----------------|-----------|
| NCR 创建入口 (URL 携带 NG 上下文) | Browser/Client | API/Backend | 路由参数 `record/item` 在 NcrNewView mount 时解析, 调 service 拉 TestRecord/TestRecordItem 自动填 5 字段 (D-01/D-03) |
| NCR 6 态状态机流转校验 | API/Backend | — | service 层 `TransitionStatus` 字典序校验 (D-09), 路径级 admin 限定; UI 仅展示 `availableTransitions` 服务端给出 |
| 8D D-step 必填字段集校验 | API/Backend | Browser/Client | service 层 `RequiredFields[DStep]` map (D-11) 是权威; 前端 form `disabled` 仅作 UX |
| D1 小组组建 (含 leader 唯一性) | API/Backend | Browser/Client | service 层校验 `>=1 team member + >=1 leader` (D-11); `idx_ncr_team` 唯一索引兜底 |
| D3 ICA 三段影响范围 | API/Backend | — | 新表 `ncr_ica_scopes` (D-32); 三段 `stock/wip/shipped` 必填每段 ≥1 行 (D-18) |
| D4 鱼骨图 5M1E 三级下钻 (SVG 手写) | Browser/Client | API/Backend (cause CRUD) | 手写 SVG (Phase 1 锁决策) + 服务端 cause 树持久化 + 客户端 `computeLayout()` 60° 坐标解析 |
| D6 效果验证关联新 TestRecord | Browser/Client | API/Backend | `<el-select>` 远程搜索同批次/同 task 新 TestRecord (D-20); `verification_record_id *uint` FK |
| D7 预防措施 JSON 数组 | Browser/Client | API/Backend | 前端 `<el-table>` 录入 SOP/FMEA/CP 措施, service 层 `encoding/json` Unmarshal 到 `Content` (D-21) |
| Pending Disposition 处置会签 | API/Backend | — | service 层 `Sign(ctx, ncr, actor, disposition, sign_note)` 单事务写 disposition + signed_by/signed_at (D-22); 签后不可改 (D-24) |
| Problem Library 沉淀 (NCR-14) | API/Backend | — | service 层 `ProblemLibrarySink(ctx, ncr)` D8 完成时自动调; v1 表 schema Phase 5 建 (D-30) |
| RBAC 6 新 perm (D-25) + 数据级 ownership | API/Backend | Browser/Client | 路径级 `RequirePerm` + service 层 `actor.IsTeamMember(ncr)` OR `IsNcrReporter(ncr)` (D-26) |
| 附件 NCR biz_type=ncr 复用 | API/Backend | Browser/Client | Phase 4 `Attachment.BizTypeNCR` 常量已建 (Phase 1 预留); ConfirmBatchTx 单事务 (D-06 Phase 4 已落地模式) |
| 鱼骨图 SVG 导出 PNG (D-37) | Browser/Client | — | 浏览器原生 `<canvas>` + `XMLSerializer`; 不需新 npm 包 |

**Tier 校验要点**:
- **绝不**允许 service 层引 gin/net/http (Phase 1 架构不变量 #4)
- **绝不**让前端硬编码状态机可跳转态; 必须读 `ncrStore.availableTransitions` (服务端计算给 UI, UI 仅展示)
- **鱼骨图根因勾选**仅影响前端 SVG 显示; 真实 is_root=true 写入由 `POST /ncrs/:id/causes/:cid/toggle-root` 落地
- **附件状态机归 API 层**: 前端仅调 `AttachmentUploader` + `attachmentStore.confirmBatch()`, 绝不走 `attachments/confirm` 直调

---

## Standard Stack

### Core Backend (Phase 1 locked; Phase 5 reuse)

| Library | Version | Pin | Purpose | Notes |
|---------|---------|-----|---------|-------|
| `gin-gonic/gin` | v1.10.0 | `github.com/gin-gonic/gin v1.10.0` | HTTP router | Phase 1 locked; StaticFS + NoRoute 复用; 22 endpoint append 到 `/api/v1/ncrs/*` |
| `gorm.io/gorm` | v1.25.9 | `gorm.io/gorm v1.25.9` | ORM | AutoMigrate 支持 ALTER TABLE ADD COLUMN (Phase 4 D-12 已验证); **needs verification** at Phase 5 first migrate run (3 处新增) |
| `glebarez/sqlite` | v1.11.0 | `github.com/glebarez/sqlite v1.11.0` | SQLite (pure Go, no cgo) | Phase 1 locked; 6-pragma DSN form 沿用 |
| `golang-jwt/jwt/v5` | v5.2.1 | Phase 1 dep | JWT | Phase 5 不引 |
| `robfig/cron/v3` | v3.0.1 | Phase 1 dep | Cron (Phase 6 use) | Phase 5 不引 |

> **Backend has 0 NEW dependencies in Phase 5.** All Phase 5 work reuses Phase 1/2/3/4 stack.

### Frontend Reused (Phase 1/2/3/4 locked; Phase 5 import-only)

| Library | Version | Phase 5 usage |
|---------|---------|---------------|
| `vue` | 3.5.x | `<script setup>` all new views; FishboneDiagram.vue SVG 集成 |
| `element-plus` | 2.10.x | `el-table` (NCR 列表 + D7 措施表) + `el-form` (D-step 表单) + `el-dialog` (D4 三级下钻) + `el-select` 远程搜索 (D6 关联 TestRecord) + `el-stepper` 垂直 (D-step stepper) + `el-tabs` (NCR 详情子页) + `el-descriptions` (NCR 头信息) |
| `pinia` | 2.3.x | `ncrStore` (currentNcr + availableTransitions + currentDStep); 复用 Phase 2 board store 的 snapshot begin/commit/rollback 模式 |
| `vue-router` | 4.4.x | append 4 routes (`/ncrs`, `/ncrs/new`, `/ncrs/:id`, `/ncrs/:id?d=D4`) |
| `axios` | 1.7.x | api client + 22 endpoint typed wrappers |

### 6 NEW RBAC Codes (D-25)

| Code | Granted Roles | Used by |
|------|--------------|---------|
| `ncr:read` | admin / tester / viewer | `GET /ncrs`, `GET /ncrs/:id`, `GET /ncrs/:id/steps`, `GET /ncrs/:id/causes` |
| `ncr:write` | admin + tester (service 层 ownership 校验 D-26) | `POST /ncrs`, `PATCH /ncrs/:id`, `PUT /ncrs/:id/steps/:step`, `POST /ncrs/:id/causes`, `PATCH /ncrs/:id/causes/:cid`, `DELETE /ncrs/:id/causes/:cid` |
| `ncr:approve` | admin only | `POST /ncrs/:id/approve` (D-22 处置会签) |
| `ncr:team:write` | admin + tester | `POST /ncrs/:id/team` (D-16 D1 小组组建) |
| `ncr:cause:write` | admin + tester | `POST /ncrs/:id/causes`, `POST /ncrs/:id/causes/:cid/toggle-root` |
| `ncr:close` | admin only | `POST /ncrs/:id/close` (D-30 D8 结案沉淀) |

**合并语义沿用 Phase 2 D-17**: `ncr:write` = `ncr:create + update`, 避免 perm 矩阵爆炸.

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| 手写 SVG 鱼骨图 (D-12) | ECharts `series-graph` + 自定义 layout | Phase 1 锁决策: ECharts 无原生鱼骨图, 硬套 graph/tree 不伦不类; 手写 SVG 拓扑固定 (一主脊 + 六 60° 斜刺), 坐标可解析计算, 包体积更小, 有判断力地**不用**库 (CLAUDE.md Key Decisions) |
| 浏览器原生 `XMLSerializer` SVG → PNG | `html2canvas` (npm 包) | `XMLSerializer` 是标准 API, 无需新依赖; `html2canvas` 引入 +50KB 且对 SVG 转换不完善 |
| 单人签核 (D-23) | 三方顺序签核 | 制造业实务 QA/工艺/生产三方签核是高级特性, 超出 16 人日预算; v1 简化为单人, README 注明扩展点 |
| 鱼骨图节点硬上限 50 (D-13) | 无上限 + 前端虚拟化 | 与 Phase 4 D-24 关系图谱一致: 服务端硬上限 + UI `<el-empty>` 兜底, 用户知道为何空而非 silent drop |
| D5 PCA 用同一张 `ncr_ica_scopes` (D-19) | 新增 `ncr_pca_actions` 表 | 业务字段集相似 (qty/action/effective_at), 复用表结构 + `segment='post_pca'` 区分, 减少表数 |

**Version verification:** 不需要 npm view/go list (无新增包). 已锁版本矩阵与 Phase 4 一致.

---

## Package Legitimacy Audit

> **Phase 5 不安装任何新外部包.** 所有用到的库 (gorm/gin/element-plus/pinia/attachment 等) 已在 Phase 1/2/3/4 落地并经 slopcheck / T-04-SC checkpoint 验证 (见 STATE.md 「Phase 4 04-01」 段). 故本节无须新增条目.

---

## Architecture Patterns

### System Architecture Diagram (Phase 5 delta only)

```
                  ┌──── NcrListView.vue ─────────────┐
                  │   /ncrs (顶层列表)                │
                  │   ├ 多维筛选 (status/severity/    │
                  │   │ defect/owner/batch) + 分页    │
                  │   └ el-table + 「新建 NCR」按钮   │
                  │       │                          │
                  │       ▼ (router.push)            │
                  │   /ncrs/new?record=X&item=Y       │
                  │       │                          │
                  │       ▼ (mount 解析 URL)          │
                  │   NcrNewView.vue                  │
                  │   ├ 5 项自动带 (D-03)              │
                  │   │   batch_id/task_id/record_id/ │
                  │   │   defect_code/severity        │
                  │   └ 5 项手填 (title/desc/owner/   │
                  │       due_at/reported_by_id)      │
                  │       │                          │
                  │       ▼ (POST /ncrs)             │
                  │   /ncrs/:id                       │
                  │       │                          │
                  │       ▼                          │
                  │   NcrDetailView.vue               │
                  │   ├ 顶部: 状态机条 + 推进按钮    │
                  │   │   + 处置会签按钮 (D-22)       │
                  │   ├ 左侧: 垂直 stepper D1→D8     │
                  │   │   (icon + title + completed) │
                  │   ├ 右侧: 当前 D 表单 (D-step)   │
                  │   │   字段 disabled 当前置判断    │
                  │   ├ Tab 1: D1-D8 表单集          │
                  │   ├ Tab 2: 鱼骨图                │
                  │   │   FishboneDiagram.vue         │
                  │   │   ├ 60° 坐标解析            │
                  │   │   ├ 6 大骨 + 三级下钻 dialog │
                  │   │   ├ 根因勾选高亮            │
                  │   │   └ 「下载鱼骨图」 PNG 按钮 │
                  │   ├ Tab 3: 附件 (biz_type=ncr)   │
                  │   └ Tab 4: audit (ncr_steps)     │
                  │                                  │
                  │  D-step 提交链                   │
                  │  PUT /ncrs/:id/steps/:step       │
                  │    1. service.RequiredFields 校验│
                  │    2. tx.UPDATE ncr_steps       │
                  │    3. tx.UPDATE ncr.UpdatedAt   │
                  │    4. 返 availableTransitions    │
                  │                                  │
                  │  鱼骨图 cause CRUD               │
                  │  POST /ncrs/:id/causes           │
                  │    service.AddCause (NCRCause+   │
                  │    ParentID 树形, ≤50 上限)      │
                  │  POST /ncrs/:id/causes/:cid/     │
                  │       toggle-root                │
                  │    service.ToggleRootCause       │
                  │                                  │
                  │  处置会签                        │
                  │  POST /ncrs/:id/approve          │
                  │    service.Sign                  │
                  │    tx.UPDATE ncr.disposition +   │
                  │         signed_by_id + signed_at│
                  │    + ncr_steps audit             │
                  │    + status: pending_disposition │
                  │      → corrective                │
                  │                                  │
                  │  D8 结案沉淀                     │
                  │  POST /ncrs/:id/close            │
                  │    service.Close                 │
                  │    1. tx.UPDATE ncr.closed_at    │
                  │    2. service.ProblemLibrarySink │
                  │       (写入 problem_library 表) │
                  │    3. ncr_steps audit            │
                  │    4. status: → closed           │
                  └──────────────────────────────────┘
                       │
                       ▼
            ┌──────────────────────────────────────┐
            │  internal/handler/ncr.go             │
            │  ├ GET /ncrs                         │
            │  ├ POST /ncrs                        │
            │  ├ GET /ncrs/:id                     │
            │  ├ PATCH /ncrs/:id                   │
            │  ├ POST /ncrs/:id/transition         │
            │  ├ POST /ncrs/:id/approve            │
            │  ├ POST /ncrs/:id/close              │
            │  ├ PUT /ncrs/:id/steps/:step         │
            │  ├ GET /ncrs/:id/steps               │
            │  ├ GET /ncrs/:id/causes              │
            │  ├ POST /ncrs/:id/causes             │
            │  ├ PATCH /ncrs/:id/causes/:cid       │
            │  ├ DELETE /ncrs/:id/causes/:cid      │
            │  ├ POST /ncrs/:id/causes/:cid/       │
            │  │   toggle-root                     │
            │  ├ POST /ncrs/:id/team               │
            │  └ POST /ncrs/:id/sink-to-library    │
            └──────────────────────────────────────┘
                       │
                       ▼
            ┌──────────────────────────────────────┐
            │  internal/service/ncr/               │
            │  ├ service.go  (CreateFromRecord,    │
            │  │   GetDetail, Update, List,        │
            │  │   AppendStepCauses, Approve,      │
            │  │   Close)                          │
            │  ├ transition.go (TransitionStatus   │
            │  │   D-09 字典序校验)               │
            │  ├ required.go (RequiredFields map   │
            │  │   D-11 硬编码 8 D 必填集)        │
            │  ├ causes.go (AddCause/ToggleRoot/   │
            │  │   DeleteCause + 50 硬上限)        │
            │  ├ approve.go (Sign 单事务)          │
            │  ├ ica_scope.go (ListScopes/         │
            │  │   AddScope, 三段影响校验)         │
            │  ├ problem_sink.go (SinkToLibrary)   │
            │  ├ errors.go (10 个 sentinel)        │
            │  └ seed.go (D-40 2 张 NCR 种子)      │
            └──────────────────────────────────────┘
                       │
                       ▼
            �──────────────────────────────────────┐
            │  GORM → glebarez/sqlite (WAL)        │
            │  Tables (Phase 1 已建 + 3 处增量):   │
            │  ncrs (20+ 字段 + verification_      │
            │       record_id + signed_by_id +     │
            │       signed_at)                     │
            │  ncr_steps                           │
            │  ncr_causes (含 is_root/parent_id/   │
            │            level)                    │
            │  ncr_team_members                    │
            │  ncr_ica_scopes (NEW - D-32)         │
            │  problem_library (NEW - D-30)        │
            └──────────────────────────────────────┘
```

### Recommended Project Structure (Phase 5 delta only)

```
internal/
├── model/
│   ├── ncr.go                       # Phase 1 已建，扩 3 字段 (D-33/D-34)
│   ├── ncr_ica_scope.go (NEW)       # 新表 ncr_ica_scopes (D-32)
│   └── problem_library.go (NEW)     # 新表 problem_library (D-30)
├── service/
│   ├── ncr/                         # NEW
│   │   ├── service.go               # CreateFromRecord / GetDetail / Update / List / Close
│   │   ├── transition.go            # TransitionStatus 字典序校验 (D-09)
│   │   ├── required.go              # RequiredFields[DStep] map (D-11)
│   │   ├── causes.go                # AddCause/ToggleRoot/DeleteCause + 50 硬上限 (D-13)
│   │   ├── approve.go               # Sign 单事务 (D-22)
│   │   ├── ica_scope.go             # ListScopes/AddScope 三段影响 (D-18)
│   │   ├── problem_sink.go          # SinkToLibrary (D-30)
│   │   ├── errors.go                # 10 个 sentinel + 10 个 code (D-31)
│   │   └── seed.go                  # D-40 2 张 NCR 种子
│   ├── errors.go                    # 扩 10 个 NCR code + 10 个 sentinel (D-31)
│   └── iface.go                     # Deps 加 NcrSvc
├── handler/
│   ├── ncr.go (NEW)                 # 22 endpoint handlers (D-27~D-30)
│   ├── router.go (MODIFY)           # append ncrs 路由组 (22 路由)
│   ├── api.go (MODIFY)              # API struct 加 Ncr field
│   └── api_error.go (MODIFY)        # 扩 NCR 错误映射
├── db/
│   ├── migrate.go (MODIFY)          # append &model.NcrIcaScope{} + &model.ProblemLibrary{}
│   └── seed.go (MODIFY)             # append 6 ncr perm + seedNcrsInto (D-40)
└── middleware/
    └── rbac.go                      # 不动 (RequirePerm 已支持任意 perm)

web/src/
├── components/
│   └── ncr/
│       ├── FishboneDiagram.vue      # 手写 SVG 鱼骨图 (D-12)
│       ├── NcrStepper.vue           # 左侧垂直 stepper (D-05)
│       ├── DStepFormD1Team.vue      # D1 小组组建
│       ├── DStepFormD2Describe.vue  # D2 5W2H
│       ├── DStepFormD3Ica.vue       # D3 ICA 三段影响
│       ├── DStepFormD4Fishbone.vue  # D4 鱼骨图入口 + FishboneDiagram 引用
│       ├── DStepFormD5Pca.vue       # D5 PCA
│       ├── DStepFormD6Verify.vue    # D6 关联 TestRecord
│       ├── DStepFormD7Prevent.vue   # D7 SOP/FMEA/CP 措施 JSON 表
│       ├── DStepFormD8Close.vue     # D8 结案
│       ├── ApproveDialog.vue        # 处置会签 dialog (D-22)
│       ├── CauseDetailDialog.vue    # 鱼骨图三级下钻 dialog (D-12)
│       └── NcrStatusMachine.vue     # 顶部状态机推进条 (D-07)
├── views/
│   ├── NcrListView.vue              # NEW: 顶层 /ncrs
│   ├── NcrNewView.vue               # NEW: /ncrs/new
│   └── NcrDetailView.vue            # NEW: /ncrs/:id
├── stores/
│   └── ncr.ts                       # NEW: currentNcr + availableTransitions + currentDStep
├── api/
│   ├── ncr.ts                       # NEW: 22 endpoint typed wrappers
│   └── http.ts                      # 不动 (复用既有 ApiEnvelope + PageData)
├── router/
│   └── index.ts (MODIFY)            # append 4 routes (D-38)
├── views/
│   └── LayoutView.vue (MODIFY)      # append 「异常管理」 nav item (perm ncr:read)
└── styles/
    └── _tokens.css                  # 不动 (D-35 沿用既有 ANSI/copper/steel tokens)
```

### Pattern 1: NCR 6 态状态机服务层 (D-09/D-07)

**What:** service 层 `TransitionStatus(ctx, ncr, toStatus, actor, reason)` 函数维护 `allowed[from] = []to` 列表; UI 不硬编码可跳转态, 由 `availableTransitions` 服务端给出.

**Allowed Transitions (D-09)**:

```go
// internal/service/ncr/transition.go
var allowedTransitions = map[model.NcrStatus][]model.NcrStatus{
    model.NcrStatusOpen:               {model.NcrStatusContainment},
    model.NcrStatusContainment:        {model.NcrStatusInvestigation, model.NcrStatusPendingDisposition},
    model.NcrStatusInvestigation:      {model.NcrStatusPendingDisposition, model.NcrStatusCorrective},
    model.NcrStatusPendingDisposition: {model.NcrStatusCorrective},
    model.NcrStatusCorrective:         {model.NcrStatusClosed},
    model.NcrStatusClosed:             {}, // 终态
}

// AllowedTransitions 返 ncr 当前 status 可跳转的态列表 (供 UI 服务端给出, 不硬编码)
func AllowedTransitions(current model.NcrStatus) []model.NcrStatus {
    return allowedTransitions[current]
}

func (s *Service) TransitionStatus(ctx context.Context, a actor.Actor, ncrID uint, to model.NcrStatus, reason string) (*model.Ncr, error) {
    if !a.IsAdmin() { return nil, service.ErrForbidden } // D-08 反向跳转 admin 限定
    var ncr model.Ncr
    if err := s.DB.WithContext(ctx).First(&ncr, ncrID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return nil, ErrNcrNotFound }
        return nil, err
    }
    allowed := allowedTransitions[ncr.Status]
    valid := false
    for _, s := range allowed {
        if s == to { valid = true; break }
    }
    if !valid {
        return nil, ErrNcrInvalidStatus  // D-31 10051
    }
    // tx: 改 status + 写 ncr_steps audit
    return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        if err := tx.Model(&ncr).Update("status", to).Error; err != nil { return err }
        // 写 audit (D-10): 每次 status 变化写一条 ncr_steps Content
        auditStep := model.NcrStep{
            NcrID: ncr.ID, Step: model.DStepD2, // 用 D2 占位 (audit 不属于 8D 步骤)
            Content: fmt.Sprintf("[AUDIT] status: %s → %s by %s at %s. Reason: %s",
                ncr.Status, to, a.Username, time.Now().Format(time.RFC3339), reason),
            OwnerID: &a.UserID,
        }
        return tx.Create(&auditStep).Error
    }), nil
}
```

### Pattern 2: 8D D-step 必填字段集硬编码 (D-11)

**What:** service 层 `RequiredFields[DStep]` map 硬编码 8 个 D 的最小集; 前端 form `disabled` 仅作 UX, 真实权威校验在 service 层.

```go
// internal/service/ncr/required.go
type StepRequirement struct {
    Validate func(ctx context.Context, ncr *model.Ncr) (ok bool, err error)
}

var RequiredFields = map[model.DStep]StepRequirement{
    // D1: 至少 1 个小组成员 + 至少 1 个 leader
    model.DStepD1: {
        Validate: func(ctx context.Context, ncr *model.Ncr) (bool, error) {
            var team []model.NcrTeamMember
            tx := ncrDB.WithContext(ctx).Where("ncr_id = ?", ncr.ID).Find(&team)
            if len(team) == 0 { return false, ErrNcrTeamEmpty } // 10052
            leaderCount := 0
            for _, m := range team {
                if m.RoleInD8 == "leader" { leaderCount++ }
            }
            if leaderCount == 0 { return false, ErrNcrNoLeader } // 10053
            return true, nil
        },
    },
    // D3: ICA 三段每段至少 1 行
    model.DStepD3: {
        Validate: func(ctx context.Context, ncr *model.Ncr) (bool, error) {
            var scopes []model.NcrIcaScope
            tx := ncrDB.WithContext(ctx).Where("ncr_id = ?", ncr.ID).Find(&scopes)
            segments := map[string]bool{}
            for _, s := range scopes {
                if s.Qty <= 0 { return false, service.Validation(map[string]string{"qty": "必须大于 0"}) }
                segments[s.Segment] = true
            }
            if !segments["stock"] || !segments["wip"] || !segments["shipped"] {
                return false, ErrNcrIcaMissingSegment // 10056
            }
            return true, nil
        },
    },
    // D4: 至少 1 个 cause + 至少 1 个 is_root=true + 至少 1 个 level=2 5Why
    model.DStepD4: {
        Validate: func(ctx context.Context, ncr *model.Ncr) (bool, error) {
            var causes []model.NcrCause
            ncrDB.WithContext(ctx).Where("ncr_id = ?", ncr.ID).Find(&causes)
            if len(causes) == 0 { return false, ErrNcrNoRootCause } // 10054
            hasRoot, hasWhy5 := false, false
            for _, c := range causes {
                if c.IsRoot { hasRoot = true }
                if c.Level >= 2 { hasWhy5 = true }
            }
            if !hasRoot { return false, ErrNcrNoRootCause }
            if !hasWhy5 { return false, ErrNcrNoWhy5 } // 10055
            return true, nil
        },
    },
    // D6: 结论 + verification_record_id 非空
    model.DStepD6: {
        Validate: func(ctx context.Context, ncr *model.Ncr) (bool, error) {
            if ncr.VerificationRecordID == nil { return false, ErrNcrNoVerificationRecord } // 10057
            return true, nil
        },
    },
    // ... 其他 D 校验省略 (D5/D7/D8 必填 Content/JSON)
}

// ValidateAllCompletedSteps 校验 D1 到当前 step 的所有前置 D 已通过
func ValidateAllCompletedSteps(ctx context.Context, ncr *model.Ncr, upTo model.DStep) error {
    steps := []model.DStep{model.DStepD1, model.DStepD2, model.DStepD3, model.DStepD4,
        model.DStepD5, model.DStepD6, model.DStepD7, model.DStepD8}
    for _, step := range steps {
        if step == upTo { break }
        req, ok := RequiredFields[step]
        if !ok { continue }
        ok, err := req.Validate(ctx, ncr)
        if err != nil { return err }
        if !ok { return fmt.Errorf("D-step %s 必填字段未填齐", step) }
    }
    return nil
}
```

### Pattern 3: 鱼骨图 SVG 手写坐标算法 (D-12)

**What:** Vue 3 `<script setup>` SFC 中 `computeLayout()` 函数解析主脊 + 六骨 60° 坐标.

```vue
<!-- web/src/components/ncr/FishboneDiagram.vue (excerpt) -->
<script setup lang="ts">
import { computed, ref } from 'vue'
import type { NcrCause } from '@/api/ncr'

const props = defineProps<{
  causes: NcrCause[]
  categoryCount?: Record<string, number>
}>()

// 主脊长度 600 (cx=200 → cx=800)
const SPINE_START_X = 200
const SPINE_END_X = 800
const SPINE_Y = 300
const SPINE_LENGTH = SPINE_END_X - SPINE_START_X  // 600

// 6 类别 (5M1E) 端点坐标 (60° 间隔, 上骨 sin 取负, 下骨 sin 取正)
const RIB_LENGTH = 260
const CATEGORY_ANGLES: Record<string, { angle: number; upper: boolean }> = {
  man:         { angle: 30, upper: true  }, // 30° (上)
  method:      { angle: 90, upper: true  }, // 90° (上)
  measurement: { angle: 150, upper: true }, // 150° (上)
  machine:     { angle: 210, upper: false }, // 210° (下)
  material:    { angle: 270, upper: false }, // 270° (下)
  environment: { angle: 330, upper: false }, // 330° (下)
}

const layout = computed(() => {
  const endpoints: Record<string, { x: number; y: number; upper: boolean }> = {}
  for (const [cat, cfg] of Object.entries(CATEGORY_ANGLES)) {
    const rad = (cfg.angle * Math.PI) / 180
    const ex = SPINE_END_X + RIB_LENGTH * Math.cos(rad)
    const ey = SPINE_Y - (cfg.upper ? 1 : -1) * RIB_LENGTH * Math.sin(rad)
    endpoints[cat] = { x: ex, y: ey, upper: cfg.upper }
  }
  return endpoints
})

const openCategory = ref<string | null>(null)
const selectedCause = ref<NcrCause | null>(null)

function openCauseDialog(category: string) {
  openCategory.value = category
  selectedCause.value = null
}

function exportPng() {
  const svg = document.querySelector('.fishbone-svg')
  if (!svg) return
  const xml = new XMLSerializer().serializeToString(svg)
  const blob = new Blob([xml], { type: 'image/svg+xml' })
  const url = URL.createObjectURL(blob)
  const img = new Image()
  img.onload = () => {
    const canvas = document.createElement('canvas')
    canvas.width = 1000
    canvas.height = 600
    const ctx = canvas.getContext('2d')!
    ctx.fillStyle = '#ffffff'
    ctx.fillRect(0, 0, 1000, 600)
    ctx.drawImage(img, 0, 0)
    canvas.toBlob((pngBlob) => {
      const a = document.createElement('a')
      a.href = URL.createObjectURL(pngBlob!)
      a.download = `fishbone-${Date.now()}.png`
      a.click()
    }, 'image/png')
    URL.revokeObjectURL(url)
  }
  img.src = url
}
</script>

<template>
  <div class="fishbone-container">
    <button class="export-btn" @click="exportPng">下载鱼骨图</button>
    <svg class="fishbone-svg" viewBox="0 0 1000 600" preserveAspectRatio="xMidYMid meet">
      <!-- 主脊 (结果标签在右端) -->
      <line :x1="SPINE_START_X" :y1="SPINE_Y" :x2="SPINE_END_X" :y2="SPINE_Y"
            stroke="var(--ink-900)" stroke-width="3" />
      <text :x="SPINE_END_X + 10" :y="SPINE_Y + 5" font-size="20" fill="var(--ink-900)">
        结果 / Effect
      </text>

      <!-- 6 大骨 -->
      <g v-for="(endpoint, cat) in layout" :key="cat">
        <line :x1="SPINE_END_X" :y1="SPINE_Y" :x2="endpoint.x" :y2="endpoint.y"
              stroke="var(--copper-500)" stroke-width="2"
              class="big-rib" :data-category="cat"
              @click="openCauseDialog(cat)" />
        <!-- hit-area 大于 24px (WCAG 2.5.8): 不可见透明区域 -->
        <line :x1="SPINE_END_X" :y1="SPINE_Y" :x2="endpoint.x" :y2="endpoint.y"
              stroke="transparent" stroke-width="24" style="cursor: pointer"
              @click="openCauseDialog(cat)" />
        <text :x="endpoint.x + (endpoint.upper ? -10 : 10)"
              :y="endpoint.y + (endpoint.upper ? -10 : 25)"
              text-anchor="end" font-size="16" fill="var(--ink-900)">
          {{ CATEGORY_LABELS[cat] }}
        </text>
      </g>

      <!-- 已录入原因 (按 category 渲染, 根因高亮) -->
      <g v-for="cause in causes" :key="cause.id"
         :class="{ 'root-cause': cause.is_root }">
        <line :x1="causeRibX(cause)" :y1="causeRibY(cause)"
              :x2="causeRibX(cause) + 80" :y2="causeRibY(cause) + (cause.category_upper ? -40 : 40)"
              :stroke="cause.is_root ? 'var(--ansi-red-700)' : 'var(--steel-400)'"
              :stroke-width="cause.is_root ? 3 : 1.5" />
        <circle :cx="causeRibX(cause) + 80" :cy="causeRibY(cause) + (cause.category_upper ? -40 : 40)"
                :r="cause.is_root ? 6 : 3"
                :fill="cause.is_root ? 'var(--ansi-red-700)' : 'var(--steel-400)'" />
        <text :x="causeRibX(cause) + 90"
              :y="causeRibY(cause) + (cause.category_upper ? -35 : 50)"
              font-size="13" :fill="cause.is_root ? 'var(--ansi-red-700)' : 'var(--ink-900)'">
          {{ cause.content }}
        </text>
        <foreignObject v-if="cause.is_root" :x="causeRibX(cause) + 90"
                       :y="causeRibY(cause) + (cause.category_upper ? -55 : 60)"
                       width="100" height="20">
          <div xmlns="http://www.w3.org/1999/xhtml" class="root-label">ROOT CAUSE</div>
        </foreignObject>
      </g>
    </svg>
  </div>
</template>
```

### Pattern 4: Pending Disposition 单人签核 (D-22)

**What:** service 层 `Sign(ctx, ncr, actor, disposition, sign_note)` 原子写 disposition + signed_by/signed_at + 状态 `pending_disposition → corrective` + ncr_steps audit.

```go
// internal/service/ncr/approve.go
func (s *Service) Sign(ctx context.Context, a actor.Actor, ncrID uint, disposition model.NcrDisposition, signNote string) (*model.Ncr, error) {
    if !a.HasPerm(model.PermNcrApprove) { return nil, service.ErrForbidden } // admin only
    var ncr model.Ncr
    if err := s.DB.WithContext(ctx).First(&ncr, ncrID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return nil, ErrNcrNotFound }
        return nil, err
    }
    // D-24: 已签核不可撤销
    if ncr.SignedByID != nil {
        return nil, ErrNcrAlreadySigned // 10059
    }
    if ncr.Status != model.NcrStatusPendingDisposition {
        return nil, ErrNcrInvalidStatus // 10051
    }
    // tx 原子写
    err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        now := time.Now()
        if err := tx.Model(&ncr).Updates(map[string]any{
            "disposition":  disposition,
            "signed_by_id": &a.UserID,
            "signed_at":    &now,
            "status":       model.NcrStatusCorrective,
        }).Error; err != nil { return err }
        // 写 audit (D-10)
        return tx.Create(&model.NcrStep{
            NcrID: ncr.ID, Step: model.DStepD3,
            Content: fmt.Sprintf("[AUDIT] PendingDisposition signed by %s at %s. Disposition: %s. Note: %s",
                a.Username, now.Format(time.RFC3339), disposition, signNote),
            OwnerID: &a.UserID,
        }).Error
    })
    return &ncr, err
}
```

### Pattern 5: Pinia ncrStore + Snapshot begin/commit/rollback (D-15)

**What:** 鱼骨图 cause CRUD 走 snapshot 模式, 失败时本地 store 回滚. 沿用 Phase 2 board store 的 `begin/commit/rollback` 三件套.

```ts
// web/src/stores/ncr.ts (excerpt)
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as ncrApi from '@/api/ncr'

export const useNcrStore = defineStore('ncr', () => {
  const currentNcr = ref<ncrApi.Ncr | null>(null)
  const availableTransitions = ref<model.NcrStatus[]>([])
  const currentDStep = ref<model.DStep>('D1')

  // Snapshot pattern (Phase 2 D-11)
  let preMutationSnapshot: ncrApi.Ncr | null = null

  async function loadDetail(id: number) {
    const env = await ncrApi.getNcr(id)
    currentNcr.value = env.data
    availableTransitions.value = env.data.available_transitions || []
  }

  function beginCauseMutation() {
    preMutationSnapshot = JSON.parse(JSON.stringify(currentNcr.value))
  }

  async function addCause(category: string, content: string, parentId?: number) {
    beginCauseMutation()
    try {
      await ncrApi.addCause(currentNcr.value!.id, { category, content, parent_id: parentId })
      await loadDetail(currentNcr.value!.id) // 重拉
    } catch (e: any) {
      currentNcr.value = preMutationSnapshot // 回滚
      throw e
    }
  }

  async function toggleRoot(causeId: number) {
    beginCauseMutation()
    try {
      await ncrApi.toggleCauseRoot(currentNcr.value!.id, causeId)
      await loadDetail(currentNcr.value!.id)
    } catch (e: any) {
      currentNcr.value = preMutationSnapshot
      throw e
    }
  }

  async function transition(toStatus: model.NcrStatus, reason: string) {
    await ncrApi.transitionNcr(currentNcr.value!.id, { to_status: toStatus, reason })
    await loadDetail(currentNcr.value!.id)
  }

  async function approve(disposition: model.NcrDisposition, signNote: string) {
    await ncrApi.approveNcr(currentNcr.value!.id, { disposition, sign_note: signNote })
    await loadDetail(currentNcr.value!.id)
  }

  return {
    currentNcr, availableTransitions, currentDStep,
    loadDetail, beginCauseMutation, addCause, toggleRoot, transition, approve,
  }
})
```

### Anti-Patterns to Avoid

| Anti-pattern | Why bad | Replacement |
|--------------|---------|-------------|
| 状态机可跳转态硬编码在 UI | 状态机扩展 (D-09 新增 transition) 时 UI 需手动改 | 服务端 `availableTransitions` 给 UI, UI 仅渲染按钮 |
| 鱼骨图根因勾选走整图重渲 | Vue 3 reactive 触发整 SVG `<g>` 重排, 卡顿 | state 变更触发 `<g class="root-cause">` 切换 (D-12) |
| `fmt.Sprintf("WHERE %s", user_input)` SQL 拼接 | SQL 注入 | service 层所有 DB 操作走 GORM `tx.Where("col = ?", val)` 参数化 |
| NCR create 时直接接受用户传的 `BatchID / TaskID / RecordID` | 越权 (tester 给别人批次创建 NCR) | service `CreateFromRecord(ctx, actor, record_id, item_id)` 用 actor 校验 TestRecord 可见性 |
| 鱼骨图节点无上限 | 万级 cause 卡死浏览器 | 服务端硬上限 50 + UI `<el-empty>` 兜底 (D-13) |
| 处置会签 `Disposition = ""` (空字符串) 允许写入 | 业务不应允许「空决议」 | service 层校验 `disposition != ""` 否则 `Validation` 错 |
| 鱼骨图用 ECharts force-graph | 无原生鱼骨图, 硬套 graph/tree 不伦不类 | Phase 1 锁决策: 手写 SVG (D-12); ECharts 仅用于 Phase 7 报表 |
| 鱼骨图 SVG `flex-grow` / 动态尺寸 | `viewBox` 是固定坐标系, 自适应靠 `preserveAspectRatio` | CSS `max-width: 100%; height: auto;` 容器 (D-36); `viewBox="0 0 1000 600"` |
| D-step 表单字段 `disabled` 直接走 form ref validate | UX 不友好 (用户不知为何禁用) | UI 层 tooltip「请先完成 D1」+ 前置校验 `ncrStore.isStepCompleted(prevStep)` |
| `ncr_steps` audit log 用 GORM 软删除 | 与 Phase 1 D-03 不变量冲突 (禁用软删除) | audit 内容永久写入 `ncr_steps.Content` + `CompletedAt` (D-10), 不清 |

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 鱼骨图渲染 | ECharts force-graph | **手写 SVG** (D-12) | Phase 1 锁决策; 拓扑固定, 坐标可解析计算 |
| SVG → PNG 转换 | html2canvas | **`<canvas>` + `XMLSerializer`** | 标准 API, 无需新依赖; html2canvas 引入 +50KB |
| 状态机校验 | 硬编码 if-else | **`allowed[from] = []to` map** (D-09) | 状态机扩展 (D-08 反向) 只需改 map, 不动业务逻辑 |
| D-step 必填校验 | 每个 step 一个 if-else | **`RequiredFields[DStep]` map** (D-11) | 校验集统一管理, 测试可遍历 map |
| 乐观更新回滚 | 全局 `JSON.stringify` 快照 | **`begin/commit/rollback` 三件套** (D-15) | Phase 2 board store 已落地; 失败只回滚受影响字段 |
| 多文件并发上传 | N 个并发 axios | **复用 Phase 4 `AttachmentUploader` 串行队列** | Phase 4 04-03 已验证, 避免 SQLite WAL 写竞争 |
| JWT + RBAC | 自写中间件 | **复用 Phase 1 `middleware.JWT(authSvc)` + `RequirePerm`** | 双端校验不变量已锁 |
| 字典数据拉取 | 重新查 dict_defect_categories | **复用 Phase 1 `internal/model/dict.go` `DictDefectCategory`** | Phase 1 已建 `parent_code` 二级分类 + `enabled` 开关 |

**Key insight:** Phase 5 是「业务实现」阶段, 所有底层 (DB schema / 字典 / 附件 / RBAC / JWT) 已在 Phase 1/2/3/4 落地. Phase 5 的核心新增是**业务编排** (状态机 + 锁步 + 三级下钻 + 会签), 不是技术债. **0 新增依赖 + 0 第三方库替代品** = 16 人日预算的最佳兑现.

---

## Runtime State Inventory

> Phase 5 is **augmentation / new functionality**, NOT rename / refactor / migration. The only schema delta is **3 schema exceptions** (D-32 new table + D-33 + D-34 ADD COLUMN). No rename, no string replacement, no migration of data. The **canonical question** below still has a definitive answer per category.

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| **Stored data** | None — no rename, no destructive change. Schema delta is purely **additive** (`ALTER TABLE ncrs ADD COLUMN verification_record_id`, `signed_by_id`, `signed_at`; new tables `ncr_ica_scopes`, `problem_library`). All existing data preserved as-is. | None — no migration |
| **Live service config** | Phase 5 startup uses `PROMGR_DSN=promgr_phase5.db` env (parallel with Phase 2/4 dev) — separate from Phase 2's `promgr.db` and Phase 4's `promgr_phase4.db`. | `promgr_phase5.db` env 切; merge 前 rename to `promgr.db` |
| **OS-registered state** | None — no task schedulers, daemons, or OS services registered by Phase 5. Phase 6 cron is when `internal/service/schedule/jobs/` registers. | None |
| **Secrets and env vars** | None — no env-var key names are being changed. | None |
| **Build artifacts / installed packages** | `cmd/server/main.go` 需 append service 注入 (不覆盖既有); `web/dist/` 不由本阶段 rebuild (与 Phase 2/4 共享); 0 新 npm/go 依赖。 | `make build` (or `make cross-build-linux`) rebuilds once at milestone merge |

**Nothing found in category:** explicitly verified for all 5 categories — Phase 5 is non-migration by design.

---

## Common Pitfalls

### Pitfall 1: GORM `AutoMigrate` ADD COLUMN 多字段 + 新表同时跑可能失败

**What goes wrong:** Phase 5 启动时一次性跑 `AutoMigrate(&model.NcrIcaScope{}, &model.ProblemLibrary{})` + `ncrs` 表加 3 列 (`verification_record_id *uint` + `signed_by_id *uint` + `signed_at *time.Time`). 现代 c.org/sqlite 支持 `ALTER TABLE ADD COLUMN`, 但同时加多列且含 `*uint` (FK 引用) + `*time.Time` (nullable) 可能因 ALTER 顺序触发「table is locked」.

**Why it happens:** SQLite WAL + GORM `AutoMigrate` 内部对每个 ADD COLUMN 发独立 SQL, 不显式事务. 中间失败 → 残留半成品 schema.

**How to avoid:** planner 第一步手动跑一次 `make migrate-dry-run` (写一个一次性脚本), 验证 3 字段 ADD COLUMN + 2 新表 CREATE 全部成功. 若失败, 拆成 3 次 AutoMigrate (先 NCR 加列, 再 NcrIcaScope 新表, 再 ProblemLibrary 新表).

**Warning signs:** `make verify-foundation` 启动时 SQLite log 「table ncrs already altered」或「duplicate column name」.

### Pitfall 2: `ncr_steps` Content 存 JSON 字符串未加转义, audit 解析错乱

**What goes wrong:** D-step Content 字段 (D-10/D-21) 既存「5W2H 文本」也存「SOP/FMEA/CP JSON 数组」也存「[AUDIT] status: x → y」. service 层尝试 `json.Unmarshal([]byte(content))` 解析 audit 行时 panic.

**Why it happens:** 同字段复用 (Content), 类型不固定. UI 渲染时也无法区分「JSON 措施数组」vs「纯文本」vs「AUDIT 行」.

**How to avoid:** Content 字段**永远是字符串**; UI 层用前缀判断: `[AUDIT]` 开头 → audit 行 (灰底等宽字体); `[` 开头且能 parse 为 JSON → D7 措施 (渲染 `<el-table>`); 否则 → 纯文本 (渲染 `<el-text>`). service 层不解析 Content, 仅原样写入.

**Warning signs:** D7 提交后查看 audit log, JSON 内容被当成普通文本渲染 (`[{\"type\":...}]` 显示成转义字符串).

### Pitfall 3: 鱼骨图根因勾选 → 整 SVG 重渲 → 60ms 卡顿

**What goes wrong:** 用户点「主轴磨损」勾选根因 → Vue 3 reactive 触发 `props.causes` 变更 → 整个 SVG `<svg>` 重渲 → 60ms 卡顿.

**Why it happens:** `<g v-for="cause in causes" :key="cause.id">` 每次 causes 数组变化都触发整个 `<g>` 子树重新构建.

**How to avoid:** (a) `:key="cause.ID"` 而非 `:key="index"` — 避免拖拽/删除时错位 (D-12); (b) 根因高亮通过 `<g :class="{ 'root-cause': cause.is_root }">` 切换 CSS class (state 变更触发 class 切换而非整图重渲); (c) `<line>` 用 `:stroke` 绑定 CSS 变量 (--ansi-red-700 vs --copper-500); (d) 大骨 hit-area 透明层 `<line stroke-width="24" stroke="transparent">` 分离点击事件与可视绘制.

**Warning signs:** DevTools Performance 面板, 鱼骨图勾选帧率 < 50fps.

### Pitfall 4: `ncr_ica_scopes` 三段影响校验顺序错乱

**What goes wrong:** RequiredFields[D3] 校验时, `ncr_ica_scopes` 表可能含 `stock=1行 + wip=2行 + shipped=0行`. 当前实现按 segments 集合判断, 通过; 但若用户删掉 wip 行后未删 stock 行, 则 `stock + shipped ≠ 3 段`, 校验仍通过 (因为 wip 已删) — 应要求「三段全有」否则「一段都不能有」.

**Why it happens:** 校验逻辑只查 `segments[segment] = true` 是否全部 true, 没校验「多余段不允许」.

**How to avoid:** RequiredFields[D3] 校验时, 除「三段每段 ≥1」外, 同时要求「无多余段」: `len(scopes) == 3` (D-18 三段影响每段恰好 1 行). UI 引导用户「先删全部再加」, 不要 partial 保存.

**Warning signs:** 演示时 stock 行被删, shipped 行未删, D3 校验仍通过 → D-step 表单可提交但数据残缺.

### Pitfall 5: 处置会签后 `signed_at` 不可改, admin 强制重置未写 audit

**What goes wrong:** D-24 要求签核后不可撤销; admin 走「强制重置」需填理由并写 audit. 若 service 层 `ResetSign(ctx, actor, ncrID, reason)` 忘记写 `ncr_steps` audit, 决策痕迹丢失.

**Why it happens:** ResetSign 是 D-24 的衍生功能, planner 易遗漏 audit 写入.

**How to avoid:** service `ResetSign` 必须在 tx 内同时: (1) `UPDATE ncrs SET signed_by_id=NULL, signed_at=NULL, disposition='undecided'`, (2) `UPDATE ncrs SET status='pending_disposition'` (回到处置卡点), (3) `INSERT ncr_steps Content` 写 `[AUDIT] sign reset by admin X: reason Y`.

**Warning signs:** admin 重置签核后, NCR 详情 audit log 不显示重置记录 → 决策追溯断裂.

### Pitfall 6: 鱼骨图导出 PNG 时 SVG 含 foreignObject → 浏览器兼容

**What goes wrong:** `XMLSerializer().serializeToString(svg)` 把 SVG 转字符串, 再用 `Image.src = blob URL` 加载; 部分浏览器 (Safari 早期 / Firefox 旧版) 对 SVG 内 `foreignObject` (HTML 嵌入) 支持不全 → 导出 PNG 缺「ROOT CAUSE」label.

**Why it happens:** foreignObject 是 SVG 1.1 引入, 部分浏览器实现不完整.

**How to avoid:** ROOT CAUSE label 用 SVG 原生 `<text>` 而非 `<foreignObject>`; 颜色用 CSS 变量或内联 `fill` 属性. UI 测一遍 Chrome / Edge / Safari 14+ 三浏览器 PNG 导出.

**Warning signs:** Chrome 导出 PNG OK, Safari 导出 PNG 缺 ROOT CAUSE 文字.

### Pitfall 7: `/ncrs/:id/steps/:step` 与 `/ncrs/:id/team` 路由静态段冲突

**What goes wrong:** Gin 路由 `/ncrs/:id/steps/:step` 中 `:step` 是 param, 但 `D1` `D2` ... `D8` 是字面值; 若新增 `/ncrs/:id/team` (静态段) 与 `/ncrs/:id/steps/:step` 共存, gin 解析可能把 `team` 当作 `:id` 的某路径.

**Why it happens:** Gin 路由基于 radix tree, 静态段 vs param 段顺序敏感.

**How to avoid:** 路由注册顺序: 先注册静态段 (`/ncrs/:id/team` + `/ncrs/:id/transition` + `/ncrs/:id/approve` + `/ncrs/:id/close` + `/ncrs/:id/sink-to-library`), 后注册 param 段 (`/ncrs/:id/steps/:step` + `/ncrs/:id/causes/:cid/toggle-root`). Gin 文档明确「静态路径优先于通配 param」, 但同层级注册顺序仍重要.

**Warning signs:** `GET /ncrs/3/team` 路由匹配到 `/ncrs/:id/steps/:step` (把 `team` 当作 :step).

### Pitfall 8: `ncr_ica_scopes.qty=0` 未在校验时拒绝

**What goes wrong:** D3 表单允许用户填 `qty=0` (默认), 提交后 `ncr_ica_scopes` 表存 `qty=0`. D-18 业务校验 `qty > 0` 缺失 → D3 必填校验通过, 但数据残缺.

**Why it happens:** D-18 「业务校验」段落明确要求, 但 service 层 RequiredFields[D3] 只查 segment 集合, 没查 qty>0.

**How to avoid:** RequiredFields[D3] 校验时遍历 scopes, 若 `qty <= 0` → `Validation({"qty": "必须大于 0 或删除该段"})` (D-18). UI 层 input-number min=1 兜底.

**Warning signs:** D3 提交成功, 但 NCR 详情 ICA 段显示「库存 0 件返工」 → 业务不合理.

### Pitfall 9: `verification_record_id` FK 关联 TestRecord 不存在 → 静默成功

**What goes wrong:** D20 给前端 `<el-select>` 远程搜索 TestRecord, 用户手动构造 `{verification_record_id: 9999}` 提交, service 层不校验 FK 存在 → INSERT 成功, 但 NCR 详情显示「关联记录: 9999 (不存在)」.

**Why it happens:** GORM 默认不启用 `db.ForeignKeyConstraint` 校验; `OnDelete:RESTRICT` 仅在 DELETE 时生效, INSERT 时不校验.

**How to avoid:** service `UpdateVerificationRecord(ctx, ncr, record_id)` 必须先 `tx.First(&record, record_id)` 验证 TestRecord 存在 + 校验 record.batch_id == ncr.batch_id (同批次约束).

**Warning signs:** 演示时填一个不存在的 record_id, D6 校验通过, NCR 详情显示错误引用.

### Pitfall 10: `ncr_steps` audit log 用 GORM 默认时间 → `CompletedAt` 写错

**What goes wrong:** D-10 「[AUDIT] status: x → y」行需写 `ncr_steps.CompletedAt = now()`. 但 D1/D2/.../D8 的业务步骤也要写 `CompletedAt`. 共用同一字段, audit 行的 CompletedAt 含义模糊 (是 status 变化时间, 还是 step 完成时间).

**Why it happens:** D-10 未明确 audit 行的 CompletedAt 是「status 变化时间」而非「step 完成时间」.

**How to avoid:** audit 行的 `Step` 字段用特殊值 `D_AUDIT` (新增 enum) 或 `Content` 前缀 `[AUDIT]` + 解析时按前缀识别; `CompletedAt` 统一写 now(). UI 渲染时按 `Step == D_AUDIT OR Content startsWith '[AUDIT]'` 区分 audit 与业务步骤.

**Warning signs:** NCR 详情 audit log 时间戳混乱, 用户无法判断哪行是「D2 完成」哪行是「status 变化」.

### Pitfall 11: D7 Content JSON 数组解析失败未捕获

**What goes wrong:** D7 录入 SOP/FMEA/CP 措施后, service 层 `json.Unmarshal([]byte(content))` 解析为 `[]PreventMeasure` 结构体; 若 UI 拼接 JSON 时漏引号 (e.g., `[{type:sop,...}]`), 解析 panic 或返错.

**Why it happens:** UI `<el-table>` 编辑后拼接 JSON 字符串, 字段类型转换易错.

**How to avoid:** service 层 `ParseD7Preventive(ctx, content string)` 严格 try-catch; 失败返 `ErrValidation({"content": "JSON 格式错误: <snip>"})` (前 30 字符); UI 收到错 toast「请检查 SOP/FMEA/CP 措施格式」. **不要**用 `encoding/json` 静默丢弃非法字段.

**Warning signs:** D7 提交后, NCR 详情 D7 措施表为空 (JSON 解析失败被吞).

### Pitfall 12: `problem_library` 表 NCR 摘要 root_causes_json 序列化为空数组

**What goes wrong:** D-30 `ProblemLibrarySink(ctx, ncr)` 把 NCR 根因列表存为 `root_causes_json` 字符串. 若 `ncr_causes` 表该 NCR 无 `is_root=true` 行 (D4 未填), 序列化得 `"[]"`, Phase 7 帕累托图读 `problem_library` 时按空数组处理 → 该 NCR 不参与 5M1E 分布.

**Why it happens:** SinkToLibrary 没校验「至少 1 个根因」; 即使 D4 未填也允许沉淀.

**How to avoid:** `ProblemLibrarySink` 必须校验前置条件: `len(root_causes) >= 1 AND ncr.Status == NcrStatusClosed`. 否则 `ErrNcrNoRootCause` 阻止沉淀. UI 层在「D8 结案」按钮 click 时先 fetch 详情, 若根因为空 → 禁用按钮 + tooltip「请先完成 D4 根因勾选」.

**Warning signs:** D8 结案后, problem_library 多一条「根因: []」记录, Phase 7 帕累托分布缺这一 NCR 数据.

---

## Code Examples

### Example 1: NCR 状态机 service 层完整骨架 (D-09/D-07)

```go
// internal/service/ncr/transition.go (excerpt)

package ncr

import (
    "context"
    "errors"
    "fmt"
    "time"

    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)

// allowedTransitions 字典序流转表 (D-09)。
//
//	open → containment → investigation → pending_disposition → corrective → closed
//
// 反向允许 (admin 限定, D-08):
//	containment → investigation, pending_disposition
//	investigation → pending_disposition, corrective
//	corrective → closed (单向; corrective → investigation 需 admin 强退, 走 manual transition)
var allowedTransitions = map[model.NcrStatus][]model.NcrStatus{
    model.NcrStatusOpen:               {model.NcrStatusContainment},
    model.NcrStatusContainment:        {model.NcrStatusInvestigation, model.NcrStatusPendingDisposition},
    model.NcrStatusInvestigation:      {model.NcrStatusPendingDisposition, model.NcrStatusCorrective},
    model.NcrStatusPendingDisposition: {model.NcrStatusCorrective},
    model.NcrStatusCorrective:         {model.NcrStatusClosed},
    model.NcrStatusClosed:             {},
}

// AllowedTransitions 返 ncr 当前 status 可跳转的态列表 (供 UI 服务端给出).
func AllowedTransitions(current model.NcrStatus) []model.NcrStatus {
    return allowedTransitions[current]
}

// TransitionStatus 流转 NCR 状态; 仅 admin 可调 (D-08 反向跳转限定).
func (s *Service) TransitionStatus(ctx context.Context, a actor.Actor, ncrID uint, to model.NcrStatus, reason string) (*model.Ncr, error) {
    if !a.IsAdmin() { return nil, service.ErrForbidden }
    var ncr model.Ncr
    if err := s.DB.WithContext(ctx).First(&ncr, ncrID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return nil, ErrNcrNotFound }
        return nil, fmt.Errorf("lookup ncr %d: %w", ncrID, err)
    }
    valid := false
    for _, allowed := range allowedTransitions[ncr.Status] {
        if allowed == to { valid = true; break }
    }
    if !valid { return nil, ErrNcrInvalidStatus } // 10051

    err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        if err := tx.Model(&ncr).Update("status", to).Error; err != nil { return err }
        // D-10: audit log 写入 ncr_steps
        return tx.Create(&model.NcrStep{
            NcrID: ncr.ID, Step: model.DStepD2, // 占位; audit 行靠 Content 前缀 [AUDIT] 识别
            Content: fmt.Sprintf("[AUDIT] status: %s → %s by %s at %s. Reason: %s",
                ncr.Status, to, a.Username, time.Now().Format(time.RFC3339), reason),
            OwnerID:   &a.UserID,
            CompletedAt: ptrTime(time.Now()),
        }).Error
    })
    if err != nil { return nil, err }
    return &ncr, nil
}
```

### Example 2: 鱼骨图坐标算法 + SVG 渲染 (D-12)

见 Pattern 3 上文. 核心要点:
- 60° 解析: `rad = (angle * Math.PI) / 180; ex = SPINE_END_X + RIB_LENGTH * Math.cos(rad); ey = SPINE_Y - (upper ? 1 : -1) * RIB_LENGTH * Math.sin(rad)`
- hit-area: 透明 `<line stroke-width="24">` 单独绑定 `@click`
- 根因高亮: `<g :class="{ 'root-cause': cause.is_root }">` + `:stroke="cause.is_root ? 'var(--ansi-red-700)' : 'var(--copper-500)'"`
- 三级下钻: 大骨 click → 弹 dialog, 在 dialog 内嵌子列表 (中骨 + 小骨)

### Example 3: Pending Disposition Sign 单事务 (D-22/D-24)

见 Pattern 4 上文. 核心要点:
- service 层 `Sign(ctx, ncr, actor, disposition, signNote)` tx 内同时改 disposition + signed_by/signed_at + status
- 已签核 → `ErrNcrAlreadySigned` 拒绝二次签核 (D-24)
- audit 写入 ncr_steps `[AUDIT] PendingDisposition signed by ...`

### Example 4: Pinia ncrStore + snapshot begin/commit/rollback (D-15)

见 Pattern 5 上文. 核心要点:
- `beginCauseMutation` 拍 pre-mutation 快照 (JSON deep copy)
- cause CRUD 失败 → `currentNcr.value = preMutationSnapshot` 回滚
- 沿用 Phase 2 board store 的 opCounter 模式防串行竞态 (可选, 看 planner 决定)

### Example 5: ncrStore.currentDStep 锁步校验 (D-06)

```ts
// web/src/stores/ncr.ts (excerpt)
import { defineStore } from 'pinia'

export const useNcrStore = defineStore('ncr', () => {
  // ... 既有

  function isStepCompleted(step: model.DStep): boolean {
    if (!currentNcr.value) return false
    // 服务端已返 completed_steps 数组 (NCR detail DTO 包含)
    return currentNcr.value.completed_steps?.includes(step) || false
  }

  function isStepUnlocked(step: model.DStep): boolean {
    // 锁步: 前序 D 全完成才能编辑当前 D (D-06)
    const order: model.DStep[] = ['D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8']
    const idx = order.indexOf(step)
    if (idx === 0) return true // D1 永远可编辑
    const prev = order[idx - 1]
    return isStepCompleted(prev)
  }

  function nextRecommendedStatus(): model.NcrStatus | null {
    if (!currentNcr.value) return null
    const lastCompleted = currentNcr.value.completed_steps?.slice(-1)[0]
    const map: Record<model.DStep, model.NcrStatus> = {
      D1: 'containment',
      D2: 'containment', // D2 不推进
      D3: 'pending_disposition',
      D4: 'corrective',
      D5: 'corrective',  // D5 不推进
      D6: 'corrective',  // D6 不推进
      D7: 'closed',
      D8: 'closed',      // D8 不变
    }
    return lastCompleted ? map[lastCompleted] : null
  }

  return { ..., isStepCompleted, isStepUnlocked, nextRecommendedStatus }
})
```

### Example 6: NcrListView 多维筛选 + 分页 (D-02)

```vue
<!-- web/src/views/NcrListView.vue (excerpt) -->
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { listNcrs } from '@/api/ncr'
import { useNcrStore } from '@/stores/ncr'
import type { NcrStatus, NcrSeverity } from '@/api/ncr'

const router = useRouter()
const ncr = useNcrStore()

const filters = ref({
  status: '' as NcrStatus | '',
  severity: '' as NcrSeverity | '',
  defect_code: '',
  owner_id: undefined as number | undefined,
  batch_id: undefined as number | undefined,
  page: 1,
  page_size: 20,
})

async function fetchList() {
  const env = await listNcrs(filters.value)
  ncr.items = env.data?.items || []
  ncr.total = env.data?.total || 0
}

onMounted(fetchList)
</script>

<template>
  <div class="ncr-list">
    <div class="filter-bar">
      <el-select v-model="filters.status" placeholder="状态" clearable>
        <el-option v-for="s in ['open','containment','investigation','pending_disposition','corrective','closed']" :key="s" :label="s" :value="s" />
      </el-select>
      <el-select v-model="filters.severity" placeholder="严重度" clearable>
        <el-option v-for="s in ['critical','major','minor']" :key="s" :label="s" :value="s" />
      </el-select>
      <el-input v-model="filters.defect_code" placeholder="不良分类" clearable />
      <el-button type="primary" @click="fetchList">查询</el-button>
    </div>
    <el-button type="primary" v-perm="'ncr:write'" @click="router.push('/ncrs/new')">
      + 新建 NCR
    </el-button>
    <el-table :data="ncr.items" stripe>
      <el-table-column prop="code" label="编号" width="160" />
      <el-table-column prop="title" label="标题" />
      <el-table-column prop="status" label="状态" width="140">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="severity" label="严重度" width="100" />
      <el-table-column prop="defect_code" label="不良分类" width="120" />
      <el-table-column label="操作" width="100">
        <template #default="{ row }">
          <el-button text @click="router.push(`/ncrs/${row.id}`)">查看</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination
      v-model:current-page="filters.page"
      v-model:page-size="filters.page_size"
      :total="ncr.total"
      layout="total, prev, pager, next"
      @current-change="fetchList" />
  </div>
</template>
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 状态机可跳转态硬编码在 UI | 服务端 `availableTransitions` 给 UI | Phase 5 (沿用 Phase 2 D-08 board service 模式) | 状态机扩展时 UI 不动 |
| ECharts force-graph 硬套鱼骨图 | 手写 SVG 鱼骨图 | Phase 1 锁决策 | 拓扑固定, 坐标可解析, 包体积 -700KB |
| 鱼骨图节点无上限 | 服务端硬上限 50 + UI 兜底 | Phase 5 (沿用 Phase 4 D-24 关系图谱) | 防止浏览器卡死 |
| 业务错误分散定义 | append-only `internal/service/errors.go` | Phase 1 锁决策 | 错误码 10000~10099 段统一管理, Phase 5 10050~10059 append |
| GORM 软删除 | 显式 status 字段 | Phase 1 锁决策 (BaseModel 不含 DeletedAt) | NCR 不走软删除, audit log 永久 |
| 附件 biz_type + biz_id 扁平 | 多态 FK | Phase 1 锁决策 (GORM polymorphic 不支持) | NCR `biz_type=ncr` 复用 Phase 4 模式 |

**Deprecated/outdated:**
- **NCR `Disposition = ""` (空字符串)**: 业务不允许空决议; service 层必须 reject
- **NCR 签核后可重复签**: D-24 锁; `ErrNcrAlreadySigned=10059` 拦截二次签
- **手动构造 `verification_record_id`**: service 层校验 TestRecord 存在 + 同批次

---

## Assumptions Log

> All claims tagged `[ASSUMED]` in this research. The planner and discuss-phase use this section to identify decisions that need user confirmation before execution.

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | GORM `AutoMigrate` 同时支持 ADD COLUMN 多字段 + CREATE 新表, 不需显式 transaction | Common Pitfalls #1 | 若失败, 拆成 3 次 AutoMigrate (NCR 加列 → NcrIcaScope 新表 → ProblemLibrary 新表) |
| A2 | Vue 3 `<script setup>` 中 SVG `<line :x1="SPINE_END_X">` reactive 绑定不触发整图重渲 | Common Pitfalls #3 | 若卡顿, 改用 `<line x1="800">` 静态 + `<g>` class 切换 |
| A3 | 浏览器原生 `<canvas>` + `XMLSerializer` + `Blob` URL 在 Chrome / Edge / Safari 14+ 全部支持 | Code Examples #2 | Safari 早期版本缺 SVG foreignObject → ROOT CAUSE label 缺失, 改用 `<text>` |
| A4 | Element Plus `<el-select>` `:remote-method` + `:loading` + `:remote` 支持远程搜索 + 分页 | Architecture Patterns §Pattern | 若 Element Plus 2.10.x 版本不支持, 退化为 `<el-input>` + 自写远程搜索 |
| A5 | `encoding/json` Unmarshal 失败返 `*json.SyntaxError` 含具体位置 + 字段 | Common Pitfalls #11 | 若吞错, UI 显示「措施为空」; 改为显式校验并 toast |
| A6 | GORM `OnDelete:RESTRICT` FK 在 INSERT 时不校验目标存在 (SQLite 默认) | Common Pitfalls #9 | service 层必须手动 First + 校验同批次 |
| A7 | Gin 路由注册顺序: 静态段优先于 param 段 | Common Pitfalls #7 | 若顺序错, `/ncrs/:id/team` 被解析为 `/ncrs/:id/steps/team` |
| A8 | Phase 4 `AttachmentUploader` 串行上传队列可直接复用 NCR 附件 (biz_type=ncr) | Architecture Patterns §Responsibility Map | 若 Phase 5 附件并发写导致 SQLite WAL busy, 调整串行队列策略 |
| A9 | `ncr_steps.Content` 字段无类型约束, 可同时存纯文本 + JSON 数组 + audit 行 | Common Pitfalls #2 + #10 | UI 渲染时按前缀 `[AUDIT]` / `[` 区分; service 不解析 Content |
| A10 | `ncr_ica_scopes.segment` ENUM 包含 `post_pca` 用于 D5 PCA 库存影响 (D-19) | Common Pitfalls #4 | 若 D5 不写 segment='post_pca', D19 决策失效; UI 强制 D5 表单包含 ICA 段 |

**If this table is empty:** All claims in this research were verified or cited — no user confirmation needed. (Not empty — see above. Planner should surface these to discuss-phase if any blocker-level risk.)

---

## Open Questions

### Q1: 鱼骨图节点 50 上限是否可调 (D-13)

**What we know:** D-13 硬上限 50, 与 Phase 4 D-24 关系图谱一致.

**What's unclear:** 鱼骨图节点语义是「单 NCR 全部原因」, 通常 < 20; 50 留有 2.5x 余量. 真实演示中可能只触发 5-10 节点 (5M1E 各 1-2 类别根因).

**Recommendation:** 沿用 50 上限; UI 隐藏提交按钮 + tooltip (沿用 Phase 4 04-02 D-24 模式).

### Q2: D8 结案后 NCR 是否可重新打开 (D-08 反向)

**What we know:** D-08 「NCR 状态机反向允许」 admin 可手动设置 status; closed 态在 `allowedTransitions` 中是 `{}` 终态.

**What's unclear:** closed 后 admin 是否可强退到 `corrective` 重做 D8? 现实场景: 客户投诉回来要求重新结案.

**Recommendation:** v1 不允许 (closed 终态, 与制造业实务一致: NCR 结案 = 不可撤回); v2 加 `closed → corrective` 反向 (admin 强退, 写 audit).

### Q3: `problem_library` 表 v1 字段集是否够 Phase 7 用 (D-30)

**What we know:** D-30 最小字段 `id, ncr_id, defect_code, severity, root_causes_json, pca_summary, created_at`.

**What's unclear:** Phase 7 ANLY-05 「按不良分类/产品/关键词检索历史已结案异常单」需要 product_id + batch_id + keywords 字段. v1 不加, Phase 7 schema 例外增量.

**Recommendation:** v1 字段够, Phase 7 ANLY-05 schema 增量时再加 (与 Phase 4 D-12 attachment state 同模式). planner 在 Phase 5 README 加一句「Phase 7 problem_library 表可能扩字段」.

### Q4: 鱼骨图根因勾选是否支持批量 (D-29)

**What we know:** D-29 `POST /ncrs/:id/causes/:cid/toggle-root` 是单 cause toggle.

**What's unclear:** 实务中 5M1E 多根因场景, 用户希望批量勾选 (「这一类全部根因」).

**Recommendation:** v1 单 cause toggle; v2 加批量勾选 endpoint (`POST /ncrs/:id/causes/batch-toggle-root`).

### Q5: NCR 列表是否需要按批次分组显示 (D-02)

**What we know:** D-02 「含 status/severity/defect/owner/batch 多维筛选」+ 分页; 列表项含 batch 字段.

**What's unclear:** 是否在 NCR 列表页按 batch 折叠 (类似 BatchDetailView 4-Tab 风格).

**Recommendation:** v1 扁平列表 + batch 字段可筛选; v2 加 ElCollapse 按 batch 折叠.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Node 22.x | Frontend build (`npm run build`) | ✓ (Phase 1+ 已用) | v22.17.1 LTS | — |
| npm 10.x | (no new install) | ✓ | 10.9.2 | — |
| Go 1.24 | Backend compile + cross-compile | ✓ (Phase 1+ 已用) | go1.24.5 windows/amd64 | — |
| `glebarez/sqlite` (pure Go) | SQLite driver | ✓ (Phase 1 locked) | v1.11.0 | — |
| SQLite database file | Persistence | ✓ | file-based + WAL | — |
| Vue 3 + Element Plus 2.10 + Pinia 2.3 | Frontend runtime | ✓ (Phase 1+ 已用) | — | — |

**Missing dependencies with no fallback:**
- None for compile-time. All Phase 5 deps are Phase 1/2/3/4 inherited.

---

## Validation Architecture

> Per `.planning/config.json` `workflow.nyquist_validation: true`, this section is mandatory.

### Test Framework

| Property | Value |
|----------|-------|
| Backend framework | `go test` + `github.com/stretchr/testify v1.10.0` (Phase 1 dep) |
| Backend test runner | `go test ./... -count=1` |
| Backend quick run | `go test ./internal/service/ncr/... -count=1 -v` |
| Frontend framework | Vitest (planned; not installed — see Wave 0) |
| Frontend test runner | `npm test -- --run` (after install) |
| In-memory SQLite for service tests | `file::memory:?cache=shared` (Phase 1 pattern; verified) |

### Phase Requirements → Test Map (Backend)

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| NCR-01 | POST /ncrs 自动从 NG record 携带 5 字段 | unit | `go test ./internal/service/ncr/... -run TestCreateFromRecord_AutoFields` | ❌ Wave 0 |
| NCR-01 | 越权 record_id (非本用户可见) 拒收 | unit | `go test ./internal/service/ncr/... -run TestCreateFromRecord_Forbidden` | ❌ Wave 0 |
| NCR-02 | 自动生成 `NCR-YYYYMMDD-NNN` 编号 | unit | `go test ./internal/service/ncr/... -run TestCodeGenerator_Daily` | ❌ Wave 0 |
| NCR-03 | 状态机合法流转 (open → containment) | unit | `go test ./internal/service/ncr/... -run TestTransitionStatus_Allowed` | ❌ Wave 0 |
| NCR-03 | 状态机非法跳转 (open → closed 直接) | unit | `go test ./internal/service/ncr/... -run TestTransitionStatus_Invalid` | ❌ Wave 0 |
| NCR-03 | PendingDisposition 签核 (rework 决议) | unit | `go test ./internal/service/ncr/... -run TestSign_Disposition` | ❌ Wave 0 |
| NCR-03 | 已签核禁止二次签 | unit | `go test ./internal/service/ncr/... -run TestSign_AlreadySigned` | ❌ Wave 0 |
| NCR-04 | D-step 锁步: D1 未完成时 D2 不可保存 | unit | `go test ./internal/service/ncr/... -run TestRequiredFields_DStepLock` | ❌ Wave 0 |
| NCR-04 | D-step audit log 每次 status 变化写一条 | unit | `go test ./internal/service/ncr/... -run TestTransitionStatus_WritesAudit` | ❌ Wave 0 |
| NCR-05 | D1 小组至少 1 leader | unit | `go test ./internal/service/ncr/... -run TestRequiredFields_D1_NoLeader` | ❌ Wave 0 |
| NCR-06 | D2 必填 title + What/When/Where | unit | `go test ./internal/service/ncr/... -run TestRequiredFields_D2_5W2H` | ❌ Wave 0 |
| NCR-07 | D3 ICA 三段每段 ≥1 行 | unit | `go test ./internal/service/ncr/... -run TestRequiredFields_D3_ICAMissingSegment` | ❌ Wave 0 |
| NCR-07 | D3 qty=0 拒绝 | unit | `go test ./internal/service/ncr/... -run TestAddIcaScope_QtyZero` | ❌ Wave 0 |
| NCR-08 | 鱼骨图 cause 新增 (≤50) | unit | `go test ./internal/service/ncr/... -run TestAddCause_OK` | ❌ Wave 0 |
| NCR-08 | 鱼骨图 cause 超过 50 拒收 | unit | `go test ./internal/service/ncr/... -run TestAddCause_FishboneTooLarge` | ❌ Wave 0 |
| NCR-09 | 根因勾选 (toggle-root) | unit | `go test ./internal/service/ncr/... -run TestToggleRootCause` | ❌ Wave 0 |
| NCR-10 | 5Why 三级下钻 (parent_id 树形) | unit | `go test ./internal/service/ncr/... -run TestAddCause_5WhyThreeLevels` | � Wave 0 |
| NCR-11 | D5 PCA 必填 (Content + owner + due_at) | unit | `go test ./internal/service/ncr/... -run TestRequiredFields_D5_PCA` | ❌ Wave 0 |
| NCR-12 | D6 verification_record_id FK 校验 | unit | `go test ./internal/service/ncr/... -run TestUpdateVerificationRecord_FKCheck` | ❌ Wave 0 |
| NCR-13 | D7 预防措施 JSON 解析 | unit | `go test ./internal/service/ncr/... -run TestParseD7Preventive_ValidAndInvalid` | ❌ Wave 0 |
| NCR-14 | D8 ProblemLibrarySink 写入 | unit | `go test ./internal/service/ncr/... -run TestSinkToLibrary_Valid` | ❌ Wave 0 |
| NCR-14 | D8 缺根因禁止沉淀 | unit | `go test ./internal/service/ncr/... -run TestSinkToLibrary_NoRootCause` | ❌ Wave 0 |
| RBAC | 6 新 perm 矩阵: admin/tester/viewer × 22 endpoint | handler | `go test ./internal/handler/... -run TestRBACMatrixOnNcr` | ❌ Wave 0 |
| Service layering | `internal/service/ncr/` 不引 gin/net/http | lint | `bash scripts/check_layering.sh` | ✓ (Phase 1 script) |
| CGO_ENABLED=0 linux/amd64 cross-compile | binary builds for Linux without gcc | smoke | `make cross-build-linux` | ✓ (Phase 1 Makefile) |

### Sampling Rate

- **Per task commit (BE):** `go test ./internal/service/ncr/... ./internal/handler/... -count=1`
- **Per wave merge (BE full):** `go test ./... -count=1`
- **Phase gate (full suite + cross-compile):** `make verify-foundation` (smoke-cgo + tidy + layering + test + swag + cross-build-linux)

### Wave 0 Gaps (Action items)

- [ ] `internal/service/ncr/service_test.go` — CreateFromRecord / GetDetail / Update / List / Close (含 RBAC 矩阵)
- [ ] `internal/service/ncr/transition_test.go` — TransitionStatus 合法 + 非法 + audit
- [ ] `internal/service/ncr/required_test.go` — RequiredFields D1~D8 各必填校验
- [ ] `internal/service/ncr/causes_test.go` — AddCause/ToggleRoot/DeleteCause + 50 上限 + 5Why 三级
- [ ] `internal/service/ncr/approve_test.go` — Sign + ResetSign + AlreadySigned
- [ ] `internal/service/ncr/ica_scope_test.go` — AddScope/ListScopes + 三段影响校验 + qty>0
- [ ] `internal/service/ncr/problem_sink_test.go` — SinkToLibrary + NoRootCause 拒收
- [ ] `internal/service/ncr/seed_test.go` — 2 张 NCR 种子幂等
- [ ] `internal/handler/ncr_test.go` — 22 endpoint RBAC 矩阵
- [ ] `internal/db/migrate_test.go` — append `TestNcrSchemaExceptions` (3 处增量 + 2 新表)
- [ ] `internal/db/seed_test.go` — append `TestPermissionSeedCount` (Phase 1+2+4+5 = 8+6+9+6 = 29 perm)
- [ ] `web/src/components/ncr/FishboneDiagram.vue` — 单元测试 (Vitest; 可选, computeLayout 函数)
- [ ] `web/src/stores/ncr.ts` — Pinia setup syntax + Vitest unit (可选)
- [ ] `web/src/api/ncr.ts` — 22 endpoint typed wrappers
- [ ] `vitest.config.ts` + `package.json scripts.test` — Wave 0 if Vitest is the framework choice

---

## Security Domain

> Per `.planning/config.json`, security enforcement is implicit (no explicit opt-out). Include ASVS for Phase 5.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes (handlers JWT-guarded) | `middleware.JWT(authSvc)` (Phase 1) |
| V3 Session Management | yes (Phase 1 JWT) | 24h access token, no refresh v1 |
| V4 Access Control | **yes (Phase 5 core)** | 6 新 perm 码 (D-25) + 路径级 `RequirePerm` + service-level ownership (D-26) |
| V5 Input Validation | **yes (状态机 + 必填校验)** | service 层 `TransitionStatus` + `RequiredFields[DStep]` map 是权威 |
| V6 Cryptography | partial | 文件 checksum 复用 Phase 4 (ATT-04) |
| V14 Configuration | yes | 无新增 config (Phase 5 无新 TTL 常量) |
| V15 Business Logic | **yes (状态机非法跳转 / 鱼骨图节点上限 / 处置会签)** | service 层 sentinel error 守卫 |

### Known Threat Patterns for Phase 5

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|--------------------|
| **状态机非法跳转** (tester 直调 `POST /ncrs/:id/transition` 想从 open 跳到 closed) | Elevation | service `TransitionStatus` 字典序校验 + admin 限定 (`a.IsAdmin()`); `ErrNcrInvalidStatus=10051` |
| **数据级 ownership bypass** (tester 给别人 batch 创建 NCR) | Elevation | service `CreateFromRecord` 校验 TestRecord 可见性 (`actor.HasPerm(batch:read)` + 同 batch 校验) |
| **越权签核** (tester 直调 `POST /ncrs/:id/approve`) | Elevation | path-level `RequirePerm(ncr:approve)` 仅 admin; `ErrForbidden` 拒收 |
| **重复签核** (D-24 禁止) | Repudiation | service `Sign` 校验 `ncr.SignedByID == nil` 否则 `ErrNcrAlreadySigned=10059` |
| **FK 注入** (tester 手动构造 `verification_record_id=9999`) | Tampering | service `UpdateVerificationRecord` 校验 TestRecord 存在 + 同批次 |
| **鱼骨图 DoS** (tester 录入 100+ 节点) | DoS | service `AddCause` 校验 `len(ncr_causes) < 50` 否则 `ErrNcrFishboneTooLarge=10058` |
| **状态机 audit 丢失** (admin 走 ResetSign 忘记写 audit) | Repudiation | service `ResetSign` 必须在 tx 内写 `ncr_steps [AUDIT]` 行 |
| **D7 措施 JSON 注入** (tester 提交 `[{type:__proto__,...}]`) | Tampering | service `ParseD7Preventive` 严格白名单 type 字段 + 长度限制 |
| **附件越权上传** (tester 上传到别人的 NCR) | Elevation | 复用 Phase 4 `attachment.ConfirmBatchTx` ownership 硬条件 (`uploaded_by_id == actor.UserID`) |

### Security Decisions Phase 5 MUST Document in Code

1. `internal/handler/router.go` — **22 endpoint 全部走 `middleware.JWT(authSvc)` + `RequirePerm(<perm>)`** (D-27~D-30); 状态机反向跳转 admin 限定 (`a.IsAdmin()`)
2. `internal/service/ncr/service.go` — **数据级 ownership 校验** (D-26): `actor.IsTeamMember(ncr)` OR `actor.IsNcrReporter(ncr)` OR `actor.Role == admin`
3. `internal/service/ncr/transition.go` — **字典序校验** (D-09) + **audit log 写入** (D-10) 必须同 tx
4. `internal/service/ncr/approve.go` — **签核后不可撤销** (D-24): `ncr.SignedByID != nil` 拒收二次签; `ResetSign` 写 audit
5. `internal/service/ncr/causes.go` — **节点硬上限 50** (D-13): service 层 `AddCause` 拒绝超过上限
6. `internal/service/ncr/problem_sink.go` — **前置校验**: D8 结案时必须 `len(root_causes) >= 1 AND ncr.Status == closed`

---

## Sources

### Primary (HIGH confidence within project)

- [05-CONTEXT.md](D:/code/ClaudeCode/ProMgr/.planning/phases/05-ncr-8d/05-CONTEXT.md) — D-01~D-40 (locked decisions)
- [REQUIREMENTS.md §异常单与 8D NCR-01~14](D:/code/ClaudeCode/ProMgr/.planning/REQUIREMENTS.md) — 14 acceptance criteria
- [STATE.md](D:/code/ClaudeCode/ProMgr/.planning/STATE.md) — Phase 1 architectural invariants (6 listed) + Phase 4 D-12 ADD COLUMN 先例
- [PROJECT.md](D:/code/ClaudeCode/ProMgr/.planning/PROJECT.md) — single-binary delivery + 16 人日 budget + 鱼骨图手写 SVG 锁决策
- [CLAUDE.md — Stack Patterns](D:/code/ClaudeCode/ProMgr/CLAUDE.md) — version matrix + gotchas + 「鱼骨图手写 SVG 而非套 ECharts」 Key Decision
- [internal/model/ncr.go](D:/code/ClaudeCode/ProMgr/internal/model/ncr.go) — 已有 `Ncr` / `NcrStep` / `NcrCause` / `NcrTeamMember` (Phase 1 已建 schema)
- [internal/model/test.go](D:/code/ClaudeCode/ProMgr/internal/model/test.go) — `TestRecord` / `TestRecordItem` (NCR 创建来源 INSP-07 依赖)
- [internal/model/dict.go](D:/code/ClaudeCode/ProMgr/internal/model/dict.go) — `DictDefectCategory` (NCR-02 不良分类字典来源)
- [internal/model/rbac.go](D:/code/ClaudeCode/ProMgr/internal/model/rbac.go) — 既有 23 perm 码 (Phase 1 8 + Phase 2 6 + Phase 4 9)
- [internal/model/base.go](D:/code/ClaudeCode/ProMgr/internal/model/base.go) — BaseModel (Phase 1 锁: 不含 DeletedAt)
- [internal/db/migrate.go](D:/code/ClaudeCode/ProMgr/internal/db/migrate.go) — AllModels (含 Ncr/NcrStep/NcrCause/NcrTeamMember 已建)
- [internal/db/seed.go](D:/code/ClaudeCode/ProMgr/internal/db/seed.go) — 既有 seed 模式 (Phase 1 D-21 幂等) + permDescriptions 23 行
- [internal/service/errors.go](D:/code/ClaudeCode/ProMgr/internal/service/errors.go) — BusinessError + 既有 18 Code + 18 sentinel (Phase 4 04-03 在 10042 段)
- [04-CONTEXT.md](D:/code/ClaudeCode/ProMgr/.planning/phases/04-materials/04-CONTEXT.md) — Phase 4 决策 (D-12 attachment 增 state 字段的 schema 例外先例 + D-22 perm 矩阵 + D-27 错误码 append-only)
- [04-PATTERNS.md](D:/code/ClaudeCode/ProMgr/.planning/phases/04-materials/04-PATTERNS.md) — Phase 4 service / handler / store 模式 (1:1 镜像样板)
- [03-RESEARCH.md](D:/code/ClaudeCode/ProMgr/.planning/phases/03-test/03-RESEARCH.md) — Phase 3 TestRecord 单事务模式 (NCR SubmitRecordTx 参照)
- [02-CONTEXT.md](D:/code/ClaudeCode/ProMgr/.planning/phases/02-board/02-CONTEXT.md) — Phase 2 决策 (D-11 snapshot begin/commit/rollback + D-17 RBAC 合并语义)
- [.planning/research/ARCHITECTURE.md](D:/code/ClaudeCode/ProMgr/.planning/research/ARCHITECTURE.md) — layering + DSN + DTO patterns + 「Service 禁 import gin/net/http」 invariant
- [.planning/research/STACK.md](D:/code/ClaudeCode/ProMgr/.planning/research/STACK.md) — Vue 3.5 + Element Plus 2.10 + Pinia 2.3 + Gin/GORM 版本矩阵 (HIGH; verified via Context7)
- [.planning/research/FEATURES.md §0.2 8D + §0.3 5M1E + §0.5 NCR vs Software Bug](D:/code/ClaudeCode/ProMgr/.planning/research/FEATURES.md) — 行业语境 (PendingDisposition / 5M1E 6 要素 / D5/D6 分立 / D8 双意)
- [.planning/research/PITFALLS.md §9 SVG coordinate/hit-target failures](D:/code/ClaudeCode/ProMgr/.planning/research/PITFALLS.md) — 鱼骨图 SVG 风险预警
- [docs/plans/2026-08-08-mfg-test-platform-design.md §NCR 模块设计](D:/code/ClaudeCode/ProMgr/docs/plans/2026-08-08-mfg-test-platform-design.md) — NCR 数据模型 / 状态机 / 8D 步骤 / 鱼骨图选型理由

### Secondary (MEDIUM confidence — project internals)

- [Phase 4 04-02 BFS cycle detection 选型](D:/code/ClaudeCode/ProMgr/.planning/phases/04-materials/04-PATTERNS.md) — 替代料环检测 from-dst 模式 (Phase 5 不需要, 但环检测是 Phase 5 鱼骨图三级下钻的逻辑类似点)
- [Phase 2 02-03 UI-SPEC 视觉收敛](D:/code/ClaudeCode/ProMgr/.planning/phases/02-board/) — `_tokens.css` ANSI/copper/steel 变量 (Phase 5 鱼骨图沿用)
- [Phase 1 D-23 Code generator](D:/code/ClaudeCode/ProMgr/.planning/phases/01-foundation/) — NCR 编号生成器复用 Batch.code generator 模式 (NCR-02)

### Tertiary (LOW confidence — needs validation at install/execute time)

- WebSearch on Vue 3 `<script setup>` SVG 集成 — `viewBox` + reactive `:x1` 绑定需 spike 验证
- WebSearch on Element Plus `<el-select>` 远程搜索 API — `:remote-method` + `:loading` + 分页
- WebSearch on `XMLSerializer` + `<canvas>` SVG → PNG blob — 浏览器兼容性需在 Chrome/Edge/Safari 14+ 三浏览器测
- Project-specific verifications: `bash scripts/check_layering.sh`, `make cross-build-linux`, `make verify-foundation` (Phase 1 baselines that Phase 5 must NOT regress)
- GORM `AutoMigrate` 多字段 ADD COLUMN + 新表 CREATE 同跑兼容性 — 需 Phase 5 first migrate 验证

---

## Metadata

**Confidence breakdown:**
- **Standard stack:** **HIGH** — 0 新增依赖; 所有库已在 Phase 1/2/3/4 落地 + slopcheck 验证
- **Architecture:** **HIGH** — 1:1 镜像 Phase 2/4 模式 (handler 22 endpoint + service 子包 + Pinia store + 路由注册顺序); 鱼骨图 SVG 是 Phase 1 锁决策
- **Pitfalls:** **MEDIUM** — 12 个 pitfall, 多数来自项目 PITFALLS.md 直接派生 + Phase 4 D-12 schema 例外类比; Pitfall #1 / #3 / #11 是 reasoning 扩展, 需 first-migrate + first-render 验证
- **Validation Architecture:** **MEDIUM** — Go test framework Phase 1-locked; Frontend test framework (Vitest) 未安装 — Wave 0 决定
- **Schema 3 处例外增量:** **MEDIUM** — 与 Phase 4 D-12 attachment state+temp_until 同模式 (glebarez/sqlite ALTER TABLE ADD COLUMN), 但同时跑需 first-migrate 验证

**Research date:** 2026-08-08
**Valid until:** 2026-09-08 (30 days for stable library behavior; 7 days for GORM AutoMigrate multi-column verification)

**Sources count:** Project docs (22 cited URLs); WebSearch (0 queries; 浏览器原生 API 无需外部验证); npm registry (0 version checks; 无新依赖). No slopcheck needed; 0 NEW packages.

---

*Phase 5 NCR/8D research complete. Ready for planning.*
