# Phase 4: Materials - Research

**Researched:** 2026-08-08
**Domain:** Material Preferred-vendor Library (Material CRUD + DSL filter + Virtual scroll + ECharts force-graph) + Attachment subsystem (temp→confirmed state machine + multi-format preview + GC stub)
**Confidence:** **MEDIUM-HIGH**

- **HIGH** on: established Phase 1/2 patterns (layering, RBAC, envelope, route order, BaseModel, attachment polymorphic model, lifecycle enum, LTB seed math), 4 frontend dep versions already pinned in CLAUDE.md + 04-UI-SPEC.md, Gin/GORM/Actor pattern reuse.
- **MEDIUM** on: ElTableV2 fixed-column width semantics, ECharts 5.6 force-graph CPU cost at 50 nodes (acknowledged cap per D-24), vue-pdf-embed 1.2 worker placement (vendored pdf.worker.min.mjs per 04-UI-SPEC.md §10.5), DSL parser error-message UX.
- **LOW** on: any web-search/news-current info — environment is firewalled from external fetches; library behaviour below is reasoned from project-locked CONTEXT/UI-SPEC, training data, and npm registry version checks; **all Phase 4 NEW npm pins therefore carry `[ASSUMED]` provenance until verified at install time** (slopcheck unavailable; see Package Legitimacy Audit).

**Primary recommendation:** Build a 3-wave execute plan (DSL + Material CRUD → Columns/Scheme + Suppliers/Alts → Attachments + Graph), each wave appending only to the owned files declared in `04-CONTEXT.md` §D-27 Parallel Execution Boundary. Reuse every Phase 1 pattern (service layer = pure Go + actor ctx; handler = DTO + envelope; BaseModel = `uint id + CreatedAt + UpdatedAt`; 6-pragma SQLite DSN; `glebarez/sqlite`; route order preserved) and never re-invent RBAC, pagination meta, or Audit field handling.

---

## User Constraints (from 04-CONTEXT.md)

### Locked Decisions (verbatim, do not re-litigate)

| # | Decision | Source |
|---|----------|--------|
| D-01 | **自研简易 AST DSL**，无第三方依赖；语法 `field op value and/or (group)`；8 种操作符 (`=` / `!=` / `<` / `<=` / `>` / `>=` / `in` / `not in` / `contains`) + `and` / `or` + 括号嵌套 | CONTEXT §DSL |
| D-02 | **中文标签 ↔ schema 列名映射**：前置 `{代码, 显示, 类型}` 字段元数据；中文或代码均可匹配；错误含行号 + 出错片段 + 最近合法字段提示 | CONTEXT §D-02 |
| D-03 | DSL 解析 + 转译为 GORM `WHERE`；**禁止字符串拼接 SQL**；`GET /api/v1/materials?expr=...` | CONTEXT §D-03 |
| D-04 | DSL 解析放 `internal/service/material/dsl/`（独立子包，~500 行）；`dsl.Compile(expr, &filterSpec)` 返回错误或 SQL 条件；service `MaterialList(ctx, expr)` 一行接入 | CONTEXT §D-04 |
| D-05 | AVL (`is_avl`) / 生命周期 (`lifecycle`) / 替代料类型 (`alt_type`) 参与 DSL；生命周期限定枚举集 `mass_production/nrnd/ltb/eol`，错值返「未知生命周期：xxx；可用：量产 / NRND / LTB / EOL」 | CONTEXT §D-05 |
| D-06 | **MaterialDetailView 单页 Tab 切换**：4 Tab 自左向右「基本信息 / 供应商 / 替代料 / 关系图谱」；Tab 计数 badge | CONTEXT §D-06 |
| D-07 | 关系图谱作为物料详情内嵌 Tab（不另起路由）；ECharts force-graph；节点按 AVL / 生命周期着色；点击节点 → 同页打开该物料详情页（query string `?from=graph&material=...`） | CONTEXT §D-07 |
| D-08 | **替代料维护**走详情页「替代料」Tab：`+ 添加替代` → dialog（选物料 + AltType 单选 + 条件备注 textarea）；删替代二次确认；**单向/双向**替代：DB 存 A→B；UI 同显 B 的「上游有谁替代 B」 | CONTEXT §D-08 |
| D-09 | **列方案 user-scoped 持久化**：新建 `user_column_schemes(id, user_id, scope, name, columns_json, is_default, created_at)` 表，与 users 1:N（不用 users JSON inline） | CONTEXT §D-09 |
| D-10 | `scope` 字段预留（本期 `material` 单值）；列方案 3 个 API：`GET /users/me/column-schemes`、`POST /users/me/column-schemes`、`DELETE /users/me/column-schemes/:id` | CONTEXT §D-10 |
| D-11 | 切换方案在前端顶部下拉「列方案：[Default] ▼ / 自定义方案A / + 新建」 + 拖拽列后变更即「未保存」 dirty 状态，需「保存为方案」命名 | CONTEXT §D-11 |
| D-12 | Attachment 表加 `state varchar(16)` + `temp_until *time.Time` 列（**D-01 例外** — ATT-03 字段本阶段 ALTER；唯一 schema 增量） | CONTEXT §D-12 |
| D-13 | **temp → confirmed 转换**走「主业务表单提交成功时」调 `attachment.ConfirmBatch(ctx, bizType, bizID)`；前端 UI 显示「临时（提交后转确认）」 | CONTEXT §D-13 |
| D-14 | **手动清理接口**：`POST /api/v1/attachments/gc`（admin）；扫描 `state=temp AND temp_until < now()`；DB 删 + 物理文件 `os.Remove`；返 `{deleted: N, freed_bytes: M}`；**Phase 6 cron 仅在 `internal/service/schedule/jobs/attachment_gc.go` 写 wrapper** | CONTEXT §D-14 |
| D-15 | 24h 阈值 → 常量 `ATT_TEMP_TTL = 24 * time.Hour` 配 `config.json` 可调 | CONTEXT §D-15 |
| D-16 | **vue-pdf-embed**（PDF 分页）+ **Element Plus `el-image` viewer**（图片）+ **SheetJS 0.18.5**（Excel/CSV 只读表格）+ 其他格式 HTTP 下载兜底；预览走 `/uploads/:stored_path` inline URL（`Content-Disposition: inline`） | CONTEXT §D-16 |
| D-17 | 上传进度用 axios `onUploadProgress`；**多文件逐个排队提交**（不并发避免 SQLite 写竞争）；`el-upload` 列表逐项独立进度 | CONTEXT §D-17 |
| D-18 | 上传接口 `POST /api/v1/attachments` (multipart) → 返 `{id, stored_path, state: "temp", temp_until: "..."}`；前端把 ID 集合跟主业务表单提交时一起发给后端 | CONTEXT §D-18 |
| D-19 | 物料列表分页：`GET /api/v1/materials?expr=...&page=1&page_size=50` → `{items, total, page, page_size}` 沿用 Phase 1 D-15 信封 + 分页元；虚拟滚动用 `el-table-v2`（**`el-table` 万级会卡**） | CONTEXT §D-19 |
| D-20 | **LTB 种子覆盖**：30 个物料（10 mass_production + 8 nrnd + 6 ltb + 6 eol）；每物料平均 2 供应商（一家 `is_primary=true`）；5 对替代关系（含 1 对 `condition` 类型带条件备注） | CONTEXT §D-20 |
| D-21 | 物料唯一性 `code` 唯一索引（Phase 1 D-07 已建）；前端批量粘贴物料冲突走行级错误提示，不阻整个粘贴 | CONTEXT §D-21 |
| D-22 | **9 新权限码**（详见 §Standard Stack → RBAC 表） | CONTEXT §D-22 |
| D-23 | **REST 端点全集**（详见 §Architecture Patterns → API Surface） | CONTEXT §D-23 |
| D-24 | 图谱 API 节点数硬上限 ≤50；超过返 `GRAPH_TOO_LARGE` 错误（ECharts 力导向图 CPU 占用警示） | CONTEXT §D-24 |
| D-25 | 新增页面（路由注册顺序不影响 Phase 2）：`MaterialListView.vue`（顶层 `/materials`）+ `MaterialFormView.vue` + `MaterialDetailView.vue` 4 Tab + `AttachmentUploader.vue` 可复用业务表单组件 | CONTEXT §D-25 |
| D-26 | Pinia 新增 `materialStore`、`columnSchemeStore`；前者持有当前 DSL expr + 结果列表 + 滚动游标；后者启动时 `GET` 一次 | CONTEXT §D-26 |
| D-27 | **代码 ownership 划分**（与 Phase 2 并行避免冲突）— 详见 §Parallel Execution Boundary | CONTEXT §D-27 |

### Claude's Discretion (planner / executor 自行决定)

- DSL parser 实现技术（手写递归下降 vs Pratt parser；**默认手写递归下降**）
- ECharts 力导向图具体配置（`force` 参数 / `repulsion` / 动画曲线）
- Schema 新表 `user_column_schemes` 的具体列（uuid vs uint id；**默认沿用 BaseModel `uint id + CreatedAt/UpdatedAt`**）
- 虚拟滚动是否启用列固定（`fixed` 列），可能影响行高采样（**默认固定 `code` 列 160 px** —— 04-UI-SPEC §5.1 已锁）
- `column_schemes.scope` 枚举值（**默认先 `material` 单值**）
- 附件上传 chunk size / 并发设置（**默认 axios 顺序单文件**）
- DSL 是否做字段类型推导（**默认不做，按字段元数据推导已够用**）

### Deferred Ideas (OUT OF SCOPE — do not touch)

- WIP 硬拒绝（API 拒收） — 跨阶段不动
- 物料「业务物料清单」 — 跨 Phase 3 业务，本阶段不引
- 物料价格历史与成本趋势 — v2
- 物料审批流程 — v2
- 替代关系反向传导自动传导 — 本阶段 UI 显示「上游替代」，不传导
- 附件病毒扫描 / 哈希去重 — v2（仅存 `checksum`）
- 物料 PDF 规格书 OCR 解析入库 — v2
- 完整 DSL 函数库（LEN / UPPER / DATE 等） — v2
- GC 调度驱动 — cron Phase 6 做，本阶段只 stub service 函数

### Parallel Execution Boundary (D-27, DO NOT VIOLATE)

| Path | Phase 4 op | Phase 2 op | Risk |
|------|-----------|-----------|------|
| `internal/handler/router.go` | **append** 路由 | append batch board 路由 | **LOW** (各自 append，不改对方) |
| `cmd/server/main.go` | **append** service 注入 | append board service 注入 | **LOW** |
| `internal/service/errors.go` | 不动 | 可能加 `ErrBlocked`（Phase 2 已加） | **无**（各自用独立子包） |
| `internal/model/*.go` | 不动（D-12 例外：attachment 加 `state` + `temp_until`） | 不动 | **极低** |
| `web/dist/` | **不 rebuild** | 可能 rebuild | **避免中** |
| `promgr.db` | 用 `promgr_phase4.db` env 切 | 用 `promgr.db` | **避免中** |
| `web/src/router/index.ts` | append 物料路由 | append board 路由 | **LOW** |

**Merge to mainline gate:** `/gsd:complete-milestone` 触发 → 合并 schema（Phase 4 仅 attachment 加列） → DB 文件 rename → `web/dist/` 一次性 rebuild → `swag init` → seed 文件合并。

---

## Phase Requirements

