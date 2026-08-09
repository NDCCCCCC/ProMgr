<script setup lang="ts">
// FishboneDiagram —— 手写 SVG 鱼骨图组件（Phase 5 05-02 Task 1，CONTEXT §D-12 + §D-14 + §D-35）。
//
// 设计要点：
//   - 主脊水平（左→右），结果标签「结果 / Effect」在右端
//   - 六骨与主脊成 60° 角；三骨上下错开（upper: man/method/measurement；lower: machine/material/environment）
//   - 端点坐标解析（cos/sin），详见 ./fishbone-layout.ts computeLayout 纯函数
//   - 大骨 hit-area 透明 line（stroke-width=24，WCAG 2.5.8 触控目标）
//   - 根因高亮：<g :class="{ 'root-cause': cause.is_root }"> + :stroke 切换 CSS 变量
//   - 三级下钻：父组件接收 @addCause / @toggleRoot / @deleteCause 事件，自行弹 dialog 录入
//   - PNG 导出（D-37）：父组件提供 @export 事件钩子或直接调 exportPng 纯函数
//
// **不引 ECharts**（Phase 1 已锁决策）。颜色 token 全部用 var(--ansi-red-700 / --copper-500 /
// --steel-400 / --steel-300 / --ink-900 / --hairline / --border-radius / --touch-target-min)。
import { computed, ref } from 'vue'
import {
  computeLayout,
  CATEGORY_ANGLES,
  CATEGORY_LABELS,
  exportPng,
  type NcrCauseCategory,
} from './fishbone-layout'
import type { NcrCause } from '@/api/ncr'

// ============================================================
// Props / Emits
// ============================================================
const props = defineProps<{
  /** cause 数据（来自 ncrStore.currentNcr.causes），父组件负责传入 */
  causes: NcrCause[]
}>()

const emit = defineEmits<{
  /** 大骨 click → 父组件弹 dialog 录入 category 内容 */
  (e: 'addCause', payload: { category: NcrCauseCategory; content: string }): void
  /** 勾选根因 → 父组件调 API + snapshot 回滚 */
  (e: 'toggleRoot', causeId: number): void
  /** 删除单条 cause */
  (e: 'deleteCause', causeId: number): void
}>()

// ============================================================
// 几何常量（与 fishbone-layout.ts 默认值同步）
// ============================================================
const SPINE_START_X = 200
const SPINE_END_X = 800
const SPINE_Y = 300
const RIB_LENGTH = 260

const layout = computed(() =>
  computeLayout(SPINE_START_X, SPINE_END_X, SPINE_Y, RIB_LENGTH)
)

// ============================================================
// 同骨折叠（CONTEXT §D-14）
// ============================================================
const folded = ref<Set<NcrCauseCategory>>(new Set())

function toggleFold(cat: NcrCauseCategory): void {
  if (folded.value.has(cat)) {
    folded.value.delete(cat)
  } else {
    folded.value.add(cat)
  }
  // 触发响应式（Set 修改不会自动触发 ref 重渲）
  folded.value = new Set(folded.value)
}

// ============================================================
// cause 按 category 分组（5Why 三级下钻）
// ============================================================
const causesByCategory = computed(() => {
  const map: Record<NcrCauseCategory, NcrCause[]> = {
    man: [],
    machine: [],
    material: [],
    method: [],
    measurement: [],
    environment: [],
  }
  for (const c of props.causes) {
    map[c.category].push(c)
  }
  return map
})

// WR-06: endpoint of a cause's sub-bone. Previously every cause used only
// (level-1)*36, so two level-2 causes under one bone rendered on identical
// coordinates (stacked/invisible). Spreading each cause by its index within the
// category gives distinct endpoints; level still pushes deeper causes further
// toward the spine.
function causeEnd(cat: NcrCauseCategory, c: NcrCause, idx: number): { x: number; y: number } {
  const base = layout.value[cat]
  const dir = CATEGORY_ANGLES[cat].upper ? -1 : 1
  const off = (c.level - 1) * 36 + idx * 26
  return { x: base.x - off, y: base.y + dir * off }
}

// ============================================================
// 大骨 click —— emit addCause 事件，父组件负责弹 dialog
// ============================================================
function onRibClick(cat: NcrCauseCategory): void {
  emit('addCause', { category: cat, content: '' })
}

// ============================================================
// 根因勾选 toggle
// ============================================================
function onToggleRoot(causeId: number, ev: Event): void {
  ev.stopPropagation()
  emit('toggleRoot', causeId)
}

// ============================================================
// 删除单条 cause
// ============================================================
function onDeleteCause(causeId: number, ev: Event): void {
  ev.stopPropagation()
  emit('deleteCause', causeId)
}

