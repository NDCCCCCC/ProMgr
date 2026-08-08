<script setup lang="ts">
// AttachmentChip —— 单附件 chip（04-03 Task 2b，UI-SPEC §5.5 + §0.3 + §7.8）。
// 文件名 + 大小 + 进度条 + 生命周期 chip（temp/confirmed/expired）+ 删除按钮。
import { computed } from 'vue'
import type { UploadItem } from '@/stores/attachment'

const props = defineProps<{
  item: UploadItem
}>()
const emit = defineEmits<{ remove: []; preview: [] }>()

const sizeText = computed(() => {
  const b = props.item.file.size
  if (b < 1024) return `${b} B`
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${(b / 1024 / 1024).toFixed(1)} MB`
})

const stateMeta = computed(() => {
  if (props.item.status === 'failed') return { text: '上传失败', color: 'var(--ansi-red-700)', icon: '✗' }
  switch (props.item.state) {
    case 'temp':
      return { text: '临时（提交后转确认）', color: 'var(--ansi-amber-600)', icon: '⏳' }
    case 'confirmed':
      return { text: '已确认', color: 'var(--ansi-green-700)', icon: '✓' }
    case 'expired':
      return { text: '已过期', color: 'var(--ansi-red-700)', icon: '✗' }
    default:
      return { text: props.item.state, color: 'var(--ansi-grey-700)', icon: '' }
  }
})
</script>

<template>
  <div class="att-chip" :class="{ 'is-confirmed': item.state === 'confirmed' }">
    <div class="chip-main" @click="item.state === 'confirmed' ? emit('preview') : undefined">
      <div class="chip-name" :title="item.file.name">{{ item.file.name }}</div>
      <div class="chip-meta">
        <span class="chip-size">{{ sizeText }}</span>
        <span class="chip-state" :style="{ color: stateMeta.color }">
          {{ stateMeta.icon }} {{ stateMeta.text }}
        </span>
      </div>
      <el-progress
        v-if="item.status === 'uploading'"
        :percentage="item.percent"
        :stroke-width="4"
        :show-text="false"
      />
      <div v-if="item.errorMessage" class="chip-err">{{ item.errorMessage }}</div>
    </div>
    <el-button class="chip-remove" size="small" link @click="emit('remove')">×</el-button>
  </div>
</template>

<style scoped>
.att-chip {
  display: flex;
  align-items: flex-start;
  gap: 4px;
  padding: 6px 8px;
  border: 1px solid var(--hairline);
  border-radius: var(--border-radius);
  background: #fff;
}
.att-chip.is-confirmed {
  border-color: var(--ansi-green-700);
}
.chip-main {
  flex: 1;
  cursor: default;
}
.att-chip.is-confirmed .chip-main {
  cursor: pointer;
}
.chip-name {
  font-family: var(--font-mono);
  font-weight: 600;
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--ansi-grey-900);
}
.chip-meta {
  display: flex;
  gap: 8px;
  font-size: 11px;
  color: var(--ansi-grey-500);
  margin-top: 2px;
}
.chip-state {
  font-weight: 600;
}
.chip-err {
  font-size: 11px;
  color: var(--ansi-red-700);
  margin-top: 2px;
}
</style>
