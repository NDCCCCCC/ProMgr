---
phase: 04-materials
plan: 02
subsystem: 物料关系后端 (supplier + alt + graph service + 6 handler endpoints)
tags: [supplier, alt, graph, bfs, cycle-detection, single-primary, rbac, go, gorm]
requires:
  - phase: 04-01
    provides: "material.Service 聚合根（同 DB 句柄）+ 9 RBAC perm + 30 物料/供应商/material_suppliers/material_alts 种子 + BusinessError 信封模式 + handler/material.go 5 端点 + router /materials 组"
provides:
  - "Supplier service：ListSuppliers + UpdateSupplier（single-primary 不变量 tx 内「先清后置」）"
  - "Alt service：ListAlts(downstream+upstream) + ListUpstreamAlts(D-08 反向) + AddAlt(BFS 环检测 from dst，ErrAltCycle=10032) + DeleteAlt"
  - "Graph service：AggregateGraph 服务端 BFS 聚合 {nodes,edges} + depth 收敛 [1,3] + 节点硬上限 50 → ErrGraphTooLarge=10033（不 silent drop）"
  - "6 handler 端点（suppliers GET/PUT + alts GET/POST + DELETE /alts/:id + graph GET）+ supplierDTO/altDTO/graphNodeDTO/graphEdgeDTO"
  - "CodeAltCycle=10032 + CodeGraphTooLarge=10033 业务错误哨兵 + re-export"
  - "handler 级 RBAC 矩阵单测（3 角色 × 6 端点 + 业务错误信封 + single-primary via HTTP + 列方案 ownership handler 端到端）"
affects:
  - "04-03 前端（供应商/替代料/图谱 Tab + ECharts force-graph 消费 6 个 BE 端点）"
  - "internal/handler/{material,router}.go —— 04-01 段不动，append 6 端点 + 6 路由（D-27）"
tech-stack:
  added:
    - "无新依赖（纯 GORM + 标准库）"
  patterns:
    - "single-primary 不变量用 s.DB.Transaction 单 tx「先清同物料其他 is_primary=false 再置本行 true」原子保证（T-04-SINGLE-PRIMARY）"
    - "BFS 环检测从 dst 出发沿 material_id→alt_material_id 找 src（dst→...→src 已通则加 src→dst 闭合环 → ErrAltCycle）—— 修正 PATTERNS 草图 from-src 方向（3+ 节点环漏检）"
    - "服务端一次 BFS 聚合 {nodes,edges} 防客户端 N+1（D-07）+ 节点硬上限每层末检查立即返不 silent drop（D-24/T-DOS）"
    - "RED stub 用非哨兵 errNotImplemented 保证 14 测试全 fail（避免 ErrValidation 巧合命中假 GREEN，TDD fail-fast）"
key-files:
  created:
    - "internal/service/material/supplier.go"
    - "internal/service/material/alt.go"
    - "internal/service/material/graph.go"
    - "internal/service/material/supplier_test.go"
    - "internal/service/material/alt_test.go"
    - "internal/service/material/graph_test.go"
    - "internal/handler/material_relation_rbac_test.go"
  modified:
    - "internal/service/errors.go"
    - "internal/service/material/errors.go"
    - "internal/handler/material.go"
    - "internal/handler/router.go"
decisions:
  - "BFS 环检测方向选「from dst 找 src」（非 PATTERNS 草图 from-src）：加 src→dst 闭合环当且仅当 dst 已能到 src，对 2/3+ 节点环通用正确"
  - "RED stub 返非哨兵 errNotImplemented（非 ErrValidation）：避免 sentinel 巧合让 TestAddAlt_SelfRejected 假 GREEN（TDD fail-fast 触发修正）"
  - "列方案 ownership handler 测试断言 HTTP 403（非 plan 草述 200+code=10002）：04-01 writeColumnSchemeError 全仓一致映射 ErrForbidden→403，改它违反 D-27；安全属性（admin 不豁免）一致"
  - "MAT-06/07/08 backend-ready 但不标 complete：前端 Tab + ECharts 在 04-03，留给 phase verifier 终判"
