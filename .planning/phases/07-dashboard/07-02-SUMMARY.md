---
phase: 07-dashboard
plan: 02
subsystem: analytics HTTP 边界 + RBAC + main 装配 + NCR#3 seed
tags: [analytics, handler, router, rbac, main-wiring, seed, problem-library, append-only, double-ended-rbac]
requires:
  - Phase 7 07-01 analytics.Service（5 聚合方法 + AnalyticsFilter + BuildFilter + ParseTimeRange + 2 sentinel）
  - Phase 5 NCR / ProblemLibrary model
  - Phase 6 06-01b router/api/main/rbac append-only 框架
provides:
  - "internal/handler/analytics.go：6 GET handler（Pareto/Trend/FiveMOneE/Stage/SearchLibrary）+ writeAnalyticsError + parseUintPtr"
  - "6 路由 append：/analytics/{pareto,trend,five-m-one-e,stage} + /library/search，全挂 JWT + RequirePerm 双端守卫"
  - "2 RBAC perm：PermAnalyticsRead + PermLibraryRead（全员 read-only，三角色矩阵）"
  - "main.go append-only analyticsSvc 装配 + NewAPI 19 参（D-27 末尾追加）"
  - "NCR#3 closed seed（welding-defect / critical / rework）+ seedProblemLibraryForNcr3 幂等 helper（D-13）"
  - "problem_library 启动即非空 → ANLY-05 library-search demo 可演示"
affects:
  - "internal/handler/api.go（Analytics 字段 + NewAPI 签名末尾扩展）"
  - "internal/handler/router.go（v1 group 末尾 append 2 route groups）"
  - "internal/model/rbac.go（2 perm const + AllPermCodes + tester/viewer 矩阵）"
  - "cmd/server/main.go（analyticsSvc 装配 + 传入 NewAPI）"
  - "internal/db/seed.go（NCR#3 spec + Disposition wiring + seedProblemLibraryForNcr3 + perm descriptions）"
  - "3 测试文件 NewAPI 调用签名同步 + seed_test 计数 + analytics NoPerm helper 修正"
tech-stack:
  added: []
  patterns:
    - "Handler 1:1 镜像 material.go：parse → FromGin → service 调用 → Envelope"
    - "writeAnalyticsError 镜像 writeMaterialError（ErrForbidden→403 / sentinel→envelope code / default→500）"
    - "parseUintPtr 镜像 parseUint64Param（空/非法 → nil，不抛错）"
    - "双端 RBAC：middleware.RequirePerm（path-level）+ service 内联 HasPerm（T-07-08/09）"
    - "D-27 append-only：api/router/rbac/main/seed 全末尾追加，零既有字段重排"
    - "D-13 幂等 seed：lookup-by-code → check-existing → create-if-absent"
key-files:
  created:
    - internal/handler/analytics.go
  modified:
    - internal/handler/api.go
    - internal/handler/router.go
    - internal/model/rbac.go
    - internal/db/seed.go
    - cmd/server/main.go
    - internal/handler/router_test.go
    - internal/handler/handler_rbac_matrix_test.go
    - internal/handler/testrecord_handler_test.go
    - internal/db/seed_test.go
    - internal/service/analytics/analytics_test.go
decisions:
  - "analytics 全员 read-only（analytics:read + library:read 给 tester+viewer；admin 经 AllPermCodes 覆盖）—— 与 NCR/board read-only 模式对齐"
  - "library 用独立 URL group /library/search（非 /analytics/library），因问题库是一等资源（D-08）"
  - "seedNcrsInto Disposition wiring：非空 spec.Disposition 用 spec 值，否则回退 Undecided —— 既有 NCR#1/#2 零值不受影响"
  - "analytics_test viewerActorNoAnalytics 显式剥离 analytics perm —— Plan 02 落地后 viewer 矩阵已含 analytics:read，NoPerm 测试必须构造边界 actor 才能验证 forbidden 路径"
metrics:
  duration: ~10 min
  completed: 2026-08-09
---

# Phase 7 Plan 02: 仪表盘 HTTP 边界 + RBAC + main 装配 + NCR#3 seed Summary

