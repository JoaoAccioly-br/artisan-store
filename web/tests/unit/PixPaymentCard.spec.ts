import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import PixPaymentCard from '~/components/PixPaymentCard.vue'

const SAMPLE_BR_CODE =
  '00020126580014BR.GOV.BCB.PIX0136123e4567-e89b-12d3-a456-426655440000520400005303986540549.905802BR5913Artisan Store6009Sao Paulo62070503***6304ABCD'

describe('PixPaymentCard', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-11-29T18:00:00.000Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('renders a valid <svg> QR Code from BR Code payload and formats amount in BRL', async () => {
    const wrapper = mount(PixPaymentCard, {
      props: {
        qrCodePayload: SAMPLE_BR_CODE,
        amountCents: 4990,
        expiresAt: '2026-11-29T18:15:00.000Z',
        txid: 'PIX123456',
      },
    })

    await flushPromises()

    const qrContainer = wrapper.get('[data-testid="pix-qr-svg"]')
    const svg = qrContainer.find('svg')
    expect(svg.exists()).toBe(true)
    expect(svg.findAll('path, rect').length).toBeGreaterThan(0)
    expect(wrapper.text()).toContain('R$ 49,90')
    expect(wrapper.get('[data-testid="pix-payload-text"]').text()).toBe(SAMPLE_BR_CODE)
    expect(wrapper.text()).toContain('PIX123456')
  })

  it('copies the Pix payload to clipboard and shows temporary confirmation feedback', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    })

    const wrapper = mount(PixPaymentCard, {
      props: {
        qrCodePayload: SAMPLE_BR_CODE,
        amountCents: 4990,
        expiresAt: '2026-11-29T18:05:00.000Z',
      },
    })

    await flushPromises()

    const copyButton = wrapper.get('[data-testid="copy-pix-button"]')
    expect(copyButton.text()).toContain('Copiar código Pix')

    await copyButton.trigger('click')
    await flushPromises()

    expect(writeText).toHaveBeenCalledTimes(1)
    expect(writeText).toHaveBeenCalledWith(SAMPLE_BR_CODE)
    expect(copyButton.text()).toContain('Código Pix copiado!')

    await vi.advanceTimersByTimeAsync(2600)
    expect(copyButton.text()).toContain('Copiar código Pix')
  })

  it('ticks live countdown timer and emits expired at 00:00', async () => {
    const wrapper = mount(PixPaymentCard, {
      props: {
        qrCodePayload: SAMPLE_BR_CODE,
        amountCents: 4990,
        expiresAt: '2026-11-29T18:00:05.000Z',
      },
    })

    await flushPromises()

    const countdown = wrapper.get('[data-testid="pix-countdown"]')
    expect(countdown.text()).toContain('Expira em 00:05')
    expect(wrapper.emitted('expired')).toBeUndefined()

    await vi.advanceTimersByTimeAsync(2000)
    expect(countdown.text()).toContain('Expira em 00:03')
    expect(wrapper.emitted('expired')).toBeUndefined()

    await vi.advanceTimersByTimeAsync(3000)
    expect(countdown.text()).toContain('Reserva expirada (00:00)')
    expect(wrapper.emitted('expired')).toHaveLength(1)

    // Advancing further should not emit duplicate expired events
    await vi.advanceTimersByTimeAsync(2000)
    expect(wrapper.emitted('expired')).toHaveLength(1)
  })
})
