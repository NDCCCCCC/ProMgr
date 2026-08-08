# Phase 4: Materials - Context

**Gathered:** 2026-08-08
**Status:** Ready for planning
**Mode**: Vertical MVP（与 Phase 1/2 同模式）
**并行注**: 本阶段 plan / execute 与 Phase 2 (Board) 并行进行——仅依赖 Phase 1 (已完成)。代码 ownership 划分见底部 **Parallel Execution Boundary** 章节。

## Phase Boundary

Phase 4 交付两件并行的物料能力：

1. **物料子域（MAT-01~08, 8 项）**：物料表万级虚拟滚动 + 列方案保存复用 + 表达式 DSL 筛选 + 供应商列表 + 替代料维护 + ECharts 关系图谱 + LTB 生命周期种子。
2. **附件子域（ATT-01~07, 7 项）**：扁平多态附件上传 + temp→confirmed 状态机 + 手动清理接口（cron 钩子留 Phase 6）+ 图片/PDF/Excel 在线预览 + 文件下载兜底。

Phase 1 (D-01) 已一次性建完全部 schema，**本阶段不动表**。本阶段专注业务实现（service / handler / 前端组件）。

## Implementation Decisions

### DSL 表达式筛选（MAT-04 / MAT-05）
- **D-01:** **自研简易 AST**，无第三方依赖。语法：`field op value and/or (group)`。支持 `=` / `!=` / `<` / `<=` / `>` / `>=` / `in` / `not in` / `contains` 八种操作符 + `and` / `or` 两种连接词 + 括号嵌套。生命周期字段用枚举常量（`lifecycle=ltb` 而非 `lifecycle=1`）。
- **D-02:** **中文标签 ↔ schema 列名映射**：前置一份字段元数据 `{代码: "package", 显示: "封装", 类型: "enum/string"}`。语法按显示中文或代码均可匹配（演示叙事用户输中文）。错误信息含行号 + 出错片段 + 最近合法字段提示（人话）。
- **D-03:** DSL 解析 + 转译为 GORM `WHERE` 条件。前端把表达式传给 `GET /api/v1/materials?expr=...`，后端先 tokenize 再 parse 生成条件。**禁止**直接字符串拼接 SQL。
- **D-04:** DSL 解析放 `internal/service/material/dsl.go`（独立子包，~500 行），service 层调用 `dsl.Compile(expr, &filterSpec)` 返错误或 SQL 条件。`service.MaterialList(ctx, expr)` 一行接入，handler 只接 expr 字符串透传。
- **D-05:** AVL（`is_avl`）/ 生命周期（`lifecycle`）/ 替代料类型（`alt_type`）均参与 DSL 字段（需求 MAT-05）。生命周期限定枚举集（`mass_production / nrnd / ltb / eol`），不在枚举集返错「未知生命周期：xxx；可用：量产 / NRND / LTB / EOL」。

### 物料理关系详情页信息架构（MAT-06/07/08）
- **D-06:** **MaterialDetailView 单页 Tab 切换**：四个 tab 自左向右 **基本信息 / 供应商 / 替代料 / 关系图谱**。Tab 计数 badge：供应商数 / 替代料数。基本页内嵌 DSL 搜索结果的反向链接。
- **D-07:** 关系图谱（MAT-08）作为 **物料详情内嵌 Tab**，不另起路由。ECharts force-graph；节点按 AVL / 生命周期着色（AVL=true 主色 / 否则灰；`lifecycle=ltb` 橙黄，`lifecycle=eol` 暗红）；点击节点 → 同页打开该物料的详情页（query string `?from=graph&material=` 纪录来源）。
- **D-08:** **替代料维护**走详情页"替代料"Tab：`+ 添加替代` 按钮 → 弹 dialog（选物料 + AltType 单选 + 条件备注 textarea）。删替代走二次确认。**单向 / 双向替代**：DB 存 A→B；UI 同时显示 B 的"上游有谁替代 B"。

