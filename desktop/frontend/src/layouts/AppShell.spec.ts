import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import AppShell from '@/layouts/AppShell.vue'
import { setDesktopBridge, type DesktopBridge } from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'

function createTestRouter(): Router {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/login', component: { template: '<div />' } },
      { path: '/orders', component: { template: '<div />' } },
      { path: '/orders/new', component: { template: '<div />' } },
      { path: '/kitchen', component: { template: '<div />' } },
      { path: '/deliveries', component: { template: '<div />' } },
      { path: '/catalog', component: { template: '<div />' } },
      { path: '/inventory', component: { template: '<div />' } },
      { path: '/recipes', component: { template: '<div />' } },
      { path: '/customers', component: { template: '<div />' } },
      { path: '/reports', component: { template: '<div />' } },
      { path: '/settings', component: { template: '<div />' } },
    ],
  })
}

function createMinimalBridge(): DesktopBridge {
  return {
    listStockAlerts: vi.fn().mockResolvedValue({ materials: [], variants: [] }),
    logout: vi.fn().mockResolvedValue(undefined),
    reconnectSSE: vi.fn().mockResolvedValue(undefined),
  } as unknown as DesktopBridge
}

describe('AppShell', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    setDesktopBridge(createMinimalBridge())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('uses shortcut P (not 1) for Pedidos and ignores numeric key 1 or typing in inputs', async () => {
    const router = createTestRouter()
    await router.push('/settings')
    await router.isReady()

    const auth = useAuthStore()
    auth.user = {
      id: 'u-1',
      name: 'Admin',
      email: 'admin@doceria.com',
      role: 'admin',
      active: true,
      created_at: '2026-11-29T10:00:00Z',
      updated_at: '2026-11-29T10:00:00Z',
    }

    const wrapper = mount(AppShell, {
      global: {
        plugins: [router],
        stubs: { Teleport: true },
      },
      slots: {
        default: '<input data-testid="search-box" />',
      },
    })
    await flushPromises()

    const ordersLink = wrapper.findAll('a').find((a) => a.text().includes('Pedidos'))
    expect(ordersLink).toBeDefined()
    expect(ordersLink!.text()).toContain('P')
    expect(ordersLink!.text()).not.toContain('1')

    const headerKbds = wrapper.findAll('header kbd').map((k) => k.text().trim())
    expect(headerKbds).toContain('P')
    expect(headerKbds).not.toContain('1')

    // Pressing "1" must not navigate to /orders
    window.dispatchEvent(new KeyboardEvent('keydown', { key: '1' }))
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/settings')

    // Pressing "p" while typing inside an input must not navigate
    const inputEl = wrapper.find('[data-testid="search-box"]').element
    inputEl.dispatchEvent(new KeyboardEvent('keydown', { key: 'p', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/settings')

    // Pressing "p" outside inputs navigates to /orders
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'p' }))
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/orders')

    wrapper.unmount()
  })
})