把 Plan 01 的 analytics.Service 暴露为 6 个 GET 端点（4 聚合 + 1 问题库检索），append 路由 / RBAC / main 装配 / NCR#3 closed seed（D-13）；全部 append-only（D-27），双端 RBAC（path-level RequirePerm + service 内联 HasPerm），service 层保持零 gin/net/http import。

---

## Tasks

### Task 1 — analytics handler（5 GET + library search + writeAnalyticsError + parseUintPtr）（354e609）

- **analytics.go**：6 handler methods on `*API`
  - `HandlePareto` / `HandleTrend` / `HandleFiveMOneE` / `HandleStage`：parse query（product_id/batch_id/time_range）→ FromGin → service 调用 → `Envelope{0,"ok",{points/items}}`
  - `HandleSearchLibrary`：额外 parse `kw`，Data 含 `items` + `total`
  - 全 6 handler 带 swag 注解（`@Router /analytics/*` + `@Router /library/search`）
- **writeAnalyticsError**：mirror writeMaterialError（ErrForbidden→403 / ErrValidation→10003 / ErrAnalyticsEmpty→10075 / ErrLibrarySearchFailed→10076 / default→500）
- **parseUintPtr**：空/非法 query → nil（T-07-10 mitigate：service 收 *uint 强类型，无 SQL 注入面）

### Task 2 — router + API struct + RBAC + main wiring（30d8f38）

- **api.go**（D-27 append-only）：append `Analytics *analytics.Service` 字段 + `analyticsSvc` 参数在 NewAPI **末尾**（19th param）
- **router.go**：append 2 route groups 在 v1 group 末尾（Phase 6 之后）：
  - `/analytics`（4 GET，全挂 `RequirePerm(PermAnalyticsRead)`）
  - `/library`（1 GET `/search`，挂 `RequirePerm(PermLibraryRead)`）
  - 每组先挂 `middleware.JWT(authSvc)`（T-07-08 mitigate）
- **rbac.go**（D-22/D-25 append-only）：
  - 2 perm const：`PermAnalyticsRead = "analytics:read"` + `PermLibraryRead = "library:read"`
  - AllPermCodes append 2 码（43→45）
  - tester + viewer 矩阵各 append 2 码（admin 经 AllPermCodes 覆盖）
- **main.go**（D-27 append-only）：`analyticsSvc := analytics.NewService(gdb)` + 传入 NewAPI 末尾
- **seed.go**：append 2 perm description（permDescriptions map）
- **测试签名同步**（Rule 3）：router_test（19 nil）/ handler_rbac_matrix_test（analytics.NewService(gdb)）/ testrecord_handler_test（nil）
- **seed_test 计数更新**（Rule 3）：135→143 total / 43→45 perm / 88→94 rp / admin 43→45 / tester 30→32 / viewer 15→17

### Task 3 — NCR#3 closed seed + problem_library sink helper（D-13）（aa6a703）

- **seed.go**：
  - NCR#3 spec append：`NCR-20260808-003` / 焊点虚焊批量不良 / welding-defect / critical / **closed** / rework / HasTeam+HasCauses+HasICA
  - `seedNcrsInto` Disposition wiring 修正（Rule 2）：`spec.Disposition` 非空时用 spec 值，否则回退 Undecided（NCR#1/#2 零值不受影响）
  - `seedProblemLibraryForNcr3` 幂等 helper：lookup NCR#3 → check problem_library → create if absent（root_causes_json 3 entries + PCA 摘要）
  - Wire 进 `SeedBusinessIfEmpty`（seedNcrsInto 之后）
- **seed_test.go**：`TestNcr3ClosedSeed_ProblemLibrary` 验证 closed status / rework disposition / problem_library count=1 / is_root ≥1 / 二次 seed 幂等

