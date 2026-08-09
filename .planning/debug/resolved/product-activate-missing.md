---
slug: product-activate-missing
status: resolved
trigger: |
  产品型号中对于停用的产品无法启用，没有启用按钮。
goal: find_and_fix
created: 2026-08-09
updated: 2026-08-09
---

# Debug Session — product-activate-missing

## Symptoms

- **Expected**: 在产品列表页，对已停用（status=inactive）的产品，操作列应提供「启用」入口；点击后产品 status 恢复为 active，可重新在该产品下创建试制批次。
- **Actual**: 停用产品的操作列只有「详情 / 编辑」可用，「停用」按钮被 `:disabled="row.status === 'inactive'"` 置灰，**全表无任何「启用」入口**。停用是单向的，不可逆。
- **Error**: 无报错（功能缺失，非运行时异常）。
- **Timeline**: 自 Phase 1（D-22）起即如此。D-22 决策只设计了单向「停用 → inactive，不删行」，需求与实现均未覆盖反向「启用」。属历史需求未覆盖导致的功能缺口，非回归。
- **Reproduction**: admin 登录 → 产品列表 → 对任一 active 产品点「停用」→ 该行 status 变 inactive，「停用」按钮置灰 → 操作列再无任何恢复 active 的入口。

## Current Focus

```yaml
reasoning_checkpoint:
  hypothesis: >
    「重新启用停用产品」功能链从后端到前端完全缺失（六层均只有 deactivate 无 activate），
    非按钮显示逻辑 bug。停用是单向设计（D-22），反向 activate 路径从未实现。
    修复 = 镜像既有 Deactivate 全栈补齐 Activate 链路。
  confirming_evidence:
    - "internal/handler/router.go:59-61 — 仅注册 POST /:id/deactivate（RequirePerm PermProductDeactivate），无 activate 路由"
    - "internal/handler/product.go:203-216 — 仅 HandleDeactivateProduct，无 HandleActivateProduct"
    - "internal/service/product/product.go:168-194 — 仅 Deactivate 方法，无 Activate 方法"
    - "internal/model/rbac.go:11 — 仅 PermProductDeactivate=\"product:deactivate\"，无 activate 权限码"
    - "web/src/api/product.ts:50-52 — 仅 deactivateProduct wrapper，无 activateProduct"
    - "web/src/views/ProductListView.vue:117-125 — 停用按钮 :disabled=\"row.status === 'inactive'\"，inactive 行无任何启用入口"
    - "internal/model/product.go:10-11 — ProductStatusActive=\"active\"/ProductStatusInactive=\"inactive\" 均存在，数据模型支持双向"
  falsification_test: "若任一层（router/handler/service/rbac/api/view）已存在 activate 实现，则本假设错；已逐层 grep 否定（activate|Activate|启用 在 product 域零命中）。"
  fix_rationale: >
    镜像 Deactivate 逐层补齐 Activate，全部复用既有架构不变量与解析模式（最小改动，不触及任何现有端点）：
    1. service.Activate(ctx,a,id) — 复用 Deactivate 的 First(&p,id)+ErrNotFound 模式；幂等（已 active 返原对象）；
       Update(\"status\", ProductStatusActive) + UpdatedAt=time.Now()。
    2. handler.HandleActivateProduct — 复用 HandleDeactivateProduct 的 strconv.ParseUint+writeProductError；
       返 Envelope{Code:0,Message:\"ok\",Data:toProductDTO(p)}；含 swagger @Router /products/{id}/activate [post]。
    3. router products 组新增 POST /:id/activate —— **复用 PermProductDeactivate 权限**（启停同属产品生命周期管理，
       语义统一；不扩大 RBAC 矩阵与 seed；admin-only 与停用自洽）。
    4. web/src/api/product.ts 新增 activateProduct(id) wrapper（镜像 deactivateProduct）。
    5. web/src/views/ProductListView.vue 操作列改为 active 行显示「停用」、inactive 行显示「启用」（互斥，
       替换现有 :disabled 置灰逻辑）；新增 onActivate 处理函数（ElMessageBox.confirm + activateProduct + 刷新）。
  blind_spots: >
    权限码选择：采用「复用 PermProductDeactivate」（默认，理由见 fix_rationale）。
    备选「新增 product:activate 独立权限」会扩大 RBAC 矩阵（admin/tester/viewer 三角色 + seed + rbac matrix test），
    若用户偏好细粒度可切换 —— 已向用户声明，用户未否决复用方案。
  tdd_checkpoint:
    mode: strict_red_green
    red_first: "internal/service/product/product_test.go 先写 TestProductActivate（admin 成功 active + 幂等返原对象 + tester/viewer 无权限 ErrForbidden + 不存在 ErrNotFound），编译/运行失败（Activate 方法不存在）"
    green_then: "实现 service.Activate → 测试转绿 → 再补 handler/router/api/view → go test ./... + vue-tsc + npm run build 全绿"
```

- **next_action**: TDD RED — 先在 `internal/service/product/product_test.go` 写 `TestProductActivate` 失败测试，确认因缺 `Activate` 方法而编译失败；再 GREEN 实现 service.Activate → handler.HandleActivateProduct → router POST /:id/activate → 前端 activateProduct + ProductListView 互斥按钮；最后 `go test ./...` + `vue-tsc` + `npm run build` 全绿，原子提交。

## Evidence

