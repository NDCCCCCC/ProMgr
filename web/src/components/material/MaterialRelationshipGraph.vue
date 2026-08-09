<script setup lang="ts">
// MaterialRelationshipGraph —— ECharts 力导向关系图谱（04-03 Task 2a，UI-SPEC §5.4 + §3.4）。
//
// tree-shake 入口（echarts/core，禁 import * from 'echarts'，PITFALLS §tree-shake）。
// 服务端 BFS 聚合 {nodes,edges}（04-02）；50 节点硬上限 → ErrGraphTooLarge(code=10033) → el-empty 兜底（D-24）。
// ResizeObserver 驱动 deferred init（懒加载 tab 首屏 clientWidth=0 时不 init，等真实宽度）+ resize + 干净清理（disconnect 先于 dispose）。
// onBeforeUnmount chart.dispose（PITFALLS §6 内存泄漏）。
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import echarts, { registerParchmentTheme } from '@/styles/_echarts-theme'
import { getMaterialGraph, type GraphNode, type GraphEdge } from '@/api/material'
import MaterialLifecycleChip from './MaterialLifecycleChip.vue'

const props = withDefaults(defineProps<{ materialId: number; depth?: number }>(), { depth: 2 })

const router = useRouter()
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null
// ResizeObserver 驱动 deferred init：懒加载 tab 首屏 clientWidth=0 时不 init，等真实宽度回调；
// 后续尺寸变化触发 chart.resize 让 force 布局在新画布内重新迭代力学。
let resizeObserver: ResizeObserver | null = null
// init 幂等守卫位 —— ResizeObserver 首次 observe 会立即用当前尺寸（可能为 0）回调一次（spec 允许），
// 需此守卫位 + width>0 双检查避免以 0 宽 init 或重复 init。
let didInit = false
const loading = ref(false)
// GRAPH_TOO_LARGE 兜底：显示 el-empty（D-24）
const tooLarge = ref(false)
const tooLargeMsg = ref('')

function lifecycleColor(lc?: string): string {
  switch (lc) {
    case 'mass_production':
      return 'var(--ansi-green-700)'
    case 'nrnd':
      return 'var(--ansi-blue-700)'
    case 'ltb':
      return 'var(--ansi-amber-600)'
    case 'eol':
      return 'var(--ansi-red-700)'
    default:
      return 'var(--copper-500)'
  }
}

function buildOption(nodes: GraphNode[], edges: GraphEdge[]) {
  return {
    tooltip: {
      formatter: (p: { dataType: string; data: GraphNode & { value?: string } }) => {
        if (p.dataType === 'node') {
          return `${p.data.code} · ${p.data.name}<br/>${p.data.lifecycle || ''} ${p.data.is_avl ? '· AVL' : ''}`
        }
        return p.data?.value || ''
      },
    },
    series: [
      {
        type: 'graph',
        layout: 'force',
        roam: true,
        draggable: false,
        label: { show: true, position: 'right', fontSize: 11 },
        force: { repulsion: 200, gravity: 0.05, edgeLength: 80, friction: 0.3 },
        emphasis: { focus: 'adjacency' },
        data: nodes.map((n) => ({
          id: String(n.id),
          name: n.code,
          code: n.code,
          lifecycle: n.lifecycle,
          is_avl: n.is_avl,
          symbolSize: n.is_center ? 40 : 24,
          itemStyle: {
            color: lifecycleColor(n.lifecycle),
            // 非 AVL 加斜纹 overlay（decoration）
            ...(n.is_avl === false ? { borderColor: 'var(--ansi-red-700)', borderWidth: 2 } : {}),
          },
          label: { show: true, formatter: n.code },
        })),
        links: edges.map((e) => ({
          source: String(e.source),
          target: String(e.target),
          lineStyle: {
            color: 'var(--ansi-grey-700)',
            type: e.type === 'supplier' ? 'solid' : 'dashed',
          },
          label: { show: !!e.label, formatter: e.label || '' },
        })),
      },
    ],
  }
}

