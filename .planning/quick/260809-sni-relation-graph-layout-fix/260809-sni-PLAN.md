---
phase: quick
plan: 260809-sni
slug: sni-relation-graph-layout-fix
type: execute
wave: 1
depends_on: []
files_modified:
  - web/src/components/material/MaterialRelationshipGraph.vue
autonomous: true
requirements: [MAT-08]
bug: "MaterialRelationshipGraph 力导向图懒加载 tab 首屏 clientWidth=0 → echarts.init 以 0 宽初始化 force 布局 → 节点被 gravity 拉到左侧永久挤在左上角；组件无 resize 机制不自愈"

must_haves:
  truths:
    - "切到「关系图谱」tab 首屏：节点铺满整个 .graph-canvas 宽度，不再挤在左上角"
    - "窗口缩放 / 侧栏折叠导致 .graph-canvas 尺寸变化：图谱自适应新尺寸（chart.resize），不变形不挤左"
    - "点击节点仍正常跳转 /materials/:id?from=graph&material=... （既有 click handler 行为不变）"
    - "切换 depth（2→3 等）仍触发 fetchGraph 重绘（既有 watch 行为不变）"
    - "组件卸载时无内存泄漏：chart.dispose + resizeObserver.disconnect 都被调用"
  artifacts:
    - path: "web/src/components/material/MaterialRelationshipGraph.vue"
      provides: "ResizeObserver 驱动的 ECharts 生命周期（deferred init + 后续 resize + 干净清理）"
      contains: "new ResizeObserver"
  key_links:
    - from: "ResizeObserver observe(.graph-canvas) 首次回调 width>0"
      to: "echarts.init + chart.on('click') + fetchGraph()"
      via: "didInit 守卫位避免重复 init"
      pattern: "didInit"
    - from: "ResizeObserver 后续回调（尺寸变化）"
      to: "chart.resize()"
      via: "didInit===true 分支"
      pattern: "chart\\.resize\\(\\)"
    - from: "onBeforeUnmount"
      to: "resizeObserver.disconnect + chart.dispose"
      via: "顺序清理：先断观察者再释放图表实例"
      pattern: "resizeObserver\\?\\.disconnect"
---

<objective>
修复 MaterialRelationshipGraph.vue 力导向关系图谱在懒加载 tab 首屏渲染时节点挤在左上角的 bug。

Purpose: MAT-08（关系图谱）当前不可演示 —— 节点永远挤在左上角，无法读出物料间关系拓扑，主线「物料详情→关系图谱」叙事断一环。根因是 ECharts force 布局对初始画布尺寸敏感（节点坐标是力学算法在初始化尺寸内一次性算定），而懒加载 tab 首屏 `onMounted` 时 `el-tab-pane` 刚从 `display:none` 切换、`chartEl.clientWidth===0`，加上 `echarts.init` 调用未传 `width`（仅传 `height:480`）让 ECharts 回退读 DOM 0 宽，gravity=0.05 中心引力把所有节点拉到 x≈0；组件又完全缺少 resize 机制（无 ResizeObserver / window resize / chart.resize），容器后续变宽也永不自愈。

Output: 单文件改动 —— MaterialRelationshipGraph.vue 重构生命周期为 ResizeObserver 驱动（首次拿到真实宽度才 init；后续尺寸变化走 chart.resize），并补齐 disconnect 清理。不修改 force 参数（parchment 主题锁定 UI-SPEC §0.2）、不修改其他 4 个 ECharts 图表组件（systematic-debugging：ONE change at a time）。
</objective>

<execution_context>
@$HOME/.claude/get-shit-done/workflows/execute-plan.md
@$HOME/.claude/get-shit-done/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@./CLAUDE.md

# 待修复组件（必读 — 全文已在 planner 上下文中）
@web/src/components/material/MaterialRelationshipGraph.vue