### 列方案保存复用（MAT-02 / MAT-03）
- **D-09:** **后端 user-scoped 持久化**：在 `users` 表加 `column_schemes JSON` 字段（Phase 4 schema 微调例外——但因 Phase 1 D-01 主张"一次建完全表不改表"，**改方案**：新建 `user_column_schemes(id, user_id, scope, name, columns_json, is_default, created_at)` 表，与 users 1:N）。理由：JSON inline 在 users 表会让 users 文档越用越胖且并发写有锁；独立表加 user_id 索引查询更直接。
- **D-10:** `scope` 字段预留（本期只用 `material`，未来可扩展 `test_record` 等复用列方案的页面）。列方案 CRUD API：
  - `GET /api/v1/users/me/column-schemes?scope=material` → 返回该 user 的全部方案
  - `POST /api/v1/users/me/column-schemes` → 新建（含 is_default 仅一个）
  - `DELETE /api/v1/users/me/column-schemes/:id`
- **D-11:** 切换方案在前端顶部下拉「列方案：[Default] ▼ / 自定义方案A / + 新建」+ 拖拽列后变更即「未保存」 dirty 状态，需点「保存为方案」命名。

### 附件生命周期与孤儿清理（ATT-01~03）
- **D-12:** Attachment 表加 `state varchar(16)` 字段（值 `temp` / `confirmed`）+ `temp_until *time.Time`（temp 态有效期）。**注意：D-01 已锁不改表**——本决策**例外**，因 Phase 1 schema 设计时 ATT-03 是延后项，列字段本就未建。修正：D-01 注释需在 Phase 1 后追加「ATT 状态机字段在 Phase 4 实现时一并 ALTER」——这是**唯一的 schema 变更点**，与 Phase 2+ / 3+ 不冲突。
- **D-13:** **temp → confirmed 转换** 走「主业务表单提交成功时」调用 `attachment.ConfirmBatch(ctx, bizType, bizID)`。例如 Phase 3 检验数据提交后调，确认该次提交关联的全部附件。前端上传后 UI 显示「临时（提交后转确认）」；手动删除走单条接口。
- **D-14:** **手动清理接口**：`POST /api/v1/attachments/gc` → admin 触发，扫描 `state=temp AND temp_until < now()` 的记录：DB 删 + 物理文件 `os.Remove`。返 `{deleted: N, freed_bytes: M}`。**Phase 6 cron 只需**在 `internal/service/schedule/jobs/attachment_gc.go` 写一个调此 service 的 wrapper，cron 部分延后。
- **D-15:** 24h 阈值 → 常量 `ATT_TEMP_TTL = 24 * time.Hour` 配 `config.json` 可调（与后续调度任务共用）。

### 附件预览（ATT-04/05/06/07）
- **D-16:** **vue-pdf-embed**（PDF 分页）+ **Element Plus `el-image` viewer**（图片）+ **SheetJS 0.18.5**（Excel/CSV 只读表格）+ 其他格式 HTTP 下载兜底。四种 UI 路由由 `Content-Type` 决定。预览页走 `/uploads/:stored_path` 的 inline URL（`Content-Disposition: inline`），不下载。
- **D-17:** 上传进度用 axios `onUploadProgress`，实时显示百分比 + 文件大小 + 速度。**多文件**逐个排队提交，UI 走 `el-upload` 列表逐项独立进度（不用并发，请求串行避免 SQLite 写竞争）。
- **D-18:** 上传接口：`POST /api/v1/attachments` (multipart) → 返 `{id, stored_path, state: "temp", temp_until: "..."}`，前端记得把此 ID 集合跟主业务表单提交时一起发给后端（由后端调 ConfirmBatch）。

### 物料数据流与种子（MAT 全集）
- **D-19:** 物料列表接口分页：`GET /api/v1/materials?expr=...&page=1&page_size=50` → `{items, total, page, page_size}` 沿用 Phase 1 D-15 信封 + 分页元。**虚拟滚动**：`el-table-v2`（`el-table` 万级会卡，Phase 1 已警示，避免踩坑）。
- **D-20:** **LTB 种子覆盖**：种 30 个物料（足够验证虚拟滚动但不至于页面太长）：
  - 10 个 `mass_production`（含 5 个电阻 / 3 个电容 / 2 个 IC）
  - 8 个 `nrnd`
  - **6 个 `ltb`**（关键演示——筛选 `lifecycle=ltb` 出关键备料清单）+ 部分带 `ltb_deadline` 在 30 天内
  - 6 个 `eol`
  - 每物料平均 2 个供应商（一家 `is_primary=true`）
  - 5 对典型替代关系（含 1 对 `condition` 类型带条件备注）
