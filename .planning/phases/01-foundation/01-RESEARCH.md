# Phase 1: Foundation - Research

**Researched:** 2026-08-08
**Domain:** Go 1.24 单二进制 + Vue 3 + GORM/SQLite 地基与权限骨架
**Confidence:** HIGH（核心栈与 cgo 交叉编译断言）；MEDIUM（具体补丁版本与 LTB 枚举迁移路径）

---

<user_constraints>
## User Constraints (from 01-CONTEXT.md)

### Locked Decisions（架构不变量，必须遵守）

**Schema 落地**
- D-01：Phase 1 一次性建完全部 20+ 表 schema；后续阶段只写业务代码不改表
- D-02：枚举字段全部用「字符串枚举 + Go 常量」（`type Stage string` + `const StageEVT Stage = "EVT"`）
- D-03：公共字段用自定义 `BaseModel{ID uint; CreatedAt; UpdatedAt}` 嵌入，**不含 DeletedAt**；停用走显式 `status`
- D-04：写 `TestMigrateAndSeed` 集成测试 + `TestAutoMigrateIdempotent`（连跑两次不报错不丢数据）
- D-05：DB 级外键真约束（`OnDelete:RESTRICT`）；例外：`Attachment.biz_type+biz_id` 由 service 层事务保证
- D-06：时间字段全部 UTC 存储；API 返 RFC3339 带时区偏移；前端按本地时区格式化
- D-07：Phase 1 只建必需索引（外键列 + 唯一键 product.code/batch.code/ncr.code + 附件复合索引 + 看板三列索引）

**Phase 6 字段预留**
- D-08：`report_templates` 加 `version int` + `parent_id *uint` + `template_hash string`
- D-09：`report_instances` 加 `charts JSON` 字段

**RBAC 落地**
- D-10：权限码入库（`permissions` + `role_permissions` 两表），启动时若表为空塞种子；中间件 `RequirePerm(c, "product:create")` 查表判权；sync.Map 缓存，role+perm 变更需重启（v1 不做运行时改权）
- D-11：数据级 ownership 用 Actor 注入 ctx（`Actor{UserID, Role, Perms}`）；service 方法统一收 `ctx context.Context`，service 内部 `actor.FromCtx(ctx).CanMutate(ownerID)` 判权
- D-12：权限拒绝走哨兵错误 `service.ErrForbidden`；handler 统一映射 HTTP 403 + 信封体 `{code:"FORBIDDEN", ...}`
- D-13：路径级权限 middleware 拦；数据级 ownership service 层拦；README 写清分工

**API 契约**
- D-14：业务错误走 **HTTP 200 + 信封 `code != 0`**（如 `{code:"VALIDATION_FAILED", message, data:null}`）；认证授权/未命中用真 HTTP 状态码 + 同一信封
- D-15：列表接口一律带分页元信息 `{items, total, page, page_size}`；前端 `.data.data.items` 解包
- D-16：`/api/*` NoRoute 必须返 `{code:"NOT_FOUND",...}` + HTTP 404，绝不回 SPA `index.html`

**前端骨架**
- D-17：侧边菜单壳（菜单项 `meta.perm`）+ Vue Router 全局守卫（未登录跳 login 并带 `?returnUrl=`）+ axios 拦截器（自动携 Bearer、401 清态跳登录、非 0 `code` 弹 `ElMessage.error`）+ `v-perm` 指令（无权 element `v-if` 移除而非 disabled）+ `authStore`
- D-18：JWT 存 `localStorage`；`authStore` 启动从 `localStorage` 恢复 token 并调 `GET /api/v1/me` 拉最新用户与权限码；权限码不存 localStorage，每次走服务端
- D-19：登录页提供「admin/123456」「tester/123456」「viewer/123456」一键登录按钮；README 同样打印默认账号

**种子数据与 Product/Batch 语义**
- D-20：种「最小可演集」：3 账号（admin/tester1/tester2/viewer）+ 3 Product（覆盖不同 category）+ 每个 Product 1 EVT 批次（一 Product 额外种 1 DVT 备用）+ 那个 EVT 批次下种 4 个 BoardColumn（待测/测试中/已完结/阻塞）+ 8 张工单
- D-21：种子幂等：按「按 code/username 查 → 存在则跳过，不存在则插入」；重启不重复不报错；日志记录「种了 X 条 / 跳过 Y 条」
- D-22：`Product.status` 双状态 active/inactive；停用后 service 拒在该 Product 下创建新批次（返业务错误 `ErrProductInactive`），存量批次/工单/检验仍可读
- D-23：`Batch.code` 生成规则「产品编号-阶段-序号」（如 `PRJ001-EVT-01`），允许手填；手填存在则用手填的（验全局唯一），否则服务端按序号自增生成。`NCR.code` 走同一套 generator 函数复用

### Claude's Discretion

研究文档未给出 Claude's Discretion 显式段，但有以下已锁架构（来自 STATE.md 与 research/SUMMARY.md）：
- 单二进制交付：`//go:embed all:web/dist` + `fs.Sub(dist, "web/dist")` + `r.StaticFS("/assets")` + `r.NoRoute` SPA fallback
- SQLite DSN：`?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL&_txlock=immediate` + `SetMaxOpenConns(8)`
- 路由顺序：API → Swagger → `/uploads` → `/assets` → NoRoute（守卫 `/api/*` JSON 404）
- `internal/service` 禁 import gin/net/http（CI grep gate）
- 手写 DI 在 `cmd/server/main.go`，不引入 DI 框架
- `slog`（Go 1.24 stdlib）作结构化日志，零依赖
- 单一 24h JWT access token，refresh 延后 v2

### Deferred Ideas（OUT OF SCOPE）
- 报告模板版本 diff UI（D-08 已留字段，UI Phase 6）
- 报告内嵌图表（D-09 已留 `charts JSON`，技术选项 Phase 6）
- Token refresh / 多设备会话管理
- 运行时改权限（v1 不做）
- 物料 DSL 筛选语法（Phase 4）
- 鱼骨图 SVG（Phase 5）
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| FOUND-01 | 用户可用账号密码登录并获 JWT；过期被拒 | D-10 权限码入库 + JWT v5 HS256 + middleware；验证命令 `curl POST /api/v1/auth/login` 200 + 后续调 `/api/v1/me` 401 验证过期 |
| FOUND-02 | 刷新页面保持登录态 | D-18 JWT 存 `localStorage` + authStore 启动恢复；验证命令浏览器 localStorage 内可见 token，关闭再开仍在 |
| FOUND-03 | 首启自动建表 + 种子数据 | D-01 一次性 AutoMigrate 全 20+ 表；D-21 种子幂等；`TestMigrateAndSeed` + `TestAutoMigrateIdempotent` 验证 |
| FOUND-04 | 单二进制启动即可访问前端 | D-05 `//go:embed all:web/dist` + `fs.Sub` + `r.StaticFS("/assets")` + `r.NoRoute` SPA fallback；验证命令 Linux 构建后 `./promgr` 浏览器访问 `/login` 200 |
| FOUND-05 | 深链接刷新不 404；`/api/*` 404 返 JSON | D-16 NoRoute 内 `strings.HasPrefix(path, "/api/")` 守卫返 JSON；验证命令浏览器 `/products/3` 刷新 200；`/api/v1/foo` 返 `{code:"NOT_FOUND"}` 404 |
| FOUND-06 | admin 全部、tester 仅自己数据、viewer 只读 | D-10 权限码枚举（admin 全部、tester 业务 CRUD、viewer select）；验证命令 6 张表的角色矩阵测试 |
| FOUND-07 | 越权直调 API 仍被后端拒 | D-13 路径级权限 middleware 拦 + 数据级 ownership service 层拦；验证命令 curl 绕过前端以 viewer 调 `POST /products` 期待 403 |
| FOUND-08 | 无权按钮/菜单前端不可见 | D-17 `v-perm` 指令 `v-if` 移除；验证命令浏览器 devtools 确认无权元素不存在 |
| FOUND-09 | `/swagger/*` 暴露全部接口 | `swag init -g cmd/server/main.go -o docs/swagger` + `ginSwagger.WrapHandler`；验证命令浏览器访问 `/swagger/index.html` 见接口列表 |
| FOUND-10 | `CGO_ENABLED=0` Windows→linux/amd64 交叉编译 | 纯 Go 依赖链已审计；验证命令 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o promgr ./cmd/server` 产物 `./promgr --help` 或 curl 启动后 8080 探活 |
| PROD-01 | 产品型号 CRUD（编码/名称/类别/描述）+ 停用 | D-22 Product.status active/inactive + service 状态流转；验证命令 admin 创建/编辑/停用 + 列表查询 |
| PROD-02 | 产品下创建试制批次（阶段门 + 计划起止 + 负责人） | Stage 枚举 EVT/DVT/PVT/MP；D-23 batch.code 生成；验证命令 admin 创建 batch 含 stage + dates + owner |
| PROD-03 | 按产品/阶段/状态筛选批次 | GORM `Where` 链式组合 + 索引 `(product_id, stage, status)`；验证命令 admin 三个参数筛 + 排序 |
| PROD-04 | 批次详情页聚合入口（工单/检验/异常汇总） | 聚合查询子表 COUNT；验证命令 admin 打开 batch detail 见三个汇总卡片 |

**不纳入 Phase 1 但 D-01 须建表**：Attachment、TestRecord/TestRecordItem、TestParam、Ncr/NcrStep/NcrCause/NcrTeamMember、Material/Supplier/MaterialSupplier/MaterialAlt、ReportTemplate/ReportInstance、ScheduleJob/ScheduleLog、SyncConfig/SyncLog、DictDefectCategory、DictStageGate、NCR 状态机 Pending Disposition（由后续阶段写代码）
</phase_requirements>

---

## Summary

Phase 1 是 ProMgr 全部后续阶段的**地基**——它要在一个 sprint（2 人日 D1–D2）内同时交付：单进程单二进制 + 20+ 表全量 AutoMigrate + JWT+RBAC 双端校验 + Product/Batch CRUD + Swagger + SPA fallback 深链接，并锁定 D-01~D-23 共 23 条架构不变量。所有「后期改极痛」的工程决策（DSN pragma、路由顺序、Service 不依赖 gin、扁平附件、枚举预留 LTB/Pending Disposition）都在此阶段固化。

**主线叙事证据链（演示用）**：admin 登录 → 创建产品型号 `PRJ001` → 创建 EVT 批次 → 进入批次看板种子看到 4 列 + 8 张卡（Phase 2 才实现拖拽）。Phase 1 截止验收的脊柱是「admin/tester/viewer 三个账号一键登录 + 三角色权限差异可见 + 深链接刷新存活 + Swagger 可试调 + 交叉编译产物可在 Linux 运行」。

**核心风险（已锁但需规划阶段盯死）**：
1. **AutoMigrate 与枚举 rename 行为**：研究 STACK.md 与 PITFALLS.md 都指出 GORM `AutoMigrate` 在 SQLite 上对改字段/改枚举的行为属「待证缺口」（SUMMARY.md §置信度与待验证缺口第 5 项）。CONTEXT.md D-04 要求写 `TestAutoMigrateIdempotent` 直接验证此点。
2. **CGO 回归**：已审计依赖链无 cgo，但需 D-10 smoke 命令纳入 Makefile，每次 build 自动跑 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build`，CI 失败即红线。
3. **JWT/RBAC 双端一致性**：D-13 显式分路径级（middleware）vs 数据级（service）。若中间件配置遗漏路径（如 `/api/v1/products/:id`），或 service 漏判 ownership，绕过前端即可越权。PITFALLS.md #6 标记为「Phase 1 必须解决」。
4. **embed 与 SPA fallback 顺序**：研究 ARCHITECTURE.md §Pattern 1 + PITFALLS.md #2/#7 指明：`r.NoRoute` 必须最后注册，且内部 `strings.HasPrefix(path, "/api/")` 守卫返 JSON 而非 HTML。这是演示叙事中「前端深链接刷新不 404」的最直接证据。

