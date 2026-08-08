# Phase 3: Test - Context

**Gathered:** 2026-08-08
**Status:** Ready for planning

## Phase Boundary

Phase 3 交付**检验数据**（INSP-01 ~ INSP-07）：检验项字典管理 + 动态表单 + 自动 OK/NG 判定 + 整表校验 + 主表/子表/附件单事务 + NG 一键跳 NCR。是核心质量闭环的「数据采集」环节。Phase 5 NCR/8D 强依赖此处产出的 NG 数据（INSP-07 → NCR-01）。Phase 4 附件子系统的 `ConfirmBatchTx` 在本阶段被嵌套进 record 提交事务，实现 INSP-06。

本阶段不动 schema（Phase 1 D-01 已一次性建完全部 20+ 表，含 `test_params` / `test_records` / `test_record_items`）。

**唯一 schema 增量**（如确有必要）：新建 `dict_test_categories` 字典表（见 D-02）。其他沿用 Phase 1 已建 schema。

## Implementation Decisions

### TestParam 字典归属（INSP-01）
- **D-01:** TestParam 走**全局 + 产品级叠加**双层语义：`ProductID = NULL` 为全局项（适用于所有产品）；`ProductID = X` 为产品级项（仅该产品可见）。新建检验记录时表单下拉源 = `[全局项] ∪ [当前产品项]`，按 `code` 唯一去重。`code` 全库唯一索引（Phase 1 D-07 已建），全局与产品级不可同 code（提交时 service 校验返 `VALIDATION_FAILED`）。
- **D-02:** TestParam.category（分类）**新建独立字典表 `dict_test_categories`**（不要复用 `dict_defect_categories` —— 后者是 NCR 不良分类，语义不同）。表结构沿用 `DictDefectCategory` 同形态：`{code, name, parent_code, sort_order, enabled}`，Phase 1 schema 增量唯一点。种子预填：「尺寸 / 性能 / 外观 / 电气 / 环境 / 可靠性」6 大类（parent_code=""）+ 若干子类（如外观下：划伤 / 色差 / 异物）。
- **D-03:** 字典管理 UI **内嵌 ProductDetailView 新增「检验项」tab**（沿用 MaterialDetailView 4-Tab 模式）。Tab 自左向右：**基本信息 / 检验项 / 供应商 / 替代料**（如该产品还有物料则跟 MaterialDetailView 共享模板）；该 tab 同时显示全局项（标记「全局」）与产品级项。`v-perm` 控制：仅 `testparam:write` 权限（admin）可见「+ 添加项」按钮。
- **D-04:** 全局与产品级在同一 Tab 显式区分：每行加 badge「全局 / 产品级」。添加项时 dialog 含「类型」单选（全局 / 产品级）—— admin 选全局则 ProductID=NULL，选产品级则 ProductID=当前产品。

### OK/NG 判定规则（INSP-04 / INSP-05）
- **D-05:** 数值型（ParamType=number）边界判定**走闭区间语义**：`LSL ≤ 实测值 ≤ USL` 判 OK，边界值自身 OK（即 LSL/USL 本身是合格的临界点）。UI 提示文本「规格范围：[LSL, USL]」（中括号表示包含）。
- **D-06:** 非数值型（text / enum / bool）**走人工判定**：用户手动选 OK / NG / NA，不做自动判。表单对应控件：text → el-input + radio（OK/NG/NA）；enum → el-select（候选来自 Param.Options JSON）+ radio；bool → radio（true=OK / false=NG）+ radio override。
- **D-07:** 空值 / NaN / Required 校验组合：
  - `required=true`（Param 默认）：空值（含 trim 后空字符串、null）→ 整表校验失败，定位到该行。
  - `ParamType=number`：额外拒 NaN / Infinity（前端 type=number 不让输入，但 service 层 `math.IsNaN` / `math.IsInf` 兜底）。
  - `required=false`：空值允许，但 number 空值不参与判定（Judgement=TBD，UI 标灰）；text/enum/bool 空值由用户决定 NA。
  - 校验顺序：先校验 required + 类型 + NaN，再算判定（OK/NG/NA/TBD）。
- **D-08:** 整单 Result 聚合规则：**任一 item.Judgement=NG → Record.Result=NG**；全部 OK → OK；否则（含 NA/TBD）→ TBD。提交时前端先按本地 items 算出 Result，service 层在事务内**用权威 items 重新聚合**防 client 篡改。

