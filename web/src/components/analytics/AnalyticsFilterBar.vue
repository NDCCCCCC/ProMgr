<script setup lang="ts">
// AnalyticsFilterBar —— Phase 7 07-03 Task 2，D-01 顶部全局筛选条。
//
// 三档筛选（产品 / 批次 / 时间范围）全部可 UI 选择，下拉接 /products + /batches 真实数据：
//   - 产品下拉：listProducts({page_size:200}) 填充，首项「全部产品」value=null；
//   - 批次下拉：listBatches({page_size:200}) 填充，首项「全部批次」value=null；
//   - 时间范围：el-radio-group 5 档硬编码（D-02：7d/30d/90d/1y/all）。
//
// batch-on-product 级联（D-01，镜像 PROD-03 batch filter 语义）：
//   - product 选定非 null 时收敛 batches 到该产品；
//   - product 清空回 null 时 batches 重填全集 + 清空 batch_id（避免悬空）。
import { onMounted, ref, watch } from 'vue'
import { listProducts, type Product } from '@/api/product'
import { listBatches, type Batch } from '@/api/batch'
import type { AnalyticsFilter, TimeRangePreset } from '@/types/analytics'

const props = defineProps<{ filter: AnalyticsFilter }>()
const emit = defineEmits<{ 'update:filter': [f: AnalyticsFilter] }>()

// 本地副本：el-select/el-radio-group 用 v-model 双向绑定；commit 时整体 emit。
const localFilter = ref<AnalyticsFilter>({ ...props.filter })
// 父组件外部更新 filter 时（如重置），同步到本地副本。
watch(
  () => props.filter,
  (f) => {
    localFilter.value = { ...f }
  },
  { deep: true }
)

// 产品 / 批次下拉数据源（D-01：来自 /products + /batches 真实 API）。
const products = ref<Product[]>([])
const batches = ref<Batch[]>([])

/** loadProducts —— 拉取产品全集（page_size 200 覆盖 v1 规模）。失败时保持 []，axios 拦截器弹 toast。 */
async function loadProducts(): Promise<void> {
  try {
    const env = await listProducts({ page_size: 200 })
    products.value = env.data.items || []
  } catch {
    products.value = []
  }
}

/**
 * loadBatches —— 拉取批次列表。
 * productId 非空时按产品筛选（batch-on-product 级联）；为空时拉全集。
 */
async function loadBatches(productId: number | null): Promise<void> {
  try {
    const params = productId !== null ? { product_id: productId, page_size: 200 } : { page_size: 200 }
    const env = await listBatches(params)
    batches.value = env.data.items || []
  } catch {
    batches.value = []
  }
}

onMounted(async () => {
  // 并行拉产品 + 批次全集，加速首屏。
  await Promise.all([loadProducts(), loadBatches(null)])
})

// batch-on-product 级联（D-01）：product 变更触发 batches 重填。
//
// Phase 7 07-REVIEW WR-02 fix：el-select @change="commit" 在 product 切换时立即 emit，
// 那一瞬间 batch_id 仍是上一产品下的旧值。watcher 默认在 commit 之后才异步跑，导致
// 父组件收到 (newProduct, oldBatchFromOtherProduct) 的悬空组合，analytics 查询 AND 出空集。
// 修复：把 batch_id 置 null + 立即 commit 放进 watcher 内同步执行 —— 同一 tick 内
// 把 (newProduct, null) 一起上抛，避免悬空 batch_id。
watch(
  () => localFilter.value.product_id,
  (prodId) => {
    loadBatches(prodId)
    // product 清空或切换时，若当前 batch_id 不在新 batches 列表里 → 清空避免悬空。
    // 简化：product 变更一律清 batch_id（用户需要重新选）。
    if (localFilter.value.batch_id !== null) {
      localFilter.value.batch_id = null
      // 立即再 emit 一次，把 null 后的 batch_id 与上一 commit 的 newProduct 对齐
      // （上一 commit 由 el-select @change 触发，但当时 batch_id 还是旧值）。
      commit()
    }
  }
)

/** commit —— 把本地副本整体 emit 给父组件，触发 useAnalyticsStore.watch(filter) 重发。 */
function commit(): void {
  emit('update:filter', { ...localFilter.value })
}
</script>

<template>
  <div class="filter-bar">
    <el-select
      v-model="localFilter.product_id"
      placeholder="产品"
      clearable
      style="width: 220px"
      @change="commit"
    >
      <el-option label="全部产品" :value="null" />
      <el-option v-for="p in products" :key="p.id" :label="`${p.code} - ${p.name}`" :value="p.id" />
    </el-select>

    <el-select
      v-model="localFilter.batch_id"
      placeholder="批次"
      clearable
      style="width: 220px"
      @change="commit"
    >
      <el-option label="全部批次" :value="null" />
      <el-option v-for="b in batches" :key="b.id" :label="`${b.code} - ${b.name}`" :value="b.id" />
    </el-select>

    <el-radio-group v-model="localFilter.time_range as TimeRangePreset" @change="commit">
      <el-radio-button label="7d">近 7 天</el-radio-button>
      <el-radio-button label="30d">近 30 天</el-radio-button>
      <el-radio-button label="90d">近 90 天</el-radio-button>
      <el-radio-button label="1y">近 1 年</el-radio-button>
      <el-radio-button label="all">全部</el-radio-button>
    </el-radio-group>
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  padding: 10px 14px;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fafafa;
}
</style>