# 调用方（el-tabs 懒加载图谱 tab 的源头）
@web/src/views/MaterialDetailView.vue

# ECharts 主题（parchment force 参数 repulsion:200/gravity:0.05/edgeLength:80/friction:0.3 由主题锁定，本 plan 不动）
@web/src/styles/_echarts-theme.ts

<interfaces>
<!-- 关键契约：executor 直接使用，无需再探索代码 -->

## 当前 MaterialRelationshipGraph.vue 待改的生命周期片段（lines 7, 17, 108-133）

```typescript
// line 7（imports，保持不变）
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

// line 16-17（模块级 chart 句柄，需在它旁边加 resizeObserver + didInit）
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

// line 108-122（当前 onMounted — 直接 init，不等待 DOM 真实宽度）
onMounted(() => {
  registerParchmentTheme()
  if (chartEl.value) {
    chart = echarts.init(chartEl.value, 'parchment', { renderer: 'canvas', height: 480 })
    chart.on('click', (params: any) => { /* 节点点击跳转 /materials/:id */ })
    fetchGraph()
  }
})

// line 124-127（depth watch — 保持不变；fetchGraph 内部已 `if (!chart) return` 守卫）
watch(() => props.depth, () => fetchGraph())

// line 129-133（当前清理 — 只 dispose chart，不 disconnect observer）
onBeforeUnmount(() => {
  chart?.dispose()
  chart = null
})
```

## CSS 契约（已存在，不动）

```css
/* MaterialRelationshipGraph.vue line 161-164 */
.graph-canvas {
  width: 100%;       /* 真实宽度由父容器决定，懒加载 tab 首屏 = 0 */
  height: 480px;     /* 固定高度 — echarts.init 不再写死 height，从 DOM 读 */
}
```

## 调用方懒加载机制（不改 — 仅作背景）

`MaterialDetailView.vue:135`：`<MaterialRelationshipGraph v-if="loadedTabs.has('graph')" ... />`
首次切到「关系图谱」tab → `loadedTabs.add('graph')` → `v-if` 从 false→true → 组件 mount → `el-tab-pane` 的 `display` 同时从 `none` 切到 `block` → `onMounted` 跑时 `chartEl.clientWidth` 还是 0（下一帧才布局完成）。这就是 ResizeObserver 要解决的问题：等布局完成拿到真实宽度再 init。

## ECharts 契约（保持 tree-shakeable 入口）

```typescript
// 已 import（line 9），保持不变 — 不要改成 `import * from 'echarts'`（PITFALLS §tree-shake）
import echarts, { registerParchmentTheme } from '@/styles/_echarts-theme'
```

## ResizeObserver 契约（标准 Web API，无新依赖）

- 浏览器原生：`new ResizeObserver((entries: ResizeObserverEntry[], observer: ResizeObserver) => void)`
- `observer.observe(targetEl)` —— 首次 observe 会立即用**当前**尺寸回调一次（即便尺寸为 0，这是 spec 行为，需 didInit 守卫位过滤）
- `observer.disconnect()` —— 停止所有观察，组件卸载时调用
- `entry.contentRect.width` —— 浮点像素宽，>0 才算布局完成
- SSR 安全：本组件已确认在 client-only 路由下渲染（el-tab-pane 内），无需 `typeof ResizeObserver === 'undefined'` 守卫

## fetchGraph 既有守卫（line 92，保持不变）

```typescript
async function fetchGraph() {
  // ...
  if (!chart) return  // ← 已存在；ResizeObserver 尚未 init 完成时 watch(depth) 触发会被这里拦住
  chart.setOption(buildOption(nodes, edges), true)
}
```
</interfaces>
</context>

<tasks>

<task type="auto">
  <name>Task 1: 重构 MaterialRelationshipGraph 生命周期为 ResizeObserver 驱动的 deferred-init + resize + 干净清理</name>
  <files>web/src/components/material/MaterialRelationshipGraph.vue</files>
  <action>
