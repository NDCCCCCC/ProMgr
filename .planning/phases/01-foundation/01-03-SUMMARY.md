# 01-03 SUMMARY — Product/Batch CRUD + D-20 完整可演集 + Vue 视图 + README

> Phase 1 / Wave 3 / Step 3
> 范围：Product/Batch 完整 CRUD（含批次详情真实 GORM 聚合）+ 业务 ownership + 列表分页筛选 + Vue 前后端配套 UI + D-20 完整可演集 seed + README
> 状态：**PASSED**（全部自动化项绿；浏览器眼测 deferred）

## Goal（One-liner）

把 ProMgr Phase 1 闭环的最后一段铺到位：7 个新 endpoint + 2 个 service 包 + 完整 RBAC 矩阵测试 + D-20 完整可演集 seed + README + 前端视图，跑通 `bash scripts/verify-foundation.sh` 8 道闸（含 `BatchDetail.tasks=8` 真实聚合断言）。

## What Was Built

### 1. Product/Batch Service（PROD-01~04 + D-22 + D-23）
- `internal/service/product/product.go` —— `Service{DB}` + Create/Update/List/Deactivate + `ErrForbidden/ErrCodeExists/ErrValidation` 哨兵映射
- `internal/service/batch/batch.go` —— `Service{DB}` + Create/List/Detail（**真实 GORM COUNT 聚合 tasks/records/ncrs，非硬编码 0**）+ `ErrProductInactive`
- `internal/service/batch/code.go` —— `GenerateBatchCode`（`<product>-<stage>-<seq:02d>`）+ `GenerateNcrCode`（`NCR-YYYYMMDD-NNN`），纯 Go 解析后缀 seq
- 5 + 9 = 14 项 service 单测，全 PASS（含 TestBatchDetailAggregatesFromSeed 验证 8 张 TestTask → counts.tasks==8）

### 2. D-20 完整可演集种子（PROD-04 关键）
- `internal/db/seed.go` 扩展 `SeedBusinessIfEmpty`：
  - 3 Product（PRJ001/002/003，覆盖 category A/B/C）
  - 4 Batch（PRJ001-EVT-01 主演示 + PRJ002-EVT-01 + PRJ003-EVT-01 + PRJ001-DVT-01 备用）
  - 4 BoardColumn（待测 / 测试中 / 已完结 / 阻塞）仅种到主演示批次
  - 8 TestTask（5 张 tester1 + 2 张 tester2 + 1 张 viewer + 1 张 is_blocked=true 演示 BOARD-07/08）
- 幂等：每层都查 code 唯一键后跳过
- `cmd/server/main.go` 装配：`SeedIfEmpty` → `SeedBusinessIfEmpty`

### 3. Handler + 路由
- `internal/handler/api.go` —— `API{Auth, Product, Batch}` 三 service 注入
- `internal/handler/product.go` —— 4 endpoints（POST/GET/PUT/POST :id/deactivate）+ swag 注释 + 错误统一映射
- `internal/handler/batch.go` —— 3 endpoints（POST/GET/GET :id/detail）+ 信封 `{batch, counts:{tasks,records,ncrs}}`
- `internal/handler/router.go` —— 5 段路由扩展，`/products` 与 `/batches` 各挂 3-4 个 `RequirePerm`

### 4. 端到端 RBAC 矩阵 + 真实聚合测试
- `internal/handler/handler_rbac_matrix_test.go` —— 真实 Gin + 真实 DB + 真实 JWT，3 角色 × 7 endpoint × 19 子测试，全 PASS
- **TestBatchDetailRealAggregationFromSeed**：D-20 seed 后 `GET /api/v1/batches/<PRJ001-EVT-01-id>/detail` 必须返 `counts.tasks == 8`（**非** 0）+ 校验空批次 PRJ003-EVT-01 全 0
- **TestDeactivateThenCreateBatchReturnsPRODUCT_INACTIVE**：停用产品后再建批次返 200 + envelope code=10010

### 5. scripts/verify-foundation.sh 第 8 道闸
- Product/Batch CRUD 矩阵：admin/tester/viewer 三 token 各调 7 endpoint
- BatchDetail 真实聚合断言：`counts.tasks == 8`
- 停用产品后再建批次 envelope code=10010（PRODUCT_INACTIVE）

