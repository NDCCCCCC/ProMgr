<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { ElMessage } from 'element-plus'

const router = useRouter()
const auth = useAuthStore()

const menus = [
  { path: '/dashboard', title: '总览', icon: 'House', perm: '' },
  { path: '/products', title: '产品型号', icon: 'Goods', perm: 'product:read' },
  { path: '/batches', title: '试制批次', icon: 'Box', perm: 'batch:read' },
  // Phase 4 04-03 append：物料优选库 nav 项（D-27：仅 append，不改 Phase 2 menus 段）
  { path: '/materials', title: '物料优选库', icon: 'Box', perm: 'material:read' },
  // Phase 5 05-02 append：异常管理 nav 项（CONTEXT §D-38，D-25 ncr:read 全员）
  { path: '/ncrs', title: '异常管理', icon: 'WarningFilled', perm: 'ncr:read' },
  // Phase 3 03-04 append：检验分类管理 nav 项（admin only，testparam:write）
  { path: '/admin/dicts/test-categories', title: '检验分类管理', icon: 'Grid', perm: 'testparam:write' },
  // Phase 6 06-01b append：定时任务 + 报告/同步 nav 骨架（D-27：仅 append）
  // schedule 为本 plan 完整实装；报告/同步为占位视图，06-02a/06-03b 填实
  { path: '/report-templates', title: '报告模板', icon: 'Document', perm: 'report:read' },
  { path: '/reports/generate', title: '生成报告', icon: 'Histogram', perm: 'report:generate' },
  { path: '/schedule', title: '定时任务', icon: 'AlarmClock', perm: 'schedule:read' },
  { path: '/sync/configs', title: '数据同步', icon: 'Connection', perm: 'sync:read' },
  // Phase 7 dashboard append：质量分析 nav 项（analytics:read 全员授予，D-25）
  { path: '/analytics', title: '质量分析', icon: 'DataAnalysis', perm: 'analytics:read' },
]

function onLogout() {
  auth.logout()
  ElMessage.success('已退出登录')
  router.push('/login')
}
</script>

<template>
  <el-container class="layout">
    <el-aside width="200px" class="aside">
      <div class="logo">ProMgr</div>
      <el-menu :default-active="$route.path" router>
        <template v-for="m in menus" :key="m.path">
          <el-menu-item v-if="!m.perm || auth.hasPerm(m.perm)" :index="m.path">
            {{ m.title }}
          </el-menu-item>
        </template>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <span class="title">{{ $route.meta?.title || 'ProMgr' }}</span>
        <div class="user">
          <span>{{ auth.me?.display_name }}（{{ auth.role }}）</span>
          <el-button text @click="onLogout">退出</el-button>
        </div>
      </el-header>
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.layout {
  height: 100vh;
}
.aside {
  background: #001529;
  color: #fff;
}
.logo {
  height: 60px;
  line-height: 60px;
  text-align: center;
  font-weight: 700;
  color: #fff;
  letter-spacing: 2px;
}
:deep(.el-menu) {
  background: transparent;
  border: none;
}
:deep(.el-menu-item) {
  color: #c0c4cc;
}
:deep(.el-menu-item.is-active) {
  color: #fff;
  background: #1890ff;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid #eee;
  background: #fff;
}
.title {
  font-weight: 600;
}
.user {
  display: flex;
  align-items: center;
  gap: 12px;
}
</style>