<script setup lang="ts">
// DslInput —— DSL 表达式输入框（04-03 Task 2a，UI-SPEC §5.1 + §7.1 + §8.1）。
// 双向绑定 expr + error prop（行号错误 + top-3 字段建议）；@Enter / @submit 触发 fetchList。
import { computed } from 'vue'
import { suggestFields } from '@/composables/useDslFieldMeta'

const props = withDefaults(
  defineProps<{
    modelValue: string
    error?: string | null
  }>(),
  { error: null }
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  submit: []
}>()

// 从错误文案里抽取「未知字段「xxx」」片段做 top-3 建议（后端 *dsl.CompileError 文案形如：
// 「DSL 语法错误（第 1 行第 5 列）：未知字段「未知」。最近合法字段：...」）。
const suggestion = computed(() => {
  const msg = props.error || ''
  const m = msg.match(/未知字段[「「]([^」」]+)[」」]/)
  if (!m) return null
  const wrong = m[1]
  const top3 = suggestFields(wrong, 3)
  return { wrong, top3 }
})
</script>

<template>
  <div class="dsl-input" :class="{ 'has-error': !!error }">
    <el-input
      :model-value="modelValue"
      :placeholder="`例：封装=0603 and 阻值<10 and 生命周期!=EOL`"
      clearable
      @update:model-value="emit('update:modelValue', $event)"
      @keyup.enter="emit('submit')"
    >
      <template #prepend>
        <span class="dsl-label">筛选</span>
      </template>
    </el-input>
    <div v-if="error" class="dsl-error">
      <span class="dsl-error-msg">{{ error }}</span>
      <span v-if="suggestion" class="dsl-suggest">
        您是不是要找：{{ suggestion.top3.join(' / ') }}
      </span>
    </div>
    <div v-else class="dsl-hint">
      支持 =、!=、&lt;、&gt;、and、or、括号。回车应用筛选。
    </div>
  </div>
</template>

<style scoped>
.dsl-input {
  width: 100%;
}
.dsl-label {
  font-family: var(--font-mono);
  color: var(--copper-700);
  font-weight: 600;
}
.dsl-error {
  margin-top: 4px;
  padding: 4px 8px;
  border-left: 2px solid var(--ansi-red-700);
  background: var(--ansi-red-300);
  font-size: 12px;
  color: var(--ansi-red-700);
}
.dsl-suggest {
  display: block;
  margin-top: 2px;
  color: var(--copper-700);
  font-weight: 600;
}
.dsl-hint {
  margin-top: 4px;
  font-size: 12px;
  color: var(--ansi-grey-500);
}
.has-error :deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px var(--ansi-red-700) inset;
}
</style>
