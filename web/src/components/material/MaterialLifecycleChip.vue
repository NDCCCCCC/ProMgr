<script setup lang="ts">
// MaterialLifecycleChip —— 生命周期状态 chip（04-03 Task 2a，UI-SPEC §0.3 + §7.2）。
// 按 lifecycle 切 ANSI 安全色 + Element Plus 图标。
import { computed } from 'vue'
import type { Lifecycle } from '@/api/material'

const props = defineProps<{ lifecycle: Lifecycle }>()

const meta = computed(() => {
  switch (props.lifecycle) {
    case 'mass_production':
      return { text: '量产', color: 'var(--ansi-green-700)', bg: 'var(--ansi-green-300)', icon: 'CircleCheckFilled' }
    case 'nrnd':
      return { text: 'NRND', color: 'var(--ansi-blue-700)', bg: 'var(--ansi-blue-300)', icon: 'InfoFilled' }
    case 'ltb':
      return { text: 'LTB', color: 'var(--ansi-amber-600)', bg: 'var(--ansi-amber-300)', icon: 'WarningFilled' }
    case 'eol':
      return { text: 'EOL', color: 'var(--ansi-red-700)', bg: 'var(--ansi-red-300)', icon: 'CircleCloseFilled' }
    default:
      return { text: props.lifecycle, color: 'var(--ansi-grey-700)', bg: 'var(--ansi-grey-100)', icon: 'InfoFilled' }
  }
})
</script>

<template>
  <el-tag
    size="small"
    :style="{
      color: meta.color,
      backgroundColor: meta.bg,
      borderColor: meta.color,
      borderWidth: '1px',
      borderStyle: 'solid',
    }"
  >
    {{ meta.text }}
  </el-tag>
</template>
