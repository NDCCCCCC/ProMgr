# Phase 3: Test - Research

**Researched:** 2026-08-08
**Domain:** Inspection data + dynamic form + OK/NG + transactional submit + NG→NCR handoff
**Confidence:** HIGH (existing patterns from Phase 1/2/4 are well-established and pinned); MEDIUM (lock column choice + dynamic form `:prop` template-literal pitfall need runtime confirmation)

---

<user_constraints>
## User Constraints (from 03-CONTEXT.md)

### Locked Decisions

**TestParam 字典归属（INSP-01）**
- **D-01:** TestParam 双层语义：`ProductID = NULL` 全局项，`ProductID = X` 产品级项；表单下拉源 = 全局项 ∪ 当前产品项，按 `code` 去重；`code` 全库唯一
- **D-02:** 新建独立字典表 `dict_test_categories`（不复用 `dict_defect_categories` —— 后者是 NCR 不良分类）；表结构同 `DictDefectCategory` 形态 `{code, name, parent_code, sort_order, enabled}`；预填「尺寸/性能/外观/电气/环境/可靠性」6 大类 + 子类
- **D-03:** 字典管理 UI 内嵌 ProductDetailView 新增「检验项」tab（沿用 MaterialDetailView 4-Tab 模式）；`v-perm` 控制「+ 添加项」按钮
- **D-04:** 每行 badge「全局/产品级」显式区分；添加项 dialog 含「类型」单选

**OK/NG 判定（INSP-04/05）**
- **D-05:** 数值型闭区间：`LSL ≤ 实测值 ≤ USL` → OK，边界自身 OK；UI 提示文本「规格范围：[LSL, USL]」
- **D-06:** 非数值型（text/enum/bool）人工判定 OK/NG/NA；UI：text → el-input + radio；enum → el-select + radio；bool → radio
- **D-07:** 校验顺序：先 required + 类型 + NaN，再算判定；空值允许时 number 空值不参与判定（Judgement=TBD，UI 标灰）；required=true + 空 → 整表失败
- **D-08:** 整单 Result 聚合：任一 NG → Record.Result=NG；全 OK → OK；否则（含 NA/TBD）→ TBD；service 层在事务内**用权威 items 重新聚合**防 client 篡改

**主表/子表/附件单事务（INSP-06）**
- **D-09:** 提交链单 `db.Transaction`：`INSERT test_records` → `INSERT test_record_items`（含 SnapshotUSL/LSL）→ `attachmentSvc.ConfirmBatchTx(ctx, tx, "test_record", record.ID, attachmentIDs)` 共享 `*gorm.DB` tx handle
- **D-10:** 失败整体回滚，**附件物理文件不删**（temp 留盘 → Phase 4 cron `RunGC()` 24h 后清）
- **D-11:** UX：先上传附件 → 后端返 temp 记录 ID 集合 → 再提交表单（与 Phase 4 D-18 同模式，不实现「同请求 multipart 边提交边上传」）
- **D-12:** Record 提交后锁定：service 层 `record.LockedAt *time.Time`，提交后填充，操作前校验非空则返 `ErrRecordLocked`；纠错走新建 reverse record（不在 Phase 3 实现，留 v2）

**NG→NCR 跳转边界（INSP-07）**
- **D-13:** Phase 3 不发起 NCR 创建；NG 行加「生成 NCR」按钮 + ElPopover 提示；点击 `router.push({ name: 'ncr-new', query: { from: 'test_record', ... } })`
- **D-14:** URL 携带 11 字段（product_id / batch_id / task_id / record_id / item_id / param_id / defect_code / measured_value / lsl / usl / sample_no）；Phase 5 NCR 创建页主表单数据预填优先级：URL query > 用户手填 > 默认值
- **D-15:** `TestRecordItem.DefectCode` 在表单允许预填：item 判 NG 时强制弹 ElDialog 选 `dict_defect_categories`；不预填也允许提交
- **D-16:** Phase 3 走 Popover + 跳转（**不预创建 NCR draft**）；Phase 5 创建页识别 URL `from=test_record` + 预填 RecordID

**信息架构**
- **D-17:** BatchDetailView 「检验」tab 填满：tab 主体为该 batch 下 TestRecord 列表（按 TestedAt 倒序）；新建/查看跳独立路由
- **D-18:** 顶层 4 路由：`TestRecordFormView`（`/batches/:batch_id/test-records/new?task_id=` 或 `/tasks/:task_id/test-records/new`）+ `TestRecordDetailView` + `TestRecordListView`（可选内嵌 tab）+ `ProductDetailView` 新增「检验项」tab
- **D-19:** Pinia 新增 `testRecordStore`：当前 record/items/dirty/上传中附件 ID 列表/提交 loading；不与 board/material store 共享
- **D-20:** 后端 service 包：`internal/service/testparam/` + `internal/service/testrecord/` + `internal/service/dict/`（沿用 Phase 4 dict 包形态）；handler: `internal/handler/{testparam,testrecord,dict}.go`

**API 端点**
- **D-21:** 新权限码（写 permissions + role_permissions seed）：
  - `testparam:read` → 全员
  - `testparam:write` → admin only
  - `testrecord:read` → 全员（含 viewer）
  - `testrecord:create` → admin + tester
  - `testrecord:update` → admin + tester（**外加** service 层 record.LockedAt 拦截）
  - `testrecord:submit` → admin + tester（独立 perm）
- **D-22:** REST 端点：
  - TestParam：`GET /test-params?product_id=&scope=` + `GET /test-params/:id` + `POST /test-params` + `PUT /test-params/:id` + `DELETE /test-params/:id`
  - TestRecord：`POST /tasks/:task_id/test-records`（含 items + attachment_ids）+ `GET /tasks/:task_id/test-records` + `GET /test-records/:id`（含 items + 附件）+ `GET /batches/:batch_id/test-records`
  - dict_test_categories：`GET /dict/test-categories`（树形）+ `POST /dict/test-categories`（admin）+ `PUT /dict/test-categories/:id`（admin）+ `DELETE /dict/test-categories/:id`（admin）

**种子**
- **D-23:** TestParam 种子：6 大类各 1-2 项全局项（约 10 个）+ 3 产品各 3-5 产品级项 + 1 项 enum + 1 项 text + 1 项 record 含 NG item
- **D-24:** dict_test_categories 种子：6 大类 + 10 子类

**Phase 5 衔接**
- **D-25:** NCR 创建页（Phase 5）识别 `from=test_record` URL query，预填 NCR.Title 默认 `{param_name} NG 异常 @ {sample_no}` + 关联 RecordID/BatchID/TaskID + DefectCode
- **D-26:** Phase 5 NCR 创建后回填 `Ncr.RecordID`，NCR 列表页按 record_id 反查

### Claude's Discretion

- TestRecord 锁定字段落点：`test_records` 加 `locked_at *time.Time` 列 vs service 层用 `updated_at + 时间窗` —— **推荐前者但可调**
- `value_text` / `value_num` 双字段并存形态下前端控件切换逻辑（ParamType=number 改 text 时清空值，反之亦然）
- attachment_id 集合在前端表单的临时存储（store vs form model vs 单独 ref）
- TestRecord 列表分页元信息（沿用 Phase 1 D-15 信封）
- Submit 失败时前端回滚幅度（清空 items vs 保留用户已输入）

### Deferred Ideas (OUT OF SCOPE)

- TestRecord reverse 冲销 record 自动生成逻辑（D-12 提及未实现）—— v2
- NG→NCR 跳转前预览确认弹窗 —— v2
- TestRecord 详情页 SPC 控制图（Xbar-R）—— v2
- TestParam 批量导入/导出 Excel —— v2
- dict_test_categories 可视化树形管理 UI —— v2
- NCR 跳转后回流 link（record 详情页显示「已开 NCR X」反向 link）—— Phase 5
- Record 锁定后 admin 解锁 —— v2，本阶段硬锁定

