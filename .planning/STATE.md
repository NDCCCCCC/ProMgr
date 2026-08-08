---
gsd_state_version: 1.0
milestone: v1.0
milestone_name: milestone
status: ready_to_plan
last_updated: "2026-08-08T05:54:17.542Z"
progress:
  total_phases: 8
  completed_phases: 1
  total_plans: 3
  completed_plans: 3
  percent: 13
---

# Project State — ProMgr

## Project Reference

**Core value**: 一条完整的质量闭环必须端到可演示：建产品型号 → 开试制批次 → 派测试工单（看板）→ 上报检验数据（动态表单，按 USL/LSL 自动判 OK/NG）→ 判 NG 一键生成异常单 → 8D 流程（鱼骨图根因）→ 套用模板生成测试报告 → 沉淀进问题库 → 报表看帕累托不良分布。**资源紧张时优先保主线；其余皆为增强。**

**Project nature**: 个人演示项目集项目（16 人日 / 3 周），对标"以禅道形式管理制造业生产流程"类 JD；评价标准是"能否在演示中讲出深度"。

**Mode**: Vertical MVP（每阶段交付端到端 DB+API+UI 切片）。

---

## Current Position

Phase: 2
Plan: 02-01 → 02-02 → 02-03 (3 waves; sequential)

- **Phase**: 2 (Board) — planned
- **Plan**: 02-01 (Wave 1, backend slice) → 02-02 (Wave 2, frontend core) → 02-03 (Wave 3, UI-SPEC visual) — **MUST run sequentially**, 02-03 replaces scoped CSS that 02-02 establishes
- **Status**: Plans verified; ready for execution
- **Progress bar**: [░░░░░░░░░░] 0% (0/7 phases complete)

---

## Performance Metrics

| Metric | Target | Current |
|--------|--------|---------|
| Phases complete | 7 | 0 |
| Requirements covered | 86/86 | 86 (in roadmap) |
| Core loop demoable | end-to-end | not yet |
| Cross-compile | CGO_ENABLED=0 linux/amd64 OK | not yet |
| Service-layer unit tests | OK/NG, blocked, reorder, RBAC | not yet |

---

## Accumulated Context

### Architectural invariants locked at Phase 1 (non-negotiable)

1. Route order: API → Swagger → `/uploads` → `/assets` → NoRoute (guards `/api/*` JSON 404)
2. `//go:embed all:web/dist` + `fs.Sub` for SPA fallback
3. SQLite DSN: `?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL&_txlock=immediate` + `SetMaxOpenConns(8)`
4. `internal/service` MUST NOT import `gin/net/http` (CI grep gate)
5. Flat attachment model: `biz_type + biz_id` + composite index, **not** GORM polymorphic tag
6. Enum reservations: `lifecycle` includes **LTB**; NCR state machine includes **Pending Disposition**

### Decisions (carry-over from PROJECT.md)

- `glebarez/sqlite` (pure-Go) over `mattn/go-sqlite3` (cgo) — keeps cross-compile
- `is_blocked` as orthogonal dimension (not 4th column state) — avoids state-machine explosion
- `is_terminal` for analytics (not column name) — semantic/UI decoupling
- Whole-column reorder (not linked-list / median) — O(n) wins at expected cardinality
- Optimistic update + rollback (not wait-then-reload) — UX + failure handling
- Fishbone **handwritten SVG** (not ECharts graph) — topology is fixed, coordinate-computable
- Double-ended RBAC (frontend `v-perm` + backend service-layer check) — security posture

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

- [ ] Execute Phase 1 plans in order: 01-01 → 01-02 → 01-03
- [ ] Phase 1 smoke: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` must pass on D1
- [ ] Complete human verification checkpoints for embed/SPA/RBAC/Product/Batch UI

### Blockers

None.

---

## Session Continuity

- **Last action**: Phase 2 plans generated (3 plans across 3 waves), plan-checker iteration 1 PASS after revision
- **Next action**: `/gsd:execute-phase 2 --plan 01` (Wave 1: backend)
- **Resume point**: Read `D:\code\ClaudeCode\ProMgr\.planning\phases\02-board\02-01-PLAN.md` to start Wave 1
- **Phase 1 status**: 3 plans executed; Phase 1 closed; foundation ready
