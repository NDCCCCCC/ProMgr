# ProMgr — 制造业试制测试管理平台

> ProMgr v1 — 面向硬件**试制 / 测试**环节的全流程管理平台。
> 用禅道式的项目管理骨架，承载制造业试制的业务实质。
>
> **Phase 1 已交付**：单二进制启动 + JWT/RBAC + Product/Batch CRUD + D-20 完整可演集种子 + Vue 3 SPA。

---

## 默认演示账号

| 用户名 | 密码 | 角色 | 权限 |
|---|---|---|---|
| `admin` | `123456` | admin | 全部 8 项权限 |
| `tester1` | `123456` | tester | 业务 CRUD（产品/批次读写 + 详情 + 用户读） |
| `tester2` | `123456` | tester | 同 tester1 |
| `viewer` | `123456` | viewer | 只读 |

> **生产部署务必改密码！** 演示用密码为固定 `123456` 仅用于功能演示。

---

## 一键启动

### 1. 构建（含前端 + swag + 后端）

```bash
# Windows (使用 mingw32-make)
mingw32-make build

# Linux / macOS
make build
```

产物：
- `bin/server` — 含前端 SPA 嵌入的单二进制（Linux/amd64 同时产出 `bin/server-linux-amd64`）

### 2. 运行

```bash
# 默认端口 8080；冲突可用 PROMGR_PORT 覆盖
PROMGR_PORT=8090 ./bin/server
```

启动后访问：

| URL | 内容 |
|---|---|
| `http://localhost:8080/login` | 登录页（演示账号一键登录） |
| `http://localhost:8080/swagger/index.html` | OpenAPI UI |
| `http://localhost:8080/api/v1/healthz` | 健康检查 |

---

## 一键验证

```bash
bash scripts/verify-foundation.sh
```

8 道闸（任一失败 exit 1）：

1. `cleanup` — 清旧 DB 与构建产物
2. `smoke-cgo` — 依赖链无 cgo SQLite 驱动
3. `go test` — 全套单测（含 RBAC 矩阵 + BatchDetail=8 真实聚合）
4. `layering` — service 子包不 import gin/net/http
5. `swag` — 生成 docs/swagger
6. `web-build` — 真实 Vue SPA 构建
7. `build` — Go embed + 单二进制
8. **e2e curl** — Product/Batch CRUD 200/403 矩阵 + `BatchDetail.tasks==8`

---

## 架构不变量（Phase 1 锁定，勿破坏）

1. **路由顺序**（router.go）：`/api/v1/*` → `/swagger/*` → `/uploads/*` → `/assets/*` → `NoRoute`
2. **SQLite DSN**：`?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(on)&_pragma=synchronous(NORMAL)&_txlock=immediate` + `MaxOpenConns(8)`
3. **Service 禁 import gin/net/http**（scripts/check_layering.sh 守卫）
4. **嵌入前端**：`//go:embed all:web/dist` + `fs.Sub` 提供 SPA fallback
5. **双端 RBAC**：前端 `v-perm` 指令过滤 DOM + 后端 `RequirePerm` 中间件兜底
6. **禁用 GORM 软删除**：用显式 `status` 字段表达「停用」（D-03）
7. **DB 级外键**：所有关联走 `constraint:OnDelete:RESTRICT`；`Attachment` 用扁平 `biz_type+biz_id`
8. **API 信封契约**：业务错误走 HTTP 200 + envelope `code!=0`；401/403/404 走真实 HTTP 状态码 + 同一信封体

---

## API 速览

### Auth
- `POST /api/v1/auth/login` — 用户名密码登录，返 JWT
- `GET /api/v1/me` — 当前用户信息与权限码

### Products（需 `product:read`）
- `GET /api/v1/products?status=&category=&page=&page_size=` — 分页列表
- `POST /api/v1/products` — 新建（需 `product:write`）
- `PUT /api/v1/products/:id` — 修改（需 `product:write`）
- `POST /api/v1/products/:id/deactivate` — 停用（需 `product:deactivate`）