- **D-21:** 物料唯一性 `code` 唯一索引（Phase 1 D-07 已建）。前端批量粘贴物料时，冲突走行级错误提示，不阻整个粘贴。

### API 与权限矩阵（与 Phase 1/2 信封 + RBAC 沿用）
- **D-22:** 新增权限码（写入 `permissions` 表 + role_permissions seed）：
  - `material:read` → 全员（admin / tester / viewer）
  - `material:write` → admin + tester
  - `material:delete` → admin only
  - `material:supplier:write` → admin + tester
  - `material:alt:write` → admin + tester
  - `attachment:upload` → 全员
  - `attachment:download` → 全员
  - `attachment:gc` → admin only
  - `column_scheme:write` → 用户本人（中间件仅校 JWT，service 层校 user_id == actor.UserID）
- **D-23:** REST 端点全集（按子域分组，全部插入 `internal/handler/router.go` 现有 `/api/v1` 组）：
  - **Materials**：`GET /materials`、`GET /materials/:id`（含聚合：基本信息 + supplier_count + alt_count）、`POST /materials`、`PUT /materials/:id`、`DELETE /materials/:id`
  - **Suppliers**：`GET /materials/:id/suppliers`、`PUT /materials/:id/suppliers/:sid`（改 is_primary / price / lead_time 等）
  - **Substitutions**：`GET /materials/:id/alts`、`POST /materials/:id/alts`、`DELETE /alts/:id`
  - **Graph**：`GET /materials/:id/graph?depth=2` → `{nodes, edges}`（服务端聚合，避免前端多次调用）
  - **Column Schemes**：`GET /users/me/column-schemes`、`POST /users/me/column-schemes`、`DELETE /users/me/column-schemes/:id`
  - **Attachments**：`POST /attachments`（multipart，返回 temp 记录）、`GET /attachments/:id`、`DELETE /attachments/:id`、`POST /attachments/confirm`（携带 `{attachment_ids, biz_type, biz_id}`，`POST /attachments/gc`（admin）
  - **biz 关联列表**：`GET /:biz_type/:biz_id/attachments` → 该实体全部 confirmed 附件
- **D-24:** 图谱 API 控制：节点数硬上限 ≤50（研究阶段 ROADMAP 已警示 ECharts 力导向图 CPU 占用），超过返 `GRAPH_TOO_LARGE` 错误，前端提示「关系过多请先筛选物料」。

### 前端骨架
- **D-25:** 新增页面（路由注册顺序不影响 Phase 2）：
  - `MaterialListView.vue`（顶层 `/materials`）：搜索栏（DSL 输入框 + 校验提示）+ 列方案选择下拉 + el-table-v2
  - `MaterialFormView.vue`：创建 / 编辑物料
  - `MaterialDetailView.vue`：4 Tab 信息架构
  - `AttachmentUploader.vue`：可复用业务表单组件，封装 el-upload + 进度条 + ConfirmBatch 调用
- **D-26:** Pinia 新增 `materialStore`、`columnSchemeStore`。`materialStore` 持有当前 DSL expr + 结果列表 + 滚动游标；`columnSchemeStore` 持久化当前 user 的方案（启动时 `GET` 一次）。

### 并行执行的安全契约 (Parallel Execution Boundary)
- **D-27:** **代码 ownership 划分（与 Phase 2 并行避免冲突）**：
  - Phase 4 本会话独占（不与 Phase 2 重叠）：
    - 新建文件：`internal/model/material.go` 已有 / 不用动；新建 `internal/service/material/`、`internal/service/material/dsl/`
    - 新建 `internal/service/attachment/`
    - 新建 `internal/handler/{material,attachment,column_scheme}.go`
    - 新建 `web/src/views/{MaterialListView,MaterialDetailView,MaterialFormView}.vue`
    - 新建 `web/src/stores/{material,columnScheme}.ts`
  - **共享文件需互锁**（不可并发修改）：
    - `internal/handler/router.go`：在 `/api/v1` 段新增路由——**Phase 2 也可能加 batch board 路由**。本会话仅 append，不改 Phase 2 路由
    - `cmd/server/main.go`：新增 service 注入——同样仅 append
    - `internal/model/base.go`：不变
    - `internal/model/material.go`：**不动**（Phase 1 已锁 D-01）
    - `internal/model/attachment.go`：**ATT-03 字段是唯一 schema 增量**——本会话用 GORM AutoMigrate 加列不需 raw SQL（glebarez/sqlite 支持 ADD COLUMN）
    - **DB 文件 `promgr.db`**：两套同时启动会撞——Phase 4 启动时使用独立 DB 名 `promgr_phase4.db`（env 切），合并到主线前 rename 回去
    - **前端 `web/dist/`**：本阶段改前端会影响 embed——Phase 2 也可能同时改前端。约定：**本会话不主动 rebuild `web/dist`**（planner 阶段 + execute 阶段都避开 `npm run build` / `make build` 触发的 embed 重生成），让 Phase 2 收尾时一次性 rebuild