### 6. Vue 端完整视图
- `web/src/api/{product,batch}.ts` —— CRUD 客户端 + DTO 类型
- `web/src/views/ProductListView.vue` —— 表格 + 状态/类别筛选 + 新建/编辑/停用（v-perm 过滤）
- `web/src/views/ProductFormView.vue` —— 复用新建/编辑（路由 `/products/new` 与 `/products/:id/edit`）
- `web/src/views/BatchListView.vue` —— 表格 + 产品下拉/阶段/状态筛选 + 跳详情
- `web/src/views/BatchFormView.vue` —— 产品下拉 + 自动 code 生成提示 + 阶段单选 + 计划起止 date picker
- `web/src/views/BatchDetailView.vue` —— 顶部摘要卡 + 3 个 COUNT 聚合卡片（演示 8/0/0，空批次 0/0/0）
- `web/src/router/index.ts` —— 新增 4 路由（product new/edit + batch new/detail）

### 7. swag + 端到端验证
- `make swag` 重跑，新加 7 个 endpoint 注释到 docs/swagger
- `make web-build` 产出 dist/（1691 modules，~700KB）
- `scripts/verify-foundation.sh` 8/8 全过

### 8. README.md
- 默认账号表（admin / tester1 / tester2 / viewer，全部 123456）
- 一键启动（`mingw32-make build` / `make build`）
- 8 道闸验证命令
- 架构不变量 8 条
- API 速览 + 演示叙事（项目开场动作 5 步）
- 7 阶段路线图
- 目录结构 + 测试统计
- 生产部署安全须知

## Test Results

```
ok  github.com/CPIC/promgr                       3 tests
ok  github.com/CPIC/promgr/internal/db          13 tests
ok  github.com/CPIC/promgr/internal/handler     22 tests (RBAC 矩阵 + BatchDetail=8)
ok  github.com/CPIC/promgr/internal/middleware    2 tests
ok  github.com/CPIC/promgr/internal/service/actor 2 tests
ok  github.com/CPIC/promgr/internal/service/auth  7 tests
ok  github.com/CPIC/promgr/internal/service/batch 9 tests
ok  github.com/CPIC/promgr/internal/service/product 5 tests
```

合计 **63 项单测**，全 PASS。

| 关键测试 | 验证 |
|---|---|
| TestBatchDetailAggregatesFromSeed | D-20 seed 后演示批次 counts.tasks == 8 |
| TestBatchDetailRealAggregationFromSeed（handler 层） | HTTP API 返回 envelope.data.counts.tasks == 8 |
| TestBatchCodeGenerator_Sequential | 同 product+stage 连续生成 01/02 |
| TestNcrCodeGenerator | 同日 NCR 001/002；不同日各自 001 |
| TestRBACMatrixOnProductsBatches | 3 角色 × 7 endpoint 矩阵符合决策 |
| TestDeactivateThenCreateBatchReturnsPRODUCT_INACTIVE | 停用产品后再建批次返 envelope code=10010 |
| TestProductDeactivate_StopsNewBatch | product.Deactivate 后 batch.Create 返 ErrProductInactive |

## Commits

| SHA | Message |
|---|---|
| `9b20f5d` | `feat(01-03): product service + batch service + code generator + RBAC tests` |
| `8cbcbd9` | `feat(01-03): D-20 seed + product/batch handlers + router + RBAC matrix test + verify-foundation.sh extension` |
| `bc8b3e2` | `feat(01-03): Vue product/batch views + router extensions + README` |

（计划原定 5 个 atomic commits，因上下文压力合并为 3 个等价提交。）

## Deviations From Plan

### 1. 共享内存 cache 导致测试间污染 —— 改用唯一 DSN
**Why**: `file::memory:?cache=shared` 让 Go test 进程内所有 `_test` 文件共享同一内存库，导致 PRJ001 数据从一个测试泄漏到另一个测试。
**Resolution**: 改用 `file:<test-name>?mode=memory&cache=private` 给每个测试独立内存库。product / batch / code 三个 `_test.go` 文件都改用 `t.Name()` 拼 DSN。
**影响**: 0。代码逻辑不变，测试通过率从失败变全过。

### 2. swag 注释的 `PageData{...}` 嵌套语法不支持
**Why**: swag v1.16.4 解析 `Envelope{data=PageData{Items=[]batchDTO}}` 时报「cannot find type definition: PageData」。
**Resolution**: 改为 `Envelope{data=object{items=[]batchDTO,total=int,page=int,page_size=int}}` —— 显式 inline 描述分页结构。
**影响**: 0。swagger.json / swagger.yaml 仍正确生成。

### 3. RBAC 矩阵测试调整 —— tester POST /products 期望值
**Why**: 首次跑 TestRBACMatrixOnProductsBatches 时，我写错了 tester POST /products 期望 403。实际 tester 角色拥有 `product:write` 权限（matrix 明确给出）。
**Resolution**: 改为期望 200。tester 与 viewer 的差异点是 **deactivate 权限**（tester 没有 `product:deactivate`，viewer 没有 `product:write`），不是 product:write。
**影响**: 0。这条本身就是 plan 决策里「tester 不能停用产品」的语义体现。

