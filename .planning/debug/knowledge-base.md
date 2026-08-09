# GSD Debug Knowledge Base

Resolved debug sessions. Used by `gsd-debugger` to surface known-pattern hypotheses at the start of new investigations.

---

## product-activate-missing — 「重新启用停用产品」功能链六层全缺失（D-22 单向停用设计补齐）
- **Date:** 2026-08-09
- **Error patterns:** 产品启用, activate, 启用按钮缺失, 停用无法恢复, status inactive 不可逆, product:deactivate, ProductListView 互斥按钮, 无启用入口, 按钮置灰 disabled
- **Root cause:** 「重新启用停用产品」从后端到前端六层（router/handler/service/rbac/api/view）均只有 deactivate 无 activate；D-22 只设计了单向停用，反向启用路径从未实现。数据模型已支持双向（ProductStatusActive/Inactive 双枚举均在）。
- **Fix:** 镜像 Deactivate 全栈补齐 Activate：service.Activate（复用 PermProductDeactivate，幂等，Update status=active）→ handler.HandleActivateProduct（swagger @Router activate [post]）→ router POST /:id/activate → web activateProduct wrapper → ProductListView 互斥按钮（active→停用 danger / inactive→启用 primary）。TDD：先写 TestProductActivate 失败 → 实现 → 转绿。
- **Files changed:** internal/service/product/product.go, internal/service/product/product_test.go, internal/handler/product.go, internal/handler/router.go, internal/handler/router_test.go, web/src/api/product.ts, web/src/views/ProductListView.vue, web/dist/index.html
---

## product-detail-404 — GET /api/v1/products/:id 端点三层全未实现（前后端契约缺口）
- **Date:** 2026-08-09
- **Error patterns:** GET /products/1 404, Request failed with status 404, AxiosError, ProductDetailView 加载失败, NOT_FOUND, NoRoute fallback, products 组只 4 端点, GET 详情端点缺失
- **Root cause:** 后端自始从未实现 GET /api/v1/products/:id 单产品详情端点。router products 组只注册 4 端点（GET ""/POST ""/PUT /:id/POST /:id/deactivate），无 GET /:id；handler 与 service 层也缺对应 HandleGetProduct/Get。前端 ProductDetailView + getProduct(id) 一直按契约假设该端点存在 → 请求落入 r.NoRoute → API 域返 404 JSON → 前端 Axios 抛 404。
- **Fix:** 三层补齐 RESTful 详情端点，全部复用既有架构不变量：service.Get（First+ErrNotFound+PermProductRead）→ handler.HandleGetProduct（ParseUint+writeProductError+swagger @Router [get]）→ router GET /:id（注释 4→5 endpoints）；新增 TestRouterProductsDetailRouteRegistered regression。
- **Files changed:** internal/service/product/product.go, internal/handler/product.go, internal/handler/router.go, internal/handler/router_test.go
---
