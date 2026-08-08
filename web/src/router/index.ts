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