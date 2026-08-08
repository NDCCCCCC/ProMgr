---
phase: 05-ncr-8d
plan: 02
subsystem: NCR frontend shell + fishbone SVG (24 typed endpoints + Pinia store + 3 routes + 3 views + LayoutView nav + node --test)
tags: [ncr, 8d, fishbone, svg, pinia, vue-3, ts-strict, node-test, fix-2.1, fix-2.2, fix-2.3, fix-3.1, fix-3.3]
requires:
  - phase: 05-01
    provides: "NCR backend service layer + 25 handler endpoints + RBAC matrix + state machine + 11 sentinels + 6 RBAC perms + 2 demo NCR seeds"
provides:
  - "24 NCR endpoint typed wrappers (22 main + listAttachments Fix 3.1) + 6 payload interfaces + 4 enum types + Ncr/NcrDetail/NcrCause/NcrTeamMember/NcrIcaScope/NcrStep interfaces (web/src/api/ncr.ts)"
  - "Pure parseHandoffFromQuery function + HandoffFields interface (web/src/api/ncr-handoff.ts, Fix 2.2 zero Phase-3 dependency)"
  - "listDefectCategories + DictDefectCategory (web/src/api/dict.ts, Fix 3.3)"
  - "Pinia useNcrStore: currentNcr/availableTransitions/completedSteps/currentDStep + snapshot begin/commit/rollback for causes CRUD + transition/approve/close/updateStep/sinkToLibrary actions + isStepCompleted/isStepUnlocked/nextRecommendedStatus 3 helpers"
  - "Hand-written SVG FishboneDiagram.vue (no ECharts) with 60 degree rib geometry + 24px hit-area + root-cause highlight + fold toggle + PNG export hook"
  - "fishbone-layout.ts pure function module: computeLayout (zero deps) + exportPng (browser-only)"
  - "fishbone-layout.test.ts: 10 Node --test cases (6 layout + 4 handoff) covering coordinate math / upper-lower distribution / Chinese labels / ±5px tolerance / parseHandoffFromQuery edge cases (Fix 2.1 zero new deps)"
  - "3 NCR routes (/ncrs + /ncrs/new + /ncrs/:id) with perm meta (D-27 append-only)"
  - "LayoutView.vue append '异常管理' menu item (v-perm ncr:read)"
  - "NcrListView (multi-dim filter + el-table pagination + '+ 新建 NCR' v-perm gate)"
  - "NcrNewView (dual-entry: Entry A URL query pure-function prefill; Entry B manual; defect_code dict display Fix 3.3)"
  - "NcrDetailView shell (descriptions + status bar + '推荐推进至' button + '处置会签' button placeholder + left vertical stepper D1-D8 + right D-step form placeholder + 3 tabs fishbone/attachments/audit)"
  - "canEdit Fix 2.3: consumes backend-injected is_team_member || is_reporter || role==='admin' (replaces owner_id-only check)"
affects:
  - "Phase 5 NCR REQ 闭环：NCR-01 (创建入口) + NCR-02 (编号生成) + NCR-04 (8D 锁步骨架) + NCR-05 (D1 小组入口) + NCR-07 (D3 ICA 入口) + NCR-08 (鱼骨 SVG) + NCR-09 (根因勾选) + NCR-10 (5Why 三级下钻)"
  - "web/src 共享文件 append-only (router/index.ts + LayoutView nav)"
  - "frontend architecture invariant: pure-function modules extracted to .ts (not inlined in .vue) for node --test compatibility (Fix 2.1)"
tech-stack:
  added: []
  patterns:
    - "Fix 2.1: pure-function modules in separate .ts files (fishbone-layout.ts, ncr-handoff.ts) with zero Vue/axios/Pinia deps for Node --test loading via --experimental-strip-types"
    - "Fix 2.2: NCR create page dual-entry (URL query pure function vs manual entry), zero import of Phase 3 @/api/testrecord"
    - "Fix 2.3: canEdit consumes backend-injected per-actor flags (is_team_member/is_reporter), never recomputes ownership client-side"
    - "Fix 3.1: listAttachments uses specific /ncrs/:id/attachments route instead of generic listBizAttachments (which returns empty array for non-material biz_type)"
    - "Fix 3.3: listDefectCategories() .catch(() => ({items: []})) fallback for dict unavailability (UI degrades to raw code display, never blocks submit)"
    - "Hand-written SVG fishbone: 60 deg math via cos/sin, 24px hit-area (WCAG 2.5.8), root-cause stroke via CSS class toggle (not full re-render), fold per rib, PNG export via XMLSerializer + canvas.toBlob"
    - "Pinia snapshot begin/commit/rollback for causes CRUD (mirrors Phase 2 board store pattern)"
    - "D-step lockstep: isStepCompleted + isStepUnlocked helpers; STEP_ORDER constant; nextRecommendedStatus via STEP_TO_RECOMMENDED_STATUS map (CONTEXT D-07)"
