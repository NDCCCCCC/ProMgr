// Fishbone layout pure functions（Phase 5 05-02 Task 1，[Fix 2.1]）。
//
// 设计目标（CONTEXT §D-12 + RESEARCH §Architecture §鱼骨图 SVG 拓扑）：
//   - 主脊水平（左→右），结果标签在右端；六骨与主脊成 60° 角
//   - 三骨上下错开（upper: man / method / measurement；lower: machine / material / environment）
//   - 坐标公式：(spineStart + L*cos(angle), spineY ± L*sin(angle)) 解析端点
//   - L = spineEnd - spineStart = 600（默认）
//
// 该模块是**纯函数模块**，零 Vue 依赖，可被 Node 内置 --test runner 直接加载：
//   cd web && npm run test:fishbone
//
// 被 FishboneDiagram.vue 与单测共同引用。**禁止**在这里 import Vue / Pinia / axios。

export type NcrCauseCategory =
  | 'man'
  | 'machine'
  | 'material'
  | 'method'
  | 'measurement'
  | 'environment'

/**
 * CATEGORY_ANGLES —— 6 类别与主脊交角（CONTEXT §D-12 + D-35）。
 *
 * 几何约定：angle 为与「主脊正方向」的夹角；upper=true 端点 y < spineY（上骨），
 * upper=false 端点 y > spineY（下骨）。upper 类（man/method/measurement）三骨
 * 60° 错开（30/90/150）；lower 类（machine/material/environment）三骨 60° 错开
 * （210/270/330），且 y 轴向下取正。
 *
 * 上 / 下骨角度分布：30/90/150（upper）/ 210/270/330（lower），覆盖 360° 全方向。
 */
export const CATEGORY_ANGLES: Record<
  NcrCauseCategory,
  { angle: number; upper: boolean }
> = {
  man: { angle: 30, upper: true },
  method: { angle: 90, upper: true },
  measurement: { angle: 150, upper: true },
  machine: { angle: 210, upper: false },
  material: { angle: 270, upper: false },
  environment: { angle: 330, upper: false },
}

/** CATEGORY_LABELS —— 6 中文标签（D-12 鱼骨图 5M1E 显示名）。 */
export const CATEGORY_LABELS: Record<NcrCauseCategory, string> = {
  man: '人',
  machine: '机',
  material: '料',
  method: '法',
  measurement: '测',
  environment: '环',
}

/** FishboneLayout —— 6 大骨端点坐标（含 upper 标志位）。 */
export interface FishboneLayout {
  man: FishboneEndpoint
  machine: FishboneEndpoint
  material: FishboneEndpoint
  method: FishboneEndpoint
  measurement: FishboneEndpoint
  environment: FishboneEndpoint
}

/** 单个端点坐标：相对 spineStart 的 L*cos(angle) / L*sin(angle) 解析结果。 */
export interface FishboneEndpoint {
  x: number
  y: number
  upper: boolean
}

/**
 * computeLayout —— 解析鱼骨图 6 端点坐标。
 *
 * 默认几何参数（CONTEXT §D-12 + §D-36）：spineStart=200, spineEnd=800（主脊长 600）,
 * spineY=300（主脊垂直中线）, ribLength=260（骨长）。
 *
 * @param spineStart 主脊起点 x 坐标（默认 200）
 * @param spineEnd 主脊终点 x 坐标（默认 800）
 * @param spineY 主脊 y 坐标（默认 300，viewBox 中线）
 * @param ribLength 骨长（默认 260）
 * @returns 6 端点对象，key 为 NcrCauseCategory
 */