</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| INSP-01 | admin 可维护检验项字典（名称/单位/LSL/USL/类别） | §Standard Stack（无新依赖）+ §Architecture Patterns §TestParam 双层查询 |
| INSP-02 | 用户可为工单新建检验记录，动态增删检验项行 | §Architecture Patterns §动态表单 + §Don't Hand-Roll |
| INSP-03 | 选择检验项后自动带出单位，并提示规格范围 | §Code Examples §ParamType=number 提示「[LSL, USL]」 |
| INSP-04 | 输入实测值后实时按 LSL/USL 自动判定 OK/NG 并染色 | §Code Examples §judgeItem(item, param) 函数（D-05 闭区间） |
| INSP-05 | 提交时整表统一校验，任一行不合法则定位并阻止提交 | §Pitfall 8 + §Code Examples §el-form-item 动态 prop |
| INSP-06 | 主表、子表、附件关联在单个事务内写入，任一失败整体回滚 | §Architecture Patterns §SubmitRecordTx + §Pitfall 5 + §Don't Hand-Roll |
| INSP-07 | 判定为 NG 的行显示「生成异常单」入口，点击携带来源上下文跳转 | §Architecture Patterns §BuildNcrHandoffURL + §Code Examples §route.push query |

</phase_requirements>

---

## Summary

Phase 3 端到端切片已锁定：检验项字典（双层全局+产品级）+ 动态表单 + OK/NG 自动判定 + 单事务提交 + NG→NCR 跳转 URL 携带 11 字段。**零新增 npm/go 依赖**（所有库已在 Phase 1/2/4 落地）；**唯一 schema 增量**是新增 `dict_test_categories` 表（CONTEXT.md D-02 明确允许）+ `test_records` 表新增 `locked_at *time.Time` 列（D-12 推荐方案，与 Phase 4 attachment 加 `state + temp_until` 同样属于 glebarez/sqlite 支持的 ADD COLUMN）。核心工程决策沿用既有不变量：service 不引 gin、ConfirmBatchTx 共享 tx handle、Actor 注入判权、API 信封业务错误走 200 + code≠0。前端复用 vuedraggable 已被禁止的场景不复用，但**复用 Phase 4 已建的 `AttachmentUploader` + `attachmentStore`** 是 INSP-06 单事务的 UI 桥梁。Phase 5 NCR 依赖 Phase 3 的 URL handoff 契约 + `Ncr.RecordID` 外键已就位（Phase 1 D-07）。

**Primary recommendation:** 按 3 个 plan 切片：(1) 后端 TestParam + dict_test_categories + 新增 locked_at 列 + 业务错误哨兵 append-only；(2) TestRecord 后端 SubmitRecordTx + AggregateResult + BuildNcrHandoffURL；(3) 前端 TestRecordFormView（动态 prop 表单 + 实时 OK/NG + DefectCode dialog + 单事务提交）+ ProductDetailView 检验项 tab + BatchDetailView 检验 tab 嵌入。

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| 检验项字典 CRUD（INSP-01） | API/Backend | DB/SQLite | 路径级 perm 中间件 + service 层 RBAC；SQLite 索引 `idx_test_param_code` 已建（D-07） |
| 动态检验表单渲染（INSP-02/03） | Browser/Client | — | `:prop="items.${index}.x"` 模板字面量 + Vue reactive；服务端只返 schema，客户端组装控件 |
| OK/NG 自动判定（INSP-04） | Browser/Client | API/Backend（重算） | 实时染色 UX 在前端；同时 service 层在 tx 内**用权威 items 重算 Result**（D-08）防 client 篡改 |
| 整表统一校验（INSP-05） | Browser/Client | API/Backend | `formRef.validate()` 在前端定位行；service 层 required/NaN/类型兜底（D-07） |
| 主+子+附件单事务（INSP-06） | API/Backend | — | 单 `db.Transaction` 编排：`record → items → ConfirmBatchTx(ctx, tx, ...)` 共享 tx handle（Phase 4 已实现此模式） |
| Record 锁定 + 软纠错（INSP-06 后置） | API/Backend | — | service 层 `record.LockedAt != nil` 拦截，返 `ErrRecordLocked` |
| DefectCode NG 强制预填（INSP-07 上游） | Browser/Client | — | ElDialog 阻塞式弹窗，UI 层强制（service 允许不填但 NCR 创建页可重选） |
| NG→NCR 跳转 URL 构建（INSP-07） | API/Backend | Browser/Client | service `BuildNcrHandoffURL(item)` 返 `{routeName, query}` 字典；前端 `router.push` 触发 |
| TestRecord 详情聚合（含附件） | API/Backend | — | 1 次 JOIN 拉 record + items + 附件列表（service 聚合避免前端 3 次调用） |
| 批次下 TestRecord 列表（BatchDetailView tab） | API/Backend | Browser/Client | `GET /batches/:batch_id/test-records` + 分页元（沿用 Phase 1 D-15 信封） |

**Tier 校验要点**：
- **绝不在 Browser 层做权限/ownership 判别**（Phase 1 D-13 不变量）；所有 perm 走 path-level middleware，data-level ownership 走 service `actor.FromCtx(ctx)`
- **判定逻辑双端**：前端实时染色只是 UX（不信任），service 层在 tx 内**用 `AggregateResult(items)` 重算**写回 `record.Result`（D-08）
- **附件状态机归 API 层**（Phase 4 04-03 已锁）：前端只调 `AttachmentUploader` + `attachmentStore.confirmBatch()`，绝不直调 `attachments/confirm`（保证 ownership 硬条件）

---

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| gorm.io/gorm | v1.25.9 | ORM + `db.Transaction` 编排 | 已用于 Phase 1/2/4；`Transaction(func(tx) error)` 共享 tx handle 是 INSP-06 关键 |
| glebarez/sqlite | v1.11.0 | pure-Go SQLite 驱动 | 已在 go.mod；`AutoMigrate` 支持 ADD COLUMN（locked_at 增量） |
| gin-gonic/gin | v1.10.0 | HTTP 路由 + 信封 | Phase 1 路由顺序已锁（API → Swagger → /uploads → /assets → NoRoute） |
| Element Plus | ^2.10.0 | `el-form` 动态 prop + `el-table` + `el-dialog` + `el-popover` | Phase 2 已在用；`:prop="items.${index}.x"` 模板字面量是 INSP-05 核心 |
| Pinia | ^2.3.0 | `testRecordStore` + 复用 `attachmentStore` | Phase 2/4 模式已锁（setup syntax） |
| Vue 3.5 | ^3.5.0 | reactive + `<script setup>` | Phase 2 已用；computed reactive 实时染色 |
| attachmentStore | (Phase 4 已有) | 串行上传队列 + confirmBatch | INSP-06 上传环节直接复用，无新组件 |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| math (stdlib) | n/a | `math.IsNaN` / `math.IsInf` | D-07 service 层 number 类型兜底校验 |
| encoding/json (stdlib) | n/a | TestParam.Options JSON 编解码 | enum 型 options 字符串 ↔ 数组 |
| vuedraggable | 4.1.0 | **不在本阶段使用** | 检验项行无拖拽需求（动态增删即可）；避免与既有 02-02 共享 store 冲突 |
| ECharts | 5.6.0 | **不在本阶段使用** | Phase 7 帕累托用；本阶段不引图表 |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| 单 `db.Transaction`（GORM） | 手动 BEGIN/COMMIT/ROLLBACK | GORM `Transaction(func(tx) error)` 已自动 panic 兜底 + defer 语义；手写易漏 ROLLBACK |
| 现有 `attachmentSvc.ConfirmBatchTx(ctx, tx, bizType, bizID, ids)` | 新写一个 `testRecordSvc.confirmInternal(...)` | 复用 Phase 4 已验证的 ownership 硬条件（`uploaded_by_id == actor.UserID`），不重复造轮子 |
| `el-table` 普通表单 + 行内 el-input-number | `el-form` + `:prop` 模板字面量 + formRef.validate | **必须用 el-form**：整表统一校验 + 动态 prop 路径是 INSP-05 验收硬要求（PITFALLS §8） |
| `LockedAt *time.Time` 列（推荐） | 用 `updated_at + 时间窗` 判定 | D-12 明确否决：软锁不可靠；增加 `locked_at` 列与 Phase 4 ADD COLUMN 模式一致 |

