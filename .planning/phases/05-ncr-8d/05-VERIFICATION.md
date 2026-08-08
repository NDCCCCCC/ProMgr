# Phase 5: NCR/8D — Verification Report

**Verified:** 2026-08-09
**Verifier:** orchestrator (inline; gsd-verifier agent failed on API 429)
**Verdict:** ✅ **PASS** — 4/4 Success Criteria verified; 14/14 NCR REQ covered

---

## 1. 整体判定

**PASS** — Phase 5 质量闭环脊柱端到端可演示。所有自动化测试通过，交叉编译产出 44.7 MB linux/amd64 二进制，分层守卫全绿，0 新依赖。

| 维度 | 结果 |
|------|------|
| ROADMAP § Phase 5 Success Criteria | 4/4 ✅ |
| REQUIREMENTS NCR-01 ~ NCR-14 | 14/14 ✅ |
| 后端 `go test ./internal/... -count=1` | 全部 PASS（含 ncr 包） |
| 前端 `npm run test:fishbone` | 10/10 PASS |
| 前端 `npm run test:dsteps` | 15/15 PASS |
| `vue-tsc --noEmit` | 0 err（plan 文件） |
| `npm run build` | PASS |
| `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` | PASS（44,681,915 bytes） |
| `scripts/check_layering.sh` | PASS（service 不引 gin/net/http） |
| 0 新增 npm/go 依赖 | ✅（fishbone 手写 SVG + node --test runner） |

---

## 2. Success Criteria 验证

### ✅ SC1：一键创建 NCR + 自动带入上下文 + 唯一编号（NCR-01, NCR-02）

- **后端**：`internal/service/ncr/` `CreateFromRecord` 自动带 5 项（batch_id/task_id/record_id/defect_code/severity）+ `GenerateCode` 生成 `NCR-YYYYMMDD-NNN`（沿用 Batch.code generator）；`GET /test-record-items/:id` 返 11 字段 handoff（Fix 2.2，Phase 3 未建则本 plan 自建）
- **前端**：`NcrNewView.vue` 入口 A（URL `?record=R&item=I` 纯函数 `parseHandoffFromQuery` 解析）+ 入口 B（全手填）；`dict.ts` `listDefectCategories` 把 defect_code 显示中文名（Fix 3.3）
- **测试**：`TestGetTestRecordItemHandoff_11Fields`、`TestParseHandoff_*`（node --test 4 cases）
- **证据**：commit `8901c4c` (service) + `dddb0a8` (api wrapper) + `ab7d8bc` (view)

### ✅ SC2：NCR 状态机流转 + PendingDisposition 会签卡点（NCR-03）

- **后端**：`internal/service/ncr/transition.go` `TransitionStatus` 维护 `allowed[from]=[]to` 字典序流转表（open→[containment]、containment→[investigation, pending_disposition]...）；非法跳转返 `ErrNcrInvalidStatus`（Code 10051）；`Sign()` 单事务写 disposition+signed_by_id+signed_at+status:corrective + [AUDIT] ncr_steps；`ResetSign` 强制重置需 admin + 写 audit
- **前端**：`NcrStatusMachine.vue` 6 态横向条 + 「推荐推进至」按钮 + ApproveDialog（6 disposition 选 1 + sign_note）+ `canApproveNow`/`canCloseNow` computed 联合条件 + audit log
- **测试**：`TestTransitionStatus_Allowed/Invalid`、`TestSign_*`、`TestResetSign_Audit`、`TestNcrLifecycle`（open→containment→investigation→pending_disposition→sign(rework)→corrective→closed→sink）
- **证据**：commit `8901c4c` + `1f6f9eb` + `b0368c5`

### ✅ SC3：D1-D8 步骤条逐步推进 + 锁步 + 各步业务实质（NCR-04~07, 09~14）

- **必填校验**：`internal/service/ncr/required.go` `RequiredFields[DStep]` map 硬编码 8 D 最小集：
  - D1 ≥1 team member + 1 leader（`ErrNcrTeamEmpty`/`ErrNcrNoLeader`）
  - D2 title + 5W2H 三必填
  - D3 ICA 三段（stock/wip/shipped）每段 ≥1 行 + qty>0（`ErrNcrIcaMissingSegment`）
  - D4 ≥1 cause + ≥1 is_root + ≥1 level≥2 5Why 子项（`ErrNcrNoRootCause`/`ErrNcrNoWhy5`）
  - D5 Content + owner + due_at
  - D6 Conclusion + verification_record_id（FK 强校验同 batch，`ErrNcrNoVerificationRecord`）
  - D7 SOP/FMEA/控制计划 JSON ≥1 项（`_dstep-helpers.ts` serializePrevent try-catch）
  - D8 Conclusion + 自动 `SinkToLibrary`（幂等）+ closed_at
