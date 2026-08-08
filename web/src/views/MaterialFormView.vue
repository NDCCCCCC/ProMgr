<script setup lang="ts">
// MaterialFormView —— 物料新增/编辑（04-03 Task 2b，UI-SPEC §5.2 + §7.4 + §8.5）。
//
// submit 链（PITFALLS §5 同事务语义前端版）：
//   (1) POST /materials（create）或 PUT /materials/:id（edit）
//   (2) 成功后调 attachment store.confirmBatch('material', id)（绑定 temp 附件）
//   (3) 失败回滚：若 step 2 失败且为 create → DELETE /materials/:id 撤销主单 + toast
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  createMaterial,
  updateMaterial,
  getMaterial,
  deleteMaterial,
  type Lifecycle,
} from '@/api/material'
import { useAttachmentStore } from '@/stores/attachment'
import AttachmentUploader from '@/components/attachment/AttachmentUploader.vue'
import { classifyRollback } from './MaterialFormView.rollback'

const route = useRoute()
const router = useRouter()
const attachmentStore = useAttachmentStore()

const isEdit = ref(false)
const materialId = ref<number | null>(null)
const submitting = ref(false)

const form = ref({
  code: '',
  name: '',
  category: '',
  spec: '',
  unit: '',
  manufacturer: '',
  lifecycle: 'mass_production' as Lifecycle,
  rohs_compliant: true,
  remark: '',
})

async function loadIfEdit() {
  const id = route.params.id as string | undefined
  if (!id || id === 'new') {
    isEdit.value = false
    return
  }
  isEdit.value = true
  materialId.value = Number(id)
  const env = await getMaterial(materialId.value)
  const m = env.data
  form.value = {
    code: m.code,
    name: m.name,
    category: m.category || '',
    spec: m.spec || '',
    unit: m.unit || '',
    manufacturer: m.manufacturer || '',
    lifecycle: m.lifecycle,
    rohs_compliant: m.rohs_compliant,
    remark: m.remark || '',
  }
}

async function onSubmit() {
  if (!form.value.code || !form.value.name) {
    ElMessage.warning('编码与名称必填')
    return
  }
  submitting.value = true
  try {
    // step 1: 建主单 / 更新
    let resultId = materialId.value
    const wasCreate = !isEdit.value
    if (isEdit.value && resultId !== null) {
      await updateMaterial(resultId, {
        name: form.value.name,
        category: form.value.category,
        spec: form.value.spec,
        unit: form.value.unit,
        manufacturer: form.value.manufacturer,
        lifecycle: form.value.lifecycle,
        rohs_compliant: form.value.rohs_compliant,
        remark: form.value.remark,
      })
    } else {
      const env = await createMaterial({
        code: form.value.code,
        name: form.value.name,
        category: form.value.category,
        spec: form.value.spec,
        unit: form.value.unit,
        manufacturer: form.value.manufacturer,
        lifecycle: form.value.lifecycle,
        rohs_compliant: form.value.rohs_compliant,
        remark: form.value.remark,
      })
      resultId = env.data.id
    }

    // step 2: confirm 附件（如有待确认）—— temp→confirmed 绑定到本物料
    let confirmError: unknown = null
    let deleteError: unknown = null
    if (resultId !== null && attachmentStore.done.length > 0) {
      try {
        await attachmentStore.confirmBatch('material', resultId)
      } catch (err) {
        // step 3: 失败回滚 —— create 模式撤销主单（PITFALLS §5）
        confirmError = err
        if (wasCreate && resultId !== null) {
          try {
            await deleteMaterial(resultId)
          } catch (delErr) {
            // WR-02 修复：原本 .catch(() => {}) 静默吞错，导致 UI 文案说「已撤销」但
            // 主单其实仍在 DB（FK / 约束等）。现在把错误透传给 classifyRollback，
            // 由它决定 message + 是否跳转。
            deleteError = delErr
          }
        }
      }
    }

    // WR-02：把「成功 / 回滚成功 / 回滚失败 / edit 仅警告」四种结局统一由
    // classifyRollback 决策。回滚失败时 shouldNavigate=false，留在页面便于用户
    // 重试 / 联系管理员；其余路径走 router.push。
    const decision = classifyRollback({
      isCreate: wasCreate,
      materialId: resultId ?? 0,
      confirmError,
      deleteError,
    })
    if (decision.isError) {
      ElMessage.error(decision.message)
    } else if (decision.outcome === 'no-rollback') {
      ElMessage.warning(decision.message)
    } else {
      ElMessage.success(decision.message)
    }
    if (decision.shouldNavigate && resultId !== null) {
      router.push(`/materials/${resultId}`)
    }
    return
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  attachmentStore.reset()
  await loadIfEdit()
})

