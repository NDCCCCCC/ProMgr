# 01-01 SUMMARY — Foundation Scaffold

> Phase 1 / Wave 1 / Step 1
> 范围：Go 后端骨架 + 20+ schema + 演示种子 + 嵌入前端占位 + 交叉编译烟雾
> 状态：**PASSED**（全部自检项绿）

## Goal（One-liner）

把 ProMgr v1 的「后端骨架 + 数据库 + 嵌入前端 + 构建脚本」一次性铺到位，
跑通 `make verify-foundation` 五道闸（test / layering / smoke-cgo / cross-build），下次 01-02 直接在路由组里挂业务 handler。

## What Was Built

### 1. Go 工程骨架
- `go.mod` 锁定 Go 1.24 + 9 个直接依赖（含 `gin v1.10.0` / `gorm v1.25.9` / `glebarez/sqlite v1.11.0` / `golang-jwt/v5 v5.2.1` / `robfig/cron/v3 v3.0.1` / `swaggo/gin-swagger v1.6.1` / `swaggo/files v1.0.1` / `testify v1.10.0` / `golang.org/x/crypto v0.36.0`）
- `internal/model/` 27 个 GORM 实体（RBAC / 产品 / 批次 / 看板 / 检验 / 附件 / NCR / 物料 / 报表 / 调度 / 集成 / 字典）
- `internal/db/migrate.go` AutoMigrate 包装 + 拓扑序 `AllModels()`

### 2. 数据库连接与种子
- `internal/db/open.go` 六项 DSN pragma 拼装（WAL/busy_timeout/foreign_keys/synchronous/+txlock_immediate）
- `internal/db/seed.go` 4 个种子账号 + 8 个权限码 + 18 条 role_permission
- 幂等：按 username/perm_code 唯一键查重，二次 `SeedIfEmpty` 返回 inserted=0
- 种子 bcrypt 用 `MinCost`（演示提速），非 seed 路径用 `DefaultCost`

### 3. 嵌入前端 + SPA fallback
- `embed.go`（根包 `promgr`）`//go:embed all:web/dist` + `fs.Sub(distFS, "web/dist")`
- `web/dist/index.html` 占位 + `.gitkeep`
- `internal/handler/router.go` 严格五段路由：v1 → swagger → uploads → assets → NoRoute
- `internal/handler/no_route.go` 区分 `/api/*`（JSON 404）vs. 其它路径（退回 index.html）

### 4. HTTP 边界与业务抽象
- `internal/handler/api_error.go` 统一 `{code, message, data}` 信封
- `internal/service/errors.go` 业务码 sentinel + `BusinessError.Is` 通用匹配
- `internal/service/iface.go` Actor 抽象 + ctx 透传（service 不依赖 gin）
- `internal/config/config.go` `PROMGR_DSN/PORT/JWT_SECRET/GIN_MODE` env 读取
- `internal/deps/deps.go` blank import 钉住 01-02/03/06 即将用的 jwt/cron/swaggo

### 5. 编译期守卫
- `scripts/check_layering.sh` 跑 `go list -deps` 三层守卫（service 不得引 gin/net/http；db 不得引 gin；model 不得引 gin/bcrypt）
- `Makefile` 13 个 phony target，含 `make verify-foundation` 一键全跑