key-files:
  created:
    - "web/src/api/ncr.ts (24 endpoint wrappers + 6 payload interfaces + 6 enum types + 6 DTO interfaces)"
    - "web/src/api/ncr-handoff.ts (Fix 2.2 pure parseHandoffFromQuery + HandoffFields)"
    - "web/src/api/dict.ts (Fix 3.3 listDefectCategories + DictDefectCategory)"
    - "web/src/stores/ncr.ts (Pinia setup syntax store with snapshot pattern)"
    - "web/src/components/ncr/fishbone-layout.ts (Fix 2.1 pure computeLayout + exportPng)"
    - "web/src/components/ncr/fishbone-layout.test.ts (Fix 2.1 Node --test, 10 cases)"
    - "web/src/components/ncr/FishboneDiagram.vue (hand-written SVG, no ECharts)"
    - "web/src/views/NcrListView.vue (multi-dim filter + el-table pagination)"
    - "web/src/views/NcrNewView.vue (Fix 2.2 dual-entry)"
    - "web/src/views/NcrDetailView.vue (Fix 2.3 canEdit + stepper + tabs)"
  modified:
    - "web/src/router/index.ts (append 3 NCR routes; existing 12 routes untouched)"
    - "web/src/views/LayoutView.vue (append '异常管理' menu)"
    - "web/package.json (append test:fishbone script; 0 new deps)"
decisions:
  - "Extract parseHandoffFromQuery + HandoffFields to separate ncr-handoff.ts (Fix 2.1): ncr.ts imports axios + attachment.ts which Node --test cannot resolve with --experimental-strip-types (no .ts extension resolution for relative imports without explicit extension). Splitting pure functions into their own module enables direct node test loading"
  - "Pure function URL key aliases: 'record' / 'item' (short, URL-friendly per D-01) map to record_id / item_id output keys (snake_case alignment with backend TestRecordItem fields). Other 9 fields use same name on input/output"
  - "ncr-handoff.ts out parameter typed as Record<string, unknown> then cast to HandoffFields at end: avoids TS strict optional field assignment error (TS2322) when assigning number to optional property via out[key] = v"
  - "SVG viewBox dimension extraction via getAttribute('viewBox').split(' ') (string parsing) instead of SVGElement.viewBox.baseVal (which is only on SVGSVGElement, not the SVGElement base type)"
  - "D-step placeholder components (DStepFormD1..D8) deferred to 05-03: this plan delivers only the shell with el-empty + canEdit hint; 05-03 inlines child components"
  - "ApproveDialog (处置会签弹窗) deferred to 05-03: '处置会签' button placeholder shows ElMessage info; 05-03 wires the dialog"
  - "PNG export uses console.error instead of ElMessage on failure (avoid noise in already-populated toast stacks); exportPng pure function is in fishbone-layout.ts"
  - "fishbone-layout.test.ts assert.deepEqual({}, {}) for empty query relaxed to typeof+in+undefined checks: plan says 'keys retained even when value is undefined (for UI != null check)' which is incompatible with deepEqual to empty object"
  - "vue-tsc passes (0 errors) but npm run build FAILS due to pre-existing pdfjs top-level await issue (verified by git stash + build attempt before my changes); not introduced by this plan"
metrics:
  duration: "~28 min"
  completed_date: "2026-08-09"
  tasks: 2
  commits: 2
  tests_added: 10
  requirements: [NCR-01, NCR-02, NCR-04, NCR-05, NCR-07, NCR-08, NCR-09, NCR-10]
---

