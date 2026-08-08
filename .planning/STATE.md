---
gsd_state_version: 1.0
milestone: v1.0
milestone_name: milestone
status: ready_to_plan
last_updated: "2026-08-08T07:24:09.865Z"
progress:
  total_phases: 8
  completed_phases: 1
  total_plans: 9
  completed_plans: 4
  percent: 13
---

# Project State — ProMgr

## Project Reference

**Core value**: 一条完整的质量闭环必须端到可演示：建产品型号 → 开试制批次 → 派测试工单（看板）→ 上报检验数据（动态表单，按 USL/LSL 自动判 OK/NG）→ 判 NG 一键生成异常单 → 8D 流程（鱼骨图根因）→ 套用模板生成测试报告 → 沉淀进问题库 → 报表看帕累托不良分布。**资源紧张时优先保主线；其余皆为增强。**

**Project nature**: 个人演示项目集项目（16 人日 / 3 周），对标"以禅道形式管理制造业生产流程"类 JD；评价标准是"能否在演示中讲出深度"。

**Mode**: Vertical MVP（每阶段交付端到端 DB+API+UI 切片）。

---

## Current Position

Phase: 02 (board) — EXECUTING
Plan: 2 of 3 (02-01 COMPLETE, next: 02-02)

- **Phase**: 2 (Board) — Wave 1 backend slice **DONE** (02-01)
- **Plan**: 02-01 ✓ → 02-02 (Wave 2, frontend core) → 02-03 (Wave 3, UI-SPEC visual) — **MUST run sequentially**, 02-03 replaces scoped CSS that 02-02 establishes
- **Status**: 02-01 backend ready; 11 board endpoint + RBAC 双端 + D-16 业务错误信封 + 删列事务 + 空列快速路径全 PASS
- **Progress bar**: [█░░░░░░░░░] 10% (Phase 2 Wave 1 of 3 done; 1/7 phases + 4/8 plans complete)

---

## Performance Metrics

| Metric | Target | Current |
|--------|--------|---------|
| Phases complete | 7 | 1 (Phase 1) |
| Requirements covered | 86/86 | 86 (in roadmap) |
| Core loop demoable | end-to-end | backend slice ready (Phase 2 board API) |
| Cross-compile | CGO_ENABLED=0 linux/amd64 OK | OK (Phase 1 + Phase 2 02-01 verified) |
| Service-layer unit tests | OK/NG, blocked, reorder, RBAC | OK (31 board service tests PASS) |

### Plan execution log

| Phase/Plan | Duration | Tasks | Files | Notes |
|------------|----------|-------|-------|-------|
| 02-01 | 18 min | 3 | 20 | Board backend slice: 11 endpoint + 6 perm + D-13/16/18 + 删列事务 + 空列快速路径 |

## Accumulated Context

### Architectural invariants locked at Phase 1 (non-negotiable)

1. Route order: API → Swagger → `/uploads` → `/assets` → NoRoute (guards `/api/*` JSON 404)
2. `//go:embed all:web/dist` + `fs.Sub` for SPA fallback
3. SQLite DSN: `?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL&_txlock=immediate` + `SetMaxOpenConns(8)`
4. `internal/service` MUST NOT import `gin/net/http` (CI grep gate)
5. Flat attachment model: `biz_type + biz_id` + composite index, **not** GORM polymorphic tag
6. Enum reservations: `lifecycle` includes **LTB**; NCR state machine includes **Pending Disposition**

### Decisions (carry-over from PROJECT.md + Phase 2 02-01)

- `glebarez/sqlite` (pure-Go) over `mattn/go-sqlite3` (cgo) — keeps cross-compile
- `is_blocked` as orthogonal dimension (not 4th column state) — avoids state-machine explosion
- `is_terminal` for analytics (not column name) — semantic/UI decoupling
- Whole-column reorder (not linked-list / median) — O(n) wins at expected cardinality
- Optimistic update + rollback (not wait-then-reload) — UX + failure handling
- Fishbone **handwritten SVG** (not ECharts graph) — topology is fixed, coordinate-computable
- Double-ended RBAC (frontend `v-perm` + backend service-layer check) — security posture