async function fetchGraph() {
  loading.value = true
  tooLarge.value = false
  try {
    const env = await getMaterialGraph(props.materialId, props.depth)
    const nodes = env.data.nodes || []
    const edges = env.data.edges || []
    if (!chart) return
    chart.setOption(buildOption(nodes, edges), true)
  } catch (e) {
    const err = e as { response?: { data?: { code?: number; message?: string } } }
    const code = err?.response?.data?.code
    if (code === 10033) {
      // ErrGraphTooLarge：el-empty 兜底（D-24），不崩溃
      tooLarge.value = true
      tooLargeMsg.value = err?.response?.data?.message || '关系节点超过 50 上限'
    }
    // 其它错误由 axios 拦截器弹 toast
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  registerParchmentTheme()
  if (!chartEl.value) return
  // 不在 onMounted 同步判断 clientWidth>0 然后 init —— mount 那一帧 clientWidth 仍是 0（懒加载
  // tab 刚从 display:none 切到 block，下一帧才布局完成）。必须用 ResizeObserver 异步等布局完成拿到
  // 真实宽度再 init，这是根治「force 布局以 0 宽初始化 → 节点被 gravity 拉到左侧永久挤在左上角」的唯一办法。
  resizeObserver = new ResizeObserver((entries) => {
    if (!didInit) {
      // 首次 init 分支：等真实宽度（ResizeObserver spec 允许首次回调 width=0，必须 width>0 检查）
      const width = entries[0]?.contentRect.width ?? chartEl.value?.clientWidth ?? 0
      if (width <= 0) return // 等下一帧布局完成
      didInit = true
      // 不传 height: 480 —— 让 ECharts 同时从 DOM 读 width + height（CSS .graph-canvas 已提供 480px 高）。
      // 旧代码只传 height 让 width 走 DOM fallback=0 正是本 bug 成因之一。
      chart = echarts.init(chartEl.value, 'parchment', { renderer: 'canvas' })
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      chart.on('click', (params: any) => {
        // echarts 事件回调参数为 ECElementEvent（data 形态多变），这里窄取 graph node 点击。
        const p = params as { dataType?: string; data?: { id?: number } }
        if (p.dataType === 'node' && p.data?.id) {
          router.push(`/materials/${p.data.id}?from=graph&material=${props.materialId}`)
        }
      })
      fetchGraph()
    } else if (chart) {
      // 后续 resize 分支：窗口缩放 / 侧栏折叠导致 .graph-canvas 尺寸变化时，让 ECharts 在新尺寸下
      // 重新计算 canvas 与布局；force 布局会在新画布内重新迭代力学，节点重新展开（resize 自愈）。
      chart.resize()
    }
  })
  // observe 的 target 是 .graph-canvas 本身（chartEl.value），不是它的父 .graph-wrap。
  resizeObserver.observe(chartEl.value)
})

watch(
  () => props.depth,
  () => fetchGraph()
)

onBeforeUnmount(() => {
  // PITFALLS §6：先断观察者再释放图表实例，避免 disconnect 触发最后一次回调命中已 dispose 的 chart。
  resizeObserver?.disconnect()
  resizeObserver = null
  chart?.dispose()
  chart = null
  didInit = false // 组件实例语义上保持幂等（Vue setup 只跑一次，但好习惯）
})
</script>

<template>
  <div class="graph-wrap" v-loading="loading">
    <div v-if="tooLarge" class="graph-too-large">
      <el-empty :description="`关系过多（${tooLargeMsg}），请先筛选物料`">
        <el-button type="primary" @click="router.push('/materials')">返回物料列表</el-button>
      </el-empty>
    </div>
    <div v-else ref="chartEl" class="graph-canvas"></div>
    <div class="legend">
      <MaterialLifecycleChip lifecycle="mass_production" />
      <MaterialLifecycleChip lifecycle="nrnd" />
      <MaterialLifecycleChip lifecycle="ltb" />
      <MaterialLifecycleChip lifecycle="eol" />
      <span class="legend-hint">点击节点跳转物料详情</span>
    </div>
  </div>
</template>

<style scoped>
.graph-wrap {
  position: relative;
  background: var(--ansi-grey-100);
  border: 1px solid var(--hairline);
  border-radius: var(--border-radius);
}
.graph-canvas {
  width: 100%;
  height: 480px;
}
.graph-too-large {
  height: 480px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.legend {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-top: 1px solid var(--hairline);
  flex-wrap: wrap;
}
.legend-hint {
  margin-left: auto;
  font-size: 12px;
  color: var(--ansi-grey-500);
}
</style>
