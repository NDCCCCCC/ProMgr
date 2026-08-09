---
phase: quick
plan: 260809-sni
subsystem: materials-frontend
tags: [echarts, force-layout, resize-observer, lazy-tab, vue3, MAT-08]
requires:
  - "MaterialRelationshipGraph.vue（既有，04-03 Task 2a 交付）"
  - "_echarts-theme.ts parchment graph.force 参数块（UI-SPEC §0.2 锁定）"
  - "MaterialDetailView.vue loadedTabs 懒加载机制（不改）"
provides:
  - "MaterialRelationshipGraph.vue ResizeObserver 驱动的 deferred-init + resize + 干净清理生命周期"
affects:
  - "MAT-08 关系图谱：懒加载 tab 首屏节点铺满 canvas、窗口缩放自愈"
tech-stack:
  added: []
  patterns:
    - "ResizeObserver deferred-init（浏览器原生 API，0 新依赖）：didInit 守卫位 + width>0 双检查根治懒加载 tab clientWidth=0 问题"
    - "ECharts 生命周期扩充：init 不再传 height 让 DOM width+height 同源读取 + 后续 resize 分支调 chart.resize + onBeforeUnmount disconnect 先于 dispose 避免竞态"
key-files:
  created: []
  modified:
    - "web/src/components/material/MaterialRelationshipGraph.vue"
decisions:
  - "ResizeObserver observe target = .graph-canvas（chartEl.value）本身，非父 .graph-wrap —— 父容器尺寸变化未必反映画布像素尺寸"
  - "didInit + width>0 双检查必需：ResizeObserver spec 允许首次 observe 立即用当前尺寸（可能为 0）回调一次，单守卫位会再次以 0 宽 init"
  - "onBeforeUnmount 顺序：先 resizeObserver.disconnect() 再 chart.dispose() —— 避免 disconnect 的最后一次回调命中已 dispose 的 chart 实例（Use-after-dispose 竞态）"
  - "echarts.init 不再传 height:480，让 ECharts 同时从 DOM 读 width+height；CSS .graph-canvas { width:100%; height:480px } 已提供 height"
  - "范围门禁严守 systematic-debugging ONE change at a time：不动其他 4 个 cartesian ECharts 图（坐标系随 canvas 自适应重排不暴露此问题）+ 不动 force 参数（parchment 主题 UI-SPEC §0.2 锁定）"
metrics:
  duration: "~6 min"
  tasks_completed: 1
  tasks_total: 1
  files_changed: 1
  completed: 2026-08-09
---

# Phase quick Plan 260809-sni: MaterialRelationshipGraph Force Layout Fix Summary

修复 MaterialRelationshipGraph.vue 力导向关系图谱在懒加载 tab 首屏渲染时节点挤在左上角的 bug，并通过 ResizeObserver 补齐 resize + 干净清理生命周期（init 不再传 height:480、disconnect 先于 dispose）。

## Root Cause Recap

`MaterialDetailView.vue:135` 用 `loadedTabs.has('graph')` 懒加载 `<MaterialRelationshipGraph>`，首次切到「关系图谱」tab → 组件 mount → `el-tab-pane` 同时从 `display:none` 切到 `block` → `onMounted` 跑时 `chartEl.value.clientWidth` 仍是 0（下一帧才布局完成）。

既有 `onMounted` 同步 `echarts.init(chartEl.value, 'parchment', { renderer: 'canvas', height: 480 })` —— **只传 height 不传 width，ECharts width 走 DOM fallback=0**。force 布局对初始画布尺寸敏感（节点坐标由力学算法在初始化尺寸内一次性算定），gravity=0.05 中心引力把所有节点拉到 x≈0；又因组件**完全缺少 resize 机制**（无 ResizeObserver / window resize / chart.resize），容器后续变宽也永不自愈。

## Fix Applied

单文件改动 `web/src/components/material/MaterialRelationshipGraph.vue`（+41/-13），只动生命周期相关代码块，不动 `buildOption` / `fetchGraph` / `lifecycleColor` / template / `<style scoped>` / force 参数（parchment 主题 UI-SPEC §0.2 锁定 repulsion:200/gravity:0.05/edgeLength:80/friction:0.3 不变）。

1. **模块级状态扩充**：在 `let chart` 旁加 `let resizeObserver: ResizeObserver | null = null`（卸载时需 disconnect）+ `let didInit = false`（init 幂等守卫位）。
2. **onMounted 重写**：保留 `registerParchmentTheme()`。删掉同步 `echarts.init + chart.on + fetchGraph` 三连，改为 `new ResizeObserver` 观察 `chartEl.value`（即 `.graph-canvas`），回调分两支：
   - **首次 init 分支**（`!didInit`）：从 `entries[0].contentRect.width` 拿真实宽度，`<=0` 直接 return 等下一帧；`>0` 置 `didInit = true` → `echarts.init(chartEl.value, 'parchment', { renderer: 'canvas' })`（**不传 height** 让 ECharts 从 DOM 读 width+height）→ 既有 click handler（窄取 dataType==='node' && data.id → `router.push('/materials/:id?from=graph&material=...')`）→ `fetchGraph()`。
   - **后续 resize 分支**（`didInit && chart`）：调 `chart.resize()` 让 ECharts 在新尺寸下重新计算 canvas 与布局，force 布局在新画布内重新迭代力学。