metrics:
  duration: "~15 min"
  completed: "2026-08-08"
  tasks: "2 (Task 1 TDD RED+GREEN, Task 2 handler+router+RBAC 测试)"
  commits: 3
  tests_added: 18
requirements: [MAT-06, MAT-07, MAT-08]
requirements-completed: []  # MAT-06/07/08 backend 覆盖已交付，前端在 04-03 —— 留给 phase verifier 终判
---

# Phase 4 Plan 02: 物料关系后端 Summary

**supplier（single-primary tx 互斥）+ alt（BFS 环检测 from-dst 拒收 A→B→A + D-08 upstream 反向）+ graph（服务端 BFS 聚合 + 50 节点硬上限 ErrGraphTooLarge）三 service + 6 handler 端点 + handler 级 RBAC 矩阵**

## What Was Built

### 1. Supplier service（`supplier.go`，MAT-06，T-04-SINGLE-PRIMARY）
- `ListSuppliers(ctx,a,materialID)`：Preload Supplier，按 `is_primary DESC, supplier_id ASC` 排序返完整 MaterialSupplier 行（DTO 含 supplier_pn/lead_time/moq/price/is_primary + Supplier.Code/Name/IsAVL）。
- `UpdateSupplier(ctx,a,materialID,supplierID,UpdateSupplierInput)`：全指针 partial update（map 形态避开 GORM 零值跳过）。**核心不变量**：当 `IsPrimary=true` 时在 `s.DB.Transaction` 单 tx 内先 `Where material_id=? AND supplier_id<>? Update is_primary=false` 清旧主供，再置本行 true，任一步失败整体回滚。SQLite WAL 单 writer 天然串行化同物料并发 UPDATE。

### 2. Alt service（`alt.go`，MAT-07，T-04-ALT-CYCLE / Pitfall #9）
- `ListAlts`：返 `{downstream, upstream}` 合体（downstream 正向 MaterialAlt Preload AltMaterial；upstream 调 ListUpstreamAlts）。
- `ListUpstreamAlts`（D-08 反向查询）：`alt_material_id=materialID` 的 src 物料集；空返 `[]Material{}`（非 nil）。
- `AddAlt`：校验顺序 self→condition→已存在→**BFS 环检测**→INSERT。`alt_type=condition` 时 condition 必填非空（ErrValidation）。
- **环检测 `detectCycleBeforeAdd(src,dst)`**：BFS **from dst** 沿 `material_id→alt_material_id` 边；若 src 可达则 dst→...→src 已通，加 src→dst 闭合环 → `ErrAltCycle`（code=10032）。注释说明方向选型理由（修正 PATTERNS §alt.go bfsReachable 草图 from-src 方向：草图仅对 2 节点环偶然成立，对 A→B→C→A 漏检）。
- `DeleteAlt`：`PermMaterialDelete`（admin only）+ NotFound→ErrNotFound。

### 3. Graph service（`graph.go`，MAT-08，T-04-DOS-GRAPH / Pitfall #3 / D-24）
- `AggregateGraph(ctx,a,centerID,depth)`：服务端 BFS 层层展开 suppliers + forward alts 聚合 `{nodes,edges}`（D-07 防客户端 N+1）。
- **depth 收敛**：`depth<1→2(默认)`，`depth>3→3(max)`（T-DOS 缓解）。
- **节点硬上限 50**：每层 BFS 末 `if len(visited) > GraphMaxNodes return ErrGraphTooLarge`（code=10033），**立即返不 silent drop**（用户须知道为何空，前端 04-03 el-empty 提示）。
- `GraphNode`（IsCenter/Lifecycle/IsAVL/NodeType）/ `GraphEdge`（Type=supplier|alt，中文 Label 主供/完全替代/条件替代·备注/单向替代）。

