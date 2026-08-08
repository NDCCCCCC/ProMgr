<script setup lang="ts">
// MaterialAltTypeChip —— 替代料类型 chip（04-03 Task 2a，UI-SPEC §7.6）。
import { computed } from 'vue'
import type { AltType } from '@/api/material'

const props = defineProps<{ altType: AltType }>()

const meta = computed(() => {
  switch (props.altType) {
    case 'full':
      return { text: '完全替代', type: 'success' as const }
    case 'condition':
      return { text: '条件替代', type: 'warning' as const }
    case 'one_way':
      return { text: '单向替代', type: 'info' as const }
    default:
      return { text: props.altType, type: 'info' as const }
  }
})
</script>

<template>
  <el-tag size="small" :type="meta.type">{{ meta.text }}</el-tag>
</template>