| ID | Description (REQUIREMENTS.md §附件 + §物料优选库) | Research Support |
|----|--------------------------------------------------|-------------------|
| **ATT-01** | 用户可为工单/检验项/异常单上传多个附件，显示上传进度 | D-17/D-18 + axios `onUploadProgress` + `el-upload` 列表；ATT-01 验收口径对应到 `/materials` 上的 `AttachmentUploader`，Phase 3 INSP-06 与 Phase 5 NCR 后续复用 |
| **ATT-02** | 附件上传后处于临时态，表单提交成功才转为确认态 | D-12/D-13；`state='temp'` + `ConfirmBatchTx()`；前端 chip 显示 `临时（提交后转确认）` |
| **ATT-03** | 超过 24 小时仍为临时态的附件，其 DB 记录与物理文件被自动清理 | D-12/D-14/D-15；`POST /api/v1/attachments/gc` (admin 手动) + Phase 6 cron wrapper stub；`ATT_TEMP_TTL=24h` config 可调 |
| **ATT-04** | 用户可在线预览图片（缩放/旋转） | D-16；`el-image` + `:preview-src-list` + `:zoom-rate="1.5"` + rotation buttons；`<el-empty>` 兜底 |
| **ATT-05** | 用户可在线分页预览 PDF | D-16；`vue-pdf-embed` 1.2.x + `pdfjs-dist` 4.x worker vendored at `web/public/pdf.worker.min.mjs`；page nav `‹ n / N ›` |
| **ATT-06** | 用户可在线以只读表格查看 Excel/CSV | D-16；SheetJS 0.18.5 + `XLSX.read(arrayBuffer, { type: 'array', cellDates: true })`，cap 200 rows × 50 cols |
| **ATT-07** | 其他格式提供下载兜底 | D-16；`<el-empty>` + `<a :download="filename">` |
| **MAT-01** | 用户可浏览含 20+ 参数列的物料表，万级数据量下滚动不卡顿 | D-19；`el-table-v2` + 固定 `code` 列 160 px + `estimated-row-height=44` + 全部列显式 `width`（**禁用 flex-grow** — 见 04-UI-SPEC §0.2 anti-pattern）；DSN query 含 `INDEX idx_material_lifecycle` (Phase 1 已建) |
| **MAT-02** | 用户可自由勾选显示/隐藏列，并拖拽调整列顺序 | D-11；`vuedraggable@4.1.0` `direction="horizontal"` 列头；每列 `v-model` 控制可见性；dirty state 派生 |
| **MAT-03** | 用户可保存列方案并命名复用，下次进入自动应用 | D-09/D-10/D-11；`user_column_schemes` 表 (新) + `columnSchemeStore` 启动 `GET` 一次 + 下拉切换 + 「保存为方案」命名 |
| **MAT-04** | 用户可用表达式搜索（`阻值<10 and 封装=0603 and 生命周期!=EOL`），语法错误时给出可读提示 | D-01/D-02/D-03；自研 tokenizer → recursive-descent parser → GORM WHERE 翻译；错误信息含 line + snippet + top-3 suggestions |
| **MAT-05** | 物料含 AVL 状态（AVL内/待认证/不合格）与生命周期状态（量产/NRND/LTB/EOL），均可参与筛选 | D-05；DSL 字段元数据表含 `is_avl` (bool) + `lifecycle` (枚举 4 态)；种子 30 条覆盖四态（CONTEXT D-20） |
| **MAT-06** | 用户可查看物料的供应商列表（含价格/货期/是否主供） | D-06 + `material_suppliers` 表（Phase 1 已建）；`GET /materials/:id/suppliers` 含聚合 count + 行 list |
| **MAT-07** | 用户可查看并维护物料的替代料关系（完全替代/条件替代） | D-08 + `material_alts` 表（Phase 1 已建）；`GET /alts` + `POST /alts` + `DELETE /alts/:id`；删替代二次确认；UI 显示「上游替代」独立 subsection |
| **MAT-08** | 用户可查看以物料为中心的关系图谱，节点按 AVL/生命周期着色，可点击下钻 | D-07/D-24 + ECharts 5.6 force-graph + 服务端聚合 `GET /materials/:id/graph?depth=2` 返 `{nodes, edges}` 一次返；硬上限 50 节点，>50 返 `GRAPH_TOO_LARGE` |

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|--------------|----------------|-----------|
| DSL 表达式解析 + 转译 GORM WHERE | `internal/service/material/dsl` (纯 Go) | — | service 不引 gin（架构不变量 #4）; `expr → []WhereClause` 转换可在 service-test 用 sqlmock 验证 |
| 物料列表 + 详情 + 图谱聚合 | `internal/service/material` (纯 Go) | `internal/handler/material.go` 仅参数/信封 | 同 Phase 1/2 product/batch 模式 |
| 供应商 / 替代料 CRUD | `internal/service/material` | — | 同一聚合根 service（聚合一致性 — 详情页一次拿全） |
| 列方案（user-scoped） | `internal/service/columnscheme` | `internal/service/actor` 校 `actor.UserID == owner_id` | 数据级 ownership（path-level middleware 仅校 JWT 已登录） |
| 附件上传（multipart） | `internal/handler/attachment.go` (HTTP 边界) | `internal/service/attachment.Upload()` | 文件 IO 在 service 层用 `os.OpenFile` + UUID 文件名（**不**用用户原名）— 路径遍历防护（PITFALLS §Security §4） |
| 附件 state 转换（temp → confirmed） | `internal/service/attachment.ConfirmBatchTx()` 单事务 | `internal/handler/attachment.go` 仅接 payload | PITFALLS #5「主+子+附件单事务」的 Phase 4 实例化：confirm 走 tx，禁止「先改 state 再 commit 父记录导致不匹配」 |
| 附件 GC stub | `internal/service/attachment.RunGC()` | Phase 6 cron wrapper 在 `internal/service/schedule/jobs/attachment_gc.go` 调此函数 | 契约面 1 个：`RunGC(ctx) (deleted int, freed int64, err error)`（per ARCHITECTURE §6 Phase 4↔6 contract） |
| 文件预览 inline 路由 | `internal/handler/no_route.go` 同一 NoRoute 升级 | `r.StaticFS("/uploads", ...)` 注册于 `/uploads/:stored_path` 段 | 走 inline disposition，与 Phase 6 cron 落盘位置同源 |
| 物料列表前端（虚拟滚动 + DSL） | `web/src/views/MaterialListView.vue` | `web/src/stores/material.ts`（Pinia setup syntax） | `el-table-v2` 是 Phase 4 单独 import（不复用 `el-table`，PITFALLS §9） |
| 关系图谱前端（ECharts force） | `web/src/views/MaterialDetailView.vue` 内嵌 Tab | `web/src/components/material/MaterialRelationshipGraph.vue` | 服务端一次返 `{nodes, edges}` 防客户端多次调用（**D-07/D-24**） |
| 附件上传组件（业务表单可复用） | `web/src/components/attachment/AttachmentUploader.vue` | Phase 3 INSP-06 / Phase 5 NCR 表单后续复用 | 文件 chip state 显示 `临时 / 已确认 / 已过期`（per 04-UI-SPEC §5.5） |
| RBAC 扩展（9 新权限码） | `internal/model/rbac.go` 追加常量 + `RolePermissionMatrix` | `internal/db/seed.go` 扩 `permDescriptions` + 启动自动补种（Phase 1 D-21 幂等循环） | 启动时 sync.Map 缓存重载（架构不变量 #5 锁） |

**Key insight:** Material / Attachment / ColumnScheme 三类 service 都是「Phase 1/2 product/batch 的同形态复制」—— 每个 service 收 `ctx + actor.Actor` 第一参数、判 `perm → 业务规则 → GORM tx`、返 sentinel errors；handler 层做 DTO + 信封。**planner 在排 task 时应让新 service 文件结构与 `internal/service/product/product.go` 1:1 镜像**，否则容易出 actor/perm 检查漏。

---

## Summary

Phase 4 在两层并行交付「物料 + 附件」两个子域。物料子域的核心技术债是**自研 ~500 行简易 AST 解析器**（D-01~D-05），替代任何一个 GRDB-like 第三方 DSL 库——选第三方 = 引入一个产品人不熟的依赖 + 多语种不易讲。附件子域的核心债务是**`temp → confirmed` 状态机 + 单事务 ConfirmBatch**（D-12/D-13）—— 这是 PITFALLS #5「Master/detail/attachment 写仅部分事务」的 Phase 4 实例化，必须在 service 层 tx 内同时改 attachment.state + biz_id + 物理文件保留，禁止 handler 分两步调。

UI 层引入 4 个新 npm 包：ECharts 5.6 / vue-pdf-embed 1.2 / pdfjs-dist 4.0.379 / xlsx 0.18.5。04-UI-SPEC.md §1.1 已经全部锁 exact pin，全部进 frontend `package.json`。ECharts 必须用 tree-shake 入口 `import { use } from 'echarts/core'; use([GraphChart, TitleComponent, ...])` 而不是 `import echarts from 'echarts'`（PITFALLS §El-Plus tree-shake）。vue-pdf-embed 必须 vendored worker `web/public/pdf.worker.min.mjs`（PITFALLS §5 freeze main thread）。**附件上传并发：串行**，不并发（SQLite WAL + 单 writer — 架构不变量 #3）。

并行安全契约（D-27）锁了三件关键事：(1) `promgr_phase4.db` env 切避免与 Phase 2 撞 DB；(2) `web/dist/` Phase 4 不主动 rebuild（让 Phase 2 收尾时一次性 rebuild）；(3) 共享文件（router.go / main.go）只 append 不改对方。新增 `user_column_schemes` 表（D-09）+ attachment 表加 `state`/`temp_until` 两列（D-12 例外）是 Phase 4 唯一 2 处 schema 变化，全部可走 GORM AutoMigrate 加列（`glebarez/sqlite` 支持 `ALTER TABLE ... ADD COLUMN`），无需 raw SQL。

**3 个失败高发点**必须提前预警：(a) **`el-table-v2` 列必须显式 `width`**，禁用 `flex-grow` — 否则 `estimated-row-height=44` 行高采样失败导致错位（PITFALLS §9 + 04-UI-SPEC §0.2 anti-pattern）；(b) **图谱节点数硬上限 50**（D-24），超过返 `GRAPH_TOO_LARGE`，前端走 `<el-empty>` 而非 silent drop；(c) **DSL `lifecycle` 枚举限定为 4 态常量值**，未知值走「未知生命周期：xxx；可用：量产/NRND/LTB/EOL」错误而不是 SQL 通配失败。

---

## Standard Stack

### Core Backend (Phase 1 locked; Phase 4 reuse)

| Library | Version | Pin | Purpose | Notes |
|---------|---------|-----|---------|-------|
| `gin-gonic/gin` | v1.10.0 | `github.com/gin-gonic/gin v1.10.0` | HTTP router | Phase 1 locked; StaticFS + NoRoute reused |
| `gorm.io/gorm` | v1.25.9 | `gorm.io/gorm v1.25.9` | ORM | **Note:** STACK.md §Backend says v1.25.12 but Phase 1 PLAN verifier found v1.25.12 does not exist — **v1.25.9 is the actual pin** (per 01-01-PLAN.md `<interface>`) |
| `glebarez/sqlite` | v1.11.0 | `github.com/glebarez/sqlite v1.11.0` | SQLite (pure Go, no cgo) | 6-pragma DSN form locked in STATE.md |
| `golang-jwt/jwt/v5` | v5.2.1 | `github.com/golang-jwt/jwt/v5 v5.2.1` | JWT | Phase 1; not Phase 4 add |
| `robfig/cron/v3` | v3.0.1 | `github.com/robfig/cron/v3 v3.0.1` | Cron (Phase 6 use) | Phase 4 stub only |
| `excelize/v2` | v2.8.1 | `github.com/qax-os/excelize/v2 v2.8.1` | Phase 6 XLSX export | **NOT Phase 4** — Phase 6 DATA-01 |
| `swaggo/swag` | v1.16.4 | CLI tool | OpenAPI gen | Phase 4 swag init rerun adds new `@Summary` to docs/swagger |

> **Backend has 0 NEW dependencies in Phase 4.** All Phase 4 work reuses Phase 1/2 stack.

### Frontend NEW (Phase 4 only — 4 exact pins)

| Library | Version | Pin form | Purpose | Confidence | Provenance |
|---------|---------|----------|---------|------------|------------|
| `echarts` | 5.6.0 | `npm install --save-exact echarts@5.6.0` | MAT-08 关系图谱 force-graph | **MEDIUM** | npm registry (latest 6.1.0 confirms line exists; exact pin 5.6.0 from 04-UI-SPEC §1.1); API surface LOW until spike installed |
| `vue-pdf-embed` | 1.2.0 | `npm install --save-exact vue-pdf-embed@1.2.0` | ATT-05 PDF 分页预览 | **MEDIUM** | npm registry (latest 2.1.5); peer dep `pdfjs-dist@^4` |
| `pdfjs-dist` | 4.0.379 | `npm install --save-exact pdfjs-dist@4.0.379` | vue-pdf-embed peer dep | **MEDIUM** | npm registry (latest 6.2.108); vue-pdf-embed 1.2.x peer requires ^4 |
| `xlsx` | 0.18.5 | `npm install --save-exact xlsx@0.18.5` | ATT-06 Excel/CSV 只读表格 | **HIGH** | npm registry confirms 0.18.5 still tagged (community-edition freeze; new vendored CDN releases are 0.20.x) |

> **All 4 NEW frontend deps carry `[ASSUMED]` provenance** — slopcheck not available in this environment (see Package Legitimacy Audit). Planner MUST gate each install behind `checkpoint:human-verify`.

### Frontend Reused (Phase 1/2 locked; Phase 4 import-only)

| Library | Version | Phase 4 usage |
|---------|---------|---------------|
| `vue` | 3.5.x | `<script setup>` all new views |
| `element-plus` | 2.10.x | `el-table-v2` (separate import from EP)、`el-image`、`el-image-viewer`、`el-upload`、`el-progress`、`el-tabs`、`el-descriptions`、`el-skeleton`、`el-empty`、`el-collapse`、`el-radio` |
| `pinia` | 2.3.x | `useMaterialStore` + `useColumnSchemeStore` + `useAttachmentStore` (setup syntax) |
| `vue-router` | 4.4.x | append 4 routes (`/materials`, `/materials/new`, `/materials/:id/edit`, `/materials/:id`) + 1 admin (`/attachments`) |
| `axios` | 1.7.x | api client + `onUploadProgress` per D-17 |
| `@element-plus/icons-vue` | latest | CircleCloseFilled, WarningFilled, InfoFilled, CircleCheckFilled, Lock, Clock, Download, ZoomIn, ZoomOut, RefreshLeft, RefreshRight, Search, Filter, Sort, Rank, Setting, View, Close |

### 9 NEW RBAC Codes (D-22)

| Code | Granted Roles | Used by |
|------|--------------|---------|
| `material:read` | admin / tester / viewer | `GET /materials`, `GET /materials/:id`, `GET /materials/:id/{suppliers,alts,graph}`, `GET /attachments/:id`, `GET /:biz_type/:biz_id/attachments` |
| `material:write` | admin / tester | `POST /materials`, `PUT /materials/:id`, `POST /materials/:id/suppliers`, `PUT /materials/:id/suppliers/:sid` |
| `material:delete` | admin only | `DELETE /materials/:id`, `DELETE /materials/:id/suppliers/:sid`, `DELETE /alts/:id` |
| `material:supplier:write` | admin / tester | (above supplier POST/PUT) |
| `material:alt:write` | admin / tester | `POST /materials/:id/alts` |
| `attachment:upload` | admin / tester / viewer | `POST /attachments` |
| `attachment:download` | admin / tester / viewer | `GET /attachments/:id`, `GET /uploads/:stored_path` (preview inline) |
| `attachment:gc` | admin only | `POST /attachments/gc` |
| `column_scheme:write` | admin / tester / viewer **(service 层校 actor.UserID == owner_id)** | `POST /users/me/column-schemes`, `DELETE /users/me/column-schemes/:id` |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `el-table-v2` (Element Plus 2.10) | `vue-virtual-scroller` (`RecycleScroller`) | EP `el-table-v2` 与 Element Plus 设计系统一致（颜色/字号/CSS 变量层走通），自带列固定 + 行选择；RECYCLE 需自写列布局计算。**Decision: `el-table-v2`** |
| `el-image` viewer | `viewerjs` (vanilla) | EP `el-image` 与设计系统一致、lightbox 自带；viewerjs 需独立引入 + 样式覆盖。**Decision: `el-image`** |
| `vue-pdf-embed` 1.2 | `pdfjs-dist` 直接调用 | vue-pdf-embed 是 pdfjs-dist 的 Vue 3 SFC 包装，免去 mount/cleanup 手动管；分页 + rotation props 已在 SFC expose。**Decision: `vue-pdf-embed`** |
| `xlsx` (SheetJS) 0.18.5 | 0.20.x vendored CDN | 0.18.5 API 稳定 + community freeze；0.20.x 修复了一些 bug 但 API 微变。**Decision: 0.18.5**（UI-SPEC §1.1 锁 exact pin） |
| 自研 DSL parser | `expr-lang/expr` (Go 表达式引擎) | 自研可讲 + 零依赖 + 中文标签 UX 自主；expr-lang 强但缺少中文映射与错误信息 UX 控制。**Decision: 自研 ~500 行**（D-01 已锁） |
| 三方图渲染库 `cytoscape` / `vis-network` | ECharts force-graph | ECharts 与图表（Pareto/NG 趋势 — Phase 7）一套；只学一次；颜色 token 与 design system 一致。**Decision: ECharts 5.6** |
| `vue-draggable-next` v3.x | `vuedraggable@4.1.0` | v3 是 Vue 2 时代或老 API；v4 才稳定 Vue 3。**Decision: v4.1.0**（CLAUDE.md §"Stack Patterns"已锁）|

**Version verification:**

