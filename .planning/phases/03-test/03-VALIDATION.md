---
phase: 3
slug: test
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-08-08
---

# Phase 3 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework (backend)** | Go `testing` + `testify/assert` + `stretchr/testify/require` (Phase 1 已锁) |
| **Framework (frontend)** | `vue-tsc --noEmit` + `npm run build` (Phase 2/4 已验证) |
| **Config file** | 无 (沿用 Phase 1 `service/*_test.go` 模式) |
| **Quick run command** | `go test ./internal/service/testrecord/... ./internal/service/testparam/... ./internal/service/dict/... -count=1 && cd web && npx vue-tsc --noEmit` |
| **Full suite command** | `go test ./... -count=1 && cd web && npm run build && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o promgr ./cmd/promgr` |
| **Estimated runtime** | ~30s (quick) / ~3min (full suite + cross-build) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/service/testrecord/... ./internal/service/testparam/... ./internal/service/dict/... -count=1`
- **After every frontend task commit:** `cd web && npx vue-tsc --noEmit`
- **After every plan wave merge:** `go test ./... -count=1 && cd web && npm run build`
- **Before `/gsd:verify-work`:** Full suite must be green + cross-build OK
- **Max feedback latency:** ~30s (quick) / ~3min (full)

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 03-01-01 | 01 | 1 | INSP-01 | T-DSL-T | TestParam 双层合并查询 + code 唯一约束 | unit | `go test ./internal/service/testparam/... -run TestListMerged -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-01-01 | 01 | 1 | INSP-01 | T-RBAC | admin/tester/viewer RBAC 矩阵 | unit | `go test ./internal/handler/... -run TestRBACMatrixOnTestParam -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-01-02 | 01 | 1 | INSP-01 | — | dict_test_categories CRUD (6 大类 + 10 子类) | unit | `go test ./internal/service/dict/... -run TestTestCategoryCRUD -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-01-03 | 01 | 1 | INSP-01 | — | seed 扩展幂等（TestParam + dict_test_categories） | integration | `go test ./internal/db/... -run TestSeedIdempotent -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-02-01 | 02 | 2 | INSP-03, INSP-04 | — | 闭区间 [LSL,USL] + 文本/枚举/布尔人工判定 | unit | `go test ./internal/service/testrecord/... -run TestJudgeItemNumber -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-02-01 | 02 | 2 | INSP-04 | T-CLIENT | service 层 AggregateResult 重算防 client 篡改 | unit | `go test ./internal/service/testrecord/... -run TestAggregateResult -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-02-02 | 02 | 2 | INSP-05, INSP-06 | T-MASTER | SubmitRecordTx 单事务 record+items+ConfirmBatchTx + 失败回滚 | unit | `go test ./internal/service/testrecord/... -run TestSubmitRecordTx -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-02-02 | 02 | 2 | INSP-06 | T-FAIL | 失败注入：attachment confirm 失败 → record/items 全回滚 | unit | `go test ./internal/service/testrecord/... -run TestSubmitRecordTx_FailureInjection -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-02-02 | 02 | 2 | — | T-LOCK | record.LockedAt 拦截（提交后不能改） | unit | `go test ./internal/service/testrecord/... -run TestUpdateLocked -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-02-03 | 02 | 2 | INSP-07 | — | BuildNcrHandoffURL 11 字段精确生成 | unit | `go test ./internal/service/testrecord/... -run TestBuildNcrHandoffURL -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-02-03 | 02 | 2 | — | T-RBAC | handler RBAC matrix（testrecord:read/create/submit） | unit | `go test ./internal/handler/... -run TestRBACMatrixOnTestRecord -count=1` | ❌ Wave 0 | ⬜ pending |
| 03-03-01 | 03 | 3 | INSP-02, INSP-03, INSP-04 | T-FORM | dynamic `:prop` form + judgeItem() 前端实时染色 + formRef.validate() | typecheck | `cd web && npx vue-tsc --noEmit` | ❌ Wave 0 | ⬜ pending |
| 03-03-02 | 03 | 3 | INSP-04 | — | DefectCode dialog 强制弹 + dict_test_categories 多选 | typecheck | `cd web && npx vue-tsc --noEmit` | ❌ Wave 0 | ⬜ pending |
| 03-03-03 | 03 | 3 | INSP-05, INSP-06 | T-FORM | 表单 submit 触发单事务 + attachmentStore.confirmBatch 集成 | typecheck + manual | `cd web && npm run build` | ❌ Wave 0 | ⬜ pending |
| 03-03-04 | 03 | 3 | INSP-07 | T-URL | NgNcrHandoffButton Popover + router.push URL query 11 字段 | typecheck | `cd web && npx vue-tsc --noEmit` | ❌ Wave 0 | ⬜ pending |
| 03-04-01 | 04 | 4 | INSP-02 | — | BatchDetailView 「检验」tab 列表 + TestRecordListView | typecheck | `cd web && npx vue-tsc --noEmit` | ❌ Wave 0 | ⬜ pending |
| 03-04-02 | 04 | 4 | INSP-01 | — | ProductDetailView 4-Tab + 检验项 Tab + TestParamEditorDialog | typecheck | `cd web && npx vue-tsc --noEmit` | ❌ Wave 0 | ⬜ pending |
| 03-04-03 | 04 | 4 | INSP-01 | — | DictTestCategoryView 树形管理 + admin CRUD + 全局 badge | typecheck | `cd web && npx vue-tsc --noEmit` | ❌ Wave 0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

### Backend service stubs (test files missing — Wave 0 task)
- [ ] `internal/service/testparam/list.go` + `list_test.go` — covers INSP-01 双层查询
- [ ] `internal/service/testparam/crud.go` + `crud_test.go` — covers INSP-01 CRUD
- [ ] `internal/service/testrecord/judge.go` + `judge_test.go` — covers INSP-03/04 闭区间 + 人工判定
- [ ] `internal/service/testrecord/aggregate.go` + `aggregate_test.go` — covers D-08 重算
- [ ] `internal/service/testrecord/submit.go` + `submit_test.go` — covers INSP-05/06 单事务 + failure injection
- [ ] `internal/service/testrecord/list.go` + `list_test.go` — covers 详情聚合
- [ ] `internal/service/testrecord/update.go` + `update_test.go` — covers INSP-06 LockedAt 拦截
- [ ] `internal/service/testrecord/ncr_handoff.go` + `ncr_handoff.go_test.go` — covers INSP-07 11 字段
- [ ] `internal/service/dict/test_category.go` + `test_category_test.go` — covers D-02 dict_test_categories
- [ ] `internal/handler/testparam.go` + `internal/handler/testrecord.go` + `internal/handler/dict.go` + 配套 `_test.go`
- [ ] `internal/db/seed.go` — append D-23 + D-24 种子（TestParam + dict_test_categories）

### Frontend pages/stores (existing scaffold — Wave 0 verifies types)
- [ ] `web/src/views/TestRecordFormView.vue` — 动态 prop + 实时染色 + DefectCode dialog + 单事务提交
- [ ] `web/src/views/TestRecordDetailView.vue` — 详情 + items 表 + 附件区 + NG 行「生成 NCR」按钮
- [ ] `web/src/views/TestRecordListView.vue` — batch 下 record 列表（嵌入 BatchDetailView 「检验」tab）
- [ ] `web/src/views/ProductDetailView.vue` — 4-Tab 信息架构 + 新增「检验项」tab（D-03）
- [ ] `web/src/components/test/{TestParamEditorDialog,DefectCodeDialog,NgNcrHandoffButton}.vue`
- [ ] `web/src/stores/testRecord.ts` — current record/items/dirty/upload IDs/loading
- [ ] `web/src/api/{testparam,testrecord,dict}.ts` — endpoint 封装

*If none: "Existing infrastructure covers all phase requirements."* — 不适用本阶段；Wave 0 任务在每个 plan 的 Task 1 已包含。

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| 拖拽 NG 行的「生成 NCR」按钮可见性 + Popover 11 字段提示 | INSP-07 | UI 交互依赖 Pinia store + ElPopover 渲染，需 dev server 浏览器观察 | 启动 `npm run dev` → 进 batch → 「检验」tab → 进 record → NG 行 hover → 看 Popover 列表 |
| 动态表单增删行后 formRef.validate() 仍能找到所有行 | INSP-05 | UI 运行时行为；vue-tsc 只能静态校验路径 | 启动 dev → 加 3 行 → 删中间行 → 提交（空必填）→ 确认错误信息定位到删后行 |
| 实时 OK/NG 染色切换 | INSP-04 | UI 视觉依赖 CSS variable；unit 测试覆盖 service 层 JudgeItem | 启动 dev → 选 number 检验项 → 输入越界值 → 确认 tag 立刻变红 |
| 锁定 Record 不能修改 | INSP-06 | UI 锁定指示器（编辑按钮 disabled）依赖 store.lockedAt | 启动 dev → 提交一个 record → 进详情 → 编辑按钮 disabled → 直接 PUT 返 422 |
| Phase 3 seed NG 演示项 | INSP-07 | 演示叙事，需种子数据 | 启动 promgr → admin 登录 → 进 seed 中标记的 NG record → 看 NG 行 Popover |

*If none: "All phase behaviors have automated verification."* — 不适用；5 项必须手动 smoke。

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s (quick) / < 3min (full)
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending (set true after first plan execution smoke + first wave merge)

---

*Source: 03-RESEARCH.md §Validation Architecture (lines 802-851) + §Open Questions resolved per CONTEXT.md Claude's Discretion.*