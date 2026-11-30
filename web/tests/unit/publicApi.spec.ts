import { describe, expect, it } from 'vitest'
import { PublicApiError, toPublicApiError } from '~/composables/usePublicApi'

describe('PublicApiError & toPublicApiError SSR hydration contract', () => {
  it('preserves statusCode and ErrorResponse data for Nuxt SSR payload hydration round-trips', () => {
    const serverErr = new PublicApiError({
      status: 404,
      code: 'RESOURCE_NOT_FOUND',
      message: 'Produto não encontrado.',
    })

    expect(serverErr.statusCode).toBe(404)
    expect(serverErr.data).toEqual({
      error: {
        code: 'RESOURCE_NOT_FOUND',
        message: 'Produto não encontrado.',
        details: undefined,
      },
    })

    // Simulate serialized Nuxt SSR payload deserialized into a plain object on client hydration
    const hydratedPlain = JSON.parse(JSON.stringify(serverErr)) as unknown
    const clientErr = toPublicApiError(hydratedPlain)

    expect(clientErr.status).toBe(404)
    expect(clientErr.code).toBe('RESOURCE_NOT_FOUND')
    expect(clientErr.message).toBe('Produto não encontrado.')
  })

  it('extracts conflict reason from error.details.reason on 409 RESOURCE_CONFLICT', () => {
    const err = toPublicApiError({
      statusCode: 409,
      data: {
        error: {
          code: 'RESOURCE_CONFLICT',
          message: 'CEP fora da cobertura.',
          details: { reason: 'DELIVERY_ZONE_NOT_COVERED' },
        },
      },
    })

    expect(err.status).toBe(409)
    expect(err.code).toBe('RESOURCE_CONFLICT')
    expect(err.reason).toBe('DELIVERY_ZONE_NOT_COVERED')
    expect(err.hasReason('DELIVERY_ZONE_NOT_COVERED')).toBe(true)
    expect(err.hasReason('STORE_CLOSED')).toBe(false)
  })

  it('maps 429 and transient 0/5xx fetch errors to typed PublicApiError', () => {
    const rateErr = toPublicApiError({ statusCode: 429 })
    expect(rateErr.status).toBe(429)
    expect(rateErr.hasReason('RATE_LIMITED')).toBe(true)

    const offlineErr = toPublicApiError({ message: 'fetch failed' })
    expect(offlineErr.status).toBe(0)
    expect(offlineErr.code).toBe('NETWORK_ERROR')

    const ssr500Hydrated = toPublicApiError(
      JSON.parse(JSON.stringify(toPublicApiError({ status: 503, message: 'Service Unavailable' }))),
    )
    expect(ssr500Hydrated.status).toBe(503)
    expect(ssr500Hydrated.code).toBe('NETWORK_ERROR')
  })
})