**Installation:** 零新增依赖。所有包已在 `go.mod` 与 `package.json`。

**Version verification:** 不需要 npm view/go list（无新增包）。已锁版本矩阵与 Phase 4 一致。

---

## Package Legitimacy Audit

> **Phase 3 不安装任何新外部包。** 所有用到的库（gorm/gin/element-plus/pinia/attachment 等）已在 Phase 1/2/4 落地并经 slopcheck / T-04-SC checkpoint 验证（见 STATE.md「Phase 4 04-01」段）。故本节无须新增条目。

---

## Architecture Patterns

### System Architecture Diagram

```
[User 在批次详情 → 切检验 tab] → 拉 GET /batches/:id/test-records
                                       ↓
[点「新建」] → 跳 /batches/:id/test-records/new?task_id=X
                                       ↓
[TestRecordFormView 加载] → 拉 GET /test-params?product_id=X (合并全局+产品级)
                                       ↓
[用户动态增行 + 实时选 param] → watch selectedParam 填 unit/USL/LSL
                                       ↓
[用户输入实测值] → watch measuredValue → judgeItem(item, param) → 实时染色
                                       ↓
[判定 NG → 弹 DefectCode ElDialog] → 用户选 → 填 item.defect_code
                                       ↓
[用户上传附件] → AttachmentUploader → attachmentStore 串行上传 → 收集 attachmentId[]
                                       ↓
[点「提交」] → formRef.validate() 整表校验（D-07 顺序）→ 失败定位行
                                       ↓
[POST /tasks/:id/test-records] body={record, items[], attachment_ids[]}
                                       ↓
[TestRecordService.SubmitRecordTx]
                                       ↓
  ┌────────── db.Transaction(func(tx *gorm.DB) error) ──────────┐
  │ 1) INSERT test_records (record.LockedAt = nil, will set after)         │
  │ 2) for each item: INSERT test_record_items                             │
  │    - copy param.USL → item.SnapshotUSL; param.LSL → item.SnapshotLSL  │
  │ 3) record.Result = AggregateResult(items)  ← service 重算防篡改       │
  │ 4) record.LockedAt = &now()  ← D-12 锁定                                │
  │ 5) tx.Model(test_records).Update(record)                                │
  │ 6) attachmentSvc.ConfirmBatchTx(ctx, tx, "test_record", record.ID, ids) │
  │    - 共享同一 tx handle (T-ELEV ownership 硬条件)                       │
  │ 7) commit → 任一失败整体回滚                                            │
  └────────────────────────────────────────────────────────┘
                                       ↓
[200 → 跳 TestRecordDetailView 详情]
                                       ↓
[用户点 NG 行「生成 NCR」按钮] → TestRecordService.BuildNcrHandoffURL(item)
                                       ↓
[router.push({ name: 'ncr-new', query: { from: 'test_record', record_id, item_id, param_id, product_id, batch_id, task_id, defect_code, measured_value, lsl, usl, sample_no } })]
                                       ↓
[Phase 5 NCR 创建页挂载时读 URL query，缺失则提示手动填写]
```

### Recommended Project Structure

```
internal/
├── model/
│   ├── test.go              (Phase 1 已建，扩展：TestRecord 加 LockedAt *time.Time)
│   └── dict.go              (Phase 1 已建，扩展：DictTestCategory)
├── service/
│   ├── testparam/
│   │   ├── errors.go        (哨兵：ErrTestParamCodeConflict 等 re-export)
│   │   ├── list.go          (ListMerged(productID) — 全局+产品级合并)
│   │   ├── crud.go          (Create/Update/Delete + code 唯一性校验)
│   │   └── crud_test.go
│   ├── testrecord/
│   │   ├── errors.go        (ErrRecordLocked / ErrTestRecordNotFound 等 re-export)
│   │   ├── aggregate.go     (AggregateResult(items) — service 重算 Result)
│   │   ├── judge.go         (judgeItem(item, param) — number/enum/text/bool 判定)
│   │   ├── submit.go        (SubmitRecordTx — INSP-06 单事务编排)
│   │   ├── submit_test.go
│   │   ├── list.go          (ListByTask / ListByBatch — 详情聚合含 items + attachments)
│   │   ├── list_test.go
│   │   ├── ncr_handoff.go   (BuildNcrHandoffURL(item) — INSP-07 URL query 11 字段)
│   │   └── update.go        (service 层 LockedAt 拦截 → ErrRecordLocked)
│   └── dict/
│       ├── errors.go        (沿用 Phase 4 dict 模式 + dict_test_categories)
│       ├── test_category.go (DictTestCategory CRUD — 6 大类 10 子类)
│       └── test_category_test.go
├── handler/
│   ├── testparam.go         (TestParam 5 endpoint)
│   ├── testrecord.go        (TestRecord 4 endpoint)
│   ├── dict.go              (dict_test_categories 4 endpoint)
│   └── errors.go            (Phase 1 已建；append 业务错误码：ErrRecordLocked=10050 等)
└── db/
    ├── migrate.go           (追加 &model.DictTestCategory{} + AutoMigrate(test_records) 自动加 locked_at)
    └── seed.go              (Phase 1 D-23 seed 框架；Phase 3 append：TestParam 全局+产品级 + dict_test_categories)

web/src/
├── views/
│   ├── TestRecordFormView.vue       (新建/编辑 record — 动态 prop + 实时染色 + 单事务提交)
│   ├── TestRecordDetailView.vue     (record 详情 + items 表 + 附件区 + NG 行「生成 NCR」按钮)
│   ├── TestRecordListView.vue       (可选独立路由；或仅内嵌 BatchDetailView tab)
│   ├── ProductDetailView.vue        (Phase 1 不存在！Phase 3 新建 — 沿用 MaterialDetailView 4-Tab + 新增「检验项」tab)
│   └── BatchDetailView.vue          (已建，本阶段填「检验」tab 占位 → TestRecordListView)
├── components/
│   └── test/
│       ├── TestParamEditorDialog.vue   (admin「+ 添加检验项」弹窗 — D-03 全局/产品级单选)
│       ├── DefectCodeDialog.vue        (INSP-07 — NG 时强制选 dict_defect_categories)
│       └── NgNcrHandoffButton.vue      (NG 行「生成 NCR」按钮 + ElPopover)
├── stores/
│   └── testRecord.ts                  (D-19 — 当前 record/items/dirty/上传 ID/loading)
├── api/
│   ├── testparam.ts                   (5 endpoint 封装)
│   ├── testrecord.ts                  (4 endpoint 封装 + 11 字段 BuildNcrHandoffURL 类型)
│   └── dict.ts                        (沿用 Phase 4 dict 形态；test_categories 4 endpoint)
└── router/
    └── index.ts                       (append 4 路由 — 沿用 Phase 4 D-27 append-only 模式)
```