**Phase 2 02-01 新增：**

- D-16 业务错误信封：`ErrBlocked` 走 HTTP 200 + envelope.code=10014（非真 4xx），与权限/NotFound 解耦 — 前端 axios 拦截器只读 code 字段
- `DeleteWithMigrate` 快速路径：`taskCount==0 OR migrateToColumnID==0` → 跳过 dst lookup 直接 DELETE（Open Question #4 RESOLVED，避免空列场景误返 404）
- `renumberColumn` 用 contiguous renumber（10/20/30...）而非 10-based gap + 中位数插值 — 简单可测，期望基数 <50 张/列下 O(n) 写穿足够
- Phase 2 新增 6 perm 用合并语义：`column:create+update` → `board:column:write`；`task:create+update` → `board:task:write`（减少 perm 矩阵复杂度）
- Gin 路由 param-name 一致性：同前缀子组必须用同一 param name（既有 `batches/:id/detail` 决定新 routes 也用 `:id`）

### Domain terms (must remain correct)

8D · 5M1E · 5Why · WIP · EVT/DVT/PVT/MP · AVL · NRND · **LTB** · EOL · NCR · ICA · PCA · SIP · USL/LSL · Pareto · FMEA · 控制计划 · 让步接收

### Terminology corrections (from research, already in REQUIREMENTS.md)

- `lifecycle` 增 LTB
- NCR 状态机增 Pending Disposition
- D5/D6 保持分立 (PCA ≠ 效果验证)
- D8 经典定义"团队祝贺"；本系统以"结案+沉淀"实现并在 README 说明

### Out of scope (locked)

Docker/K8s · 真实 ERP/MES · MySQL 生产部署 · 移动端 · 多租户 · WebSocket 多人协作 · i18n · 完整 PPAP/APQP · FMEA 编辑器 · 完整 SPC

### Reduction order if behind schedule

1. DATA-04/05 Mock ERP/MES
2. ANLY-06 相似案例推荐
3. MAT-08 关系图谱
4. DATA-01~03 Excel + SSE
5. RPT-04 Excel 导出
6. NCR-10 5Why
7. MAT-04 DSL (降级为多条件筛选)

**绝不削减**: FOUND-*、PROD-*、BOARD-01~08、INSP-*、NCR-01~09、RPT-01~03、ANLY-01

### Open questions for plan-phase

- `vue-pdf-embed` worker/CSP surface — Phase 4/6 spike needed
- SheetJS 0.18.5 vs 0.20.x — pin before Phase 4
- cron `next_run_at` first-execution semantics — Phase 6
- ECharts force-graph CPU ceiling — seed data ≤50 materials, ≤5 suppliers
- GORM `AutoMigrate` rename behavior with corrected enums — Phase 1 smoke

### Todos

- [x] Execute Phase 1 plans in order: 01-01 → 01-02 → 01-03
- [x] Phase 1 smoke: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` must pass on D1
- [x] Complete human verification checkpoints for embed/SPA/RBAC/Product/Batch UI
- [x] Phase 2 02-01: Board backend slice (11 endpoint + 6 perm + 31 service test + 5 handler test)
- [ ] Phase 2 02-02: Frontend Board core (Pinia store + vuedraggable + 4 modal)
- [ ] Phase 2 02-03: UI-SPEC visual polish (block visual + WIP soft warning)

### Blockers

None.

---

## Session Continuity

- **Last action**: 02-01 committed (3 task commits 6c580e3 / 998258b / a22680e) — board backend slice live; 31 service 单测 + 5 handler 集成测试 PASS; layering + cross-compile PASS
- **Next action**: `/gsd:execute-phase 2 --plan 02` (Wave 2: frontend core)
- **Resume point**: Read `D:\code\ClaudeCode\ProMgr\.planning\phases\02-board\02-02-PLAN.md` to start Wave 2; backend API 合约见 02-CONTEXT.md D-19/D-20
- **Phase 1 status**: 3 plans executed; Phase 1 closed; foundation ready
- **Phase 2 status**: 02-01 done; 02-02/02-03 remaining (frontend, MUST run sequentially)