### 主表/子表/附件单事务（INSP-06）
- **D-09:** 提交链编排：`TestRecord` + `TestRecordItem` + 附件 confirm **走单 GORM `db.Transaction`**。Phase 3 service 方法 `Submit(ctx, recordInput, itemsInput, attachmentIDs)` 接收后：
  1. tx 开始 → `INSERT test_records` → 拿 record.ID
  2. 逐 `INSERT test_record_items`（含 SnapshotUSL/LSL 快照）
  3. 调 `attachmentSvc.ConfirmBatchTx(ctx, tx, "test_record", record.ID, attachmentIDs)` —— **共享同一个 `*gorm.DB` tx handle**，避免嵌套事务
  4. 聚合 record.Result（任一 NG → NG；全 OK → OK；否则 TBD）
  5. tx 提交。任何一步失败整体回滚。
- **D-10:** 失败回滚：**DB 整体回滚**（record / items / attachment confirm 全 `ROLLBACK`），但**附件物理文件不删** —— temp 文件留在磁盘，由 Phase 4 cron `RunGC()` 24h 后清。理由：用户可能正在重传或排查，不立即删物理文件避免连锁误删；与 Phase 4 D-14「temp→confirmed 状态机 + RunGC」原义一致。
- **D-11:** 用户体验：表单 **先上传附件 → 后端返 temp 记录 ID 集合 → 再提交表单**。提交时把 ID 集合随主表一并 POST。Phase 3 不实现「同请求 multipart 边提交表单边上传」—— 沿用 Phase 4 D-18 上传接口模式，复杂度可控。
- **D-12:** Record **提交后锁定**（新增 `status` 字段或在 service 层加 lock 标记位 —— **不增表**，用 `BaseModel.UpdatedAt` + 软锁字段不可靠；方案：在 service 层创建时设 `record.LockedAt *time.Time`，提交后填充，service 操作前校验非空则返 `ErrRecordLocked`）。纠错走「冲销」—— 新建一条 reverse record（`negative=true` 或在 remark 标「冲销 X 号」），不直接改原 record。保护 SnapshotUSL/LSL 快照的历史语义。

### NG→NCR 跳转边界（INSP-07）
- **D-13:** Phase 3 **不发起 NCR 创建**，仅在 NG 行的判定 cell 旁加「生成 NCR」按钮 + ElPopover 提示「将携带 7 字段上下文跳转」。点击后 `router.push({ name: 'ncr-new', query: { from: 'test_record', record_id, item_id, param_id, product_id, batch_id, task_id, defect_code, measured_value, lsl, usl, sample_no } })`。NCR 创建页路由（Phase 5 实现）在挂载时读 URL query，缺失则提示「请手动填写」。
- **D-14:** 携带的 11 字段：product_id / batch_id / task_id / record_id / item_id / param_id / defect_code / measured_value / lsl / usl / sample_no。NCR 表已有 `BatchID/TaskID/RecordID` 外键索引（Phase 1 D-07），URL 只增 8 项 context 字段，NCR 创建页根据 `record_id + item_id` 反拉剩余（如 product_id/batch_id 反查）。Phase 5 NCR 创建页**主表单数据预填优先级**：URL query > 用户手填 > 默认值。
- **D-15:** `TestRecordItem.DefectCode` 在 Phase 3 表单里**允许预填**：当 item 判定为 NG 时，强制弹出 ElDialog 让用户从 `dict_defect_categories` 字典下拉选择 defect_code（多对一，一个 NG 项最多挂一个 defect_code，schema `varchar(64)` 单值）。不预填的 NG 项也允许提交（用户可在 NCR 创建页重选）。
- **D-16:** Phase 3 UI 走 Popover + 跳转（**不预创建 NCR draft**、不一步同提交）。Phase 5 NCR 创建页的职责：识别 URL `from=test_record` query，展开「来自 NG 检验项」标识 banner，NCR 创建后回填 `Ncr.RecordID = record_id`（外键已建 Phase 1）。

