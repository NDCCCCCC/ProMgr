<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'
const auth = useAuthStore()
</script>

<template>
  <div>
    <h2>总览</h2>
    <el-card>
      <p>欢迎，<b>{{ auth.me?.display_name }}</b>（{{ auth.role }}）</p>
      <p>本视图为 Phase 1 占位。Phase 2 起会接入产品数 / 批次数 / 待测工单数 / NCR 数等卡片。</p>
    </el-card>
  </div>
</template>