### Pattern 1: TestParam 全局+产品级合并查询（D-01）

**What:** `GET /test-params?product_id=X&scope=` 返回 `[全局项] ∪ [产品级项]`，按 `code` 去重

**When to use:** INSP-01 + INSP-02 表单下拉源

**Example:**
```go
// internal/service/testparam/list.go
func (s *Service) ListMerged(ctx context.Context, a actor.Actor, productID uint) ([]model.TestParam, error) {
    if !a.HasPerm(model.PermTestParamRead) {
        return nil, service.ErrForbidden
    }
    var items []model.TestParam
    // D-01: 全局 OR 产品级；按 code 去重；sort_order ASC
    err := s.DB.WithContext(ctx).
        Where("product_id IS NULL OR product_id = ?", productID).
        Order("product_id DESC, sort_order ASC, id ASC"). // 产品级先（更具体）
        Find(&items).Error
    if err != nil { return nil, fmt.Errorf("list test params: %w", err) }
    // 去重（code 唯一索引保护但同 product_id=NULL 时仍可能有重复语义）
    seen := make(map[string]struct{})
    out := make([]model.TestParam, 0, len(items))
    for _, it := range items {
        if _, ok := seen[it.Code]; ok { continue }
        seen[it.Code] = struct{}{}
        out = append(out, it)
    }
    return out, nil
}
```

### Pattern 2: OK/NG 判定（D-05/06/07）

**What:** `judgeItem(item, param)` 返回 `Judgement`，number 走闭区间，text/enum/bool 走人工判定

**When to use:** 前端实时染色 + service 层重算

**Example:**
```go
// internal/service/testrecord/judge.go
func JudgeItem(valueNum *float64, valueText string, param *model.TestParam, manualJudgement *model.Judgement) (model.Judgement, error) {
    // D-07: 先 required + 类型校验
    empty := isEmpty(valueNum, valueText, param)
    if param.Required && empty {
        return "", service.Validation(map[string]string{"value": "required"})
    }
    // D-06: 人工判定优先
    if manualJudgement != nil {
        return *manualJudgement, nil
    }
    // D-05/D-07: number 自动判
    if param.ParamType == model.ParamTypeNumber {
        if empty || valueNum == nil {
            return model.JudgementTBD, nil // required=false 空值 → TBD
        }
        if math.IsNaN(*valueNum) || math.IsInf(*valueNum, 0) {
            return "", service.Validation(map[string]string{"value": "NaN/Infinity not allowed"})
        }
        if param.LSL != nil && *valueNum < *param.LSL { return model.JudgementNG, nil }
        if param.USL != nil && *valueNum > *param.USL { return model.JudgementNG, nil }
        return model.JudgementOK, nil
    }
    // text/enum/bool: required=false 空 → TBD；人工未填 → TBD
    if empty { return model.JudgementTBD, nil }
    return model.JudgementTBD, nil // 等用户手动选
}
```

### Pattern 3: SubmitRecordTx 单事务（INSP-06 / D-09/10）

**What:** 一个 `db.Transaction` 内 `record → items → aggregate → confirm`，共享 `tx`

**When to use:** INSP-06 提交链；与 Phase 4 attachment 04-03 ConfirmBatchTx 共享 tx 模式完全一致

**Example:**
```go
// internal/service/testrecord/submit.go
func (s *Service) SubmitRecordTx(ctx context.Context, a actor.Actor, in SubmitInput) (*model.TestRecord, error) {
    if !a.HasPerm(model.PermTestRecordSubmit) { return nil, service.ErrForbidden }
    // 校验 task 存在 / batch 一致 / items 非空
    var task model.TestTask
    if err := s.DB.WithContext(ctx).First(&task, in.TaskID).Error; err != nil {
        return nil, service.ErrNotFound
    }
    if len(in.Items) == 0 {
        return nil, service.Validation(map[string]string{"items": "required"})
    }
    // 收集 params（含 SnapshotUSL/LSL 来源）
    paramIDs := make([]uint, 0, len(in.Items))
    for _, it := range in.Items { paramIDs = append(paramIDs, it.ParamID) }
    var params []model.TestParam
    if err := s.DB.WithContext(ctx).Where("id IN ?", paramIDs).Find(&params).Error; err != nil {
        return nil, err
    }
    paramByID := make(map[uint]*model.TestParam, len(params))
    for i := range params { paramByID[params[i].ID] = &params[i] }

    var record model.TestRecord
    err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        now := time.Now().UTC()
        record = model.TestRecord{
            TaskID:     in.TaskID,
            BatchID:    task.BatchID,
            SampleNo:   in.SampleNo,
            Remark:     in.Remark,
            TestedByID: &a.UserID,
            TestedAt:   now,
            Result:     model.JudgementTBD,
            // LockedAt: 不在此处设；事务提交前再设
        }
        if err := tx.Create(&record).Error; err != nil {
            return fmt.Errorf("insert record: %w", err)
        }
        // items + SnapshotUSL/LSL
        items := make([]model.TestRecordItem, 0, len(in.Items))
        for _, inItem := range in.Items {
            p := paramByID[inItem.ParamID]
            if p == nil { return service.ErrNotFound }
            // service 层 judgeItem 重算（防 client 篡改，D-08）
            j, err := JudgeItem(inItem.ValueNum, inItem.ValueText, p, inItem.ManualJudgement)
            if err != nil { return err }
            it := model.TestRecordItem{
                RecordID:    record.ID,
                ParamID:     inItem.ParamID,
                ValueNum:    inItem.ValueNum,
                ValueText:   inItem.ValueText,
                Judgement:   j,
                DefectCode:  inItem.DefectCode,
                DefectNote:  inItem.DefectNote,
                SnapshotUSL: p.USL,
                SnapshotLSL: p.LSL,
            }
            items = append(items, it)
        }
        if err := tx.Create(&items).Error; err != nil {
            return fmt.Errorf("insert items: %w", err)
        }
        // D-08: service 重算整单 Result
        record.Result = AggregateResult(items)
        record.LockedAt = &now
        if err := tx.Model(&model.TestRecord{}).Where("id = ?", record.ID).
            Updates(map[string]any{"result": record.Result, "locked_at": record.LockedAt}).Error; err != nil {
            return fmt.Errorf("lock + aggregate: %w", err)
        }
        // INSP-06: ConfirmBatch 共享 tx handle
        if err := s.AttachmentSvc.ConfirmBatchTx(ctx, txActor(a), model.BizTypeTestRecord, record.ID, in.AttachmentIDs); err != nil {
            return err // 整体回滚（D-10 物理文件不删 — 留给 RunGC）
        }
        return nil
    })
    if err != nil { return nil, err }
    return &record, nil
}
```

### Pattern 4: dynamic `:prop` 表单（PITFALLS §8）

**What:** `el-form-item :prop="`items.${index}.value`"` + 稳定 `:key="item.uid"`

**When to use:** INSP-02 动态增删检验项行 + INSP-05 整表 validate()