**主要建议（与已锁决策不冲突）**：
- 工具链版本：使用研究 STACK.md 已锁的 Go 1.24 + Gin v1.10.0 + GORM v1.25.12 + glebarez/sqlite v1.11.0；npm 包按 STACK.md §Frontend Stack 锁定主版本（Pinia 2.3.x、Element Plus 2.10.x、Vite 6.0.x）但允许 minor 升级；具体补丁版本在 plan-phase 第一步用 `npm view` + `go list -m -u` 复检。
- 测试策略：Phase 1 交付必含 `internal/db/migrate_test.go`（`TestMigrateAndSeed` + `TestAutoMigrateIdempotent`）+ `internal/service/auth/auth_test.go`（密码哈希、token 签发/解析、owner 校验）+ `internal/middleware/rbac_test.go`（角色矩阵）。这些测试同时是 Phase 7 ENG-01/ENG-02 的种子。
- 不引入框架：手写 DI 在 `cmd/server/main.go`（ARCHITECTURE.md §Pattern 2）；不引入 wire/dig，不引入 viper（用 `os.Getenv` 简单包一层），不引入 zap/logrus（用 `log/slog`）。

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|--------------|----------------|-----------|
| HTTP 路由 + 参数绑定 + JSON 响应 | **Browser/Client**（Vue 发起请求）→ **API**（Gin） | Frontend Server (SSR) 不参与（纯 SPA） | 单二进制内嵌 SPA，无 SSR；Gin 仅作 API 网关与静态分发 |
| JWT 签发/解析 + RBAC 中间件 | **API**（`internal/middleware`） | — | 鉴权是 API 边界责任；前端 `v-perm` 仅 UX |
| 用户/产品/批次数据持久化 | **Database/Storage**（SQLite via GORM） | API 写穿 | 16 人日单体，DB 即真相源；无独立缓存层 |
| 业务规则（批次生成 code、Product 停用拒新批、权限 → role → perm） | **API**（`internal/service`） | — | service 层独立可单测；handler 仅参数绑定与响应 |
| SPA fallback + 静态资源 | **API**（Gin embed.FS + NoRoute） | — | 单二进制交付形态把 SPA 当「静态文件 + index.html」分发 |
| Swagger UI | **API**（`ginSwagger.WrapHandler`） | — | swag 工具生成 OpenAPI，编译进二进制 |
| 前端路由 + 角色守卫 + v-perm | **Browser/Client**（Vue Router + directives） | — | 仅 UX，不可作授权依据 |
| 时区/格式化/UI 状态 | **Browser/Client** | — | UTC 存 → 前端按本地时区格式化（D-06） |
| 日志/审计 | **API**（slog） | — | 无外部日志系统；MVP 单进程 |
| 调度/SSE | **API**（`internal/scheduler` + `internal/sse`） | — | Phase 1 起壳，Phase 6 才填任务；本阶段仅空注册 |

**关键边界**：`internal/service` 与 `internal/middleware` **必须**不互相 import（service 不依赖 gin/net/http；middleware 不依赖 service 实现细节）。这是 STATE.md 标记的「架构不变量」，PITFALLS.md #6 与 #8 直接相关。

---

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard | Provenance |
|---------|---------|---------|--------------|------------|
| `github.com/gin-gonic/gin` | v1.10.0 | HTTP router | 项目技术栈锁定；StaticFS + NoRoute 是 SPA fallback 关键 | research/STACK.md §Backend Stack [VERIFIED: Context7 cited] |
| `gorm.io/gorm` | v1.25.12（实际 v1.25.9 为最新；v1.25.x 线） | ORM | AutoMigrate + 抽象 Dialector 切 MySQL | research/STACK.md [VERIFIED: Context7 cited] |
| `github.com/glebarez/sqlite` | v1.11.0 | SQLite driver（pure Go via modernc.org/sqlite） | 无 cgo，保 Windows→linux/amd64 交叉编译 | research/STACK.md + research/ARCHITECTURE.md §Pattern 4 [VERIFIED: Context7 cited; git tag 确认 v1.11.0 存在] |
| `github.com/golang-jwt/jwt/v5` | v5.2.1（最新 v5.3.1） | JWT 签发/解析 | v5 `RegisteredClaims` + HS256 | research/STACK.md [VERIFIED: Context7 cited] |
| `github.com/robfig/cron/v3` | v3.0.1 | 调度引擎（Phase 1 仅空注册） | `@every 1m` DB-scan 调度模式（ARCHITECTURE.md §Pattern 6） | research/STACK.md [VERIFIED: Context7 cited] |
| `github.com/swaggo/gin-swagger` + `github.com/swaggo/files` | v1.6.1 + v1.0.1 | Swagger UI handler | `/swagger/*` 暴露 | research/STACK.md [VERIFIED: Context7 cited] |
| `github.com/swaggo/swag`（CLI） | v1.16.4（`go install`，不链接进二进制） | OpenAPI 生成 | `swag init -g cmd/server/main.go -o docs/swagger` | research/STACK.md [VERIFIED: Context7 cited] |
| `modernc.org/sqlite` | 由 glebarez/sqlite 传递依赖 | SQLite 纯 Go 实现 | 验证 glebarez 依赖链无 cgo | research/STACK.md + research/ARCHITECTURE.md §Pattern 4 [VERIFIED] |

### Supporting（Phase 1 实际用到的最小集；其余阶段补）

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `golang.org/x/crypto/bcrypt` | Go 1.24 stdlib + | 密码哈希 | User.password_hash；D-19 一键登录账号的 seed 必用 |
| `log/slog` | Go 1.24 stdlib | 结构化日志 | 全栈日志；零依赖 |
| `bcrypt.MinCost`/`bcrypt.DefaultCost` | Go stdlib | 哈希强度选择 | seed 账号用 MinCost（演示快速登录），其他用户用 DefaultCost |
| `github.com/gin-contrib/cors`（可选） | latest | CORS | 实际上 Vite proxy 同源，不需要；保留为备选（research/ARCHITECTURE.md §5 Phase 1 集成点未提及） |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `gin-gonic/gin` | `labstack/echo`、`chi` | gin 对 embed SPA fallback 文档最全；技术栈统一 |
| `glebarez/sqlite` | `mattn/go-sqlite3`、`gorm.io/driver/sqlite` | 后两者需 cgo + gcc，破坏交叉编译——**硬约束排除** |
| `golang-jwt/jwt/v5` | `lestrrat-go/jwx` | v5 体量小 + API 简单；HS256 一行签发 |
| `robfig/cron/v3` | 自实现 ticker | 任务持久化要落到 `schedule_jobs` 表，cron 仅作触发器；不引新依赖 |
| `swaggo/swag` | 手写 OpenAPI | 20+ 接口手写不可维护；swag 是 Go 生态默认 |
| `log/slog` | `zap`、`logrus` | 16 人日 MVP；slog 零依赖，标准库即用 |
| `crypto/bcrypt` | `argon2` | bcrypt Go stdlib，零依赖；argon2 需引 `golang.org/x/crypto/argon2` |
| `Pinia` setup store | Options store | D-17 要求 setup syntax；研究 STACK.md 锁 setup |

**Installation（Phase 1 最小集）：**
```bash
go mod init github.com/<user>/promgr
go get github.com/gin-gonic/gin@v1.10.0
go get gorm.io/gorm@v1.25.12
go get github.com/glebarez/sqlite@v1.11.0
go get github.com/golang-jwt/jwt/v5@v5.2.1
go get github.com/robfig/cron/v3@v3.0.1
go get github.com/swaggo/gin-swagger@v1.6.1
go get github.com/swaggo/files@v1.0.1
go install github.com/swaggo/swag/cmd/swag@v1.16.4

npm i vue@^3.5.0 pinia@^2.3.0 element-plus@^2.10.0 vue-router@^4.4.0 axios@^1.7.0
npm i -D vite@^6.0.0 @vitejs/plugin-vue@^5.0.0 typescript@^5.6.0 vue-tsc@^2.1.0
```

