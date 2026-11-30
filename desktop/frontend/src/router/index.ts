import { createRouter, createWebHashHistory } from 'vue-router'
import type { UserRole } from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue'),
      meta: { public: true },
    },
    {
      path: '/',
      redirect: '/orders',
    },
    {
      path: '/orders',
      name: 'orders',
      component: () => import('@/views/OrdersKanbanView.vue'),
      meta: { roles: ['admin', 'atendente', 'cozinha', 'entregador'] as UserRole[] },
    },
    {
      path: '/orders/new',
      name: 'new-order',
      component: () => import('@/views/NewOrderView.vue'),
      meta: { roles: ['admin', 'atendente'] as UserRole[] },
    },
    {
      path: '/kitchen',
      name: 'kitchen',
      component: () => import('@/views/KitchenKDSView.vue'),
      meta: { roles: ['admin', 'cozinha'] as UserRole[] },
    },
    {
      path: '/deliveries',
      name: 'deliveries',
      component: () => import('@/views/DeliveriesView.vue'),
      meta: { roles: ['admin', 'atendente', 'entregador'] as UserRole[] },
    },
    {
      path: '/catalog',
      name: 'catalog',
      component: () => import('@/views/CatalogView.vue'),
      meta: { roles: ['admin'] as UserRole[] },
    },
    {
      path: '/inventory',
      name: 'inventory',
      component: () => import('@/views/InventoryView.vue'),
      meta: { roles: ['admin', 'cozinha'] as UserRole[] },
    },
    {
      path: '/recipes',
      name: 'recipes',
      component: () => import('@/views/RecipesView.vue'),
      meta: { roles: ['admin', 'cozinha'] as UserRole[] },
    },
    {
      path: '/customers',
      name: 'customers',
      component: () => import('@/views/CustomersView.vue'),
      meta: { roles: ['admin', 'atendente'] as UserRole[] },
    },
    {
      path: '/reports',
      name: 'reports',
      component: () => import('@/views/ReportsView.vue'),
      meta: { roles: ['admin', 'cozinha'] as UserRole[] },
    },
    {
      path: '/settings',
      name: 'settings',
      component: () => import('@/views/SettingsView.vue'),
      meta: { roles: ['admin'] as UserRole[] },
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.initialized) {
    await auth.restoreSession()
  }

  const isPublic = Boolean(to.meta.public)
  if (!isPublic && !auth.isAuthenticated) {
    return { name: 'login' }
  }

  if (to.name === 'login' && auth.isAuthenticated) {
    return auth.role === 'cozinha' ? { name: 'kitchen' } : { name: 'orders' }
  }

  const allowedRoles = to.meta.roles as UserRole[] | undefined
  if (allowedRoles && auth.role && !allowedRoles.includes(auth.role)) {
    return auth.role === 'cozinha' ? { name: 'kitchen' } : { name: 'orders' }
  }

  return true
})

export default router