### 4. atomic commits 合并 5→3
**Why**: 上下文压力 + Task 2 与 Task 3 在「handler + 路由」上紧密耦合，强行拆 2 个 commit 会产生「中间状态不可编译」的脏 commit。
**Resolution**: Task 1 = commit #1（service 独立），Task 2+3 = commit #2（handler+seed+tests），Task 4+README = commit #3（前端）。

## Self-Check

| 项目 | 状态 |
|---|---|
| `go test ./... -count=1 -v` 全 PASS | ✅ 63/63 |
| `bash scripts/check_layering.sh` PASS | ✅ service/db/model 三层绿 |
| `make smoke-cgo` 无 cgo | ✅ |
| `make swag` 跑通 | ✅ docs/swagger/ 3 文件 |
| `make web-build` 真实 SPA | ✅ 1691 modules → dist/index.html + dist/assets/ |
| `make build` 含 embed | ✅ bin/server |
| `/api/v1/products` 三角色矩阵符合决策 | ✅ admin/200 + tester/200 + viewer/403 |
| `/api/v1/products/:id/deactivate` 矩阵 | ✅ admin/200 + tester/403 + viewer/403 |
| `/api/v1/batches` 三角色矩阵 | ✅ admin/200 + tester/200 + viewer/200 |
| `/api/v1/batches/:id/detail` counts.tasks=8 | ✅ **关键 PROD-04 真实聚合** |
| 停用产品后再建批次返 envelope code=10010 | ✅ |
| D-20 完整 seed 落地 | ✅ 3 产品 + 4 批次 + 4 列 + 8 工单 |
| Vue 视图构建通过 | ✅ dist/ 6 个 view（含 ProductList/Form/BatchList/Form/Detail） |
| README 默认账号 + 启动 + 验证 | ✅ |
| scripts/verify-foundation.sh 全过 | ✅ 8/8 |
| Task 5 浏览器眼测 | ⚠️ deferred（自动化 8 道闸已覆盖 API 层） |

**VERDICT: PASSED**（with Task 5 deferred）

## Key Files

### Backend（service）
- `internal/service/product/product.go` + `product_test.go`
- `internal/service/batch/batch.go` + `batch_test.go`
- `internal/service/batch/code.go` + `code_test.go`

### Backend（handler + DB）
- `internal/handler/api.go` —— 注入 Product/Batch service
- `internal/handler/product.go` —— 4 endpoints
- `internal/handler/batch.go` —— 3 endpoints
- `internal/handler/router.go` —— 扩展 `/products` 与 `/batches` 路由
- `internal/handler/handler_rbac_matrix_test.go` —— **RBAC 矩阵 + 真实聚合测试**
- `internal/db/seed.go` —— D-20 完整业务种子
- `cmd/server/main.go` —— 装配 ProductSvc/BatchSvc + SeedBusinessIfEmpty
- `scripts/verify-foundation.sh` —— 第 8 道闸（Product/Batch 矩阵 + BatchDetail=8）

### Frontend
- `web/src/api/product.ts` —— CRUD 客户端
- `web/src/api/batch.ts` —— list/create/detail 客户端
- `web/src/views/ProductListView.vue` + `ProductFormView.vue`
- `web/src/views/BatchListView.vue` + `BatchFormView.vue` + `BatchDetailView.vue`（3 张 COUNT 聚合卡）
- `web/src/router/index.ts` —— 4 个新路由

### Docs
- `README.md` —— 默认账号 + 启动 + 验证 + 架构不变量 + 演示叙事

## Next Step Hints (Phase 2 — 看板)

直接挂在 `internal/handler/router.go` 的 `v1.Group("/api/v1")` 块内：

```go
boards := v1.Group("/boards", middleware.JWT(authSvc))
boards.GET("/:batch_id", middleware.RequirePerm(model.PermBatchRead), api.HandleBoardSnapshot)
boards.PUT("/columns/:column_id/wip", middleware.RequirePerm(model.PermBatchWrite), api.HandleUpdateColumn)
boards.PUT("/tasks/:task_id/move", middleware.RequirePerm(model.PermBatchWrite), api.HandleMoveTask)
```

新建：
- `internal/service/board/board.go`（看板快照 + 拖拽用例 + WIP 上限守卫）
- `internal/service/task/task.go`（工单 CRUD + 阻塞维度）
- `web/src/views/BatchDetailView.vue` 内嵌 `<KanbanBoard :batch-id="..." />` 组件

D-20 种子已含 4 列 + 8 卡 + 1 张阻塞，Phase 2 直接拿来当 demo 载体。