# Phase 1: Foundation - Context

**Gathered:** 2026-08-08
**Status:** Ready for planning

## Phase Boundary

Phase 1 交付地基与权限骨架：单二进制启动（embed + Gin + SPA fallback）+ GORM/SQLite 首启自动迁移与种子 + JWT 登录 + RBAC 双端校验 + Product/Batch CRUD + Swagger 暴露全部接口。同时锁定后续 6 个阶段沿用的全部架构不变量，并预留 Phase 4/6 依赖的字段（避免后续改表）。

## Implementation Decisions

### Schema 落地范围
- **D-01:** Phase 1 一次性建完全部 20+ 表 schema（User/Product/Batch/BoardColumn/TestTask/TestParam/TestRecord/TestRecordItem/Attachment/NCR/NCRStep/Material/Supplier/MaterialSubstitution/ReportTemplate/ReportInstance/ScheduleJob/ScheduleJobLog/IntegrationEndpoint/IntegrationLog/DictDefectCategory/DictStageGate 等）。后续阶段只写业务代码，不改表。
- **D-02:** 枚举字段全部用「字符串枚举 + Go 常量」：`type Stage string` + `const StageEVT Stage = "EVT"`。DB 内可读（演示可开库给评审者看），新增枚举值不需改存量行。
- **D-03:** 公共字段用自定义 `BaseModel{ID uint; CreatedAt time.Time; UpdatedAt time.Time}` 嵌入所有表，**不含 DeletedAt**。业务上的「停用」用显式 `status` 字段表达，避免 GORM 软删除隐式过滤污染 Phase 7 报表聚合。
- **D-04:** D1 必须写 `TestMigrateAndSeed` 集成测试 + `TestAutoMigrateIdempotent` 用例（连跑两次不报错不丢数据），顺带验证 STATE.md 标记的「SQLite AutoMigrate 改字段/改枚举行为」待证缺口。
- **D-05:** 引用完整性走 DB 级外键真约束（`gorm:"constraint:OnDelete:RESTRICT"`），DSN 已开 `_foreign_keys=on`。例外：`Attachment.biz_type + biz_id` 多态关联建不了外键，由 service 层事务保证引用存在。
- **D-06:** 时间字段全部 UTC 存储（`time.Time`），DSN 不加 `loc` 魔法。API 返 RFC3339 带时区偏移；前端展示层按本地时区格式化。Phase 7 按日聚合时 SQL 显式 `AT TIME ZONE '+08:00'` 转本地再 date()，否则晚 8 点后的 NG 会被算到第二天。
- **D-07:** 索引 Phase 1 只建必需（外键列 + 唯一键 `product.code` / `batch.code` / `ncr.code` + 附件复合索引 `(biz_type, biz_id)` + 看板 `(batch_id, column_id, sort_order)`）。查询索引（万级物料 DSL 筛选、帕累托聚合）等后续阶段写真实查询时用 EXPLAIN QUERY PLAN 复盘再补。

### Phase 6 字段预留（避免后续改表）
- **D-08:** `report_templates` 表加 `version int` + `parent_id *uint` + `template_hash string`，为 Phase 6 的「报告模板版本 diff」打底（用户中途补充的需求）。
- **D-09:** `report_instances` 表加 `charts JSON` 字段，记录生成报告时嵌入了哪些图表规范（用户中途补充的「图表嵌入」需求）。Phase 6 实现服务端渲染或客户端 → PDF 嵌入。

### RBAC 落地形态
- **D-10:** 权限码入库：建 `permissions(id, code)` 与 `role_permissions(role, perm_code)` 两张表，启动时若表为空则塞入固定种子（admin 全部、tester 业务 CRUD、viewer 只读 select）。运行时中间件 `RequirePerm(c, "product:create")` 查表判权。表入库便于评审者开库看「权限怎么管的」；cache 走 sync.Map 启动加载，role+perm 变更需重启（v1 不做运行时改权）。
- **D-11:** 数据级 ownership 用 Actor 注入 ctx：JWT 中间件把 `Actor{UserID, Role, Perms}` 注入 `context.Context`，service 方法统一收 `ctx context.Context`，service 内部调 `actor.FromCtx(ctx).CanMutate(ownerID)` 判权。符合已锁的「service 禁 import gin」不变量，且 service 单测只需 `actor.WithActor(ctx, adminActor)`。
- **D-12:** 权限拒绝走哨兵错误：`service` 返 `ErrForbidden`（`internal/service/errors.go` 定义 `var ErrForbidden = errors.New("forbidden")`），handler 统一映射 HTTP 403 + 信封体 `{code:"FORBIDDEN", message:...}`。权限判断与 HTTP 解耦（符合分层），且 service 单测可 `errors.Is(err, ErrForbidden)` —— ENG-02「权限校验有单测覆盖」直接对接。
- **D-13:** 路径级权限（`product:create`）中间件拦；数据级 ownership（tester 仅能改自己名下工单）service 层拦。README 写清分工。