- [2026-08-09] `internal/handler/router.go:59-61` — products 组仅 `POST /:id/deactivate`（`middleware.RequirePerm(model.PermProductDeactivate)` + `api.HandleDeactivateProduct`），**无 activate 路由**。
- [2026-08-09] `internal/handler/product.go:203-216` — 仅 `HandleDeactivateProduct`（调 `h.Product.Deactivate`），**无 HandleActivateProduct**。
- [2026-08-09] `internal/service/product/product.go:168-194` — 仅 `Deactivate` 方法（perm 守卫 + `First(&p,id)` + 幂等 inactive 检查 + `Update("status", ProductStatusInactive)`），**无 Activate 方法**；Deactivate 即 Activate 的镜像模板。
- [2026-08-09] `internal/model/rbac.go:11` — 仅 `PermProductDeactivate = "product:deactivate"`，**无 activate 权限码**。
- [2026-08-09] `web/src/api/product.ts:50-52` — 仅 `deactivateProduct(id)` → `http.post('/products/${id}/deactivate')`，**无 activateProduct**。
- [2026-08-09] `web/src/views/ProductListView.vue:117-125` — 「停用」按钮 `v-perm="'product:deactivate'"` + `:disabled="row.status === 'inactive'"`，inactive 行按钮置灰，**全表无启用入口**。
- [2026-08-09] `internal/model/product.go:10-11` — `ProductStatusActive="active"` / `ProductStatusInactive="inactive"` 双枚举存在，数据模型支持双向状态。
- [2026-08-09] `internal/service/product/product_test.go:117-139` — 既有 `TestProductDeactivate`（admin 成功 / tester ErrForbidden / 幂等），是 `TestProductActivate` 的镜像测试模板。

## Eliminated

（无 —— 静态证据直接证实根因为功能缺失，无需多轮假设）

## Resolution

- **root_cause**: 「重新启用停用产品」功能链从后端到前端**完全缺失**（六层 router/handler/service/rbac/api/view 均只有 deactivate 无 activate）。D-22 决策只设计了单向「停用 → inactive，不删行」，反向「启用」路径从未实现 —— 非按钮显示 bug，非运行时异常，属历史需求未覆盖导致的功能缺口。数据模型已支持双向（`ProductStatusActive` / `ProductStatusInactive` 双枚举均在）。
- **fix**: 严格镜像既有 `Deactivate` 全栈补齐 `Activate` 链路（最小改动，不触及任何现有端点；权限码**复用** `PermProductDeactivate`，启停同属产品生命周期管理，不扩 RBAC 矩阵）：
  1. `service.Activate(ctx,a,id)` —— 复用 `Deactivate` 的 `First(&p,id)+gorm.ErrRecordNotFound→ErrNotFound` 模式；perm 守卫 `PermProductDeactivate`；幂等（已 active 返原对象）；`Update("status", ProductStatusActive)` + `UpdatedAt=time.Now()`。
  2. `handler.HandleActivateProduct` —— 复用 `HandleDeactivateProduct` 的 `strconv.ParseUint+writeProductError`；返 `Envelope{Code:0,Message:"ok",Data:toProductDTO(p)}`；含 swagger `@Router /products/{id}/activate [post]`。
  3. `router` products 组追加 `POST /:id/activate`（复用 `PermProductDeactivate`），组内注释 5→6 endpoints。
  4. `web/src/api/product.ts` 追加 `activateProduct(id)` wrapper（镜像 `deactivateProduct`）。
  5. `web/src/views/ProductListView.vue` 操作列由单一 disabled 「停用」按钮改为 **互斥按钮**：active 行显「停用」(danger)、inactive 行显「启用」(primary)；新增 `onActivate`（`ElMessageBox.confirm` + `activateProduct` + `ElMessage.success` + `fetchData` 刷新）。
- **verification** (全绿):
  - `go build ./...` —— clean
  - `go test ./internal/service/product/...` —— PASS（含新增 `TestProductActivate`：admin 成功 / tester+viewer ErrForbidden / 幂等 / 不存在 ErrNotFound）
  - `go test ./...` —— 全包 PASS，无回归（含新增 `TestRouterProductsActivateRouteRegistered`）
  - `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...` —— clean（项目硬约束：禁 cgo）
  - `cd web && npx vue-tsc --noEmit` —— 0 errors
  - `cd web && npm run build` —— PASS（重新生成 `web/dist/index.html` 嵌入产物）
  - TDD: RED 先行 —— 首次 `go test ./internal/service/product/...` 编译失败（`svc.Activate undefined`），确认方法未实现；GREEN 实现后转绿。
- **files_changed**:
  - D:\code\ClaudeCode\ProMgr\internal\service\product\product.go
  - D:\code\ClaudeCode\ProMgr\internal\service\product\product_test.go
  - D:\code\ClaudeCode\ProMgr\internal\handler\product.go
  - D:\code\ClaudeCode\ProMgr\internal\handler\router.go
  - D:\code\ClaudeCode\ProMgr\internal\handler\router_test.go
  - D:\code\ClaudeCode\ProMgr\web\src\api\product.ts
  - D:\code\ClaudeCode\ProMgr\web\src\views\ProductListView.vue
  - D:\code\ClaudeCode\ProMgr\web\dist\index.html （`npm run build` 重新生成的嵌入产物）
- **merged_prior_bug**: 同时合入既有未提交的 product-detail-404 修复（`service.Get` / `handler.HandleGetProduct` / `GET /:id` 路由 + `TestRouterProductsDetailRouteRegistered`），原子提交。
