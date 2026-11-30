import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { getDesktopBridge, type UserResponse, type UserRole } from '@/api/bridge'
import { useUIStore } from '@/stores/ui'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<UserResponse | null>(null)
  const initialized = ref<boolean>(false)
  const loading = ref<boolean>(false)
  const error = ref<string | null>(null)
  const apiBaseURL = ref<string>('http://localhost:8080')

  const isAuthenticated = computed(() => user.value !== null)
  const role = computed<UserRole | null>(() => user.value?.role ?? null)

  function hasRole(...allowed: UserRole[]): boolean {
    if (!user.value) return false
    return allowed.includes(user.value.role)
  }

  const isAdmin = computed(() => hasRole('admin'))
  const canCreateOrder = computed(() => hasRole('admin', 'atendente'))
  const canAccessKitchen = computed(() => hasRole('admin', 'cozinha'))
  const canAccessDeliveries = computed(() => hasRole('admin', 'atendente', 'entregador'))
  const canAccessCatalog = computed(() => hasRole('admin', 'atendente', 'cozinha'))
  const canAccessInventory = computed(() => hasRole('admin', 'cozinha'))
  const canAccessRecipes = computed(() => hasRole('admin', 'cozinha'))
  const canAccessCustomers = computed(() => hasRole('admin', 'atendente'))
  const canAccessReports = computed(() => hasRole('admin', 'cozinha'))
  const canAccessSettings = computed(() => hasRole('admin'))

  async function loadConfig(): Promise<void> {
    try {
      apiBaseURL.value = await getDesktopBridge().getAPIBaseURL()
    } catch {
      // Mantém URL padrão se bridge ainda não respondeu.
    }
  }

  async function updateAPIBaseURL(nextURL: string): Promise<void> {
    const cleaned = nextURL.trim().replace(/\/+$/, '')
    await getDesktopBridge().setAPIBaseURL(cleaned)
    apiBaseURL.value = cleaned
  }

  async function restoreSession(): Promise<boolean> {
    loading.value = true
    error.value = null
    try {
      await loadConfig()
      const restored = await getDesktopBridge().restoreSession()
      user.value = restored
      return restored !== null
    } catch {
      user.value = null
      return false
    } finally {
      initialized.value = true
      loading.value = false
    }
  }

  async function login(email: string, password: string): Promise<UserResponse> {
    loading.value = true
    error.value = null
    try {
      const resp = await getDesktopBridge().login(email, password)
      user.value = resp.user
      initialized.value = true
      return resp.user
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err)
      error.value = msg
      throw err
    } finally {
      loading.value = false
    }
  }

  async function logout(): Promise<void> {
    loading.value = true
    try {
      await getDesktopBridge().logout()
    } finally {
      user.value = null
      loading.value = false
    }
  }

  function handleSessionExpired(): void {
    const wasLoggedIn = user.value !== null
    user.value = null
    initialized.value = true
    if (wasLoggedIn) {
      useUIStore().pushToast({
        type: 'warning',
        title: 'Sessão expirada',
        message: 'Suas credenciais expiraram. Faça login novamente para continuar.',
      })
    }
  }

  function subscribeSessionEvents(onExpired?: () => void): () => void {
    return getDesktopBridge().subscribe('session:expired', () => {
      handleSessionExpired()
      if (onExpired) onExpired()
    })
  }

  return {
    user,
    initialized,
    loading,
    error,
    apiBaseURL,
    isAuthenticated,
    role,
    isAdmin,
    hasRole,
    canCreateOrder,
    canAccessKitchen,
    canAccessDeliveries,
    canAccessCatalog,
    canAccessInventory,
    canAccessRecipes,
    canAccessCustomers,
    canAccessReports,
    canAccessSettings,
    loadConfig,
    updateAPIBaseURL,
    restoreSession,
    login,
    logout,
    handleSessionExpired,
    subscribeSessionEvents,
  }
})