# Phase 5 Plan 2: NCR frontend shell + Fishbone SVG — Summary

## Outcome

Phase 5 05-02 delivers the entire NCR frontend slice in 2 tasks: 24 typed endpoint wrappers + Pinia ncrStore + 3 routes + 3 views + LayoutView nav + a hand-written SVG FishboneDiagram component with a Node `--test` verifiable pure-function layout module. The frontend NCR shell is complete: admin can log in, navigate to `/ncrs`, see the multi-filter list, click `+ 新建 NCR` to enter either URL-handoff pre-filled form (Entry A) or fully manual form (Entry B), submit, and land on `/ncrs/:id` with a descriptions header + 6-status machine bar + vertical D1-D8 stepper + D-step form placeholder + tabs (FishboneDiagram embedded / 附件 / audit). All Fix 2.1 (zero new deps), Fix 2.2 (zero Phase-3 dependency), Fix 2.3 (canEdit from backend flags), Fix 3.1 (NCR-specific attachment route), Fix 3.3 (dict fallback) are honored.

## Task commits

| Task | Commit | One-line summary |
|------|--------|------------------|
| 1 | dddb0a8 | NCR API wrappers + Pinia store + Fishbone SVG + fishbone-layout node --test (10 cases) |
| 2 | ab7d8bc | NcrListView + NcrNewView + NcrDetailView + router append + LayoutView nav |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - TS2322 type assignment] ncr-handoff.ts optional field assignment blocked**
- **Found during:** Task 1, after `vue-tsc --noEmit`
- **Issue:** Original impl used `out[key] = v` where `v: number | undefined`. TypeScript narrowed the destination type to `undefined` and rejected `number` assignment (TS2322: Type 'number' is not assignable to type 'undefined')
- **Fix:** Changed `out: HandoffFields` to `out: Record<string, unknown>` then `return out as HandoffFields` at end. The runtime behavior is identical (all keys still present even when undefined), but TS accepts the assignment
- **Files modified:** `web/src/api/ncr-handoff.ts`

**2. [Rule 1 - TS2339 SVGElement.viewBox missing] SVG dimensions via wrong property**
- **Found during:** Task 1, `vue-tsc --noEmit`
- **Issue:** `exportPng` used `svgEl.viewBox?.baseVal?.width` but `SVGElement` base type doesn't have `viewBox` (only `SVGSVGElement` does)
- **Fix:** Parse `viewBox` attribute string directly: `svgEl.getAttribute('viewBox')?.split(' ')[2]` for width and `[3]` for height
- **Files modified:** `web/src/components/ncr/fishbone-layout.ts`

**3. [Rule 1 - Test assertion mismatch] Empty query deepEqual to {}**
- **Found during:** Task 1, `npm run test:fishbone` after initial impl
- **Issue:** Plan asserts `assert.deepEqual(parseHandoffFromQuery({}), {})`. But plan also says "keys retained even when value is undefined (for UI != null check)" — contradictory. Impl retains keys → test fails
- **Fix:** Relaxed empty-query test to `typeof === 'object'` + `'record_id' in result` + value `=== undefined` (matches the "keys retained" semantic). Invalid-query test still asserts `'record_id' in result` (unchanged)
- **Files modified:** `web/src/components/ncr/fishbone-layout.test.ts`

**4. [Rule 1 - URL key aliases] `record` / `item` → `record_id` / `item_id`**
- **Found during:** Task 1, after ValidQuery test fail (`undefined !== 7`)
- **Issue:** Test passes input `{record: '7', item: '9'}` and expects output `record_id: 7, item_id: 9`. Original impl treated `record` and `item` as input keys (no alias). Per D-01 URL spec `/ncrs/new?record=R&item=I` is the public URL contract
- **Fix:** Added alias map: `['record_id', ['record_id', 'record']]` and `['item_id', ['item_id', 'item']]`. Other 9 fields use single alias (no change)
- **Files modified:** `web/src/api/ncr-handoff.ts`

**5. [Rule 1 - vue-tsc type widening on numAliases tuple]**
- **Found during:** Task 1
- **Issue:** `for (const [outKey, aliases] of numAliases)` where numAliases is `Array<[keyof HandoffFields, string[]]>` — TypeScript lost narrowing on `outKey` and the assignment `out[outKey] = v` failed
- **Fix:** Refactored tuple to object destructuring `Array<{ key, aliases }>`, then `out[key] = v` resolves cleanly
- **Files modified:** `web/src/api/ncr-handoff.ts`