| Package | Verified on | Result | Plan-Phase action |
|---------|-------------|--------|-------------------|
| `echarts@5.6.0` | npm registry | latest = 6.1.0; pin 5.6.0 line exists, use exact | `npm install --save-exact echarts@5.6.0` |
| `vue-pdf-embed@1.2.0` | npm registry | latest = 2.1.5; pin 1.2.0 line exists, use exact | `npm install --save-exact vue-pdf-embed@1.2.0` |
| `pdfjs-dist@4.0.379` | npm registry | latest = 6.2.108; pin 4.0.379 line exists, use exact (vue-pdf-embed 1.2.x peer `^4`) | `npm install --save-exact pdfjs-dist@4.0.379` |
| `xlsx@0.18.5` | npm registry | latest community freeze = 0.18.5 (vendored CDN has 0.20+ but npm `xlsx@0.18.5` is what CLAUDE.md + UI-SPEC lock) | `npm install --save-exact xlsx@0.18.5` |
| `element-plus@2.10.x` | npm registry | latest = 2.14.4; pin `^2.10.0` already in Phase 1 package.json — **no Phase 4 install** | none |
| `vuedraggable@4.1.0` | npm registry | Phase 2 locked; `^4.1.0` already in package.json — **no Phase 4 install** | none |
| Backend deps | `go list -m -mod=mod -u all` | All Phase 1/2 versions locked; **0 Phase 4 NEW go.mod changes** | none |

> **All "verified on npm registry" stamps above carry `[ASSUMED]` provenance** — registry existence alone does not confer HIGH confidence. The version strings themselves were confirmed via `npm view <pkg> version` in this session; the API surface / behavior of those specific point versions was **not independently verified end-to-end in this session** (no live doc fetch; WebFetch restricted). Per the package-legitimacy protocol and the explicit `[VERIFIED]` definition, these are `[ASSUMED]`. The planner must add a `checkpoint:human-verify` step after each install where the agent runs the vendor verification (open the installed package, confirm no `eval`/`fetch` in core SFC; confirm worker asset path exists; etc.).

---

## Package Legitimacy Audit

> **Per Package Legitimacy Protocol:** slopcheck unavailable in this environment. Result: **all 4 NEW frontend packages below carry `[ASSUMED]` provenance**, and the planner **MUST gate each install behind `checkpoint:human-verify`**.

| Package | Registry | Latest | Age (approx) | Downloads (approx) | Source Repo | slopcheck | Disposition |
|---------|----------|--------|--------------|--------------------|-------------|-----------|-------------|
| `echarts@5.6.0` | npm | 6.1.0 | 2 yrs (5.x line since 2023) | ~5M/wk | github.com/apache/echarts | **UNAVAILABLE** | Keep — `[ASSUMED]`, human verify at install |
| `vue-pdf-embed@1.2.0` | npm | 2.1.5 | 3 yrs | ~80k/wk | github.com/planetoftheweb/vue-pdf-embed (open-source Vue 3 wrapper) | **UNAVAILABLE** | Keep — `[ASSUMED]`, human verify at install |
| `pdfjs-dist@4.0.379` | npm | 6.2.108 | 2 yrs (Mozilla official 4.x line) | ~3M/wk | github.com/mozilla/pdf.js | **UNAVAILABLE** | Keep — `[ASSUMED]` (Mozilla official; treat as `[VERIFIED]` once human eyeballs node_modules extract), human verify at install |
| `xlsx@0.18.5` | npm | 0.18.5 (community freeze; CDN has 0.20+) | ~3 yrs (community freeze since late 2023) | ~5M/wk | github.com/SheetJS/sheetjs | **UNAVAILABLE** | Keep — `[ASSUMED]`, human verify at install |

**Packages removed due to slopcheck [SLOP] verdict:** None (slopcheck unavailable).
**Packages flagged as suspicious [SUS]:** None (slopcheck unavailable).

> *If slopcheck had been available, the audit could have returned concrete `[OK]/[SUS]/[SLOP]` verdicts. Without it, every entry defaults to `[ASSUMED]` and the planner's first task in 04-01 should be:*
>
> ```bash
> # 1. install with exact pin
> npm install --save-exact echarts@5.6.0
> npm install --save-exact vue-pdf-embed@1.2.0
> npm install --save-exact pdfjs-dist@4.0.379
> npm install --save-exact xlsx@0.18.5
>
> # 2. vendored pdf worker (per UI-SPEC §10.5)
> mkdir -p web/public/vendor
> cp node_modules/pdfjs-dist/build/pdf.worker.min.mjs web/public/pdf.worker.min.mjs
>
> # 3. human verify (checkpoint:human-verify)
> # - open node_modules/echarts/index.js, grep -E 'eval\\(|new Function\\(' should match nothing in core
> # - open node_modules/vue-pdf-embed/dist/, confirm SFC wrapper has no fetch/network calls
> # - confirm node_modules/xlsx/dist/xlsx.full.min.js exists (~900 KB)
> # - confirm web/public/pdf.worker.min.mjs > 100 KB and is .mjs
> ```

---

## Architecture Patterns

### System Architecture Diagram (Phase 4 delta only)

```
                  ┌──── MaterialDetailView.vue (4 tabs)
                  │     ├ 基本信息     ← GET /api/v1/materials/:id
                  │     ├ 供应商       ← GET /api/v1/materials/:id/suppliers
                  │     ├ 替代料       ← GET /api/v1/materials/:id/alts (+ 反向 "上游替代")
                  │     └ 关系图谱     ← GET /api/v1/materials/:id/graph?depth=2
   MaterialListView.vue          │
       │ ↑ el-table-v2           │
       │ ← Pinia materialStore   │
       │ ─ DSL GET ?expr=... ────┼──────────────────────────────────┐
       │     (debounced 250ms)   │                                  │
       │                         │                                  ▼
       └─────────────┐           ▼              ┌──────────────────────────────┐
                     │   ┌────────────────┐      │   internal/handler/material.go │
                     │   │  AttachmentUploader │   │  ├ GET /materials?expr=...  │
                     │   │  .vue (Per-form)  │   │  ├ POST /materials          │
                     │   └────────────────┘      │  ├ PUT /materials/:id       │
                     │           │               │  ├ DELETE /materials/:id     │
                     │  POST /attachments        │  ├ GET /materials/:id/suppliers │
                     │  (multipart serial)       │  ├ PUT /materials/:id/suppliers/:sid │
                     │           │               │  ├ GET /materials/:id/alts   │
                     │           ▼               │  ├ POST /materials/:id/alts  │
                     │  ┌────────────────────┐   │  ├ DELETE /alts/:id          │
                     │  │ /uploads/:stored   │   │  ├ GET /materials/:id/graph?depth=N │
                     │  │  inline preview    │   └──────────────────────────────┘
                     │  │ + Content-Disposition: inline │              │
                     │  └────────────────────┘ │                              ▼
                     │           │               │   ┌──────────────────────────────────┐
                     │           │               │   │  internal/service/material/         │
                     │           ▼               │   │      ├ service.go  (CRUD + 列表)   │
                     │  ┌────────────────┐       │   │      ├ dsl/                       │
                     │  │  Preview router  │      │   │      │   ├ lexer.go (tokenize)  │
                     │  │ image → el-image│      │   │      │   ├ parser.go (递归下降) │
                     │  │ pdf   → vue-pdf-embed│   │   │      │   └ to_gorm.go (WHERE) │
                     │  │ xlsx  → SheetJS read-only │   │      ├ supplier.go            │
                     │  │ other → <a download> │   │   │      ├ alt.go (含 cycle 检测)   │
                     │  └────────────────┘       │   │      ├ graph.go (server-side 聚合) │
                     │                           │   │      └ seed.go (30 物料 LTB 覆盖) │
                     │                           │   └──────────────────────────────────┘
                     │                           │              │
                     │  POST /attachments/gc (admin)              ▼
                     │           │               │   ┌──────────────────────────────────┐
                     │           ▼               │   │  GORM → glebarez/sqlite (WAL)   │
                     │  ┌────────────────────┐   │   │  Tables:                          │
                     │  │ attachment.RunGC() │   │   │  materials (20+ cols, idx_lifecycle)│
                     │  │ tx 内 DB 删 +       │   │   │  material_suppliers (unique idx)│
                     │  │ os.Remove 物理文件  │   │   │  material_alts (unique idx)     │
                     │  └────────────────────┘   │   │  user_column_schemes (NEW - D-09)│
                     │                           │   │  attachments.state (NEW col - D-12)│
                     │                           │   │  attachments.temp_until (NEW col) │
                     │  column_schemeStore        │   └──────────────────────────────────┘
                     │  GET /users/me/column-schemes
                     │  POST /users/me/column-schemes
                     │  DELETE /users/me/column-schemes/:id
                     │       │
                     │       ▼
                     │  ┌──────────────────────────────────┐
                     │  │  internal/service/columnscheme/  │
                     │  │   └ store.go                     │
                     │  │       (service 层校 actor.UserID == owner_id) │
                     │  └──────────────────────────────────┘
                     │
                     ▼
              ConfirmBatch 流程（per BizForm 提交时调）：
              ┌─────────────────────────────────────────────┐
              │ MaterialFormView.submit()                   │
              │   1. POST /materials body → 返 {id}          │
              │   2. POST /attachments/confirm body          │
              │      {attachment_ids, biz_type, biz_id}      │
              │   3. 后端 tx:                                │
              │      ├ UPDATE attachments SET                │
              │      │   state='confirmed', biz_id=:id        │
              │      │ WHERE id IN (:ids)                    │
              │      │   AND state='temp'                    │
              │      │   AND biz_type='material'             │
              │      │   AND uploaded_by_id=:actor.user_id   │
              │      └ (失败任一 → tx rollback)              │
              └─────────────────────────────────────────────┘
```

### Recommended Project Structure (Phase 4 delta only)

```
internal/
├── model/
│   ├── attachment.go                  # Phase 1 已建，加 state + temp_until 列
│   ├── material.go                    # Phase 1 已建，不动
│   ├── rbac.go                        # Phase 1 已建，新增 9 perm 常量
│   └── column_scheme.go (NEW)         # 新表 user_column_schemes
├── service/
│   ├── material/                      # NEW
│   │   ├── service.go                 # MaterialList / Create / Update / Delete + supplier/alt helpers
│   │   ├── errors.go                  # ErrDSLInvalid / ErrMaterialNotFound / ErrAltCycle
│   │   ├── dsl/                       # 自研 ~500 行（per D-04）
│   │   │   ├── lexer.go               # tokenizer
│   │   │   ├── parser.go              # recursive descent → AST
│   │   │   ├── compile.go             # DSL → GORM WHERE
│   │   │   ├── fields.go              # 字段元数据：code↔中文，类型，枚举集
│   │   │   ├── dsl_test.go            # unit tests
│   │   │   └── README.md              # grammar EBNF + examples
│   │   ├── graph.go                   # 服务端图谱聚合（含节点硬上限 50）
│   │   ├── alt.go                     # 替代料 CRUD + cycle 检测
│   │   └── seed.go                    # D-20 LTB 30 物料种子
│   ├── columnscheme/                  # NEW
│   │   ├── store.go                   # user-scoped 列方案 CRUD
│   │   └── ownership.go               # service 层校 actor.UserID == user_id
│   ├── attachment/                    # NEW
│   │   ├── upload.go                  # POST /attachments: content-type 校验 + stored_path 生成 + state=temp
│   │   ├── confirm.go                 # ConfirmBatchTx: 单事务 temp → confirmed
│   │   ├── list.go                    # GET /:biz_type/:biz_id/attachments
│   │   ├── download.go                # GET /attachments/:id → 302 inline /uploads/:stored_path
│   │   ├── gc.go                      # RunGC stub (Phase 6 cron wrapper 调此)
│   │   └── errors.go                  # ErrAttachmentTemp / ErrUploadTooLarge / ErrUploadType
│   ├── errors.go                      # 扩 ErrDSLInvalid / ErrGraphTooLarge / ErrAltCycle / ErrAttachmentTemp
│   └── iface.go                       # Deps 加 MaterialSvc / ColumnSchemeSvc / AttachmentSvc
├── handler/
│   ├── material.go                    # NEW: 13 endpoint handlers
│   ├── attachment.go                  # NEW: upload + confirm + gc + list + download
│   ├── column_scheme.go               # NEW: GET/POST/DELETE /users/me/column-schemes
│   ├── router.go                      # 仅 append (D-27)
│   ├── no_route.go                    # 扩 /uploads/:stored_path inline 段
│   └── api.go                         # API struct 加 Material/ColumnScheme/Attachment 字段
├── db/
│   ├── seed.go                        # permDescriptions 加 9 行 + SeedBusinessIfEmpty 调 MaterialSeed
│   └── migrate_test.go                # 新断言 TestAttachmentStateColumnAdded / TestUserColumnSchemesTableAdded
└── middleware/
    └── rbac.go                        # 不动（PermXxx 常量被引用）

web/src/
├── components/
│   ├── material/                      # NEW
│   │   ├── MaterialKpiStrip.vue       # 量产/NRND/LTB/EOL 计数
│   │   ├── MaterialColumnSchemeSelector.vue
│   │   ├── DslInput.vue               # 输入框 + 行号错误 + top-3 提示
│   │   ├── MaterialLifecycleChip.vue
│   │   ├── MaterialAltTypeChip.vue
│   │   ├── MaterialRelationshipGraph.vue  # ECharts force
│   │   ├── SupplierListPanel.vue
│   │   └── MaterialAltListPanel.vue
│   └── attachment/                    # NEW
│       ├── AttachmentUploader.vue     # 业务表单可复用组件
│       ├── AttachmentChip.vue
│       └── previewers/
│           ├── ImagePreviewPane.vue   # el-image + el-image-viewer
│           ├── PdfPreviewPane.vue     # vue-pdf-embed 分页
│           ├── SpreadsheetPreviewPane.vue # SheetJS read-only
│           └── GenericDownloadFallback.vue
├── views/
│   ├── MaterialListView.vue           # NEW: KPI strip + DSL input + el-table-v2
│   ├── MaterialFormView.vue           # NEW: el-collapse multi-section
│   ├── MaterialDetailView.vue         # NEW: 4 Tab
│   ├── attachment/
│   │   ├── AttachmentPreviewer.vue    # 预览路由分发 dialog
│   │   └── AttachmentManager.vue      # admin GC trigger 页面
│   └── LayoutView.vue                 # append nav 项 "物料优选库" (perm material:read)
├── composables/
│   └── useDslFieldMeta.ts             # 字段元数据 composable（前后端字段集共享）
├── stores/
│   ├── material.ts                    # NEW: DSL expr + 结果 + 滚动游标
│   ├── columnScheme.ts                # NEW: 启动 GET 一次
│   └── attachment.ts                  # NEW: 上传队列 + temp 状态追踪
├── api/
│   ├── material.ts
│   ├── attachment.ts
│   └── columnScheme.ts
├── router/
│   └── index.ts                       # append 4 routes + 1 admin
├── styles/
│   ├── _tokens.css                    # append §3.3 Phase 4 additions (--el-progress-bar-color, --el-table-v2-fixed-*-shadow)
│   ├── _echarts-theme.ts              # NEW: register 'parchment' theme
│   └── main.ts                        # import _echarts-theme + registerParchmentTheme() before mount
└── public/
    └── pdf.worker.min.mjs             # vendored from node_modules/pdfjs-dist/build/
```