### 信息架构
- **D-17:** BatchDetailView 「检验」tab（Phase 2 D-01 已占位）填满：tab 主体为该 batch 下所有 TestRecord 的列表（按 TestedAt 倒序），含：record_id / task_title / sample_no / result（OK/NG/TBD badge）/ tested_by / 操作（查看 / 新建）。点击「新建」进入 `TestRecordFormView`（独立路由 `/batches/:batch_id/test-records/new?task_id=` 或挂在 `/tasks/:task_id/test-records/new`）；点击「查看」进入 `TestRecordDetailView`（单 record 详情 + items + 附件 + NG NCR 入口）。
- **D-18:** 顶层路由新增 4 个 Vue 文件（路径 ownership 与 Phase 2 / Phase 4 不冲突）：
  - `web/src/views/TestRecordFormView.vue`（新建/编辑 record）
  - `web/src/views/TestRecordDetailView.vue`（record 详情，含 items 表 + 附件区 + NG 行「生成 NCR」按钮）
  - `web/src/views/TestRecordListView.vue`（批次下 record 列表，独立路由 `/batches/:batch_id/test-records` 可选；如不独立可仅以 BatchDetailView tab 内嵌）
  - `web/src/views/ProductDetailView.vue`（Phase 1 已有，加「检验项」tab D-03）
- **D-19:** Pinia 新增 `testRecordStore`：当前 record / items / 表单 dirty 状态 / 上传中的附件 ID 列表 / 提交中 loading 状态。**不与 board store / material store 共享**—— 业务域独立。
- **D-20:** 后端 service 包结构（与 Phase 2 board / Phase 4 material 平级）：
  - `internal/service/testparam/`（dict 字典管理 + TestParam CRUD）
  - `internal/service/testrecord/`（record 提交、item 聚合、NCR 跳转 URL 生成）
  - `internal/service/dict/`（dict_test_categories 字典 + dict_defect_categories 复用接口；本阶段不另起 `dict_defect` 包—— 已有 dict 表在 `internal/model/dict.go`，seed 扩展点）
  - handler 文件：`internal/handler/testparam.go` + `internal/handler/testrecord.go` + `internal/handler/dict.go`（如需）

### API 端点
- **D-21:** 新增权限码（写 `permissions` + `role_permissions` seed）：
  - `testparam:read` → 全员
  - `testparam:write` → admin only
  - `testrecord:read` → 全员（含 viewer）
  - `testrecord:create` → admin + tester
  - `testrecord:update` → admin + tester（**外加** service 层 record.LockedAt 拦截）
  - `testrecord:submit` → admin + tester（独立 perm，便于精细控制）
- **D-22:** REST 端点（沿 Phase 1 信封 + RBAC + D-22 perm 码）：
  - **TestParam**：`GET /test-params?product_id=&scope=`（scope=global|product；global=product_id=null）、`GET /test-params/:id`、`POST /test-params`、`PUT /test-params/:id`、`DELETE /test-params/:id`
  - **TestRecord**：`POST /tasks/:task_id/test-records`（提交 record + items + attachment_ids 单事务）、`GET /tasks/:task_id/test-records`（某 task 下 list）、`GET /test-records/:id`（详情含 items + 附件）、`GET /batches/:batch_id/test-records`（批次下 list，给 tab 用）
  - **dict_test_categories**：`GET /dict/test-categories`（树形展开含子类）、`POST /dict/test-categories`（admin）、`PUT /dict/test-categories/:id`（admin）、`DELETE /dict/test-categories/:id`（admin）。沿用 dict 表统一管理形态。

### 种子数据（与 Phase 1/2/4 seed 合并注意）
- **D-23:** TestParam 种子：
  - **全局**（ProductID=NULL）6 大类各预填 1-2 项（尺寸 / 性能 / 外观 / 电气 / 环境 / 可靠性），约 10 个全局项。
  - **产品级**：seed 3 个产品，每个产品 3-5 个产品级项（如 PRJ001-EVT-01 批次的产品有「PCB 厚度 / 元件焊接温度」等专属项）。seed 中含 1 项 `ParamType=enum`（如 LED 颜色 红/绿/蓝）和 1 项 `ParamType=text`（如外观描述）。
  - **包含 1 项触发 NG 演示**：seed 某 record 含 1 个 NG item（实测 5.5 / USL 5.3），便于 demo 「生成 NCR」按钮可点。
- **D-24:** dict_test_categories 种子（6 大类 + 10 子类）：
  - 尺寸（子类：长度 / 直径 / 厚度）
  - 性能（子类：电气 / 机械 / 热学）
  - 外观（子类：划伤 / 色差 / 异物 / 字符）
  - 电气（子类：电压 / 电流 / 功率 / 阻抗）
  - 环境（子类：温度 / 湿度 / 振动）
  - 可靠性（子类：老化 / 寿命 / MTBF）