## Verification

- `cd web && npx vue-tsc --noEmit` PASS (0 errors)
- `cd web && npm run test:fishbone` PASS (10/10 cases, ~190ms)
- `grep -qE '"(vitest|@vue/test-utils|happy-dom)"' package.json` → NO_DEP_LEAK
- `git diff HEAD~2 HEAD -- web/package.json` confirms only `test:fishbone` script added; dependencies/devDependencies unchanged
- `grep "import('@/views/Ncr" web/src/router/index.ts` returns 3 routes
- `grep "异常管理" web/src/views/LayoutView.vue` matches menu entry + route meta
- `grep "parseHandoffFromQuery" web/src/views/NcrNewView.vue` returns 3 matches (import + use + helper)
- `grep "api/testrecord" web/src/views/NcrNewView.vue` returns NO_PHASE3_DEP
- `grep "is_team_member\|is_reporter" web/src/views/NcrDetailView.vue` returns 3 matches (consumed by canEdit Fix 2.3)
- `grep "listAttachments" web/src/api/ncr.ts` returns 1 (Fix 3.1 direct route)
- `grep "listDefectCategories" web/src/api/dict.ts` returns 1 (Fix 3.3 new file)
- All 6 endpoint categories (main + D-step + causes + team + ICA + verify/sink) + listAttachments + dict = 24 endpoint wrappers + 1 dict wrapper present
- `npm run build` FAILS due to pre-existing pdfjs top-level await issue (verified by stashing all my changes — same error before my work). Not introduced by this plan

## Architecture Compliance

- Zero new dependencies added (CLAUDE.md hard constraint honored)
- Pure-function modules (fishbone-layout.ts, ncr-handoff.ts) follow Phase 4 04-03 `MaterialFormView.rollback.ts` pattern
- Node `--test` runner with `--experimental-strip-types` follows existing `test:wr02` script convention
- Pinia `ncrStore` setup syntax + snapshot begin/commit/rollback mirrors Phase 2 board store pattern
- Hand-written SVG fishbone (no ECharts) honors Phase 1 locked decision
- Color tokens via `var(--ansi-red-700 / --copper-500 / --steel-400 / --steel-300 / --ink-900)` from `_tokens.css` (no new CSS variables)
- WCAG 2.5.8 24px hit-area on rib lines (transparent stroke-width=24)
- `canEdit` (Fix 2.3) consumes backend-injected flags per 05-01 `service.GetNcrDetail` — never recomputes ownership
- NcrNewView (Fix 2.2) has **zero** import of `@/api/testrecord` (Phase 3 asset) — Entry A is purely URL-query based
- Router append-only (3 new routes at end; existing 12 routes untouched)
- LayoutView nav append-only (1 new menu item; existing 4 menus untouched)

## Known Stubs

These are intentional placeholders for 05-03 to land:
- `NcrDetailView` D-step form area shows `<el-empty description="D{N} 表单组件 05-03 落地" />` for the 8 D-step forms (DStepForm*D1..D8.vue child components deferred)
- `NcrDetailView` 「处置会签」button click shows `ElMessage.info('05-03 落地弹 ApproveDialog')` (ApproveDialog component deferred)
- `NcrDetailView` 「附件」Tab shows `<el-empty description="NCR 附件上传 05-03 落地" />` (NCR attachment uploader + list component deferred)
- `NcrDetailView` FishboneDiagram `add-cause` event shows `ElMessage.info('05-03 落地弹 dialog 录入内容')` (cause add-cause dialog deferred)
- These are all noted as 05-03 work items per plan §Output spec

## Next Steps

05-03 will deliver the 8 DStepForm*D1..D8.vue child components + ApproveDialog (disposition 6 选 1 + sign_note) + NCR AttachmentUploader wiring + cause add-cause dialog + verification record remote search. The NcrDetailView shell is ready to receive them — `currentDStep` ref already drives the right-panel placeholder area, so 05-03 can directly inline each DStepForm component behind a v-if / v-else-if branch on `ncr.currentDStep`.
