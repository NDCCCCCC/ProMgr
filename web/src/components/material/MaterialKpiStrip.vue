<script setup lang="ts">
// MaterialKpiStrip —— 物料 KPI 计数条（04-03 Task 2a，UI-SPEC §5.1 KPI strip + §7.3）。
// 左「共 N 条」+ 中「量产 N · NRND N · LTB N · EOL N」各段按 lifecycle ANSI 色。
import type { Lifecycle } from '@/api/material'

defineProps<{
  counts: Record<Lifecycle, number>
  total: number
}>()
</script>

<template>
  <div class="kpi-strip">
    <span class="kpi-total">共 {{ total }} 条</span>
    <span class="kpi-seg kpi-mass">量产 {{ counts.mass_production || 0 }}</span>
    <span class="kpi-seg kpi-nrnd">NRND {{ counts.nrnd || 0 }}</span>
    <span class="kpi-seg kpi-ltb">LTB {{ counts.ltb || 0 }}</span>
    <span class="kpi-seg kpi-eol">EOL {{ counts.eol || 0 }}</span>
  </div>
</template>

<style scoped>
.kpi-strip {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 8px 12px;
  background: var(--ansi-grey-100);
  border-bottom: 1px solid var(--hairline);
  font-size: 12px;
  font-family: var(--font-sans);
}
.kpi-total {
  font-weight: 600;
  color: var(--ansi-grey-900);
}
.kpi-seg {
  color: var(--ansi-grey-700);
}
.kpi-mass::before {
  content: '';
  display: inline-block;
  width: 8px;
  height: 8px;
  margin-right: 4px;
  background: var(--ansi-green-700);
  border-radius: 1px;
}
.kpi-nrnd::before {
  content: '';
  display: inline-block;
  width: 8px;
  height: 8px;
  margin-right: 4px;
  background: var(--ansi-blue-700);
  border-radius: 1px;
}
.kpi-ltb::before {
  content: '';
  display: inline-block;
  width: 8px;
  height: 8px;
  margin-right: 4px;
  background: var(--ansi-amber-600);
  border-radius: 1px;
}
.kpi-eol::before {
  content: '';
  display: inline-block;
  width: 8px;
  height: 8px;
  margin-right: 4px;
  background: var(--ansi-red-700);
  border-radius: 1px;
}
</style>