export function computeLayout(
  spineStart = 200,
  spineEnd = 800,
  spineY = 300,
  ribLength = 260
): FishboneLayout {
  const result = {} as FishboneLayout
  // 遍历 CATEGORY_ANGLES 的 6 个 key；顺序无关（结果按 key 取值）
  const keys = Object.keys(CATEGORY_ANGLES) as NcrCauseCategory[]
  for (const cat of keys) {
    const { angle, upper } = CATEGORY_ANGLES[cat]
    const rad = (angle * Math.PI) / 180
    const x = spineEnd + ribLength * Math.cos(rad)
    // upper 类：端点 y < spineY（向上）；lower 类：端点 y > spineY（向下）。
    // cos/sin 标准数学公式：y' = spineY - ribLength*sin(angle) for upper (sin>0),
    // y' = spineY + ribLength*sin(angle) for lower（sin<0, 所以 - sin>0, 端点 y 变大）
    // 简化为 y = spineY - ribLength*sin(angle)（sin 30°=0.5 → 上骨 y 变小，sin 210°=-0.5 → 下骨 y 变大）
    const y = spineY - ribLength * Math.sin(rad)
    result[cat] = { x, y, upper }
  }
  return result
}

/**
 * exportPng —— 把 SVG 节点序列化为 PNG Blob（CONTEXT §D-37，可选导出）。
 *
 * 实现要点（PITFALLS §Pitfall #6）：
 *   - XMLSerializer 直接序列化 SVG DOM（不用 innerHTML 字符串拼接，规避 XSS 与解析差异）
 *   - SVG → data URL → Image → canvas → toBlob → 下载
 *   - ROOT CAUSE label 一律走 SVG 原生 <text>（不引 <foreignObject>），保证 canvas
 *     渲染时不丢字符
 *
 * 该函数依赖浏览器全局（XMLSerializer / Image / Blob / canvas）；在 Node 测试环境
 * 不被调用，**仅供浏览器侧 FishboneDiagram.vue 调用**。
 */
export async function exportPng(
  svgEl: SVGElement,
  filename = 'fishbone.png',
  scale = 2
): Promise<void> {
  if (typeof window === 'undefined' || typeof document === 'undefined') {
    throw new Error('exportPng requires browser environment (XMLSerializer / Image / Blob)')
  }
  const serializer = new XMLSerializer()
  const svgString = serializer.serializeToString(svgEl)
  // 加 XML namespace（XMLSerializer 对 innerHTML 提取的 SVG 可能丢 xmlns）
  const svgWithNs = svgString.includes('xmlns=')
    ? svgString
    : svgString.replace('<svg', '<svg xmlns="http://www.w3.org/2000/svg"')
  const svgBlob = new Blob([svgWithNs], { type: 'image/svg+xml;charset=utf-8' })
  const url = URL.createObjectURL(svgBlob)

  try {
    const img = new Image()
    await new Promise<void>((resolve, reject) => {
      img.onload = () => resolve()
      img.onerror = (e) => reject(new Error('SVG load failed: ' + String(e)))
      img.src = url
    })
    const w = (svgEl.getAttribute('viewBox')?.split(' ')[2] ? Number(svgEl.getAttribute('viewBox')?.split(' ')[2]) : svgEl.clientWidth || 1000) * scale
    const h = (svgEl.getAttribute('viewBox')?.split(' ')[3] ? Number(svgEl.getAttribute('viewBox')?.split(' ')[3]) : svgEl.clientHeight || 600) * scale
    const canvas = document.createElement('canvas')
    canvas.width = w
    canvas.height = h
    const ctx = canvas.getContext('2d')
    if (!ctx) throw new Error('canvas 2d context unavailable')
    ctx.fillStyle = '#ffffff' // 背景白底（导出 PDF / 报告时不透到 parchment 底）
    ctx.fillRect(0, 0, w, h)
    ctx.drawImage(img, 0, 0, w, h)
    const blob = await new Promise<Blob | null>((resolve) => {
      canvas.toBlob((b) => resolve(b), 'image/png')
    })
    if (!blob) throw new Error('canvas.toBlob returned null')
    const dlUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = dlUrl
    a.download = filename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(dlUrl)
  } finally {
    URL.revokeObjectURL(url)
  }
}
