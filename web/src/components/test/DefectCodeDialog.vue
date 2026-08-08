<!--
  DefectCodeDialog —— NG 行强制选 D-15。

  阻塞式弹窗（D-15 + UI-SPEC §5.7）：
    - :close-on-click-modal="false" / :close-on-press-escape="false"
    - 用户必须显式「放弃选择」或「确认不良分类」才能关闭
    - 父类 dropdown → 子类 dropdown（联动）

  关联后端：
    - GET /dict/defect-categories（Phase 5 05-01 Fix 3.3 已补，PermNcrRead）
    - 行 submit 时仅 set row.defect_code + defect_note；不创建 NCR
-->
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { listDefectCategories, type DictDefectCategory } from '@/api/dict'

const props = defineProps<{
  modelValue: boolean
  paramName?: string
  sampleNo?: string
  initialDefectCode?: string
  initialDefectNote?: string
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'submit', payload: { defect_code: string; defect_note: string }): void
  (e: 'cancel'): void
}>()

const categories = ref<DictDefectCategory[]>([])
const parentCode = ref<string>('')
const childCode = ref<string>('')
const note = ref<string>('')

const loading = ref(false)

const parents = computed(() =>
  categories.value.filter((c) => !c.parent_code || c.parent_code === '')
)
const children = computed(() =>
  categories.value.filter((c) => c.parent_code === parentCode.value)
)

async function loadCategories() {
  loading.value = true
  try {
    const env = await listDefectCategories()
    categories.value = env.data.items ?? []
  } catch (e) {
    // D-15：失败可退化（行仍可提交；defect_code 留空）
    categories.value = []
  } finally {
    loading.value = false
  }
}

function reset() {
  parentCode.value = ''
  childCode.value = ''
  note.value = ''
}

function open() {
  reset()
  if (props.initialDefectCode) {
    // 反向解析已有 defect_code → parent + child
    const found = categories.value.find((c) => c.code === props.initialDefectCode)
    if (found) {
      parentCode.value = found.parent_code || ''
      childCode.value = found.code
    }
  }
  note.value = props.initialDefectNote || ''
}

watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      // 第一次打开需要先 load
      if (categories.value.length === 0) {
        loadCategories().then(() => {
          // 重新应用 initial（load 完成后）
          if (props.initialDefectCode) {
            const found = categories.value.find((c) => c.code === props.initialDefectCode)
            if (found) {
              parentCode.value = found.parent_code || ''
              childCode.value = found.code
            }
          }
        })
      } else {
        // 已加载过，直接应用 initial
        if (props.initialDefectCode) {
          const found = categories.value.find((c) => c.code === props.initialDefectCode)
          if (found) {
            parentCode.value = found.parent_code || ''
            childCode.value = found.code
          }
        }
      }
    }
  }
)

watch(parentCode, () => {
  // 切换父类清空子类
  childCode.value = ''
})

function close() {
  emit('update:modelValue', false)
}

function onCancel() {
  emit('cancel')
  close()
}

function onSubmit() {
  if (!parentCode.value) {
    ElMessage.warning('请选择不良分类')
    return
  }
  const code = childCode.value || parentCode.value
  emit('submit', { defect_code: code, defect_note: note.value })
  close()
}

onMounted(() => {
  // 不自动加载；仅在首次打开时（watch 处理）
})
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    title="选择不良分类"
    width="480px"
    :close-on-click-modal="false"
    :close-on-press-escape="false"
    class="pro-dialog"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="open"
  >
    <div class="param-hint">
      <span v-if="paramName">{{ paramName }}</span>
      <span v-if="sampleNo"> · 样品 {{ sampleNo }}</span>
    </div>
    <el-form label-width="80px">
      <el-form-item label="父类">
        <el-select v-model="parentCode" placeholder="选择不良大类" :loading="loading">
          <el-option v-for="p in parents" :key="p.code" :value="p.code" :label="p.name" />
        </el-select>
      </el-form-item>
      <el-form-item label="子类">
        <el-select v-model="childCode" :disabled="!parentCode" placeholder="选择不良细类">
          <el-option v-for="c in children" :key="c.code" :value="c.code" :label="c.name" />
        </el-select>
      </el-form-item>
      <el-form-item label="备注">
        <el-input v-model="note" type="textarea" :rows="2" placeholder="可选：备注 / 现场观察" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="onCancel">放弃选择</el-button>
      <el-button type="primary" @click="onSubmit">确认不良分类</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.param-hint {
  font-size: 12px;
  color: var(--ansi-grey-700);
  margin-bottom: 8px;
}
</style>