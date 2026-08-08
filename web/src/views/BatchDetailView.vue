<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getBatchDetail, type BatchDetailData } from '@/api/batch'

const route = useRoute()
const router = useRouter()
const data = ref<BatchDetailData | null>(null)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const id = Number(route.params.id)
    const env = await getBatchDetail(id)
    data.value = env.data
  } finally {
    loading.value = false
  }
}

function stageColor(s: string) {
  return s === 'EVT' ? 'primary' : s === 'DVT' ? 'success' : s === 'PVT' ? 'warning' : 'info'
}

onMounted(load)
</script>

<template>
  <div v-loading="loading">
    <div class="header-row">
      <h2>批次详情</h2>
      <el-button @click="router.push('/batches')">返回列表</el-button>
    </div>

    <template v-if="data">
      <el-card class="summary-card">
        <template #header>
          <div class="card-header">
            <span class="code">{{ data.batch.code }}</span>
            <span class="name">{{ data.batch.name }}</span>
            <el-tag :type="stageColor(data.batch.stage)" style="margin-left: 8px">{{ data.batch.stage }}</el-tag>
            <el-tag style="margin-left: 8px">{{ data.batch.status }}</el-tag>
          </div>
        </template>
        <el-descriptions :column="2" border>
          <el-descriptions-item label="产品">{{ data.batch.product_code || data.batch.product_id }}</el-descriptions-item>
          <el-descriptions-item label="计划起">{{ data.batch.planned_start ? new Date(data.batch.planned_start).toLocaleDateString() : '—' }}</el-descriptions-item>
          <el-descriptions-item label="计划止">{{ data.batch.planned_end ? new Date(data.batch.planned_end).toLocaleDateString() : '—' }}</el-descriptions-item>
          <el-descriptions-item label="计划数量">{{ data.batch.plan_qty }}</el-descriptions-item>
          <el-descriptions-item label="负责人">{{ data.batch.owner_id || '—' }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ new Date(data.batch.created_at).toLocaleString() }}</el-descriptions-item>
        </el-descriptions>
      </el-card>

      <div class="counts-row">
        <el-card class="count-card">
          <div class="count-num">{{ data.counts.tasks }}</div>
          <div class="count-label">工单</div>
          <div class="count-hint">D-20 seed 后演示批次显示 8；空批次显示 0</div>
        </el-card>
        <el-card class="count-card">
          <div class="count-num">{{ data.counts.records }}</div>
          <div class="count-label">检验记录</div>
          <div class="count-hint">Phase 3 上报检验数据后填充</div>
        </el-card>
        <el-card class="count-card">
          <div class="count-num">{{ data.counts.ncrs }}</div>
          <div class="count-label">异常单</div>
          <div class="count-hint">Phase 5 判 NG 一键生成</div>
        </el-card>
      </div>
    </template>
  </div>
</template>

<style scoped>
.header-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.summary-card {
  margin-bottom: 16px;
}
.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
}
.code {
  font-weight: 700;
  font-size: 16px;
}
.counts-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}
.count-card {
  text-align: center;
}
.count-num {
  font-size: 48px;
  font-weight: 700;
  color: #409eff;
  line-height: 1.2;
}
.count-label {
  font-size: 14px;
  color: #606266;
  margin-top: 4px;
}
.count-hint {
  font-size: 12px;
  color: #909399;
  margin-top: 8px;
}
</style>