## Claude's Discretion

下列战术细节由 planner / executor 自行决定（已与用户确认不在决策范围）：
- DSL parser 实现技术（手写递归下降 vs Pratt parser；默认手写递归下降，对语法简单够用）
- ECharts 力导向图具体配置（`force` 参数 / `repulsion` / 动画曲线）
- Schema 新表 `user_column_schemes` 的具体列（uuid vs uint id；默认沿用 BaseModel `uint id + CreatedAt/UpdatedAt`）
- 虚拟滚动时是否启用列固定（`fixed` 列），可能影响行高采样
- `column_schemes.scope` 枚举值定义（先用 `material` 单值，未来扩 `test_record` / `batch`）
- 附件上传 chunk size / 并发设置（默认 axios 顺序单文件）
- 自研 DSL 是否有「字段类型推导」高级特性（默认不做，按字段元数据推导已够用）

## Canonical References

Downstream agents MUST read these before planning or implementing.

### Project context
- `.planning/PROJECT.md` — 项目定位 / 核心价值（Quality Loop）/ 16 人日预算 / 已锁决策（关键 P-1~12）
- `.planning/REQUIREMENTS.md` §物料优选库 (MAT-01~08) / §附件 (ATT-01~07) — 完整 15 项验收口径
- `.planning/STATE.md` — Phase 1 架构不变量 6 项 + 已锁决策（`is_blocked` / `is_terminal` / 整列重排 / 乐观更新 / 鱼骨 SVG / 双端 RBAC）
- `.planning/ROADMAP.md` — Phase 4 成功标准 5 条 + 与 Phase 1/6 的依赖边
- `.planning/phases/01-foundation/01-CONTEXT.md` — Phase 1 已锁决策全集（D-01~D-23），本阶段不重提
- `.planning/phases/02-board/02-CONTEXT.md` — Phase 2 决策 + 中间层模式（D-19/20 API 形态 / D-21 vuedraggable / D-22 El-card）

### Research
- `.planning/research/SUMMARY.md` §实施模式 — 阶段切分 / Phase 4 沿用 Phase 1 不变量
- `.planning/research/ARCHITECTURE.md` — 单二进制 / 分层意图 / Service 禁 import gin 不变量
- `.planning/research/STACK.md` — Vue 3.5 + Element Plus 2.10 + echarts 5.6 + vue-pdf-embed 1.2 + xlsx 0.18.5 版本矩阵
- `.planning/research/PITFALLS.md` §Vue 3 drag pitfalls — el-table-v2 虚拟滚动 / Vue 3 ref 重渲陷阱
- `.planning/research/FEATURES.md` §物料管理 — LTB / AVL / 替代料 / 5W / 制造业选型行业口径

### Authoritative design doc
- `docs/plans/2026-08-08-mfg-test-platform-design.md` — Phase 4 物料优选模块设计 / Material/Supplier/MaterialAlt 数据模型 / ECharts 力导向图选型
- `internal/model/material.go` — Phase 1 已建 schema，含 `Lifecycle` (mass_production/nrnd/**ltb**/eol)、`Supplier` / `MaterialSupplier` (含 is_primary/lead_time/price/moq) / `MaterialAlt` (full/condition/one_way)
- `internal/model/attachment.go` — Phase 1 已建 `Attachment` 扁平多态 + `BizTypeMaterial` 已预留