// ============================================================
// PNG 导出（D-37）—— 调用纯函数 exportPng
// ============================================================
const svgRef = ref<SVGSVGElement | null>(null)
async function onExportPng(): Promise<void> {
  if (!svgRef.value) return
  try {
    await exportPng(svgRef.value, `fishbone-${Date.now()}.png`)
  } catch (e) {
    // 错误信息已足够；不重复弹 ElMessage 以免噪音
    // eslint-disable-next-line no-console
    console.error('Fishbone PNG export failed:', e)
  }
}

// 暴露方法给父组件（template ref）调用
defineExpose({ exportPng: onExportPng, svgRef })
</script>

<template>
  <div class="fishbone-wrap">
    <div class="fishbone-toolbar">
      <span class="title">鱼骨图（5M1E）</span>
      <el-button size="small" text @click="onExportPng">导出 PNG</el-button>
    </div>
    <svg
      ref="svgRef"
      class="fishbone-svg"
      viewBox="0 0 1000 600"
      preserveAspectRatio="xMidYMid meet"
      xmlns="http://www.w3.org/2000/svg"
      role="img"
      aria-label="鱼骨图（5M1E 鱼骨根因分析）"
    >
      <!-- 背景 -->
      <rect x="0" y="0" width="1000" height="600" fill="#ffffff" />

      <!-- 主脊 -->
      <line
        :x1="SPINE_START_X"
        :y1="SPINE_Y"
        :x2="SPINE_END_X"
        :y2="SPINE_Y"
        stroke="var(--copper-500)"
        stroke-width="3"
      />
      <!-- 结果箭头 + label（右端） -->
      <polygon
        :points="`${SPINE_END_X},${SPINE_Y} ${SPINE_END_X - 18},${SPINE_Y - 10} ${SPINE_END_X - 18},${SPINE_Y + 10}`"
        fill="var(--copper-500)"
      />
      <text
        :x="SPINE_END_X + 8"
        :y="SPINE_Y + 5"
        font-size="16"
        font-weight="600"
        fill="var(--ink-900, #111827)"
      >结果 / Effect</text>

      <!-- 左侧问题描述框 -->
      <rect
        x="20"
        :y="SPINE_Y - 36"
        width="160"
        height="72"
        fill="var(--copper-500)"
        stroke="var(--copper-700, #8b5a2b)"
        stroke-width="2"
        rx="2"
      />
      <text
        x="100"
        :y="SPINE_Y - 12"
        font-size="13"
        font-weight="600"
        fill="#ffffff"
        text-anchor="middle"
      >问题描述</text>
      <text
        x="100"
        :y="SPINE_Y + 8"
        font-size="11"
        fill="#ffffff"
        text-anchor="middle"
      >参见 NCR title</text>
      <text
        x="100"
        :y="SPINE_Y + 24"
        font-size="11"
        fill="#ffffff"
        text-anchor="middle"
      >点击大骨录入</text>

      <!-- 6 大骨（按 category 循环） -->
      <template v-for="cat in (['man','method','measurement','machine','material','environment'] as NcrCauseCategory[])" :key="cat">
        <g :class="['rib', `rib-${cat}`, { upper: CATEGORY_ANGLES[cat].upper, folded: folded.has(cat) }]">
          <!-- 大骨可视绘制（默认铜色 / 根因骨变红） -->
          <line
            :x1="SPINE_END_X"
            :y1="SPINE_Y"
            :x2="layout[cat].x"
            :y2="layout[cat].y"
            stroke="var(--copper-500)"
            stroke-width="2.5"
            stroke-linecap="round"
          />
          <!-- 大骨 hit-area 透明层（24px 触控目标） -->
          <line
            :x1="SPINE_END_X"
            :y1="SPINE_Y"
            :x2="layout[cat].x"
            :y2="layout[cat].y"
            stroke="transparent"
            stroke-width="24"
            stroke-linecap="round"
            class="rib-hit"
            @click="onRibClick(cat)"
          />
          <!-- 大骨 label -->
          <text
            :x="(SPINE_END_X + layout[cat].x) / 2"
            :y="(SPINE_Y + layout[cat].y) / 2 - (CATEGORY_ANGLES[cat].upper ? 6 : -6)"
            font-size="13"
            font-weight="600"
            fill="var(--ink-900, #111827)"
            text-anchor="middle"
            class="rib-label"
          >{{ CATEGORY_LABELS[cat] }}（{{ cat }}）</text>

          <!-- 该 category 下已录入的 cause（按 level 渲染：1=大骨刺、2=中骨刺、3=小骨刺） -->
          <g v-if="!folded.has(cat)" class="causes">
            <g v-for="(c, idx) in causesByCategory[cat]" :key="c.id" :class="['cause', { 'root-cause': c.is_root }]">
              <!-- 中骨（level=2）+ 小骨（level=3）从大骨端点向内延伸；causeEnd 用 idx 错峰 -->
              <line
                :x1="layout[cat].x"
                :y1="layout[cat].y"
                :x2="causeEnd(cat, c, idx).x"
                :y2="causeEnd(cat, c, idx).y"
                :stroke="c.is_root ? 'var(--ansi-red-700)' : (c.level === 2 ? 'var(--steel-400)' : 'var(--steel-300)')"
                :stroke-width="c.is_root ? 3 : 1.5"
                stroke-linecap="round"
              />
              <!-- ROOT CAUSE 末端圆点 -->
              <circle
                v-if="c.is_root"
                :cx="causeEnd(cat, c, idx).x"
                :cy="causeEnd(cat, c, idx).y"
                r="4"
                fill="var(--ansi-red-700)"
              />
              <!-- 内容文字（截断显示） -->
              <text
                :x="causeEnd(cat, c, idx).x"
                :y="causeEnd(cat, c, idx).y + (CATEGORY_ANGLES[cat].upper ? -10 : 16)"
                font-size="11"
                :fill="c.is_root ? 'var(--ansi-red-700)' : 'var(--ink-900, #111827)'"
                :font-weight="c.is_root ? 600 : 400"
                text-anchor="end"
                class="cause-label"
              >{{ c.content.length > 14 ? c.content.slice(0, 14) + '…' : c.content }}</text>
              <!-- ROOT CAUSE label -->
              <text
                v-if="c.is_root"
                :x="causeEnd(cat, c, idx).x + 8"
                :y="causeEnd(cat, c, idx).y + (CATEGORY_ANGLES[cat].upper ? -4 : 4)"
                font-size="9"
                font-weight="700"
                fill="var(--ansi-red-700)"
                text-anchor="start"
              >ROOT</text>
              <!-- 根因勾选 checkbox（hit-area） -->
              <rect
                :x="causeEnd(cat, c, idx).x - 14"
                :y="causeEnd(cat, c, idx).y - 7"
                width="12"
                height="12"
                fill="transparent"
                stroke="var(--hairline)"
                stroke-width="1"
                class="cause-hit"
                @click="(ev) => onToggleRoot(c.id, ev)"
              />
              <!-- 删除按钮 hit-area（小×号） -->
              <text
                :x="causeEnd(cat, c, idx).x + 4"
                :y="causeEnd(cat, c, idx).y + 12"
                font-size="10"
                fill="var(--ansi-red-500)"
                class="cause-delete"
                @click="(ev) => onDeleteCause(c.id, ev)"
              >×</text>
            </g>
          </g>
          <!-- 折叠态：只显示该骨根因计数 -->
          <g v-else class="folded-summary">
            <text
              :x="(SPINE_END_X + layout[cat].x) / 2"
              :y="layout[cat].y + (CATEGORY_ANGLES[cat].upper ? -16 : 24)"
              font-size="11"
              fill="var(--ansi-grey-500, #6B7280)"
              text-anchor="middle"
            >{{ causesByCategory[cat].length }} 项已折叠</text>
          </g>

          <!-- 大骨折叠 toggle -->
          <text
            :x="(SPINE_END_X + layout[cat].x) / 2 + (CATEGORY_ANGLES[cat].upper ? -30 : 30)"
            :y="(SPINE_Y + layout[cat].y) / 2 + (CATEGORY_ANGLES[cat].upper ? -2 : 14)"
            font-size="11"
            fill="var(--copper-500)"
            class="fold-toggle"
            @click="toggleFold(cat)"
          >{{ folded.has(cat) ? '▶' : '▼' }}</text>
        </g>
      </template>
    </svg>
  </div>
</template>

<style scoped>
.fishbone-wrap {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.fishbone-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 0;
}
.title {
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.fishbone-svg {
  width: 100%;
  height: auto;
  max-width: 100%;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fff;
}
.rib-label,
.cause-label {
  pointer-events: none;
  user-select: none;
}
.rib-hit {
  cursor: pointer;
}
.rib-hit:hover {
  stroke: var(--copper-700, #8b5a2b);
  opacity: 0.15;
}
.fold-toggle {
  cursor: pointer;
  font-weight: 600;
}
.cause-hit {
  cursor: pointer;
}
.cause-hit:hover {
  stroke: var(--copper-500);
}
.cause-delete {
  cursor: pointer;
  font-weight: 700;
}
.cause-delete:hover {
  fill: var(--ansi-red-700);
}
</style>