修复 force 布局以 0 宽初始化导致的「节点挤左上角」+ 组件无 resize 机制不自愈两个问题，只动这一个文件、只改生命周期相关代码块（lines 7/17/108-133），不动 buildOption / fetchGraph / lifecycleColor / template / style / force 参数（parchment 主题锁定 UI-SPEC §0.2，repulsion:200/gravity:0.05/edgeLength:80/friction:0.3 不变）。

具体改动：

1. **模块级状态扩充（line 17 附近）**：在 `let chart: echarts.ECharts | null = null` 旁加两个句柄 —— `let resizeObserver: ResizeObserver | null = null`（观察者实例，卸载时需 disconnect）和 `let didInit = false`（init 幂等守卫位，避免 ResizeObserver 首次回调即便 width=0 也走 init 分支 / 后续多次回调重复 init）。

2. **重写 onMounted（line 108-122）**：保留 `registerParchmentTheme()` 调用（主题必须先于 init 注册，既有不变）。删掉同步 `echarts.init + chart.on + fetchGraph` 三连。改为：当 `chartEl.value` 存在时 `new ResizeObserver` 创建观察者、存入 `resizeObserver` 变量、`resizeObserver.observe(chartEl.value)`。回调逻辑分两支：
   - **首次 init 分支**（`!didInit`）：从 `entries[0].contentRect.width`（或 fallback 读 `chartEl.value.clientWidth`）拿真实宽度。宽度仍 `<=0` 时直接 return（等下一帧，ResizeObserver 会在布局完成后再次回调）。宽度 `>0` 时置 `didInit = true`，调 `echarts.init(chartEl.value, 'parchment', { renderer: 'canvas' })` —— **不再传 `height: 480`**（让 ECharts 从 DOM 读真实宽高，CSS `.graph-canvas { width:100%; height:480px }` 已提供 height），赋给 `chart` 变量，注册既有 click handler（`chart.on('click', ...)` 节点点击跳转 `/materials/:id?from=graph&material=...`，逻辑与既有完全一致，参数窄取 dataType==='node' && data.id），然后 `fetchGraph()`。
   - **后续 resize 分支**（`didInit && chart`）：调 `chart.resize()`（让 ECharts 在新尺寸下重新计算 canvas 与布局；force 布局会在新画布内重新迭代力学，节点重新展开）。
   
   注意 ResizeObserver 首次 observe 会立即用当前尺寸（可能为 0）回调一次，所以 didInit 守卫位 + width>0 检查缺一不可。

3. **扩充 onBeforeUnmount（line 129-133）**：在既有 `chart?.dispose(); chart = null` 之前加 `resizeObserver?.disconnect(); resizeObserver = null`（先断观察者再释放图表实例，避免 disconnect 触发最后一次回调时 chart 已 dispose 的竞态）。建议同时把 `didInit` 重置为 `false`（组件实例语义上保持幂等，虽然 Vue setup 只跑一次但好习惯）。

4. **保持不变**：
   - `watch(() => props.depth, () => fetchGraph())` 不动 —— `fetchGraph` 内部已有 `if (!chart) return` 守卫，depth 切换发生在 init 完成前会被安全忽略，发生在 init 完成后会正常重绘。
   - `buildOption` / `fetchGraph` / `lifecycleColor` / `tooLarge` / `tooLargeMsg` / template / `<style scoped>` 全部不动。
   - imports 不动 —— `ResizeObserver` 是浏览器原生 API 无需 import，既有 `onBeforeUnmount/onMounted/ref/watch` + `echarts/registerParchmentTheme` + `getMaterialGraph/GraphNode/GraphEdge` + `MaterialLifecycleChip` 全保留。

