<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ClipboardList,
  PlusCircle,
  Flame,
  Truck,
  Package,
  Boxes,
  BookOpen,
  Users,
  BarChart3,
  Settings,
  Volume2,
  VolumeX,
  Sun,
  Moon,
  LogOut,
  AlertTriangle,
  Wifi,
  WifiOff,
  RefreshCw,
  Croissant,
} from 'lucide-vue-next'
import AppModal from '@/components/ui/AppModal.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppToastContainer from '@/components/ui/AppToastContainer.vue'
import type { UserRole } from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useOrdersStore } from '@/stores/orders'
import { useRealtimeStore } from '@/stores/realtime'
import { useUIStore } from '@/stores/ui'
import { formatMilliQuantity, userRoleLabel } from '@/utils/format'

interface NavItem {
  to: string
  label: string
  icon: unknown
  roles: UserRole[]
  shortcut?: string
}

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const realtime = useRealtimeStore()
const ordersStore = useOrdersStore()
const ui = useUIStore()

const alertsModalOpen = ref(false)

const navItems: NavItem[] = [
  {
    to: '/orders',
    label: 'Pedidos',
    icon: ClipboardList,
    roles: ['admin', 'atendente', 'cozinha', 'entregador'],
    shortcut: 'P',
  },
  {
    to: '/orders/new',
    label: 'Novo Pedido',
    icon: PlusCircle,
    roles: ['admin', 'atendente'],
    shortcut: 'N',
  },
  {
    to: '/kitchen',
    label: 'Cozinha (KDS)',
    icon: Flame,
    roles: ['admin', 'cozinha'],
    shortcut: 'K',
  },
  {
    to: '/deliveries',
    label: 'Entregas',
    icon: Truck,
    roles: ['admin', 'atendente', 'entregador'],
  },
  {
    to: '/catalog',
    label: 'Catálogo',
    icon: Package,
    roles: ['admin'],
  },
  {
    to: '/inventory',
    label: 'Estoque & Lotes',
    icon: Boxes,
    roles: ['admin', 'cozinha'],
  },
  {
    to: '/recipes',
    label: 'Receitas',
    icon: BookOpen,
    roles: ['admin', 'cozinha'],
  },
  {
    to: '/customers',
    label: 'Clientes',
    icon: Users,
    roles: ['admin', 'atendente'],
  },
  {
    to: '/reports',
    label: 'Relatórios',
    icon: BarChart3,
    roles: ['admin', 'cozinha'],
  },
  {
    to: '/settings',
    label: 'Configurações',
    icon: Settings,
    roles: ['admin'],
  },
]

const visibleNavItems = computed(() => {
  const role = auth.role
  if (!role) return []
  return navItems.filter((item) => item.roles.includes(role))
})

const sseLabel = computed(() => {
  switch (realtime.status) {
    case 'connected':
      return 'Conectado'
    case 'reconnecting':
      return 'Reconectando'
    default:
      return 'Desconectado'
  }
})

const sseToneClass = computed(() => {
  switch (realtime.status) {
    case 'connected':
      return 'border-emerald-300 bg-emerald-50 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-200'
    case 'reconnecting':
      return 'border-amber-300 bg-amber-50 text-amber-800 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-200'
    default:
      return 'border-rose-300 bg-rose-50 text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200'
  }
})

async function handleLogout(): Promise<void> {
  realtime.stop()
  ordersStore.clear()
  await auth.logout()
  await router.replace('/login')
}