const lifecycleOptions = [
  { value: 'mass_production', label: '量产' },
  { value: 'nrnd', label: 'NRND' },
  { value: 'ltb', label: 'LTB' },
  { value: 'eol', label: 'EOL' },
]
</script>

<template>
  <div class="material-form-view">
    <h2>{{ isEdit ? '编辑物料' : '新增物料' }}</h2>
    <el-collapse :model-value="['basic', 'spec', 'purchase', 'avl', 'attachment']">
      <el-collapse-item title="基本信息" name="basic">
        <el-form label-width="120px" style="max-width: 640px">
          <el-form-item label="编码" required>
            <el-input v-model="form.code" :disabled="isEdit" placeholder="如 MAT-RES-0603-10K" />
          </el-form-item>
          <el-form-item label="名称" required>
            <el-input v-model="form.name" placeholder="物料名称" />
          </el-form-item>
          <el-form-item label="类别">
            <el-input v-model="form.category" placeholder="如 电阻/电容/IC" />
          </el-form-item>
        </el-form>
      </el-collapse-item>

      <el-collapse-item title="规格参数" name="spec">
        <el-form label-width="120px" style="max-width: 640px">
          <el-form-item label="规格">
            <el-input v-model="form.spec" type="textarea" :rows="2" placeholder="规格描述" />
          </el-form-item>
          <el-form-item label="单位">
            <el-input v-model="form.unit" placeholder="如 个/颗/米" />
          </el-form-item>
        </el-form>
      </el-collapse-item>

      <el-collapse-item title="采购信息" name="purchase">
        <el-form label-width="120px" style="max-width: 640px">
          <el-form-item label="制造商">
            <el-input v-model="form.manufacturer" placeholder="如 YAGEO" />
          </el-form-item>
          <el-form-item label="备注">
            <el-input v-model="form.remark" type="textarea" :rows="2" />
          </el-form-item>
        </el-form>
      </el-collapse-item>

      <el-collapse-item title="AVL 与生命周期" name="avl">
        <el-form label-width="120px" style="max-width: 640px">
          <el-form-item label="生命周期">
            <el-select v-model="form.lifecycle" placeholder="选择生命周期">
              <el-option v-for="o in lifecycleOptions" :key="o.value" :value="o.value" :label="o.label" />
            </el-select>
          </el-form-item>
          <el-form-item label="RoHS 合规">
            <el-switch v-model="form.rohs_compliant" />
          </el-form-item>
        </el-form>
      </el-collapse-item>

      <el-collapse-item title="关联附件" name="attachment">
        <p class="att-hint">上传后附件为「临时」态；保存物料时自动绑定为本物料的「已确认」附件。</p>
        <AttachmentUploader biz-type="material" />
      </el-collapse-item>
    </el-collapse>

    <div class="form-footer">
      <el-button @click="router.push('/materials')">放弃编辑</el-button>
      <el-button type="primary" :loading="submitting" @click="onSubmit">保存物料</el-button>
    </div>
  </div>
</template>

<style scoped>
.material-form-view {
  max-width: 900px;
}
.att-hint {
  font-size: 12px;
  color: var(--ansi-grey-500);
  margin-bottom: 8px;
}
.form-footer {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