### Phase 5 衔接
- **D-25:** NCR 创建页（Phase 5）需识别 `from=test_record` URL query，预填 NCR.Title（默认：`{param_name} NG 异常 @ {sample_no}`）、关联 `RecordID` + `BatchID` + `TaskID`、`DefectCode` 已带 `dict_defect_categories` 单值。Phase 3 不实现 NCR 路由，仅确保 URL query 完整且 `record_id+item_id` 反查友好。
- **D-26:** Phase 5 NCR 创建后回填 `Ncr.RecordID`（外键已建 Phase 1）—— Phase 5 NCR 列表页（`/ncrs`）可按 record_id 反查 NG 来源 record（典型回流场景：tester 在 record 详情页看到 NCR 链接，点击回跳 NCR）。

### Claude's Discretion

下列战术细节由 planner / executor 自行决定（已与用户确认不在决策范围）：
- TestRecord 锁定字段落点：在 `test_records` 表加 `locked_at *time.Time` 列 vs 在 service 层用 `updated_at + 时间窗` 判断 —— 推荐前者但可调
- `value_text` / `value_num` 双字段并存形态（schema 已定）下，前端控件切换逻辑（ParamType=number 改 text 时清空值，反之亦然）
- attachment_id 集合在前端表单的临时存储（store vs form model vs 单独 ref）
- TestRecord 列表分页元信息（Phase 1 D-15 信封沿用）
- Submit 失败时前端回滚幅度（清空 items vs 保留用户已输入）

## Canonical References

Downstream agents MUST read these before planning or implementing.

### Project context
- `.planning/PROJECT.md` — 项目定位 / 核心价值（Quality Loop）/ 16 人日预算 / 已锁决策
- `.planning/REQUIREMENTS.md` §检验数据 (INSP-01~07) — 完整 7 项验收口径
- `.planning/STATE.md` — Phase 1 架构不变量 6 项 + 已锁决策（`is_blocked` / `is_terminal` / 整列重排 / 乐观更新 / 双端 RBAC / `glebarez/sqlite`）+ Phase 2/4 累加（事务嵌套 / 附件 temp 状态机）
- `.planning/ROADMAP.md` — Phase 3 成功标准 5 条 + 与 Phase 5 的依赖边（NCR 依赖 TestRecord）

### Prior phase context
- `.planning/phases/01-foundation/01-CONTEXT.md` — Phase 1 已锁决策全集（D-01~D-23），本阶段沿用 D-01 不改表原则 + D-10 RBAC 中间件 + D-14/15/16 API 信封 + D-17 前端骨架
- `.planning/phases/02-board/02-CONTEXT.md` — Phase 2 决策（D-01 BoardView tab 模式 / D-11 乐观更新 + 失败回滚 / D-21 vuedraggable / D-22 El-card）+ Phase 2 已建 BatchDetailView 的「检验」tab 占位
- `.planning/phases/04-materials/04-CONTEXT.md` — Phase 4 决策（D-13 temp→confirmed 状态机 / D-14 手动清理接口 / D-16 附件预览 / D-18 上传接口 + ConfirmBatch / D-23 附件端点全集）—— 本阶段 INSP-06 嵌套 ConfirmBatch 的关键参考

### Research
- `.planning/research/PITFALLS.md` §Pitfall 5 — **Master/detail/attachment writes are only partially transactional**（INSP-06 直接命中，事务编排核心）
- `.planning/research/PITFALLS.md` §Pitfall 8 — **Dynamic Element Plus form paths stop `validate()` from finding rows**（INSP-05 整表校验关键）
- `.planning/research/PITFALLS.md` §Pitfall 10 — **Attachment upload lifecycle is mistaken for a single upload request**（INSP-06 上传体验）
- `.planning/research/FEATURES.md` §制造业语汇（OK/NG / USL/LSL / SIP / 检验规范）
- `.planning/research/ARCHITECTURE.md` — 单二进制 / 分层意图 / Service 禁 import gin 不变量
- `.planning/research/SUMMARY.md` §实施模式 — 阶段切分 / Phase 3 沿用 Phase 1/2/4 不变量

### Authoritative design doc
- `docs/plans/2026-08-08-mfg-test-platform-design.md` §3.4 检验数据 — TestParam / TestRecord / TestRecordItem 数据模型 + §4.2 动态检验表单（USL/LSL 提示、Tag 即时染色、+ 添加检验项）