### Existing implementation (Phase 1 + 2 已交付)
- `internal/handler/router.go` — 现有路由注册模板，本阶段仅 append 不改 Phase 1/2 路由
- `internal/handler/{auth,product,batch}.go` + `internal/handler/api.go` + `no_route.go` — 信封体 `OK(c, data)` / `Fail(c, code, msg)` 复用
- `internal/service/{auth,product,batch}/` + `internal/service/errors.go` — 三层分层 + `ErrForbidden` 哨兵，新 `material` / `attachment` 子包沿用
- `internal/middleware/{actor_gin,jwt,rbac}.go` — `RequirePerm(c, "x:y")` 中间件 + Actor ctx 注入
- `web/src/views/BatchDetailView.vue` — Tab 拆分组件模式可复用（MaterialDetailView 同样 4 tab）
- `web/src/router/` + `web/src/directives/v-perm.ts` — `v-perm` 已注册；本阶段在路由 meta.perm 直接用
- `web/src/api/{client,interceptors}.ts` — axios 拦截器已配置 Bearer / 401 / 非 0 code 弹 toast
- `web/src/stores/auth.ts` — Pinia store 模式可复用（materialStore / columnSchemeStore 沿用 setup syntax）

## Existing Code Insights

### Reusable Assets
- **`Lifecycle` Go 枚举 + 4 常量**（mass_production/nrnd/ltb/eol）：DSL 字段直接引用，不需要再定义。
- **`Attachment.BizType = "material"` 常量**：本阶段 attachment 上传 biz_type 直接复用，避免新增字典。
- **`BaseModel` 结构**：所有新表直接 embed；不含 DeletedAt 与已锁一致。
- **路由 envelope `OK(c, gin.H{...})`**：列表返分页元 `{items, total, page, page_size}`；异常返 `Fail(c, code, msg)`。
- **seed 幂等 helper**（Phase 1 已建 `seed.go`）：本阶段种 30 物料 / 6 供应商 / 5 替代关系沿用相同模式。

### Established Patterns
- **三层分层**：handler (参数校验 + 信封) / service (业务 + Actor 判权) / model (GORM)。Service 必须不 import gin/net/http（CI grep gate）；本阶段新 service 一律不引。
- **Actor 注入 ctx**：service 方法统一收 `ctx context.Context`；权限 / ownership 校 `actor.FromCtx(ctx)`。
- **service 错误哨兵**：本阶段新增 `ErrDSLInvalid` / `ErrMaterialNotFound` / `ErrAltCycle` / `ErrAttachmentTemp` 等。每个新 sentinel 在 `internal/service/material/errors.go` / `internal/service/attachment/errors.go` 单文件定义。
- **Sort numbering 10-based gap**：Phase 2 D-23 已锁模式，本阶段如有顺序字段沿用（如 schema 排序）。
- **路由注册顺序**：API → Swagger → /uploads → /assets → NoRoute（架构不变量 #5），新路由 append 在 v1 组内。

### Integration Points
- **路由**：`internal/handler/router.go` v1 组 append。Phase 4 不动 Phase 2 路由，不动 5 步注册顺序。
- **embed / SPA fallback**：前端新建视图走 `web/src/router/index.ts` 加路由 + Pinia store；`web/dist/` 不在 Phase 4 rebuild（与 Phase 2 共享）。
- **Swagger**：`cmd/server/main.go` 顶部 swag 注释已含；新增 endpoint 必须中文 `// @Summary` + 英文 `Tags: "material" / "attachment"` + 完整 Param/Success/Failure。`swag init` 在 Phase 2 收尾或本阶段尾任一时点跑一次即可。
- **embed 不动原则**：Phase 4 不重建 `web/dist` 嵌入产物（避免与 Phase 2 front-end build 撞车）；阶段尾或合并到主线后单点 build。
- **DB 隔离**：本阶段开发期用 `promgr_phase4.db`，交付前 merge 到 `promgr.db`。两套 DB 不能并发启动。
- **权限种子扩展**：在 `permissions` + `role_permissions` 表 patch seed，新增 D-22 列出的 9 条权限码；启动时 sync.Map 缓存加载（与 Phase 1 D-10 已锁的模式一致）。

## Specific Ideas