5. **禁止扩散范围**（systematic-debugging：ONE change at a time）：不要顺手「修复」其他 4 个 ECharts 图表组件（TrendChart/StageChart/ParetoChart/FiveMOneEChart）—— 它们是 cartesian 图（bar/line/pie），坐标系随 canvas 自适应重排不暴露此问题，且不属于本 bug；它们的 resize 改进留给独立 task 评估。也不要改 force 参数「凑效」—— 那是治标且违反 UI-SPEC §0.2 锁定。

6. **注释更新**：line 1-6 的文件头注释提到「onBeforeUnmount chart.dispose」一段，可在注释里补一句「ResizeObserver 驱动 deferred init（懒加载 tab 首屏 clientWidth=0 时不 init，等真实宽度）+ resize + 干净清理」，保留 PITFALLS §6 内存泄漏的引用，便于演示讲深。

关键陷阱（executor 留心）：
- 不要在 onMounted 里同步判断 `chartEl.value.clientWidth > 0` 然后 init —— 这等于退化回现状，因为 `clientWidth` 在 mount 那一帧仍是 0；必须用 ResizeObserver 异步等布局完成。
- 不要传 `height: 480` 给 `echarts.init` —— 那是当前 bug 的一部分（强制 ECharts 用传入 height 但 width 走 DOM fallback=0）。让 ECharts 同时从 DOM 读 width 与 height。
- `resizeObserver` observe 的 target 是 `chartEl.value`（即 `.graph-canvas` div），不是它的父 `.graph-wrap`。
- didInit 守卫位是必需的：ResizeObserver 在某些浏览器会以 `width=0` 触发首次回调（spec 允许），没有守卫位 + width 检查会再次以 0 宽 init。
  </action>
  <verify>
    <automated>cd web && npx vue-tsc --noEmit && npm run build</automated>
    <human-check>
      浏览器手动验证（修复 force 布局 bug 必须肉眼确认，自动化测不到节点坐标）：
      1. `cd web && npm run dev`，登录 admin，进任意物料详情（如 /materials/1）。
      2. 点「关系图谱」tab（首次触发懒加载）。
      3. **核心断言**：节点铺满 .graph-canvas 整宽（480px 高、横向占满 tab 内容区），中心物料节点（symbolSize 40）居中、关系节点（symbolSize 24）环绕分布 —— 不再挤在左上角。如该物料有 ≥3 个关系节点且仍挤左 → 修复失败。
      4. 鼠标拖拽画布（roam:true）应能平移；滚轮缩放正常。
      5. 点任一节点 → 跳转 /materials/:id?from=graph&material=X（既有 click 行为）。
      6. **resize 自愈断言**：拖拽浏览器窗口改变宽度，或开发者工具切换设备模拟（如 iPhone → 桌面），观察图谱在新尺寸下重新布局（chart.resize 触发）—— 节点重新分布且不变形。
      7. 切到「基本信息」tab 再切回「关系图谱」tab（组件 unmount + remount）：无 console error、节点再次正确展开（验证 disconnect/dispose 干净）。
      8. 切换 depth（如果有 UI 入口，或在 Vue devtools 改 props.depth 2→3）：fetchGraph 触发重新拉取 + setOption(..., true)（notMerge），新拓扑正确绘制。
    </human-check>
  </verify>
  <done>
    1. `npx vue-tsc --noEmit` 0 errors。
    2. `npm run build` PASS（MaterialRelationshipGraph chunk 体积不应明显变化 —— ResizeObserver 是原生 API 无新依赖，package.json 0 变更）。
    3. 人工验证步骤 3：关系图谱 tab 首屏节点铺满 canvas、不挤左上角（核心 bug 修复）。
    4. 人工验证步骤 6：窗口缩放下 chart.resize 自适应（resize 机制补齐）。
    5. 人工验证步骤 5+7：节点点击跳转 + 组件 unmount/remount 无 console error（既有行为不回归）。
    6. 只改 MaterialRelationshipGraph.vue 一个文件；其他 4 个 ECharts 图表组件 0 改动；force 参数 0 改动；package.json 0 改动。
  </done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