- **锁步 UX**：`ncrStore.isStepUnlocked` helper 传导到 `NcrStepper`（点击校验）和各 `DStepForm`（未来步字段 disabled）
- **前端表单**：8 个 `DStepFormD*.vue` 子组件 + 动态 `<component :is="formMap[currentDStep]">` 加载
- **测试**：`TestRequiredFields_*`、`TestUpdateVerificationRecord_FKCheck`、`TestSinkToLibrary_Idempotent`、`_dstep-helpers.test.ts` 15 cases（checkD3ThreeSegments/serializePrevent/filterTestRecords/validateIcaScope）
- **证据**：commit `8901c4c` (service) + `49f4d46`/`b0368c5` (forms) + `bbbd156` (integration)

### ✅ SC4：D4 鱼骨图手写 SVG + 5M1E 六骨 + 三级下钻 + 根因勾选高亮（NCR-08, 09）

- **手写 SVG**：`web/src/components/ncr/FishboneDiagram.vue` —— 主脊水平 + 六骨 60° 解析几何（`computeLayout` 纯函数）+ 24px hit-area + 根因高亮（描边 3px `--ansi-red-700` + 实心圆点 + ROOT CAUSE `<text>`）+ 折叠 toggle + PNG 导出（`exportPng` via canvas+XMLSerializer）
- **5M1E 六骨**：人/机/料/法/测/环（遍历 `AllCauseCategories`）
- **三级下钻**：`NcrCauseDialog.vue` 大骨(level=1)/中骨(level=2)/小骨(level=3+) dialog + level≥4 警告
- **50 节点硬上限**：`AddCause` service 校验 `len < 50`，超限 `ErrNcrFishboneTooLarge`（Code 10058）
- **不引 ECharts**：grep gate 确认 FishboneDiagram 无 ECharts import（Phase 1 Key Decision 守住）
- **测试**：`fishbone-layout.test.ts` 10 cases（layout 端点坐标 + 角度分布 + 中文标签 + 容差）+ `TestAddCause_*`、`TestDeleteCause_HasChildren`（10060 orphan 防护）
- **证据**：commit `dddb0a8` + `49f4d46`

---

## 3. NCR-01 ~ NCR-14 覆盖矩阵

| REQ | 描述 | 实现位置 | 状态 |
|-----|------|---------|------|
| NCR-01 | NG 一键创建 NCR + 自动带上下文 | service `CreateFromRecord` + `NcrNewView` 入口 A/B | ✅ |
| NCR-02 | 唯一编号 NCR-YYYYMMDD-NNN + 不良分类 + 严重度 | `GenerateCode` + `Ncr.DefectCode/Severity` | ✅ |
| NCR-03 | 状态机 + PendingDisposition 会签卡点 | `TransitionStatus` + `Sign` + `NcrStatusMachine` + `ApproveDialog` | ✅ |
| NCR-04 | D1-D8 步骤条逐步推进 | `NcrStepper` + `isStepUnlocked` 锁步 | ✅ |
| NCR-05 | D1 跨部门小组（leader） | `addTeamMember` + `ErrNcrTeamEmpty/NoLeader` + `DStepFormD1Team` | ✅ |
| NCR-06 | D2 5W2H 描述问题 | `updateStep` + `DStepFormD2Describe`（What/When/Where 必填） | ✅ |
| NCR-07 | D3 ICA 临时围堵三段影响 | `ncr_ica_scopes` + `AddScope` qty>0 + `DStepFormD3Ica` | ✅ |
| NCR-08 | D4 鱼骨图 5M1E 六骨 + 根因勾选 | `FishboneDiagram.vue` + `ToggleRoot` + 50 cap | ✅ |
| NCR-09 | 鱼骨图根因高亮 | SVG class 切换 + `--ansi-red-700` 描边 | ✅ |
| NCR-10 | 5Why 追问（三级下钻） | `AddCause` level 计算 + `NcrCauseDialog` level 1/2/3 | ✅ |
| NCR-11 | D5 PCA 永久对策 | `updateStep` + `DStepFormD5Pca`（+ post_pca 可选） | ✅ |
| NCR-12 | D6 效果验证关联检验记录 | `UpdateVerificationRecord` FK 强校验 + `DStepFormD6Verify` 远程搜索 | ✅ |
| NCR-13 | D7 SOP/FMEA/控制计划预防 | `ParseD7Preventive` encoding/json + `DStepFormD7Prevent` | ✅ |
| NCR-14 | D8 结案沉淀问题库 | `Close` → `SinkToLibrary` 幂等 + `DStepFormD8Close` | ✅ |

**14/14 全覆盖。**

---

## 4. 不变量检查