---

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - 阻塞] 3 个 test 文件的 NewAPI 调用签名不同步**
- **Found during:** Task 2
- **Issue:** Plan Task 2 让 NewAPI 末尾 append `analyticsSvc` 参数（18→19 参），但 router_test.go（2 处 18 nil）/ handler_rbac_matrix_test.go（11 real + 7 nil）/ testrecord_handler_test.go（10 real + 7 nil + 1 nil）仍按 18 参调用，编译失败。
- **Fix:** 三文件各补 1 个参数：router_test 加 1 nil（19 nil）；handler_rbac_matrix_test 加 `analytics.NewService(gdb)`（真实装配，与其它 real service 一致）；testrecord_handler_test 加 nil（不触 analytics 路由）。
- **Files modified:** internal/handler/router_test.go, internal/handler/handler_rbac_matrix_test.go, internal/handler/testrecord_handler_test.go
- **Commit:** 30d8f38

**2. [Rule 3 - 阻塞] seed_test.go 硬编码的 seed 计数失配**
- **Found during:** Task 2
- **Issue:** Task 2 给 AllPermCodes + tester/viewer 矩阵各 append 2 个 perm 码，导致 SeedIfEmpty 首次插入数变化（perm 43→45 / role-perm 88→94 / total 135→143）。seed_test.go 的 `TestSeedIdempotent` + `TestSeedRolePermissionMatrix` 断言旧计数，测试红。
- **Fix:** 更新断言：135→143（4 users + 45 perm + 94 rp）；admin 43→45 / tester 30→32 / viewer 15→17；permCount 43→45；rpCount 88→94。注释同步更新「Phase 7 07-02 后」。
- **Files modified:** internal/db/seed_test.go
- **Commit:** 30d8f38

**3. [Rule 3 - 阻塞] analytics_test viewerActorNoAnalytics 失效**
- **Found during:** Task 2（全量 `go test ./...` 暴露）
- **Issue:** Plan 01 的 `viewerActorNoAnalytics` 直接读 `model.RolePermissionMatrix[RoleViewer]` 构造无 analytics 权限的 actor。Plan 02 Task 2 把 PermAnalyticsRead + PermLibraryRead append 到 viewer 矩阵后，该 helper 返回的 actor **拥有** analytics:read，导致 `TestStageDistribution_NoPerm` / `TestNGTrend_NoPerm` 期望 ErrForbidden 却拿到 nil。
- **Fix:** helper 改为显式从 viewer 矩阵过滤掉 PermAnalyticsRead + PermLibraryRead，构造真正的「无 analytics 权限」边界 actor。同时 `adminActorWithAnalytics` 简化（Plan 02 后 admin 矩阵已含 analytics 码，无需手动 append；移除冗余补丁）。
- **Files modified:** internal/service/analytics/analytics_test.go
- **Commit:** 30d8f38

**4. [Rule 2 - 补关键功能] seedNcrsInto Disposition 字段被忽略**
- **Found during:** Task 3
- **Issue:** `seedNcrSpec` struct 定义了 `Disposition model.NcrDisposition` 字段，但 `seedNcrsInto` 硬编码 `Disposition: model.NcrDispositionUndecided`，忽略 spec 值。NCR#3 需 `Disposition=Rework`（D-13 demo 叙事：已结案 + 返工处置），但既有逻辑会让它拿 Undecided。
- **Fix:** 加 3 行：`disposition := NcrDispositionUndecided; if spec.Disposition != "" { disposition = spec.Disposition }`。NCR#1/#2 未设 Disposition（零值 ""），行为不变；NCR#3 拿到 Rework。
- **Files modified:** internal/db/seed.go
- **Commit:** aa6a703

**5. [Rule 2 - 补关键验证] TestNcr3ClosedSeed_ProblemLibrary 新增**
- **Found during:** Task 3
- **Issue:** Plan Task 3 acceptance criteria 列了 SQL count 检查（problem_library count==1 / is_root ≥1 / 幂等），但无对应自动化测试。D-13 是 ANLY-05 demo 的数据禀赋，应有回归保护。
- **Fix:** 新增 `TestNcr3ClosedSeed_ProblemLibrary`：验证 NCR#3 closed + rework + welding-defect / problem_library count=1 / root_causes_json 含 man / PCA 含 SOP / is_root ≥1 / 二次 seed 幂等。
- **Files modified:** internal/db/seed_test.go
- **Commit:** aa6a703