**Example:**
```vue
<!-- web/src/views/TestRecordFormView.vue (核心片段) -->
<el-form ref="formRef" :model="form" :rules="rules">
  <draggable v-model="form.items" item-key="uid" :animation="150">
    <template #item="{ element: row, index }">
      <div :key="row.uid" class="item-row">
        <el-form-item :prop="`items.${index}.param_id`" :rules="rules.param_id">
          <el-select v-model="row.param_id" filterable @change="onParamChange(row)">
            <el-option v-for="p in testParams" :key="p.id" :label="`${p.code} ${p.name}`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :prop="`items.${index}.value_num`" :rules="numberRules">
          <el-input-number v-if="getParamType(row.param_id) === 'number'"
            v-model="row.value_num" :step="0.01" @change="rejudgeRow(row)" />
          <el-select v-else-if="getParamType(row.param_id) === 'enum'"
            v-model="row.value_text" @change="rejudgeRow(row)">
            <el-option v-for="o in getParamOptions(row.param_id)" :key="o" :label="o" :value="o" />
          </el-select>
          <el-input v-else v-model="row.value_text" @change="rejudgeRow(row)" />
        </el-form-item>
        <el-tag :type="judgeTagType(row.judgement)" class="judge-tag">
          {{ row.judgement || 'TBD' }}
        </el-tag>
        <el-button v-if="row.judgement === 'NG'" type="danger" size="small" @click="openDefectDialog(row)">
          不良分类
        </el-button>
        <el-button text @click="removeItem(index)">×</el-button>
      </div>
    </template>
  </draggable>
  <el-button @click="addItem">+ 添加检验项</el-button>
</el-form>
```

### Anti-Patterns to Avoid

- **手工拼接 SQL 字符串（DSL 翻译）**：必须用 GORM `Where(...) + ?` 参数化（已锁 D-22 / Phase 4 04-01 T-DSL 不变量）
- **直传 `TestRecord.Result` 字段**：service 层必须重算（防 client 篡改；D-08 明确）
- **附件状态前端直调 `attachments/confirm`**：只走 `attachmentStore.confirmBatch()`，保证 ownership 硬条件（T-ELEV）
- **复制 ConfirmBatch 逻辑到 testrecord service**：复用 `attachmentSvc.ConfirmBatchTx(ctx, tx, ...)` 共享 tx handle（Phase 4 已实现）
- **vuedraggable 用于「动态增删检验项行」**：无拖拽需求；动态增删即可，避免与既有 store 冲突（Phase 2 已锁 board store）

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 字典分类管理 | 自建 dict 表 UI（含树形） | 复用 Phase 4 `internal/model/dict.go` 的 `DictDefectCategory` 形态 + `code/parent_code` 层级 | Phase 1 已锁 dict 表统一管理形态 |
| 附件上传 + temp→confirmed | 自建 multipart + state 字段 | 复用 Phase 4 `attachment.Service.Upload()` + `ConfirmBatchTx` + `attachmentStore` 串行队列 | Phase 4 04-03 已全闭环（含 ownership 硬条件 + UUID stored_path） |
| API 信封 + RBAC 双端 | 自建错误码 + 中间件 | 复用 Phase 1 `service.ErrForbidden/Validation/NotFound/Conflict` + `middleware.RequirePerm(c, "x:y")` | Phase 1 D-10/12/14 已锁 |
| 分页元信息 | 自建 envelope 形态 | `{code:0, message:"ok", data:{items, total, page, page_size}}`（Phase 1 D-15） | 前端 `.data.data.items` 解包路径固定 |
| List 路由 ParamType=number 闭区间判定 | 写自己的 [LSL,USL] 比较 | 复用 Phase 1 D-05 闭区间语义 + `math.IsNaN/IsInf` 兜底 | 设计文档 §0.6 已定义为标准判定 |
| vue-pdf-embed / el-image viewer / SheetJS 预览 | 自建文件预览组件 | 复用 Phase 4 04-03 的 `AttachmentPreviewer.vue` + 4 路预览 (image/PDF/xlsx/兜底) | Phase 4 已实现 + ECharts 0 引入 |
| URL query → router.push 携带多字段 | 自建状态管理 | 直接 `router.push({ name, query: {...} })` Vue Router 内置 | Phase 5 NCR 创建页 `useRoute().query` 接续 |

**Key insight:** Phase 3 是「业务串联」而非「新基建」——所有底层能力（字典 / 附件 / 信封 / RBAC / 预览）已在 Phase 1/2/4 落地。本阶段的工程价值在于**把 Phase 4 的 ConfirmBatchTx 共享 tx 模式精准嵌入 SubmitRecordTx**（Pitfall 5 直接命中），以及**动态 `:prop` 表单的精确实现**（Pitfall 8 直接命中）。其余皆为组合。

---

## Runtime State Inventory

> **SKIPPED — not a rename/refactor/migration phase.** Phase 3 不改字符串 / 不重命名 / 不迁数据；唯一 schema 增量是 `dict_test_categories` 表 + `test_records.locked_at` 列，且均按 Phase 1 D-04 AutoMigrate 模式自动 ALTER（glebarez/sqlite 支持 ADD COLUMN）。

---

## Common Pitfalls

### Pitfall 1: 动态 prop 路径写死 `items.0.value_num`（PITFALLS §8）

**What goes wrong:** 增删中间行后 `validate()` 找不到行；error 跟错行

**Why it happens:** el-form-item 注册是 path-based，规则绑错组件

**How to avoid:** 必须用模板字面量 `:prop="`items.${index}.value_num`"` + 稳定 `:key="row.uid"`（uid 是 FormView 创建时给每行的 UUID，不用 array index）

**Warning signs:** `formRef.validate()` 静默 PASS；error 文案跟错行；`:key="index"` 出现

**Phase to address:** Phase 3 test record form（INSP-05）

### Pitfall 2: 主表/子表/附件非事务写入（PITFALLS §5）

**What goes wrong:** record 存在但 items 缺失 / NG 项引用错附件 / 物理文件残留

**Why it happens:** handler 直调多个 repository，service 各自独立事务

**How to avoid:** 单 `db.Transaction(func(tx) error)` 编排 `record → items → ConfirmBatchTx(ctx, tx, ...)`，共享同一 `*gorm.DB` tx handle（Phase 4 04-03 已验证此模式）

**Warning signs:** handler 直接调 `repo.CreateRecord + repo.CreateItems`；附件 confirm 在 record tx 之外；rollback 测试只查 HTTP 状态

**Phase to address:** Phase 3 test record submit（INSP-06）

### Pitfall 3: 上传生命周期误以为单请求（PITFALLS §10）

**What goes wrong:** el-upload 的 `:http-request` override 不调每个文件的 `onProgress/onSuccess/onError`；上传后 DB 漏建记录

**Why it happens:** Element Plus 默认上传被 override 后，回调契约完全归 customRequest 负责

**How to avoid:** **复用 Phase 4 已建 `AttachmentUploader` + `attachmentStore`**（串行队列 + axios onUploadProgress + 收 `attachmentId[]` 给主表单提交）

**Warning signs:** UI 显示成功但部分文件失败；attachment 行无 biz 绑定；cleanup 删了正在用的文件

**Phase to address:** Phase 3 test record form（INSP-06 上传环节）

### Pitfall 4: client 篡改 Result 字段

**What goes wrong:** 用户在网络层改 `record.Result=OK` 跳过 NG

**Why it happens:** service 层直接信任 client 上传的 Result

**How to avoid:** D-08 明确要求 service 层在 tx 内**用权威 items 重算 `record.Result`**（`AggregateResult(items)`），写库覆盖 client 值

**Warning signs:** service 直接 `tx.Create(record)` 不重算；result 与 items 矛盾

**Phase to address:** Phase 3 test record submit

### Pitfall 5: DefectCode 漏填导致 NCR 缺失 context

**What goes wrong:** NG 项没选 defect_code，Phase 5 NCR 创建后无不良分类可聚合

**Why it happens:** 表单允许提交但没强制填

**How to avoid:** D-15 明确 — item 判 NG 时**强制弹 ElDialog** 阻塞式选 `dict_defect_categories`（不预填的 NG 项也允许提交，但 UI 提示用户在 NCR 创建页重选 — Phase 5 实现）