- **演示叙事开场（物料）**：admin 登录 → 进 `/materials` → 在 DSL 框输 `lifecycle=ltb` 回车 → 列表缩小到 6 条 LTB 备料清单 → 点某物料 → 进详情 → 切到"关系图谱"Tab → 看力导向图 EOL/AVL 节点颜色差异 → 切到"供应商"Tab → 改某供应商 `is_primary=true` → 提示「主供变更已生效」→ 切到"替代料"Tab → 加替代关系。
- **演示叙事开场（附件）**：在 MaterialFormView 上传物料规格书 PDF → 进度条 → 上传后 UI 显示「临时（24h 内未确认会被清理）」→ 表单点"保存" → 立刻看到附件变"已确认"badge。
- **演示切角色**：登录页"一键登录 tester" → tester 视角下 `/materials` 仍能浏览，但"新建物料"按钮消失（`v-perm`）+ 直调 POST `/materials` 返 403。
- **设计说明关键代码定位**：
  - DSL AST 解析 → `internal/service/material/dsl/parser.go:Compile()`
  - DSL→GORM WHERE 翻译 → `internal/service/material/dsl/compile_to_query.go:MaterialList()`
  - 图谱服务端聚合（避免客户端乱调） → `internal/service/material/graph.go:AggregateGraph()`
  - 附件 ConfirmBatch 单事务 → `internal/service/attachment/confirm.go:ConfirmBatchTx()`
  - 附件 GC stub（Phase 6 cron 钩子） → `internal/service/attachment/gc.go:RunGC()`
  - 列方案 user-scoped 持久化 → `internal/service/column_scheme/store.go:SaveForCurrentUser()`
- **作用域说明**：物料"products"字段（Phase 1 D-23 已建 `text` JSON 快照）本阶段不引 UI 编辑器（避免引 Phase 3 业务依赖）；种子阶段预填几个示例即可。

## Deferred Ideas

- **WIP 硬拒绝（API 拒收）**：Phase 2 D-14 已锁软警告；跨阶段不动。
- **物料 - 业务物料清单（哪些批次用了哪些物料）**：跨 Phase 3 业务，本阶段不引入（避免与 TestRecord 模型耦合）。如未来要，做 `material_usages(biz_type, biz_id, material_id)` 即可。
- **物料价格历史与成本趋势**：v2 需求。
- **物料审批流程**（申请新增 / 修改 / EOL 上下架）：v2 需求，制造业大公司有流程，中小公司可能跳过。
- **替代关系反向传导**（A 替代 B 后，A 上游也被传导替代）：本阶段 UI 显示"上游替代"，不实施自动传导。
- **附件病毒扫描 / 哈希去重**：v2；本阶段仅校验 `checksum` 存表。
- **物料 PDF 规格书 OCR 解析入库**：v2。
- **完整 DSL 函数库**（LEN / UPPER / DATE 等）：v2。
- **GC 调度驱动**：cron 部分 Phase 6 做，本阶段只 stub service 函数。

---

## Parallel Execution Boundary（与 Phase 2 并行）

**Owner**: 本会话（Phase 4 planning → execute）
**Phase 2 owner**: 另一会话（继续中）

### 文件 ownership 表

| 路径 | Phase 4 操作 | Phase 2 操作 | 冲突风险 |
|------|--------------|--------------|----------|
| `internal/handler/router.go` | append 路由 | append batch board 路由 | **低**（各自 append，不改对方） |
| `cmd/server/main.go` | append service 注入 | append board service 注入 | **低** |
| `internal/service/errors.go` | 不动 | 可能加 `ErrBlocked` | **无**（各自用独立子包） |
| `internal/model/*.go` | 不动（D-12 例外：attachment 加 state/temp_until） | 不动 | **极低** |
| `web/dist/` | **不 rebuild** | 可能 rebuild | **避免中** |
| `promgr.db` | 用 `promgr_phase4.db` env 切 | 用 `promgr.db` | **避免中** |
| `web/src/router/index.ts` | append 物料相关路由 | append board 相关路由 | **低** |

### 合并到主线时点

由 `/gsd:complete-milestone` 或用户手动触发：
1. 两套 schema 合并（Phase 2 不改表，Phase 4 只加 attachment state/temp_until 列）
2. DB 文件 rename `promgr_phase4.db` → `promgr.db`
3. `web/dist/` 一次性 rebuild
4. swag init 生成最终 Swagger 文档
5. seed 文件合并（D-20 Phase 4 物料种子 + Phase 2 工单种子）

---

*Phase: 4-Materials*
*Context gathered: 2026-08-08 (parallel with Phase 2 execution)*