### Existing implementation (Phase 1 + 2 + 4 已交付)
- `internal/model/test.go` — 已建 `TestParam` / `TestRecord` / `TestRecordItem` schema（ParamType 4 类 + Judgement 4 态 + SnapshotUSL/LSL）
- `internal/model/dict.go` — 已建 `DictDefectCategory` / `DictStageGate`（本阶段新增 `dict_test_categories` 时沿用同形态）
- `internal/model/ncr.go` — 已建 `Ncr.RecordID` / `TaskID` / `BatchID` 外键（Phase 5 NCR 创建可 join）
- `internal/handler/router.go` — 现有路由注册模板，本阶段 append `/test-params` / `/test-records` / `/dict/test-categories`；**不动 Phase 2/4 路由**
- `internal/service/attachment/confirm.go` — `ConfirmBatchTx(ctx, tx, bizType, bizID, attachmentIDs)` 已实现，本阶段嵌套调用
- `internal/service/errors.go` — 现有 `ErrForbidden` 哨兵，本阶段新增 `ErrRecordLocked` / `ErrTestParamCodeConflict` / `ErrTestParamNotFound` / `ErrTestRecordNotFound`
- `internal/middleware/{actor_gin,jwt,rbac}.go` — `RequirePerm(c, "x:y")` 中间件 + Actor ctx 注入
- `web/src/views/BatchDetailView.vue` — 已建批次详情 + 3 tabs（概览 / 看板 / 检验占位），本阶段填「检验」tab
- `web/src/views/ProductDetailView.vue` — 已建产品详情，本阶段加「检验项」tab
- `web/src/views/MaterialDetailView.vue` — 4-Tab 模式可复用（基本信息 / 供应商 / 替代料 / 关系图谱）参考
- `web/src/stores/{board,material}.ts` — Pinia store 模式可复用（testRecordStore 沿用 setup syntax）
- `web/src/api/{client,interceptors}.ts` — axios 拦截器已配置 Bearer / 401 / 非 0 code 弹 toast

## Existing Code Insights

### Reusable Assets
- **`attachment.ConfirmBatchTx(ctx, tx, bizType, bizID, ids)`** — INSP-06 单事务的关键。Phase 3 service 提交时直接调用，传入主 tx handle。
- **`Attachment.BizType = "test_record"` 常量** — 新增 `internal/model/attachment.go` 中的 `BizTypeTestRecord = "test_record"`（沿用 Phase 4 `BizTypeMaterial` 模式）。
- **`TestParam.ProductID` nullable** — Phase 1 schema 已支持全局 / 产品级叠加（D-01），无需新增字段。
- **`TestRecordItem.SnapshotUSL/LSL`** — Phase 1 已建快照字段（D-12 锁语义）。
- **路由 envelope `OK(c, gin.H{...})` / `Fail(c, code, msg)`** — Phase 1 已建，本阶段沿用。
- **`web/src/components/`**（如有） — ElTableV2 / DslInput 等 Phase 4 已建组件，本阶段可借鉴（特别是 el-upload 串行队列）。

### Established Patterns
- **三层分层**：handler (参数校验 + 信封) / service (业务 + Actor 判权 + 单事务) / model (GORM)。Service 必须不 import gin/net/http（CI grep gate）。
- **Actor 注入 ctx**：`service.Xxx(ctx, ...)` 拿 `actor.FromCtx(ctx)` 判权。
- **API 信封**：业务错误（校验失败、锁定不能改）→ HTTP 200 + code≠0；权限 / 资源缺失 → 真 HTTP 4xx + 同一信封。
- **事务嵌套**：`db.Transaction(func(tx *gorm.DB) error { ... })` 内调 `attachment.ConfirmBatchTx(ctx, tx, ...)` 共享同一 tx handle（Phase 4 ConfirmBatch 已实现此模式）。
- **乐观更新 + 失败回滚**（Phase 2 D-10/11）—— 检验记录新建/编辑表单不涉及拖拽，可简化（无乐观更新），但失败时仍 toast 错误并保留用户输入。
- **Sort numbering 10-based gap**（Phase 2 D-23）—— 不适用本阶段。
- **路由注册顺序**：API → Swagger → /uploads → /assets → NoRoute（架构不变量 #5），新路由 append 在 v1 组内。