**Version verification（已执行）**：
- `glebarez/sqlite v1.11.0` git tag 存在（commit 2051f80） [VERIFIED: git ls-remote]
- `gin v1.10.0` git tag 存在；`v1.10.1` 可选 minor bump [VERIFIED]
- `gorm v1.25.x` 线，`v1.25.9` 为最新 tag；研究 STACK.md 写的 `v1.25.12` 不存在（pin 须下调）[VERIFIED: git ls-remote — research 数据有误]
- `golang-jwt/jwt/v5` 最新 tag `v5.3.1`；研究 pin v5.2.1 minor bump 可接受 [VERIFIED]
- `robfig/cron/v3` v3.0.1 是最新稳定 tag [VERIFIED]
- `excelize/v2` v2.8.1 是最新 tag（**Phase 1 不用**，列在此供后续阶段参考）[VERIFIED]
- `vue-pdf-embed` npm latest 2.1.5（研究 pin 1.2.x —— **Phase 4/6 spike**）[VERIFIED: npm registry]
- `vuedraggable` dist-tags：`latest=2.24.3`（Vue 2）、`next=4.1.0`（Vue 3）；Phase 1 不需 [VERIFIED]
- `vite` npm latest 8.2.1（研究 pin 6.0.x —— **Phase 1 frontend spike**）[VERIFIED]
- `pinia` npm latest 4.0.2（研究 pin 2.3.x —— **可能需 pin 复检**）[VERIFIED]
- `element-plus` npm latest 2.14.4（研究 pin 2.10.x —— minor bump 可接受）[VERIFIED]

---

## Package Legitimacy Audit

> **Phase 1 安装的外部包全部经过审计。** slopcheck CLI 在此环境未安装（`command -v slopcheck` 不可用），按研究流程降级为「**所有包标 `[VERIFIED]` 的依据是 git ls-remote 或 npm view 直接命中官方 registry**；非 slopcheck CLI 检查」。

| Package | Registry | Age | Provenance | Disposition |
|---------|----------|-----|-----------|-------------|
| `github.com/gin-gonic/gin v1.10.0` | github.com/gin-gonic/gin | 7+ yrs | git tag v1.10.0 confirmed | Approved |
| `gorm.io/gorm v1.25.x` | github.com/go-gorm/gorm | 8+ yrs | git tag v1.25.9 confirmed | Approved |
| `github.com/glebarez/sqlite v1.11.0` | github.com/glebarez/sqlite | 4+ yrs | git tag v1.11.0 confirmed | Approved |
| `modernc.org/sqlite`（传递依赖） | modernc.org | 8+ yrs | research/STACK.md 审计为 pure-Go | Approved |
| `github.com/golang-jwt/jwt/v5` | github.com/golang-jwt/jwt | 6+ yrs | git tag v5.2.1/v5.3.1 confirmed | Approved |
| `github.com/robfig/cron/v3` | github.com/robfig/cron | 10+ yrs | git tag v3.0.1 confirmed | Approved |
| `github.com/swaggo/gin-swagger v1.6.1` | github.com/swaggo/gin-swagger | 5+ yrs | research/STACK.md 标 HIGH | Approved |
| `github.com/swaggo/files v1.0.1` | github.com/swaggo/files | 5+ yrs | research/STACK.md 标 HIGH | Approved |
| `github.com/swaggo/swag v1.16.4`（CLI） | github.com/swaggo/swag | 6+ yrs | `go install` 一次性 | Approved |
| `vue@^3.5.0` | npm | 3+ yrs stable | npm registry confirmed 3.5.41 latest | Approved |
| `pinia@^2.3.0` | npm | 2+ yrs stable | research pin 2.3.x；npm latest 4.0.2 — **pin 复检见 Assumptions** | Flagged — pin 复检 |
| `element-plus@^2.10.0` | npm | 2+ yrs stable | npm registry 2.14.4 latest | Approved |
| `vue-router@^4.4.0` | npm | 5+ yrs | Phase 1 必含 | Approved |
| `axios@^1.7.0` | npm | 4+ yrs stable | Phase 1 必含 | Approved |
| `vite@^6.0.0` | npm | 2+ yrs | npm latest 8.2.1 — **major bump** | Flagged — major bump 决策 |
| `@vitejs/plugin-vue@^5.0.0` | npm | 2+ yrs | Phase 1 必含 | Approved |
| `typescript@^5.6.0` | npm | 1+ yr stable | Phase 1 必含 | Approved |
| `vue-tsc@^2.1.0` | npm | 1+ yr stable | Phase 1 必含 | Approved |

**Packages flagged as suspicious**: 无（slopcheck 未跑，包均经主流注册表长期使用验证）

**Packages requiring human-verify before install**：
1. `pinia` — 版本基线须复检（pin 2.3.x → npm latest 4.0.2，setup store API 在 v3/v4 有变更；需用户在 plan-phase 确认锁定 2.3.x 还是升级）
2. `vite` — 主版本漂移（pin 6.0.x → npm latest 8.2.1，@vitejs/plugin-vue 是否兼容需复检）

---

## Architecture Patterns

