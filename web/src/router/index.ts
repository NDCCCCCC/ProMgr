import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { public: true }
  },
  {
    path: '/',
    component: () => import('@/views/LayoutView.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'dashboard',
        component: () => import('@/views/DashboardView.vue'),
        meta: { title: '总览' }
      },
      {
        path: 'products',
        name: 'products',
        component: () => import('@/views/ProductListView.vue'),
        meta: { title: '产品型号', perm: 'product:read' }
      },
      {
        path: 'products/new',
        name: 'product-new',
        component: () => import('@/views/ProductFormView.vue'),
        meta: { title: '新增产品', perm: 'product:write' }
      },
      {
        path: 'products/:id/edit',
        name: 'product-edit',
        component: () => import('@/views/ProductFormView.vue'),
        meta: { title: '编辑产品', perm: 'product:write' }
      },
      {
        path: 'batches',
        name: 'batches',
        component: () => import('@/views/BatchListView.vue'),
        meta: { title: '试制批次', perm: 'batch:read' }
      },
      {
        path: 'batches/new',
        name: 'batch-new',
        component: () => import('@/views/BatchFormView.vue'),
        meta: { title: '新增批次', perm: 'batch:write' }
      },
      {
        path: 'batches/:id/detail',
        name: 'batch-detail',
        component: () => import('@/views/BatchDetailView.vue'),
        meta: { title: '批次详情', perm: 'batch:detail' }
      },
      // Phase 4 04-03 append：物料优选库路由（D-27：仅 append，不改 Phase 1/2 路由）
      {
        path: 'materials',
        name: 'materials',
        component: () => import('@/views/MaterialListView.vue'),
        meta: { title: '物料优选库', perm: 'material:read' }
      },
      {
        path: 'materials/new',
        name: 'material-new',
        component: () => import('@/views/MaterialFormView.vue'),
        meta: { title: '新增物料', perm: 'material:write' }
      },
      {
        path: 'materials/:id/edit',
        name: 'material-edit',
        component: () => import('@/views/MaterialFormView.vue'),
        meta: { title: '编辑物料', perm: 'material:write' }
      },
      {
        path: 'materials/:id',
        name: 'material-detail',
        component: () => import('@/views/MaterialDetailView.vue'),
        meta: { title: '物料详情', perm: 'material:read' }
      },
      {
        path: 'attachments',
        name: 'attachments',
        component: () => import('@/views/attachment/AttachmentManager.vue'),
        meta: { title: '附件管理', perm: 'attachment:gc' }
      },
      // Phase 3 03-03 append：检验记录 form + detail（D-27：仅 append；不破坏既有 routes）
      {
        path: 'test-records/new',
        name: 'test-record-new',
        component: () => import('@/views/TestRecordFormView.vue'),
        meta: { title: '新建检验记录', perm: 'testrecord:submit' }
      },
      {
        path: 'test-records/:id',
        name: 'test-record-detail',
        component: () => import('@/views/TestRecordDetailView.vue'),
        meta: { title: '检验记录详情', perm: 'testrecord:read' }
      },
      // Phase 5 05-02 append：NCR 三路由（异常管理列表 + 创建 + 详情）
      {
        path: 'ncrs',
        name: 'ncrs',
        component: () => import('@/views/NcrListView.vue'),
        meta: { title: '异常管理', perm: 'ncr:read' }
      },
      {
        path: 'ncrs/new',
        name: 'ncr-new',
        component: () => import('@/views/NcrNewView.vue'),
        meta: { title: '新建异常单', perm: 'ncr:write' }
      },
      {
        path: 'ncrs/:id',
        name: 'ncr-detail',
        component: () => import('@/views/NcrDetailView.vue'),
        meta: { title: '异常单详情', perm: 'ncr:read' }
      },
      // Phase 3 03-04 append：产品详情 + 批次检验记录列表 + 检验分类管理（D-27：仅 append）
      {
        path: 'batches/:id/test-records',
        name: 'batch-test-records',
        component: () => import('@/views/TestRecordListView.vue'),
        meta: { title: '批次检验记录', perm: 'testrecord:read' }
      },
      {
        path: 'products/:id',
        name: 'product-detail',
        component: () => import('@/views/ProductDetailView.vue'),
        meta: { title: '产品详情', perm: 'product:read' }
      },
      {
        path: 'admin/dicts/test-categories',
        name: 'dict-test-categories',
        component: () => import('@/views/dict/DictTestCategoryView.vue'),
        meta: { title: '检验分类管理', perm: 'testparam:write' }
      },
      // Phase 6 06-01b append：定时任务 + 报告/导入/同步路由骨架（D-27：仅 append）
      // schedule 是本 plan 完整实装；其余 6 个为占位视图，由 06-02a/06-02b/06-03a/06-03b 填实
      {
        path: 'schedule',
        name: 'schedule-jobs',
        component: () => import('@/views/ScheduleJobListView.vue'),
        meta: { title: '定时任务', perm: 'schedule:read' }
      },
      {
        path: 'report-templates',
        name: 'report-templates',
        component: () => import('@/views/ReportTemplateListView.vue'),
        meta: { title: '报告模板', perm: 'report:read' }
      },
      {
        path: 'report-templates/:id/edit',
        name: 'report-template-edit',
        component: () => import('@/views/ReportTemplateFormView.vue'),
        meta: { title: '编辑报告模板', perm: 'report:write' }
      },
      {
        path: 'reports/generate',
        name: 'report-generate',
        component: () => import('@/views/ReportGenerateView.vue'),
        meta: { title: '生成报告', perm: 'report:generate' }
      },
      {
        path: 'import/materials',
        name: 'material-import',
        component: () => import('@/views/MaterialImportView.vue'),
        meta: { title: '物料导入', perm: 'import:material' }
      },
      {
        path: 'sync/configs',
        name: 'sync-configs',
        component: () => import('@/views/SyncConfigListView.vue'),
        meta: { title: '同步配置', perm: 'sync:read' }
      },
      {
        path: 'sync/logs',
        name: 'sync-logs',
        component: () => import('@/views/SyncLogListView.vue'),
        meta: { title: '同步日志', perm: 'sync:read' }
      },
      // Phase 7 dashboard append：质量分析仪表盘（D-27：仅 append，不改既有 routes）
      {
        path: 'analytics',
        name: 'analytics',
        component: () => import('@/views/AnalyticsView.vue'),
        meta: { title: '质量分析', perm: 'analytics:read' }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
    meta: { public: true }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 全局守卫：
//   - 未登录 → /login?returnUrl=<origin>
//   - 已登录但缺 perm → /dashboard + ElMessage（顶层兜底；菜单层 v-perm 已过滤）
router.beforeEach((to, _from, next) => {
  const auth = useAuthStore()
  if (!to.meta.public && !auth.isAuthed) {
    next({ path: '/login', query: { returnUrl: to.fullPath } })
    return
  }
  const needPerm = (to.meta?.perm as string | undefined) || ''
  if (auth.isAuthed && needPerm && !auth.hasPerm(needPerm)) {
    next({ path: '/dashboard' })
    return
  }
  next()
})

export default router