**Warning signs:** 表单直接提交不弹 dialog；NG 项 defect_code 为空字符串

**Phase to address:** Phase 3 test record form（INSP-07 上游）

### Pitfall 6: NG→NCR URL query 漂移

**What goes wrong:** Phase 5 NCR 创建页读 query 字段名不匹配；11 字段缺一

**Why it happens:** D-14 列的 11 字段（product_id / batch_id / task_id / record_id / item_id / param_id / defect_code / measured_value / lsl / usl / sample_no）遗漏

**How to avoid:** `BuildNcrHandoffURL(item)` 在 service 层集中生成 `map[string]string`，前端 `router.push` 一行触发；不要在前端模板拼字符串（避免大小写漂移）

**Warning signs:** URL 字段名拼写漂移（itemId vs item_id）；NCR 创建页 query 为 undefined

**Phase to address:** Phase 3 test record detail（INSP-07）

### Pitfall 7: record.Result 与 items.judgement 不一致

**What goes wrong:** 任一 NG 判 OK / 全 OK 误判 NG

**Why it happens:** 聚合规则在多处重复实现（前端 + service），容易分歧

**How to avoid:** D-08 聚合规则定义在 service `AggregateResult(items)` 单一函数；前端只能做 UI 染色（不信任），最终以 service 写库值为准

**Warning signs:** record.Result='OK' 但 items 含 NG；record.Result='NG' 但 items 全 OK

**Phase to address:** Phase 3 test record submit

### Pitfall 8: 测试种子 record 缺 NG 项

**What goes wrong:** 演示时点不到「生成 NCR」按钮（无法触发 INSP-07 demo）

**Why it happens:** D-23 缺「包含 1 项触发 NG 演示」种子

**How to avoid:** seed 阶段必种 1 个 record（含 1 个 NG item，实测 5.5 / USL 5.3，defect_code='Electrical/OverVoltage'）

**Warning signs:** 启动后 `/batches/:id/test-records` 全是 OK badge

**Phase to address:** Phase 3 seed

---

## Code Examples

Verified patterns from official sources and existing codebase:

### ElForm Dynamic `:prop` Validation

```vue
<!-- 来源：Phase 4 04-03 MaterialFormView.vue + 设计文档 §4.2 -->
<el-form ref="formRef" :model="form" :rules="rules" @submit.prevent="onSubmit">
  <el-form-item
    v-for="(row, index) in form.items"
    :key="row.uid"
    :prop="`items.${index}.param_id`"
    :rules="rules.param_id"
  >
    <el-select v-model="row.param_id" filterable>
      <el-option v-for="p in testParams" :key="p.id" :label="`${p.code} ${p.name}`" :value="p.id" />
    </el-select>
  </el-form-item>
</el-form>

<script setup>
// formRef.validate() 必须返回 Promise 或 callback，不能 fire-and-forget
async function onSubmit() {
  if (!formRef.value) return
  await new Promise<boolean>((resolve) => {
    formRef.value.validate((valid) => resolve(valid))
  }).then((valid) => {
    if (!valid) {
      ElMessage.warning('请检查表单中标红的行')
      return
    }
    doSubmit()
  })
}
</script>
```

### judgeItem D-05 闭区间判定

```go
// internal/service/testrecord/judge.go
// D-05: 闭区间 [LSL, USL]；边界自身 OK
// D-07: required + NaN + 类型校验后再算判定
func judgeNumber(v float64, p *model.TestParam) model.Judgement {
    if p.LSL != nil && v < *p.LSL { return model.JudgementNG }
    if p.USL != nil && v > *p.USL { return model.JudgementNG }
    return model.JudgementOK
}
```

### BuildNcrHandoffURL D-14 11 字段

```go
// internal/service/testrecord/ncr_handoff.go
// D-14: 携带 11 字段；Phase 5 NCR 创建页主表单预填优先级 URL query > 用户手填 > 默认值
func (s *Service) BuildNcrHandoffURL(ctx context.Context, item *model.TestRecordItem) (map[string]string, error) {
    var record model.TestRecord
    if err := s.DB.WithContext(ctx).First(&record, item.RecordID).Error; err != nil {
        return nil, err
    }
    var param model.TestParam
    if err := s.DB.WithContext(ctx).First(&param, item.ParamID).Error; err != nil {
        return nil, err
    }
    var batch model.Batch
    if err := s.DB.WithContext(ctx).First(&batch, record.BatchID).Error; err != nil {
        return nil, err
    }
    q := map[string]string{
        "from": "test_record",
        "record_id":      strconv.FormatUint(uint64(record.ID), 10),
        "item_id":        strconv.FormatUint(uint64(item.ID), 10),
        "param_id":       strconv.FormatUint(uint64(item.ParamID), 10),
        "defect_code":    item.DefectCode,
        "measured_value": formatFloatPtr(item.ValueNum),
        "lsl":            formatFloatPtr(param.LSL),
        "usl":            formatFloatPtr(param.USL),
        "sample_no":      record.SampleNo,
        "task_id":        strconv.FormatUint(uint64(record.TaskID), 10),
        "batch_id":       strconv.FormatUint(uint64(record.BatchID), 10),
        "product_id":     strconv.FormatUint(uint64(batch.ProductID), 10),
    }
    return q, nil
}
```

### NG Row "Generate NCR" Button

```vue
<!-- web/src/components/test/NgNcrHandoffButton.vue -->
<template>
  <el-popover placement="left" :width="280" trigger="hover">
    <template #reference>
      <el-button type="danger" size="small" :icon="WarningFilled" @click="onClick">
        生成 NCR
      </el-button>
    </template>
    <p class="handoff-hint">
      将携带 <b>11 字段</b>上下文跳转至 NCR 创建页<br/>
      （product_id / batch_id / task_id / record_id / item_id / param_id / defect_code / measured_value / lsl / usl / sample_no）
    </p>
  </el-popover>
</template>

<script setup>
import { useRouter } from 'vue-router'
const props = defineProps<{ item: TestRecordItem }>()
const router = useRouter()

async function onClick() {
  const env = await buildNcrHandoffURL(props.item.id)  // GET /test-records/items/:id/handoff
  router.push({ name: 'ncr-new', query: env.data })  // Phase 5 路由
}
</script>
```

### AttachmentUploader 复用（Phase 4 已建）