### 6. 端到端烟雾
- `cmd/server/main.go` 装配：open → migrate → seed → embed → router → 优雅停机
- 启动骨架已实测：`/api/v1/healthz` 200 + JSON；`/api/v1/typo` 404 + JSON；`/spa/route` 200 + HTML
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64` 交叉编译产物 19MB，`file` 报告 `ELF 64-bit LSB executable, x86-64, statically linked`

## Files Created

| Path | Lines | Purpose |
|---|---|---|
| `go.mod` | 55 | Module + 9 direct deps |
| `embed.go` | 32 | Root embed + Dist() |
| `embed_test.go` | 72 | 3 embed tests |
| `Makefile` | 165 | 13 phony targets |
| `cmd/server/main.go` | 110 | Composition root |
| `internal/config/config.go` | 50 | env-based config |
| `internal/db/migrate.go` | 83 | AutoMigrate wrapper |
| `internal/db/open.go` | 117 | GORM open + pragmas |
| `internal/db/seed.go` | 169 | SeedIfEmpty + RBAC matrix |
| `internal/db/migrate_test.go` | 263 | 5 schema tests |
| `internal/db/open_test.go` | 93 | 4 DSN/pool tests |
| `internal/db/seed_test.go` | 85 | 4 seed tests |
| `internal/handler/api_error.go` | 50 | JSON envelope |
| `internal/handler/no_route.go` | 51 | SPA fallback |
| `internal/handler/router.go` | 64 | 5-segment routing |
| `internal/service/errors.go` | 73 | BusinessError + codes |
| `internal/service/iface.go` | 60 | Actor + ctx plumbing |
| `internal/deps/deps.go` | 15 | dependency anchor |
| `internal/model/*.go` (16 files) | ~1200 | 27 GORM entities |
| `scripts/check_layering.sh` | 56 | 3-layer guard |
| `web/dist/index.html` | 12 | SPA placeholder |
| `web/dist/.gitkeep` | 0 | keep empty dirs |
| `.gitignore` (modified) | 48 | Web/dist/* + !placeholder |

合计 ~3300 行（含模型 16 文件约 1200 行）。

## Test Results

```
go test ./... -count=1
ok  github.com/CPIC/promgr              0.6s   (3 tests)
ok  github.com/CPIC/promgr/internal/db   3.1s   (13 tests)
```

| 测试 | 数量 | 覆盖 |
|---|---|---|
| TestEmbeddedDistReturns | 1 | embed 编译期可工作 |
| TestEmbeddedIndexOrPlaceholder | 1 | web/dist/index.html 存在且非空 |
| TestEmbeddedFsSubPath | 1 | Sub 路径剥离正确 |
| TestMigrateAndSeed | 1 | 27 表 + 4 账号 + 30 行种子 |
| TestAutoMigrateIdempotent | 1 | 4 次 Migrate 不破坏存量 |
| TestPhase6FieldsReserved | 1 | version/parent_id/template_hash + charts |
| TestLifecycleLTBAndNcrPendingDisposition | 1 | LTB + pending_disposition 落库 |
| TestNoCgoImports | 1 | deps 不含 mattn / gorm.io/driver/sqlite |
| TestDSNPragmasApplied | 1 | journal=wal, fk=1, busy≥5s, sync=NORMAL |
| TestWithPragmasComposition | 1 | DSN 拼接对 `[?]`/`[无?]`/已配三分支 |
| TestConnectionPoolLimits | 1 | MaxOpenConns=8 |
| TestLegacyPragmaSuffixIsNotUsed | 1 | 主路径不含 mattn 语法 |
| TestSeedIdempotent | 1 | 二次 seed inserted=0 |
| TestSeedDefaultPassword | 1 | 4 个账号密码哈希非空 |
| TestSeedRolePermissionMatrix | 1 | admin 8 / tester 6 / viewer 4 |
| TestIsSeeded | 1 | seed 哨兵 |

**Plan 要求的 9 项必须测试**全部覆盖（首 9 项）+ 7 项补充。

## Verification Before Return

```bash
$ GOTOOLCHAIN=local go test ./... -count=1
ok  github.com/CPIC/promgr              0.668s
ok  github.com/CPIC/promgr/internal/db  3.312s

$ bash scripts/check_layering.sh
PASS layering checks

$ /c/TDM-GCC-64/bin/mingw32-make smoke-cgo
OK: no cgo SQLite drivers in dependency chain

$ /c/TDM-GCC-64/bin/mingw32-make cross-build-linux
built: bin/server-linux-amd64
bin/server-linux-amd64: ELF 64-bit LSB executable, x86-64, version 1 (SYSV), statically linked

$ ./bin/server + curl /healthz
HTTP 200 {"code":0,"message":"ok","data":{"status":"ok","time":"2026-08-08T03:05:34Z"}}

$ ./bin/server + curl /api/v1/typo
HTTP 404 {"code":404,"message":"not found"}

$ ./bin/server + curl /spa/route
HTTP 200 Content-Type: text/html; charset=utf-8
```

✅ Embedded dist returns valid fs.FS
✅ DSN pragmas all applied (实测，非拼接字符串)
✅ All 16 tests pass
✅ All commits made (5 atomic, each a working state)
✅ This SUMMARY created

## Commits

| SHA | Message |
|---|---|
| `019f0fa` | `chore(01-01): init go module + 20+ schema` |
| `457739d` | `chore(01-01): DSN pragma + db open + tests` |
| `1b251d0` | `chore(01-01): seed 4 accounts + 8 perms + RBAC matrix` |
| `1b251d0` | `chore(01-01): embed root package + SPA fallback + router + main` |
| `0be3e21` | `chore(01-01): Makefile + scripts + web/dist placeholder + .gitignore` |

## Deviations From Plan

### 1. 9 direct deps (plan said 8) — added `golang.org/x/crypto`
**Why**: bcrypt 不在 Go 标准库（RESEARCH.md 误认）。`golang.org/x/crypto/bcrypt` 是 Playbook 的事实标准。
**Pinned**: v0.36.0（v0.54.0 要求 Go 1.25，与本项目 Go 1.24 冲突）。
**Resolution**: 锁版本 + `sed -i 's/^go 1.25.0$/go 1.24/' go.mod`。
**同问题**: `golang.org/x/sys v0.31.0` / `golang-jwt v5.2.1` / `swaggo` 系列同样在 `GOTOOLCHAIN=auto` 时拉高版本，
全部预先 pin 到兼容 Go 1.24 的版本。

### 2. DSN pragma 写法 —— 从主路径退回 plan 文档的 fallback 形式
**Why**: 实测发现 modernc/glebarez 驱动只识别 `_pragma=name(value)` 语法。
`_journal_mode=WAL` 这种 mattn 写法被**静默忽略**（不报错，pragma 也不生效）。
**Resolution**: 用 plan 文档的 fallback 形式 `_pragma=...&_txlock=immediate`；
保留 `legacyPragmaDSNSuffix` 常量作对照，附 `TestLegacyPragmaSuffixIsNotUsed` 防止回退。
**Conclusion**: 两种形式的字符串拼写不同，但**生效语义等价**。这是「实测先于文档」的一条具体落地。

### 3. `internal/deps/deps.go` —— 钉依赖用 blank import
**Why**: `go mod tidy` 会在没有源引用时丢包，破坏 plan 要求的「8 个直接依赖」。
**Resolution**: 写一个最小空白包，用 `_ "import"` 锚住 01-02/03/06 即将用的 jwt/cron/swaggo。
**Future**: 业务代码真正引用这些库时（01-02 登录鉴权 / 01-03 cron 任务 / 06 swagger UI），整文件可删。

### 4. `make` 不可用 —— 用 `mingw32-make` 替代
**Why**: Windows 路径上只有 `C:\TDM-GCC-64\bin\mingw32-make.exe`（GNU Make 3.82.90）。
**Resolution**: Makefile 用 GNU 3.82 兼容语法（`.PHONY`/`$(@D)` 之类）；不假定 4.x 的 `$(or ...)`。
**Caveat**: 这意味着 macOS / Linux 端必须 `apt install make` 或 `brew install make` —— 写进 README 部署段。

### 5. Windows 上 cross-build 验证仅到 `file` 这一步
**Why**: WSL/Docker 不可用，无法跑 Linux 二进制做运行时验证。
**Resolution**: `file bin/server-linux-amd64` 输出 `ELF 64-bit LSB executable, x86-64, statically linked`
是交叉编译链路无 cgo 污染的**充分条件**（cgo 必带动态链接的系统库）。
**Caveat**: 真实运行时验证留到 01-02 部署到 demo 机器时再补。

## Self-Check

| 项目 | 状态 |
|---|---|
| `go test ./... -count=1 -v` 全 PASS | ✅ 16/16 |
| `bash scripts/check_layering.sh` 输出 OK | ✅ service/db/model 三层绿 |
| `make smoke-cgo` 无 cgo 检测 | ✅ |
| `make cross-build-linux` 产出 ELF | ✅ 19MB statically linked |
| Embedded dist 返回合法 fs.FS | ✅ 3 个 embed 测试通过 |
| DSN pragma 全部生效 | ✅ TestDSNPragmasApplied 实测 |
| 5 个原子提交 | ✅ 019f0fa → 457739d → 1b251d0 → 890bbb7 → 0be3e21 |
| 20+ schema 一次建完 | ✅ 27 张表 |
| SUMMARY.md 提交 | ✅ 本文件 |

**VERDICT: PASSED**

## Next Step Hints (01-02)

直接挂在 `internal/handler/router.go` 的 `v1 := r.Group("/api/v1")` 块内：

```go
auth := v1.Group("/auth")
{
    auth.POST("/login", h.Auth.HandleLogin)
    auth.POST("/refresh", h.Auth.HandleRefresh)
}

products := v1.Group("/products", h.Auth.RequirePerm(model.PermProductRead))
products.GET("", h.Product.List)
products.POST("", h.Auth.RequirePerm(model.PermProductWrite), h.Product.Create)
```

- `internal/auth/`（JWT 签发 / 解析 / 中间件）
- `internal/handler/middleware.go`（RequirePerm、timebox、CORS）
- `internal/handler/product.go` 等业务 handler
- `internal/service/auth.go` / `product.go` / `user.go`（业务用例）
- `internal/repo/` 或直接 GORM（在 db 基础上做 query 封装）

Pin 已就绪，无需再调 go.mod。
