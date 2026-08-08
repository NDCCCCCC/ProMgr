<script setup lang="ts">
// MaterialDetailView —— 物料详情 4 Tab（04-03 Task 2a，UI-SPEC §5.3 + §8.3）。
// 基本信息 / 供应商 / 替代料 / 关系图谱。供应商/替代料/图谱懒加载（首次切 Tab 才 GET）。
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getMaterial, type Material } from '@/api/material'
import MaterialLifecycleChip from '@/components/material/MaterialLifecycleChip.vue'
import SupplierListPanel from '@/components/material/SupplierListPanel.vue'
import MaterialAltListPanel from '@/components/material/MaterialAltListPanel.vue'
import MaterialRelationshipGraph from '@/components/material/MaterialRelationshipGraph.vue'
import SupplierEditDialog from '@/views/material/SupplierEditDialog.vue'
import MaterialAltEditDialog from '@/views/material/MaterialAltEditDialog.vue'
import type { MaterialSupplier } from '@/api/material'

const route = useRoute()
const router = useRouter()

const materialId = computed(() => Number(route.params.id))
const fromGraph = computed(() => route.query.from === 'graph')
const activeTab = ref(fromGraph.value ? 'graph' : 'basic')

const material = ref<Material | null>(null)
const loading = ref(false)
const supplierCount = ref(0)
const altCount = ref(0)

// 懒加载标记
const loadedTabs = ref<Set<string>>(new Set(fromGraph.value ? ['graph'] : ['basic']))

async function loadMaterial() {
  loading.value = true
  try {
    const env = await getMaterial(materialId.value)
    material.value = env.data
  } finally {
    loading.value = false
  }
}

function onTabSwitch(tab: string) {
  if (!loadedTabs.value.has(tab)) {
    loadedTabs.value.add(tab)
  }
}

loadMaterial()

// 供应商编辑 dialog
const supplierDialogVisible = ref(false)
const editingSupplier = ref<MaterialSupplier | null>(null)
const supplierPanelRef = ref<InstanceType<typeof SupplierListPanel> | null>(null)
function onAddSupplier() {
  editingSupplier.value = null
  supplierDialogVisible.value = true
}

// 替代料 dialog
const altDialogVisible = ref(false)
const altPanelRef = ref<InstanceType<typeof MaterialAltListPanel> | null>(null)
function onAddAlt() {
  altDialogVisible.value = true
}

const canWrite = computed(() => {
  // v-perm 在模板用；这里供「编辑物料」按钮
  return true
})
</script>

<template>
  <div class="material-detail-view" v-loading="loading">
    <div class="detail-header">
      <div class="header-left">
        <el-button link @click="router.push('/materials')">← 返回列表</el-button>
        <span v-if="fromGraph" class="from-graph-hint">从图谱点击进入</span>
      </div>
      <el-button v-perm="'material:write'" type="primary" plain @click="router.push(`/materials/${materialId}/edit`)">
        编辑物料
      </el-button>
    </div>

    <el-descriptions v-if="material" :column="2" border title="基本信息" size="small">
      <el-descriptions-item label="编码">{{ material.code }}</el-descriptions-item>
      <el-descriptions-item label="名称">{{ material.name }}</el-descriptions-item>
      <el-descriptions-item label="类别">{{ material.category || '-' }}</el-descriptions-item>
      <el-descriptions-item label="制造商">{{ material.manufacturer || '-' }}</el-descriptions-item>
      <el-descriptions-item label="规格">{{ material.spec || '-' }}</el-descriptions-item>
      <el-descriptions-item label="单位">{{ material.unit || '-' }}</el-descriptions-item>
      <el-descriptions-item label="生命周期">
        <MaterialLifecycleChip :lifecycle="material.lifecycle" />
      </el-descriptions-item>
      <el-descriptions-item label="RoHS">
        <el-tag size="small" :type="material.rohs_compliant ? 'success' : 'danger'">
          {{ material.rohs_compliant ? '合规' : '不合规' }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="LTB 截止">
        {{ material.ltb_deadline ? material.ltb_deadline.slice(0, 10) : '-' }}
      </el-descriptions-item>
      <el-descriptions-item label="EOL 日期">
        {{ material.eol_date ? material.eol_date.slice(0, 10) : '-' }}
      </el-descriptions-item>
      <el-descriptions-item label="备注" :span="2">{{ material.remark || '-' }}</el-descriptions-item>
    </el-descriptions>

    <el-tabs v-model="activeTab" @tab-change="(name: string) => onTabSwitch(name)" class="detail-tabs">
      <el-tab-pane label="基本信息" name="basic">
        <el-descriptions v-if="material" :column="2" border size="small">
          <el-descriptions-item label="创建时间">{{ material.created_at }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ material.updated_at }}</el-descriptions-item>
        </el-descriptions>
      </el-tab-pane>

      <el-tab-pane :label="`供应商(${supplierCount})`" name="suppliers">
        <SupplierListPanel
          v-if="loadedTabs.has('suppliers')"
          ref="supplierPanelRef"
          :material-id="materialId"
          @add-supplier="onAddSupplier"
          @vue:mounted="() => { /* count 由 panel 内部 load 后更新 */ }"
        />
      </el-tab-pane>

      <el-tab-pane :label="`替代料(${altCount})`" name="alts">
        <MaterialAltListPanel
          v-if="loadedTabs.has('alts')"
          ref="altPanelRef"
          :material-id="materialId"
          @add-alt="onAddAlt"
        />
      </el-tab-pane>

      <el-tab-pane label="关系图谱" name="graph">
        <MaterialRelationshipGraph v-if="loadedTabs.has('graph')" :material-id="materialId" :depth="2" />
      </el-tab-pane>
    </el-tabs>

    <SupplierEditDialog
      :visible="supplierDialogVisible"
      :material-id="materialId"
      :supplier="editingSupplier"
      @update:visible="supplierDialogVisible = $event"
      @saved="supplierPanelRef?.load()"
    />
    <MaterialAltEditDialog
      :visible="altDialogVisible"
      :source-material-id="materialId"
      :source-material-code="material?.code"
      @update:visible="altDialogVisible = $event"
      @added="altPanelRef?.load()"
    />
  </div>
</template>

<style scoped>
.material-detail-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}
.from-graph-hint {
  font-size: 12px;
  color: var(--copper-700);
  font-weight: 600;
}
.detail-tabs {
  margin-top: 8px;
}
</style>