### API 契约
- **D-14:** API 响应采用「HTTP 状态码语义 + 信封体」双层方案：
  - 业务错误（校验失败/状态机非法/阻塞不能拖）走 **HTTP 200 + 信封 `code != 0`**（如 `{"code":"VALIDATION_FAILED","message":"...","data":null}`）
  - 认证授权与未命中（401/403/404）用 **真 HTTP 状态码 + 同一信封体**
- **D-15:** 列表接口一律带分页元信息：`{"code":0,"message":"ok","data":{"items":[...], "total":N, "page":P, "page_size":S}}`。前端 `.data.data.items` 解包（固定两级）。
- **D-16:** `/api/*` NoRoute 必须返 `{code:"NOT_FOUND",...}` + HTTP 404，**绝不**回 SPA `index.html`。实现：Gin NoRoute 内先判 `strings.HasPrefix(c.Request.URL.Path, "/api/")` 决定返 JSON 还是降级到 embed `index.html`。

### 前端骨架
- **D-17:** Phase 1 前端骨架包含：侧边菜单壳（菜单项维护在前端路由 `meta.perm`，无权不渲染）+ Vue Router 全局守卫（未登录跳 login 并带 `?returnUrl=`）+ axios 拦截器（自动携 Bearer、401 清态跳登录、非 0 `code` 弹 `ElMessage.error`）+ `v-perm` 指令（无权 element 直接 `v-if` 移除而非 disabled，保持 UI 一致性）+ Pinia `authStore`。
- **D-18:** JWT 存 `localStorage`，刷新不丢（满足 FOUND-02）。`authStore` 启动时从 `localStorage` 恢复 token，并调 `GET /api/v1/me` 拉取最新用户信息与权限码（验证 token 未过期 + 权限最新）。权限码不存 localStorage，每次走服务端 —— 避免前端缓存过期权限。
- **D-19:** 登录页提供「admin / 123456」与「tester / 123456」与「viewer / 123456」三个演示账号的按钮，一键登录（README 同样打印默认账号）。演示叙事需要：评审者不用记密码就能切角色看效果。

### 种子数据与 Product/Batch 语义
- **D-20:** 种子种「最小可演集」：3 个账号（admin/tester1/tester2/viewer）+ 3 个 Product（覆盖不同 category）+ 每个产品 1 个 EVT 批次（其中一个 Product 额外种 1 个 DVT 备用）+ 那个 EVT 批次下种 4 个 BoardColumn（待测 / 测试中 / 已完结 / 阻塞）+ 8 张工单。FOUND-03、PROD-01~04、Phase 2 看板打开就能拖。
- **D-21:** 种子幂等：启动时按「按 code / username 查 → 存在则跳过，不存在则插入」策略。重启不重复不报错。日志记录「种了 X 条 / 跳过 Y 条」。
- **D-22:** `Product.status` 双状态：`active` / `inactive`。停用后 service 拒绝在该 Product 下创建新批次（返业务错误 `ErrProductInactive`），但存量批次/工单/检验仍可读、报表不过滤 —— 「为什么停」本身是质量证据。
- **D-23:** `Batch.code` 生成规则「产品编号-阶段-序号」如 `PRJ001-EVT-01`，字段允许手填；若手填值存在则用手填的（验全局唯一），否则服务端按序号自增生成。`NCR.code`（如 `NCR-20260808-001`）走同一套 generator 函数复用。

## Canonical References

Downstream agents MUST read these before planning or implementing.

