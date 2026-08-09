// ECharts 主题注册（04-03 Task 2a，UI-SPEC §3.4）。
//
// tree-shakeable 入口：echarts/core + 显式 use([GraphChart, ...components, CanvasRenderer])。
// **禁 import * from 'echarts'**（PITFALLS §tree-shake）。
// 主题消费 _tokens.css 的 ANSI 安全色 + copper accent（与 02-03 视觉语言一致）。
import * as echarts from 'echarts/core'
import { BarChart, GraphChart, LineChart, PieChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  ToolboxComponent,
  GridComponent,
  MarkLineComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

// Phase 7 dashboard append: Bar/Line/Pie 用于 analytics 4 图（Pareto bar+line / Trend line / FiveM1E pie / Stage bar）；
// GraphChart 保留（物料关系图 04-03 用）。D-27：仅 append，不删既有 use 项。
//
// GridComponent / MarkLineComponent（Phase 7 07-REVIEW CR-02 fix）：
//   - GridComponent 是任何含 grid/xAxis/yAxis 的 cartesian 图（Pareto/Trend/Stage）的硬依赖；
//     ECharts 5 tree-shake 入口要求每个 option 引用到的组件都被显式 use()，否则 series 不渲染。
//   - MarkLineComponent 是 ParetoChart 80% 参考线（markLine）的硬依赖；缺失则该 D-04 视觉锚点静默消失。
//   - FiveM1EChart（pie）不需要 grid，但保留也无副作用（仅增 ~2KB bundle）。
echarts.use([
  BarChart,
  GraphChart,
  LineChart,
  PieChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  ToolboxComponent,
  GridComponent,
  MarkLineComponent,
  CanvasRenderer,
])

let registered = false

// readToken 从 :root 读 CSS 变量，缺省回退以保证 SSR/无样式环境不崩。
//
// 导出供 chart 组件复用（Phase 7 07-REVIEW CR-01 fix）：ECharts Canvas 渲染器无法解析
// `var(--ansi-red-700)` 这种 CSS 变量字符串（fillStyle/strokeStyle 只接受具名 / hex /
// rgb() 颜色），必须先在 JS 端解析为 hex 再传给 series.itemStyle / lineStyle / areaStyle。
export function readToken(name: string, fallback: string): string {
  if (typeof window === 'undefined') return fallback
  const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return v || fallback
}

/**
 * analyticsPalette —— 仪表盘 4 图共享的 hex 调色板（Phase 7 07-REVIEW CR-01 fix）。
 *
 * 解决问题：ECharts `renderer: 'canvas'` 走 Canvas 2D API，`fillStyle`/`strokeStyle`
 * **不能解析 CSS 变量** —— `'var(--copper-500)'` 是 invalid color，渲染器静默回退到
 * 上一帧 fill（通常黑或主题默认色）。本模块的 `registerParchmentTheme` 已通过
 * `readToken('--copper-500', '#b87333')` 把 token 解析为 hex 再交给 echarts.registerTheme；
 * 但 chart 组件里的 inline `itemStyle.color: 'var(--...)'` 字符串绕过了这一解析。
 *
 * 使用方式：在 chart 组件 `import { analyticsPalette as PAL } from '@/styles/_echarts-theme'`
 * 然后 `itemStyle: { color: (p) => points[...].cum_fill_eighty ? PAL.copper : PAL.red }`。
 *
 * 解析时机：模块加载时（与 registerParchmentTheme 同模式）。SSR / 无 :root 环境回落 fallback。
 */
export interface AnalyticsPalette {
  /** --copper-500（关键少数高亮、markLine、accent） */
  copper: string
  /** --ansi-red-700（普通不良、danger 语义） */
  red: string
  /** --ansi-amber-600（NG 趋势线、caution 语义） */
  amber: string
  /** --ansi-blue-700（工单阶段、info 语义） */
  blue: string
  /** --ansi-green-700（success 语义） */
  green: string
  /** --ansi-grey-700（中性、累计 % 折线） */
  grey: string
  /** 6 色 5M1E 饼图序列（man/machine/material/method/measurement/environment） */
  fiveMOneE: string[]
}

export const analyticsPalette: AnalyticsPalette = {
  copper: readToken('--copper-500', '#b87333'),
  red: readToken('--ansi-red-700', '#A02B22'),
  amber: readToken('--ansi-amber-600', '#7A5A12'),
  blue: readToken('--ansi-blue-700', '#2E5980'),
  green: readToken('--ansi-green-700', '#316335'),
  grey: readToken('--ansi-grey-700', '#374151'),
  fiveMOneE: [
    readToken('--ansi-red-700', '#A02B22'),
    readToken('--ansi-amber-600', '#7A5A12'),
    readToken('--ansi-blue-700', '#2E5980'),
    readToken('--ansi-green-700', '#316335'),
    readToken('--copper-500', '#b87333'),
    readToken('--ansi-grey-700', '#374151'),
  ],
}

// registerParchmentTheme 注册 'parchment' 主题（力导向图用，UI-SPEC §3.4 + §0.2 anti-patterns）。
// force 参数：repulsion 200 / gravity 0.05 / edgeLength 80 / friction 0.3（UI-SPEC §0.2 锁定）。
// draggable:false / roam:true / rotateEnable:false（UI-SPEC §0.2）。
export function registerParchmentTheme(): void {
  if (registered) return
  const copper = readToken('--copper-500', '#b87333')
  const steel700 = readToken('--ansi-grey-700', '#374151')
  const steel900 = readToken('--ansi-grey-900', '#111827')
  const green = readToken('--ansi-green-700', '#316335')
  const blue = readToken('--ansi-blue-700', '#2E5980')
  const amber = readToken('--ansi-amber-600', '#7A5A12')
  const red = readToken('--ansi-red-700', '#A02B22')
  const grey = readToken('--ansi-grey-500', '#6B7280')

  echarts.registerTheme('parchment', {
    color: [copper, green, blue, amber, red, steel700, grey],
    backgroundColor: 'transparent',
    textStyle: {
      fontFamily: readToken('--font-sans', 'IBM Plex Sans, sans-serif'),
      color: steel900,
    },
    title: { textStyle: { color: steel900 }, subtextStyle: { color: steel700 } },
    legend: { textStyle: { color: steel700 } },
    tooltip: {
      backgroundColor: steel900,
      textStyle: { color: '#fff' },
      borderColor: copper,
    },
    graph: {
      roam: true,
      draggable: false,
      rotateEnable: false,
      layout: 'force',
      force: {
        repulsion: 200,
        gravity: 0.05,
        edgeLength: 80,
        friction: 0.3,
      },
      label: { show: true, color: steel900, fontSize: 11 },
      lineStyle: { color: steel700, width: 1, curveness: 0.1 },
      emphasis: { focus: 'adjacency', lineStyle: { width: 2 } },
    },
  })
  registered = true
}

export default echarts