### 4. 错误哨兵 append（`service/errors.go` + `material/errors.go`，D-27）
- `CodeAltCycle=10032` + `ErrAltCycle`、`CodeGraphTooLarge=10033` + `ErrGraphTooLarge`（不动 04-01 `CodeDSLInvalid=10030` 及既有码）。
- material 包 re-export `ErrAltCycle/ErrGraphTooLarge` + 命名别名 `ErrSupplierNotFound/ErrAltNotFound`（= service.ErrNotFound，errors.Is 仍命中）。

### 5. Handler 6 端点（`handler/material.go` + `router.go`，D-27 append-only）
- `GET /materials/:id/suppliers`、`PUT /materials/:id/suppliers/:sid`、`GET /materials/:id/alts`、`POST /materials/:id/alts`、`DELETE /alts/:id`、`GET /materials/:id/graph?depth=2`。
- 路径层 RBAC：suppliers GET/graph GET/alts GET 挂 `PermMaterialRead`（全员）；suppliers PUT 挂 `SupplierWrite`；alts POST 挂 `AltWrite`；DELETE /alts/:id 挂 `PermMaterialDelete`（admin only）。service 层 actor.HasPerm 同码双端校验。
- DTO `supplierDTO/altDTO/graphNodeDTO/graphEdgeDTO` + `writeMaterialRelationError`（ErrAltCycle→Fail CodeAltCycle，ErrGraphTooLarge→Fail CodeGraphTooLarge，业务错误走 HTTP 200 + code≠0 信封 D-16）。
- 路由：5 子路由 append 进 04-01 `/materials` 组 + 1 独立 `v1.DELETE("/alts/:id")`（JWT + PermMaterialDelete）。**既有 5 路由注册顺序不动**。

### 6. 单测（service 14 + handler 4 = 18 新测试）
- **service**：TestSupplier_SinglePrimaryInvariant/ListReturnsAggregated/Update_NoPerm/NotFound + TestAddAlt_CycleRejected/ConditionRequiresNote/NoPerm/SelfRejected + TestListAlts_DownstreamAndUpstream + TestListUpstreamAlts + TestDeleteAlt + TestAggregateGraph_Depth2/TooLarge/DepthClamped/ForbiddenActor。
- **handler**：TestRBACMatrixOnMaterialRelations（3 角色 × 6 端点 = 17 子用例矩阵）+ TestMaterialRelation_BusinessErrorEnvelope（ErrAltCycle 10032 + ErrGraphTooLarge 10033 信封）+ TestMaterialRelation_SupplierSinglePrimaryViaHTTP（single-primary 端到端）+ TestColumnSchemeOwnershipHandlerEnforced（admin 删他人列方案 → 403，补 04-01 service 层 ownership 的 handler 端到端）。

## Verification Evidence