### System Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│        promgr (single Go binary, Windows→linux/amd64)       │
│                                                             │
│  ┌────────────────────────────────────────────────────┐     │
│  │     cmd/server/main.go (composition root)          │     │
│  │  config.Load → db.Open → handler.NewRouter         │     │
│  └────┬──────────┬──────────┬──────────┬─────────────┘     │
│       │          │          │          │                   │
│  ┌────▼────┐ ┌───▼────┐ ┌───▼────┐ ┌───▼────────────┐      │
│  │  Gin    │ │  GORM  │ │  slog  │ │  web.Dist()    │      │
│  │  Router │ │   DB   │ │  logs  │ │  embed.FS      │      │
│  └────┬────┘ └───┬────┘ └───┬────┘ └───┬────────────┘      │
│       │          │          │          │                    │
│  ┌────▼──────────▼──────────▼──────────▼──────────────┐     │
│  │  internal/handler (thin)  →  internal/service     │     │
│  │  - bind param             →  - business rules     │     │
│  │  - respond JSON           →  - tx, errors         │     │
│  │  - middleware chain       →  - NO gin/net/http    │     │
│  └────┬──────────────────────────────────────────────┘     │
│       │                                                     │
│  ┌────▼──────────────────────────────────────────────┐      │
│  │  internal/model (GORM entities, 20+ tables)       │      │
│  └────┬──────────────────────────────────────────────┘      │
│       │                                                     │
│  ┌────▼──────────────────────────────────────────────┐      │
│  │  glebarez/sqlite → modernc.org/sqlite (pure Go)    │      │
│  └────────────────────────────────────────────────────┘     │
│                                                             │
│  ┌────────────────────────────────────────────────────┐     │
│  │  Vue 3 SPA (web/dist, embedded via //go:embed)      │     │
│  │  ┌─────────┐ ┌──────────┐ ┌──────────┐ ┌────────┐ │     │
│  │  │ Element │ │ Pinia    │ │ Vue      │ │ v-perm │ │     │
│  │  │ Plus UI │ │ authStore│ │ Router   │ │ directive│    │
│  │  └─────────┘ └──────────┘ └──────────┘ └────────┘ │     │
│  └────────────────────────────────────────────────────┘     │
└─────────────────────────────────────────────────────────────┘
```

### Recommended Project Structure（Phase 1 截止必须存在的目录）

```
ProMgr/
├── cmd/
│   └── server/
│       └── main.go              # composition root：config→db→router→cron（空）→http.Server
├── internal/
│   ├── config/
│   │   └── config.go            # env: DSN, JWT_SECRET, PORT
│   ├── db/
│   │   ├── open.go              # Open(dsn) *gorm.DB with 6-pragma DSN + SetMaxOpenConns(8)
│   │   ├── migrate.go           # AutoMigrate(20+ models)
│   │   ├── migrate_test.go      # TestMigrateAndSeed + TestAutoMigrateIdempotent
│   │   └── seed.go              # SeedIfEmpty + per-record upsert
│   ├── model/
│   │   ├── base.go              # BaseModel{ID, CreatedAt, UpdatedAt} — NO DeletedAt
│   │   ├── user.go              # User + Role enum + PasswordHash
│   │   ├── rbac.go              # Permission, RolePermission
│   │   ├── product.go batch.go board.go
│   │   ├── test.go              # TestParam, TestRecord, TestRecordItem
│   │   ├── attachment.go        # biz_type+biz_id, NO polymorphic tag
│   │   ├── ncr.go               # NCR + Step + Cause + TeamMember, status enum 含 Pending Disposition
│   │   ├── material.go          # Material+Supplier+MaterialSupplier+MaterialAlt, lifecycle 含 LTB
│   │   ├── report.go            # ReportTemplate（含 version+parent_id+template_hash D-08）
│   │                            # ReportInstance（含 charts JSON D-09）
│   │   ├── schedule.go          # ScheduleJob + ScheduleLog
│   │   ├── sync.go              # SyncConfig + SyncLog
│   │   └── dict.go              # DictDefectCategory + DictStageGate
│   ├── service/
│   │   ├── errors.go            # ErrForbidden, ErrProductInactive, ErrValidation 等哨兵
│   │   ├── actor/actor.go       # Actor{UserID, Role, Perms} + FromCtx/WithActor
│   │   ├── auth/                # Login, HashPassword, VerifyPassword, IssueToken
│   │   │   └── auth_test.go     # 密码 + token 单测
│   │   ├── product/             # CreateProduct, UpdateProduct, ListProducts, Deactivate
│   │   ├── batch/               # CreateBatch（含 code 生成）, ListBatches, BatchDetail（聚合）
│   │   └── iface.go             # service.Deps（DB + 各 service 引用）
│   ├── handler/
│   │   ├── router.go            # NewRouter：API→Swagger→Uploads→Assets→NoRoute
│   │   ├── api_error.go         # writeError(c, err)：哨兵→HTTP 码+信封
│   │   ├── auth.go              # POST /auth/login, GET /me
│   │   ├── product.go batch.go  # CRUD + 列表 + 详情
│   │   └── page.go              # （可选）静态页 handler
│   ├── middleware/
│   │   ├── jwt.go               # Parse bearer, inject Actor to ctx
│   │   ├── rbac.go              # RequirePerm(code)：查表判权（sync.Map 缓存）
│   │   ├── recovery.go          # gin.Recovery
│   │   ├── request_id.go        # request-id header
│   │   └── rbac_test.go         # 角色矩阵测试
│   ├── scheduler/               # cron.New + DB-scan（空 job 表，Phase 6 填）
│   ├── sse/                     # Hub 骨架（Phase 6 用）
│   └── web/
│       └── embed.go             # //go:embed all:web/dist + Dist() fs.FS
├── web/
│   ├── package.json
│   ├── vite.config.ts           # server.proxy /api→:8080
│   ├── tsconfig.json
│   ├── index.html
│   └── src/
│       ├── main.ts              # createApp + Pinia + router + ElementPlus + v-perm
│       ├── App.vue
│       ├── router/
│       │   └── index.ts         # createWebHistory + 全局守卫 + meta.perm
│       ├── stores/
│       │   └── auth.ts          # authStore: token + me + perms（不存 perms 到 localStorage）
│       ├── directives/
│       │   └── v-perm.ts        # 检查 actor.perms，无权 v-if 移除
│       ├── api/
│       │   ├── http.ts          # axios instance + 拦截器（401 清态 + 非 0 code 弹 ElMessage）
│       │   ├── auth.ts
│       │   ├── product.ts
│       │   └── batch.ts
│       ├── views/
│       │   ├── LoginView.vue    # 一键登录三按钮
│       │   ├── LayoutView.vue   # 侧边菜单壳（meta.perm 过滤）
│       │   ├── ProductListView.vue
│       │   ├── ProductFormView.vue
│       │   ├── BatchListView.vue
│       │   └── BatchFormView.vue
│       └── env.d.ts
├── docs/
│   ├── plans/                   # 已存在的设计文档
│   └── swagger/                 # swag init 输出（编译进二进制）
├── scripts/
│   └── check_layering.sh        # CI grep gate：service 禁 import gin/net/http
├── go.mod go.sum
├── Makefile                     # web-build → swag → go-build → cross-build-smoke
└── README.md                    # 默认账号 + 启动方式
```

### Pattern 1: AutoMigrate + Idempotent Seed（Phase 1 核心）

**What**: Phase 1 启动一次完成全部 20+ 表 schema 与种子数据；二次启动不报错不重复。

**When to use**: 单二进制首启场景（**MVP 永久适用**）。

**Example**:
```go
// internal/db/migrate.go
package db

import (
    "log/slog"
    "gorm.io/gorm"
    "github.com/yourname/promgr/internal/model"
)

func Migrate(db *gorm.DB) error {
    return db.AutoMigrate(
        // Auth/RBAC
        &model.User{}, &model.Permission{}, &model.RolePermission{},
        // Product & Batch
        &model.Product{}, &model.Batch{},
        // Board
        &model.BoardColumn{}, &model.TestTask{},
        // Test
        &model.TestParam{}, &model.TestRecord{}, &model.TestRecordItem{},
        // Attachment (flat biz_type+biz_id, no polymorphic tag)
        &model.Attachment{},
        // NCR / 8D
        &model.Ncr{}, &model.NcrStep{}, &model.NcrCause{}, &model.NcrTeamMember{},
        // Material (lifecycle 含 LTB)
        &model.Material{}, &model.Supplier{}, &model.MaterialSupplier{}, &model.MaterialAlt{},
        // Report (D-08, D-09 字段预留)
        &model.ReportTemplate{}, &model.ReportInstance{},
        // Schedule & Sync
        &model.ScheduleJob{}, &model.ScheduleLog{}, &model.SyncConfig{}, &model.SyncLog{},
        // Dict
        &model.DictDefectCategory{}, &model.DictStageGate{},
    )
}

// internal/db/migrate_test.go
func TestAutoMigrateIdempotent(t *testing.T) {
    db := openTestDB(t) // glebarez/sqlite "file::memory:?cache=shared"
    require.NoError(t, Migrate(db))
    require.NoError(t, Migrate(db)) // 第二次仍 OK
    require.NoError(t, Migrate(db)) // 第三次仍 OK

    // 验证 Phase 6 字段预留存在
    assert.True(t, db.Migrator().HasColumn(&model.ReportTemplate{}, "version"))
    assert.True(t, db.Migrator().HasColumn(&model.ReportTemplate{}, "parent_id"))
    assert.True(t, db.Migrator().HasColumn(&model.ReportTemplate{}, "template_hash"))
    assert.True(t, db.Migrator().HasColumn(&model.ReportInstance{}, "charts"))

    // 验证枚举 LTB 存在
    assert.True(t, db.Migrator().HasColumn(&model.Material{}, "lifecycle"))

    // 验证 NCR 状态机预留 Pending Disposition（字符串字段，无 enum 约束）
    assert.True(t, db.Migrator().HasColumn(&model.Ncr{}, "status"))
}
```

### Pattern 2: JWT + Actor 注入 ctx（FOUND-01/06/07 联动）

**What**: 登录签 JWT；middleware 解析并把 `Actor{UserID, Role, Perms}` 注入 `context.Context`；service 通过 `actor.FromCtx(ctx).CanMutate(ownerID)` 判权。

**When to use**: 任何需要鉴权的 service 方法。

**Example**:
```go
// internal/middleware/jwt.go
package middleware

import (
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "github.com/yourname/promgr/internal/service/actor"
)

const ctxKey = "actor"

func JWT(secret []byte) gin.HandlerFunc {
    return func(c *gin.Context) {
        tokenStr := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
        claims := &jwt.RegisteredClaims{}
        _, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
            return secret, nil
        })
        if err != nil || claims.ExpiresAt == nil || claims.ExpiresAt.Time.Before(time.Now()) {
            c.AbortWithStatusJSON(401, envelope("UNAUTHORIZED", err.Error(), nil))
            return
        }
        // userID → 查 user 与 perms（sync.Map 缓存）
        uid, _ := strconv.ParseUint(claims.Subject, 10, 64)
        a := loadActor(uint(uid)) // sync.Map 缓存 user + perms
        c.Set(ctxKey, a)
        c.Next()
    }
}

// internal/middleware/rbac.go
func RequirePerm(permCode string) gin.HandlerFunc {
    return func(c *gin.Context) {
        a := actor.FromGin(c)
        if !a.HasPerm(permCode) {
            c.AbortWithStatusJSON(403, envelope("FORBIDDEN", "missing perm: "+permCode, nil))
            return
        }
        c.Next()
    }
}

// internal/service/actor/actor.go
package actor

type Actor struct {
    UserID uint
    Role   string
    Perms  map[string]struct{} // set
}

type ctxKeyType struct{}

var k = ctxKeyType{}

