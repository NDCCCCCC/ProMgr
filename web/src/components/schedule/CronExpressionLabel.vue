<script setup lang="ts">
// CronExpressionLabel —— cron 表达式 → 人类可读标签（Phase 6 06-01b Task 3）。
//
// 纯展示组件（无 store / api 依赖）：
//   - 把 "0 9 * * *" 渲染成 "每天 09:00"
//   - 把 "@every 1m" 渲染成 "每分钟"
//   - 未匹配的 spec 原样输出（admin 仍可看到原始表达式）
//
// 复用 _tokens.css 的 ANSI grey-700（次要信息色），不引新色族。
// 对齐 plan acceptance：CronExpressionLabel renders "0 9 * * *" as "每天 9:00"。
import { computed } from 'vue'

const props = defineProps<{
  spec: string
}>()

/**
 * 把 5-field cron（分 时 日 月 周）翻译成中文人类可读标签。
 *
 * 支持的 pattern（覆盖 3 个 built-in + 常见 admin 自定义）：
 *   - "@every Nm" / "@every Nh" → 每分钟 / 每小时
 *   - "M H * * *" → 每天 HH:MM（M 可省略前导 0，输出补 0 对齐）
 *   - "M H * * 1-5" → 工作日 HH:MM
 *   - "M H * * D" → 每周 D 的 HH:MM
 *   - 其它 → 原样返回（admin 仍可诊断）
 *
 * 不引 cron 库（避免新依赖；built-in 3 任务 + 少量 admin 自定义用字符串匹配足矣）。
 */
const label = computed<string>(() => {
  const raw = (props.spec || '').trim()
  if (!raw) return '—'

  // @every interval
  if (raw.startsWith('@every ')) {
    const v = raw.slice('@every '.length).trim()
    const m = v.match(/^(\d+)([mh])$/i)
    if (m) {
      const n = Number(m[1])
      const unit = m[2].toLowerCase()
      if (unit === 'm') return n === 1 ? '每分钟' : `每 ${n} 分钟`
      if (unit === 'h') return n === 1 ? '每小时' : `每 ${n} 小时`
    }
    return raw
  }

  // 5-field standard：M H DOM MON DOW
  const parts = raw.split(/\s+/)
  if (parts.length !== 5) return raw
  const [minute, hour, dom, mon, dow] = parts

  const pad = (s: string): string => s.padStart(2, '0')
  // 每天 HH:MM（built-in auto_report / overdue_reminder / attachment_gc 都是这种）
  const isEveryDay = dom === '*' && mon === '*' && dow === '*'
  if (isEveryDay && /^\d+$/.test(minute) && /^\d+$/.test(hour)) {
    return `每天 ${pad(hour)}:${pad(minute)}`
  }

  // 工作日（周一至周五）
  const isWeekday = dom === '*' && mon === '*' && (dow === '1-5' || dow === 'MON-FRI')
  if (isWeekday && /^\d+$/.test(minute) && /^\d+$/.test(hour)) {
    return `工作日 ${pad(hour)}:${pad(minute)}`
  }

  // 每周某天
  const weekMap: Record<string, string> = {
    '0': '日', '7': '日',
    '1': '一', '2': '二', '3': '三', '4': '四', '5': '五', '6': '六',
  }
  if (dom === '*' && mon === '*' && (weekMap[dow] !== undefined) && /^\d+$/.test(minute) && /^\d+$/.test(hour)) {
    return `每周${weekMap[dow]} ${pad(hour)}:${pad(minute)}`
  }

  // 未匹配：原样输出（admin 可诊断）
  return raw
})
</script>

<template>
  <span class="cron-label">{{ label }}</span>
</template>

<style scoped>
.cron-label {
  /* 次要信息色：对齐 _tokens.css ANSI grey-700（column header / body text ramp） */
  color: var(--ansi-grey-700, #374151);
  font-family: var(--font-sans, inherit);
  font-size: 13px;
  /* monospace 风格的数字对齐，避免 "09:00" 字符宽度跳动 */
  font-variant-numeric: tabular-nums;
}
</style>