### Project context
- `.planning/PROJECT.md` — 项目定位 / 核心价值 / 约束 / 已锁决策
- `.planning/REQUIREMENTS.md` — 86 项 v1 需求清单（含 FOUND-01~10、PROD-01~04）
- `.planning/STATE.md` — 架构不变量（路由顺序 / DSN pragma / Service 禁 import gin / 扁平附件 / 枚举预留） + 待证缺口
- `.planning/ROADMAP.md` — 7 阶段切分 + Phase 1 成功标准

### Research
- `.planning/research/SUMMARY.md` — 阶段切分 / Phase 1 必须锁定的 10 项架构不变量 / 冒烟测试
- `.planning/research/ARCHITECTURE.md` — 单二进制交付 / 分层意图 / DSN pragma 来源
- `.planning/research/STACK.md` — 技术栈选型 + cgo 排除理由 + 版本矩阵
- `.planning/research/PITFALLS.md` — GORM AutoMigrate SQLite 行为 / Vue 3 拖拽坑
- `.planning/research/FEATURES.md` — 领域术语与制造业语境的取舍

### Authoritative design doc
- `docs/plans/2026-08-08-mfg-test-platform-design.md` — 完整 20+ 实体数据模型 / 目录结构 / 12 模块设计 / 16 人日排期 / 设计说明清单

## Existing Code Insights

### Reusable Assets
（None — 全新仓库，除 CLAUDE.md + 文档外无任何代码）

### Established Patterns
（None yet — Phase 1 是建立模式的第一阶段，所有后续阶段沿用此处定下的目录结构、分层方式、错误约定、信封契约）

### Integration Points
- 后端 → SQLite：DSN 必须含全部 6 项 pragma
- 后端 → 前端：`//go:embed all:web/dist` + `fs.Sub(dist, "web/dist")` 定根；Vue Router 用 `createWebHistory()`；Gin `NoRoute` SPA fallback
- Swagger：`swag init -g cmd/server/main.go -o docs/swagger`，产物 import 进二进制，访问 `/swagger/index.html`
- 前端 dev：Vite proxy `/api` → `:8080`、`/swagger` → `:8080`、`/uploads` → `:8080`

## Specific Ideas

- 功能演示开场动作用 admin 登录 → 看产品列表 → 进入批次 → 看看板 → 看工单 → 进工单详情看到检验数据。这是叙事脊柱。
- 演示切换角色：用登录页的「一键登录 tester」按钮，让评审者当场看到「拖拽按钮消失了」+ 直调 API 返 403，体现双端校验。
- README 必须打印默认账号密码 + 启动方式（`./promgr.exe` / `./promgr`），评审者不必问。

## Deferred Ideas

- **报告模板版本 diff UI**：D-08 已留字段，UI 在 Phase 6 实现（`report_templates` 表的 `parent_id` + `template_hash` 字段就是为这个打底的）
- **报告内嵌图表（PDF/Excel）**：D-09 已留 `charts JSON`，实现在 Phase 6。技术选项待 Phase 6 研究（候选：客户端 ECharts → html2canvas 截图 → 嵌入；或服务端 go-echarts 渲染 SVG）
- **Token refresh / 多设备会话管理**：MVP 不做，已锁（refresh 延后 v2）
- **运行时改权限（admin 改 tester 权限不用重启）**：v1 不做，cache 启动加载
- **物料 DSL 筛选语法（Phase 4）**：本阶段不需要讨论
- **鱼骨图 SVG（Phase 5）**：本阶段不需要讨论

## Planning Confirmations (2026-08-08)

- 依赖锁定稳定兼容线：GORM `v1.25.9`（不使用不存在的 `v1.25.12`）、Pinia `2.3.x`、Vite `6.x`；不追最新 major。
- Phase 1 采用精简 MVP：不加入 ESLint/Prettier、Vitest、godotenv；环境变量使用 Go stdlib，优先 service 层测试。
- handler 使用 `auth.go`/`product.go`/`batch.go` 轻量文件；service 按 auth/product/batch 分包；Swagger 描述中文、Tags 英文；Batch detail 使用真实 COUNT 聚合，空批次返回 0。
- 演示种子保留 admin/tester1/tester2/viewer 与默认密码 `123456`；D-20 的 4 个 `BoardColumn` + 8 个 `TestTask` 在 Phase 1 种入，LTB 物料种子延后 Phase 4。

---
*Phase: 1-Foundation*
*Context gathered: 2026-08-08*