import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import CurrencyInput from '@/components/ui/CurrencyInput.vue'

describe('CurrencyInput', () => {
  it('renders integer cents as BRL and emits integer cents without float drift', async () => {
    const wrapper = mount(CurrencyInput, {
      props: {
        id: 'price-input',
        label: 'Desconto',
        modelValue: 1999,
      },
    })

    const input = wrapper.find('input')
    expect((input.element as HTMLInputElement).value).toBe('R$ 19,99')

    await input.setValue('R$ 19,990')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([19990])

    // Typing non-digits strips them and keeps integer cents exact (no 0.1 + 0.2 float drift).
    await input.setValue('abc12,34xyz')
    expect(wrapper.emitted('update:modelValue')?.[1]).toEqual([1234])

    await input.setValue('')
    expect(wrapper.emitted('update:modelValue')?.[2]).toEqual([0])
    expect((input.element as HTMLInputElement).value).toBe('R$ 0,00')
  })

  it('displays validation error text when error prop is passed', () => {
    const wrapper = mount(CurrencyInput, {
      props: {
        modelValue: 0,
        error: 'Valor inválido',
      },
    })

    expect(wrapper.text()).toContain('Valor inválido')
  })
})