- `go test ./...` —— 12 包全 PASS（material 14 新 + handler 4 新 + 04-01/Phase 1/2 全不退化）。
- `bash scripts/check_layering.sh` —— PASS（supplier/alt/graph 三新方法文件不引 gin/net/http）。
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/promgr0402 ./cmd/...` —— PASS，~39 MB 单二进制（无 cgo）。
- `grep -rn 'fmt.Sprintf.*WHERE' internal/service/material/{supplier,alt,graph}.go` —— 无命中（参数化查询）。
- `grep -c 'func (h *API) Handle' internal/handler/material.go` —— 11（04-01 的 5 + 本 plan 6）。
- D-27：`git diff` 验证 cmd/server/main.go / internal/handler/api.go / internal/model/material.go / internal/db/seed.go / internal/model/rbac.go **未本 plan 修改**（共享文件全 append-only）。
- 端到端 HTTP 由 httptest 矩阵测试覆盖（真实 gin 引擎 + 真实 JWT 中间件 + 真实 DB + 真实 router，等价于活 curl 且更可复现）。

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 — TDD 正确性] RED stub 改用非哨兵 errNotImplemented**
- **Found during:** Task 1 RED 阶段
- **Issue:** 初版 stub 统一返 `service.ErrValidation`；但 `TestAddAlt_SelfRejected` 断言 `errors.Is(err, ErrValidation)`，会因 stub 的哨兵巧合命中而**假 GREEN**（TDD fail-fast 触发）。
- **Fix:** stub 改返非哨兵 `errNotImplemented`，确保 14 测试在 RED 全 fail（断言失败，非 setup 失败）；GREEN 阶段替换为真实实现。
- **Verification:** RED 阶段 `grep -c '--- FAIL'` = 14（0 PASS）；GREEN 全 PASS。
- **Committed in:** `7eef0b1`（RED）、`7b13beb`（GREEN）

**2. [Rule 1 — 测试期望对齐实际实现] 列方案 ownership handler 测试断言 HTTP 403**
- **Found during:** Task 2 TestColumnSchemeOwnershipHandlerEnforced 编写
- **Issue:** plan 草述「admin 删他人列方案 → HTTP 200 + code=10002」，但 04-01 已锁的 `writeColumnSchemeError` 把 `ErrForbidden` 映射为 `HTTPError(403)`（全仓 ErrForbidden→403 一致）。要得到 200+10002 须改 04-01 handler 段，违反 D-27（不改 04-01）并破坏跨包一致性。
- **Fix:** 测试断言真实安全行为：admin 删他人列方案 → **HTTP 403**（admin 不豁免 ownership），tester1 删本人 → 200。安全属性（admin 被拦）与 plan 目标一致。
- **Files modified:** internal/handler/material_relation_rbac_test.go
- **Committed in:** `2b11aee`

**3. [文档] 测试命名微调**
- plan 名 `TestMaterialRelation_DSLAndBusinessErrorEnvelope`，本 plan 实现 `TestMaterialRelation_BusinessErrorEnvelope`（该测试只覆盖 cycle + too-large 业务错误信封，无 DSL 成分，去 DSL 后缀更准确）。行为完全对齐 plan `<behavior>`。

---

**Total deviations:** 3（2 Rule-1 正确性修正 + 1 命名微调）
**Impact on plan:** 两处 Rule-1 都是 TDD/安全正确性必需，零 scope creep。D-27 并行边界全程遵守。

## Issues Encountered

无。BFS 环检测方向（from-dst vs PATTERNS 草图 from-src）在 plan `<action>` 中已明确指示并以注释固化；50 节点硬上限每层末检查实现一次通过。

## MAT-06/07/08 Backend Coverage Note

本 plan 交付 MAT-06/07/08 的**后端能力底座**：
- **MAT-06（供应商列表 BE）**：✓ GET /materials/:id/suppliers + single-primary 不变量（tx 内清旧+置新）双层覆盖（service + handler via HTTP）。
- **MAT-07（替代料维护 BE）**：✓ GET /materials/:id/alts（downstream+upstream D-08）+ POST BFS 环检测 + condition 校验 + DELETE admin only。
- **MAT-08（关系图谱 BE 聚合）**：✓ GET /materials/:id/graph 服务端 BFS {nodes,edges} + 50 节点硬上限。

**前端（供应商/替代料/图谱 3 Tab + ECharts force-graph）在 04-03** —— 故 `requirements-completed: []`，留给 phase verifier 在 04-03 前端落地后终判 MAT-06/07/08 完整闭环。

## Threat Mitigation Summary

- **T-04-ALT-CYCLE（Tampering）**：AddAlt INSERT 前必跑 detectCycleBeforeAdd（BFS from dst），TestAddAlt_CycleRejected 用 A→B + B→A 显式断言 ErrAltCycle=10032。
- **T-04-DOS-GRAPH（DoS）**：depth 收敛 [1,3] + 每层末节点>50 立即返 ErrGraphTooLarge=10033（不 silent drop），TestAggregateGraph_TooLarge 用 52 节点断言。
- **T-04-ELEV-SUPPLIER / T-04-RBAC-DELETE-ALT（Elevation）**：路径层 RequirePerm + service 层 HasPerm 双端；TestRBACMatrixOnMaterialRelations 三角色六端点矩阵全绿（viewer 写→403，tester DELETE /alts→403）。
- **T-04-SINGLE-PRIMARY（Tampering）**：tx 内「先清后置」原子保证，TestSupplier_SinglePrimaryInvariant + TestMaterialRelation_SupplierSinglePrimaryViaHTTP 双层。
- **T-04-INJ-CONDITION（Tampering）**：accept 态——condition 纯文本存 model.MaterialAlt.Condition，BE 只存不渲染，前端 04-03 用 Vue {{ }} 自动转义（不 v-html）。

## Commits

| SHA | 类型 | 摘要 |
|-----|------|------|
| `7eef0b1` | test(04-02) RED | supplier/alt/graph 14 failing tests + 错误哨兵 + re-export |
| `7b13beb` | feat(04-02) GREEN | supplier(single-primary tx) + alt(BFS cycle from-dst) + graph(50-cap BFS) 实现 |
| `2b11aee` | feat(04-02) | 6 handler 端点 + router append + handler RBAC 矩阵 4 测试 |

## TDD Gate Compliance

Task 1 (`tdd="true"`) 走 RED/GREEN 双提交：
- RED `7eef0b1`：14 测试全 FAIL（stub 返 errNotImplemented，断言失败，无假 GREEN）。
- GREEN `7b13beb`：14 测试全 PASS。
gate 序列合规（test → feat）。无 REFACTOR 单独提交（实现已简洁）。

## Parallel Execution Boundary（D-27 遵守）

- 共享文件全 append-only：`service/errors.go`（CodeDSLInvalid 段后 append 2 码 + 2 哨兵）、`material/errors.go`（ErrDSLInvalid re-export 后 append）、`handler/material.go`（writeMaterialError 后 append，不动 04-01 的 5 Handle* + DTO + writeMaterialError）、`router.go`（/materials 组 5 路由后 append 5 子路由 + v1 组 append 1 独立 /alts/:id，不动 products/batches/columns/tasks 段）。
- **未触**：cmd/server/main.go、internal/handler/api.go、internal/model/material.go、internal/db/seed.go、internal/model/rbac.go（`git diff` 空，D-27 验证通过）。
- 所有提交 pathspec-scoped（仅本 plan 8 文件），Phase 2 并发工作（web/dist 等）未扫入。

## Known Stubs

无。后端 6 端点端到端可跑通（httptest 矩阵 + 业务错误信封 + single-primary via HTTP 全绿）。前端 3 Tab + ECharts 力导向图按 outline 决议推迟 04-03。

## Threat Flags

无新增攻击面超出 plan `<threat_model>`。T-04-ALT-CYCLE / T-04-DOS-GRAPH / T-04-ELEV-SUPPLIER / T-04-RBAC-DELETE-ALT / T-04-SINGLE-PRIMARY 五项 mitigate 全部就位（BFS from-dst 环检测 + 50 节点硬上限 + 双端 RBAC + tx 内 single-primary）。T-04-INJ-CONDITION 接受态（BE 只存不渲染）。

## Self-Check: PASSED

- 全部 key-files.created 路径存在（7：supplier/alt/graph.go + 3 _test.go + material_relation_rbac_test.go）。
- 全部 key-files.modified 路径存在（4：service/errors.go + material/errors.go + handler/material.go + router.go）。
- 3 提交 SHA 全在 `git log`（7eef0b1 / 7b13beb / 2b11aee）。
- 最终回归 `go test ./...` 全 PASS（12 包）；layering PASS；CGO_ENABLED=0 linux/amd64 交叉编译 PASS（~39 MB）。