async function handleReconnect(): Promise<void> {
  try {
    await realtime.reconnect()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Falha ao reconectar SSE',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName.toLowerCase()
  return tag === 'input' || tag === 'textarea' || tag === 'select' || target.isContentEditable
}

function handleKeydown(ev: KeyboardEvent): void {
  if (ev.key === 'Escape') {
    alertsModalOpen.value = false
    window.dispatchEvent(new CustomEvent('app:escape'))
    return
  }
  if (ev.ctrlKey || ev.metaKey || ev.altKey || isEditableTarget(ev.target)) {
    return
  }
  const key = ev.key.toLowerCase()
  if (key === 'p') {
    void router.push('/orders')
  } else if (key === 'n' && auth.canCreateOrder) {
    void router.push('/orders/new')
  } else if (key === 'k' && auth.canAccessKitchen) {
    void router.push('/kitchen')
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
  if (auth.hasRole('admin', 'cozinha')) {
    void realtime.loadStockAlerts()
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <div class="flex h-full bg-cream-50 text-stone-900 dark:bg-espresso-950 dark:text-stone-100">
    <!-- Sidebar -->
    <aside
      class="flex w-60 shrink-0 flex-col border-r border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900"
    >
      <div
        class="flex items-center gap-2.5 border-b border-stone-200 px-4 py-4 dark:border-stone-800"
      >
        <div
          class="flex h-9 w-9 items-center justify-center rounded-xl bg-amber-700 text-white shadow-2xs"
        >
          <Croissant class="h-5 w-5" />
        </div>
        <div class="min-w-0">
          <p class="truncate text-sm font-bold text-stone-900 dark:text-stone-100">Artisan Store</p>
          <p class="text-[11px] text-stone-500 dark:text-stone-400">Gestão Desktop</p>
        </div>
      </div>

      <nav class="flex-1 space-y-1 overflow-y-auto p-3">
        <RouterLink
          v-for="item in visibleNavItems"
          :key="item.to"
          :to="item.to"
          :class="[
            'flex items-center justify-between rounded-xl px-3 py-2.5 text-sm font-medium transition-colors',
            route.path === item.to
              ? 'bg-amber-700 text-white shadow-2xs'
              : 'text-stone-700 hover:bg-stone-100 dark:text-stone-300 dark:hover:bg-stone-800',
          ]"
        >
          <span class="flex items-center gap-2.5">
            <component :is="item.icon" class="h-4 w-4 shrink-0" />
            <span>{{ item.label }}</span>
          </span>
          <span
            v-if="item.shortcut"
            :class="[
              'rounded px-1.5 py-0.5 text-[10px] font-bold',
              route.path === item.to
                ? 'bg-amber-800 text-amber-100'
                : 'bg-stone-200/80 text-stone-500 dark:bg-stone-800 dark:text-stone-400',
            ]"
          >
            {{ item.shortcut }}
          </span>
        </RouterLink>
      </nav>

      <div class="border-t border-stone-200 p-3 dark:border-stone-800">
        <div class="mb-2 px-2">
          <p class="truncate text-xs font-semibold text-stone-900 dark:text-stone-100">
            {{ auth.user?.name }}
          </p>
          <p class="text-[11px] text-stone-500 dark:text-stone-400">
            {{ auth.user ? userRoleLabel(auth.user.role) : '' }}
          </p>
        </div>
        <button
          type="button"
          class="flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-xs font-medium text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/40 cursor-pointer"
          @click="handleLogout"
        >
          <LogOut class="h-4 w-4" />
          <span>Sair</span>
        </button>
      </div>
    </aside>

    <!-- Conteúdo principal -->
    <div class="flex min-w-0 flex-1 flex-col">
      <header
        class="flex h-14 shrink-0 items-center justify-between border-b border-stone-200 bg-white/90 px-5 backdrop-blur-xs dark:border-stone-800 dark:bg-stone-900/90"
      >
        <div class="flex items-center gap-3 text-xs text-stone-500 dark:text-stone-400">
          <span>Atalhos:</span>
          <span
            ><kbd class="rounded bg-stone-200 px-1.5 py-0.5 font-mono text-[11px] dark:bg-stone-800"
              >P</kbd
            >
            Pedidos</span
          >
          <span v-if="auth.canCreateOrder">
            <kbd class="rounded bg-stone-200 px-1.5 py-0.5 font-mono text-[11px] dark:bg-stone-800"
              >N</kbd
            >
            Novo
          </span>
          <span v-if="auth.canAccessKitchen">
            <kbd class="rounded bg-stone-200 px-1.5 py-0.5 font-mono text-[11px] dark:bg-stone-800"
              >K</kbd
            >
            Cozinha
          </span>
          <span
            ><kbd class="rounded bg-stone-200 px-1.5 py-0.5 font-mono text-[11px] dark:bg-stone-800"
              >Esc</kbd
            >
            Fechar</span
          >
        </div>

        <div class="flex items-center gap-2.5">
          <button
            type="button"
            :class="[
              'inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold transition-colors cursor-pointer',
              sseToneClass,
            ]"
            :title="realtime.lastError || 'Clique para reconectar ao stream em tempo real'"
            @click="handleReconnect"
          >
            <Wifi v-if="realtime.status === 'connected'" class="h-3.5 w-3.5" />
            <RefreshCw
              v-else-if="realtime.status === 'reconnecting'"
              class="h-3.5 w-3.5 animate-spin"
            />
            <WifiOff v-else class="h-3.5 w-3.5" />
            <span>{{ sseLabel }}</span>
          </button>

          <button
            type="button"
            class="relative rounded-lg p-2 text-stone-600 hover:bg-stone-100 dark:text-stone-300 dark:hover:bg-stone-800 cursor-pointer"
            title="Alertas de estoque mínimo"
            aria-label="Alertas de estoque"
            @click="alertsModalOpen = true"
          >
            <AlertTriangle class="h-4 w-4" />
            <span
              v-if="realtime.lowStockCount > 0"
              class="absolute -top-0.5 -right-0.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-rose-600 px-1 text-[10px] font-bold text-white"
            >
              {{ realtime.lowStockCount }}
            </span>
          </button>

          <button
            type="button"
            class="rounded-lg p-2 text-stone-600 hover:bg-stone-100 dark:text-stone-300 dark:hover:bg-stone-800 cursor-pointer"
            :title="ui.muted ? 'Ativar som' : 'Silenciar som'"
            aria-label="Alternar som"
            @click="ui.toggleMute()"
          >
            <VolumeX v-if="ui.muted" class="h-4 w-4 text-rose-500" />
            <Volume2 v-else class="h-4 w-4" />
          </button>

          <button
            type="button"
            class="rounded-lg p-2 text-stone-600 hover:bg-stone-100 dark:text-stone-300 dark:hover:bg-stone-800 cursor-pointer"
            :title="ui.darkMode ? 'Tema claro' : 'Tema escuro'"
            aria-label="Alternar tema"
            @click="ui.toggleDarkMode()"
          >
            <Sun v-if="ui.darkMode" class="h-4 w-4" />
            <Moon v-else class="h-4 w-4" />
          </button>
        </div>
      </header>

      <main class="min-h-0 flex-1 overflow-y-auto p-5">
        <slot />
      </main>
    </div>

    <AppModal
      :open="alertsModalOpen"
      title="Alertas de Estoque Mínimo"
      @close="alertsModalOpen = false"
    >
      <div
        v-if="realtime.lowStockAlerts.length === 0"
        class="py-6 text-center text-sm text-stone-500"
      >
        Nenhum alerta de estoque mínimo recebido nesta sessão.
      </div>
      <div v-else class="space-y-2">
        <div
          v-for="alert in realtime.lowStockAlerts"
          :key="`${alert.target_type}:${alert.target_id}`"
          class="flex items-center justify-between rounded-xl border border-amber-200 bg-amber-50 p-3 text-sm dark:border-amber-900 dark:bg-amber-950/40"
        >
          <div>
            <p class="font-semibold text-stone-900 dark:text-stone-100">{{ alert.name }}</p>
            <p class="text-xs text-stone-500">
              {{ alert.target_type === 'material' ? 'Insumo' : 'Variante' }}
            </p>
          </div>
          <div class="text-right text-xs tabular-nums">
            <p class="font-bold text-rose-700 dark:text-rose-400">
              Disponível:
              {{
                alert.target_type === 'material'
                  ? formatMilliQuantity(alert.available, alert.unit)
                  : `${alert.available} ${alert.unit}`
              }}
            </p>
            <p class="text-stone-500">
              Mínimo:
              {{
                alert.target_type === 'material'
                  ? formatMilliQuantity(alert.min_stock, alert.unit)
                  : `${alert.min_stock} ${alert.unit}`
              }}
            </p>
          </div>
        </div>
        <div class="flex justify-end pt-3">
          <AppButton variant="secondary" size="sm" @click="realtime.clearAlerts()">
            Limpar avisos
          </AppButton>
        </div>
      </div>
    </AppModal>

    <AppToastContainer />
  </div>
</template>