```vue
<!-- TestRecordFormView.vue 中 -->
<el-collapse-item title="关联附件" name="attachment">
  <AttachmentUploader biz-type="test_record" />
</el-collapse-item>

<script setup>
// 提交时收集 attachmentId[] 传给 SubmitRecordTx
const attachmentIds = computed(() =>
  attachmentStore.done.map(q => q.attachmentId!).filter(Boolean)
)
</script>
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 后端单事务提交整张表 + 子表（主从分离两 service） | **单 service 单事务编排 record + items + 附件 confirm** | Phase 2 (board) + Phase 4 (attachment) 验证 | INSP-06 必须复用此模式 |
| 前端 v-model 整段重建 items 数组 | **el-form 动态 `:prop="items.${index}.x"` + 稳定 `:key="uid"`** | Phase 1 警告 PITFALLS §8 | INSP-05 整表 validate() 必须用 |
| `attachment.Confirm` 独立 POST 在 record 创建之外 | **`attachment.ConfirmBatchTx(ctx, tx, bizType, bizID, ids)` 共享 tx handle** | Phase 4 04-03（D-13/Rule-1 修正） | INSP-06 单事务关键 |
| `record.Result` 由前端上传 | **service 层 `AggregateResult(items)` 重算** | Phase 3 D-08 锁 | 防 client 篡改（INSP-04 重算要求） |

**Deprecated/outdated:**
- vuedraggable 用于「动态增删检验项行」 — 动态增删即可，无需拖拽
- 直传 `record.Result` 字段 — service 必须重算
- 复制 Phase 4 attachment confirm 逻辑到 testrecord — 复用 `attachmentSvc.ConfirmBatchTx`

---

## Assumptions Log

> Phase 3 完全沿用既有架构不变量，未引入任何 `[ASSUMED]` 假设。所有决策（D-01..D-26）已在 CONTEXT.md 用户锁定。Open Questions 仅列**已识别的 schema 选择**（locked_at 列 vs status 字段），不影响 Phase 3 端到端切片。

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `dict_test_categories` 是 Phase 3 唯一允许的**新表**（CONTEXT.md D-02 明确） | §Standard Stack / §Summary | 若用户要复用 `dict_defect_categories`，D-02 推翻；需重写 dict 表 CRUD |
| A2 | `test_records` 加 `locked_at *time.Time` 列（D-12 推荐方案；glebarez/sqlite 支持 ADD COLUMN） | §Architecture / §Common Pitfall | 若用户要 `status` 字段或独立 lock 表，需调整 service + model |
| A3 | `LockedAt` 检查不区分 admin（硬锁定，与 deferred ideas 一致） | §Common Pitfall / §Deferred | 若要 admin 可解锁，需新增 perm 码 + 端点 |
| A4 | `value_text` / `value_num` 双字段并存（Phase 1 schema 已建）；前端控件切换时清空值 | §Claude's Discretion / Pattern 4 | UX 细节，不影响功能 |

**If this table is empty:** No user-blocking assumptions. Proceed to planning.

---

## Open Questions

> **All open questions are tactical choices within Claude's Discretion, not blockers.** They can be resolved during planning/execution.

1. **locked_at 列 vs status 字段**：D-12 推荐 `LockedAt *time.Time`，但同时提「或 status 字段」。推荐 `LockedAt`（与 `record.LockedAt` 命名一致；glebarez/sqlite ADD COLUMN 已验证）。建议 planner 直接采纳 D-12 推荐方案。
2. **ParamType=number 改 text 时清空 value**：UX 细节（Claude's Discretion）。建议在 `onParamChange` 时根据新 param_type 清空另一字段（number→text 清 value_num；text→number 清 value_text）。
3. **attachment_id 集合存储位置**：建议放 `testRecordStore` 而非 form model（store 在 unmount 仍存活，便于提交失败回滚复用）。
4. **Submit 失败前端回滚**：建议保留用户已输入 items（不重置表单），仅弹错误 toast；用户可调整后重提（D-11 暗示「失败即 rollback 后重传」）。
5. **ProductDetailView 是否新建独立路由**（D-18 提及）vs 仅在 BatchDetailView 增加「产品检验项」入口？推荐**新建独立路由** `/products/:id/detail`（4-Tab 信息架构与 MaterialDetailView 一致；BatchDetailView 不应承担产品级字典管理）。

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go 1.24 + GORM + glebarez/sqlite | SubmitRecordTx 单事务 | ✓ (Phase 1 已验证) | go1.24 | — |
| Element Plus 2.10 + Vue 3.5 | 动态表单 + 实时染色 | ✓ (Phase 2 已验证) | 2.10+ | — |
| vuedraggable 4.1 | 不使用（本阶段无拖拽需求） | ✓ | 4.1.0 | — |
| Phase 4 AttachmentUploader + attachmentStore | INSP-06 上传环节 | ✓ (Phase 4 已交付) | — | — |
| Phase 4 ConfirmBatchTx 共享 tx 模式 | INSP-06 单事务 | ✓ (Phase 4 已验证) | — | — |
| 字典管理 UI 模式（dict 表 CRUD） | TestParam + dict_test_categories | ✓ (Phase 4 04-03 dict 模式可复用) | — | — |
| router.append-only 模式（Phase 4 D-27） | 4 路由注册 | ✓ (Phase 4 已锁定) | — | — |

**Missing dependencies with no fallback:** None.

**Missing dependencies with fallback:** None.

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go `testing` + `testify/assert` + `stretchr/testify/require`（已锁） |
| Config file | 无（沿用 Phase 1 `service/*_test.go` 模式） |
| Quick run command | `go test ./internal/service/testrecord/... ./internal/service/testparam/... -count=1` |
| Full suite command | `go test ./... -count=1 && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o promgr ./cmd/promgr` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| INSP-01 | TestParam 双层合并 + code 唯一 | unit | `go test ./internal/service/testparam/... -run TestListMerged` | ❌ Wave 0 |
| INSP-02 | 动态表单增删行 + 整表 validate | e2e (vue-tsc + manual) | `npm run build` (vue-tsc 0 err) | ❌ Wave 0 |
| INSP-03 | 自动带出单位 + 规格提示 | unit | `go test ./internal/service/testrecord/... -run TestJudgeItemNumber` | ❌ Wave 0 |
| INSP-04 | 闭区间 [LSL,USL] 自动判定 OK/NG | unit | `go test ./internal/service/testrecord/... -run TestJudgeItemNumber` | ❌ Wave 0 |
| INSP-05 | 整表校验 + 行定位 | unit (service) + manual (vue) | `go test ./internal/service/testrecord/... -run TestSubmitValidation` | ❌ Wave 0 |
| INSP-06 | 单事务 record+items+confirm | unit + integration | `go test ./internal/service/testrecord/... -run TestSubmitRecordTx` + failure injection | ❌ Wave 0 |
| INSP-07 | NG→NCR URL query 11 字段 | unit | `go test ./internal/service/testrecord/... -run TestBuildNcrHandoffURL` | ❌ Wave 0 |
| Lock | record.LockedAt 拦截 | unit | `go test ./internal/service/testrecord/... -run TestUpdateLocked` | ❌ Wave 0 |
| RBAC | path + data ownership | unit (handler matrix) | `go test ./internal/handler/... -run TestRBACMatrixOnTestRecord` | ❌ Wave 0 |
| Schema | AutoMigrate idempotent | integration | `go test ./internal/db/... -run TestAutoMigrateIdempotent` | ✓ (Phase 1 已建) |

### Sampling Rate
- **Per task commit:** `go test ./internal/service/testrecord/... ./internal/service/testparam/... -count=1`
- **Per wave merge:** `go test ./... -count=1`
- **Phase gate:** Full suite green + `vue-tsc --noEmit` + `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` before `/gsd:verify-work`

### Wave 0 Gaps
- [ ] `internal/service/testparam/list.go` + `list_test.go` — covers INSP-01 双层查询
- [ ] `internal/service/testparam/crud.go` + `crud_test.go` — covers INSP-01 CRUD
- [ ] `internal/service/testrecord/judge.go` + `judge_test.go` — covers INSP-03/04 闭区间
- [ ] `internal/service/testrecord/aggregate.go` + `aggregate_test.go` — covers D-08 重算
- [ ] `internal/service/testrecord/submit.go` + `submit_test.go` — covers INSP-05/06 单事务 + failure injection
- [ ] `internal/service/testrecord/list.go` + `list_test.go` — covers 详情聚合
- [ ] `internal/service/testrecord/update.go` + `update_test.go` — covers INSP-06 LockedAt 拦截
- [ ] `internal/service/testrecord/ncr_handoff.go` + `ncr_handoff_test.go` — covers INSP-07 11 字段
- [ ] `internal/service/dict/test_category.go` + `test_category_test.go` — covers D-02 dict_test_categories
- [ ] `internal/handler/testparam.go` + `testrecord.go` + `dict.go` — covers RBAC 矩阵（admin/tester/viewer × endpoint 状态）
- [ ] `internal/db/seed.go` — append D-23 + D-24 种子
- [ ] `web/src/views/TestRecordFormView.vue` — 动态 prop + 实时染色 + DefectCode dialog + 单事务提交
- [ ] `web/src/views/TestRecordDetailView.vue` — 详情 + items 表 + 附件区 + NG 行「生成 NCR」按钮
- [ ] `web/src/views/ProductDetailView.vue` — 4-Tab 信息架构 + 新增「检验项」tab（D-03）
- [ ] `web/src/components/test/{TestParamEditorDialog,DefectCodeDialog,NgNcrHandoffButton}.vue`
- [ ] `web/src/stores/testRecord.ts` — current record/items/dirty/upload IDs/loading
- [ ] `web/src/api/{testparam,testrecord,dict}.ts` — endpoint 封装

---

## Security Domain

> `security_enforcement` absent in `.planning/config.json` → treat as **enabled**.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V1 Architecture | yes | 三层分层 + service 禁 import gin（Phase 1 不变量） |
| V2 Authentication | yes | JWT + Bearer 中间件（Phase 1 D-18） |
| V3 Session Management | partial | localStorage JWT（Phase 1 D-18 MVP 单 token；refresh v2） |
| V4 Access Control | **yes** | **RBAC 双端**：path-level `RequirePerm(c, "testparam:write")` + data-level `actor.CanMutate(ownerID)`；TestRecord 提交后 `LockedAt` 拦截 |
| V5 Input Validation | **yes** | service 层 required/NaN/类型兜底（D-07）+ `el-form` `:prop` 整表 validate（INSP-05） |
| V6 Cryptography | n/a | MVP 无加密需求；附件 stored_path 用 UUID 不可猜（Phase 4 D-17） |
| V7 Error Handling | yes | sentinel errors + 信封映射（Phase 1 D-14） |
| V9 Communication | partial | CGO_ENABLED=0 单二进制（Phase 1 不变量） |

### Known Threat Patterns for ProMgr Stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| 越权改他人 TestRecord（tester 直接 PATCH） | Elevation | **path-level RequirePerm + service 层 record.TestedByID != actor.UserID → ErrForbidden**（与 Phase 2 board D-18 ownership 同模式） |
| client 篡改 `record.Result=OK` 跳过 NG | Tampering | **service 层 `AggregateResult(items)` 重算覆盖**（D-08） |
| 锁定 Record 被编辑 | Tampering | **`record.LockedAt != nil → ErrRecordLocked`**；纠错走 reverse record（v2） |
| 附件 ownership 越权 confirm | ELEV (T-ELEV) | **复用 `attachmentSvc.ConfirmBatchTx` ownership 硬条件**（Phase 4 D-27） |
| DefectCode 越权选 | — | `dict_defect_categories` 只读（service 不暴露 admin 增删端点给 Phase 5 NCR） |
| NG→NCR URL 字段注入 | Tampering | Phase 5 NCR 创建页 service 层**二次校验**：URL query 携带的 record_id/item_id 必须存在 + 与 actor 权限匹配；缺失即提示手动填写（D-13/14） |

---

## Sources

### Primary (HIGH confidence)
- `.planning/phases/03-test/03-CONTEXT.md` — 26 locked decisions + 8 existing implementation insights + 5 deferred ideas
- `.planning/REQUIREMENTS.md` — INSP-01..07 + coverage table
- `.planning/STATE.md` — Phase 1/2/4 架构不变量 + 已锁决策（路由顺序 / glebarez/sqlite / service 禁 import gin / ConfirmBatchTx 共享 tx 模式）
- `.planning/research/PITFALLS.md` §Pitfall 5/8/10 — **本阶段核心 pitfall**
- `.planning/research/FEATURES.md` §0.6 (USL/LSL/OK-NG 标准定义)
- `internal/model/test.go` — TestParam / TestRecord / TestRecordItem schema（含 ParamType/Judgement/SnapshotUSL/LSL 已就位）
- `internal/model/dict.go` — DictDefectCategory / DictStageGate 形态（dict_test_categories 直接复用形态）
- `internal/model/attachment.go` — `BizTypeTestRecord = "test_record"` 常量已预留
- `internal/model/ncr.go` — `Ncr.RecordID` / `TaskID` / `BatchID` 外键已建（Phase 1 D-07）
- `internal/service/attachment/confirm.go` — `ConfirmBatchTx(ctx, tx, bizType, bizID, ids)` 已实现
- `internal/service/errors.go` — sentinel errors 命名规范（`ErrForbidden/Validation/NotFound/Conflict`）+ append-only 模式
- `internal/handler/router.go` — 5 步路由注册顺序（append-only）
- `web/src/views/MaterialDetailView.vue` — 4-Tab 信息架构可复用
- `web/src/views/BatchDetailView.vue` — 3-Tab 占位（已留「检验」tab）
- `web/src/components/attachment/AttachmentUploader.vue` — 复用 Phase 4 上传
- `web/src/stores/attachment.ts` — 复用 Phase 4 串行队列

### Secondary (MEDIUM confidence)
- `.planning/research/ARCHITECTURE.md` — 三层分层 + 单二进制 + service 禁 import gin（已验证 Phase 1/2/4）
- `.planning/research/STACK.md` — Go 1.24 + GORM v1.25.9 + Element Plus 2.10 版本矩阵
- `.planning/research/SUMMARY.md` — 阶段切分 + Phase 3 「动态表单」属建议研究阶段
- `docs/plans/2026-08-08-mfg-test-platform-design.md` §3.4 + §4.2 — 检验数据 schema + 动态检验表单 UI 设计
- `internal/handler/board.go` + `internal/service/board/{column,task}.go` — Phase 2 业务模式（DB Error 翻译 / 列头横拖 / 删列事务）
- `web/src/views/BoardColumnEditDialog.vue` — ElForm + `formRef.validate()` 模式可复用

### Tertiary (LOW confidence — flagged for validation)
- Vue 3.5 + Element Plus 2.10 `:prop` 模板字面量动态表单：与 Phase 4 04-03 同步实施时已验证（vue-tsc 0 err）；本阶段 INSP-05 类似模式需在 TestRecordFormView 实施时再次 vue-tsc 校验
- GORM `db.Transaction(func(tx))` 共享 tx handle 嵌套调用 `attachmentSvc.ConfirmBatchTx(ctx, tx, ...)`：Phase 4 04-03 已验证（13 新测试全 PASS，含 attachment 9 测试）；INSP-06 复用相同模式无需再次验证
- `math.IsNaN` / `math.IsInf` 兜底：Go stdlib 稳定；D-07 实施时确认 number 类型边界

---

## Metadata

**Confidence breakdown:**
- Standard stack: **HIGH** — 无新增依赖；既有版本矩阵已 Phase 4 04-03 验证（vue-tsc 0 err + cross-build 41MB OK）
- Architecture: **HIGH** — 三层分层 / ConfirmBatchTx 共享 tx / 信封业务错误 / Actor 注入 全部 Phase 1/2/4 验证
- Pitfalls: **HIGH** — Pitfall 5/8/10 命中点已锁定（INSP-06/05/06 上传）；所有缓解策略有 Phase 2/4 已验证模式
- Lock column choice (locked_at vs status): **MEDIUM** — D-12 推荐方案但留 Claude's Discretion；glebarez/sqlite ADD COLUMN 已 Phase 4 验证
- Dynamic `:prop` form: **MEDIUM** — PITFALLS §8 警示已明确；实施时需 vue-tsc 校验

**Research date:** 2026-08-08
**Valid until:** 2026-09-07（30 天；本阶段无新版本依赖；GORM/Element Plus/golang-jwt 均稳定线）