3. **onBeforeUnmount 扩充**：先 `resizeObserver?.disconnect()` 再 `chart?.dispose()`（避免 disconnect 触发最后一次回调命中已 dispose 的 chart），`didInit = false` 保持组件实例语义幂等。
4. **文件头注释更新**：补一句 ResizeObserver 驱动 deferred init + resize + 干净清理，保留 PITFALLS §6 引用便于演示讲深。

`watch(() => props.depth, () => fetchGraph())` 保持不变 —— `fetchGraph` 内部既有 `if (!chart) return` 守卫，depth 切换发生在 init 完成前会被安全忽略，发生在 init 完成后会正常重绘。

## Files Modified

| File | Commit | Changes |
|------|--------|---------|
| `web/src/components/material/MaterialRelationshipGraph.vue` | `149ca84` | +41/-13，生命周期改为 ResizeObserver 驱动，buildOption/template/style 全部不动 |

## Verification Results

### Automated（本任务 commit 前已全绿）

| Gate | Result |
|------|--------|
| `cd web && npx vue-tsc --noEmit` | **0 errors** |
| `cd web && npm run build` | **PASS**（36.17s，MaterialDetailView chunk 17.15 kB / gzip 5.87 kB，未明显变化） |
| 范围门禁 `git diff --name-only HEAD~1 HEAD` | 仅 `web/src/components/material/MaterialRelationshipGraph.vue`（1 file） |
| `git diff package.json` (root + web/) | 空输出（0 新依赖，ResizeObserver 浏览器原生） |
| 其他 4 个 ECharts 图表组件 `git diff` (analytics/) | 空输出（TrendChart/StageChart/ParetoChart/FiveMOneEChart 0 改动） |
| force 参数 `git diff`（buildOption + `_echarts-theme.ts` graph.force 块） | 空输出（UI-SPEC §0.2 锁定保住） |
| 提交后删除检查 `git diff --diff-filter=D HEAD~1 HEAD` | 空（无意外删除） |

### Pending Human-Check（不阻塞 commit —— 自动化测不到节点坐标）

1. `cd web && npm run dev`，登录 admin，进任意物料详情（如 `/materials/1`）。
2. 点「关系图谱」tab（首次触发懒加载）。
3. **核心断言**：节点铺满 .graph-canvas 整宽（480px 高、横向占满 tab 内容区），中心物料节点（symbolSize 40）居中、关系节点（symbolSize 24）环绕分布 —— 不再挤在左上角。如该物料有 ≥3 个关系节点且仍挤左 → 修复失败。
4. 鼠标拖拽画布（roam:true）应能平移；滚轮缩放正常。
5. 点任一节点 → 跳转 `/materials/:id?from=graph&material=X`（既有 click 行为）。
6. **resize 自愈断言**：拖拽浏览器窗口改变宽度，或开发者工具切换设备模拟（如 iPhone → 桌面），观察图谱在新尺寸下重新布局（chart.resize 触发）—— 节点重新分布且不变形。
7. 切到「基本信息」tab 再切回「关系图谱」tab（组件 unmount + remount）：无 console error、节点再次正确展开（验证 disconnect/dispose 干净）。
8. 切换 depth（如果有 UI 入口，或在 Vue devtools 改 props.depth 2→3）：fetchGraph 触发重新拉取 + setOption(..., true)（notMerge），新拓扑正确绘制。

## Deviations from Plan

None — plan executed exactly as written. 计划列出的所有 6 条关键陷阱（onMounted 不退化为同步 clientWidth 判断 / echarts.init 不传 height / observe target 是 .graph-canvas 不是 .graph-wrap / didInit + width>0 双检查 / disconnect 先于 dispose / 不动 force 参数与其他图表组件）均严格遵守。

## Known Stubs

None. ResizeObserver 是浏览器原生 API，本 plan 触发 0 次 npm install，package.json 0 变更，无占位逻辑、无 mock 数据。

## Threat Flags

None. 本次修复**不引入任何新的信任边界**：
- ResizeObserver 是浏览器原生 API，回调数据（contentRect）来自浏览器布局引擎，无用户可控输入（threat register T-quick-sni-01 accept）。
- 节点 click → router.push 跳转 URL 由服务端 GraphNode.id 派生，既有路径不变，materialId 经 router 参数编码（T-quick-sni-02 accept，既有威胁面未扩大）。
- package.json 0 变更，无供应链引入（T-quick-sni-SC accept）。

## Self-Check: PASSED

- FOUND: `web/src/components/material/MaterialRelationshipGraph.vue`（修改后含 `new ResizeObserver` / `didInit` / `chart.resize()` / `resizeObserver?.disconnect` 四处关键 pattern）
- FOUND: commit `149ca84` 在 `git log --oneline -1`
- FOUND: vue-tsc 0 err + npm run build PASS（36.17s）
- FOUND: 范围门禁通过（1 file changed, package.json + analytics/ + force 参数全 0 改动）
