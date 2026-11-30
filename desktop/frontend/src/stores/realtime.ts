import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { getDesktopBridge, type SSEConnectionStatus, type StockAlertItem } from '@/api/bridge'
import { useOrdersStore } from '@/stores/orders'
import { useUIStore } from '@/stores/ui'
import { playNewOrderChime } from '@/utils/sound'

export const useRealtimeStore = defineStore('realtime', () => {
  const status = ref<SSEConnectionStatus>('disconnected')
  const attempt = ref<number>(0)
  const lastError = ref<string>('')
  const lowStockAlerts = ref<StockAlertItem[]>([])
  let unsubscribers: Array<() => void> = []

  const lowStockCount = computed(() => lowStockAlerts.value.length)

  function mergeStockAlerts(incoming: StockAlertItem[]): void {
    if (!incoming.length) return
    const map = new Map<string, StockAlertItem>()
    for (const item of lowStockAlerts.value) {
      map.set(`${item.target_type}:${item.target_id}`, item)
    }
    for (const item of incoming) {
      map.set(`${item.target_type}:${item.target_id}`, item)
    }
    lowStockAlerts.value = Array.from(map.values())
  }

  function start(): void {
    stop()
    const bridge = getDesktopBridge()
    const ordersStore = useOrdersStore()
    const uiStore = useUIStore()

    void bridge
      .getSSEStatus()
      .then((initial) => {
        status.value = initial.status
        attempt.value = initial.attempt
        lastError.value = initial.error ?? ''
      })
      .catch(() => {})

    unsubscribers = [
      bridge.subscribe('sse:status', (payload) => {
        status.value = payload.status
        attempt.value = payload.attempt
        lastError.value = payload.error ?? ''
      }),
      bridge.subscribe('order:created', (ev) => {
        void ordersStore.applyOrderCreatedEvent(ev)
        if (!uiStore.muted) {
          playNewOrderChime()
        }
        uiStore.pushToast({
          type: 'info',
          title: `Novo pedido #${ev.order_number}`,
          message: ev.customer_name ? `Cliente: ${ev.customer_name}` : undefined,
        })
      }),
      bridge.subscribe('order:updated', (ev) => {
        void ordersStore.applyOrderUpdatedEvent(ev)
      }),
      bridge.subscribe('order:expired', (ev) => {
        ordersStore.applyOrderExpiredEvent(ev)
        uiStore.pushToast({
          type: 'warning',
          title: `Reserva Pix expirada (#${ev.order_number})`,
          message: 'O pedido foi cancelado automaticamente e o estoque foi liberado.',
        })
      }),
      bridge.subscribe('stock:low', (ev) => {
        mergeStockAlerts(ev.alerts ?? [])
        if (ev.alerts && ev.alerts.length > 0) {
          const names = ev.alerts.map((a) => a.name).join(', ')
          uiStore.pushToast({
            type: 'warning',
            title: 'Alerta de estoque mínimo',
            message: names,
          })
        }
      }),
    ]
  }

  function stop(): void {
    for (const unsub of unsubscribers) {
      unsub()
    }
    unsubscribers = []
  }

  async function reconnect(): Promise<void> {
    await getDesktopBridge().reconnectSSE()
  }

  async function loadStockAlerts(): Promise<void> {
    try {
      const resp = await getDesktopBridge().listStockAlerts()
      if (!resp) return
      const combined = [...(resp.materials ?? []), ...(resp.variants ?? [])]
      lowStockAlerts.value = combined
    } catch {
      // Mantém lista atual caso endpoint não esteja acessível para o papel atual.
    }
  }

  function clearAlerts(): void {
    lowStockAlerts.value = []
  }

  return {
    status,
    attempt,
    lastError,
    lowStockAlerts,
    lowStockCount,
    start,
    stop,
    reconnect,
    loadStockAlerts,
    clearAlerts,
  }
})