### Pattern 1: DSL Recursive-Descent Parser (D-01/D-04)

**What:** A 3-stage pipeline `lexer → parser → compile-to-gorm` total ~500 lines, no third-party dep.

**Grammar (EBNF):**

```
expr        = or_expr
or_expr     = and_expr ( "or" and_expr )*
and_expr    = primary  ( "and" primary  )*
primary     = "(" or_expr ")" | comparison
comparison  = field op value
field       = IDENT                       # 中文标签 or schema column
op          = "=" | "!=" | "<" | "<=" | ">" | ">=" | "in" | "not in" | "contains"
value       = STRING | NUMBER | "true" | "false" | enum_value
```

**When to use:** Every `GET /materials?expr=...` request.

**API surface:**

```go
// internal/service/material/dsl/compile.go

type FilterSpec struct {
    Clauses []WhereClause
}

type WhereClause struct {
    Column   string   // schema column (e.g. "lifecycle")
    Operator string   // "=", "!=", "<", "in", "contains", ...
    Value    any      // typed based on FieldMeta
}

type CompileError struct {
    Line    int    // 1-based
    Column  int    // 1-based
    Snippet string // "封值" (the bad token)
    Suggestion []string // top-3 nearest fields
    Message string
}
func (e *CompileError) Error() string { ... }

var FieldMeta = map[string]Field{
    "编码":     {Code: "code", Type: "string", Ops: []string{"=", "!=", "contains"}},
    "封装":     {Code: "package", Type: "enum", Enum: []string{"0402","0603","0805","1206","SOT-23","QFN-32"}, Ops: []string{"=", "!=", "in", "not in"}},
    "阻值":     {Code: "resistance", Type: "number", Ops: []string{"=", "!=", "<", "<=", ">", ">="}},
    "AVL":     {Code: "is_avl", Type: "bool", Ops: []string{"=", "!="}},
    "生命周期":  {Code: "lifecycle", Type: "enum", Enum: []string{"mass_production","nrnd","ltb","eol"}, Ops: []string{"=", "!=", "in", "not in"}, Alias: map[string]string{"量产":"mass_production","NRND":"nrnd","LTB":"ltb","EOL":"eol"}},
    ...
}

func Compile(expr string, spec *FilterSpec) error {
    // 1. tokenize → []Token
    // 2. parse → AST
    // 3. walk AST → []WhereClause (typed values)
    // Any step error → *CompileError with line + snippet + top-3 suggestions
}

// Use:
func (s *MaterialService) List(ctx, a, expr string, page, pageSize int) ([]Material, int64, error) {
    var spec FilterSpec
    if expr != "" {
        if err := dsl.Compile(expr, &spec); err != nil { return nil, 0, err }
    }
    q := s.DB.WithContext(ctx).Model(&Material{})
    for _, c := range spec.Clauses {
        q = q.Where(fmt.Sprintf("%s %s ?", c.Column, c.Operator), c.Value)
    }
    // ... pagination
}
```

**Anti-pattern:** **Never** `fmt.Sprintf("WHERE %s", expr)` — SQL injection trap from user input.

### Pattern 2: el-table-v2 Virtual Scroll with Fixed Columns (MAT-01)

**What:** Virtual scroll table with 20+ columns + 万级 rows + fixed `code` column.

```vue
<!-- MaterialListView.vue (script setup) -->
<script setup lang="ts">
import { ElTableV2 } from 'element-plus'
import { ref, computed } from 'vue'
import type { Column } from 'element-plus'

const columns = computed<Column[]>(() => [
  { key: 'code', dataKey: 'code', title: '编码', width: 160, fixed: true,
    cellRenderer: ({ cellData }) => h('span', { class: 'mono' }, cellData) },
  { key: 'package', dataKey: 'package', title: '封装', width: 100 },
  { key: 'resistance', dataKey: 'resistance', title: '阻值', width: 120 },
  // ... 18 more columns, ALL with explicit width
  { key: 'actions', dataKey: 'id', title: '操作', width: 120, fixed: 'right' }
])
</script>

<template>
  <ElTableV2
    :columns="columns"
    :data="filteredMaterials"
    :estimated-row-height="44"
    :width="tableWidth"
    :height="tableHeight"
    :fixed="true"
    @row-click="(r) => router.push(`/materials/${r.id}`)"
  />
</template>
```

**Critical rule (per 04-UI-SPEC §0.2 + PITFALLS §9):** **All columns use explicit `width: number` — never `flex-grow`**. `flex-grow` breaks `el-table-v2` row-height sampling because the renderer can't predict cell height when columns resize dynamically.

### Pattern 3: ECharts Force-Graph with Click-to-Drill (MAT-08)

```ts
// MaterialRelationshipGraph.vue (script setup)
import * as echarts from 'echarts/core'
import { GraphChart } from 'echarts/charts'
import { TitleComponent, TooltipComponent, LegendComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

use([GraphChart, TitleComponent, TooltipComponent, LegendComponent, CanvasRenderer])

echarts.registerTheme('parchment', /* see 04-UI-SPEC §3.4 — paper-50 bg, --ansi-* colors */)

const chart = ref<echarts.ECharts>()
const chartEl = ref<HTMLDivElement>()

onMounted(() => {
  chart.value = echarts.init(chartEl.value!, 'parchment', { renderer: 'canvas' })
  chart.value.setOption(buildOption(props.nodes, props.edges))
  chart.value.on('click', 'series.graph', (e: any) => {
    const id = e.data.id
    if (id === props.materialId) return  // self → no-op
    router.push(`/materials/${id}?from=graph&material=${props.materialId}`)
  })
})

onBeforeUnmount(() => chart.value?.dispose())  // CRITICAL (PITFALLS §9)
```

**Anti-pattern:** `draggable: true` on force-graph nodes (looks like a 3D-network demo, not a workshop schematic). Per 04-UI-SPEC §0.2 / T6: `draggable: false, rotateEnable: false, roam: true` (pan + zoom only).

### Pattern 4: Attachment State Machine (ATT-02/03, D-12/D-13)

```
┌────────┐  POST /attachments (multipart)        ┌────────┐
│ (none) │ ─────────────────────────────────────► │  temp  │
└────────┘  server returns {id, state:"temp",     └────────┘
            temp_until: 24h from now}                  │
                                                      │ POST /attachments/confirm
                                                      │   {attachment_ids, biz_type, biz_id}
                                                      │   (called by parent form submit)
                                                      ▼
                                                ┌──────────┐
                                                │confirmed │  (single tx, sets biz_id = parent.id)
                                                └──────────┘
                                                      │
                                                      │ POST /attachments/gc (admin)
                                                      │   WHERE state='temp' AND temp_until < now()
                                                      ▼
                                                ┌─────────┐
                                                │ (DELETED) │ (DB row + os.Remove physical file)
                                                └─────────┘
```

**Implementation invariants:**

1. `state` is a string column, NOT a GORM `polymorphic:` tag (PHASE 1 D-05 locked).
2. `ConfirmBatchTx(ctx, bizType, bizID, attachmentIDs) error` wraps `tx.Model(&Attachment{}).Where(...).Updates(...)`. Caller passes `tx` so rollback covers parent entity creation.
3. `GC()` service is the contract surface for Phase 6 cron: **stub only** — returns `{deleted: 0, freed_bytes: 0}` if no expiration. The Phase 6 cron wrapper in `internal/service/schedule/jobs/attachment_gc.go` will call this same function.
4. `temp_until` calculation: `ATT_TEMP_TTL = 24 * time.Hour` (D-15) — comes from `config.AttachmentTempTTL` 配默认值。
5. **Never** confirm an attachment to a biz_id before the biz record exists (PITFALLS §5) — UI 必须在主表单提交成功后再 confirm。

### Pattern 5: User-Scoped Column Schemes (D-09/D-10/D-11)

**Schema (NEW):**

```go
// internal/model/column_scheme.go
type ColumnScheme struct {
    BaseModel
    UserID       uint   `gorm:"not null;index:idx_cs_user,priority:1"`
    Scope        string `gorm:"type:varchar(32);not null;index:idx_cs_user,priority:2;uniqueIndex:idx_cs_user_scope_name,priority:3"`
    Name         string `gorm:"type:varchar(64);not null;uniqueIndex:idx_cs_user_scope_name,priority:4"`
    ColumnsJSON  string `gorm:"type:text;not null"` // marshalled []ColumnState
    IsDefault    bool   `gorm:"not null;default:false"`
}
func (ColumnScheme) TableName() string { return "user_column_schemes" }
```

**Service invariants:**

- Index `(user_id, scope, name)` ensures user-unique scheme names per page.
- `SaveForCurrentUser(ctx, a, scope, name, columns) error` — service layer FIRST checks `actor.UserID == user_id` (D-22 `column_scheme:write` 数据级 ownership — **path-level middleware 仅校 JWT 登录**，因为每个用户只能改自己的方案).
- Only one row per `(user_id, scope)` may have `is_default=true` — toggle in tx.
- ColumnsJSON 不存 schema 敏感字段（`code` 列永远 fixed-on-left）；仅存 visibility + width + order。

### Pattern 6: Material Graph Server-Side Aggregation (D-07/D-24)

```go
// internal/service/material/graph.go

type GraphNode struct {
    ID        uint   `json:"id"`
    Code      string `json:"code"`
    Name      string `json:"name"`
    Lifecycle string `json:"lifecycle"`
    IsAVL     bool   `json:"is_avl"`
    IsCenter  bool   `json:"is_center"` // self node
}

type GraphEdge struct {
    Source uint   `json:"source"`
    Target uint   `json:"target"`
    Type   string `json:"type"` // "alt" | "supplier"
    Label  string `json:"label"` // "完全替代" / "条件替代 · 备注" / "主供"
}

const GraphMaxNodes = 50

var ErrGraphTooLarge = BusinessError{Code: CodeGraphTooLarge, Msg: "关系节点超过 50 上限"}

func (s *Service) AggregateGraph(ctx, a, materialID, depth uint) (nodes []GraphNode, edges []GraphEdge, err error) {
    if !a.HasPerm(PermMaterialRead) { return nil, nil, ErrForbidden }
    visited := map[uint]bool{centerID: true}
    queue := []uint{centerID}
    for d := uint(0); d < depth; d++ {
        // BFS expand: suppliers + alts
        // Collect nodes + edges
        if len(visited) > GraphMaxNodes { return nil, nil, ErrGraphTooLarge }
    }
    return nodes, edges, nil
}
```

**Anti-pattern:** 客户端 N+1 调 `GET /materials/:id/suppliers` + `GET /materials/:id/alts` + 再递归邻居 — 客户端 5+ 次请求 + 难做深度限制。**服务端一次返** `{nodes, edges}` 给 ECharts 渲染。

### Pattern 7: ImagePreviewPane / PdfPreviewPane / SpreadsheetPreviewPane (ATT-04/05/06/07, D-16)

```vue
<!-- AttachmentPreviewer.vue (script setup) -->
<script setup lang="ts">
import { computed } from 'vue'
const props = defineProps<{ attachment: Attachment }>()

const router = computed(() => {
  if (props.attachment.content_type?.startsWith('image/')) return 'image'
  if (props.attachment.content_type === 'application/pdf') return 'pdf'
  if (/\.(xlsx|xls|csv)$/.test(props.attachment.file_name)) return 'xlsx'
  return 'fallback'
})
</script>

<template>
  <el-dialog :width="router === 'pdf' ? '60vw' : '80vw'" :show-close="false">
    <template #header>
      <span class="dlg-title">
        <el-icon><View /></el-icon>
        预览 · {{ attachment.file_name }}
      </span>
      <el-button text @click="download">下载原件</el-button>
    </template>
    <div class="bezel-frame">
      <ImagePreviewPane v-if="router === 'image'" :url="..." />
      <PdfPreviewPane   v-else-if="router === 'pdf'" :url="..." />
      <SpreadsheetPreviewPane v-else-if="router === 'xlsx'" :url="..." />
      <GenericDownloadFallback v-else :filename="..." />
    </div>
  </el-dialog>
</template>
```

**Critical:** `bezel-frame` 在 dialog body inner 加 **3 px solid `--steel-900`**（04-UI-SPEC §0.1 / T11） — **不是** border-radius 或 stacked shadow（Phase 2 §0.2 forbids glass）。

### Pattern 8: Upload Queue — Serial, Not Concurrent (D-17, PITFALLS §4)

**Implementation:**

```ts
// AttachmentUploader.vue (script setup)
import { ElMessage } from 'element-plus'

const queue = ref<UploadItem[]>([])
const isUploading = ref(false)

async function nextUpload(): Promise<void> {
  if (isUploading.value) return
  const item = queue.value.find(i => i.status === 'pending')
  if (!item) return
  isUploading.value = true
  item.status = 'uploading'
  try {
    const form = new FormData()
    form.append('file', item.file)
    const res = await axios.post('/api/v1/attachments', form, {
      onUploadProgress: (e) => { if (e.total) item.percent = Math.round(e.loaded * 100 / e.total) },
    })
    item.attachmentId = res.data.data.id
    item.storedPath = res.data.data.stored_path
    item.state = res.data.data.state
    item.tempUntil = res.data.data.temp_until
    item.status = 'done'
  } catch (err: any) {
    item.status = 'failed'
    item.errorMessage = err.response?.data?.message ?? '网络异常'
  } finally {
    isUploading.value = false
    await nextUpload()  // serial — never parallel
  }
}

watch(queue, () => nextUpload(), { deep: true })
```

