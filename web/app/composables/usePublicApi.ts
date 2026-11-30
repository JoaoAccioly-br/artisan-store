import type { components } from '~/types/api'
import type { ServiceType } from '~/utils/format'

export type PublicStoreResponse = components['schemas']['PublicStoreResponse']
export type PublicMenuResponse = components['schemas']['PublicMenuResponse']
export type PublicMenuCategory = components['schemas']['PublicMenuCategory']
export type PublicProductResponse = components['schemas']['PublicProductResponse']
export type PublicVariantResponse = components['schemas']['PublicVariantResponse']
export type DeliveryQuoteRequest = components['schemas']['DeliveryQuoteRequest']
export type DeliveryQuoteResponse = components['schemas']['DeliveryQuoteResponse']
export type CreatePublicOrderRequest = components['schemas']['CreatePublicOrderRequest']
export type PublicOrderResponse = components['schemas']['PublicOrderResponse']
export type OrderDeliveryAddress = components['schemas']['OrderDeliveryAddress']
export type ErrorResponse = components['schemas']['ErrorResponse']

export type PublicApiErrorReason =
  | 'STORE_CLOSED'
  | 'INSUFFICIENT_STOCK'
  | 'DELIVERY_ZONE_NOT_COVERED'
  | 'IDEMPOTENCY_KEY_CONFLICT'
  | 'RATE_LIMITED'

export class PublicApiError extends Error {
  readonly status: number
  readonly statusCode: number
  readonly code: string
  readonly reason?: string
  readonly details?: Record<string, unknown>
  readonly data: ErrorResponse

  constructor(options: {
    status: number
    code: string
    message: string
    reason?: string
    details?: Record<string, unknown>
  }) {
    super(options.message)
    this.name = 'PublicApiError'
    this.status = options.status
    this.statusCode = options.status
    this.code = options.code
    this.reason = options.reason
    this.details = options.details
    const mergedDetails =
      options.reason || options.details
        ? {
            ...(options.details ?? {}),
            ...(options.reason ? { reason: options.reason } : {}),
          }
        : undefined
    this.data = {
      error: {
        code: options.code,
        message: options.message,
        details: mergedDetails,
      },
    }
  }

  hasReason(reason: PublicApiErrorReason): boolean {
    return this.reason === reason || this.code === reason
  }
}

interface FetchLikeError {
  statusCode?: number
  status?: number
  data?: unknown
  response?: {
    status?: number
    _data?: unknown
  }
  message?: string
}

function isErrorResponsePayload(value: unknown): value is ErrorResponse {
  if (!value || typeof value !== 'object') return false
  const record = value as Record<string, unknown>
  if (!record.error || typeof record.error !== 'object') return false
  const err = record.error as Record<string, unknown>
  return typeof err.code === 'string' && typeof err.message === 'string'
}

/**
 * Converte erros de rede ou respostas ErrorResponse da API Go em PublicApiError tipado.
 */
export function toPublicApiError(err: unknown): PublicApiError {
  if (err instanceof PublicApiError) {
    return err
  }

  const fetchErr = (err ?? {}) as FetchLikeError
  const status = fetchErr.statusCode ?? fetchErr.status ?? fetchErr.response?.status ?? 0
  const payload = fetchErr.data ?? fetchErr.response?._data

  if (isErrorResponsePayload(payload)) {
    const details = payload.error.details as Record<string, unknown> | undefined
    const reasonFromDetails =
      details && typeof details.reason === 'string' ? details.reason : undefined
    const reason =
      reasonFromDetails ?? (payload.error.code === 'RATE_LIMITED' ? 'RATE_LIMITED' : undefined)

    return new PublicApiError({
      status,
      code: payload.error.code,
      message: payload.error.message,
      reason,
      details,
    })
  }

  if (status === 429) {
    return new PublicApiError({
      status,
      code: 'RATE_LIMITED',
      reason: 'RATE_LIMITED',
      message: 'Muitas tentativas em sequência. Aguarde alguns segundos e tente novamente.',
    })
  }

  return new PublicApiError({
    status,
    code: 'NETWORK_ERROR',
    message:
      status >= 500
        ? 'Nosso servidor está temporariamente indisponível. Tente novamente em instantes.'
        : 'Não foi possível conectar ao servidor da loja. Verifique sua conexão e tente novamente.',
  })
}

