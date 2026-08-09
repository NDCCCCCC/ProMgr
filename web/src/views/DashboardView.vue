<script setup lang="ts">
// 总览仪表盘 —— 4 张统计 KPI 卡片（产品数 / 试制批次数 / 待测工单数 / 异常单数）。
// 数据来自既有 list 端点的 total；待测工单 = 聚合所有批次看板「非终态列」里的工单数。
import { ref, reactive, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { listProducts } from '@/api/product'
import { listBatches } from '@/api/batch'
import { listNcrs } from '@/api/ncr'
import { getBoard } from '@/api/board'
import { Goods, Box, List, WarningFilled } from '@element-plus/icons-vue'

const auth = useAuthStore()
const loading = ref(true)
const errorMsg = ref('')
const stats = reactive({ products: 0, batches: 0, pendingTasks: 0, ncrs: 0 })

onMounted(async () => {
  try {
    const [products, batches, ncrs] = await Promise.all([
      listProducts({ page: 1, page_size: 1 }),
      listBatches({ page: 1, page_size: 200 }),
      listNcrs({ page: 1, page_size: 1 }),
    ])
    stats.products = products.data.total
    stats.batches = batches.data.total
    stats.ncrs = ncrs.data.total

    // 待测工单数：并行拉每个批次的看板，数「非终态列」里的工单。
    // 单板失败不拖垮整盘（.catch → null 后过滤）。
    const boards = await Promise.all(
      (batches.data.items ?? []).map((b) =>
        getBoard(b.id).catch(() => null),
      ),
    )
    stats.pendingTasks = boards
      .filter((r): r is Awaited<ReturnType<typeof getBoard>> => r !== null)
      .flatMap((r) => r.data.columns ?? [])
      .filter((c) => !c.is_terminal)
      .reduce((sum, c) => sum + (c.tasks?.length ?? 0), 0)
  } catch (e: unknown) {
    errorMsg.value = e instanceof Error ? e.message : '加载统计数据失败'
  } finally {
    loading.value = false
  }
})

const cards = [
  { key: 'products', label: '产品型号', icon: Goods, accent: 'var(--ansi-blue-700)' },
  { key: 'batches', label: '试制批次', icon: Box, accent: 'var(--copper-500)' },
  { key: 'pendingTasks', label: '待测工单', icon: List, accent: 'var(--ansi-amber-600)' },
  { key: 'ncrs', label: '异常单 (NCR)', icon: WarningFilled, accent: 'var(--ansi-red-700)' },
] as const
</script>

<template>
  <div class="dashboard">
    <h2>总览</h2>
    <p class="welcome">
      欢迎，<b>{{ auth.me?.display_name }}</b>（{{ auth.role }}）—— 制造业试制测试管理平台
    </p>

    <el-alert
      v-if="errorMsg"
      :title="`统计加载失败：${errorMsg}`"
      type="error"
      :closable="false"
      show-icon
      style="margin-bottom: 16px"
    />

    <div v-loading="loading" class="kpi-grid">
      <div v-for="c in cards" :key="c.key" class="kpi-card" :style="{ '--accent': c.accent }">
        <div class="kpi-icon">
          <el-icon :size="28"><component :is="c.icon" /></el-icon>
        </div>
        <div class="kpi-body">
          <div class="kpi-num">{{ stats[c.key] }}</div>
          <div class="kpi-label">{{ c.label }}</div>
        </div>
      </div>
    </div>

    <el-card class="loop-note" shadow="never">
      <b>核心质量闭环</b>：建产品型号 → 开试制批次 → 派测试工单（看板）→ 上报检验数据（按 USL/LSL 自动判 OK/NG）
      → 判 NG 一键生成异常单 → 8D 流程（鱼骨图根因）→ 套用模板生成测试报告 → 沉淀进问题库
      → <router-link to="/analytics">质量分析看帕累托不良分布</router-link>。
    </el-card>
  </div>
</template>

<style scoped>
.dashboard {
  font-family: var(--font-sans);
}
.welcome {
  color: var(--ansi-grey-700);
  margin: 0 0 20px;
}
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 16px;
  margin-bottom: 24px;
}
.kpi-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px 22px;
  background: #fff;
  border: 1px solid var(--hairline, #e5e7eb);
  border-left: 4px solid var(--accent);
  border-radius: 6px;
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}
.kpi-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}
.kpi-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 52px;
  height: 52px;
  border-radius: 8px;
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 12%, #fff);
}
.kpi-num {
  font-size: 30px;
  font-weight: 700;
  line-height: 1.1;
  color: var(--ansi-grey-900);
  font-family: var(--font-mono, var(--font-sans));
}
.kpi-label {
  margin-top: 2px;
  font-size: 13px;
  color: var(--ansi-grey-500);
}
.loop-note {
  background: var(--ansi-grey-100);
  border: 1px solid var(--hairline, #e5e7eb);
  font-size: 13px;
  line-height: 1.8;
  color: var(--ansi-grey-700);
}
.loop-note a {
  color: var(--copper-500);
  font-weight: 600;
}
</style>