### Plan Adhered

其余全部按 plan 执行：6 handler 镜像 material.go / writeAnalyticsError 镜像 writeMaterialError / parseUintPtr 镜像 parseUint64Param / 6 路由全挂 JWT + RequirePerm 双端守卫 / 2 RBAC perm append 到 const + AllPermCodes + tester+viewer 矩阵 / main.go append-only 装配 / NCR#3 closed seed 幂等。

---

## TDD / Quality Gates

| Gate | Result |
|------|--------|
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test ./... -count=1` | PASS（含 Plan 01 的 17 analytics 测试 + 既有全测试 + 新增 NCR#3 测试） |
| `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/server` | PASS |
| `bash scripts/check_layering.sh` | PASS（service 层零 gin/net/http import） |
| `make layering` | PASS |

---

## Threat Model Mitigation Verification

| Threat ID | Mitigation in code | Status |
|-----------|-------------------|--------|
| T-07-08 (Spoofing: 6 endpoints) | 每路由组挂 `middleware.JWT(authSvc)`；无 token / 失效 token → 401 | ✓ |
| T-07-09 (Elevation: 越权读) | 每路由挂 `RequirePerm(PermAnalyticsRead/PermLibraryRead)` + service 内联 `HasPerm`（双端 RBAC） | ✓ |
| T-07-10 (Tampering: product_id/batch_id 非数字) | `parseUintPtr` 对非法串返 nil（不加 filter）；service 收 *uint 强类型 | ✓ |
| T-07-11 (Tampering: time_range 非枚举) | `ParseTimeRange` default 返 nil（等价 "all"）；无注入面 | ✓ |
| T-07-12 (Tampering: kw 含 SQL 元字符) | LIKE 全 `?` 参数化（Plan 01）；handler 不拼 SQL | ✓ |
| T-07-13 (Repudiation: 无审计日志) | accept（v1 仅 read-only 聚合，无状态变更） | ✓ |
| T-07-14 (Info Disclosure: NCR#3 seed 演示数据) | accept（ProblemLibrary 面向全员检索，library:read 全员授予） | ✓ |

---

## Known Stubs

无。6 个 handler 全部实装真实 service 调用（无 placeholder）；NCR#3 seed 含真实 causes（6 类别 + 1 is_root）+ problem_library 真实沉淀。前端 Wave 3（analytics.ts API wrapper + Pinia store + AnalyticsView + 4 ECharts 组件）由 Plan 03 落地。

---

## Threat Flags

无新威胁面。6 个端点全是 read-only 聚合（无状态变更）；NCR#3 seed 是演示数据（非生产敏感）；problem_library 本就是面向全员检索的资源（library:read 全员）。

---

## Self-Check: PASSED

**Created files exist:**
- FOUND: internal/handler/analytics.go

**Modified files exist:**
- FOUND: internal/handler/api.go（Analytics 字段 + NewAPI 19 参）
- FOUND: internal/handler/router.go（/analytics + /library route groups append）
- FOUND: internal/model/rbac.go（PermAnalyticsRead + PermLibraryRead + 矩阵）
- FOUND: internal/db/seed.go（NCR#3 + seedProblemLibraryForNcr3 + Disposition wiring + perm descriptions）
- FOUND: cmd/server/main.go（analyticsSvc 装配）
- FOUND: internal/handler/router_test.go（19 nil）
- FOUND: internal/handler/handler_rbac_matrix_test.go（analytics.NewService param）
- FOUND: internal/handler/testrecord_handler_test.go（nil param）
- FOUND: internal/db/seed_test.go（计数更新 + NCR#3 测试）
- FOUND: internal/service/analytics/analytics_test.go（NoPerm helper 修正）

**Commits exist:**
- FOUND: 354e609（feat — Task 1 analytics handler）
- FOUND: 30d8f38（feat — Task 2 wiring + RBAC + main + test fixes）
- FOUND: aa6a703（feat — Task 3 NCR#3 seed + problem_library helper）

**Build / vet / test / layering / cross-compile:** all PASS