### Batches（需 `batch:read` / `batch:write` / `batch:detail`）
- `GET /api/v1/batches?product_id=&stage=&status=&page=&page_size=` — 列表（多参过滤）
- `POST /api/v1/batches` — 新建（自动 code 生成 `<product_code>-<stage>-<seq:02d>`）
- `GET /api/v1/batches/:id/detail` — 详情 + 实时 COUNT 聚合 `{tasks, records, ncrs}`（**非**硬编码 0）

完整接口规范见 `/swagger/index.html`。

---

## 演示叙事（项目开场动作）

1. `admin / 123456` 一键登录 → 看产品列表（3 个 seed）
2. 进入批次 → 看详情页 → **下方 3 张计数卡：工单 8 / 检验 0 / 异常单 0**（PROD-04 真实聚合）
3. 退出 → `tester / 123456` 登录 → 侧边菜单没有「停用」按钮（`v-perm` DOM 移除）
4. 退出 → `viewer / 123456` 登录 → 没有任何「新建」按钮（只读）
5. 浏览器 DevTools 复制 admin token，越权直调 API 仍被后端拒绝（双端校验）

---

## 7 阶段路线图（详见 `.planning/ROADMAP.md`）

| Phase | 名称 | 状态 |
|---|---|---|
| 1 | Foundation（骨架 + 鉴权 + Product/Batch + Vue） | **已交付** |
| 2 | 看板 + 工单拖拽 | 未开始 |
| 3 | 检验 + 动态表单 + USL/LSL 判定 | 未开始 |
| 4 | 物料库 + 供应商 + LTB | 未开始 |
| 5 | NCR + 8D + 鱼骨图 | 未开始 |
| 6 | 报告 + PDF/Excel + 图表 | 未开始 |
| 7 | 报表 + 帕累托 + SPC | 未开始 |

---

## 目录结构

```
ProMgr/
├── cmd/server/           # 入口（装配顺序：open→migrate→seed→authSvc→router）
├── internal/
│   ├── config/           # env 配置
│   ├── db/               # SQLite 连接 + AutoMigrate + Seed
│   ├── deps/             # 依赖锚（防止 go mod tidy 误丢）
│   ├── handler/          # HTTP 边界（gin-aware）
│   ├── middleware/       # JWT/RequirePerm/Recovery/RequestID
│   ├── model/            # 27 个 GORM 实体
│   └── service/          # 业务用例（actor/auth/batch/product）
├── web/                  # Vue 3 + TS + Vite + Element Plus
│   └── src/
│       ├── api/          # axios 客户端
│       ├── directives/   # v-perm
│       ├── router/       # Vue Router + 守卫
│       ├── stores/       # Pinia authStore
│       └── views/        # 视图
├── scripts/
│   ├── verify-foundation.sh    # 端到端冒烟（8 道闸）
│   └── check_layering.sh       # service/db/model 分层守卫
├── docs/plans/           # 设计文档
├── docs/swagger/         # swag init 产物
└── .planning/            # GSD 规划与执行记录
```

---

## 测试统计

```
ok  github.com/CPIC/promgr                       3 tests
ok  github.com/CPIC/promgr/internal/db          13 tests
ok  github.com/CPIC/promgr/internal/handler     22 tests（含 RBAC 矩阵 + BatchDetail=8）
ok  github.com/CPIC/promgr/internal/middleware    2 tests
ok  github.com/CPIC/promgr/internal/service/actor 2 tests
ok  github.com/CPIC/promgr/internal/service/auth  7 tests
ok  github.com/CPIC/promgr/internal/service/batch 9 tests
ok  github.com/CPIC/promgr/internal/service/product 5 tests
```

合计 **63 项单测** 全 PASS。

---

## 安全须知（生产部署）

- 改 `DefaultSeedPassword`（演示密码为 `123456`）
- 改 `cfg.JWTSecret`（默认 `dev-secret-change-me`）
- 反向代理加 HTTPS
- 关闭 Swagger UI（生产环境不应暴露）
- v1 不做 token refresh，会话需重新登录