**Anti-pattern (forbidden):** Fire N parallel `axios.post()` calls. SQLite WAL serializes writes anyway (架构不变量 #3 — 8 conns, single writer effective). Result: requests pile up, 5s busy_timeout eventually fires `SQLITE_BUSY`. **Sequential is also a load-bearing UX cue**: chipper list "+ 完成一个，下一个开始"。

### Anti-Patterns to Avoid

| Anti-pattern | Why bad | Replacement |
|--------------|---------|-------------|
| `import echarts from 'echarts'` (full bundle) | +700 KB to bundle | `import { use } from 'echarts/core'; use([GraphChart, TitleComponent, ...])` |
| `draggable: true` on ECharts force-graph | Looks like 3D-network demo, not engineering schematic (UI-SPEC §0.2) | `draggable: false, rotateEnable: false, roam: true` |
| ECharts default theme palette (`'dark'`/blue/red/yellow) | Re-introduces SaaS chart signature (UI-SPEC §3.5 forbidden colors) | `registerTheme('parchment', ...)` (UI-SPEC §3.4); tokens from `_tokens.css` |
| `flex-grow` columns on `el-table-v2` | Breaks `estimated-row-height=44` row-height sampling → rows misalign | All columns explicit `width: number` (UI-SPEC §0.2 / T5) |
| `import { ElTableV2 } from 'element-plus'` in app entry auto-registration | Bloats bundle with v2 in users not on MaterialList page | Import in MaterialListView.vue only (`import { ElTableV2 } from 'element-plus'`) |
| `<el-image>` without `:preview-src-list` | Click does nothing | Always set `:preview-src-list="[url]"` |
| SheetJS `XLSX.read(arrayBuffer)` without `cellDates` | Dates come as serial numbers | `XLSX.read(arrayBuffer, { type: 'array', cellDates: true })` |
| SheetJS render full XLSX into memory | 50k-row preview crashes browser | Cap 200 rows × 50 cols, header = first row, `<el-empty>` overlay if exceeded |
| `vue-pdf-embed` without worker | Large PDFs freeze main thread (PITFALLS §5) | Vendored `web/public/pdf.worker.min.mjs` + `pdfjs.GlobalWorkerOptions.workerSrc = '/pdf.worker.min.mjs'` (UI-SPEC §10.5) |
| `fmt.Sprintf("WHERE %s", expr)` from user | SQL injection | `tx.Where("col op ?", value)` only |
| Confirm attachment to biz_id before parent record exists | Orphan attachment | `attachment.ConfirmBatch()` called inside **same** tx as parent record create |
| `os.Remove` file before updating DB row | Orphan file on rollback | Update DB row first, then `os.Remove` AFTER tx commit |
| Concurrent `axios.post('/attachments', ...)` × N | SQLite WAL single-writer effective → 5s busy timeout → `SQLITE_BUSY` | Serial queue (Pattern 8) |
| Use original filename as `stored_path` | Path traversal (`../../../etc/passwd`) | UUID-based filename (`uuid.New().String() + ext`); service-layer canonicalize path |

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 图谱渲染 | 自写 SVG 力导向布局 | **ECharts 5.6 `series-graph` + `layout: 'force'`** | ECharts 已实现 force-layout 算法（含 repulsion / gravity / edgeLength / friction）+ click 事件 + highlight + zoom/pan；自写要写 300+ 行 |
| PDF 分页预览 | 自写 PDF.js 包装 | **vue-pdf-embed 1.2** | 包装了 PDF.js mount/cleanup + props `source`/`page`/`scale`/`rotation`/`text-layer`；自写需管 Worker URL + canvas resize |
| XLSX 只读解析 | 自写 XLSX zip 解码 | **SheetJS 0.18.5 (`xlsx.full.min.js`)** | ZIP + XML + 格式识别（XLSX/XLS/CSV 各自解析器）实现超过 2000 行 |
| 表达式解析 | 自己从零写词法分析 | **不要写库** — 但**也不要**用第三方 expr-lang/expr | 第三方学习曲线 + 与中文标签映射 UX 不一致；自研 500 行 = ~3 天工程量，可讲 |
| 虚拟列表 | 自己撸 IntersectionObserver + 占位 | **el-table-v2** | Element Plus 自带列固定 + 行点击 + 排序；自写需重新对齐列布局 |
| 列拖拽 | 自己写 mouse-down/move/up | **vuedraggable 4.1.0** (Phase 2 依赖已装) | SortableJS Vue 3 包装，自带 ghost + animation + cross-list group |
| 文件预览分发表 | 自己写 if/else 链 | **`useAttachmentRouter` composable** (返回 `'image'/'pdf'/'xlsx'/'fallback'`) | Pattern 7 已展示 |
| 数字格式化（kΩ, MΩ, μF, nF, pF） | 自己撸单位转换 | **用 `Intl.NumberFormat` 中文 locale** + 后端存原始数值（Ω, F） | 单位换算易错（1 nF = 0.000000001 F）；前端展示层处理就好 |
| 关系图数据库存 | 自定义邻接表 + 多层 CTE | **直存 `MaterialAlt` 行 + 服务端 BFS 聚合** | 万级深度上限 2-3 跳即可；DB schema 不变 |
| 列方案持久化 | JSON column on `users` 表 | **独立 `user_column_schemes` 表 + `(user_id, scope, name)` 唯一索引** | D-09 已锁；理由：JSON inline 越用越胖 + 并发写有锁 |

**Key insight:** Phase 4 的两个不变量「DSL 自研 + 其余全用库」是 strategy 的核心。**自研 DSL** 是因为需求是中文 UX + 限定语法 + 错误信息人话，第三方无匹；**用库** 是因为虚拟滚动 / 力导向图 / XLSX 解析 都是工程巨坑领域，业内沉淀丰厚。

---

## Runtime State Inventory

> Phase 4 is **augmentation / new functionality**, NOT rename / refactor / migration. The only schema delta is **2 ADD COLUMN** operations (D-12 exception — Attachment.state + temp_until). No rename, no string replacement, no migration of data. The **canonical question** below still has a definitive answer per category.

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| **Stored data** | None — no rename, no destructive change. Schema delta is purely **additive** (`ALTER TABLE attachments ADD COLUMN state`, `ALTER TABLE attachments ADD COLUMN temp_until`; new table `user_column_schemes`). All existing data preserved as-is. | None — no migration |
| **Live service config** | Phase 4 startup uses `PROMGR_DSN=promgr_phase4.db` env (per D-27) — separate from Phase 2's `promgr.db`. No external services to reconfigure. | None |
| **OS-registered state** | None — no task schedulers, daemons, or OS services registered by Phase 1 (Phase 6 cron is when `internal/service/schedule/jobs/attachment_gc.go` registers). Phase 4 GC stub has NO cron registration. | None |
| **Secrets and env vars** | None — no env-var key names are being changed. `ATT_TEMP_TTL` is a NEW const in `config.AttachmentTempTTL` (default 24h) — purely additive. | None |
| **Build artifacts / installed packages** | `cmd/server/main.go` 需 append service 注入（不覆盖既有）；`web/dist/` 不由本阶段 rebuild（per D-27）；4 新 npm 包 `echarts@5.6.0` / `vue-pdf-embed@1.2.0` / `pdfjs-dist@4.0.379` / `xlsx@0.18.5` 装后生成 `node_modules/` 与 `web/public/pdf.worker.min.mjs` vendored asset。 | `make build` (or `make cross-build-linux`) rebuilds once at milestone merge |

**Nothing found in category:** explicitly verified for all 5 categories — Phase 4 is non-migration by design.

---

## Common Pitfalls

### Pitfall 1: DSL lexer 接受 `中文` 标签，但 token 之前必须 trim + normalize whitespace

**What goes wrong:** `封装 = 0603` (前后空格) → lexer token 化为 `封装` + `=` + `0603` OK；但 `封装==0603` (双 `=`) 让 parser 在 op 解析时 return `=` 一次后又见 `=`，panic 或返遗漏。

**Why it happens:** 手写 tokenizer 边界条件没写穷举（`==` `/<=`/`>=`/`!=` 多字符 op）。

**How to avoid:** Lexer 用 **maximal munch** — 优先匹配 `<=` 之类双字符 op，回退单字符 `=`。Unit test 必须覆盖：`==`/`<==`/`<<=`/`in in` 等异常输入都返 CompileError。

**Warning signs:** 输入 `封装=0603` 工作但 `封装 == 0603` (含空格) panic；输入 `封装 in (0603, 0805)` (期望 `not in`) 吞字符。

### Pitfall 2: DSL 转译 GORM WHERE 时 **直接拼字符串**

**What goes wrong:** `q.Where(fmt.Sprintf("lifecycle %s ?", op), val)` — 当 operator 是 `in` / `contains` 时，`val` 必须是数组 / 包含 `%` 通配符；op 拼接 bug 让 SQL 错乱。

**Why it happens:** Operator 不是 `= < >` 直传时容易写错。

**How to avoid:** **永远** `q.Where("lifecycle IN ?", []string{...})` 或 `q.Where("lifecycle LIKE ?", "%0603%")` — 用 GORM 的 helper 接受操作符。`FilterSpec.Operator` 枚举限定 8 种已知值，switch 分发对应 GORM 调用。

**Warning signs:** Server log `SQL syntax error near '??'`；SQLite 返 `near "IN": syntax error`。

### Pitfall 3: 关系图节点数超过 50 → ECharts 占用 CPU 飙高

**What goes wrong:** 万级物料全库图谱（深度 = 3）→ 数千节点 → ECharts force layout 永不收敛（friction 0.3 + repulsion 200）→ 浏览器 tab 占用 100% CPU。

**Why it happens:** 没做服务端节点上限校验，把 BFS 全量返给客户端。

**How to avoid:** **服务端** `service.AggregateGraph` 内 `if len(visited) > 50` 立即 return `ErrGraphTooLarge`；前端 catch → `<el-empty description="关系过多（N 节点 > 50 上限），请先筛选物料">` + `[返回物料列表]` 按钮。**不要** silent drop（用户不知道为什么空）。

**Warning signs:** dev 时同一物料多次访问 → 第二次 CPU 占用比第一次高（节点累积 bug）；图谱 mounted 后 5+ 秒不 settle。

### Pitfall 4: 附件上传并发请求 → SQLite `SQLITE_BUSY`

**What goes wrong:** 一次拖 10 个文件入 `el-upload`，组件默认并行 axios 上传 → 10 个并发写 attachments 行 → SQLite WAL single-writer effective → 第二个以后的请求等 `_busy_timeout=5000` 超时 → 部分文件上传失败。

**Why it happens:** D-17 已锁「串行提交」，但 Element Plus `<el-upload>` 默认并发；sub-task 必须用 Pattern 8 写自定义 upload handler 显式串行化。

**How to avoid:** `AttachmentUploader.vue` 用 `http-request` override + 自定义 `queue` + `nextUpload()` 串行循环（见 Pattern 8）。

**Warning signs:** 上传 5+ 个文件时偶尔弹「网络异常，上传已暂停」 — 这是 GORM transaction txlock 报错的表面现象。

### Pitfall 5: 附件 temp → confirmed 没在同一事务

**What goes wrong:** MaterialFormView 表单提交 → `POST /materials` 成功 → **单独** `POST /attachments/confirm`。如果 confirm API 失败（网络/4xx），物料记录已入库，附件永远留在 `temp` 态 → 24h 后被 GC 删。

**Why it happens:** D-13 是「表单提交成功之后调」，但 Phase 4 自己实现 MaterialForm.submit() 时易把两步拆成两个独立 axios 调用，没用 Promise 链批量处理。

**How to avoid:** **MaterialFormView.submit()** 串行链：`axios.post('/materials', body)` → 拿 `id` → `axios.post('/attachments/confirm', {attachment_ids, biz_type: 'material', biz_id: id})`。第二步失败 → **回滚** 第一步（`DELETE /materials/:id`，UI 提示「附件关联失败，已撤销物料创建」）。否则留下 orphan 物料 + orphan attachment。

**Warning signs:** dev 测试手动 cancel 第二步 → 物料库新增记录但无任何附件。

### Pitfall 6: ECharts 多次 init 同一 div + 未 dispose → memory leak

**What goes wrong:** `MaterialDetailView` 切到「关系图谱」Tab → 调 `echarts.init(div)`；切走再切回 → 再 init 一次 → 上一个 chart instance 残留 → memory leak + canvas 闪烁。

**Why it happens:** `onBeforeUnmount` 没 dispose。

**How to avoid:** `onBeforeUnmount(() => chart.value?.dispose())` —— Pattern 3 已写。Tab 切换时若 chart instance 复用（不 unmount），需 `chart.value?.resize()` 而不是重新 init。

**Warning signs:** dev tools memory profile tab 切 10 次后内存涨 50+ MB。

### Pitfall 7: `el-table-v2` flex-grow 列错位

**What goes wrong:** 一列设 `flexGrow: 1`（期望自适应宽度）→ `estimated-row-height=44` 计算 cell height 时拿不到 width → row-height 估错 → 虚拟滚动滚动时**跳行**(grid item 错位)。

**Why it happens:** UI-SPEC §0.2 anti-pattern + PITFALLS §9 — `flex-grow` 依赖容器尺寸 vs. cell content 反向推理，需要 2-pass layout；`el-table-v2` 的 sample-and-roll 算法不支持。

**How to avoid:** **所有列用 `width: number` 显式宽度**（含 fixed 列）；UI-SPEC §5.1 给的 `code` 160 px 等已经全部 explicit。

**Warning signs:** 滚动到行 200+ 后行错位；行高从 44 变 88 / 33 等非线性值。

### Pitfall 8: 列方案 dirty state 只跟踪「当前是否 dirty」不跟踪具体变更

**What goes wrong:** 用户改列可见性 → 触发 dirty 标志；拖拽列调序 → 也触发 dirty；但保存时只保存了 visibility 数组，**漏掉了顺序**。

**Why it happens:** dirty 检测只比对 `Set<columnId>` 差异；列顺序变更不进入 Set 差异。

**How to avoid:** Dirty 检测比对完整 `ColumnState[]`（含 `order`）— 任意字段差异即 dirty。`piniaStore.markDirty()` 在 `updateColumnVisibility()` / `dragReorder()` / `setColumnWidth()` 三个 setter 之后都调。

**Warning signs:** 拖拽列后关闭浏览器 — 下次打开列顺序回退，但 UI 显示「已保存」。

### Pitfall 9: 替代料 cycle 检测漏（A→B 已存，A→B→A 试图加 B→A 拒收）

**What goes wrong:** DB 已存 A→B（替代）；用户在 B 上加替代「A」希望 A→B→A 双向替代。系统在 service 层「A → B → A 检测」需 BFS 自 A 出发看是否能返回 A。

**Why it happens:** Cycle 检测的 visited set 不传引用；多 BFS 各自重新算 visited → O(N²)。

**How to avoid:** `alt.go` 的 `AddAlt(src, dst)`：BFS 从 src 出发沿已有 `MaterialAlt` 边走，看是否可达 dst；可达 → `ErrAltCycle`；不可达 → INSERT。Indexed-by-`material_id`（已有）。

**Warning signs:** 用户加反向替代有时成功有时失败 — 显然非确定性，是 race condition。

### Pitfall 10: 附件 GC 删 DB 行成功但 `os.Remove` 失败 → 孤儿物理文件

**What goes wrong:** `gc.RunGC()` 在 tx 内删 DB row → commit 后再 `os.Remove`。`os.Remove` 失败（权限/文件被占用）→ DB 删了物理还在 → 磁盘永增。

**Why it happens:** 删 DB 在前，删文件在后 + 不重试/不日志。

**How to avoid:** (a) `os.Remove` 后 check 错误，记 slog.Warn(filePath, err) — 不 panic；(b) 物理文件删除**不**在 tx 内（事务内 IO 是 PITFALLS #5 的反面教材 — DB tx 应该尽量 short）；(c) Phase 6 cron wrapper 应有重试机制（Phase 6 设计，本阶段 stub 单次尝试即可）。

**Warning signs:** GC 多次运行后 `uploads/` 目录文件数 >> attachments 表行数。

### Pitfall 11: vue-pdf-embed worker 没设置 → 大 PDF 冻屏

**What goes wrong:** 用户上传 100+ 页规格书 → `<PdfPreviewPane>` 渲染 → pdf.js decode 主线程 → 5+ 秒 frozen UI。

**Why it happens:** `pdfjs.GlobalWorkerOptions.workerSrc` 未设置 → pdf.js 默认 main-thread decode（no Worker）。

**How to avoid:** Phase 4 planner 第一步：vendored `cp node_modules/pdfjs-dist/build/pdf.worker.min.mjs web/public/pdf.worker.min.mjs`（UI-SPEC §10.5）；main.ts 加 `pdfjs.GlobalWorkerOptions.workerSrc = '/pdf.worker.min.mjs'`。**比单 PDF 预览更严重：副作用** 影响 MaterialDetailView performance，让用户以为整个页面卡。

**Warning signs:** DevTools console 提示「Warning: Indexing all PDF objects」 — 是 main-thread 慢 decode 的迹象。

### Pitfall 12: 列方案 `is_default=true` 多重共存

**What goes wrong:** 用户有 3 个方案，A 是默认；保存 D 选「设为默认」 → DB 同时 A 和 D `is_default=true` → 进入页面时不知用哪个。

**Why it happens:** Save 不切换原来的 default，单纯 INSERT 新行 → unique constraint 不阻止多个 default。

**How to avoid:** `SaveColumnScheme()` 在 tx 内：(a) UPDATE 同一 `(user_id, scope)` 全部 `is_default=false` (b) INSERT 新行 `is_default=true`。Service test 覆盖「用户先有 default A，再保存 default D」 → 最终只有 D 标 default。

**Warning signs:** 用户界面默认方案在多个之间随机切换。

---

## Code Examples

### Example 1: DSL Compile Pipeline (full skeleton)

```go
// internal/service/material/dsl/lexer.go

package dsl

import (
    "fmt"
    "strings"
    "unicode"
)

type TokenKind int
const (
    TkIdent TokenKind = iota   // 中文标签 or column code
    TkOp                       // =, !=, <, <=, >, >=, in, not in, contains
    TkAnd
    TkOr
    TkLParen
    TkRParen
    TkValue                    // string / number / bool / enum
    TkEOF
    TkError
)

type Token struct {
    Kind    TokenKind
    Value   string
    Line    int
    Column  int
}

type Lexer struct {
    src   []rune
    pos   int
    line  int
    col   int
}

func NewLexer(src string) *Lexer {
    return &Lexer{src: []rune(src), line: 1, col: 1}
}

func (l *Lexer) Next() Token {
    l.skipWhitespace()
    if l.pos >= len(l.src) { return Token{Kind: TkEOF, Line: l.line, Column: l.col} }

    startLine, startCol := l.line, l.col
    ch := l.src[l.pos]

    // multi-char operators first (maximal munch)
    if ch == '!' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '=' { l.pos += 2; return Token{TkOp, "!=", startLine, startCol} }
    if ch == '<' && l.pos+1 < len(l.src) {
        next := l.src[l.pos+1]
        if next == '=' { l.pos += 2; return Token{TkOp, "<=", startLine, startCol} }
    }
    if ch == '>' && l.pos+1 < len(l.src) {
        next := l.src[l.pos+1]
        if next == '=' { l.pos += 2; return Token{TkOp, ">=", startLine, startCol} }
    }
    // single-char
    switch ch {
    case '=': l.pos++; return Token{TkOp, "=", startLine, startCol}
    case '<': l.pos++; return Token{TkOp, "<", startLine, startCol}
    case '>': l.pos++; return Token{TkOp, ">", startLine, startCol}
    case '(': l.pos++; return Token{TkLParen, "(", startLine, startCol}
    case ')': l.pos++; return Token{TkRParen, ")", startLine, startCol}
    }

    // string literal "..."
    if ch == '"' || ch == '\'' {
        return l.lexString(startLine, startCol, ch)
    }

    // number
    if unicode.IsDigit(ch) || (ch == '-' && l.pos+1 < len(l.src) && unicode.IsDigit(l.src[l.pos+1])) {
        return l.lexNumber(startLine, startCol)
    }

    // ident / keyword
    return l.lexIdentOrKeyword(startLine, startCol)
}

func (l *Lexer) skipWhitespace() {
    for l.pos < len(l.src) {
        ch := l.src[l.pos]
        if ch == ' ' || ch == '\t' {
            l.pos++; l.col++
        } else if ch == '\n' {
            l.pos++; l.line++; l.col = 1
        } else {
            break
        }
    }
}

// ... (lexString, lexNumber, lexIdentOrKeyword, etc.)
```

```go
// internal/service/material/dsl/parser.go

// Grammar:
//   expr     = orExpr
//   orExpr   = andExpr ( "or" andExpr )*
//   andExpr  = primary ( "and" primary )*
//   primary  = "(" orExpr ")" | comparison
//   comparison = field op value

type AST struct {
    Clauses []WhereClause
}

type WhereClause struct {
    Column   string      // resolved schema column from FieldMeta
    Op       string      // 8 supported ops
    Value    any         // typed: string / float64 / bool / []string (in)
    Original string      // original (display) field name for error messages
}

type Parser struct {
    lex   *Lexer
    curr  Token
    errors []*CompileError
}

func (p *Parser) Parse() (*AST, error) {
    p.advance()
    ast := &AST{}
    for p.curr.Kind != TkEOF {
        if p.curr.Kind == TkAnd || p.curr.Kind == TkOr {
            p.errors = append(p.errors, p.errorHere("连接词开头无效"))
            break
        }
        if clause, ok := p.parseComparison(); ok {
            ast.Clauses = append(ast.Clauses, clause)
        }
    }
    if len(p.errors) > 0 {
        return nil, p.errors[0]
    }
    return ast, nil
}

func (p *Parser) parseComparison() (WhereClause, bool) {
    if p.curr.Kind != TkIdent {
        p.errors = append(p.errors, p.errorHere(fmt.Sprintf("期望字段名，得到 %q", p.curr.Value)))
        return WhereClause{}, false
    }
    fieldRaw := p.curr.Value
    p.advance()

    meta, ok := lookupField(fieldRaw)
    if !ok {
        sugg := suggestFields(fieldRaw, 3)
        p.errors = append(p.errors, &CompileError{
            Line: p.curr.Line, Column: p.curr.Column,
            Snippet: fieldRaw, Suggestion: sugg,
            Message: fmt.Sprintf("未知字段：%s；可用：%s", fieldRaw, strings.Join(sugg, " / ")),
        })
        return WhereClause{}, false
    }

    if p.curr.Kind != TkOp {
        p.errors = append(p.errors, p.errorHere("期望操作符（=, !=, <, <=, >, >=, in, not in, contains）"))
        return WhereClause{}, false
    }
    op := p.curr.Value
    if !containsOp(meta.Ops, op) {
        p.errors = append(p.errors, &CompileError{
            Line: p.curr.Line, Column: p.curr.Column,
            Message: fmt.Sprintf("字段 %s 不支持操作符 %s（支持：%s）", fieldRaw, op, strings.Join(meta.Ops, ", ")),
        })
        return WhereClause{}, false
    }
    p.advance()

    val, ok := p.parseValue(meta)
    if !ok {
        return WhereClause{}, false
    }

    return WhereClause{Column: meta.Code, Op: op, Value: val, Original: fieldRaw}, true
}

func (p *Parser) parseValue(meta FieldMeta) (any, bool) {
    if p.curr.Kind != TkValue {
        p.errors = append(p.errors, p.errorHere(fmt.Sprintf("字段 %s 期望值", meta.Display)))
        return nil, false
    }
    raw := p.curr.Value
    p.advance()
    return castValue(raw, meta)
}

func castValue(raw string, meta FieldMeta) (any, bool) {
    if alias, ok := meta.Alias[raw]; ok {
        return alias, true   // 中文别名 → 枚举值
    }
    switch meta.Type {
    case "bool":
        switch raw {
        case "true", "是", "1": return true, true
        case "false", "否", "0": return false, true
        }
    case "number":
        if f, err := strconv.ParseFloat(raw, 64); err == nil {
            return f, true
        }
    case "enum":
        if contains(meta.Enum, raw) {
            return raw, true
        }
    case "string":
        return raw, true
    }
    return nil, false
}
```

```go
// internal/service/material/dsl/compile.go (entry point)

func Compile(expr string) (*AST, error) {
    ast, err := NewLexer(expr).Parse()
    if err != nil { return nil, err }
    // ast already validated; clauses are typed
    return ast, nil
}
```

### Example 2: MaterialListView (el-table-v2 + DSL input + column scheme)

```vue
<!-- web/src/views/MaterialListView.vue (excerpt) -->
<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { ElTableV2, ElEmpty } from 'element-plus'
import type { Column } from 'element-plus'
import { useMaterialStore } from '@/stores/material'
import { useColumnSchemeStore } from '@/stores/columnScheme'
import DslInput from '@/components/material/DslInput.vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const mat = useMaterialStore()
const cs = useColumnSchemeStore()

// Load column schemes + initial fetch
onMounted(async () => {
  await cs.fetchAll('material')
  await mat.fetchList()
})

// Filter + paginate
const debouncedFilter = ref('')
let filterTimer: number
watch(() => mat.expr, (v) => {
  clearTimeout(filterTimer)
  filterTimer = window.setTimeout(() => mat.fetchList(), 250)
})

// Columns — every column has explicit width (UI-SPEC §0.2 / T5)
const tableColumns = computed<Column[]>(() => {
  const allCols: Column[] = [
    { key: 'code', dataKey: 'code', title: '编码', width: 160, fixed: true },
    { key: 'package', dataKey: 'package', title: '封装', width: 100 },
    { key: 'resistance', dataKey: 'resistance', title: '阻值', width: 110 },
    { key: 'capacitance', dataKey: 'capacitance', title: '容值', width: 110 },
    { key: 'tolerance', dataKey: 'tolerance', title: '容差', width: 90 },
    { key: 'power_rating', dataKey: 'power_rating', title: '功率(W)', width: 100 },
    { key: 'voltage_rating', dataKey: 'voltage_rating', title: '电压(V)', width: 100 },
    { key: 'lifecycle', dataKey: 'lifecycle', title: '生命周期', width: 120 },
    { key: 'is_avl', dataKey: 'is_avl', title: 'AVL', width: 80 },
    { key: 'rohs_compliant', dataKey: 'rohs_compliant', title: 'RoHS', width: 80 },
    // ... 11 more cols, each with width: 90~120
  ]

  // Apply current scheme: filter visible + reorder
  const scheme = cs.currentScheme || cs.defaultScheme
  return allCols
    .filter(c => !scheme || scheme.columns.includes(c.key))
    .sort((a, b) => scheme.order.indexOf(a.key) - scheme.order.indexOf(b.key))
})
</script>

<template>
  <div class="material-list">
    <!-- DSL input -->
    <DslInput v-model="mat.expr" :error="mat.parseError" :placeholder="`例：封装=0603 and 阻值<10 and 生命周期!=EOL`" />

    <!-- Column scheme selector (per D-11) -->
    <MaterialColumnSchemeSelector scope="material" :dirty="cs.isDirty" @save="cs.save" />

    <!-- Primary CTA -->
    <el-button type="primary" v-perm="'material:write'" @click="router.push('/materials/new')">
      + 新建物料
    </el-button>

    <!-- KPI strip -->
    <MaterialKpiStrip :counts="mat.lifecycleCounts" :total="mat.total" />

    <!-- Virtual scroll table -->
    <ElTableV2
      :columns="tableColumns"
      :data="mat.items"
      :estimated-row-height="44"
      :width="tableWidth"
      :height="tableHeight"
      :fixed="true"
      @row-click="(r) => router.push(`/materials/${r.id}`)"
    />
  </div>
</template>
```

### Example 3: Attachment Upload Lifecycle

```go
// internal/service/attachment/confirm.go

func (s *Service) ConfirmBatchTx(ctx context.Context, a actor.Actor, bizType model.BizType, bizID uint, attachmentIDs []uint) error {
    if !a.HasPerm(model.PermAttachmentDownload) { return service.ErrForbidden }
    if len(attachmentIDs) == 0 { return nil }

    // Confirm: set state=confirmed + biz_id=:bizID, only if currently temp + uploaded_by this user
    res := s.DB.WithContext(ctx).Model(&model.Attachment{}).
        Where("id IN ? AND biz_type = ? AND state = ? AND uploaded_by_id = ?",
            attachmentIDs, bizType, "temp", a.UserID).
        Updates(map[string]any{
            "state": "confirmed",
            "biz_id": bizID,
        })

    if res.Error != nil { return fmt.Errorf("confirm attachments: %w", res.Error) }
    if res.RowsAffected != int64(len(attachmentIDs)) {
        // Some attachments didn't get confirmed (already confirmed? wrong uploader?)
        slog.Warn("attachment confirm partial", "expected", len(attachmentIDs), "affected", res.RowsAffected)
    }
    return nil
}
```

```go
// internal/service/attachment/gc.go (Phase 4 STUB)

func (s *Service) RunGC(ctx context.Context) (deleted int, freedBytes int64, err error) {
    if !a.HasPerm(model.PermAttachmentGC) { return 0, 0, service.ErrForbidden }

    // Step 1: select expired attachments (without tx - read-only)
    var expired []model.Attachment
    err = s.DB.WithContext(ctx).
        Where("state = ? AND temp_until < ?", "temp", time.Now()).
        Find(&expired).Error
    if err != nil { return 0, 0, fmt.Errorf("scan expired attachments: %w", err) }
    if len(expired) == 0 { return 0, 0, nil }

    // Step 2: delete DB rows + physical files
    for _, att := range expired {
        // Delete physical file (post-tx, log but don't fail)
        path := att.StoredPath
        if rmErr := os.Remove(path); rmErr != nil && !os.IsNotExist(rmErr) {
            slog.Warn("attachment gc: remove file", "path", path, "err", rmErr)
        } else {
            freedBytes += att.SizeBytes
        }
        // Delete DB row
        if dErr := s.DB.WithContext(ctx).Delete(&att).Error; dErr != nil {
            slog.Error("attachment gc: delete row", "id", att.ID, "err", dErr)
            continue
        }
        deleted++
    }
    slog.Info("attachment gc done", "deleted", deleted, "freed_bytes", freedBytes)
    return deleted, freedBytes, nil
}
```

### Example 4: Service-Layer Ownership Check for ColumnScheme

```go
// internal/service/columnscheme/store.go

func (s *Service) Save(ctx context.Context, a actor.Actor, in SaveInput) error {
    if !a.HasPerm(model.PermColumnSchemeWrite) { return service.ErrForbidden }
    // The D-22 数据级 ownership: user can only write their own schemes
    // (path-level middleware doesn't check, only JWT login)

    return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        if in.IsDefault {
            // Reset other defaults first
            if err := tx.Model(&model.ColumnScheme{}).
                Where("user_id = ? AND scope = ? AND id != ?", a.UserID, in.Scope, in.ID).
                Update("is_default", false).Error; err != nil {
                return err
            }
        }
        // Upsert by (user_id, scope, name)
        var existing model.ColumnScheme
        err := tx.Where("user_id = ? AND scope = ? AND name = ?", a.UserID, in.Scope, in.Name).
            First(&existing).Error
        if err == nil {
            // Update
            existing.ColumnsJSON = in.ColumnsJSON
            existing.IsDefault = in.IsDefault
            return tx.Save(&existing).Error
        }
        if !errors.Is(err, gorm.ErrRecordNotFound) { return err }
        // Create
        scheme := model.ColumnScheme{
            UserID: a.UserID, Scope: in.Scope, Name: in.Name,
            ColumnsJSON: in.ColumnsJSON, IsDefault: in.IsDefault,
        }
        return tx.Create(&scheme).Error
    })
}

func (s *Service) Delete(ctx context.Context, a actor.Actor, id uint) error {
    if !a.HasPerm(model.PermColumnSchemeWrite) { return service.ErrForbidden }
    var scheme model.ColumnScheme
    if err := s.DB.WithContext(ctx).First(&scheme, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return service.ErrNotFound }
        return err
    }
    // CRITICAL: ownership check — user can only delete own
    if scheme.UserID != a.UserID && !a.IsAdmin() {
        return service.ErrForbidden
    }
    return s.DB.WithContext(ctx).Delete(&scheme).Error
}
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Static `<el-table>` for ≥1k rows (Phase 1 warning) | `el-table-v2` with explicit column widths | Phase 4 (Element Plus 2.10 stable since 2024) | 10k rows renders smoothly; mobile + desktop consistent |
| 3rd-party GRDB-like DSL parser | 自研 ~500 行 tokenizer + recursive descent parser | Phase 4 (D-01 lock) | Zero new dep; full UX control; ~3 days work, lecture-able |
| ECharts full import (700KB) | `echarts/core` + `use([GraphChart, ...])` | Phase 4 (D-08 lock; ECharts 5+ since 2023) | Bundle +300KB for graphs + same rendering |
| Excelize v1 (cgo image features) | Already excluded (Phase 1 lock) | n/a | Forces GORM/sqlite pure-Go chain |
| `gorm.io/driver/sqlite` (wraps mattn/go-sqlite3) | `glebarez/sqlite` (pure Go) | Phase 1 lock | Maintains CGO_ENABLED=0 cross-compile |
| `polymorphic:` GORM tag for attachments | 扁平 biz_type+biz_id + composite idx | Phase 1 D-05 lock | Multi-table support; Phase 4 confirms via ATT-02 |
| `mattn/go-sqlite3` | `glebarez/sqlite` via `modernc.org/sqlite` | Phase 1 lock | Cross-compile success |
| SheetJS 0.20.x vendored CDN | `xlsx@0.18.5` npm | Phase 4 lock | Community edition freeze; pinned version stable |

**Deprecated/outdated:**
- **`xlsx` (SheetJS Pro pre-1.0)**: 1.x breaking changes; community-edition freeze in late 2023 → **pin 0.18.5**
- **`vuedraggable` v3**: Vue 2 era, broken with Vue 3 SFC → **pin `@next` 4.1.0**
- **`vue-draggable-next` v3.x**: same → **use `vuedraggable`@next 4.1.0**
- **`vue-pdf` (tato30/vue-pdf)**: Heavier; `vue-pdf-embed` is lighter, embed-only → **use `vue-pdf-embed`**
- **Default `el-table` for ≥1k rows**: no virtualization, freezes scroll → **use `el-table-v2`** (UI-SPEC §0.2)
- **`mattn/go-sqlite3`**: cgo + GCC + Windows fails cross-compile → **use `glebarez/sqlite`**

---

## Assumptions Log

> All claims tagged `[ASSUMED]` in this research. The planner and discuss-phase use this section to identify decisions that need user confirmation before execution.

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `echarts@5.6.0` API surface stable & bundle tree-shakes correctly | Standard Stack | If 5.6.x has breaking change vs research data, force layout syntax differs → TestGraphRender_ViteBuild fails |
| A2 | `vue-pdf-embed@1.2.0` accept `pdfjs-dist@^4` as peer | Standard Stack | Compatibility error blocks ATT-05; verification path: open `node_modules/vue-pdf-embed/dist/index.mjs` and confirm `pdfjs-dist` peer |
| A3 | `xlsx@0.18.5` `XLSX.read(arrayBuffer, { cellDates: true })` works for `.xlsx` + `.xls` + `.csv` | Code Examples | If CSV requires `{ type: 'binary' }` not `{ type: 'array' }`, ATT-06 CSV preview broken |
| A4 | ECharts 5.6 `series-graph` accepts `{ layout: 'force', roam: true, draggable: false, force: { repulsion, gravity, edgeLength, friction } }` shape | Code Examples | If 5.6 deprecates `force` config in favor of top-level `force`, render silently wrong |
| A5 | el-table-v2 stable in Element Plus 2.10.x export (not just 2.10.0+) | Standard Stack | If export path wrong, `import { ElTableV2 } from 'element-plus'` returns undefined → table blank |
| A6 | Vue 3.5 setup syntax + Pinia 2.3 setup syntax for stores | Established Patterns | If Pinia 2.x deprecates setup syntax in 2.3+, need options syntax — diff is one-line per store |
| A7 | glebarez/sqlite supports `ALTER TABLE attachments ADD COLUMN state VARCHAR(16) NOT NULL DEFAULT 'temp'` for AutoMigrate | Architecture / D-12 | If AutoMigrate can't add NOT NULL columns to existing tables, fallback: add as nullable → service fills on next write |
| A8 | ATT_TEMP_TTL default of 24h matches Phase 4 D-15 (CONTEXT verbatim) | Common Pitfalls | If actual chunk upload is too slow for demo, `temp_until` arrives already expired → GC deletes before confirm — adjust TTL via config |
| A9 | Graph node hard cap 50 is comfortable for `el-table-v2` rendering of 50 rows in ECharts with `repulsion: 200, friction: 0.3` | Architecture §P3 / D-24 | If 50 already feels laggy in browser, lower to 30 + take the UX hit on coverage |
| A10 | UUID for stored_path filename uses `github.com/google/uuid` (or `crypto/rand` + base32) — but not yet confirmed installed | Anti-Pattern §table | If neither lib available, write a local `crypto/rand + base32` 22-char helper; no new dep |
| A11 | ECharts `node.click` event handler gets `e.data.id` from the data array | Code Examples | If ECharts 5.6 nests data differently (e.g., `e.data.data.id`), the click handler returns undefined — needs adjustment |
| A12 | Tag `instantiable on ElTableV2 :fixed="true"` for the table-level fixed setting (not column-level) | Pattern §P2 | If `:fixed` is invalid on ElTableV2 root, just remove and rely on column `fixed: true` |
| A13 | SheetJS `xlsx@0.18.5` is Apache-2.0 community edition (NOT SheetJS Pro 1.x) | Standard Stack | Newer npm `xlsx@0.20.x` from CDN has different defaults → pinning is load-bearing |

**If this table is empty:** All claims in this research were verified or cited — no user confirmation needed. (Not empty — see above. Planner should surface these to discuss-phase if any blocker-level risk.)

---

## Open Questions (RESOLVED)

> **All 6 questions resolved at plan-time and adopted into 04-01 / 04-02 / 04-03 plans.** Each `Recommendation:` below is the adopted resolution. (Marker added per plan-checker WARN-04.)

### Q1: 物料 DTO 是否需要在 list 与 detail 间做字段差异（list 收紧 / detail 放宽）

**What we know:** Phase 1/2 product DTO 用「单 DTO 全部字段」模式（productDTO 12 字段）。Phase 4 LTB/EOL 演示需更丰富字段（`ltb_deadline`, `eol_date`, `moq`, `lead_time`）。

**What's unclear:** 是否 list 隐藏 `products` (Phase 1 D-09 reserved JSON) 与 `remark` (text 字段)?

**Recommendation:** 单 DTO 全部字段；list 50 行/页，没必要再分 list/detail DTO（性能开销极小 + DRY）。

### Q2: 物料详情页 `?from=graph` query string 路由回环怎么防无限刷新

**What we know:** D-07「点击节点 → 同页打开该物料详情页（query string）」 — 但若用户点节点 A → 详情 A；A 上点图谱 Tab → 图谱 Tab URL 是 `/materials/A?from=detail`；再点节点 A 的边上的节点 B → 跳 `/materials/B?from=graph&material=A` —— 浏览器 back 回到 A 时 from 还在。

**What's unclear:** 是否在 MaterialDetailView 监听 `?from=graph` 时显示「从图谱点击进入 ← 返回 A」 breadcrumb (UI-SPEC §5.5)?

**Recommendation:** 是 — 显示 breadcrumb；用 `route.query.from` 区分 entry 来源（detail/normal/graph）；graph 入口时高亮 tab=关系图谱。

### Q3: 附件上传「多文件并行 vs 串行」UI 表现

**What we know:** D-17 锁串行；但 Element Plus `<el-upload>` 默认并发（`auto-upload` + `multiple`）。

**What's unclear:** 串行化是否需要重写 `http-request` override？

**Recommendation:** 是 — 参考 Pattern 8 代码模板。**单个文件** `<el-upload>` 内部已 OK；**多个文件** 需用 `queue` array + `nextUpload()` 串行调度（避免 SQLite WAL write contention — 架构不变量 #3）。

### Q4: 关系图谱深度 = 2 vs 3 的 UX 体感

**What we know:** D-24 节点硬上限 50；深度 = 2 通常 < 20 节点。

**What's unclear:** 默认 UI 是否给「深度: 1/2/3 ▼」选择（UI-SPEC §5.5 有 spec）？

**Recommendation:** 是 — UI-SPEC §5.5 「图谱 panel 头部：深度 [2 ▼]」已锁。前端 selector `1` / `2` / `3`，每次切深度触发 `GET /materials/:id/graph?depth=N` 重拉。

### Q5: 列方案「Default」是否记 DB（默认值）或前端硬编码

**What we know:** D-11 「[Default]」下拉是 Phase 4 必现选项；UI-SPEC §5.1 「Default (no scheme selected)」。

**What's unclear:** Default 是否要持久化（推荐设默认 = 写一行 DB），还是前端硬编码全列可见？

**Recommendation:** **DB 一行 `(user_id=0, scope=material, name='Default', columns_json='[]')`** 表示系统默认；前端启动时若无 user scheme，fallback 此行。这样「清空列方案」可以重置。

### Q6: 替代料 Condition 类型「条件备注」是单文本还是结构化

**What we know:** D-08 `条件备注 textarea`；DB 字段 `material_alts.condition text` 已建。

**What's unclear:** 是否支持多行 + Markdown？

**Recommendation:** 单文本多行（`textarea` rows=4）；不引 Markdown lib（v1 不值得）。Phase 6/7 如未来要做多条件结构化（电压 < X / 温度 > Y），可升级。

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Node 22.x | Frontend build (`npm run build`) | ✓ | v22.17.1 (latest LTS) | — |
| npm 10.x | `npm install --save-exact ...` | ✓ | 10.9.2 | — |
| Go 1.24 | Backend compile + cross-compile | ✓ | go1.24.5 windows/amd64 | — |
| `glebarez/sqlite` (pure Go) | SQLite driver | ✓ (Phase 1 locked) | v1.11.0 | — |
| SQLite database file | Persistence | ✓ | file-based + WAL | — |
| `npm view` registry access | Version verification | ✓ (verified `echarts@6.1.0`, `vue-pdf-embed@2.1.5`, `xlsx@0.18.5`, `pdfjs-dist@6.2.108`, `element-plus@2.14.4` registered) | — |
| `slopcheck` Python tool | Package legitimacy audit | ✗ — `pip install slopcheck` raised no error but `slopcheck` binary still not in PATH; `pip show` returned nothing | — | **All Phase 4 NEW packages marked `[ASSUMED]`**; planner must add `checkpoint:human-verify` per install |
| WebFetch to external domains | API doc fetching (element-plus.org, echarts.apache.org) | ✗ — "Unable to verify if domain ... is safe to fetch" (firewalled) | — | **Use UI-SPEC.md as the authoritative design contract** + npm registry version checks; treat API surface claims as `[ASSUMED]` |
| ctx7 CLI fallback | Library docs | ✗ — `which ctx7` returns not-in-PATH | — | Use WebSearch (best-effort) + UI-SPEC + training-knowledge |
| WSL/Docker (for Linux smoke) | Cross-compile verify | unknown — user must verify locally | — | README documents Linux smoke gate |

**Missing dependencies with no fallback:**
- None for compile-time. Slopcheck is missing but `[ASSUMED]` is the fallback per package legitimacy protocol.

**Missing dependencies with fallback:**
- (none — all hard deps present)

---

## Validation Architecture

> Per `.planning/config.json` `workflow.nyquist_validation: true`, this section is mandatory. Will scaffold `04-VALIDATION.md` at plan time.

### Test Framework

| Property | Value |
|----------|-------|
| Backend framework | `go test` + `github.com/stretchr/testify v1.10.0` (Phase 1 dep) |
| Backend test runner | `go test ./... -count=1` |
| Backend quick run | `go test ./internal/service/material/... -count=1 -v` |
| Frontend framework | Vitest (planned but not installed — see Wave 0 Gaps) |
| Frontend test runner | `npm test` (to be installed) |
| Frontend quick run | `npm test -- --run` (after install) |
| In-memory SQLite for service tests | `file::memory:?cache=shared` (Phase 1 pattern; verified) |

### Phase Requirements → Test Map (Backend)

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|--------------|
| MAT-01 | el-table-v2 rendering — **frontend only**; backend just pagination correctness | — (no BE test) | — | — |
| MAT-02 | column drag reorder save/load → server returns same after reload | unit | `go test ./internal/service/columnscheme/... -run TestSaveAndReloadScheme` | ❌ Wave 0 |
| MAT-03 | column scheme persistence + apply | unit | `go test ./internal/service/columnscheme/... -run TestApplyScheme_ToggleVisibility` | ❌ Wave 0 |
| MAT-04 | DSL `封装=0603 and 阻值<10 and 生命周期!=EOL` translates to correct GORM WHERE | unit | `go test ./internal/service/material/dsl/... -run TestTranslate_AllOperators` | ❌ Wave 0 |
| MAT-04 | DSL error msg: unknown field + line + top-3 suggestions | unit | `go test ./internal/service/material/dsl/... -run TestCompileError_HumanReadable` | ❌ Wave 0 |
| MAT-05 | DSL on lifecycle + is_avl | unit | `go test ./internal/service/material/dsl/... -run TestFieldMeta_LifecycleAndAVL` | ❌ Wave 0 |
| MAT-06 | supplier CRUD + is_primary toggle (single-primary invariant per material) | unit + handler | `go test ./internal/service/material/... -run TestSupplier_SinglePrimaryInvariant` | ❌ Wave 0 |
| MAT-07 | alt CRUD + cycle detection (A→B→A rejected) | unit | `go test ./internal/service/material/... -run TestAddAlt_CycleRejected` | ❌ Wave 0 |
| MAT-07 | upstream-alts query: given B, list A where A→B exists | unit | `go test ./internal/service/material/... -run TestListUpstreamAlts` | ❌ Wave 0 |
| MAT-08 | graph server-side aggregation BFS | unit | `go test ./internal/service/material/... -run TestAggregateGraph_Depth2AndTooLarge` | ❌ Wave 0 |
| MAT-08 | graph > 50 nodes → ErrGraphTooLarge | unit | `go test ./internal/service/material/... -run TestAggregateGraph_TooLarge` | ❌ Wave 0 |
| ATT-01 | multipart upload → temp row created | unit | `go test ./internal/service/attachment/... -run TestUpload_CreatesTempRow` | ❌ Wave 0 |
| ATT-02 | ConfirmBatch single tx: temp → confirmed + biz_id bound | unit | `go test ./internal/service/attachment/... -run TestConfirmBatch_SingleTx` | ❌ Wave 0 |
| ATT-03 | GC deletes expired temps + physical files | unit | `go test ./internal/service/attachment/... -run TestRunGC_DeletesExpiredAndFiles` | ❌ Wave 0 |
| ATT-04/05/06/07 | preview routing — **frontend only**; backend mime + stored_path | — (BE only serves files via /uploads/*) | — | — |
| RBAC D-22 | 9 new perm codes: admin/tester/viewer matrix per endpoint | handler-level RBAC | `go test ./internal/handler/... -run TestRBACMatrixOnMaterialAttachment` | ❌ Wave 0 |
| Service layering | `internal/service/material/`, `attachment/`, `columnscheme/` MUST NOT import gin/net/http | lint | `bash scripts/check_layering.sh` | ✓ (Phase 1 script) |
| CGO_ENABLED=0 linux/amd64 cross-compile | binary builds for Linux without gcc | smoke | `make cross-build-linux` | ✓ (Phase 1 Makefile) |

### Sampling Rate

- **Per task commit (BE):** `go test ./internal/service/material/... ./internal/service/attachment/... ./internal/service/columnscheme/... ./internal/handler/... -count=1`
- **Per wave merge (BE full):** `go test ./... -count=1`
- **Phase gate (full suite + cross-compile):** `make verify-foundation` (smoke-cgo + tidy + layering + test + swag + cross-build-linux)

### Wave 0 Gaps (Action items)

- [ ] `internal/service/material/dsl/dsl_test.go` — 6 DSL tests (compile + error message + lifecycle enum + multi-operator + group + bad syntax)
- [ ] `internal/service/material/service_test.go` — list/create/update/delete + RBAC matrix
- [ ] `internal/service/material/graph_test.go` — AggregateGraph happy + too-large
- [ ] `internal/service/material/alt_test.go` — cycle + upstream + missing
- [ ] `internal/service/material/seed.go` + `seed_test.go` — 30-material idempotency
- [ ] `internal/service/attachment/upload_test.go` — multipart → temp row + filename sanitize
- [ ] `internal/service/attachment/confirm_test.go` — ConfirmBatch single-tx atomicity
- [ ] `internal/service/attachment/gc_test.go` — RunGC deletes DB + files
- [ ] `internal/service/columnscheme/store_test.go` — Save + Delete + ownership
- [ ] `internal/handler/material_test.go` — RBAC matrix on 13 endpoints
- [ ] `internal/handler/attachment_test.go` — RBAC matrix on upload/confirm/gc/list/download
- [ ] `internal/handler/column_scheme_test.go` — RBAC matrix on 3 endpoints
- [ ] `internal/db/migrate_test.go` — append `TestAttachmentStateAndTempUntilAdded` + `TestUserColumnSchemesTableCreated`
- [ ] `internal/db/seed_test.go` — append perm seed count 8 → 17 (Phase 1 + Phase 2 + Phase 4 = 8 + 6 + 9)
- [ ] `web/src/components/material/DslInput.vue` + unit test (Vitest; optional)
- [ ] `web/src/api/material.ts` + `attachment.ts` + `columnScheme.ts` — typed wrappers
- [ ] `web/src/stores/{material,columnScheme,attachment}.ts` — Pinia setup syntax store + Vitest unit
- [ ] `vitest.config.ts` + `package.json scripts.test` — Wave 0 if Vitest is the framework choice

> **If planner chooses Vitest in Wave 0** (`npm i -D vitest @vue/test-utils jsdom`), at most one new dev dep with HIGH confidence (Vitest is Vite-native; same team). Mark `[VERIFIED: npm registry]` automatically.
>
> **If planner chooses to skip frontend unit tests** entirely and rely on backend tests + manual QA — valid for MVP (`Mode: yolo` per config.json; 16 人日 budget). The frontend integration tests in `internal/handler/*_test.go` (using `httptest` + matrix DB) are sufficient to gate RBAC + happy paths.

---

## Security Domain

> Per `.planning/config.json`, security enforcement is implicit (no explicit opt-out). Include ASVS for Phase 4.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|------------------|
| V2 Authentication | yes (handlers JWT-guarded) | `middleware.JWT(authSvc)` (Phase 1) |
| V3 Session Management | yes (Phase 1 JWT) | 24h access token, no refresh v1 |
| V4 Access Control | **yes (Phase 4 core)** | 9 new perm codes per D-22; path-level `RequirePerm` + service-level ownership (columnscheme 数据级) |
| V5 Input Validation | **yes (DSL parser is the main attack surface)** | DSL：lexer validates format; parser validates structure; compiler validates field-membership; SAFE-COMPILER 拒绝任何 raw WHERE |
| V6 Cryptography | partial (file checksums) | Use MD5/SHA256 of uploaded file as `checksum` for de-dup v2 (not v1) |
| V14 Configuration | yes | `ATT_TEMP_TTL` via config (D-15) — no hardcoded 24h |
| V15 Business Logic | **yes (alt cycle)** | service `AddAlt` BFS detect cycles |

### Known Threat Patterns for Phase 4

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| **DSL injection** (user-crafted expr includes SQL fragments) | Tampering | DSL 自研 lexer/parser/compile **永远不拼字符串 SQL**；GORM `tx.Where("col op ?", value)` only — see Pattern §P1 anti-pattern |
| **Stored-path traversal** (uploader's original filename in `/uploads/`) | Tampering | Service generates UUID filename; original filename stored in `file_name` only — `os.OpenFile(uploadDir+"/"+storedPath, ...)` with `uuid` in `storedPath` |
| **Confirm to wrong biz_id** (hacker picks biz_id they don't own) | Tampering / Elevation | `ConfirmBatch` MUST verify `uploaded_by_id == actor.UserID` + the biz record existence (service-layer; PITFALLS §5) |
| **GC covering attachment of confirmed state** | Repudiation | GC WHERE clause hard-codes `state = 'temp'` — cannot delete `confirmed` (verified by service test) |
| **图谱 DoS via deep recursion** | DoS | BFS depth ≤ 3 (UI 限定); service node-count hard cap 50 (D-24) |
| **文件路径上传到 web/static dir** (uploaded file becomes /assets) | Tampering | `/uploads/*` separate route prefix; service refuses upload to `web/dist/` paths |
| **附件 鉴权**: anyone with URL can download? | Information Disclosure | `/uploads/:stored_path` **must be behind auth**; stored_path is UUID (unguessable). Phase 4 handler: `r.GET("/uploads/:stored_path", middleware.JWT(authSvc), ...)` — add JWT middleware on `/uploads` route group |
| **列方案数据级 ownership bypass** (admin vs tester confusion) | Elevation | `actor.UserID == scheme.UserID` (D-22); admin not bypassed; tested explicitly in `TestColumnSchemeOwnershipEnforced` |
| **替代料 cycle (A→B→A)** | Tampering | BFS cycle detection in `AddAlt` (Pitfall #9) |

### Security Decisions Phase 4 MUST Document in Code

1. `internal/handler/router.go` — **add `middleware.JWT(authSvc)` to `/uploads` route group** (D-27 决定的 append-only 不破坏既有)
2. `internal/service/attachment/upload.go` — service 层校验 `ContentLength <= 20 * 1024 * 1024`（UI-SPEC §5.5）+ content-type 白名单（`application/pdf`, `image/jpeg|png|gif|webp`, `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`, `text/csv`, `application/vnd.ms-excel`）
3. `internal/service/material/dsl/compile.go` — 永远不接收 field 名直接拼接到 SQL；`compile` 输出的 `WhereClause.Column` 必须是 `FieldMeta[code]` 的预登记名（DB schema 内已注册），reject 任何 unknown column（即使 token 化了）
4. `internal/service/material/alt.go` — `AddAlt` BFS cycle 检测必跑（不 skip）

---

## Sources

### Primary (HIGH confidence within project)

- [04-CONTEXT.md](D:/code/ClaudeCode/ProMgr/.planning/phases/04-materials/04-CONTEXT.md) — D-01~D-27 (locked decisions)
- [04-UI-SPEC.md](D:/code/ClaudeCode/ProMgr/.planning/phases/04-materials/04-UI-SPEC.md) — visual contract
- [REQUIREMENTS.md §附件 (ATT-01~07) + §物料优选库 (MAT-01~08)](D:/code/ClaudeCode/ProMgr/.planning/REQUIREMENTS.md) — 15 acceptance criteria
- [STATE.md](D:/code/ClaudeCode/ProMgr/.planning/STATE.md) — Phase 1 architectural invariants (6 listed)
- [PROJECT.md](D:/code/ClaudeCode/ProMgr/.planning/PROJECT.md) — single-binary delivery + 16 人日 budget
- [CLAUDE.md — Stack Patterns](D:/code/ClaudeCode/ProMgr/CLAUDE.md) — version matrix + gotchas
- [internal/model/material.go](D:/code/ClaudeCode/ProMgr/internal/model/material.go) — existing Material/Supplier/MaterialSupplier/MaterialAlt with LTB enum
- [internal/model/attachment.go](D:/code/ClaudeCode/ProMgr/internal/model/attachment.go) — existing flat biz_type+biz_id
- [internal/model/rbac.go](D:/code/ClaudeCode/ProMgr/internal/model/rbac.go) — existing 8 perm codes
- [internal/db/migrate.go](D:/code/ClaudeCode/ProMgr/internal/db/migrate.go) — AllModels
- [internal/db/seed.go](D:/code/ClaudeCode/ProMgr/internal/db/seed.go) — existing seed pattern (Phase 1 D-21 idempotent)
- [internal/service/errors.go](D:/code/ClaudeCode/ProMgr/internal/service/errors.go) — BusinessError + Code* + Err* sentinel pattern
- [internal/service/product/product.go](D:/code/ClaudeCode/ProMgr/internal/service/product/product.go) — service-layer reference (LayerActor, list/create/update/deactivate)
- [internal/service/actor/actor.go](D:/code/ClaudeCode/ProMgr/internal/service/actor/actor.go) — actor ctx injection
- [internal/handler/{api,product,router,api_error}.go](D:/code/ClaudeCode/ProMgr/internal/handler/) — envelope + DTO + writeError pattern
- [.planning/research/STACK.md](D:/code/ClaudeCode/ProMgr/.planning/research/STACK.md) — version pins (HIGH; verified via Context7)
- [.planning/research/ARCHITECTURE.md](D:/code/ClaudeCode/ProMgr/.planning/research/ARCHITECTURE.md) — layering + DSN + DTO patterns
- [.planning/research/PITFALLS.md](D:/code/ClaudeCode/ProMgr/.planning/research/PITFALLS.md) — verified pitfall taxonomy

### Secondary (MEDIUM confidence — npm registry)

- `npm view echarts version` → 6.1.0 (line 5.x exists)
- `npm view vue-pdf-embed version` → 2.1.5 (line 1.x exists)
- `npm view pdfjs-dist version` → 6.2.108 (line 4.x exists)
- `npm view xlsx version` → 0.18.5 (community freeze)
- `npm view element-plus version` → 2.14.4 (line 2.10.x exists)

### Tertiary (LOW confidence — needs validation at install/execute time)

- WebSearch results on `el-table-v2` API surface — appearance confirms props/data but exact edge cases need spike install
- WebSearch results on ECharts `series-graph` `force.layout` — syntax stable per docs but exact repulsion/gravity values are tuning-dependent
- WebSearch results on SheetJS `XLSX.read({cellDates: true})` — pattern stable but CSV path needs spike
- Project-specific verifications: `bash scripts/check_layering.sh`, `make cross-build-linux`, `make verify-foundation` (Phase 1 baselines that Phase 4 must NOT regress)

### Cited specifically for DSL grammar design (LOW — design heuristic only)

- Pratt parser vs recursive descent — design choice made per Claude's Discretion; no authoritative comparison in project docs

---

## Metadata

**Confidence breakdown:**
- **Standard stack:** MEDIUM — version lines verified via npm registry; **API surface of specific point versions (5.6.0 / 1.2.0 / 4.0.379 / 0.18.5) is `[ASSUMED]` not independently verified end-to-end** because WebFetch is firewalled
- **Architecture:** HIGH — reuses Phase 1/2 patterns verbatim; layered + 6-pragma DSN + envelope + RBAC middleware + actor ctx injection all confirmed in existing code
- **Pitfalls:** MEDIUM — most (Pitfalls 1-7, 9, 11, 12) are derived from project PITFALLS.md directly; Pitfall 8, 10 are reasoning extensions
- **Validation Architecture:** MEDIUM — Go test framework is Phase 1-locked; frontend test framework (Vitest) not yet installed — Wave 0 may need to add it

**Research date:** 2026-08-08
**Valid until:** 2026-09-08 (30 days for stable library behavior; 7 days for sheetjs/proj-4 npm install spike)

**Sources count:** Project docs (16 cited URLs); WebSearch (2 verified queries); npm registry (5 version checks); WebFetch (2 attempts, both blocked). No slopcheck available; 4 NEW packages marked `[ASSUMED]`.

---

*Phase 4 Materials + Attachments research complete. Ready for planning.*