本次修复**不引入任何新的信任边界**。改动范围限定在单个 Vue 组件的客户端生命周期代码（ResizeObserver 是浏览器原生 API），不触及：
- HTTP 请求/响应处理（fetchGraph 与 axios 拦截器路径不变）
- 鉴权/会话（既有 JWT 双端守卫不变）
- 用户输入处理（节点点击回调参数窄取 dataType==='node' && data.id 不变，跳转目标 URL 由 router.push 内置编码处理）
- 第三方依赖（package.json 0 变更，无供应链引入）

## STRIDE Threat Register

| Threat ID | Category | Component | Disposition | Mitigation Plan |
|-----------|----------|-----------|-------------|-----------------|
| T-quick-sni-01 | Tampering | ResizeObserver 回调 → chart.resize / echarts.init | accept | ResizeObserver 是浏览器原生 API，回调数据（contentRect）来自浏览器布局引擎，无用户可控输入；接受无需缓解 |
| T-quick-sni-02 | Information Disclosure | 节点点击 → router.push 跳转目标 | accept | 跳转 URL 由服务端返回的 GraphNode.id 派生，既有路径不变；materialId 经 router 参数编码；接受（既有威胁面，本 plan 不扩大） |
| T-quick-sni-SC | Tampering | npm 依赖安装 | accept | 本 plan 触发 0 次 npm install（package.json 0 变更，ResizeObserver 是浏览器原生 API），无供应链风险；如 executor 误装新包则改为 mitigate（拒绝并回滚） |
</threat_model>

<verification>
除 Task 1 内置的 verify 外，整体 phase 检查：

1. **构建门禁**：`cd web && npx vue-tsc --noEmit && npm run build` 全绿。
2. **范围门禁**：`git diff --stat` 仅 `web/src/components/material/MaterialRelationshipGraph.vue` 一个文件（1 file changed），`git diff package.json` 空输出。
3. **回归门禁**：项目内其他 4 个 ECharts 图表组件（web/src/components/analytics/{TrendChart,StageChart,ParetoChart,FiveMOneEChart}.vue）`git diff` 空输出。
4. **force 参数门禁**：`MaterialRelationshipGraph.vue` 的 `buildOption` 内 `force: { repulsion, gravity, edgeLength, friction }` 四参数行未变（UI-SPEC §0.2 锁定）；`_echarts-theme.ts` 的 `graph.force` 块未变。
5. **核心 bug 修复**：人工验证关系图谱 tab 首屏节点铺满 canvas 不挤左（Task 1 步骤 3）。
6. **resize 自愈**：人工验证窗口缩放下图谱自适应（Task 1 步骤 6）。
</verification>

<success_criteria>
- [ ] MaterialRelationshipGraph.vue 使用 ResizeObserver：首次回调 width>0 才 echarts.init（didInit 守卫），后续尺寸变化走 chart.resize
- [ ] echarts.init 不再传 `height: 480`（从 DOM 读真实宽高）
- [ ] onBeforeUnmount 同时清理 resizeObserver.disconnect + chart.dispose（顺序：先 disconnect 再 dispose）
- [ ] 关系图谱 tab 首屏节点铺满 canvas、不挤左上角（核心 bug 修复，人工验证）
- [ ] 窗口缩放下 chart.resize 自适应（resize 机制补齐，人工验证）
- [ ] 既有行为不回归：节点点击跳转、depth watch 重绘、组件 unmount/remount 无 console error
- [ ] vue-tsc 0 err + npm run build PASS
- [ ] 仅改 MaterialRelationshipGraph.vue 一个文件；package.json 0 变更；其他 4 个图表组件 0 改动；force 参数 0 改动
</success_criteria>

<output>
完成后创建 `.planning/quick/260809-sni-relation-graph-layout-fix/260809-sni-SUMMARY.md`
</output>