export interface GetMenuParams {
  category_slug?: string
  service_type?: ServiceType
  search?: string
  featured_only?: boolean
}

export function usePublicApi() {
  const config = useRuntimeConfig()

  function getApiBase(): string {
    if (import.meta.server && config.apiBaseInternal) {
      return config.apiBaseInternal.replace(/\/+$/, '')
    }
    return (config.public.apiBase || 'http://localhost:8080').replace(/\/+$/, '')
  }

  function resolveImageUrl(imageUrl?: string | null): string | null {
    if (!imageUrl) return null
    const trimmed = imageUrl.trim()
    if (!trimmed) return null
    if (/^https?:\/\//i.test(trimmed) || trimmed.startsWith('data:')) {
      return trimmed
    }
    const publicBase = (config.public.apiBase || 'http://localhost:8080').replace(/\/+$/, '')
    return `${publicBase}${trimmed.startsWith('/') ? '' : '/'}${trimmed}`
  }

  async function request<T>(path: string, options?: Parameters<typeof $fetch<T>>[1]): Promise<T> {
    try {
      return await $fetch<T>(`${getApiBase()}${path}`, options)
    } catch (err) {
      throw toPublicApiError(err)
    }
  }

  function getStore(): Promise<PublicStoreResponse> {
    return request<PublicStoreResponse>('/api/v1/public/store')
  }

  function getMenu(params?: GetMenuParams): Promise<PublicMenuResponse> {
    const query: Record<string, string | boolean> = {}
    if (params?.category_slug) {
      query.category_slug = params.category_slug
    }
    if (params?.service_type) {
      query.service_type = params.service_type
    }
    if (params?.search && params.search.trim()) {
      query.search = params.search.trim()
    }
    if (params?.featured_only) {
      query.featured_only = true
    }

    return request<PublicMenuResponse>('/api/v1/public/menu', { query })
  }

  function getProduct(slugOrId: string): Promise<PublicProductResponse> {
    return request<PublicProductResponse>(`/api/v1/public/products/${encodeURIComponent(slugOrId)}`)
  }

  function quoteDelivery(payload: DeliveryQuoteRequest): Promise<DeliveryQuoteResponse> {
    return request<DeliveryQuoteResponse>('/api/v1/public/delivery/quote', {
      method: 'POST',
      body: payload,
    })
  }

  function createOrder(
    idempotencyKey: string,
    payload: CreatePublicOrderRequest,
  ): Promise<PublicOrderResponse> {
    return request<PublicOrderResponse>('/api/v1/public/orders', {
      method: 'POST',
      headers: {
        'Idempotency-Key': idempotencyKey,
      },
      body: payload,
    })
  }

  function getOrder(id: string, token: string): Promise<PublicOrderResponse> {
    return request<PublicOrderResponse>(`/api/v1/public/orders/${encodeURIComponent(id)}`, {
      query: { token },
    })
  }

  function cancelOrder(id: string, token: string, reason?: string): Promise<PublicOrderResponse> {
    const trimmed = reason?.trim()
    return request<PublicOrderResponse>(`/api/v1/public/orders/${encodeURIComponent(id)}/cancel`, {
      method: 'POST',
      query: { token },
      body: trimmed ? { reason: trimmed } : {},
    })
  }

  return {
    getApiBase,
    resolveImageUrl,
    getStore,
    getMenu,
    getProduct,
    quoteDelivery,
    createOrder,
    getOrder,
    cancelOrder,
  }
}