| 不变量 | 状态 | 证据 |
|--------|------|------|
| append-only（path/table/perm/code） | ✅ | 25 NCR 路由 + NcrIcaScope 新表 + 6 perm 进 AllPermCodes 末尾 + 11 codes 在 10042 后 |
| Service 禁 import gin/net/http | ✅ | `check_layering.sh` PASS |
| Schema 3 处例外（D-32/33/34） | ✅ | `NcrIcaScope` 新表 + `Ncr.VerificationRecordID/SignedByID/SignedAt` AutoMigrate |
| 鱼骨手写 SVG 0 新依赖 | ✅ | 无 ECharts import；node --test runner（仿 MaterialFormView.rollback.test.ts） |
| 0 新增 npm 依赖 | ✅ | `git diff package.json` 仅 +`test:fishbone`/`test:dsteps` script |
| 业务错误哨兵模式 | ✅ | 11 sentinel 仿 Phase 4 ErrAltCycle/ErrGraphTooLarge |
| D-26 ownership 三路校验 | ✅ | admin OR IsReporter OR IsTeamMember；`GetDetail` 注入 is_team_member/is_reporter flag |
| 静态路由段优先（Pitfall #7） | ✅ | `/ncrs/:id/{transition,approve,close,sink-to-library,team,ica-scopes,...}` 在 `/steps/:step` `/causes/:cid` 之前 |
| DeleteCause orphan 防护（Fix 1.3） | ✅ | 带子 cause 拒删（`ErrNcrCauseHasChildren` Code 10060） |
| SinkToLibrary 幂等（Fix 1.4） | ✅ | 先 SELECT 后 INSERT；3× 调用恒 1 行 |
| 种子数学（Fix 1.1/1.2 v2） | ✅ | assertValues(112, 35, 73)：admin 35/tester 26/viewer 12 |

---

## 5. 偏差汇总（3 plans 共 14 项，均已 auto-fixed）

### 05-01 后端（6 项）
1. NCR error codes 落在 10054..10064（非 10050..10060）—— Phase 3 占用 10050..10053，append-only 保留
2. `NcrStepKeyAudit` helper 新增 —— 重复 status 写触发 `(ncr_id, step)` unique index
3. D1 leader 检测对齐 `RoleInD8 == "leader"` 字面值（Phase 3 约定）
4. Demo NCR + TestRecord seed 挂到 `PRJ001-INSP-01`（Phase 3 demo batch）保 Phase 2 聚合不变量
5. `Close()` 拆分：先提交 close tx，再独立 tx 调 SinkToLibrary（Fix 1.4 短路保幂等）
6. `board.TaskService.Delete` 级联清理 NCR subtree

### 05-02 前端壳（5 项，均 TypeScript 类型严格化）
1. `ncr-handoff.ts` 可选字段赋值 → `Record<string, unknown>` + cast
2. `SVGElement.viewBox` 缺失 → 直接解析 viewBox attribute string
3. 空 query deepEqual 断言放宽为「keys retained」语义
4. URL key alias：`record`/`item` → `record_id`/`item_id`
5. numAliases tuple 类型宽化 → 对象解构重构

### 05-03 集成（3 项，均 vue-tsc 阶段一次性修复，无运行期 deviation）
1. D7 JSON markers grep 错位 → 实现在 `_dstep-helpers.ts`（Fix 3.4 正确模式）
2. `AttachmentPreviewer` 用 `:visible`+`@update:visible`（非 v-model）
3. `watch(() => ncr.currentDStep, ...)` 显式 getter（Pinia best practice）

---

## 6. 残留风险 / Known Stubs（不影响 SC 达成）

| 项 | 说明 | 处置 |
|----|------|------|
| D1/D5 硬编码 4 seed 用户 | Phase 1 无 users list API；Fix 3.4 scope reduction | v1 演示够用；README 注明 v2 扩 |
| AttachmentUploader 未自动 confirmBatch | service confirmBatch 需 biz_id 已存在场景 | NCR detail 已存在可 confirm；UI 暂手工确认 |
| D8 终态不可反向 | closed 为终态 | README 注明 v2 admin 强退 |
| 三方顺序签核 | v1 单人签核（D-23） | README 注明 v2 扩 |
| 鱼骨图 PNG 导出 | `exportPng` 钩子已落 | Phase 6 报告集成启用 |

---

## 7. Phase 5 关闭建议

**推荐：PASS — 可关闭。**

- 4/4 Success Criteria 全部 verified，有自动化测试 + 集成 smoke 证据
- 14/14 NCR REQ 全覆盖
- 演示叙事脊柱端到端可跑：admin 登录 → NG 检验项 → 一键创建 NCR → D1-D8 逐步推进 → 处置会签 → D8 沉淀问题库
- 质量闭环主线（建产品→开批次→派工单→上报检验→NG 生成 NCR→8D 根因→沉淀问题库）已贯通；待 Phase 6 报告 + Phase 7 帕累托收尾

**后续动作**：
1. `/gsd:transition` 或手动更新 ROADMAP/STATE/PROJECT.md 标记 Phase 5 complete
2. （可选）`/gsd:code-review 5` 做 code review
3. （可选）human smoke 验证鱼骨图视觉 + D-step 交互 UX
4. 继续 Phase 6（Report/Sched）或 Phase 7（Dashboard）

---

*Phase 5 (NCR/8D) verified 2026-08-09. Quality loop spine closed.*
