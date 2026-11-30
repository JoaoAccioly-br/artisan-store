import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import {
  getDesktopBridge,
  type CancelStockAction,
  type OrderCreatedEvent,
  type OrderExpiredEvent,
  type OrderListParams,
  type OrderResponse,
  type OrderStatus,
  type OrderTransitionTargetStatus,
  type OrderUpdatedEvent,
} from '@/api/bridge'

const TERMINAL_STATUSES: ReadonlySet<OrderStatus> = new Set(['entregue', 'retirado', 'cancelado'])

export const useOrdersStore = defineStore('orders', () => {
  const orders = ref<OrderResponse[]>([])
  const selectedOrder = ref<OrderResponse | null>(null)
  const loading = ref<boolean>(false)
  const mutatingId = ref<string | null>(null)
  const error = ref<string | null>(null)

  const activeKanbanOrders = computed(() =>
    orders.value.filter((o) => !TERMINAL_STATUSES.has(o.status)),
  )

  const kitchenOrders = computed(() =>
    orders.value
      .filter((o) => o.status === 'confirmado' || o.status === 'em_preparo')
      .slice()
      .sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime()),
  )

  function upsertOrder(order: OrderResponse): void {
    const idx = orders.value.findIndex((o) => o.id === order.id)
    if (idx === -1) {
      orders.value.unshift(order)
    } else {
      orders.value[idx] = order
    }
    if (selectedOrder.value?.id === order.id) {
      selectedOrder.value = order
    }
  }

  async function fetchOrders(params: OrderListParams = {}): Promise<void> {
    loading.value = true
    error.value = null
    try {
      const resp = await getDesktopBridge().listOrders({
        page: 1,
        page_size: 100,
        ...params,
      })
      orders.value = resp.data
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err)
      throw err
    } finally {
      loading.value = false
    }
  }

  async function selectOrder(orderId: string | null): Promise<void> {
    if (!orderId) {
      selectedOrder.value = null
      return
    }
    const existing = orders.value.find((o) => o.id === orderId) ?? null
    if (existing) {
      selectedOrder.value = existing
    }
    try {
      const fresh = await getDesktopBridge().getOrder(orderId)
      upsertOrder(fresh)
      selectedOrder.value = fresh
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err)
    }
  }

  async function advanceStatus(
    orderId: string,
    status: OrderTransitionTargetStatus,
    markPaid?: boolean,
  ): Promise<OrderResponse> {
    mutatingId.value = orderId
    try {
      const updated = await getDesktopBridge().updateOrderStatus(orderId, {
        status,
        mark_paid: markPaid,
      })
      upsertOrder(updated)
      return updated
    } finally {
      mutatingId.value = null
    }
  }

  async function cancelOrder(
    orderId: string,
    reason: string,
    stockAction?: CancelStockAction,
  ): Promise<OrderResponse> {
    mutatingId.value = orderId
    try {
      const updated = await getDesktopBridge().cancelOrder(orderId, {
        reason: reason.trim() || undefined,
        stock_action: stockAction,
      })
      upsertOrder(updated)
      return updated
    } finally {
      mutatingId.value = null
    }
  }

  async function applyOrderCreatedEvent(ev: OrderCreatedEvent): Promise<void> {
    try {
      const fullOrder = await getDesktopBridge().getOrder(ev.order_id)
      upsertOrder(fullOrder)
    } catch {
      // Fallback imediato caso a busca detalhada falhe momentaneamente.
      const existing = orders.value.find((o) => o.id === ev.order_id)
      if (!existing) {
        orders.value.unshift({
          id: ev.order_id,
          order_number: ev.order_number,
          public_token: '',
          origin: ev.origin,
          type: ev.type,
          status: ev.status,
          payment_method: ev.payment_method,
          payment_status: ev.payment_status,
          subtotal_cents: ev.total_cents,
          delivery_fee_cents: 0,
          discount_cents: 0,
          total_cents: ev.total_cents,
          customer_name: ev.customer_name,
          customer_phone: '',
          customer_email: '',
          notes: '',
          cancellation_reason: '',
          scheduled_for: ev.scheduled_for ?? null,
          items: [],
          low_stock_alerts: [],
          created_at: ev.created_at,
          updated_at: ev.created_at,
        })
      }
    }
  }

  async function applyOrderUpdatedEvent(ev: OrderUpdatedEvent): Promise<void> {
    const idx = orders.value.findIndex((o) => o.id === ev.order_id)
    const current = idx !== -1 ? orders.value[idx] : undefined
    if (current) {
      orders.value[idx] = {
        ...current,
        status: ev.status,
        payment_status: ev.payment_status,
        updated_at: ev.updated_at,
      }
      if (selectedOrder.value?.id === ev.order_id) {
        selectedOrder.value = orders.value[idx] ?? null
      }
      return
    }
    try {
      const fetched = await getDesktopBridge().getOrder(ev.order_id)
      upsertOrder(fetched)
    } catch {
      // Ignora caso o pedido tenha sido filtrado fora do escopo atual.
    }
  }

  function applyOrderExpiredEvent(ev: OrderExpiredEvent): void {
    const idx = orders.value.findIndex((o) => o.id === ev.order_id)
    const current = idx !== -1 ? orders.value[idx] : undefined
    if (current) {
      orders.value[idx] = {
        ...current,
        status: ev.status,
        payment_status: ev.payment_status,
        updated_at: ev.expired_at,
      }
      if (selectedOrder.value?.id === ev.order_id) {
        selectedOrder.value = orders.value[idx] ?? null
      }
    }
  }

  function clear(): void {
    orders.value = []
    selectedOrder.value = null
    error.value = null
  }

  return {
    orders,
    selectedOrder,
    loading,
    mutatingId,
    error,
    activeKanbanOrders,
    kitchenOrders,
    upsertOrder,
    fetchOrders,
    selectOrder,
    advanceStatus,
    cancelOrder,
    applyOrderCreatedEvent,
    applyOrderUpdatedEvent,
    applyOrderExpiredEvent,
    clear,
  }
})