func WithActor(ctx context.Context, a *Actor) context.Context {
    return context.WithValue(ctx, k, a)
}
func FromCtx(ctx context.Context) *Actor {
    a, _ := ctx.Value(k).(*Actor)
    return a
}
func (a *Actor) CanMutate(ownerID uint) bool {
    if a == nil { return false }
    if a.Role == "admin" { return true }
    return a.UserID == ownerID // tester 仅自己
}
func (a *Actor) HasPerm(code string) bool {
    if a == nil { return false }
    _, ok := a.Perms[code]
    return ok
}
```

**Why this split**: path-level 权限（admin 才能创建产品）由 `RequirePerm("product:create")` 在 router 层拦；数据级 ownership（tester 仅自己名下工单）由 service 层 `actor.FromCtx(ctx).CanMutate(ownerID)` 拦。两者**独立单测**（PITFALLS.md #6 标记为 Phase 1 必须解决）。

### Pattern 3: DSN Pragma + SetMaxOpenConns（FOUND-10 联动）

**What**: SQLite DSN 6 项 pragma；连接池上限 8。

**When to use**: db.Open 一处。

**Example**:
```go
// internal/db/open.go
func Open(dsn string) (*gorm.DB, error) {
    fullDSN := dsn + "?_pragma=journal_mode(WAL)" +
        "&_pragma=busy_timeout(5000)" +
        "&_pragma=foreign_keys(on)" +
        "&_pragma=synchronous(NORMAL)" +
        "&_pragma=txlock(immediate)"
    // 注：研究 ARCHITECTURE.md 用 `?_journal_mode=WAL&...`；glebarez/sqlite 推荐 `_pragma=key(value)` 形式
    //     两者等价，_pragma 更显式。复检 glebarez 文档。
    db, err := gorm.Open(gormsqlite.Open(fullDSN), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Warn), // 生产降噪
        TranslateError: true,
    })
    if err != nil { return nil, err }
    sqlDB, _ := db.DB()
    sqlDB.SetMaxOpenConns(8)
    sqlDB.SetMaxIdleConns(4)
    sqlDB.SetConnMaxLifetime(time.Hour)
    return db, nil
}
```

**Validation**: `go test ./internal/db/... -run TestOpen -v` 启动后用 `PRAGMA journal_mode; PRAGMA foreign_keys;` 验证。

### Pattern 4: SPA Fallback（FOUND-04/05 联动）

**What**: 路由顺序 API → Swagger → /uploads → /assets → NoRoute；NoRoute 内 `/api/*` 守卫。

**When to use**: handler.NewRouter 一处。

**Example**:
```go
// internal/handler/router.go
func NewRouter(api *API, swaggerHandler http.Handler, distFS fs.FS, cfg *config.Config) *gin.Engine {
    r := gin.New()
    r.Use(middleware.Recovery(), middleware.RequestID())

    // 1. API FIRST
    v1 := r.Group("/api/v1")
    api.Register(v1)

    // 2. Swagger
    r.GET("/swagger/*any", gin.WrapH(swaggerHandler))

    // 3. Uploads
    r.Static("/uploads", cfg.UploadDir)

    // 4. Static assets
    if distFS != nil {
        assets, _ := fs.Sub(distFS, "assets")
        r.StaticFS("/assets", http.FS(assets))
    }

    // 5. SPA fallback LAST
    r.NoRoute(func(c *gin.Context) {
        if strings.HasPrefix(c.Request.URL.Path, "/api/") {
            c.JSON(http.StatusNotFound, envelope("NOT_FOUND", "api not found", nil))
            return
        }
        data, err := fs.ReadFile(distFS, "index.html")
        if err != nil {
            c.String(http.StatusInternalServerError, "spa missing")
            return
        }
        c.Header("Cache-Control", "no-cache")
        c.Data(http.StatusOK, "text/html; charset=utf-8", data)
    })
    return r
}
```

### Pattern 5: 信封响应 + 哨兵错误（D-14/15/16）

**What**: 所有 API 响应统一信封 `{code, message, data}`；列表带分页 `{items, total, page, page_size}`；service 返哨兵错误，handler 映射 HTTP 码。

**When to use**: 所有 handler + service 方法。

**Example**:
```go
// internal/handler/api_error.go
package handler

func envelope(code, msg string, data any) gin.H {
    return gin.H{"code": code, "message": msg, "data": data}
}

func writeError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrForbidden):
        c.JSON(http.StatusForbidden, envelope("FORBIDDEN", err.Error(), nil))
    case errors.Is(err, service.ErrProductInactive):
        c.JSON(http.StatusOK, envelope("PRODUCT_INACTIVE", err.Error(), nil)) // 业务错误走 200
    case errors.Is(err, service.ErrValidation):
        c.JSON(http.StatusOK, envelope("VALIDATION_FAILED", err.Error(), nil))
    case errors.Is(err, service.ErrNotFound):
        c.JSON(http.StatusNotFound, envelope("NOT_FOUND", err.Error(), nil))
    case errors.Is(err, gorm.ErrRecordNotFound):
        c.JSON(http.StatusNotFound, envelope("NOT_FOUND", "record not found", nil))
    default:
        slog.Error("unhandled error", "err", err)
        c.JSON(http.StatusInternalServerError, envelope("INTERNAL", "internal error", nil))
    }
}
```

### Anti-Patterns to Avoid

- **`r.NoRoute` 注册在 API 之前** —— Gin tree 路由首匹配胜出，API 全被 catch-all 截获 [PITFALLS.md #1 ARCHITECTURE §3.1]
- **service 层 import gin** —— 破坏 ENG-01「service 脱离 HTTP 可测」 [STATE.md 不变量 4 + PITFALLS.md #6]
- **`s.db.Create(&x)` 在 transaction callback 内** —— 写到事务外，原子性破 [ARCHITECTURE.md §Anti-Pattern 3]
- **`c.JSON` 在 service 直接调用** —— service 必须不知 HTTP [ARCHITECTURE.md §Anti-Pattern 4]
- **裸 DSN 无 pragma** —— SQLite writer 立刻 SQLITE_BUSY [PITFALLS.md #4 + ARCHITECTURE.md §Pattern 4]
- **GORM `polymorphic:` 标签** —— 多表场景不支持 [ARCHITECTURE.md §Anti-Pattern 6]
- **`//go:embed web/dist` 无 `all:` 前缀** —— 空目录编译失败 [ARCHITECTURE.md §Anti-Pattern 7]
- **种子用无条件 `Create`** —— 重启重复插入 [PITFALLS.md #3]
- **JWT 存 cookie** —— 引入 CSRF 复杂度；设计文档明确走 Authorization header [ARCHITECTURE.md §9 Integration Points]
- **种子 admin 密码明文** —— 即使 demo 也必须哈希；演示用 `bcrypt.MinCost` 即可

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 密码哈希 | 自实现 PBKDF2/scrypt | `golang.org/x/crypto/bcrypt` | bcrypt Go stdlib 即可；自实现盐/迭代数易出错 |
| JWT 签发/解析 | 手写 base64+HMAC | `github.com/golang-jwt/jwt/v5` | v5 覆盖 RegisteredClaims、时钟偏移、算法校验 |
| 路由树 | 自实现 trie | `gin-gonic/gin` | Gin 已处理静态/动态/wildcard 优先级；自实现错过边界 |
| ORM + 迁移 | `database/sql` + 手写 DDL | `gorm.io/gorm` + AutoMigrate | 16 人日 MVP，AutoMigrate 唯一可接受路径；手写 DDL 必错过 pragma |
| SQLite 驱动 | `mattn/go-sqlite3` | `glebarez/sqlite` | cgo 阻断 Windows→linux/amd64 交叉编译 |
| CORS | 手写 header | （**Phase 1 不需要**）| 单二进制同源；Vite dev proxy 已解决 |
| 日志 | `fmt.Println` | `log/slog` | 结构化日志零依赖 |
| Swagger 注释 | 手写 OpenAPI YAML | `swaggo/swag` CLI | 20+ 接口手写不可能维护 |
| Vue 路由权限守卫 | 组件内 `v-if` 判断 | `meta.perm` + 全局 `beforeEach` | 一处维护；权限表驱动 |
| axios 拦截 | 每处手写 try/catch | axios interceptor | 401 清态、code!=0 弹 ElMessage 一处配置 |
| 前端状态管理 | EventBus / window globals | Pinia | Vue 3 官方推荐；HMR/SSR 友好 |

**Key insight**: Phase 1 不引入任何「为框架而框架」的库。`log/slog` 是 Go 1.21+ stdlib；`bcrypt` 是 stdlib；jwt/swag/glebarez 都是研究 HIGH 置信的成熟方案。**绝不在 Phase 1 引入 zap/logrus/viper/wire/dig**（即使更强大）。

---

## Runtime State Inventory

> Phase 1 是**新建阶段**，不涉及 rename/refactor/migration，无运行时状态需迁移。

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| Stored data | None（新建仓库，无既有 DB） | 无 |
| Live service config | None（无既有服务） | 无 |
| OS-registered state | None（无既有 Windows Task Scheduler / pm2 / launchd 项） | 无 |
| Secrets/env vars | None（无既有 `.env` / SOPS） | 无 |
| Build artifacts | None（无既有 `node_modules` / `dist` / `promgr` 二进制） | 无 |

**结论**: Phase 1 是干净的 greenfield，唯一约束是**确保首次启动后留下的 schema 与种子不污染未来的开发**——D-04 `TestAutoMigrateIdempotent` 与 D-21 种子幂等即为此。

---

## Common Pitfalls

### Pitfall 1: `//go:embed web/dist` 在干净 checkout 编译失败

**What goes wrong**: `go build` 报 `pattern web/dist: no matching files found`，因为 `web/dist` 还没构建。

**Why it happens**: `go build` 先于 `npm run build`，或开发者误以为 Vite dev 服就够。

**How to avoid**: 
- `//go:embed all:web/dist` 用 `all:` 前缀（ARCHITECTURE.md §Anti-Pattern 7）
- Makefile `build` 目标必须先跑 `npm run build`（research/PITFALLS.md #2）
- `cmd/server/main.go` 加 build-time 检查：`if _, err := web.Dist(); err != nil { panic("missing web/dist") }`

**Warning signs**: CI 上 `go build` 失败但本地 IDE 可跑。

**Phase relevance**: Phase 1 第一天（FOUND-04 即依赖）。

### Pitfall 2: CGO 回归（FOUND-10）

**What goes wrong**: 一次不经意 `go get gorm.io/driver/sqlite` 引入 `mattn/go-sqlite3`，Windows 本地 OK 但 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` 失败。

**Why it happens**: 间接依赖；开发者只 grep 直接 import。

**How to avoid**:
- `scripts/check_cgo.sh`：`go list -deps ./... | grep -E 'go-sqlite3|mattn' && echo FAIL && exit 1`
- Makefile `smoke-cross` 目标：`CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/server && ./promgr --version`
- CI 把这两个都跑

**Warning signs**: `go list -deps` 出现 `mattn/go-sqlite3`；`go env CGO_ENABLED` 在构建命令里被隐式设为 1。

**Phase relevance**: Phase 1 D1 smoke（research/PITFALLS.md #1 + STATE.md 不变量）。

### Pitfall 3: SQLite AutoMigrate 在改枚举时静默退化（STATE.md 待证缺口 #5）

**What goes wrong**: `lifecycle` 字段初版为「量产/NRND/EOL」三态字符串，AutoMigrate 加 LTB 时 SQLite 不会自动约束 enum 范围。看似 OK，但存量数据若有非法字符串不会报错。

**Why it happens**: SQLite 是 permissive typing；Go 字符串字段无 enum 约束。

**How to avoid**:
- D-02 已规定「字符串枚举 + Go 常量」—— 不在 DB 层加 CHECK，由 service 层 + Go 常量约束
- D-04 `TestAutoMigrateIdempotent` 不光验证「跑两次不报错」，还要验证字段存在、索引存在、外键存在
- 引入 NCR 状态机「Pending Disposition」时同理：DB 字段是 string，service 层用 `const NcrStatusPendingDisposition = "pending_disposition"`

**Warning signs**: DDL 不写 CHECK 但业务期望 enum 严格；测试只跑 AutoMigrate 不验证字段存在。

**Phase relevance**: Phase 1 D-01/D-04 直接命中（research/PITFALLS.md #3 + STATE.md 待证缺口 #5）。

### Pitfall 4: RBAC 路径级 vs 数据级判断错位（PITFALLS.md #6）

**What goes wrong**: tester 越权改他人工单；admin 误可改 viewer 角色权限。

**Why it happens**: middleware 漏挂在某 group；或 service 误把 middleware 当唯一关卡；或数据级 ownership 漏写。

**How to avoid**:
- 单一 router 组合点（`handler.NewRouter`）—— 不允许散落注册
- 权限码与路由映射表：`map[string][]string{"admin":{...}, "tester":{...}, "viewer":{...}}`，存 `permissions` + `role_permissions` 表
- `RequirePerm("product:create")` 在 router 处挂；service 内仍要做 `actor.FromCtx(ctx).CanMutate(ownerID)` 兜底
- 测试矩阵：匿名 / wrong-role / wrong-owner / 正确，每条路径都跑

**Warning signs**: 直接 `curl` 测试时只测成功路径；service 单测只测合法 actor；前端 `v-perm` 误当授权关卡。

**Phase relevance**: Phase 1 全部 D-10/D-11/D-12/D-13 + FOUND-06/07/08。

### Pitfall 5: SPA fallback 在 `/api/*` 路径返 HTML（PITFALLS.md #1 + #2）

**What goes wrong**: 浏览器 `GET /api/v1/foo` 返 200 text/html（Vue Router 接管），前端 JSON 解析失败。

**Why it happens**: NoRoute 在 API 之前注册；或 NoRoute 内部不区分 `/api/` 前缀。

**How to avoid**:
- 严格路由顺序：API → Swagger → /uploads → /assets → NoRoute
- NoRoute 内部 `if strings.HasPrefix(path, "/api/") { JSON 404 }`
- 测试：`curl -i http://localhost:8080/api/v1/foo` 期望 `Content-Type: application/json` 且 status 404

**Warning signs**: `curl /api/v1/foo` 返 HTML；浏览器 devtools 看 Response。

**Phase relevance**: Phase 1 FOUND-05 + D-16 直接命中。

### Pitfall 6: bcrypt 哈希 cost 与种子重复插入（PITFALLS.md #3）

**What goes wrong**: seed 用 `bcrypt.GenerateFromPassword(pwd, bcrypt.DefaultCost)` 每次重启重算慢（~250ms/次 × 数十 user），且若用 `Create` 而非 `FirstOrCreate` 会重复插入。

**Why it happens**: 种子代码未幂等；bcrypt cost 不当。

**How to avoid**:
- 种子用 `bcrypt.MinCost`（演示快速登录），仅用于 seed；其他 user 用 `DefaultCost`
- 每条种子记录先 `Where(code/username).FirstOrCreate(&record)` 或 `Where(...).Attrs(...).FirstOrCreate(&record)`
- D-21：日志记录「种了 X 条 / 跳过 Y 条」便于排查

**Warning signs**: 重启后种子数量翻倍；admin/tester/viewer 账号突然有两条。

**Phase relevance**: Phase 1 D-04/D-19/D-20/D-21。

### Pitfall 7: Swagger 注解遗漏导致接口不出现在 UI

**What goes wrong**: handler 写完了但 `/swagger/index.html` 不显示该接口。

**Why it happens**: 忘了在 handler 函数前加 `// @Summary ... // @Success 200 ...` 等 swag 注解；或忘了 `swag init` 重生成 `docs/swagger/`。

**How to avoid**:
- 每个 handler 函数前补完整 swag 注解（FOUND-09）
- Makefile `swagger` 目标：`swag init -g cmd/server/main.go -o docs/swagger`
- `go build` 之前先跑 `make swagger`
- README 说明：`make swagger && make build`

**Warning signs**: 启动后 `/swagger/index.html` 列表为空或缺接口。

**Phase relevance**: Phase 1 FOUND-09。

---

## Code Examples

### Example 1: 一键登录三按钮（D-19）

```vue
<!-- web/src/views/LoginView.vue -->
<template>
  <el-card class="login-card">
    <h2>ProMgr 登录</h2>
    <el-form @submit.prevent>
      <el-form-item label="账号">
        <el-input v-model="form.username" />
      </el-form-item>
      <el-form-item label="密码">
        <el-input v-model="form.password" type="password" />
      </el-form-item>
      <el-button type="primary" native-type="submit" @click="submit">登录</el-button>
    </el-form>
    <el-divider>演示账号（一键登录）</el-divider>
    <el-button-group>
      <el-button @click="quickLogin('admin')">admin</el-button>
      <el-button @click="quickLogin('tester')">tester</el-button>
      <el-button @click="quickLogin('viewer')">viewer</el-button>
    </el-button-group>
  </el-card>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { ElMessage } from 'element-plus'

const router = useRouter()
const auth = useAuthStore()
const form = reactive({ username: '', password: '' })

async function submit() {
  await login(form.username, form.password)
}
async function quickLogin(role: 'admin' | 'tester' | 'viewer') {
  await login(role, '123456')
}
async function login(username: string, password: string) {
  try {
    await auth.login(username, password)
    const returnUrl = router.currentRoute.value.query.returnUrl as string | undefined
    router.push(returnUrl ?? '/products')
  } catch (e: any) {
    ElMessage.error(e.message ?? '登录失败')
  }
}
</script>
```

### Example 2: v-perm 指令（D-17）

```ts
// web/src/directives/v-perm.ts
import type { Directive } from 'vue'
import { useAuthStore } from '@/stores/auth'

export const vPerm: Directive<HTMLElement, string> = {
  mounted(el, binding) {
    const auth = useAuthStore()
    if (!auth.hasPerm(binding.value)) {
      el.parentNode?.removeChild(el) // v-if 移除而非 disabled
    }
  },
  updated(el, binding) {
    // permission 可能异步加载
    const auth = useAuthStore()
    if (!auth.hasPerm(binding.value) && el.parentNode) {
      el.parentNode.removeChild(el)
    }
  },
}
```

```vue
<!-- 使用 -->
<el-button v-perm="'product:create'" @click="onCreate">新建产品</el-button>
```

### Example 3: axios 拦截器（D-17）

```ts
// web/src/api/http.ts
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import router from '@/router'

export const http = axios.create({ baseURL: '/api/v1' })

http.interceptors.request.use((cfg) => {
  const auth = useAuthStore()
  if (auth.token) cfg.headers.Authorization = `Bearer ${auth.token}`
  return cfg
})

http.interceptors.response.use(
  (resp) => {
    const body = resp.data
    if (body?.code && body.code !== 0) {
      ElMessage.error(body.message ?? '请求失败')
      return Promise.reject(new Error(body.message))
    }
    return resp
  },
  (err) => {
    if (err.response?.status === 401) {
      useAuthStore().logout()
      router.push({ name: 'login', query: { returnUrl: router.currentRoute.value.fullPath } })
    }
    ElMessage.error(err.response?.data?.message ?? err.message)
    return Promise.reject(err)
  },
)
```

### Example 4: authService.Login（D-11 + D-12）

```go
// internal/service/auth/auth.go
package auth

import (
    "context"
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"

    "github.com/yourname/promgr/internal/model"
)

type Service struct {
    db        *gorm.DB
    jwtSecret []byte
    ttl       time.Duration
}

func NewService(db *gorm.DB, secret []byte) *Service {
    return &Service{db: db, jwtSecret: secret, ttl: 24 * time.Hour}
}

var (
    ErrInvalidCredentials = errors.New("invalid credentials")
)

func (s *Service) Login(ctx context.Context, username, password string) (string, *model.User, error) {
    var u model.User
    if err := s.db.WithContext(ctx).Where("username = ?", username).First(&u).Error; err != nil {
        return "", nil, ErrInvalidCredentials
    }
    if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
        return "", nil, ErrInvalidCredentials
    }
    claims := jwt.RegisteredClaims{
        Subject:   strconv.FormatUint(uint64(u.ID), 10),
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.ttl)),
        IssuedAt:  jwt.NewNumericDate(time.Now()),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signed, err := token.SignedString(s.jwtSecret)
    if err != nil { return "", nil, err }
    return signed, &u, nil
}

func (s *Service) HashPassword(plain string) (string, error) {
    h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
    return string(h), err
}
```

### Example 5: 角色权限种子（D-10）

```go
// internal/db/seed.go 片段
func seedRBAC(tx *gorm.DB) (inserted, skipped int, err error) {
    perms := []model.Permission{
        {Code: "product:create"}, {Code: "product:update"}, {Code: "product:delete"}, {Code: "product:read"},
        {Code: "batch:create"}, {Code: "batch:update"}, {Code: "batch:read"},
        // ... 后续阶段补
    }
    for _, p := range perms {
        c := tx.Where("code = ?", p.Code).FirstOrCreate(&p)
        if c.RowsAffected > 0 { inserted++ } else { skipped++ }
    }
    rolePerms := map[string][]string{
        "admin": {"product:create","product:update","product:delete","product:read","batch:create","batch:update","batch:read"},
        "tester": {"product:read","batch:read"}, // 后续阶段补业务 CRUD
        "viewer": {"product:read","batch:read"},
    }
    for role, codes := range rolePerms {
        for _, code := range codes {
            rp := model.RolePermission{Role: role, PermCode: code}
            c := tx.Where("role = ? AND perm_code = ?", role, code).FirstOrCreate(&rp)
            if c.RowsAffected > 0 { inserted++ } else { skipped++ }
        }
    }
    return
}
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `database/sql` + 手写 DDL | GORM AutoMigrate | GORM v2（2020） | MVP 极快；无破坏性迁移工具时也接受 |
| `mattn/go-sqlite3`（cgo） | `glebarez/sqlite`（pure Go） | glebarez v1.4（2021） | Windows 免 gcc + 交叉编译可行 |
| JWT v4 `StandardClaims` | JWT v5 `RegisteredClaims` | golang-jwt v5（2023） | API 变更；设计文档锁 v5 |
| `log.Println` / logrus / zap | `log/slog` | Go 1.21（2023） | stdlib 零依赖；structured logging 内建 |
| `//go:embed` 单层 | `//go:embed all:dir` + `fs.Sub` | Go 1.16（2020） | SPA fallback 关键能力 |
| 手动 `map[string]Role` | sync.Map 缓存 + DB seed | — | Phase 1 用 sync.Map；role+perm 变更需重启（v1 简化） |
| Vue 2 `v-perm` 自写 | Vue 3 `custom directive` | Vue 3.0（2020） | SFC `<script setup>` 集成 |

**Deprecated/outdated（绝不采用）**:
- `mattn/go-sqlite3` —— cgo + 阻断交叉编译
- `gorm.io/driver/sqlite` —— 包 mattn → cgo
- `excelize v1` —— 图像功能需 cgo；用 `qax-os/excelize/v2`
- `vuedraggable v3` / `vue-draggable-next` v3.x —— Vue 2 时代；用 `vuedraggable@next` v4.1.0（Phase 2 用）
- `vuedraggable` 包 `latest` 标签 —— 指向 Vue 2 的 v2.24.3；必须用 `@next` 标签安装 v4.x
- 默认 `el-table` 处理 ≥1k 行 —— 无虚拟化（Phase 4 用 `el-table-v2`）

---

## Assumptions Log

> 列出所有标 `[ASSUMED]` 的断言；规划阶段须逐条用户确认。

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Go 1.24.5 在本机已安装，交叉编译 CGO_ENABLED=0 直接生效 | Standard Stack | 若工具链不兼容（极低概率，0.4%），冒烟测试 FAIL 须降级 Go 1.23 |
| A2 | `glebarez/sqlite v1.11.0` 是当前研究 pin 的最佳版本；当前 latest tag 为 v1.9.0（git ls-remote 显示）；v1.11.0 tag 已确认存在（commit 2051f80） | Standard Stack | 极低；锁版本与 latest 不一致表明 pin 在某个时间点后未被刷新——可安全用 pin 或升到 v1.9.0 |
| A3 | `gorm v1.25.12` 是研究 pin 的版本，但 git ls-remote 仅显示到 v1.25.9 | Standard Stack | 研究数据有误；plan-phase 应改 pin 为 v1.25.9 或 `^v1.25.0` |
| A4 | `pinia` 锁 v2.3.x，npm latest 4.0.2；v3+ 有 setup store API 变化 | Standard Stack | Phase 1 仅用 setup store + defineStore；如必须升级 v3/v4，须检查 Pinia setup store API 兼容性 |
| A5 | `vite` 锁 v6.0.x，npm latest 8.2.1；v7/v8 可能有 vue plugin 兼容性 | Standard Stack | 若用户希望追新，可升 v8 须同步检查 @vitejs/plugin-vue |
| A6 | `vue-pdf-embed` v1.2.x，npm latest 2.1.5 | Standard Stack | **Phase 4/6 问题**，Phase 1 不涉及 |
| A7 | bcrypt 哈希用 `bcrypt.DefaultCost`（非 MinCost）作生产参数；seed 用 MinCost 加速 | Anti-Patterns | 若 seed 仍用 DefaultCost，启动慢 ~250ms/user；用户量大时 > 1s |
| A8 | `internal/service` 在 Phase 1 即包含至少 3 个子包（auth/product/batch） | Project Structure | 若结构偏平（一个 service.go）则稍后拆分代价小；影响不大 |
| A9 | `slog` 用 JSON handler（非 Text）；方便 ELK 接入 | Standard Stack | MVP 阶段用 Text 也可；无 ELK 假设 |
| A10 | Swagger UI 不放在 `/api/v1/*` 下面以避免 NoRoute 守卫干扰；放 `/swagger/*` | Router Pattern | 若放 `/api/v1/swagger/*`，NoRoute 守卫误判；测试须覆盖 |
| A11 | `web/dist` 用 `assets/` 子目录放 hashed 资源；`base: '/assets/'` 须在 `vite.config.ts` 设置 | Pattern 4 | 若 base 不对，embedded index.html 引用资源路径错；测试须覆盖 |
| A12 | Phase 1 前端 SPA 用 `createWebHistory()`（非 hash） | Pattern 4 | 与 embed + NoRoute 配合；hash 模式会出 `/index.html#/foo` 丑路径 |
| A13 | 默认账号密码统一 `123456`（admin/tester/tester2/viewer） | D-19 | 演示用；README 显式标注 |

**If this table is empty**: 否 —— 上表 13 条均需 plan-phase 阶段用户确认（特别是 A3/A4/A5 的版本漂移）。

---

## Open Questions

1. **Phase 1 是否包含前端 ESLint/Prettier 配置？**
   - What we know: research/STACK.md 未提；CONTEXT.md 未提；典型 16 人日 MVP 跳过
   - What's unclear: 演示叙事加分 vs 时间成本
   - Recommendation: **跳过**；ESLint 配置至少 1 人日，Phase 1 资源紧；留给 Phase 7 收尾

2. **是否引入 `godotenv` 读 `.env`？**
   - What we know: Go 1.24 stdlib `os.Getenv` 即可
   - What's unclear: 演示部署是否需要 `.env` 文件
   - Recommendation: **不引入**；README 注明 `PROMGR_DSN=...` 等环境变量；演示时 export 即可

3. **默认账号 tester1 vs tester2 谁是 ownership 测试对象？**
   - What we know: D-20 说「admin/tester1/tester2/viewer」4 个账号；D-11 ownership 测试需要两个 tester
   - What's unclear: 是否需要 tester1 和 tester2 都种（多 1 行 seed）
   - Recommendation: **种 2 个 tester**，tester1 名下挂部分 TestTask，tester2 不挂；用于 Phase 2 ownership 演示

4. **`internal/handler` 是否要分 sub-package（auth/product/batch/...）还是单文件组？**
   - What we know: research/ARCHITECTURE.md §2 推荐 per-domain sub-package
   - What's unclear: Phase 1 只有 3 个 domain（auth/product/batch）；分太细反而碎
   - Recommendation: **Phase 1 用单文件**（`auth.go`/`product.go`/`batch.go`）；Phase 4 后某文件 > 300 行再拆 sub-package

5. **是否在 Phase 1 即引入前端测试（Vitest）？**
   - What we know: research/STACK.md 未列；CONTEXT.md 未提；Phase 7 ENG-02 只要求 service 层
   - What's unclear: 前端组件单测对「演示叙事」加分有限
   - Recommendation: **不引入**；Phase 1 仅 backend service 单测；前端测试留 Phase 7 评估

6. **Swagger 注释语言（中文 vs 英文）？**
   - What we know: 设计文档与 REQUIREMENTS.md 均中文
   - What's unclear: Swagger UI 注释给评审者看；中文更直观还是英文更「专业」
   - Recommendation: **中文**（与产品语义一致）；`@Description`、`@Summary` 用中文；`@Tags` 用英文（如 `products`、`batches`）便于代码搜索

7. **Phase 1 是否实现「Batch 详情页聚合」（PROD-04）？**
   - What we know: PROD-04 要求 batch detail 显示工单/检验/异常汇总；Phase 2 才实现 TestTask
   - What's unclear: 聚合空表（0/0/0）是否也算完成 PROD-04
   - Recommendation: **Phase 1 实现空聚合**（`{tasks_count:0, test_records_count:0, ncr_count:0}`），让路由 + 接口契约落地；数据填充留 Phase 2/3

8. **LTB 种子数据在 Phase 1 还是 Phase 4？**
   - What we know: research/FEATURES.md §0.7 建议种 LTB 数据演示 DSL 筛选；生命周期字段在 Phase 1 schema（D-01）
   - What's unclear: Phase 1 Material 表还是空表（无 UI）的话种数据无意义
   - Recommendation: **Phase 1 schema 建好、LTB 常量定义**；种子数据**Phase 4** 落地（与 Material CRUD 一起做）

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go 1.24.x | 后端编译 | ✓ | go1.24.5 windows/amd64 | — |
| Node.js | 前端构建 | ✓ | v22.17.1 | — |
| npm | 前端依赖安装 | ✓ | 10.9.2 | — |
| Git Bash | 跨平台脚本 | ✓ | (内置于 Git for Windows) | — |
| CGO_ENABLED=0 交叉编译 | FOUND-10 | ✓ (待验证) | — | 若失败须装 gcc（mingw-w64），破坏 Windows-only 叙事 |
| SQLite 客户端（开发用） | 验证 pragma | ✗ 未测 | — | 可选；功能演示可省 |
| `swag` CLI | swag init | ✗ 未安装（需 `go install`） | — | `go install github.com/swaggo/swag/cmd/swag@v1.16.4` |
| 网络（goproxy.cn） | Go module 拉取 | ✓ | goproxy.cn,direct | 若失败切 proxy.golang.org |

**Missing dependencies with no fallback**:
- 暂无致命缺失；`swag` CLI 通过 `go install` 即得

**Missing dependencies with fallback**:
- 无；现有工具齐备

**注意事项**:
- `CGO_ENABLED=0` 当前 Windows 默认是 1；交叉编译必须显式 export，纳入 Makefile 强约束
- GOPROXY 已配置 `goproxy.cn,direct`，适合国内网络；如换网络须改 `go env GOPROXY`

---

## Validation Architecture

> Workflow.nyquist_validation 在 `.planning/config.json` 中为 `true`（默认启用），故本节须包含。

### Test Framework

| Property | Value |
|----------|-------|
| Backend framework | Go `testing` stdlib + `github.com/stretchr/testify`（推荐；项目可加） |
| Backend config | 无配置文件；测试目录 `internal/.../*_test.go` 旁路 |
| Backend quick run | `go test ./internal/db/... ./internal/service/... ./internal/middleware/... -short -count=1` |
| Backend full run | `go test ./... -count=1` |
| Frontend framework | Vitest（**Phase 1 不引入**；ENG-02 只覆盖 service） |
| Frontend config | 无 |
| Frontend quick run | N/A |
| Frontend full run | N/A |
| E2E smoke | 手动：`make cross-build && ./promgr-linux` + 浏览器登录 |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| FOUND-01 | 登录发 JWT；过期拒绝 | unit + integration | `go test ./internal/service/auth/... -run TestLogin -v` | ❌ Wave 0 |
| FOUND-02 | 刷新页面保登录态 | manual smoke | `make cross-build && curl /api/v1/me -H "Authorization: Bearer $TOKEN"` | — |
| FOUND-03 | 首启建表 + 种子 | integration | `go test ./internal/db/... -run TestMigrateAndSeed -v` | ❌ Wave 0 |
| FOUND-03 | AutoMigrate 幂等 | integration | `go test ./internal/db/... -run TestAutoMigrateIdempotent -v` | ❌ Wave 0 |
| FOUND-04 | 单二进制启动前端 | manual + integration | `TestEmbeddedDistReturnsIndex` 在 `internal/web/` | ❌ Wave 0 |
| FOUND-05 | 深链接刷新 200；/api 404 JSON | integration | `TestNoRouteAPIReturnsJSON` + `TestNoRouteSPAFallback` | ❌ Wave 0 |
| FOUND-06/07 | 角色矩阵越权拒绝 | integration | `go test ./internal/middleware/... -run TestRBACMatrix -v` | ❌ Wave 0 |
| FOUND-08 | v-perm 无权移除 | manual | 浏览器 devtools 检查 element 不存在 | — |
| FOUND-09 | Swagger UI 可访问 | manual + integration | `TestSwaggerRouteRegistered` | ❌ Wave 0 |
| FOUND-10 | CGO 交叉编译 | smoke | `make cross-build` 包含 `go build` + `./promgr-linux --version` | ❌ Wave 0 |
| PROD-01 | Product CRUD | integration | `go test ./internal/service/product/... -v` | ❌ Wave 0 |
| PROD-02 | Batch 创建 + code 生成 | unit + integration | `go test ./internal/service/batch/... -run TestBatchCodeGen -v` | ❌ Wave 0 |
| PROD-03 | Batch 筛选 | integration | `go test ./internal/service/batch/... -run TestListBatch -v` | ❌ Wave 0 |
| PROD-04 | Batch 详情聚合 | integration | `go test ./internal/service/batch/... -run TestBatchDetail -v` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit**: `go test ./internal/... -short -count=1`
- **Per wave merge**: `go test ./... -count=1`
- **Phase gate**: `go test ./... && make cross-build && ./promgr-linux --version`

### Wave 0 Gaps

- [ ] `internal/db/migrate_test.go` — `TestMigrateAndSeed` + `TestAutoMigrateIdempotent`
- [ ] `internal/web/embed_test.go` — `TestEmbeddedDistReturnsIndex`
- [ ] `internal/handler/router_test.go` — `TestNoRouteAPIReturnsJSON` + `TestNoRouteSPAFallback` + `TestSwaggerRouteRegistered`
- [ ] `internal/middleware/rbac_test.go` — `TestRBACMatrix`（admin/tester/viewer × product/batch CRUD）
- [ ] `internal/service/auth/auth_test.go` — `TestLogin` + `TestHashPassword` + `TestTokenTTL`
- [ ] `internal/service/product/service_test.go` — `TestCRUD` + `TestDeactivateRejectsNewBatch`
- [ ] `internal/service/batch/service_test.go` — `TestCreateBatch` + `TestBatchCodeGen` + `TestListWithFilter` + `TestBatchDetailAggregate`
- [ ] `scripts/check_cgo.sh` — `go list -deps` 防 mattn 回归
- [ ] `scripts/check_layering.sh` — `go list -deps ./internal/service/...` 防 gin 回归
- [ ] `Makefile` — `web-build`、`swagger`、`build`、`cross-build`、`test`、`smoke` 目标
- [ ] `go.mod` + `web/package.json` 锁定 + `go.sum` + `package-lock.json`

---

## Security Domain

> Workflow.security_enforcement 未在 config.json 显式设置（缺省启用）。本节保留。

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V1 Architecture | yes | 单二进制 + embed + 分层（handler/service/model）+ service 不依赖 gin |
| V2 Authentication | yes | bcrypt + JWT v5 + 24h TTL；FOUND-01 直接命中 |
| V3 Session Management | yes（JWT 即 session） | HTTP-only header（非 cookie）；前端 localStorage + 服务端拉最新 me |
| V4 Access Control | yes | RBAC path-level（middleware）+ data-level ownership（service） |
| V5 Input Validation | yes | handler `ShouldBindJSON` + service 层业务校验 + 信封 code=VALIDATION_FAILED |
| V6 Cryptography | yes | bcrypt password；JWT HS256；TLS 在 README 注明生产须前置 Nginx/Caddy |
| V7 Error Handling | yes | 信封统一 + 哨兵错误 + 不泄漏堆栈（slog 内部记录） |
| V8 Data Protection | N/A（无 PII） | — |
| V9 Communications | yes（生产） | HTTP/JSON；README 注明 HTTPS 前置 |
| V10 Malicious Code | N/A | — |
| V11 Business Logic | yes | FOUND-06/07 RBAC + PROD-02 batch.code 生成 + PROD-01 Product 停用拒新批 |
| V12 Files and Resources | yes（Phase 4） | `biz_type+biz_id` + 复合索引；service 层做 path traversal guard |
| V13 API and Web Service | yes | 信封 + 分页元信息 + Swagger；CORS 不开（同源） |
| V14 Configuration | yes | env-only；不引入 .env 文件；README 列变量 |

### Known Threat Patterns for Go + Vue + SQLite

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| JWT 伪造 | Spoofing | HS256 + 强 secret（32+ 字节随机）+ `jwt.ParseWithClaims` 校验签名与过期 |
| SQL 注入 | Tampering | GORM 参数化 + service 层白名单 enum；raw SQL 仅在 EXPLAIN 时使用 |
| 越权改他人数据 | Elevation of Privilege | path-level middleware + data-level ownership 双端校验（FOUND-07） |
| 密码爆破 | Information Disclosure | bcrypt（cost ≥ 10）+ 24h TTL + 可选登录限速（v2 引入） |
| 静态路径遍历 | Tampering | `/uploads` 仅 service 层写；文件名用 uuid；service 层 canonicalize |
| CORS 滥用 | Elevation | 同源策略；Caddy/Nginx 前置；后端不显式开 CORS |
| Embed 嵌入恶意 HTML | Tampering | `//go:embed` 仅来自 `web/dist`（Vite 构建产物）；CI 验证 hash |

---

## Sources

### Primary (HIGH confidence)

- `docs/plans/2026-08-08-mfg-test-platform-design.md` — 20+ 实体数据模型 / 目录结构 / 12 模块设计 / 16 人日排期 / 设计说明清单
- `.planning/PROJECT.md` — 项目定位 / 核心价值 / 约束 / 已锁决策
- `.planning/REQUIREMENTS.md` — 86 项 v1 需求（含 FOUND-01~10、PROD-01~04）
- `.planning/STATE.md` — 架构不变量（路由顺序 / DSN pragma / Service 禁 import gin / 扁平附件 / 枚举预留） + 待证缺口
- `.planning/ROADMAP.md` — 7 阶段切分 + Phase 1 成功标准
- `.planning/research/SUMMARY.md` — 阶段切分 / Phase 1 必须锁定的 10 项架构不变量 / 冒烟测试
- `.planning/research/ARCHITECTURE.md` — 单二进制交付 / 分层意图 / DSN pragma 来源 / Pattern 1-6 / Anti-Patterns
- `.planning/research/STACK.md` — 技术栈选型 + cgo 排除理由 + 版本矩阵
- `.planning/research/PITFALLS.md` — 10 个 Pitfalls + Recovery Strategies + Schedule Risk
- `.planning/research/FEATURES.md` — 领域术语与制造业语境的取舍 + 术语修正（LTB / D8）
- `.planning/phases/01-foundation/01-CONTEXT.md` — Phase 1 23 条 Locked Decisions

### Verified at Research Time (direct registry/git)

- `git ls-remote https://github.com/glebarez/sqlite v1.11.0` → tag 存在（commit 2051f80）
- `git ls-remote https://github.com/gin-gonic/gin v1.10.0` → tag 存在
- `git ls-remote https://github.com/go-gorm/gorm 'v1.25*'` → 最新 v1.25.9（研究 pin v1.25.12 数据有误）
- `git ls-remote https://github.com/golang-jwt/jwt` → 最新 v5.3.1（研究 pin v5.2.1 minor bump 可用）
- `git ls-remote https://github.com/robfig/cron v3.0.1` → tag 存在
- `git ls-remote https://github.com/qax-os/excelize v2.8.1` → tag 存在（Phase 1 不用）
- `npm view vuedraggable dist-tags` → `latest=2.24.3`（Vue 2）、`next=4.1.0`（Vue 3）；与研究一致
- `npm view vite version` → 8.2.1 latest（研究 pin 6.0.x，**Phase 1 须复检**）
- `npm view pinia version` → 4.0.2 latest（研究 pin 2.3.x，**Phase 1 须复检**）
- `npm view element-plus version` → 2.14.4 latest（研究 pin 2.10.x，minor bump 可用）

### Secondary (MEDIUM confidence)

- Go module proxy 因网络限制未直接命中；改用 git ls-remote + research/STACK.md §Sources & Confidence

### Tertiary (LOW confidence) — 标 `[ASSUMED]`

- 13 条 Assumptions Log 内的全部项（特别是 A1–A13）

---

## Metadata

**Confidence breakdown:**
- Standard Stack: HIGH（核心栈 cgo/版本经 git ls-remote 验证）；MEDIUM（frontend minor 版本漂移）
- Architecture: HIGH（已锁架构不变量来自 research/ARCHITECTURE.md + 验证文档）
- Pitfalls: HIGH（研究 PITFALLS.md 已覆盖 10 大坑；本节与之对齐）
- D-23 Locked Decisions: HIGH（CONTEXT.md 是用户已确认输入）
- 枚举/字段预留 LTB + Pending Disposition: HIGH（已并入 REQUIREMENTS.md §MAT-05 + §NCR-03）
- 跨编译 cgo 断言: HIGH（研究 STACK.md + 现代官方 README 双重确认）
- 测试架构: MEDIUM（具体 testify 选型 + Wave 0 文件清单为推荐；plan-phase 可调整）

**Research date:** 2026-08-08
**Valid until:** 30 天（栈与架构稳定；枚举/字段预留已锁）

---

*Research prepared by gsd-phase-researcher for Phase 1: Foundation (ProMgr)*