### Integration Points
- **路由**：`internal/handler/router.go` v1 组 append `/test-params` / `/test-records` / `/dict/test-categories`。Phase 3 不动 Phase 2/4 路由。
- **embed / SPA fallback**：前端新建 `TestRecordFormView` / `TestRecordDetailView` / `TestRecordListView` 走 `web/src/router/index.ts` 加路由。
- **Swagger**：所有新 endpoint 必须中文 `// @Summary` + 英文 `Tags: "testparam" / "testrecord" / "dict"` + 完整 Param/Success/Failure。`swag init` 在 Phase 3 收尾或后续阶段任一时点跑一次即可。
- **DB**：本阶段使用 `promgr.db`（主线）—— Phase 4 已合并。如与 Phase 4 并行启动需 DB 隔离（`promgr_phase3.db`，env 切）。
- **权限种子扩展**：在 `permissions` + `role_permissions` 表 patch seed，新增 D-21 列出的 6 条权限码；启动时 sync.Map 缓存加载。
- **附件集成**：Phase 3 service 调 `attachmentSvc.ConfirmBatchTx` 时需要把 `attachment` service 通过 DI 注入 `cmd/server/main.go`（沿 Phase 4 04-01 D-27 的 append-only 模式）。

## Specific Ideas

- **演示叙事开场**：admin 登录 → 进 PRJ001 → 进 EVT-01 → 切到「看板」tab → 拖「待测」到「测试中」→ 点工单「录入检验数据」→ 表单展开：选检验项「电压」自动带出单位 V + 提示「3.0 ~ 5.0」→ 录 5.5 → 实时 NG 红色染色 → 强制弹「不良分类」下拉选「电气/超压」→ 提交 → 整表锁定 → 弹「生成 NCR」按钮 → 点击跳 NCR 创建页（预填 11 字段）→ Phase 5 创建 NCR。
- **演示切角色**：tester 登录 → 进同工单 → 同样可新建检验记录（tester + testrecord:create）→ 但 TestParam 字典管理按钮消失（testparam:write 仅 admin）→ viewer 登录 → 列表只读，无任何提交按钮。
- **演示单事务**：故意在 Phase 3 service 制造一个错误（如 attachment_id 不属于 actor），看 record / items / confirm 三表全部不回滚（断言：再查 record 不存在，attachment 仍 temp），验证 Pitfall 5 已闭环。
- **关键代码定位**（演示可讲）：
  - 提交单事务编排 → `internal/service/testrecord/submit.go:SubmitRecordTx()`
  - 嵌套 ConfirmBatch 共享 tx → `internal/service/testrecord/submit.go` 调 `attachmentSvc.ConfirmBatchTx(ctx, tx, ...)`
  - 整单 Result 聚合 → `internal/service/testrecord/aggregate.go:AggregateRecordResult(items)` + 提交时 service 层复算防 client 篡改
  - 全局+产品级合并查询 → `internal/service/testparam/list.go:ListMerged(productID)` (`Where(product_id = ? OR product_id IS NULL)`)
  - NG→NCR 跳转 URL 生成 → `internal/service/testrecord/ncr_handoff.go:BuildNcrHandoffURL(item)` 返 `map[string]string` 给前端 router.push
  - 锁定拦截 → `internal/service/testrecord/update.go:checkLocked(record)`

## Deferred Ideas

- **TestRecord 的 reverse 冲销 record 自动生成逻辑**（D-12 提及但未实现）—— 留 v2，本阶段仅在 README 说明「纠错新建 record」。
- **NG→NCR 跳转前的预览确认弹窗**（让用户复核 URL query 携带字段）—— 当前实现是 Popover 提示 + 直接跳转；如评审者要求展示可加。
- **TestRecord 详情页的 SPC 控制图（Xbar-R）** —— v2 需求（PROJECT.md v2 Requirements 已列）。
- **TestParam 的批量导入 / 导出 Excel** —— v2 需求，演示用 seed 足够。
- **dict_test_categories 的可视化树形管理 UI** —— 当前列表 + parent_code 字段已够用，可视化编辑器留 v2。
- **NCR 跳转后回流 link**（record 详情页显示「已开 NCR X」反向 link）—— 留 Phase 5 NCR 创建页实现，本阶段仅确保 `Ncr.RecordID` 外键语义。
- **Record 锁定后的 admin 解锁** —— v2 需求，本阶段硬锁定。

---

*Phase: 3-Test*
*Context gathered: 2026-08-08*